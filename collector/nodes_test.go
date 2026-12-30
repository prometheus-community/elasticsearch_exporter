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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/promslog"
)

func TestIsDataNode(t *testing.T) {
	tests := []struct {
		name  string
		roles []string
		want  bool
	}{
		{"generic data role", []string{"data"}, true},
		{"data_content tier", []string{"data_content"}, true},
		{"data_hot tier", []string{"data_hot"}, true},
		{"data_warm tier", []string{"data_warm"}, true},
		{"data_cold tier", []string{"data_cold"}, true},
		{"data_frozen tier", []string{"data_frozen"}, true},
		{"master only", []string{"master"}, false},
		{"ingest only", []string{"ingest"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := NodeStatsNodeResponse{Roles: tt.roles}
			if got := isDataNode(getRoles(node)); got != tt.want {
				t.Errorf("isDataNode(getRoles(%v)) = %v, want %v", tt.roles, got, tt.want)
			}
		})
	}
}

func TestNodesStats(t *testing.T) {
	tests := []struct {
		name string
		file string
		want string
	}{
		// {
		// 	name: "5.4.2",
		// 	file: "../fixtures/nodestats/5.4.2.json",
		// 	want: ``,
		// },
		{
			name: "5.6.16",
			file: "../fixtures/nodestats/5.6.16.json",
			want: `# HELP elasticsearch_breakers_estimated_size_bytes Estimated size in bytes of breaker
            # TYPE elasticsearch_breakers_estimated_size_bytes gauge
            elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_estimated_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_breakers_limit_size_bytes Limit size in bytes for breaker
            # TYPE elasticsearch_breakers_limit_size_bytes gauge
            elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1.246652006e+09
            elasticsearch_breakers_limit_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 2.077753344e+09
            elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1.45442734e+09
            elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1.246652006e+09
            # HELP elasticsearch_breakers_overhead Overhead of circuit breakers
            # TYPE elasticsearch_breakers_overhead counter
            elasticsearch_breakers_overhead{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1.03
            elasticsearch_breakers_overhead{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1
            elasticsearch_breakers_overhead{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1
            elasticsearch_breakers_overhead{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1
            # HELP elasticsearch_breakers_tripped tripped for breaker
            # TYPE elasticsearch_breakers_tripped counter
            elasticsearch_breakers_tripped{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_tripped{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_tripped{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            elasticsearch_breakers_tripped{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_filesystem_data_available_bytes Available space on block device in bytes
            # TYPE elasticsearch_filesystem_data_available_bytes gauge
            elasticsearch_filesystem_data_available_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",mount="/usr/share/elasticsearch/data (/dev/mapper/vg0-root)",name="bVrN1Hx",path="/usr/share/elasticsearch/data/nodes/0"} 7.7533405184e+10
            # HELP elasticsearch_filesystem_data_free_bytes Free space on block device in bytes
            # TYPE elasticsearch_filesystem_data_free_bytes gauge
            elasticsearch_filesystem_data_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",mount="/usr/share/elasticsearch/data (/dev/mapper/vg0-root)",name="bVrN1Hx",path="/usr/share/elasticsearch/data/nodes/0"} 7.7533405184e+10
            # HELP elasticsearch_filesystem_data_size_bytes Size of block device in bytes
            # TYPE elasticsearch_filesystem_data_size_bytes gauge
            elasticsearch_filesystem_data_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",mount="/usr/share/elasticsearch/data (/dev/mapper/vg0-root)",name="bVrN1Hx",path="/usr/share/elasticsearch/data/nodes/0"} 4.76630163456e+11
            # HELP elasticsearch_filesystem_io_stats_device_operations_count Count of disk operations
            # TYPE elasticsearch_filesystem_io_stats_device_operations_count counter
            elasticsearch_filesystem_io_stats_device_operations_count{cluster="elasticsearch",device="dm-2",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 2517
            # HELP elasticsearch_filesystem_io_stats_device_read_operations_count Count of disk read operations
            # TYPE elasticsearch_filesystem_io_stats_device_read_operations_count counter
            elasticsearch_filesystem_io_stats_device_read_operations_count{cluster="elasticsearch",device="dm-2",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 706
            # HELP elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum Total kilobytes read from disk
            # TYPE elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum counter
            elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum{cluster="elasticsearch",device="dm-2",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 12916
            # HELP elasticsearch_filesystem_io_stats_device_write_operations_count Count of disk write operations
            # TYPE elasticsearch_filesystem_io_stats_device_write_operations_count counter
            elasticsearch_filesystem_io_stats_device_write_operations_count{cluster="elasticsearch",device="dm-2",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1811
            # HELP elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum Total kilobytes written to disk
            # TYPE elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum counter
            elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum{cluster="elasticsearch",device="dm-2",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 17760
            # HELP elasticsearch_indices_completion_size_in_bytes Completion in bytes
            # TYPE elasticsearch_indices_completion_size_in_bytes counter
            elasticsearch_indices_completion_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_docs Count of documents on this node
            # TYPE elasticsearch_indices_docs gauge
            elasticsearch_indices_docs{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 5
            # HELP elasticsearch_indices_docs_deleted Count of deleted documents on this node
            # TYPE elasticsearch_indices_docs_deleted gauge
            elasticsearch_indices_docs_deleted{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_fielddata_evictions Evictions from field data
            # TYPE elasticsearch_indices_fielddata_evictions counter
            elasticsearch_indices_fielddata_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_fielddata_memory_size_bytes Field data cache memory usage in bytes
            # TYPE elasticsearch_indices_fielddata_memory_size_bytes gauge
            elasticsearch_indices_fielddata_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_filter_cache_evictions Evictions from filter cache
            # TYPE elasticsearch_indices_filter_cache_evictions counter
            elasticsearch_indices_filter_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_filter_cache_memory_size_bytes Filter cache memory usage in bytes
            # TYPE elasticsearch_indices_filter_cache_memory_size_bytes gauge
            elasticsearch_indices_filter_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_flush_time_seconds Cumulative flush time in seconds
            # TYPE elasticsearch_indices_flush_time_seconds counter
            elasticsearch_indices_flush_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_flush_total Total flushes
            # TYPE elasticsearch_indices_flush_total counter
            elasticsearch_indices_flush_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_exists_time_seconds Total time get exists in seconds
            # TYPE elasticsearch_indices_get_exists_time_seconds counter
            elasticsearch_indices_get_exists_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_exists_total Total get exists operations
            # TYPE elasticsearch_indices_get_exists_total counter
            elasticsearch_indices_get_exists_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_missing_time_seconds Total time of get missing in seconds
            # TYPE elasticsearch_indices_get_missing_time_seconds counter
            elasticsearch_indices_get_missing_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_missing_total Total get missing
            # TYPE elasticsearch_indices_get_missing_total counter
            elasticsearch_indices_get_missing_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_time_seconds Total get time in seconds
            # TYPE elasticsearch_indices_get_time_seconds counter
            elasticsearch_indices_get_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_get_total Total get
            # TYPE elasticsearch_indices_get_total counter
            elasticsearch_indices_get_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_indexing_delete_time_seconds_total Total time indexing delete in seconds
            # TYPE elasticsearch_indices_indexing_delete_time_seconds_total counter
            elasticsearch_indices_indexing_delete_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_indexing_delete_total Total indexing deletes
            # TYPE elasticsearch_indices_indexing_delete_total counter
            elasticsearch_indices_indexing_delete_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_indexing_index_time_seconds_total Cumulative index time in seconds
            # TYPE elasticsearch_indices_indexing_index_time_seconds_total counter
            elasticsearch_indices_indexing_index_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0.039
            # HELP elasticsearch_indices_indexing_index_total Total index calls
            # TYPE elasticsearch_indices_indexing_index_total counter
            elasticsearch_indices_indexing_index_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 5
            # HELP elasticsearch_indices_indexing_is_throttled Indexing throttling
            # TYPE elasticsearch_indices_indexing_is_throttled gauge
            elasticsearch_indices_indexing_is_throttled{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_indexing_throttle_time_seconds_total Cumulative indexing throttling time
            # TYPE elasticsearch_indices_indexing_throttle_time_seconds_total counter
            elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_current Current merges
            # TYPE elasticsearch_indices_merges_current gauge
            elasticsearch_indices_merges_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_current_size_in_bytes Size of a current merges in bytes
            # TYPE elasticsearch_indices_merges_current_size_in_bytes gauge
            elasticsearch_indices_merges_current_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_docs_total Cumulative docs merged
            # TYPE elasticsearch_indices_merges_docs_total counter
            elasticsearch_indices_merges_docs_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_total Total merges
            # TYPE elasticsearch_indices_merges_total counter
            elasticsearch_indices_merges_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_total_size_bytes_total Total merge size in bytes
            # TYPE elasticsearch_indices_merges_total_size_bytes_total counter
            elasticsearch_indices_merges_total_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_total_throttled_time_seconds_total Total throttled time of merges in seconds
            # TYPE elasticsearch_indices_merges_total_throttled_time_seconds_total counter
            elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_merges_total_time_seconds_total Total time spent merging in seconds
            # TYPE elasticsearch_indices_merges_total_time_seconds_total counter
            elasticsearch_indices_merges_total_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_cache_size Query cache cache size
            # TYPE elasticsearch_indices_query_cache_cache_size gauge
            elasticsearch_indices_query_cache_cache_size{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_cache_total Query cache cache count
            # TYPE elasticsearch_indices_query_cache_cache_total counter
            elasticsearch_indices_query_cache_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_count Query cache count
            # TYPE elasticsearch_indices_query_cache_count counter
            elasticsearch_indices_query_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_evictions Evictions from query cache
            # TYPE elasticsearch_indices_query_cache_evictions counter
            elasticsearch_indices_query_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_memory_size_bytes Query cache memory usage in bytes
            # TYPE elasticsearch_indices_query_cache_memory_size_bytes gauge
            elasticsearch_indices_query_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_cache_total Query cache total count
            # TYPE elasticsearch_indices_query_cache_total counter
            elasticsearch_indices_query_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_query_miss_count Query miss count
            # TYPE elasticsearch_indices_query_miss_count counter
            elasticsearch_indices_query_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_refresh_external_time_seconds_total Total time spent external refreshing in seconds
            # TYPE elasticsearch_indices_refresh_external_time_seconds_total counter
            elasticsearch_indices_refresh_external_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_refresh_external_total Total external refreshes
            # TYPE elasticsearch_indices_refresh_external_total counter
            elasticsearch_indices_refresh_external_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_refresh_time_seconds_total Total time spent refreshing in seconds
            # TYPE elasticsearch_indices_refresh_time_seconds_total counter
            elasticsearch_indices_refresh_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0.086
            # HELP elasticsearch_indices_refresh_total Total refreshes
            # TYPE elasticsearch_indices_refresh_total counter
            elasticsearch_indices_refresh_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 65
            # HELP elasticsearch_indices_request_cache_count Request cache count
            # TYPE elasticsearch_indices_request_cache_count counter
            elasticsearch_indices_request_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_request_cache_evictions Evictions from request cache
            # TYPE elasticsearch_indices_request_cache_evictions counter
            elasticsearch_indices_request_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_request_cache_memory_size_bytes Request cache memory usage in bytes
            # TYPE elasticsearch_indices_request_cache_memory_size_bytes gauge
            elasticsearch_indices_request_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_request_miss_count Request miss count
            # TYPE elasticsearch_indices_request_miss_count counter
            elasticsearch_indices_request_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_fetch_time_seconds Total search fetch time in seconds
            # TYPE elasticsearch_indices_search_fetch_time_seconds counter
            elasticsearch_indices_search_fetch_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_fetch_total Total number of fetches
            # TYPE elasticsearch_indices_search_fetch_total counter
            elasticsearch_indices_search_fetch_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_query_time_seconds Total search query time in seconds
            # TYPE elasticsearch_indices_search_query_time_seconds counter
            elasticsearch_indices_search_query_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_query_total Total number of queries
            # TYPE elasticsearch_indices_search_query_total counter
            elasticsearch_indices_search_query_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_scroll_time_seconds Total scroll time in seconds
            # TYPE elasticsearch_indices_search_scroll_time_seconds counter
            elasticsearch_indices_search_scroll_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_scroll_total Total number of scrolls
            # TYPE elasticsearch_indices_search_scroll_total counter
            elasticsearch_indices_search_scroll_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_scroll_current Number of scroll operations currently running
            # TYPE elasticsearch_indices_search_scroll_current gauge
            elasticsearch_indices_search_scroll_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_suggest_time_seconds Total suggest time in seconds
            # TYPE elasticsearch_indices_search_suggest_time_seconds counter
            elasticsearch_indices_search_suggest_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_search_suggest_total Total number of suggests
            # TYPE elasticsearch_indices_search_suggest_total counter
            elasticsearch_indices_search_suggest_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_segments_count Count of index segments on this node
            # TYPE elasticsearch_indices_segments_count gauge
            elasticsearch_indices_segments_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 5
            # HELP elasticsearch_indices_segments_doc_values_memory_in_bytes Count of doc values memory
            # TYPE elasticsearch_indices_segments_doc_values_memory_in_bytes gauge
            elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 460
            # HELP elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes Count of fixed bit set
            # TYPE elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes gauge
            elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_segments_index_writer_memory_in_bytes Count of memory for index writer on this node
            # TYPE elasticsearch_indices_segments_index_writer_memory_in_bytes gauge
            elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_segments_memory_bytes Current memory size of segments in bytes
            # TYPE elasticsearch_indices_segments_memory_bytes gauge
            elasticsearch_indices_segments_memory_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 12940
            # HELP elasticsearch_indices_segments_norms_memory_in_bytes Count of memory used by norms
            # TYPE elasticsearch_indices_segments_norms_memory_in_bytes gauge
            elasticsearch_indices_segments_norms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 960
            # HELP elasticsearch_indices_segments_points_memory_in_bytes Point values memory usage in bytes
            # TYPE elasticsearch_indices_segments_points_memory_in_bytes gauge
            elasticsearch_indices_segments_points_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_segments_stored_fields_memory_in_bytes Count of stored fields memory
            # TYPE elasticsearch_indices_segments_stored_fields_memory_in_bytes gauge
            elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1560
            # HELP elasticsearch_indices_segments_term_vectors_memory_in_bytes Term vectors memory usage in bytes
            # TYPE elasticsearch_indices_segments_term_vectors_memory_in_bytes gauge
            elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_segments_terms_memory_in_bytes Count of terms in memory for this node
            # TYPE elasticsearch_indices_segments_terms_memory_in_bytes gauge
            elasticsearch_indices_segments_terms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 9960
            # HELP elasticsearch_indices_segments_version_map_memory_in_bytes Version map memory usage in bytes
            # TYPE elasticsearch_indices_segments_version_map_memory_in_bytes gauge
            elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_store_size_bytes Current size of stored index data in bytes
            # TYPE elasticsearch_indices_store_size_bytes gauge
            elasticsearch_indices_store_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 5721
            # HELP elasticsearch_indices_store_throttle_time_seconds_total Throttle time for index store in seconds
            # TYPE elasticsearch_indices_store_throttle_time_seconds_total counter
            elasticsearch_indices_store_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_indices_translog_operations Total translog operations
            # TYPE elasticsearch_indices_translog_operations counter
            elasticsearch_indices_translog_operations{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 5
            # HELP elasticsearch_indices_translog_size_in_bytes Total translog size in bytes
            # TYPE elasticsearch_indices_translog_size_in_bytes gauge
            elasticsearch_indices_translog_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1743
            # HELP elasticsearch_indices_warmer_time_seconds_total Total warmer time in seconds
            # TYPE elasticsearch_indices_warmer_time_seconds_total counter
            elasticsearch_indices_warmer_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0.001
            # HELP elasticsearch_indices_warmer_total Total warmer count
            # TYPE elasticsearch_indices_warmer_total counter
            elasticsearch_indices_warmer_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 35
            # HELP elasticsearch_jvm_buffer_pool_used_bytes JVM buffer currently used
            # TYPE elasticsearch_jvm_buffer_pool_used_bytes gauge
            elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="direct"} 2.52727869e+08
            elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="mapped"} 15007
            # HELP elasticsearch_jvm_gc_collection_seconds_count Count of JVM GC runs
            # TYPE elasticsearch_jvm_gc_collection_seconds_count counter
            elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="127.0.0.1",name="bVrN1Hx"} 1
            elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="127.0.0.1",name="bVrN1Hx"} 2
            # HELP elasticsearch_jvm_gc_collection_seconds_sum GC run time in seconds
            # TYPE elasticsearch_jvm_gc_collection_seconds_sum counter
            elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="127.0.0.1",name="bVrN1Hx"} 0.109
            elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="127.0.0.1",name="bVrN1Hx"} 0.143
            # HELP elasticsearch_jvm_memory_committed_bytes JVM memory currently committed by area
            # TYPE elasticsearch_jvm_memory_committed_bytes gauge
            elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 2.077753344e+09
            elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 7.5362304e+07
            # HELP elasticsearch_jvm_memory_max_bytes JVM memory max
            # TYPE elasticsearch_jvm_memory_max_bytes gauge
            elasticsearch_jvm_memory_max_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 2.077753344e+09
            # HELP elasticsearch_jvm_memory_pool_max_bytes JVM memory max by pool
            # TYPE elasticsearch_jvm_memory_pool_max_bytes counter
            elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="old"} 1.449590784e+09
            elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="survivor"} 6.9730304e+07
            elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="young"} 5.58432256e+08
            # HELP elasticsearch_jvm_memory_pool_peak_max_bytes JVM memory peak max by pool
            # TYPE elasticsearch_jvm_memory_pool_peak_max_bytes counter
            elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="old"} 1.449590784e+09
            elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="survivor"} 6.9730304e+07
            elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="young"} 5.58432256e+08
            # HELP elasticsearch_jvm_memory_pool_peak_used_bytes JVM memory peak used by pool
            # TYPE elasticsearch_jvm_memory_pool_peak_used_bytes counter
            elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="old"} 2.10051288e+08
            elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="survivor"} 6.9730304e+07
            elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="young"} 5.58432256e+08
            # HELP elasticsearch_jvm_memory_pool_used_bytes JVM memory currently used by pool
            # TYPE elasticsearch_jvm_memory_pool_used_bytes gauge
            elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="old"} 2.10051288e+08
            elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="survivor"} 6.9730304e+07
            elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",pool="young"} 5.3925336e+07
            # HELP elasticsearch_jvm_memory_used_bytes JVM memory currently used by area
            # TYPE elasticsearch_jvm_memory_used_bytes gauge
            elasticsearch_jvm_memory_used_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 3.33706928e+08
            elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 7.0212664e+07
            # HELP elasticsearch_jvm_uptime_seconds JVM process uptime in seconds
            # TYPE elasticsearch_jvm_uptime_seconds gauge
            elasticsearch_jvm_uptime_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="mapped"} 14.845
            # HELP elasticsearch_nodes_roles Node roles
            # TYPE elasticsearch_nodes_roles gauge
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="client"} 1
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data"} 1
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data_cold"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data_content"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data_frozen"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data_hot"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="data_warm"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="ingest"} 1
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="master"} 1
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="ml"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="remote_cluster_client"} 0
            elasticsearch_nodes_roles{cluster="elasticsearch",host="127.0.0.1",name="bVrN1Hx",node="bVrN1HxvQLy795ZLNg2XNw",role="transform"} 0
            # HELP elasticsearch_os_cpu_percent Percent CPU used by OS
            # TYPE elasticsearch_os_cpu_percent gauge
            elasticsearch_os_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 23
            # HELP elasticsearch_os_load1 Shortterm load average
            # TYPE elasticsearch_os_load1 gauge
            elasticsearch_os_load1{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 45.68
            # HELP elasticsearch_os_load15 Longterm load average
            # TYPE elasticsearch_os_load15 gauge
            elasticsearch_os_load15{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 96.01
            # HELP elasticsearch_os_load5 Midterm load average
            # TYPE elasticsearch_os_load5 gauge
            elasticsearch_os_load5{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 150.34
            # HELP elasticsearch_os_mem_actual_free_bytes Amount of free physical memory in bytes
            # TYPE elasticsearch_os_mem_actual_free_bytes gauge
            elasticsearch_os_mem_actual_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_os_mem_actual_used_bytes Amount of used physical memory in bytes
            # TYPE elasticsearch_os_mem_actual_used_bytes gauge
            elasticsearch_os_mem_actual_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_os_mem_free_bytes Amount of free physical memory in bytes
            # TYPE elasticsearch_os_mem_free_bytes gauge
            elasticsearch_os_mem_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 7.009173504e+09
            # HELP elasticsearch_os_mem_used_bytes Amount of used physical memory in bytes
            # TYPE elasticsearch_os_mem_used_bytes gauge
            elasticsearch_os_mem_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 2.6614063104e+10
            # HELP elasticsearch_process_cpu_percent Percent CPU used by process
            # TYPE elasticsearch_process_cpu_percent gauge
            elasticsearch_process_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 8
            # HELP elasticsearch_process_cpu_seconds_total Process CPU time in seconds
            # TYPE elasticsearch_process_cpu_seconds_total counter
            elasticsearch_process_cpu_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 14.51
            # HELP elasticsearch_process_max_files_descriptors Max file descriptors
            # TYPE elasticsearch_process_max_files_descriptors gauge
            elasticsearch_process_max_files_descriptors{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 1.048576e+06
            # HELP elasticsearch_process_mem_resident_size_bytes Resident memory in use by process in bytes
            # TYPE elasticsearch_process_mem_resident_size_bytes gauge
            elasticsearch_process_mem_resident_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_process_mem_share_size_bytes Shared memory in use by process in bytes
            # TYPE elasticsearch_process_mem_share_size_bytes gauge
            elasticsearch_process_mem_share_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_process_mem_virtual_size_bytes Total virtual memory used in bytes
            # TYPE elasticsearch_process_mem_virtual_size_bytes gauge
            elasticsearch_process_mem_virtual_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 8.293711872e+09
            # HELP elasticsearch_process_open_files_count Open file descriptors
            # TYPE elasticsearch_process_open_files_count gauge
            elasticsearch_process_open_files_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 308
            # HELP elasticsearch_thread_pool_active_count Thread Pool threads active
            # TYPE elasticsearch_thread_pool_active_count gauge
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 1
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_thread_pool_completed_count Thread Pool operations completed
            # TYPE elasticsearch_thread_pool_completed_count counter
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 5
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 38
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 5
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 2
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 31
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_thread_pool_largest_count Thread Pool largest threads count
            # TYPE elasticsearch_thread_pool_largest_count gauge
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 5
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 4
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 4
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 1
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 1
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_thread_pool_queue_count Thread Pool operations queued
            # TYPE elasticsearch_thread_pool_queue_count gauge
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_thread_pool_rejected_count Thread Pool operations rejected
            # TYPE elasticsearch_thread_pool_rejected_count counter
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_thread_pool_threads_count Thread Pool current threads count
            # TYPE elasticsearch_thread_pool_threads_count gauge
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="bulk"} 5
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_started"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="fetch_shard_store"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="flush"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="force_merge"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="generic"} 4
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="get"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="index"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="listener"} 4
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="management"} 1
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="refresh"} 1
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="search"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="snapshot"} 0
            elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx",type="warmer"} 0
            # HELP elasticsearch_transport_rx_packets_total Count of packets received
            # TYPE elasticsearch_transport_rx_packets_total counter
            elasticsearch_transport_rx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_transport_rx_size_bytes_total Total number of bytes received
            # TYPE elasticsearch_transport_rx_size_bytes_total counter
            elasticsearch_transport_rx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_transport_tx_packets_total Count of packets sent
            # TYPE elasticsearch_transport_tx_packets_total counter
            elasticsearch_transport_tx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
            # HELP elasticsearch_transport_tx_size_bytes_total Total number of bytes sent
            # TYPE elasticsearch_transport_tx_size_bytes_total counter
            elasticsearch_transport_tx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
`,
		},
		{
			name: "6.8.8",
			file: "../fixtures/nodestats/6.8.8.json",
			want: `# HELP elasticsearch_breakers_estimated_size_bytes Estimated size in bytes of breaker
						 # TYPE elasticsearch_breakers_estimated_size_bytes gauge
             elasticsearch_breakers_estimated_size_bytes{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 8490
             elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_estimated_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 8490
             elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_breakers_limit_size_bytes Limit size in bytes for breaker
             # TYPE elasticsearch_breakers_limit_size_bytes gauge
             elasticsearch_breakers_limit_size_bytes{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.073741824e+09
             elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 6.44245094e+08
             elasticsearch_breakers_limit_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.073741824e+09
             elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 7.51619276e+08
             elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 6.44245094e+08
             # HELP elasticsearch_breakers_overhead Overhead of circuit breakers
             # TYPE elasticsearch_breakers_overhead counter
             elasticsearch_breakers_overhead{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1
             elasticsearch_breakers_overhead{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.03
             elasticsearch_breakers_overhead{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1
             elasticsearch_breakers_overhead{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1
             elasticsearch_breakers_overhead{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1
             # HELP elasticsearch_breakers_tripped tripped for breaker
             # TYPE elasticsearch_breakers_tripped counter
             elasticsearch_breakers_tripped{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_tripped{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_tripped{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_tripped{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_breakers_tripped{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_filesystem_data_available_bytes Available space on block device in bytes
             # TYPE elasticsearch_filesystem_data_available_bytes gauge
             elasticsearch_filesystem_data_available_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="9_P7yui",path="/usr/share/elasticsearch/data/nodes/0"} 7.753281536e+10
             # HELP elasticsearch_filesystem_data_free_bytes Free space on block device in bytes
             # TYPE elasticsearch_filesystem_data_free_bytes gauge
             elasticsearch_filesystem_data_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="9_P7yui",path="/usr/share/elasticsearch/data/nodes/0"} 7.753281536e+10
             # HELP elasticsearch_filesystem_data_size_bytes Size of block device in bytes
             # TYPE elasticsearch_filesystem_data_size_bytes gauge
             elasticsearch_filesystem_data_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="9_P7yui",path="/usr/share/elasticsearch/data/nodes/0"} 4.76630163456e+11
             # HELP elasticsearch_indices_completion_size_in_bytes Completion in bytes
             # TYPE elasticsearch_indices_completion_size_in_bytes counter
             elasticsearch_indices_completion_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_docs Count of documents on this node
             # TYPE elasticsearch_indices_docs gauge
             elasticsearch_indices_docs{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_indices_docs_deleted Count of deleted documents on this node
             # TYPE elasticsearch_indices_docs_deleted gauge
             elasticsearch_indices_docs_deleted{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_fielddata_evictions Evictions from field data
             # TYPE elasticsearch_indices_fielddata_evictions counter
             elasticsearch_indices_fielddata_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_fielddata_memory_size_bytes Field data cache memory usage in bytes
             # TYPE elasticsearch_indices_fielddata_memory_size_bytes gauge
             elasticsearch_indices_fielddata_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_filter_cache_evictions Evictions from filter cache
             # TYPE elasticsearch_indices_filter_cache_evictions counter
             elasticsearch_indices_filter_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_filter_cache_memory_size_bytes Filter cache memory usage in bytes
             # TYPE elasticsearch_indices_filter_cache_memory_size_bytes gauge
             elasticsearch_indices_filter_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_flush_time_seconds Cumulative flush time in seconds
             # TYPE elasticsearch_indices_flush_time_seconds counter
             elasticsearch_indices_flush_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_flush_total Total flushes
             # TYPE elasticsearch_indices_flush_total counter
             elasticsearch_indices_flush_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_exists_time_seconds Total time get exists in seconds
             # TYPE elasticsearch_indices_get_exists_time_seconds counter
             elasticsearch_indices_get_exists_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_exists_total Total get exists operations
             # TYPE elasticsearch_indices_get_exists_total counter
             elasticsearch_indices_get_exists_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_missing_time_seconds Total time of get missing in seconds
             # TYPE elasticsearch_indices_get_missing_time_seconds counter
             elasticsearch_indices_get_missing_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_missing_total Total get missing
             # TYPE elasticsearch_indices_get_missing_total counter
             elasticsearch_indices_get_missing_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_time_seconds Total get time in seconds
             # TYPE elasticsearch_indices_get_time_seconds counter
             elasticsearch_indices_get_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_get_total Total get
             # TYPE elasticsearch_indices_get_total counter
             elasticsearch_indices_get_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_indexing_delete_time_seconds_total Total time indexing delete in seconds
             # TYPE elasticsearch_indices_indexing_delete_time_seconds_total counter
             elasticsearch_indices_indexing_delete_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_indexing_delete_total Total indexing deletes
             # TYPE elasticsearch_indices_indexing_delete_total counter
             elasticsearch_indices_indexing_delete_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_indexing_index_time_seconds_total Cumulative index time in seconds
             # TYPE elasticsearch_indices_indexing_index_time_seconds_total counter
             elasticsearch_indices_indexing_index_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0.038
             # HELP elasticsearch_indices_indexing_index_total Total index calls
             # TYPE elasticsearch_indices_indexing_index_total counter
             elasticsearch_indices_indexing_index_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_indices_indexing_is_throttled Indexing throttling
             # TYPE elasticsearch_indices_indexing_is_throttled gauge
             elasticsearch_indices_indexing_is_throttled{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_indexing_throttle_time_seconds_total Cumulative indexing throttling time
             # TYPE elasticsearch_indices_indexing_throttle_time_seconds_total counter
             elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_current Current merges
             # TYPE elasticsearch_indices_merges_current gauge
             elasticsearch_indices_merges_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_current_size_in_bytes Size of a current merges in bytes
             # TYPE elasticsearch_indices_merges_current_size_in_bytes gauge
             elasticsearch_indices_merges_current_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_docs_total Cumulative docs merged
             # TYPE elasticsearch_indices_merges_docs_total counter
             elasticsearch_indices_merges_docs_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_total Total merges
             # TYPE elasticsearch_indices_merges_total counter
             elasticsearch_indices_merges_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_total_size_bytes_total Total merge size in bytes
             # TYPE elasticsearch_indices_merges_total_size_bytes_total counter
             elasticsearch_indices_merges_total_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_total_throttled_time_seconds_total Total throttled time of merges in seconds
             # TYPE elasticsearch_indices_merges_total_throttled_time_seconds_total counter
             elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_merges_total_time_seconds_total Total time spent merging in seconds
             # TYPE elasticsearch_indices_merges_total_time_seconds_total counter
             elasticsearch_indices_merges_total_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_cache_size Query cache cache size
             # TYPE elasticsearch_indices_query_cache_cache_size gauge
             elasticsearch_indices_query_cache_cache_size{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_cache_total Query cache cache count
             # TYPE elasticsearch_indices_query_cache_cache_total counter
             elasticsearch_indices_query_cache_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_count Query cache count
             # TYPE elasticsearch_indices_query_cache_count counter
             elasticsearch_indices_query_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_evictions Evictions from query cache
             # TYPE elasticsearch_indices_query_cache_evictions counter
             elasticsearch_indices_query_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_memory_size_bytes Query cache memory usage in bytes
             # TYPE elasticsearch_indices_query_cache_memory_size_bytes gauge
             elasticsearch_indices_query_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_cache_total Query cache total count
             # TYPE elasticsearch_indices_query_cache_total counter
             elasticsearch_indices_query_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_query_miss_count Query miss count
             # TYPE elasticsearch_indices_query_miss_count counter
             elasticsearch_indices_query_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_refresh_external_time_seconds_total Total time spent external refreshing in seconds
             # TYPE elasticsearch_indices_refresh_external_time_seconds_total counter
             elasticsearch_indices_refresh_external_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_refresh_external_total Total external refreshes
             # TYPE elasticsearch_indices_refresh_external_total counter
             elasticsearch_indices_refresh_external_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_refresh_time_seconds_total Total time spent refreshing in seconds
             # TYPE elasticsearch_indices_refresh_time_seconds_total counter
             elasticsearch_indices_refresh_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0.103
             # HELP elasticsearch_indices_refresh_total Total refreshes
             # TYPE elasticsearch_indices_refresh_total counter
             elasticsearch_indices_refresh_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 65
             # HELP elasticsearch_indices_request_cache_count Request cache count
             # TYPE elasticsearch_indices_request_cache_count counter
             elasticsearch_indices_request_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_request_cache_evictions Evictions from request cache
             # TYPE elasticsearch_indices_request_cache_evictions counter
             elasticsearch_indices_request_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_request_cache_memory_size_bytes Request cache memory usage in bytes
             # TYPE elasticsearch_indices_request_cache_memory_size_bytes gauge
             elasticsearch_indices_request_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_request_miss_count Request miss count
             # TYPE elasticsearch_indices_request_miss_count counter
             elasticsearch_indices_request_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_fetch_time_seconds Total search fetch time in seconds
             # TYPE elasticsearch_indices_search_fetch_time_seconds counter
             elasticsearch_indices_search_fetch_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_fetch_total Total number of fetches
             # TYPE elasticsearch_indices_search_fetch_total counter
             elasticsearch_indices_search_fetch_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_query_time_seconds Total search query time in seconds
             # TYPE elasticsearch_indices_search_query_time_seconds counter
             elasticsearch_indices_search_query_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_query_total Total number of queries
             # TYPE elasticsearch_indices_search_query_total counter
             elasticsearch_indices_search_query_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_scroll_time_seconds Total scroll time in seconds
             # TYPE elasticsearch_indices_search_scroll_time_seconds counter
             elasticsearch_indices_search_scroll_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_scroll_total Total number of scrolls
             # TYPE elasticsearch_indices_search_scroll_total counter
             elasticsearch_indices_search_scroll_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_scroll_current Number of scroll operations currently running
             # TYPE elasticsearch_indices_search_scroll_current gauge
             elasticsearch_indices_search_scroll_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_suggest_time_seconds Total suggest time in seconds
             # TYPE elasticsearch_indices_search_suggest_time_seconds counter
             elasticsearch_indices_search_suggest_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_search_suggest_total Total number of suggests
             # TYPE elasticsearch_indices_search_suggest_total counter
             elasticsearch_indices_search_suggest_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_segments_count Count of index segments on this node
             # TYPE elasticsearch_indices_segments_count gauge
             elasticsearch_indices_segments_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_indices_segments_doc_values_memory_in_bytes Count of doc values memory
             # TYPE elasticsearch_indices_segments_doc_values_memory_in_bytes gauge
             elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 340
             # HELP elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes Count of fixed bit set
             # TYPE elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes gauge
             elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_segments_index_writer_memory_in_bytes Count of memory for index writer on this node
             # TYPE elasticsearch_indices_segments_index_writer_memory_in_bytes gauge
             elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_segments_memory_bytes Current memory size of segments in bytes
             # TYPE elasticsearch_indices_segments_memory_bytes gauge
             elasticsearch_indices_segments_memory_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 8490
             # HELP elasticsearch_indices_segments_norms_memory_in_bytes Count of memory used by norms
             # TYPE elasticsearch_indices_segments_norms_memory_in_bytes gauge
             elasticsearch_indices_segments_norms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 640
             # HELP elasticsearch_indices_segments_points_memory_in_bytes Point values memory usage in bytes
             # TYPE elasticsearch_indices_segments_points_memory_in_bytes gauge
             elasticsearch_indices_segments_points_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_indices_segments_stored_fields_memory_in_bytes Count of stored fields memory
             # TYPE elasticsearch_indices_segments_stored_fields_memory_in_bytes gauge
             elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1560
             # HELP elasticsearch_indices_segments_term_vectors_memory_in_bytes Term vectors memory usage in bytes
             # TYPE elasticsearch_indices_segments_term_vectors_memory_in_bytes gauge
             elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_segments_terms_memory_in_bytes Count of terms in memory for this node
             # TYPE elasticsearch_indices_segments_terms_memory_in_bytes gauge
             elasticsearch_indices_segments_terms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5945
             # HELP elasticsearch_indices_segments_version_map_memory_in_bytes Version map memory usage in bytes
             # TYPE elasticsearch_indices_segments_version_map_memory_in_bytes gauge
             elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_store_size_bytes Current size of stored index data in bytes
             # TYPE elasticsearch_indices_store_size_bytes gauge
             elasticsearch_indices_store_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 7261
             # HELP elasticsearch_indices_store_throttle_time_seconds_total Throttle time for index store in seconds
             # TYPE elasticsearch_indices_store_throttle_time_seconds_total counter
             elasticsearch_indices_store_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_translog_operations Total translog operations
             # TYPE elasticsearch_indices_translog_operations counter
             elasticsearch_indices_translog_operations{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_indices_translog_size_in_bytes Total translog size in bytes
             # TYPE elasticsearch_indices_translog_size_in_bytes gauge
             elasticsearch_indices_translog_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 3753
             # HELP elasticsearch_indices_warmer_time_seconds_total Total warmer time in seconds
             # TYPE elasticsearch_indices_warmer_time_seconds_total counter
             elasticsearch_indices_warmer_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_indices_warmer_total Total warmer count
             # TYPE elasticsearch_indices_warmer_total counter
             elasticsearch_indices_warmer_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 35
             # HELP elasticsearch_jvm_buffer_pool_used_bytes JVM buffer currently used
             # TYPE elasticsearch_jvm_buffer_pool_used_bytes gauge
             elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="direct"} 1.68849056e+08
             elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="mapped"} 15179
             # HELP elasticsearch_jvm_gc_collection_seconds_count Count of JVM GC runs
             # TYPE elasticsearch_jvm_gc_collection_seconds_count counter
             elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="172.17.0.2",name="9_P7yui"} 5
             # HELP elasticsearch_jvm_gc_collection_seconds_sum GC run time in seconds
             # TYPE elasticsearch_jvm_gc_collection_seconds_sum counter
             elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="172.17.0.2",name="9_P7yui"} 0
             elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="172.17.0.2",name="9_P7yui"} 0.08
             # HELP elasticsearch_jvm_memory_committed_bytes JVM memory currently committed by area
             # TYPE elasticsearch_jvm_memory_committed_bytes gauge
             elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.073741824e+09
             elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.179648e+08
             # HELP elasticsearch_jvm_memory_max_bytes JVM memory max
             # TYPE elasticsearch_jvm_memory_max_bytes gauge
             elasticsearch_jvm_memory_max_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.073741824e+09
             # HELP elasticsearch_jvm_memory_pool_max_bytes JVM memory max by pool
             # TYPE elasticsearch_jvm_memory_pool_max_bytes counter
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="old"} 1.073741824e+09
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="survivor"} 0
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="young"} 0
             # HELP elasticsearch_jvm_memory_pool_peak_max_bytes JVM memory peak max by pool
             # TYPE elasticsearch_jvm_memory_pool_peak_max_bytes counter
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="old"} 1.073741824e+09
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="survivor"} 0
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="young"} 0
             # HELP elasticsearch_jvm_memory_pool_peak_used_bytes JVM memory peak used by pool
             # TYPE elasticsearch_jvm_memory_pool_peak_used_bytes counter
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="old"} 2.55827968e+08
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="survivor"} 4.766816e+07
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="young"} 5.59417344e+08
             # HELP elasticsearch_jvm_memory_pool_used_bytes JVM memory currently used by pool
             # TYPE elasticsearch_jvm_memory_pool_used_bytes gauge
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="old"} 2.55827968e+08
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="survivor"} 1.1010048e+07
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pool="young"} 3.93216e+08
             # HELP elasticsearch_jvm_memory_used_bytes JVM memory currently used by area
             # TYPE elasticsearch_jvm_memory_used_bytes gauge
             elasticsearch_jvm_memory_used_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 6.60054016e+08
             elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.08594112e+08
             # HELP elasticsearch_jvm_uptime_seconds JVM process uptime in seconds
             # TYPE elasticsearch_jvm_uptime_seconds gauge
             elasticsearch_jvm_uptime_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="mapped"} 16.456
             # HELP elasticsearch_nodes_roles Node roles
             # TYPE elasticsearch_nodes_roles gauge
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="client"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data_cold"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data_content"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data_frozen"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data_hot"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="data_warm"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="ingest"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="master"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="ml"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="remote_cluster_client"} 0
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="9_P7yui",node="9_P7yuiySjG7OAN6NRbBRA",role="transform"} 0
             # HELP elasticsearch_os_cpu_percent Percent CPU used by OS
             # TYPE elasticsearch_os_cpu_percent gauge
             elasticsearch_os_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 30
             # HELP elasticsearch_os_load1 Shortterm load average
             # TYPE elasticsearch_os_load1 gauge
             elasticsearch_os_load1{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 27.55
             # HELP elasticsearch_os_load15 Longterm load average
             # TYPE elasticsearch_os_load15 gauge
             elasticsearch_os_load15{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 92.65
             # HELP elasticsearch_os_load5 Midterm load average
             # TYPE elasticsearch_os_load5 gauge
             elasticsearch_os_load5{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 134.28
             # HELP elasticsearch_os_mem_actual_free_bytes Amount of free physical memory in bytes
             # TYPE elasticsearch_os_mem_actual_free_bytes gauge
             elasticsearch_os_mem_actual_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_os_mem_actual_used_bytes Amount of used physical memory in bytes
             # TYPE elasticsearch_os_mem_actual_used_bytes gauge
             elasticsearch_os_mem_actual_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_os_mem_free_bytes Amount of free physical memory in bytes
             # TYPE elasticsearch_os_mem_free_bytes gauge
             elasticsearch_os_mem_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 7.651008512e+09
             # HELP elasticsearch_os_mem_used_bytes Amount of used physical memory in bytes
             # TYPE elasticsearch_os_mem_used_bytes gauge
             elasticsearch_os_mem_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 2.5972228096e+10
             # HELP elasticsearch_process_cpu_percent Percent CPU used by process
             # TYPE elasticsearch_process_cpu_percent gauge
             elasticsearch_process_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 17
             # HELP elasticsearch_process_cpu_seconds_total Process CPU time in seconds
             # TYPE elasticsearch_process_cpu_seconds_total counter
             elasticsearch_process_cpu_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 32.81
             # HELP elasticsearch_process_max_files_descriptors Max file descriptors
             # TYPE elasticsearch_process_max_files_descriptors gauge
             elasticsearch_process_max_files_descriptors{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 1.048576e+06
             # HELP elasticsearch_process_mem_resident_size_bytes Resident memory in use by process in bytes
             # TYPE elasticsearch_process_mem_resident_size_bytes gauge
             elasticsearch_process_mem_resident_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_process_mem_share_size_bytes Shared memory in use by process in bytes
             # TYPE elasticsearch_process_mem_share_size_bytes gauge
             elasticsearch_process_mem_share_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_process_mem_virtual_size_bytes Total virtual memory used in bytes
             # TYPE elasticsearch_process_mem_virtual_size_bytes gauge
             elasticsearch_process_mem_virtual_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 7.269961728e+09
             # HELP elasticsearch_process_open_files_count Open file descriptors
             # TYPE elasticsearch_process_open_files_count gauge
             elasticsearch_process_open_files_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 355
             # HELP elasticsearch_thread_pool_active_count Thread Pool threads active
             # TYPE elasticsearch_thread_pool_active_count gauge
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 1
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 0
             # HELP elasticsearch_thread_pool_completed_count Thread Pool operations completed
             # TYPE elasticsearch_thread_pool_completed_count counter
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 87
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 5
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 5
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 1
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 32
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 5
             # HELP elasticsearch_thread_pool_largest_count Thread Pool largest threads count
             # TYPE elasticsearch_thread_pool_largest_count gauge
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 5
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 4
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 2
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 1
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 1
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 5
             # HELP elasticsearch_thread_pool_queue_count Thread Pool operations queued
             # TYPE elasticsearch_thread_pool_queue_count gauge
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 0
             # HELP elasticsearch_thread_pool_rejected_count Thread Pool operations rejected
             # TYPE elasticsearch_thread_pool_rejected_count counter
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 0
             # HELP elasticsearch_thread_pool_threads_count Thread Pool current threads count
             # TYPE elasticsearch_thread_pool_threads_count gauge
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="analyze"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ccr"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="flush"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="force_merge"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="generic"} 5
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="get"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="index"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="listener"} 4
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="management"} 2
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_autodetect"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_datafeed"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="ml_utility"} 1
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="refresh"} 1
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="rollup_indexing"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="search_throttled"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="security-token-key"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="snapshot"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="warmer"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="watcher"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",type="write"} 5
             # HELP elasticsearch_transport_rx_packets_total Count of packets received
             # TYPE elasticsearch_transport_rx_packets_total counter
             elasticsearch_transport_rx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_transport_rx_size_bytes_total Total number of bytes received
             # TYPE elasticsearch_transport_rx_size_bytes_total counter
             elasticsearch_transport_rx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_transport_tx_packets_total Count of packets sent
             # TYPE elasticsearch_transport_tx_packets_total counter
             elasticsearch_transport_tx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             # HELP elasticsearch_transport_tx_size_bytes_total Total number of bytes sent
             # TYPE elasticsearch_transport_tx_size_bytes_total counter
             elasticsearch_transport_tx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
             `,
		},
		{
			name: "7.13.1",
			file: "../fixtures/nodestats/7.13.1.json",
			want: `# HELP elasticsearch_breakers_estimated_size_bytes Estimated size in bytes of breaker
             # TYPE elasticsearch_breakers_estimated_size_bytes gauge
             elasticsearch_breakers_estimated_size_bytes{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 9380
             elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_estimated_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_estimated_size_bytes{breaker="model_inference",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.56194432e+08
             elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_breakers_limit_size_bytes Limit size in bytes for breaker
             # TYPE elasticsearch_breakers_limit_size_bytes gauge
             elasticsearch_breakers_limit_size_bytes{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 7.88529152e+08
             elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 3.1541166e+08
             elasticsearch_breakers_limit_size_bytes{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 7.88529152e+08
             elasticsearch_breakers_limit_size_bytes{breaker="model_inference",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 3.94264576e+08
             elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 7.49102694e+08
             elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 4.73117491e+08
             # HELP elasticsearch_breakers_overhead Overhead of circuit breakers
             # TYPE elasticsearch_breakers_overhead counter
             elasticsearch_breakers_overhead{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1
             elasticsearch_breakers_overhead{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.03
             elasticsearch_breakers_overhead{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 2
             elasticsearch_breakers_overhead{breaker="model_inference",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1
             elasticsearch_breakers_overhead{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1
             elasticsearch_breakers_overhead{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1
             # HELP elasticsearch_breakers_tripped tripped for breaker
             # TYPE elasticsearch_breakers_tripped counter
             elasticsearch_breakers_tripped{breaker="accounting",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_tripped{breaker="fielddata",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_tripped{breaker="in_flight_requests",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_tripped{breaker="model_inference",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_tripped{breaker="parent",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_breakers_tripped{breaker="request",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_filesystem_data_available_bytes Available space on block device in bytes
             # TYPE elasticsearch_filesystem_data_available_bytes gauge
             elasticsearch_filesystem_data_available_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="aaf5a8a0bceb",path="/usr/share/elasticsearch/data/nodes/0"} 6.3425642496e+10
             # HELP elasticsearch_filesystem_data_free_bytes Free space on block device in bytes
             # TYPE elasticsearch_filesystem_data_free_bytes gauge
             elasticsearch_filesystem_data_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="aaf5a8a0bceb",path="/usr/share/elasticsearch/data/nodes/0"} 6.3425642496e+10
             # HELP elasticsearch_filesystem_data_size_bytes Size of block device in bytes
             # TYPE elasticsearch_filesystem_data_size_bytes gauge
             elasticsearch_filesystem_data_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",mount="/ (overlay)",name="aaf5a8a0bceb",path="/usr/share/elasticsearch/data/nodes/0"} 4.76630163456e+11
             # HELP elasticsearch_indexing_pressure_current_all_in_bytes Memory consumed, in bytes, by indexing requests in the coordinating, primary, or replica stage.
             # TYPE elasticsearch_indexing_pressure_current_all_in_bytes gauge
             elasticsearch_indexing_pressure_current_all_in_bytes{cluster="elasticsearch",host="172.17.0.2",indexing_pressure="memory",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indexing_pressure_limit_in_bytes Configured memory limit, in bytes, for the indexing requests
             # TYPE elasticsearch_indexing_pressure_limit_in_bytes gauge
             elasticsearch_indexing_pressure_limit_in_bytes{cluster="elasticsearch",host="172.17.0.2",indexing_pressure="memory",name="aaf5a8a0bceb"} 7.8852915e+07
             # HELP elasticsearch_indices_completion_size_in_bytes Completion in bytes
             # TYPE elasticsearch_indices_completion_size_in_bytes counter
             elasticsearch_indices_completion_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_docs Count of documents on this node
             # TYPE elasticsearch_indices_docs gauge
             elasticsearch_indices_docs{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 5
             # HELP elasticsearch_indices_docs_deleted Count of deleted documents on this node
             # TYPE elasticsearch_indices_docs_deleted gauge
             elasticsearch_indices_docs_deleted{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_fielddata_evictions Evictions from field data
             # TYPE elasticsearch_indices_fielddata_evictions counter
             elasticsearch_indices_fielddata_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_fielddata_memory_size_bytes Field data cache memory usage in bytes
             # TYPE elasticsearch_indices_fielddata_memory_size_bytes gauge
             elasticsearch_indices_fielddata_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_filter_cache_evictions Evictions from filter cache
             # TYPE elasticsearch_indices_filter_cache_evictions counter
             elasticsearch_indices_filter_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_filter_cache_memory_size_bytes Filter cache memory usage in bytes
             # TYPE elasticsearch_indices_filter_cache_memory_size_bytes gauge
             elasticsearch_indices_filter_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_flush_time_seconds Cumulative flush time in seconds
             # TYPE elasticsearch_indices_flush_time_seconds counter
             elasticsearch_indices_flush_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_flush_total Total flushes
             # TYPE elasticsearch_indices_flush_total counter
             elasticsearch_indices_flush_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_exists_time_seconds Total time get exists in seconds
             # TYPE elasticsearch_indices_get_exists_time_seconds counter
             elasticsearch_indices_get_exists_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_exists_total Total get exists operations
             # TYPE elasticsearch_indices_get_exists_total counter
             elasticsearch_indices_get_exists_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_missing_time_seconds Total time of get missing in seconds
             # TYPE elasticsearch_indices_get_missing_time_seconds counter
             elasticsearch_indices_get_missing_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_missing_total Total get missing
             # TYPE elasticsearch_indices_get_missing_total counter
             elasticsearch_indices_get_missing_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_time_seconds Total get time in seconds
             # TYPE elasticsearch_indices_get_time_seconds counter
             elasticsearch_indices_get_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_get_total Total get
             # TYPE elasticsearch_indices_get_total counter
             elasticsearch_indices_get_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_indexing_delete_time_seconds_total Total time indexing delete in seconds
             # TYPE elasticsearch_indices_indexing_delete_time_seconds_total counter
             elasticsearch_indices_indexing_delete_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_indexing_delete_total Total indexing deletes
             # TYPE elasticsearch_indices_indexing_delete_total counter
             elasticsearch_indices_indexing_delete_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_indexing_index_time_seconds_total Cumulative index time in seconds
             # TYPE elasticsearch_indices_indexing_index_time_seconds_total counter
             elasticsearch_indices_indexing_index_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0.014
             # HELP elasticsearch_indices_indexing_index_total Total index calls
             # TYPE elasticsearch_indices_indexing_index_total counter
             elasticsearch_indices_indexing_index_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 5
             # HELP elasticsearch_indices_indexing_is_throttled Indexing throttling
             # TYPE elasticsearch_indices_indexing_is_throttled gauge
             elasticsearch_indices_indexing_is_throttled{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_indexing_throttle_time_seconds_total Cumulative indexing throttling time
             # TYPE elasticsearch_indices_indexing_throttle_time_seconds_total counter
             elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_current Current merges
             # TYPE elasticsearch_indices_merges_current gauge
             elasticsearch_indices_merges_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_current_size_in_bytes Size of a current merges in bytes
             # TYPE elasticsearch_indices_merges_current_size_in_bytes gauge
             elasticsearch_indices_merges_current_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_docs_total Cumulative docs merged
             # TYPE elasticsearch_indices_merges_docs_total counter
             elasticsearch_indices_merges_docs_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_total Total merges
             # TYPE elasticsearch_indices_merges_total counter
             elasticsearch_indices_merges_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_total_size_bytes_total Total merge size in bytes
             # TYPE elasticsearch_indices_merges_total_size_bytes_total counter
             elasticsearch_indices_merges_total_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_total_throttled_time_seconds_total Total throttled time of merges in seconds
             # TYPE elasticsearch_indices_merges_total_throttled_time_seconds_total counter
             elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_merges_total_time_seconds_total Total time spent merging in seconds
             # TYPE elasticsearch_indices_merges_total_time_seconds_total counter
             elasticsearch_indices_merges_total_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_cache_size Query cache cache size
             # TYPE elasticsearch_indices_query_cache_cache_size gauge
             elasticsearch_indices_query_cache_cache_size{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_cache_total Query cache cache count
             # TYPE elasticsearch_indices_query_cache_cache_total counter
             elasticsearch_indices_query_cache_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_count Query cache count
             # TYPE elasticsearch_indices_query_cache_count counter
             elasticsearch_indices_query_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_evictions Evictions from query cache
             # TYPE elasticsearch_indices_query_cache_evictions counter
             elasticsearch_indices_query_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_memory_size_bytes Query cache memory usage in bytes
             # TYPE elasticsearch_indices_query_cache_memory_size_bytes gauge
             elasticsearch_indices_query_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_cache_total Query cache total count
             # TYPE elasticsearch_indices_query_cache_total counter
             elasticsearch_indices_query_cache_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_query_miss_count Query miss count
             # TYPE elasticsearch_indices_query_miss_count counter
             elasticsearch_indices_query_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_refresh_external_time_seconds_total Total time spent external refreshing in seconds
             # TYPE elasticsearch_indices_refresh_external_time_seconds_total counter
             elasticsearch_indices_refresh_external_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0.15
             # HELP elasticsearch_indices_refresh_external_total Total external refreshes
             # TYPE elasticsearch_indices_refresh_external_total counter
             elasticsearch_indices_refresh_external_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 17
             # HELP elasticsearch_indices_refresh_time_seconds_total Total time spent refreshing in seconds
             # TYPE elasticsearch_indices_refresh_time_seconds_total counter
             elasticsearch_indices_refresh_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0.148
             # HELP elasticsearch_indices_refresh_total Total refreshes
             # TYPE elasticsearch_indices_refresh_total counter
             elasticsearch_indices_refresh_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 17
             # HELP elasticsearch_indices_request_cache_count Request cache count
             # TYPE elasticsearch_indices_request_cache_count counter
             elasticsearch_indices_request_cache_count{cache="hit",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_request_cache_evictions Evictions from request cache
             # TYPE elasticsearch_indices_request_cache_evictions counter
             elasticsearch_indices_request_cache_evictions{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_request_cache_memory_size_bytes Request cache memory usage in bytes
             # TYPE elasticsearch_indices_request_cache_memory_size_bytes gauge
             elasticsearch_indices_request_cache_memory_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_request_miss_count Request miss count
             # TYPE elasticsearch_indices_request_miss_count counter
             elasticsearch_indices_request_miss_count{cache="miss",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_fetch_time_seconds Total search fetch time in seconds
             # TYPE elasticsearch_indices_search_fetch_time_seconds counter
             elasticsearch_indices_search_fetch_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_fetch_total Total number of fetches
             # TYPE elasticsearch_indices_search_fetch_total counter
             elasticsearch_indices_search_fetch_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_query_time_seconds Total search query time in seconds
             # TYPE elasticsearch_indices_search_query_time_seconds counter
             elasticsearch_indices_search_query_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_query_total Total number of queries
             # TYPE elasticsearch_indices_search_query_total counter
             elasticsearch_indices_search_query_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_scroll_time_seconds Total scroll time in seconds
             # TYPE elasticsearch_indices_search_scroll_time_seconds counter
             elasticsearch_indices_search_scroll_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_scroll_total Total number of scrolls
             # TYPE elasticsearch_indices_search_scroll_total counter
             elasticsearch_indices_search_scroll_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_scroll_current Number of scroll operations currently running
             # TYPE elasticsearch_indices_search_scroll_current gauge
             elasticsearch_indices_search_scroll_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_suggest_time_seconds Total suggest time in seconds
             # TYPE elasticsearch_indices_search_suggest_time_seconds counter
             elasticsearch_indices_search_suggest_time_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_search_suggest_total Total number of suggests
             # TYPE elasticsearch_indices_search_suggest_total counter
             elasticsearch_indices_search_suggest_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_segments_count Count of index segments on this node
             # TYPE elasticsearch_indices_segments_count gauge
             elasticsearch_indices_segments_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 5
             # HELP elasticsearch_indices_segments_doc_values_memory_in_bytes Count of doc values memory
             # TYPE elasticsearch_indices_segments_doc_values_memory_in_bytes gauge
             elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 380
             # HELP elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes Count of fixed bit set
             # TYPE elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes gauge
             elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_segments_index_writer_memory_in_bytes Count of memory for index writer on this node
             # TYPE elasticsearch_indices_segments_index_writer_memory_in_bytes gauge
             elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_segments_memory_bytes Current memory size of segments in bytes
             # TYPE elasticsearch_indices_segments_memory_bytes gauge
             elasticsearch_indices_segments_memory_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 9380
             # HELP elasticsearch_indices_segments_norms_memory_in_bytes Count of memory used by norms
             # TYPE elasticsearch_indices_segments_norms_memory_in_bytes gauge
             elasticsearch_indices_segments_norms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 640
             # HELP elasticsearch_indices_segments_points_memory_in_bytes Point values memory usage in bytes
             # TYPE elasticsearch_indices_segments_points_memory_in_bytes gauge
             elasticsearch_indices_segments_points_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_segments_stored_fields_memory_in_bytes Count of stored fields memory
             # TYPE elasticsearch_indices_segments_stored_fields_memory_in_bytes gauge
             elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 2440
             # HELP elasticsearch_indices_segments_term_vectors_memory_in_bytes Term vectors memory usage in bytes
             # TYPE elasticsearch_indices_segments_term_vectors_memory_in_bytes gauge
             elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_segments_terms_memory_in_bytes Count of terms in memory for this node
             # TYPE elasticsearch_indices_segments_terms_memory_in_bytes gauge
             elasticsearch_indices_segments_terms_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 5920
             # HELP elasticsearch_indices_segments_version_map_memory_in_bytes Version map memory usage in bytes
             # TYPE elasticsearch_indices_segments_version_map_memory_in_bytes gauge
             elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_store_size_bytes Current size of stored index data in bytes
             # TYPE elasticsearch_indices_store_size_bytes gauge
             elasticsearch_indices_store_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 22296
             # HELP elasticsearch_indices_store_throttle_time_seconds_total Throttle time for index store in seconds
             # TYPE elasticsearch_indices_store_throttle_time_seconds_total counter
             elasticsearch_indices_store_throttle_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_translog_operations Total translog operations
             # TYPE elasticsearch_indices_translog_operations counter
             elasticsearch_indices_translog_operations{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 5
             # HELP elasticsearch_indices_translog_size_in_bytes Total translog size in bytes
             # TYPE elasticsearch_indices_translog_size_in_bytes gauge
             elasticsearch_indices_translog_size_in_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 773
             # HELP elasticsearch_indices_warmer_time_seconds_total Total warmer time in seconds
             # TYPE elasticsearch_indices_warmer_time_seconds_total counter
             elasticsearch_indices_warmer_time_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_indices_warmer_total Total warmer count
             # TYPE elasticsearch_indices_warmer_total counter
             elasticsearch_indices_warmer_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 11
             # HELP elasticsearch_jvm_buffer_pool_used_bytes JVM buffer currently used
             # TYPE elasticsearch_jvm_buffer_pool_used_bytes gauge
             elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="direct"} 8.811046e+06
             elasticsearch_jvm_buffer_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="mapped"} 16868
             # HELP elasticsearch_jvm_gc_collection_seconds_count Count of JVM GC runs
             # TYPE elasticsearch_jvm_gc_collection_seconds_count counter
             elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_jvm_gc_collection_seconds_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="172.17.0.2",name="aaf5a8a0bceb"} 11
             # HELP elasticsearch_jvm_gc_collection_seconds_sum GC run time in seconds
             # TYPE elasticsearch_jvm_gc_collection_seconds_sum counter
             elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             elasticsearch_jvm_gc_collection_seconds_sum{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="172.17.0.2",name="aaf5a8a0bceb"} 0.113
             # HELP elasticsearch_jvm_memory_committed_bytes JVM memory currently committed by area
             # TYPE elasticsearch_jvm_memory_committed_bytes gauge
             elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 7.88529152e+08
             elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.42606336e+08
             # HELP elasticsearch_jvm_memory_max_bytes JVM memory max
             # TYPE elasticsearch_jvm_memory_max_bytes gauge
             elasticsearch_jvm_memory_max_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 7.88529152e+08
             # HELP elasticsearch_jvm_memory_pool_max_bytes JVM memory max by pool
             # TYPE elasticsearch_jvm_memory_pool_max_bytes counter
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="old"} 7.88529152e+08
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="survivor"} 0
             elasticsearch_jvm_memory_pool_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="young"} 0
             # HELP elasticsearch_jvm_memory_pool_peak_max_bytes JVM memory peak max by pool
             # TYPE elasticsearch_jvm_memory_pool_peak_max_bytes counter
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="old"} 7.88529152e+08
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="survivor"} 0
             elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="young"} 0
             # HELP elasticsearch_jvm_memory_pool_peak_used_bytes JVM memory peak used by pool
             # TYPE elasticsearch_jvm_memory_pool_peak_used_bytes counter
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="old"} 7.1059968e+07
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="survivor"} 5.4525952e+07
             elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="young"} 4.65567744e+08
             # HELP elasticsearch_jvm_memory_pool_used_bytes JVM memory currently used by pool
             # TYPE elasticsearch_jvm_memory_pool_used_bytes gauge
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="old"} 7.1059968e+07
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="survivor"} 3.0608512e+07
             elasticsearch_jvm_memory_pool_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pool="young"} 5.4525952e+07
             # HELP elasticsearch_jvm_memory_used_bytes JVM memory currently used by area
             # TYPE elasticsearch_jvm_memory_used_bytes gauge
             elasticsearch_jvm_memory_used_bytes{area="heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.56194432e+08
             elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.39526472e+08
             # HELP elasticsearch_jvm_uptime_seconds JVM process uptime in seconds
             # TYPE elasticsearch_jvm_uptime_seconds gauge
             elasticsearch_jvm_uptime_seconds{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="mapped"} 21.844
             # HELP elasticsearch_nodes_roles Node roles
             # TYPE elasticsearch_nodes_roles gauge
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="client"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data_cold"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data_content"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data_frozen"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data_hot"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="data_warm"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="ingest"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="master"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="ml"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="remote_cluster_client"} 1
             elasticsearch_nodes_roles{cluster="elasticsearch",host="172.17.0.2",name="aaf5a8a0bceb",node="byoDEtBRSRGZyMKaIpmhCQ",role="transform"} 1
             # HELP elasticsearch_os_cpu_percent Percent CPU used by OS
             # TYPE elasticsearch_os_cpu_percent gauge
             elasticsearch_os_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 37
             # HELP elasticsearch_os_load1 Shortterm load average
             # TYPE elasticsearch_os_load1 gauge
             elasticsearch_os_load1{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 2.74
             # HELP elasticsearch_os_load15 Longterm load average
             # TYPE elasticsearch_os_load15 gauge
             elasticsearch_os_load15{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 70.55
             # HELP elasticsearch_os_load5 Midterm load average
             # TYPE elasticsearch_os_load5 gauge
             elasticsearch_os_load5{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 44.07
             # HELP elasticsearch_os_mem_actual_free_bytes Amount of free physical memory in bytes
             # TYPE elasticsearch_os_mem_actual_free_bytes gauge
             elasticsearch_os_mem_actual_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_os_mem_actual_used_bytes Amount of used physical memory in bytes
             # TYPE elasticsearch_os_mem_actual_used_bytes gauge
             elasticsearch_os_mem_actual_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_os_mem_free_bytes Amount of free physical memory in bytes
             # TYPE elasticsearch_os_mem_free_bytes gauge
             elasticsearch_os_mem_free_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.24007424e+10
             # HELP elasticsearch_os_mem_used_bytes Amount of used physical memory in bytes
             # TYPE elasticsearch_os_mem_used_bytes gauge
             elasticsearch_os_mem_used_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 2.1222490112e+10
             # HELP elasticsearch_process_cpu_percent Percent CPU used by process
             # TYPE elasticsearch_process_cpu_percent gauge
             elasticsearch_process_cpu_percent{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 19
             # HELP elasticsearch_process_cpu_seconds_total Process CPU time in seconds
             # TYPE elasticsearch_process_cpu_seconds_total counter
             elasticsearch_process_cpu_seconds_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 50.16
             # HELP elasticsearch_process_max_files_descriptors Max file descriptors
             # TYPE elasticsearch_process_max_files_descriptors gauge
             elasticsearch_process_max_files_descriptors{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 1.048576e+06
             # HELP elasticsearch_process_mem_resident_size_bytes Resident memory in use by process in bytes
             # TYPE elasticsearch_process_mem_resident_size_bytes gauge
             elasticsearch_process_mem_resident_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_process_mem_share_size_bytes Shared memory in use by process in bytes
             # TYPE elasticsearch_process_mem_share_size_bytes gauge
             elasticsearch_process_mem_share_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_process_mem_virtual_size_bytes Total virtual memory used in bytes
             # TYPE elasticsearch_process_mem_virtual_size_bytes gauge
             elasticsearch_process_mem_virtual_size_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 6.819479552e+09
             # HELP elasticsearch_process_open_files_count Open file descriptors
             # TYPE elasticsearch_process_open_files_count gauge
             elasticsearch_process_open_files_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 314
             # HELP elasticsearch_thread_pool_active_count Thread Pool threads active
             # TYPE elasticsearch_thread_pool_active_count gauge
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 1
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_active_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 0
             # HELP elasticsearch_thread_pool_completed_count Thread Pool operations completed
             # TYPE elasticsearch_thread_pool_completed_count counter
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 406
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 9
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 12
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 36
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_completed_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 9
             # HELP elasticsearch_thread_pool_largest_count Thread Pool largest threads count
             # TYPE elasticsearch_thread_pool_largest_count gauge
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 7
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 2
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 1
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 1
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_largest_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 8
             # HELP elasticsearch_thread_pool_queue_count Thread Pool operations queued
             # TYPE elasticsearch_thread_pool_queue_count gauge
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_queue_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 0
             # HELP elasticsearch_thread_pool_rejected_count Thread Pool operations rejected
             # TYPE elasticsearch_thread_pool_rejected_count counter
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_rejected_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 0
             # HELP elasticsearch_thread_pool_threads_count Thread Pool current threads count
             # TYPE elasticsearch_thread_pool_threads_count gauge
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="analyze"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ccr"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_started"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="fetch_shard_store"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="flush"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="force_merge"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="generic"} 7
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="get"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="listener"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="management"} 2
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_datafeed"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_job_comms"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="ml_utility"} 1
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="refresh"} 1
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="rollup_indexing"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="search_throttled"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_fetch_async"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="searchable_snapshots_cache_prewarming"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-crypto"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="security-token-key"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="snapshot"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_read"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="system_write"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="transform_indexing"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="warmer"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="watcher"} 0
             elasticsearch_thread_pool_threads_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",type="write"} 8
             # HELP elasticsearch_transport_rx_packets_total Count of packets received
             # TYPE elasticsearch_transport_rx_packets_total counter
             elasticsearch_transport_rx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_transport_rx_size_bytes_total Total number of bytes received
             # TYPE elasticsearch_transport_rx_size_bytes_total counter
             elasticsearch_transport_rx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_transport_tx_packets_total Count of packets sent
             # TYPE elasticsearch_transport_tx_packets_total counter
             elasticsearch_transport_tx_packets_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
             # HELP elasticsearch_transport_tx_size_bytes_total Total number of bytes sent
             # TYPE elasticsearch_transport_tx_size_bytes_total counter
             elasticsearch_transport_tx_size_bytes_total{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
`,
		},
		{
			name: "9.4.10",
			file: "../fixtures/nodestats/9.4.10.json",
			want: `
				# HELP elasticsearch_breakers_estimated_size_bytes Estimated size in bytes of breaker
				# TYPE elasticsearch_breakers_estimated_size_bytes gauge
				elasticsearch_breakers_estimated_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.7263752e+07
				elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.6494456e+07
				elasticsearch_breakers_estimated_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.684512e+07
				elasticsearch_breakers_estimated_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.532319e+06
				elasticsearch_breakers_estimated_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1109
				elasticsearch_breakers_estimated_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 890
				elasticsearch_breakers_estimated_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.5752683424e+10
				elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.3799817808e+10
				elasticsearch_breakers_estimated_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.9903034176e+10
				elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_estimated_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 7600
				# HELP elasticsearch_breakers_limit_size_bytes Limit size in bytes for breaker
				# TYPE elasticsearch_breakers_limit_size_bytes gauge
				elasticsearch_breakers_limit_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.3314398617e+10
				elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.3314398617e+10
				elasticsearch_breakers_limit_size_bytes{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.3314398617e+10
				elasticsearch_breakers_limit_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.3285996544e+10
				elasticsearch_breakers_limit_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.3285996544e+10
				elasticsearch_breakers_limit_size_bytes{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.3285996544e+10
				elasticsearch_breakers_limit_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.6642998272e+10
				elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.1621696716e+10
				elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.1621696716e+10
				elasticsearch_breakers_limit_size_bytes{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.1621696716e+10
				elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.9971597926e+10
				elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.9971597926e+10
				elasticsearch_breakers_limit_size_bytes{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.9971597926e+10
				# HELP elasticsearch_breakers_overhead Overhead of circuit breakers
				# TYPE elasticsearch_breakers_overhead counter
				elasticsearch_breakers_overhead{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1
				elasticsearch_breakers_overhead{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1
				elasticsearch_breakers_overhead{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1
				elasticsearch_breakers_overhead{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.03
				elasticsearch_breakers_overhead{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.03
				elasticsearch_breakers_overhead{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.03
				elasticsearch_breakers_overhead{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2
				elasticsearch_breakers_overhead{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2
				elasticsearch_breakers_overhead{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2
				elasticsearch_breakers_overhead{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1
				elasticsearch_breakers_overhead{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1
				elasticsearch_breakers_overhead{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1
				elasticsearch_breakers_overhead{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1
				elasticsearch_breakers_overhead{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1
				elasticsearch_breakers_overhead{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1
				elasticsearch_breakers_overhead{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1
				elasticsearch_breakers_overhead{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1
				elasticsearch_breakers_overhead{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1
				# HELP elasticsearch_breakers_tripped tripped for breaker
				# TYPE elasticsearch_breakers_tripped counter
				elasticsearch_breakers_tripped{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_tripped{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_tripped{breaker="eql_sequence",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_tripped{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_tripped{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_tripped{breaker="fielddata",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_tripped{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_tripped{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_tripped{breaker="inflight_requests",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_tripped{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_tripped{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_tripped{breaker="model_inference",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_tripped{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_breakers_tripped{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_breakers_tripped{breaker="parent",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_breakers_tripped{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3
				elasticsearch_breakers_tripped{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2
				elasticsearch_breakers_tripped{breaker="request",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2
				# HELP elasticsearch_filesystem_data_available_bytes Available space on block device in bytes
				# TYPE elasticsearch_filesystem_data_available_bytes gauge
				elasticsearch_filesystem_data_available_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000001",path="/app/data"} 1.477560070144e+12
				elasticsearch_filesystem_data_available_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000002",path="/app/data"} 1.29017188352e+12
				elasticsearch_filesystem_data_available_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000003",path="/app/data"} 1.328603373568e+12
				# HELP elasticsearch_filesystem_data_free_bytes Free space on block device in bytes
				# TYPE elasticsearch_filesystem_data_free_bytes gauge
				elasticsearch_filesystem_data_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000001",path="/app/data"} 1.477560070144e+12
				elasticsearch_filesystem_data_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000002",path="/app/data"} 1.290171891712e+12
				elasticsearch_filesystem_data_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000003",path="/app/data"} 1.328603373568e+12
				# HELP elasticsearch_filesystem_data_size_bytes Size of block device in bytes
				# TYPE elasticsearch_filesystem_data_size_bytes gauge
				elasticsearch_filesystem_data_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000001",path="/app/data"} 3.09237645312e+12
				elasticsearch_filesystem_data_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000002",path="/app/data"} 3.09237645312e+12
				elasticsearch_filesystem_data_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",mount="/app (/dev/mapper/lxc-data)",name="instance-0000000003",path="/app/data"} 3.09237645312e+12
				# HELP elasticsearch_filesystem_io_stats_device_operations_count Count of disk operations
				# TYPE elasticsearch_filesystem_io_stats_device_operations_count counter
				elasticsearch_filesystem_io_stats_device_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.2285419467e+10
				elasticsearch_filesystem_io_stats_device_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.3749031236e+10
				elasticsearch_filesystem_io_stats_device_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.3156965863e+10
				# HELP elasticsearch_filesystem_io_stats_device_read_operations_count Count of disk read operations
				# TYPE elasticsearch_filesystem_io_stats_device_read_operations_count counter
				elasticsearch_filesystem_io_stats_device_read_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.79193088e+08
				elasticsearch_filesystem_io_stats_device_read_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.20663063e+08
				elasticsearch_filesystem_io_stats_device_read_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.13961756e+08
				# HELP elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum Total kilobytes read from disk
				# TYPE elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum counter
				elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.2034998156e+10
				elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.8775518004e+10
				elasticsearch_filesystem_io_stats_device_read_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.4895192868e+10
				# HELP elasticsearch_filesystem_io_stats_device_write_operations_count Count of disk write operations
				# TYPE elasticsearch_filesystem_io_stats_device_write_operations_count counter
				elasticsearch_filesystem_io_stats_device_write_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.1906226379e+10
				elasticsearch_filesystem_io_stats_device_write_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.3428368173e+10
				elasticsearch_filesystem_io_stats_device_write_operations_count{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.2743004107e+10
				# HELP elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum Total kilobytes written to disk
				# TYPE elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum counter
				elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.10033925928e+11
				elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.2268165486e+11
				elasticsearch_filesystem_io_stats_device_write_size_kilobytes_sum{cluster="example-cluster",device="dm-1",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.1900158162e+11
				# HELP elasticsearch_indexing_pressure_current_all_in_bytes Memory consumed, in bytes, by indexing requests in the coordinating, primary, or replica stage.
				# TYPE elasticsearch_indexing_pressure_current_all_in_bytes gauge
				elasticsearch_indexing_pressure_current_all_in_bytes{cluster="example-cluster",host="10.0.0.11",indexing_pressure="memory",name="instance-0000000001"} 2.601318e+06
				elasticsearch_indexing_pressure_current_all_in_bytes{cluster="example-cluster",host="10.0.0.12",indexing_pressure="memory",name="instance-0000000002"} 616
				elasticsearch_indexing_pressure_current_all_in_bytes{cluster="example-cluster",host="10.0.0.13",indexing_pressure="memory",name="instance-0000000003"} 608
				# HELP elasticsearch_indexing_pressure_limit_in_bytes Configured memory limit, in bytes, for the indexing requests
				# TYPE elasticsearch_indexing_pressure_limit_in_bytes gauge
				elasticsearch_indexing_pressure_limit_in_bytes{cluster="example-cluster",host="10.0.0.11",indexing_pressure="memory",name="instance-0000000001"} 3.328599654e+09
				elasticsearch_indexing_pressure_limit_in_bytes{cluster="example-cluster",host="10.0.0.12",indexing_pressure="memory",name="instance-0000000002"} 3.328599654e+09
				elasticsearch_indexing_pressure_limit_in_bytes{cluster="example-cluster",host="10.0.0.13",indexing_pressure="memory",name="instance-0000000003"} 3.328599654e+09
				# HELP elasticsearch_indices_completion_size_in_bytes Completion in bytes
				# TYPE elasticsearch_indices_completion_size_in_bytes counter
				elasticsearch_indices_completion_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_completion_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_completion_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_docs Count of documents on this node
				# TYPE elasticsearch_indices_docs gauge
				elasticsearch_indices_docs{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.1772242669e+10
				elasticsearch_indices_docs{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.2938391808e+10
				elasticsearch_indices_docs{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.2419023474e+10
				# HELP elasticsearch_indices_docs_deleted Count of deleted documents on this node
				# TYPE elasticsearch_indices_docs_deleted gauge
				elasticsearch_indices_docs_deleted{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 8.510556e+06
				elasticsearch_indices_docs_deleted{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.2521776e+07
				elasticsearch_indices_docs_deleted{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.9638674e+07
				# HELP elasticsearch_indices_fielddata_evictions Evictions from field data
				# TYPE elasticsearch_indices_fielddata_evictions counter
				elasticsearch_indices_fielddata_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 36908
				elasticsearch_indices_fielddata_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 67557
				elasticsearch_indices_fielddata_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 32029
				# HELP elasticsearch_indices_fielddata_memory_size_bytes Field data cache memory usage in bytes
				# TYPE elasticsearch_indices_fielddata_memory_size_bytes gauge
				elasticsearch_indices_fielddata_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.7263752e+07
				elasticsearch_indices_fielddata_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.6494456e+07
				elasticsearch_indices_fielddata_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.684512e+07
				# HELP elasticsearch_indices_filter_cache_evictions Evictions from filter cache
				# TYPE elasticsearch_indices_filter_cache_evictions counter
				elasticsearch_indices_filter_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_filter_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_filter_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_filter_cache_memory_size_bytes Filter cache memory usage in bytes
				# TYPE elasticsearch_indices_filter_cache_memory_size_bytes gauge
				elasticsearch_indices_filter_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_filter_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_filter_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_flush_time_seconds Cumulative flush time in seconds
				# TYPE elasticsearch_indices_flush_time_seconds counter
				elasticsearch_indices_flush_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 956247.395
				elasticsearch_indices_flush_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.503417457e+06
				elasticsearch_indices_flush_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.516266288e+06
				# HELP elasticsearch_indices_flush_total Total flushes
				# TYPE elasticsearch_indices_flush_total counter
				elasticsearch_indices_flush_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.9515929e+07
				elasticsearch_indices_flush_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.0790808e+07
				elasticsearch_indices_flush_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.0080012e+07
				# HELP elasticsearch_indices_get_exists_time_seconds Total time get exists in seconds
				# TYPE elasticsearch_indices_get_exists_time_seconds counter
				elasticsearch_indices_get_exists_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 25433.254
				elasticsearch_indices_get_exists_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 8214.645
				elasticsearch_indices_get_exists_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4329.618
				# HELP elasticsearch_indices_get_exists_total Total get exists operations
				# TYPE elasticsearch_indices_get_exists_total counter
				elasticsearch_indices_get_exists_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 7.4528857e+07
				elasticsearch_indices_get_exists_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.3596618e+07
				elasticsearch_indices_get_exists_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.3532044e+07
				# HELP elasticsearch_indices_get_missing_time_seconds Total time of get missing in seconds
				# TYPE elasticsearch_indices_get_missing_time_seconds counter
				elasticsearch_indices_get_missing_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0.379
				elasticsearch_indices_get_missing_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 125.868
				elasticsearch_indices_get_missing_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0.451
				# HELP elasticsearch_indices_get_missing_total Total get missing
				# TYPE elasticsearch_indices_get_missing_total counter
				elasticsearch_indices_get_missing_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 12904
				elasticsearch_indices_get_missing_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 9.124816e+06
				elasticsearch_indices_get_missing_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 57242
				# HELP elasticsearch_indices_get_time_seconds Total get time in seconds
				# TYPE elasticsearch_indices_get_time_seconds counter
				elasticsearch_indices_get_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 25433.633
				elasticsearch_indices_get_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 8340.513
				elasticsearch_indices_get_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4330.069
				# HELP elasticsearch_indices_get_total Total get
				# TYPE elasticsearch_indices_get_total counter
				elasticsearch_indices_get_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 7.4541761e+07
				elasticsearch_indices_get_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.2721434e+07
				elasticsearch_indices_get_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.3589286e+07
				# HELP elasticsearch_indices_indexing_delete_time_seconds_total Total time indexing delete in seconds
				# TYPE elasticsearch_indices_indexing_delete_time_seconds_total counter
				elasticsearch_indices_indexing_delete_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.064
				elasticsearch_indices_indexing_delete_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 30.46
				elasticsearch_indices_indexing_delete_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 12.376
				# HELP elasticsearch_indices_indexing_delete_total Total indexing deletes
				# TYPE elasticsearch_indices_indexing_delete_total counter
				elasticsearch_indices_indexing_delete_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 23742
				elasticsearch_indices_indexing_delete_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 533436
				elasticsearch_indices_indexing_delete_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 18140
				# HELP elasticsearch_indices_indexing_index_time_seconds_total Cumulative index time in seconds
				# TYPE elasticsearch_indices_indexing_index_time_seconds_total counter
				elasticsearch_indices_indexing_index_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.225526901e+06
				elasticsearch_indices_indexing_index_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.702258647e+06
				elasticsearch_indices_indexing_index_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.871333183e+06
				# HELP elasticsearch_indices_indexing_index_total Total index calls
				# TYPE elasticsearch_indices_indexing_index_total counter
				elasticsearch_indices_indexing_index_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 9.302801344e+09
				elasticsearch_indices_indexing_index_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.0100766665e+10
				elasticsearch_indices_indexing_index_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 9.960777976e+09
				# HELP elasticsearch_indices_indexing_is_throttled Indexing throttling
				# TYPE elasticsearch_indices_indexing_is_throttled gauge
				elasticsearch_indices_indexing_is_throttled{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_indexing_is_throttled{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_indexing_is_throttled{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_indexing_throttle_time_seconds_total Cumulative indexing throttling time
				# TYPE elasticsearch_indices_indexing_throttle_time_seconds_total counter
				elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_indexing_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_merges_current Current merges
				# TYPE elasticsearch_indices_merges_current gauge
				elasticsearch_indices_merges_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2
				elasticsearch_indices_merges_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_merges_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2
				# HELP elasticsearch_indices_merges_current_size_in_bytes Size of a current merges in bytes
				# TYPE elasticsearch_indices_merges_current_size_in_bytes gauge
				elasticsearch_indices_merges_current_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 6.1160275e+07
				elasticsearch_indices_merges_current_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_merges_current_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 6.36793181e+08
				# HELP elasticsearch_indices_merges_docs_total Cumulative docs merged
				# TYPE elasticsearch_indices_merges_docs_total counter
				elasticsearch_indices_merges_docs_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 4.8788407114e+10
				elasticsearch_indices_merges_docs_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.2909890357e+10
				elasticsearch_indices_merges_docs_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.9956101242e+10
				# HELP elasticsearch_indices_merges_total Total merges
				# TYPE elasticsearch_indices_merges_total counter
				elasticsearch_indices_merges_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.692857e+06
				elasticsearch_indices_merges_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.232188e+06
				elasticsearch_indices_merges_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.611445e+06
				# HELP elasticsearch_indices_merges_total_size_bytes_total Total merge size in bytes
				# TYPE elasticsearch_indices_merges_total_size_bytes_total counter
				elasticsearch_indices_merges_total_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.6851351139156e+13
				elasticsearch_indices_merges_total_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.7744493360685e+13
				elasticsearch_indices_merges_total_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.7767957560648e+13
				# HELP elasticsearch_indices_merges_total_throttled_time_seconds_total Total throttled time of merges in seconds
				# TYPE elasticsearch_indices_merges_total_throttled_time_seconds_total counter
				elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.170320412e+06
				elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.146718783e+06
				elasticsearch_indices_merges_total_throttled_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.164955671e+06
				# HELP elasticsearch_indices_merges_total_time_seconds_total Total time spent merging in seconds
				# TYPE elasticsearch_indices_merges_total_time_seconds_total counter
				elasticsearch_indices_merges_total_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.019049851e+06
				elasticsearch_indices_merges_total_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.422563214e+06
				elasticsearch_indices_merges_total_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.375398036e+06
				# HELP elasticsearch_indices_query_cache_cache_size Query cache cache size
				# TYPE elasticsearch_indices_query_cache_cache_size gauge
				elasticsearch_indices_query_cache_cache_size{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 515794
				elasticsearch_indices_query_cache_cache_size{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 548983
				elasticsearch_indices_query_cache_cache_size{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 531840
				# HELP elasticsearch_indices_query_cache_cache_total Query cache cache count
				# TYPE elasticsearch_indices_query_cache_cache_total counter
				elasticsearch_indices_query_cache_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.9106987e+07
				elasticsearch_indices_query_cache_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.1529169e+07
				elasticsearch_indices_query_cache_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.2688919e+07
				# HELP elasticsearch_indices_query_cache_count Query cache count
				# TYPE elasticsearch_indices_query_cache_count counter
				elasticsearch_indices_query_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.076283698e+09
				elasticsearch_indices_query_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.248738923e+09
				elasticsearch_indices_query_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.217396304e+09
				# HELP elasticsearch_indices_query_cache_evictions Evictions from query cache
				# TYPE elasticsearch_indices_query_cache_evictions counter
				elasticsearch_indices_query_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.8591193e+07
				elasticsearch_indices_query_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 4.0980186e+07
				elasticsearch_indices_query_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.2157079e+07
				# HELP elasticsearch_indices_query_cache_memory_size_bytes Query cache memory usage in bytes
				# TYPE elasticsearch_indices_query_cache_memory_size_bytes gauge
				elasticsearch_indices_query_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.11224435e+08
				elasticsearch_indices_query_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.35783435e+08
				elasticsearch_indices_query_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.17111878e+08
				# HELP elasticsearch_indices_query_cache_total Query cache total count
				# TYPE elasticsearch_indices_query_cache_total counter
				elasticsearch_indices_query_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 6.617130298e+09
				elasticsearch_indices_query_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 7.082151589e+09
				elasticsearch_indices_query_cache_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 7.703454356e+09
				# HELP elasticsearch_indices_query_miss_count Query miss count
				# TYPE elasticsearch_indices_query_miss_count counter
				elasticsearch_indices_query_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.5408466e+09
				elasticsearch_indices_query_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.833412666e+09
				elasticsearch_indices_query_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 6.486058052e+09
				# HELP elasticsearch_indices_refresh_external_time_seconds_total Total time spent external refreshing in seconds
				# TYPE elasticsearch_indices_refresh_external_time_seconds_total counter
				elasticsearch_indices_refresh_external_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 660798.839
				elasticsearch_indices_refresh_external_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.188360304e+06
				elasticsearch_indices_refresh_external_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.092904503e+06
				# HELP elasticsearch_indices_refresh_external_total Total external refreshes
				# TYPE elasticsearch_indices_refresh_external_total counter
				elasticsearch_indices_refresh_external_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 6.7587608e+07
				elasticsearch_indices_refresh_external_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 7.2707061e+07
				elasticsearch_indices_refresh_external_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 6.8108559e+07
				# HELP elasticsearch_indices_refresh_time_seconds_total Total time spent refreshing in seconds
				# TYPE elasticsearch_indices_refresh_time_seconds_total counter
				elasticsearch_indices_refresh_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 616632.038
				elasticsearch_indices_refresh_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.078777584e+06
				elasticsearch_indices_refresh_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 995821.27
				# HELP elasticsearch_indices_refresh_total Total refreshes
				# TYPE elasticsearch_indices_refresh_total counter
				elasticsearch_indices_refresh_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 9.9003594e+07
				elasticsearch_indices_refresh_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.03728311e+08
				elasticsearch_indices_refresh_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.00024123e+08
				# HELP elasticsearch_indices_request_cache_count Request cache count
				# TYPE elasticsearch_indices_request_cache_count counter
				elasticsearch_indices_request_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.991599e+07
				elasticsearch_indices_request_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.2897386e+07
				elasticsearch_indices_request_cache_count{cache="hit",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.2708621e+07
				# HELP elasticsearch_indices_request_cache_evictions Evictions from request cache
				# TYPE elasticsearch_indices_request_cache_evictions counter
				elasticsearch_indices_request_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 50173
				elasticsearch_indices_request_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 121378
				elasticsearch_indices_request_cache_evictions{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 52737
				# HELP elasticsearch_indices_request_cache_memory_size_bytes Request cache memory usage in bytes
				# TYPE elasticsearch_indices_request_cache_memory_size_bytes gauge
				elasticsearch_indices_request_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.12923168e+08
				elasticsearch_indices_request_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.24774592e+08
				elasticsearch_indices_request_cache_memory_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.2024116e+08
				# HELP elasticsearch_indices_request_miss_count Request miss count
				# TYPE elasticsearch_indices_request_miss_count counter
				elasticsearch_indices_request_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 6.800867e+06
				elasticsearch_indices_request_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 8.658092e+06
				elasticsearch_indices_request_miss_count{cache="miss",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 8.506682e+06
				# HELP elasticsearch_indices_search_fetch_time_seconds Total search fetch time in seconds
				# TYPE elasticsearch_indices_search_fetch_time_seconds counter
				elasticsearch_indices_search_fetch_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 9774.542
				elasticsearch_indices_search_fetch_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 73777.722
				elasticsearch_indices_search_fetch_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 71852.215
				# HELP elasticsearch_indices_search_fetch_total Total number of fetches
				# TYPE elasticsearch_indices_search_fetch_total counter
				elasticsearch_indices_search_fetch_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.0094415e+07
				elasticsearch_indices_search_fetch_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.7821428e+07
				elasticsearch_indices_search_fetch_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 7.268787e+06
				# HELP elasticsearch_indices_search_query_time_seconds Total search query time in seconds
				# TYPE elasticsearch_indices_search_query_time_seconds counter
				elasticsearch_indices_search_query_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 939248.198
				elasticsearch_indices_search_query_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.382816429e+06
				elasticsearch_indices_search_query_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.517196771e+06
				# HELP elasticsearch_indices_search_query_total Total number of queries
				# TYPE elasticsearch_indices_search_query_total counter
				elasticsearch_indices_search_query_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.70007737e+08
				elasticsearch_indices_search_query_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.82897679e+08
				elasticsearch_indices_search_query_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.70881985e+08
				# HELP elasticsearch_indices_search_scroll_current Number of scroll operations currently running
				# TYPE elasticsearch_indices_search_scroll_current gauge
				elasticsearch_indices_search_scroll_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_search_scroll_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_search_scroll_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_search_scroll_time_seconds Total scroll time in seconds
				# TYPE elasticsearch_indices_search_scroll_time_seconds counter
				elasticsearch_indices_search_scroll_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.235169559e+06
				elasticsearch_indices_search_scroll_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.989333996e+06
				elasticsearch_indices_search_scroll_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 2.308253398e+06
				# HELP elasticsearch_indices_search_scroll_total Total number of scrolls
				# TYPE elasticsearch_indices_search_scroll_total counter
				elasticsearch_indices_search_scroll_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 4.922241e+06
				elasticsearch_indices_search_scroll_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.584097e+06
				elasticsearch_indices_search_scroll_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 5.07127e+06
				# HELP elasticsearch_indices_search_suggest_time_seconds Total suggest time in seconds
				# TYPE elasticsearch_indices_search_suggest_time_seconds counter
				elasticsearch_indices_search_suggest_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_search_suggest_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_search_suggest_time_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_search_suggest_total Total number of suggests
				# TYPE elasticsearch_indices_search_suggest_total counter
				elasticsearch_indices_search_suggest_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_search_suggest_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_search_suggest_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_count Count of index segments on this node
				# TYPE elasticsearch_indices_segments_count gauge
				elasticsearch_indices_segments_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 81641
				elasticsearch_indices_segments_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 81367
				elasticsearch_indices_segments_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 84140
				# HELP elasticsearch_indices_segments_doc_values_memory_in_bytes Count of doc values memory
				# TYPE elasticsearch_indices_segments_doc_values_memory_in_bytes gauge
				elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_doc_values_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes Count of fixed bit set
				# TYPE elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes gauge
				elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.2594632e+07
				elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.4241544e+07
				elasticsearch_indices_segments_fixed_bit_set_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.8170824e+07
				# HELP elasticsearch_indices_segments_index_writer_memory_in_bytes Count of memory for index writer on this node
				# TYPE elasticsearch_indices_segments_index_writer_memory_in_bytes gauge
				elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.899762e+08
				elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.02506124e+08
				elasticsearch_indices_segments_index_writer_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.961679e+08
				# HELP elasticsearch_indices_segments_memory_bytes Current memory size of segments in bytes
				# TYPE elasticsearch_indices_segments_memory_bytes gauge
				elasticsearch_indices_segments_memory_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_memory_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_memory_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_norms_memory_in_bytes Count of memory used by norms
				# TYPE elasticsearch_indices_segments_norms_memory_in_bytes gauge
				elasticsearch_indices_segments_norms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_norms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_norms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_points_memory_in_bytes Point values memory usage in bytes
				# TYPE elasticsearch_indices_segments_points_memory_in_bytes gauge
				elasticsearch_indices_segments_points_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_points_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_points_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_stored_fields_memory_in_bytes Count of stored fields memory
				# TYPE elasticsearch_indices_segments_stored_fields_memory_in_bytes gauge
				elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_stored_fields_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_term_vectors_memory_in_bytes Term vectors memory usage in bytes
				# TYPE elasticsearch_indices_segments_term_vectors_memory_in_bytes gauge
				elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_term_vectors_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_terms_memory_in_bytes Count of terms in memory for this node
				# TYPE elasticsearch_indices_segments_terms_memory_in_bytes gauge
				elasticsearch_indices_segments_terms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_segments_terms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_segments_terms_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_segments_version_map_memory_in_bytes Version map memory usage in bytes
				# TYPE elasticsearch_indices_segments_version_map_memory_in_bytes gauge
				elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 359788
				elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 415268
				elasticsearch_indices_segments_version_map_memory_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 387962
				# HELP elasticsearch_indices_store_size_bytes Current size of stored index data in bytes
				# TYPE elasticsearch_indices_store_size_bytes gauge
				elasticsearch_indices_store_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.613176137107e+12
				elasticsearch_indices_store_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.800321441929e+12
				elasticsearch_indices_store_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.761947027275e+12
				# HELP elasticsearch_indices_store_throttle_time_seconds_total Throttle time for index store in seconds
				# TYPE elasticsearch_indices_store_throttle_time_seconds_total counter
				elasticsearch_indices_store_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_indices_store_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_indices_store_throttle_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_indices_translog_operations Total translog operations
				# TYPE elasticsearch_indices_translog_operations counter
				elasticsearch_indices_translog_operations{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 158843
				elasticsearch_indices_translog_operations{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 218920
				elasticsearch_indices_translog_operations{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 203486
				# HELP elasticsearch_indices_translog_size_in_bytes Total translog size in bytes
				# TYPE elasticsearch_indices_translog_size_in_bytes gauge
				elasticsearch_indices_translog_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.42863056e+08
				elasticsearch_indices_translog_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 6.96240495e+08
				elasticsearch_indices_translog_size_in_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 6.39441301e+08
				# HELP elasticsearch_indices_warmer_time_seconds_total Total warmer time in seconds
				# TYPE elasticsearch_indices_warmer_time_seconds_total counter
				elasticsearch_indices_warmer_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3565.785
				elasticsearch_indices_warmer_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 6230.754
				elasticsearch_indices_warmer_time_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4741.379
				# HELP elasticsearch_indices_warmer_total Total warmer count
				# TYPE elasticsearch_indices_warmer_total counter
				elasticsearch_indices_warmer_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.8986646e+07
				elasticsearch_indices_warmer_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 6.4553338e+07
				elasticsearch_indices_warmer_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 6.0115572e+07
				# HELP elasticsearch_jvm_buffer_pool_used_bytes JVM buffer currently used
				# TYPE elasticsearch_jvm_buffer_pool_used_bytes gauge
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="direct"} 1.8989073e+07
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="mapped"} 1.34490421829e+12
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="direct"} 1.9316753e+07
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="mapped"} 1.522574880292e+12
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="direct"} 1.9316753e+07
				elasticsearch_jvm_buffer_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="mapped"} 1.483400729441e+12
				# HELP elasticsearch_jvm_gc_collection_seconds_count Count of JVM GC runs
				# TYPE elasticsearch_jvm_gc_collection_seconds_count counter
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.11",name="instance-0000000001"} 133010
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.12",name="instance-0000000002"} 95392
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.13",name="instance-0000000003"} 92574
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.12",name="instance-0000000002"} 4
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.11",name="instance-0000000001"} 227437
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.12",name="instance-0000000002"} 248716
				elasticsearch_jvm_gc_collection_seconds_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.13",name="instance-0000000003"} 256320
				# HELP elasticsearch_jvm_gc_collection_seconds_sum GC run time in seconds
				# TYPE elasticsearch_jvm_gc_collection_seconds_sum counter
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.11",name="instance-0000000001"} 1027.557
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.12",name="instance-0000000002"} 2421.507
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="G1 Concurrent GC",host="10.0.0.13",name="instance-0000000003"} 1062.979
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.12",name="instance-0000000002"} 13.25
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="old",host="10.0.0.13",name="instance-0000000003"} 0
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.11",name="instance-0000000001"} 28680.223
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.12",name="instance-0000000002"} 34870.868
				elasticsearch_jvm_gc_collection_seconds_sum{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",gc="young",host="10.0.0.13",name="instance-0000000003"} 35970.416
				# HELP elasticsearch_jvm_memory_committed_bytes JVM memory currently committed by area
				# TYPE elasticsearch_jvm_memory_committed_bytes gauge
				elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.3285996544e+10
				elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.3285996544e+10
				elasticsearch_jvm_memory_committed_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.3285996544e+10
				elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.6623104e+08
				elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 6.6617344e+08
				elasticsearch_jvm_memory_committed_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 5.75143936e+08
				# HELP elasticsearch_jvm_memory_max_bytes JVM memory max
				# TYPE elasticsearch_jvm_memory_max_bytes gauge
				elasticsearch_jvm_memory_max_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 3.3285996544e+10
				elasticsearch_jvm_memory_max_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 3.3285996544e+10
				elasticsearch_jvm_memory_max_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 3.3285996544e+10
				# HELP elasticsearch_jvm_memory_pool_max_bytes JVM memory max by pool
				# TYPE elasticsearch_jvm_memory_pool_max_bytes counter
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="young"} 0
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="young"} 0
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="young"} 0
				# HELP elasticsearch_jvm_memory_pool_peak_max_bytes JVM memory peak max by pool
				# TYPE elasticsearch_jvm_memory_pool_peak_max_bytes counter
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="young"} 0
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="young"} 0
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="old"} 3.3285996544e+10
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="survivor"} 0
				elasticsearch_jvm_memory_pool_peak_max_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="young"} 0
				# HELP elasticsearch_jvm_memory_pool_peak_used_bytes JVM memory peak used by pool
				# TYPE elasticsearch_jvm_memory_pool_peak_used_bytes counter
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="old"} 2.0010800272e+10
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="survivor"} 2.499805184e+09
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="young"} 1.9864223744e+10
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="old"} 3.2007774728e+10
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="survivor"} 1.736441856e+09
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="young"} 1.9780337664e+10
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="old"} 2.4285030712e+10
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="survivor"} 1.979711488e+09
				elasticsearch_jvm_memory_pool_peak_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="young"} 1.9483232e+07
				# HELP elasticsearch_jvm_memory_pool_used_bytes JVM memory currently used by pool
				# TYPE elasticsearch_jvm_memory_pool_used_bytes gauge
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="old"} 1.3933134752e+10
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="survivor"} 8.47249408e+08
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pool="young"} 1.0552868864e+10
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="old"} 1.4412965456e+10
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="survivor"} 8.47249408e+08
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pool="young"} 8.237613056e+09
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="old"} 1.4458827584e+10
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="survivor"} 8.64026624e+08
				elasticsearch_jvm_memory_pool_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pool="young"} 4.311744512e+09
				# HELP elasticsearch_jvm_memory_used_bytes JVM memory currently used by area
				# TYPE elasticsearch_jvm_memory_used_bytes gauge
				elasticsearch_jvm_memory_used_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 2.5333253024e+10
				elasticsearch_jvm_memory_used_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 2.349782792e+10
				elasticsearch_jvm_memory_used_bytes{area="heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.963459872e+10
				elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 4.94989616e+08
				elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.40541376e+08
				elasticsearch_jvm_memory_used_bytes{area="non-heap",cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 4.997192e+08
				# HELP elasticsearch_jvm_uptime_seconds JVM process uptime in seconds
				# TYPE elasticsearch_jvm_uptime_seconds gauge
				elasticsearch_jvm_uptime_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="mapped"} 2.324756226e+06
				elasticsearch_jvm_uptime_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="mapped"} 2.32018048e+06
				elasticsearch_jvm_uptime_seconds{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="mapped"} 2.322552317e+06
				# HELP elasticsearch_nodes_roles Node roles
				# TYPE elasticsearch_nodes_roles gauge
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data_cold"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data_content"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data_frozen"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data_hot"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="data_warm"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="ingest"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="master"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="ml"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="remote_cluster_client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.11",name="instance-0000000001",node="aBcDeFgHiJkLmNoPqRsT01",role="transform"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data_cold"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data_content"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data_frozen"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data_hot"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="data_warm"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="ingest"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="master"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="ml"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="remote_cluster_client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.12",name="instance-0000000002",node="uVwXyZaBcDeFgHiJkLmN02",role="transform"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data_cold"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data_content"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data_frozen"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data_hot"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="data_warm"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="ingest"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="master"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="ml"} 0
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="remote_cluster_client"} 1
				elasticsearch_nodes_roles{cluster="example-cluster",host="10.0.0.13",name="instance-0000000003",node="oPqRsTuVwXyZaBcDeFgH03",role="transform"} 1
				# HELP elasticsearch_os_cpu_percent Percent CPU used by OS
				# TYPE elasticsearch_os_cpu_percent gauge
				elasticsearch_os_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 18
				elasticsearch_os_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 21
				elasticsearch_os_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 53
				# HELP elasticsearch_os_load1 Shortterm load average
				# TYPE elasticsearch_os_load1 gauge
				elasticsearch_os_load1{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 4.81
				elasticsearch_os_load1{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 9.99
				elasticsearch_os_load1{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 10.98
				# HELP elasticsearch_os_load15 Longterm load average
				# TYPE elasticsearch_os_load15 gauge
				elasticsearch_os_load15{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.35
				elasticsearch_os_load15{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 8.38
				elasticsearch_os_load15{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 8.21
				# HELP elasticsearch_os_load5 Midterm load average
				# TYPE elasticsearch_os_load5 gauge
				elasticsearch_os_load5{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.66
				elasticsearch_os_load5{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 9.5
				elasticsearch_os_load5{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 9.78
				# HELP elasticsearch_os_mem_actual_free_bytes Amount of free physical memory in bytes
				# TYPE elasticsearch_os_mem_actual_free_bytes gauge
				elasticsearch_os_mem_actual_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_os_mem_actual_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_os_mem_actual_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_os_mem_actual_used_bytes Amount of used physical memory in bytes
				# TYPE elasticsearch_os_mem_actual_used_bytes gauge
				elasticsearch_os_mem_actual_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_os_mem_actual_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_os_mem_actual_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_os_mem_free_bytes Amount of free physical memory in bytes
				# TYPE elasticsearch_os_mem_free_bytes gauge
				elasticsearch_os_mem_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 8.98060288e+09
				elasticsearch_os_mem_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 8.853807104e+09
				elasticsearch_os_mem_free_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.030578176e+10
				# HELP elasticsearch_os_mem_used_bytes Amount of used physical memory in bytes
				# TYPE elasticsearch_os_mem_used_bytes gauge
				elasticsearch_os_mem_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 5.9738873856e+10
				elasticsearch_os_mem_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 5.9865669632e+10
				elasticsearch_os_mem_used_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 5.8413694976e+10
				# HELP elasticsearch_process_cpu_percent Percent CPU used by process
				# TYPE elasticsearch_process_cpu_percent gauge
				elasticsearch_process_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 18
				elasticsearch_process_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 21
				elasticsearch_process_cpu_percent{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 53
				# HELP elasticsearch_process_cpu_seconds_total Process CPU time in seconds
				# TYPE elasticsearch_process_cpu_seconds_total counter
				elasticsearch_process_cpu_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 8.4148767e+06
				elasticsearch_process_cpu_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.176615134e+07
				elasticsearch_process_cpu_seconds_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.212385362e+07
				# HELP elasticsearch_process_max_files_descriptors Max file descriptors
				# TYPE elasticsearch_process_max_files_descriptors gauge
				elasticsearch_process_max_files_descriptors{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.048576e+06
				elasticsearch_process_max_files_descriptors{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.048576e+06
				elasticsearch_process_max_files_descriptors{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.048576e+06
				# HELP elasticsearch_process_mem_resident_size_bytes Resident memory in use by process in bytes
				# TYPE elasticsearch_process_mem_resident_size_bytes gauge
				elasticsearch_process_mem_resident_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_process_mem_resident_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_process_mem_resident_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_process_mem_share_size_bytes Shared memory in use by process in bytes
				# TYPE elasticsearch_process_mem_share_size_bytes gauge
				elasticsearch_process_mem_share_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
				elasticsearch_process_mem_share_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
				elasticsearch_process_mem_share_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
				# HELP elasticsearch_process_mem_virtual_size_bytes Total virtual memory used in bytes
				# TYPE elasticsearch_process_mem_virtual_size_bytes gauge
				elasticsearch_process_mem_virtual_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.382824554496e+12
				elasticsearch_process_mem_virtual_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.560706895872e+12
				elasticsearch_process_mem_virtual_size_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.52142336e+12
				# HELP elasticsearch_process_open_files_count Open file descriptors
				# TYPE elasticsearch_process_open_files_count gauge
				elasticsearch_process_open_files_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 13865
				elasticsearch_process_open_files_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 13782
				elasticsearch_process_open_files_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 13792
				# HELP elasticsearch_thread_pool_active_count Thread Pool threads active
				# TYPE elasticsearch_thread_pool_active_count gauge
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 2
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 1
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 2
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 1
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 2
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 1
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 1
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 2
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 1
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 2
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 0
				elasticsearch_thread_pool_active_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 0
				# HELP elasticsearch_thread_pool_completed_count Thread Pool operations completed
				# TYPE elasticsearch_thread_pool_completed_count counter
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 16
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 347
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 3
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 2.22075e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 1.5306746e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 496
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 13015
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 3.6921685e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 4620
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 3.1915533e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 1.1190555e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 1
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 9.1677913e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 5.58081023e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 2.692905e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 7.461282e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 2.067054929e+09
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 9.19775419e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 2.5724248e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 1173
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 2.8607534e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 9
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 273183
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 1.2607073e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 8.687595e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 2.544914e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 2.1408929e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 5.76010182e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 4.727561e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 12
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 620
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 3
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 2.198917e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 1.55639605e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 496
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 4546
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 3.5133184e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 4535
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 3.18082822e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 1.1235553e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 6.4020076e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 5.54884569e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 3.232255e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 7.403178e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 1.920858332e+09
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 9.35738944e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 2.4093086e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 1180
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 4.08202e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 8
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 7.04113e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 60397
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 2.952556e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 1.2989835e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 2.096473e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 4.4081363e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 5.98368044e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 4.545057e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 16
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 768
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 9
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 2.210095e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 1.57796171e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 496
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 9627
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 3.7545806e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 4695
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 3.15466202e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 1.5442196e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 6.4102455e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 5.64114601e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 2.611512e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 8.66593e+06
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 1.92059375e+09
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 9.27549546e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 2.5196736e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 1213
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 2.7369245e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 3
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 394031
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 67
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 1.299426e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 1.4038264e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 1.008195e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 1.1573182e+07
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 5.86648827e+08
				elasticsearch_thread_pool_completed_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 6.7558e+06
				# HELP elasticsearch_thread_pool_largest_count Thread Pool largest threads count
				# TYPE elasticsearch_thread_pool_largest_count gauge
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 3
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 32
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 2
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 128
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 6
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 12
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 10
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 3
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 32
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 2
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 128
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 6
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 13
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 10
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 9
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 4
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 32
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 2
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 128
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 6
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 15
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 21
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 25
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 8
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 10
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 1
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 5
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 16
				elasticsearch_thread_pool_largest_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 16
				# HELP elasticsearch_thread_pool_queue_count Thread Pool operations queued
				# TYPE elasticsearch_thread_pool_queue_count gauge
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 0
				elasticsearch_thread_pool_queue_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 0
				# HELP elasticsearch_thread_pool_rejected_count Thread Pool operations rejected
				# TYPE elasticsearch_thread_pool_rejected_count counter
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 33857
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 0
				elasticsearch_thread_pool_rejected_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 0
				# HELP elasticsearch_thread_pool_threads_count Thread Pool current threads count
				# TYPE elasticsearch_thread_pool_threads_count gauge
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="analyze"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="auto_complete"} 4
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="azure_event_loop"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ccr"} 3
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="cluster_coordination"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="downsample_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="esql_worker"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_started"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="fetch_shard_store"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="flush"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="force_merge"} 2
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="generic"} 128
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="get"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_response"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="inference_utility"} 6
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="management"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="merge"} 12
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_datafeed"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_job_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="ml_utility"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="model_download"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="profiling"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="refresh"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="repository_azure"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="rollup_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="search_coordination"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-crypto"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="security-token-key"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot"} 10
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="snapshot_meta"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_critical_write"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="system_write_coordination"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="warmer"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="watcher"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",type="write_coordination"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="analyze"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="auto_complete"} 4
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="azure_event_loop"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ccr"} 3
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="cluster_coordination"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="downsample_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="esql_worker"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_started"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="fetch_shard_store"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="flush"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="force_merge"} 2
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="generic"} 128
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="get"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_response"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="inference_utility"} 6
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="management"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="merge"} 13
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_datafeed"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_job_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="ml_utility"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="model_download"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="profiling"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="refresh"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="repository_azure"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="rollup_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="search_coordination"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-crypto"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="security-token-key"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot"} 10
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="snapshot_meta"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_critical_write"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="system_write_coordination"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="warmer"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="watcher"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",type="write_coordination"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="analyze"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="auto_complete"} 4
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="azure_event_loop"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ccr"} 9
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="cluster_coordination"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="downsample_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="esql_worker"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_started"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="fetch_shard_store"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="flush"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="force_merge"} 2
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="generic"} 128
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="get"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_response"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="inference_utility"} 6
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="management"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="merge"} 15
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_datafeed"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_job_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_native_inference_comms"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="ml_utility"} 21
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="model_download"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="profiling"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="refresh"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="repository_azure"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="rollup_indexing"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search"} 25
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="search_coordination"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_fetch_async"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="searchable_snapshots_cache_prewarming"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-crypto"} 8
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="security-token-key"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot"} 10
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="snapshot_meta"} 1
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_critical_write"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_read"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="system_write_coordination"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="warmer"} 5
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="watcher"} 0
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write"} 16
				elasticsearch_thread_pool_threads_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",type="write_coordination"} 16
				# HELP elasticsearch_transport_rx_packets_total Count of packets received
				# TYPE elasticsearch_transport_rx_packets_total counter
				elasticsearch_transport_rx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.657386363e+09
				elasticsearch_transport_rx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.575372197e+09
				elasticsearch_transport_rx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.706196753e+09
				# HELP elasticsearch_transport_rx_size_bytes_total Total number of bytes received
				# TYPE elasticsearch_transport_rx_size_bytes_total counter
				elasticsearch_transport_rx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.4686530545847e+13
				elasticsearch_transport_rx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.4678339755355e+13
				elasticsearch_transport_rx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.5894887956233e+13
				# HELP elasticsearch_transport_tx_packets_total Count of packets sent
				# TYPE elasticsearch_transport_tx_packets_total counter
				elasticsearch_transport_tx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.657386669e+09
				elasticsearch_transport_tx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.575372257e+09
				elasticsearch_transport_tx_packets_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.706196912e+09
				# HELP elasticsearch_transport_tx_size_bytes_total Total number of bytes sent
				# TYPE elasticsearch_transport_tx_size_bytes_total counter
				elasticsearch_transport_tx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 1.4131386972335e+13
				elasticsearch_transport_tx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 1.3237690379256e+13
				elasticsearch_transport_tx_size_bytes_total{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 1.5087392159504e+13
			`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// wrapCollector swallows Update errors, so validate the fixture here.
			body, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(body, &nodeStatsResponse{}); err != nil {
				t.Fatalf("invalid fixture %s: %v", tt.file, err)
			}

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/_nodes/stats" {
					http.NotFound(w, r)
					return
				}
				w.Write(body)
			}))
			defer ts.Close()

			u, err := url.Parse(ts.URL)
			if err != nil {
				t.Fatal(err)
			}

			c := newTestNodes(t, u, true, "_local")

			if err := testutil.CollectAndCompare(c, strings.NewReader(tt.want)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNodesStatsRequestPath(t *testing.T) {
	tests := []struct {
		name string
		all  bool
		node string
		want string
	}{
		{"all nodes", true, "_local", "/_nodes/stats"},
		{"local node", false, "_local", "/_nodes/_local/stats"},
		{"named node", false, "foo", "/_nodes/foo/stats"},
	}

	fixture, err := os.ReadFile("../fixtures/nodestats/7.13.1.json")
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				mu    sync.Mutex
				paths []string
			)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				w.Write(fixture)
			}))
			defer ts.Close()

			u, err := url.Parse(ts.URL)
			if err != nil {
				t.Fatal(err)
			}

			c := newTestNodes(t, u, tt.all, tt.node)

			if n := testutil.CollectAndCount(c); n == 0 {
				t.Fatal("expected metrics, got none")
			}

			mu.Lock()
			defer mu.Unlock()
			if len(paths) != 1 || paths[0] != tt.want {
				t.Fatalf("requested paths %v, want [%s]", paths, tt.want)
			}
		})
	}
}

// newTestNodes builds the nodes collector for tests with the given all and
// node options.
func newTestNodes(t *testing.T, u *url.URL, all bool, node string) prometheus.Collector {
	t.Helper()

	c, err := NewNodes(collectorConfig{
		logger: promslog.NewNopLogger(),
		u:      u,
		hc:     http.DefaultClient,
		nodes:  NodesConfig{All: all, Node: node},
	})
	if err != nil {
		t.Fatal(err)
	}
	return wrapCollector{c}
}
