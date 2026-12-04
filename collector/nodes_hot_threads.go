// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/regexp"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	hotThreadCPUDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "node", "hot_thread_cpu_usage_ratio"),
		"CPU usage ratio of a hot thread sampled over the interval",
		[]string{"cluster", "node", "thread"}, nil,
	)

	nodeHeaderRe = regexp.MustCompile(`^::: \{([^}]+)\}`)
	// The leading percentage is the CPU time before 8.x. From 8.x it is
	// followed by [cpu=..%, other=..%] or [cpu=..%, idle=..%], and for
	// non-transport threads it also counts time spent runnable but off CPU,
	// so the cpu= value is used when present.
	threadLineRe = regexp.MustCompile(`^\s*(\d+(?:\.\d+)?)%(?:\s+\[cpu=(\d+(?:\.\d+)?)%[^\]]*\])?.* cpu usage by thread '([^']+)'`)
	threadNameRe = regexp.MustCompile(`\[([^\]]+)\]\[T#(\d+)\]$`)
)

func init() {
	registerCollector("nodes_hot_threads", defaultDisabled, NewNodesHotThreadsCollector)
}

type NodesHotThreadsCollector struct {
	logger *slog.Logger
	hc     *http.Client
	u      *url.URL
	cfg    HotThreadsConfig
}

func NewNodesHotThreadsCollector(cfg collectorConfig) (Collector, error) {
	if err := cfg.hotThreads.Validate(cfg.hc.Timeout); err != nil {
		return nil, fmt.Errorf("invalid nodes_hot_threads options: %w", err)
	}
	return &NodesHotThreadsCollector{logger: cfg.logger, hc: cfg.hc, u: cfg.u, cfg: cfg.hotThreads}, nil
}

func (c *NodesHotThreadsCollector) Update(ctx context.Context, uc UpdateContext, ch chan<- prometheus.Metric) error {
	clusterInfo, err := uc.GetClusterInfo(ctx)
	if err != nil {
		return fmt.Errorf("failed to get cluster info: %w", err)
	}

	// Copy the base URL so a path prefix (e.g. a reverse proxy at /es) and
	// query parameters (e.g. /probe auth_module options) are kept.
	u := *c.u
	u.Path = path.Join(u.Path, "_nodes", c.cfg.Nodes, "hot_threads")
	u.RawPath = ""
	q := u.Query()
	q.Set("type", "cpu")
	q.Set("threads", strconv.Itoa(c.cfg.Threads))
	q.Set("interval", strconv.FormatInt(c.cfg.Interval.Milliseconds(), 10)+"ms")
	u.RawQuery = q.Encode()

	var threads map[hotThreadKey]float64
	parse := func(r io.Reader) error {
		var err error
		threads, err = parseHotThreads(r)
		return err
	}
	if err := fetchURL(ctx, c.hc, c.logger, u.String(), parse); err != nil {
		return fmt.Errorf("failed to fetch hot threads: %w", err)
	}

	for k, cpuRatio := range threads {
		ch <- prometheus.MustNewConstMetric(
			hotThreadCPUDesc,
			prometheus.GaugeValue,
			cpuRatio,
			clusterInfo.ClusterName,
			k.node,
			k.thread,
		)
	}
	return nil
}

type hotThreadKey struct {
	node   string
	thread string
}

// parseHotThreads returns the CPU usage ratio of each hot thread by node and
// thread label. Threads that share a name on the same node are summed, since
// Elasticsearch can report several of them and a duplicate series would fail
// the whole scrape.
func parseHotThreads(r io.Reader) (map[hotThreadKey]float64, error) {
	threads := map[hotThreadKey]float64{}
	var node string

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()

		if m := nodeHeaderRe.FindStringSubmatch(line); m != nil {
			node = m[1]
			continue
		}

		if !strings.Contains(line, " cpu usage by thread '") {
			continue
		}
		if node == "" {
			return nil, fmt.Errorf("hot thread line before any node header: %q", line)
		}
		m := threadLineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("unrecognized hot thread line: %q", line)
		}

		thread, ok := threadLabel(m[3])
		if !ok {
			continue
		}
		pct := m[2]
		if pct == "" {
			pct = m[1]
		}
		// The regex only captures decimal numbers.
		v, _ := strconv.ParseFloat(pct, 64)
		threads[hotThreadKey{node: node, thread: thread}] += v / 100
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if node == "" {
		return nil, errors.New("no node header in hot threads response")
	}
	return threads, nil
}

// threadLabel turns "elasticsearch[node][search][T#3]" into "search[T#3]".
// Other names embed index names, shard ids, file paths or counters, which
// would make the label unbounded, so they are not reported.
func threadLabel(name string) (string, bool) {
	m := threadNameRe.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return m[1] + "[T#" + m[2] + "]", true
}

// HotThreadsConfig holds the options for the nodes_hot_threads collector.
type HotThreadsConfig struct {
	// Nodes is an Elasticsearch node specification, e.g. _local or _all.
	Nodes string
	// Threads is the number of hot threads to report per node.
	Threads int
	// Interval is the time over which Elasticsearch samples thread CPU usage.
	Interval time.Duration
}

// DefaultHotThreadsConfig returns the options used when WithHotThreadsConfig
// is not passed.
func DefaultHotThreadsConfig() HotThreadsConfig {
	return HotThreadsConfig{Nodes: "_all", Threads: 3, Interval: 500 * time.Millisecond}
}

// Validate checks the options against the HTTP client timeout. The sampling
// interval is part of every request, so one at or above the timeout makes every
// scrape fail. A zero timeout means no limit.
func (c HotThreadsConfig) Validate(timeout time.Duration) error {
	if c.Nodes == "" {
		return errors.New("nodes must not be empty")
	}
	if c.Threads < 1 {
		return fmt.Errorf("threads must be at least 1, got %d", c.Threads)
	}
	if c.Interval < time.Millisecond {
		return fmt.Errorf("interval must be at least 1ms, got %s", c.Interval)
	}
	if timeout > 0 && c.Interval >= timeout {
		return fmt.Errorf("interval %s must be shorter than the Elasticsearch timeout %s", c.Interval, timeout)
	}
	return nil
}
