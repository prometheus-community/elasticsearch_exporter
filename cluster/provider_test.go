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
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/common/promslog"
)

func TestInfoProvider_GetInfo(t *testing.T) {
	timesURLCalled := 0
	expectedInfo := Info{
		ClusterName: "test-cluster-1",
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		timesURLCalled++
		_, _ = w.Write([]byte(`{
			"name": "test-node-abcd",
			"cluster_name": "test-cluster-1",
			"cluster_uuid": "r1bT9sBrR7S9-CamE41Qqg",
			"version": {
				"number": "5.6.9",
				"build_hash": "877a590",
				"build_date": "2018-04-12T16:25:14.838Z",
				"build_snapshot": false,
				"lucene_version": "6.6.1"
			}
		}`))
	}))
	tsURL, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}
	defer ts.Close()

	i := NewInfoProvider(promslog.New(&promslog.Config{Writer: os.Stdout}), http.DefaultClient, tsURL, time.Second)

	if timesURLCalled != 0 {
		t.Errorf("expected no initial URL calls, got %d", timesURLCalled)
	}

	got, err := i.GetInfo(context.Background())
	if err != nil {
		t.Errorf("InfoProvider.GetInfo() error = %v, wantErr %v", err, false)
		return
	}

	if !reflect.DeepEqual(got, expectedInfo) {
		t.Errorf("InfoProvider.GetInfo() = %v, want %v", got, expectedInfo)
	}

	if timesURLCalled != 1 {
		t.Errorf("expected URL to be called once, got %d", timesURLCalled)
	}

	// Call again to ensure cached value is returned
	got, err = i.GetInfo(context.Background())
	if err != nil {
		t.Errorf("InfoProvider.GetInfo() error on second call = %v, wantErr %v", err, false)
		return
	}
	if !reflect.DeepEqual(got, expectedInfo) {
		t.Errorf("InfoProvider.GetInfo() on second call = %v, want %v", got, expectedInfo)
	}
	if timesURLCalled != 1 {
		t.Errorf("expected URL to be called only once, got %d", timesURLCalled)
	}

	// Call again after delay to ensure we refresh the cache
	time.Sleep(2 * time.Second)
	got, err = i.GetInfo(context.Background())
	if err != nil {
		t.Errorf("InfoProvider.GetInfo() error on second call = %v, wantErr %v", err, false)
		return
	}
	if !reflect.DeepEqual(got, expectedInfo) {
		t.Errorf("InfoProvider.GetInfo() on second call = %v, want %v", got, expectedInfo)
	}
	if timesURLCalled != 2 {
		t.Errorf("expected URL to be called only once, got %d", timesURLCalled)
	}
}

// fakeRoot serves the root endpoint with a cluster name, or a 500 while failing.
type fakeRoot struct {
	mu          sync.Mutex
	clusterName string
	failing     bool
	calls       int
	release     chan struct{} // if set, requests block until it is closed
}

func (f *fakeRoot) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	f.calls++
	name, failing, release := f.clusterName, f.failing, f.release
	f.mu.Unlock()
	if release != nil {
		<-release
	}
	if failing {
		http.Error(w, "unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"cluster_name": "` + name + `"}`))
}

func (f *fakeRoot) set(name string, failing bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clusterName, f.failing = name, failing
}

func (f *fakeRoot) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func newTestProvider(t *testing.T, f *fakeRoot, interval time.Duration) *InfoProvider {
	t.Helper()
	ts := httptest.NewServer(f)
	t.Cleanup(ts.Close)
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}
	return NewInfoProvider(promslog.NewNopLogger(), ts.Client(), u, interval)
}

func TestInfoProvider_GetInfoServesStaleOnError(t *testing.T) {
	const interval = 20 * time.Millisecond
	f := &fakeRoot{failing: true}
	i := newTestProvider(t, f, interval)
	ctx := context.Background()

	// No fetch has succeeded yet: the error is returned.
	if got, err := i.GetInfo(ctx); err == nil {
		t.Fatalf("GetInfo() = %v, want an error before any successful fetch", got)
	}

	f.set("cluster-a", false)
	got, err := i.GetInfo(ctx)
	if err != nil || got.ClusterName != "cluster-a" {
		t.Fatalf("GetInfo() = %v, %v; want cluster-a, nil", got, err)
	}

	// The cache expires and the refresh fails: the last good name is served.
	f.set("cluster-a", true)
	time.Sleep(2 * interval)
	for range 2 {
		got, err = i.GetInfo(ctx)
		if err != nil || got.ClusterName != "cluster-a" {
			t.Fatalf("GetInfo() after failed refresh = %v, %v; want cluster-a, nil", got, err)
		}
	}
	// A failed refresh is retried on the next call rather than cached.
	if calls := f.callCount(); calls != 4 {
		t.Errorf("root endpoint called %d times, want 4", calls)
	}

	// Once the endpoint recovers the new value replaces the stale one.
	f.set("cluster-b", false)
	got, err = i.GetInfo(ctx)
	if err != nil || got.ClusterName != "cluster-b" {
		t.Fatalf("GetInfo() after recovery = %v, %v; want cluster-b, nil", got, err)
	}
}

func TestInfoProvider_GetInfoConcurrentCallersShareFetch(t *testing.T) {
	f := &fakeRoot{clusterName: "cluster-a", release: make(chan struct{})}
	i := newTestProvider(t, f, time.Minute)

	const callers = 5
	var wg sync.WaitGroup
	errs := make(chan error, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := i.GetInfo(context.Background())
			if err == nil && got.ClusterName != "cluster-a" {
				err = fmt.Errorf("got cluster %q, want cluster-a", got.ClusterName)
			}
			errs <- err
		}()
	}
	// Hold the first request until it has arrived, so the other callers
	// queue on the lock or find the cache filled.
	for f.callCount() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)
	close(f.release)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if calls := f.callCount(); calls != 1 {
		t.Errorf("root endpoint called %d times, want 1", calls)
	}
}
