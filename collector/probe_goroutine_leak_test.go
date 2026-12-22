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
	"net/http"
	"net/url"
	"runtime"
	"testing"
	"time"

	"github.com/prometheus/common/promslog"

	"github.com/prometheus-community/elasticsearch_exporter/pkg/clusterinfo"
)

func waitForGoroutines(max int) int {
	runtime.GC()
	n := runtime.NumGoroutine()
	for i := 0; i < 50 && n > max; i++ {
		time.Sleep(20 * time.Millisecond)
		runtime.GC()
		n = runtime.NumGoroutine()
	}
	return n
}

// TestNewIndicesDoesNotLeakGoroutinesWithoutRetriever mimics multi-target /probe
// mode, where a fresh Indices collector is created per request and never
// registered with a clusterinfo retriever. Creating collectors must not start
// background goroutines that live forever.
func TestNewIndicesDoesNotLeakGoroutinesWithoutRetriever(t *testing.T) {
	logger := promslog.NewNopLogger()
	u, _ := url.Parse("http://127.0.0.1:1")

	before := runtime.NumGoroutine()
	collectors := make([]*Indices, 0, 50)
	for i := 0; i < 50; i++ {
		collectors = append(collectors, NewIndices(logger, http.DefaultClient, u, true, true))
	}
	after := waitForGoroutines(before)
	if after > before {
		t.Errorf("creating 50 Indices collectors without a retriever leaked goroutines: before=%d after=%d", before, after)
	}
	runtime.KeepAlive(collectors)
}

// TestIndicesClusterLabelUpdatesStartsReceiveLoop keeps single-target behaviour:
// once a retriever registers the collector (which calls ClusterLabelUpdates),
// updates sent on the channel are consumed, and the loop exits when the channel is closed.
func TestIndicesClusterLabelUpdatesStartsReceiveLoop(t *testing.T) {
	logger := promslog.NewNopLogger()
	u, _ := url.Parse("http://127.0.0.1:1")

	before := runtime.NumGoroutine()
	i := NewIndices(logger, http.DefaultClient, u, true, true)
	ch := i.ClusterLabelUpdates()
	if i.ClusterLabelUpdates() != ch {
		t.Fatal("ClusterLabelUpdates returned a different channel on second call")
	}
	if got := runtime.NumGoroutine(); got != before+1 {
		t.Errorf("expected exactly one receive-loop goroutine after registration: before=%d after=%d", before, got)
	}

	// Deliver an update; the loop must consume it (the send blocks otherwise).
	select {
	case *ch <- &clusterinfo.Response{ClusterName: "registered_cluster"}:
	case <-time.After(2 * time.Second):
		t.Fatal("cluster info update was not consumed by the receive loop")
	}

	close(*ch)
	if got := waitForGoroutines(before); got > before {
		t.Errorf("receive-loop goroutine did not exit after channel close: before=%d after=%d", before, got)
	}
}
