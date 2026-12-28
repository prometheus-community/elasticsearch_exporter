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
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path"

	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	registerCollector("nodes_ingest", defaultDisabled, NewNodesIngest)
}

type ingestTotalMetric struct {
	Type   prometheus.ValueType
	Desc   *prometheus.Desc
	Value  func(ingestStats NodeStatsIngestResponse) float64
	Labels func(cluster string, node NodeStatsNodeResponse) []string
}

// fetchNodesIngestStats gets only the ingest section of the node stats.
func fetchNodesIngestStats(ctx context.Context, hc *http.Client, logger *slog.Logger, base *url.URL, cfg NodesConfig) (nodeStatsResponse, error) {
	var nsr nodeStatsResponse

	u := *base
	if cfg.All {
		u.Path = path.Join(u.Path, "/_nodes/stats/ingest")
	} else {
		u.Path = path.Join(u.Path, "_nodes", cfg.Node, "stats", "ingest")
	}
	u.RawPath = ""

	err := getAndDecodeURL(ctx, hc, logger, u.String(), &nsr)
	return nsr, err
}

// NodesIngest exposes node-wide ingest stats.
type NodesIngest struct {
	logger *slog.Logger
	hc     *http.Client
	u      *url.URL
	cfg    NodesConfig

	totalMetrics []*ingestTotalMetric
}

// NewNodesIngest defines the node-wide ingest metrics.
func NewNodesIngest(cfg collectorConfig) (Collector, error) {
	return &NodesIngest{
		logger: cfg.logger,
		hc:     cfg.hc,
		u:      cfg.u,
		cfg:    cfg.nodes,

		totalMetrics: []*ingestTotalMetric{
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_total", "count"),
					"Total documents processed over the node's lifetime",
					defaultNodeLabels, nil,
				),
				Value: func(ingestStats NodeStatsIngestResponse) float64 {
					return float64(ingestStats.Total.Count)
				},
				Labels: defaultNodeLabelValues,
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_total", "time_in_millis"),
					"Cumulative time spent preprocessing documents (ms)",
					defaultNodeLabels, nil,
				),
				Value: func(ingestStats NodeStatsIngestResponse) float64 {
					return float64(ingestStats.Total.TimeInMillis)
				},
				Labels: defaultNodeLabelValues,
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_total", "failed"),
					"Cumulative failed ingest operations",
					defaultNodeLabels, nil,
				),
				Value: func(ingestStats NodeStatsIngestResponse) float64 {
					return float64(ingestStats.Total.Failed)
				},
				Labels: defaultNodeLabelValues,
			},
			{
				Type: prometheus.GaugeValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_total", "current"),
					"Documents actively being preprocessed right now",
					defaultNodeLabels, nil,
				),
				Value: func(ingestStats NodeStatsIngestResponse) float64 {
					return float64(ingestStats.Total.Current)
				},
				Labels: defaultNodeLabelValues,
			},
		},
	}, nil
}

// Update gets ingest metric values.
func (c *NodesIngest) Update(ctx context.Context, _ UpdateContext, ch chan<- prometheus.Metric) error {
	resp, err := fetchNodesIngestStats(ctx, c.hc, c.logger, c.u, c.cfg)
	if err != nil {
		return fmt.Errorf("failed to fetch and decode node ingest stats: %w", err)
	}

	for _, node := range resp.Nodes {
		for _, metric := range c.totalMetrics {
			ch <- prometheus.MustNewConstMetric(
				metric.Desc,
				metric.Type,
				metric.Value(node.Ingest),
				metric.Labels(resp.ClusterName, node)...,
			)
		}
	}
	return nil
}
