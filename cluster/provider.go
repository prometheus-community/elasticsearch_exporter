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

package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"sync"
	"time"
)

type Info struct {
	ClusterName string      `json:"cluster_name"`
	Version     VersionInfo `json:"version"`
}

// VersionInfo is the version information returned by the / endpoint.
type VersionInfo struct {
	Number string `json:"number"`
}

// InfoProvider fetches cluster info from the root endpoint and caches it for
// interval. If a refresh fails after an earlier fetch succeeded, it keeps
// serving the last good info so that labels such as cluster stay stable
// while the root endpoint is briefly unavailable.
type InfoProvider struct {
	logger   *slog.Logger
	client   *http.Client
	url      *url.URL
	interval time.Duration

	mu              sync.RWMutex // Protects the fields below
	lastClusterInfo Info         // Info from the last successful fetch
	cachedAt        time.Time    // Time of the last successful fetch
	lastError       error        // Error from the most recent fetch; nil if it succeeded
	fetches         uint64       // Number of fetch attempts, so callers that waited on mu can reuse a fetch made meanwhile
}

// New creates a new Retriever.
func NewInfoProvider(logger *slog.Logger, client *http.Client, u *url.URL, interval time.Duration) *InfoProvider {
	return &InfoProvider{
		logger:   logger,
		client:   client,
		url:      u,
		interval: interval,
	}
}

// fresh reports whether the cached info can be served without a refetch.
// The caller must hold mu.
func (i *InfoProvider) fresh() bool {
	return !i.cachedAt.IsZero() && time.Since(i.cachedAt) < i.interval && i.lastClusterInfo.ClusterName != ""
}

// GetInfo returns the cluster info, fetching it when the cache is empty or
// older than interval. When that fetch fails it returns the last good info,
// if any, and an error only if no fetch has ever succeeded.
func (i *InfoProvider) GetInfo(ctx context.Context) (Info, error) {
	i.mu.RLock()
	info, fresh, fetches := i.lastClusterInfo, i.fresh(), i.fetches
	i.mu.RUnlock()
	if fresh {
		return info, nil
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	// Fetch only if no other caller fetched while we waited for the lock;
	// otherwise use the result of that fetch.
	if i.fetches == fetches {
		i.fetches++
		info, err := i.fetch(ctx)
		i.lastError = err
		if err == nil {
			i.lastClusterInfo = info
			i.cachedAt = time.Now()
		}
	}

	if i.lastError == nil {
		return i.lastClusterInfo, nil
	}
	if i.lastClusterInfo.ClusterName != "" {
		i.logger.Warn("failed to refresh cluster info, serving last known value",
			"err", i.lastError, "cluster", i.lastClusterInfo.ClusterName, "fetched_at", i.cachedAt)
		return i.lastClusterInfo, nil
	}
	i.logger.Error("failed to fetch cluster info", "err", i.lastError)
	return Info{}, i.lastError
}

// fetch requests the cluster info from the root endpoint.
func (i *InfoProvider) fetch(ctx context.Context) (Info, error) {
	u := *i.url
	u.Path = path.Join(u.Path, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Info{}, err
	}

	resp, err := i.client.Do(req)
	if err != nil {
		return Info{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Info{}, err
	}

	var info Info
	if err := json.Unmarshal(body, &info); err != nil {
		return Info{}, fmt.Errorf("failed to unmarshal cluster info: %w", err)
	}
	return Info{ClusterName: info.ClusterName}, nil
}
