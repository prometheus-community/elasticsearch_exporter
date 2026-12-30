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

type ingestTestCase struct {
	name string
	file string
	want string
}

func runIngestCases(t *testing.T, factory factoryFunc, tests []ingestTestCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write(body)
			}))
			defer ts.Close()

			u, err := url.Parse(ts.URL)
			if err != nil {
				t.Fatal(err)
			}
			c := newTestIngest(t, factory, u, true, "_local")
			if err := testutil.CollectAndCompare(c, strings.NewReader(tt.want)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNodesIngest(t *testing.T) {
	runIngestCases(t, NewNodesIngest, []ingestTestCase{
		{
			name: "5.6.16",
			file: "../fixtures/nodestats/5.6.16.json",
			want: `
			# HELP elasticsearch_ingest_total_count Total documents processed over the node's lifetime
			# TYPE elasticsearch_ingest_total_count counter
			elasticsearch_ingest_total_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
			# HELP elasticsearch_ingest_total_current Documents actively being preprocessed right now
			# TYPE elasticsearch_ingest_total_current gauge
			elasticsearch_ingest_total_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
			# HELP elasticsearch_ingest_total_failed Cumulative failed ingest operations
			# TYPE elasticsearch_ingest_total_failed counter
			elasticsearch_ingest_total_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
			# HELP elasticsearch_ingest_total_time_in_millis Cumulative time spent preprocessing documents (ms)
			# TYPE elasticsearch_ingest_total_time_in_millis counter
			elasticsearch_ingest_total_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="127.0.0.1",name="bVrN1Hx"} 0
		`,
		},
		{
			name: "6.8.8",
			file: "../fixtures/nodestats/6.8.8.json",
			want: `
			# HELP elasticsearch_ingest_total_count Total documents processed over the node's lifetime
			# TYPE elasticsearch_ingest_total_count counter
			elasticsearch_ingest_total_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
			# HELP elasticsearch_ingest_total_current Documents actively being preprocessed right now
			# TYPE elasticsearch_ingest_total_current gauge
			elasticsearch_ingest_total_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
			# HELP elasticsearch_ingest_total_failed Cumulative failed ingest operations
			# TYPE elasticsearch_ingest_total_failed counter
			elasticsearch_ingest_total_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
			# HELP elasticsearch_ingest_total_time_in_millis Cumulative time spent preprocessing documents (ms)
			# TYPE elasticsearch_ingest_total_time_in_millis counter
			elasticsearch_ingest_total_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui"} 0
			# HELP elasticsearch_ingest_pipeline_count Documents processed by the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_count counter
			elasticsearch_ingest_pipeline_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
			# HELP elasticsearch_ingest_pipeline_current Documents actively being preprocessed by the ingest pipeline right now
			# TYPE elasticsearch_ingest_pipeline_current gauge
			elasticsearch_ingest_pipeline_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
			# HELP elasticsearch_ingest_pipeline_failed Cumulative failed operations in the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_failed counter
			elasticsearch_ingest_pipeline_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
			# HELP elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes Bytes ingested by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
			# HELP elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes Bytes produced by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
			# HELP elasticsearch_ingest_pipeline_time_in_millis Cumulative time spent preprocessing documents in the ingest pipeline (ms)
			# TYPE elasticsearch_ingest_pipeline_time_in_millis counter
			elasticsearch_ingest_pipeline_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2"} 0
			elasticsearch_ingest_pipeline_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_6"} 0
		`,
		},
		{
			name: "7.13.1",
			file: "../fixtures/nodestats/7.13.1.json",
			want: `
			# HELP elasticsearch_ingest_total_count Total documents processed over the node's lifetime
			# TYPE elasticsearch_ingest_total_count counter
			elasticsearch_ingest_total_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
			# HELP elasticsearch_ingest_total_current Documents actively being preprocessed right now
			# TYPE elasticsearch_ingest_total_current gauge
			elasticsearch_ingest_total_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
			# HELP elasticsearch_ingest_total_failed Cumulative failed ingest operations
			# TYPE elasticsearch_ingest_total_failed counter
			elasticsearch_ingest_total_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
			# HELP elasticsearch_ingest_total_time_in_millis Cumulative time spent preprocessing documents (ms)
			# TYPE elasticsearch_ingest_total_time_in_millis counter
			elasticsearch_ingest_total_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb"} 0
			# HELP elasticsearch_ingest_pipeline_count Documents processed by the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_count counter
			elasticsearch_ingest_pipeline_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
			# HELP elasticsearch_ingest_pipeline_current Documents actively being preprocessed by the ingest pipeline right now
			# TYPE elasticsearch_ingest_pipeline_current gauge
			elasticsearch_ingest_pipeline_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
			# HELP elasticsearch_ingest_pipeline_failed Cumulative failed operations in the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_failed counter
			elasticsearch_ingest_pipeline_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
			# HELP elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes Bytes ingested by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
			# HELP elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes Bytes produced by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
			# HELP elasticsearch_ingest_pipeline_time_in_millis Cumulative time spent preprocessing documents in the ingest pipeline (ms)
			# TYPE elasticsearch_ingest_pipeline_time_in_millis counter
			elasticsearch_ingest_pipeline_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6"} 0
			elasticsearch_ingest_pipeline_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_7"} 0
		`,
		},
		{
			name: "9.4.10",
			file: "../fixtures/nodestats/9.4.10.json",
			want: `
			# HELP elasticsearch_ingest_total_count Total documents processed over the node's lifetime
			# TYPE elasticsearch_ingest_total_count counter
			elasticsearch_ingest_total_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 25891
			elasticsearch_ingest_total_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 23514
			elasticsearch_ingest_total_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 36026
			# HELP elasticsearch_ingest_total_current Documents actively being preprocessed right now
			# TYPE elasticsearch_ingest_total_current gauge
			elasticsearch_ingest_total_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
			elasticsearch_ingest_total_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
			elasticsearch_ingest_total_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
			# HELP elasticsearch_ingest_total_failed Cumulative failed ingest operations
			# TYPE elasticsearch_ingest_total_failed counter
			elasticsearch_ingest_total_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 0
			elasticsearch_ingest_total_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 0
			elasticsearch_ingest_total_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 0
			# HELP elasticsearch_ingest_total_time_in_millis Cumulative time spent preprocessing documents (ms)
			# TYPE elasticsearch_ingest_total_time_in_millis counter
			elasticsearch_ingest_total_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001"} 234
			elasticsearch_ingest_total_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002"} 179
			elasticsearch_ingest_total_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003"} 499
			# HELP elasticsearch_ingest_pipeline_count Documents processed by the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_count counter
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 2225
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 23666
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 68
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 23446
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 1827
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 34199
			elasticsearch_ingest_pipeline_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			# HELP elasticsearch_ingest_pipeline_current Documents actively being preprocessed by the ingest pipeline right now
			# TYPE elasticsearch_ingest_pipeline_current gauge
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			# HELP elasticsearch_ingest_pipeline_failed Cumulative failed operations in the ingest pipeline
			# TYPE elasticsearch_ingest_pipeline_failed counter
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 0
			elasticsearch_ingest_pipeline_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			# HELP elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes Bytes ingested by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 4.7465799e+07
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 4.7024644e+07
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 6.8590352e+07
			elasticsearch_ingest_pipeline_ingested_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			# HELP elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes Bytes produced by the pipeline when it was the first pipeline to process a document
			# TYPE elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes counter
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 4.8956757e+07
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 4.8501742e+07
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 0
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 7.0744889e+07
			elasticsearch_ingest_pipeline_produced_as_first_pipeline_bytes{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			# HELP elasticsearch_ingest_pipeline_time_in_millis Cumulative time spent preprocessing documents in the ingest pipeline (ms)
			# TYPE elasticsearch_ingest_pipeline_time_in_millis counter
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 156
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 78
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 71
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 108
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json"} 337
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0"} 162
			elasticsearch_ingest_pipeline_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3"} 0
		`,
		},
	})
}

func TestNodesIngestProcessors(t *testing.T) {
	runIngestCases(t, NewNodesIngestProcessors, []ingestTestCase{
		{
			name: "6.8.8",
			file: "../fixtures/nodestats/6.8.8.json",
			want: `
			# HELP elasticsearch_ingest_processor_count Documents processed by the ingest processor
			# TYPE elasticsearch_ingest_processor_count counter
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="rename",type="rename"} 0
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="script",type="script"} 0
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="set",type="set"} 0
			# HELP elasticsearch_ingest_processor_current Documents actively being preprocessed by the ingest processor right now
			# TYPE elasticsearch_ingest_processor_current gauge
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="rename",type="rename"} 0
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="script",type="script"} 0
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="set",type="set"} 0
			# HELP elasticsearch_ingest_processor_failed Cumulative failed operations in the ingest processor
			# TYPE elasticsearch_ingest_processor_failed counter
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="rename",type="rename"} 0
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="script",type="script"} 0
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="set",type="set"} 0
			# HELP elasticsearch_ingest_processor_time_in_millis Cumulative time spent preprocessing documents in the ingest processor (ms)
			# TYPE elasticsearch_ingest_processor_time_in_millis counter
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="rename",type="rename"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="script",type="script"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="9_P7yui",pipeline="xpack_monitoring_2",processor="set",type="set"} 0
		`,
		},
		{
			name: "7.13.1",
			file: "../fixtures/nodestats/7.13.1.json",
			want: `
			# HELP elasticsearch_ingest_processor_count Documents processed by the ingest processor
			# TYPE elasticsearch_ingest_processor_count counter
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_count{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="script",type="script"} 0
			# HELP elasticsearch_ingest_processor_current Documents actively being preprocessed by the ingest processor right now
			# TYPE elasticsearch_ingest_processor_current gauge
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_current{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="script",type="script"} 0
			# HELP elasticsearch_ingest_processor_failed Cumulative failed operations in the ingest processor
			# TYPE elasticsearch_ingest_processor_failed counter
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_failed{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="script",type="script"} 0
			# HELP elasticsearch_ingest_processor_time_in_millis Cumulative time spent preprocessing documents in the ingest processor (ms)
			# TYPE elasticsearch_ingest_processor_time_in_millis counter
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="gsub",type="gsub"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="elasticsearch",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="172.17.0.2",name="aaf5a8a0bceb",pipeline="xpack_monitoring_6",processor="script",type="script"} 0
		`,
		},
		{
			name: "9.4.10",
			file: "../fixtures/nodestats/9.4.10.json",
			want: `
			# HELP elasticsearch_ingest_processor_count Documents processed by the ingest processor
			# TYPE elasticsearch_ingest_processor_count counter
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 2225
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 2225
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 23666
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 23666
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 23666
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 23666
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 68
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 68
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 23446
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 23446
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 23446
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 23446
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 1827
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 1827
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 34199
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 34199
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 34199
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 34199
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_count{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			# HELP elasticsearch_ingest_processor_current Documents actively being preprocessed by the ingest processor right now
			# TYPE elasticsearch_ingest_processor_current gauge
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_current{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			# HELP elasticsearch_ingest_processor_failed Cumulative failed operations in the ingest processor
			# TYPE elasticsearch_ingest_processor_failed counter
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_failed{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			# HELP elasticsearch_ingest_processor_time_in_millis Cumulative time spent preprocessing documents in the ingest processor (ms)
			# TYPE elasticsearch_ingest_processor_time_in_millis counter
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 24
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 125
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 36
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 4
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 5
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 6
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.11",name="instance-0000000001",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 3
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 66
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 56
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 5
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 6
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 6
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.12",name="instance-0000000002",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="json",type="json"} 33
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-7",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="filebeat-9.4.10-elasticsearch-server-pipeline-json",processor="pipeline:filebeat-9.4.10-elasticsearch-server-pipeline-json-8",type="pipeline"} 296
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:global@custom",type="pipeline"} 69
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.integration@custom",type="pipeline"} 16
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics-elasticsearch.stack_monitoring.node@custom",type="pipeline"} 14
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-elasticsearch.stack_monitoring.node-1.24.0",processor="pipeline:metrics@custom",type="pipeline"} 13
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:global@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.integration@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics-kubernetes.state_persistentvolume@custom",type="pipeline"} 0
			elasticsearch_ingest_processor_time_in_millis{cluster="example-cluster",es_client_node="true",es_data_node="true",es_ingest_node="true",es_master_node="true",host="10.0.0.13",name="instance-0000000003",pipeline="metrics-kubernetes.state_persistentvolume-1.85.3",processor="pipeline:metrics@custom",type="pipeline"} 0
		`,
		},
	})
}

func TestNodesIngestRequestPath(t *testing.T) {
	tests := []struct {
		name string
		all  bool
		node string
		want string
	}{
		{"all nodes", true, "_local", "/_nodes/stats/ingest"},
		{"local node", false, "_local", "/_nodes/_local/stats/ingest"},
		{"named node", false, "foo", "/_nodes/foo/stats/ingest"},
	}
	fixture, err := os.ReadFile("../fixtures/nodestats/7.13.1.json")
	if err != nil {
		t.Fatal(err)
	}

	for name, factory := range map[string]factoryFunc{
		"nodes_ingest":            NewNodesIngest,
		"nodes_ingest_processors": NewNodesIngestProcessors,
	} {
		for _, tt := range tests {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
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
				c := newTestIngest(t, factory, u, tt.all, tt.node)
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
}

func newTestIngest(t *testing.T, factory factoryFunc, u *url.URL, all bool, node string) prometheus.Collector {
	t.Helper()

	c, err := factory(collectorConfig{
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
