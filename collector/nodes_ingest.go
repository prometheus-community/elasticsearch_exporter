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
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	defaultIngestPipelineLabels  = append(defaultNodeLabels, "pipeline")
	defaultIngestProcessorLabels = append(defaultNodeLabels, "pipeline", "processor", "type")
)

func init() {
	registerCollector("nodes_ingest", defaultDisabled, NewNodesIngest)
	registerCollector("nodes_ingest_processors", defaultDisabled, NewNodesIngestProcessors)
}

type ingestTotalMetric struct {
	Type   prometheus.ValueType
	Desc   *prometheus.Desc
	Value  func(ingestStats NodeStatsIngestResponse) float64
	Labels func(cluster string, node NodeStatsNodeResponse) []string
}

type ingestPipelineMetric struct {
	Type   prometheus.ValueType
	Desc   *prometheus.Desc
	Value  func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64
	Labels func(cluster string, node NodeStatsNodeResponse, pipeline string) []string
}

type ingestProcessorMetric struct {
	Type   prometheus.ValueType
	Desc   *prometheus.Desc
	Value  func(ingestProcessorStats NodeStatsIngestStats) float64
	Labels func(cluster string, node NodeStatsNodeResponse, pipeline, processor, processorType string) []string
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

// NodesIngest exposes node-wide and per-pipeline ingest stats.
type NodesIngest struct {
	logger *slog.Logger
	hc     *http.Client
	u      *url.URL
	cfg    NodesConfig

	totalMetrics    []*ingestTotalMetric
	pipelineMetrics []*ingestPipelineMetric
}

// NewNodesIngest defines the node-wide and per-pipeline ingest metrics.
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
		pipelineMetrics: []*ingestPipelineMetric{
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "count"),
					"Documents processed by the ingest pipeline",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.Count)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "time_in_millis"),
					"Cumulative time spent preprocessing documents in the ingest pipeline (ms)",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.TimeInMillis)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "failed"),
					"Cumulative failed operations in the ingest pipeline",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.Failed)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
			},
			{
				Type: prometheus.GaugeValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "current"),
					"Documents actively being preprocessed by the ingest pipeline right now",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.Current)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "ingested_as_first_pipeline_bytes"),
					"Bytes ingested by the pipeline when it was the first pipeline to process a document",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.IngestedAsFirstPipelineInBytes)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_pipeline", "produced_as_first_pipeline_bytes"),
					"Bytes produced by the pipeline when it was the first pipeline to process a document",
					defaultIngestPipelineLabels, nil,
				),
				Value: func(ingestPipelineStats NodeStatsIngestPipelinesResponse) float64 {
					return float64(ingestPipelineStats.ProducedAsFirstPipelineInBytes)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline)
				},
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

		for pipeline, pstats := range node.Ingest.Pipelines {
			for _, metric := range c.pipelineMetrics {
				ch <- prometheus.MustNewConstMetric(
					metric.Desc,
					metric.Type,
					metric.Value(pstats),
					metric.Labels(resp.ClusterName, node, pipeline)...,
				)
			}
		}
	}
	return nil
}

// NodesIngestProcessors exposes per-processor ingest stats. It is separate
// from NodesIngest because it has the highest series cardinality.
type NodesIngestProcessors struct {
	logger *slog.Logger
	hc     *http.Client
	u      *url.URL
	cfg    NodesConfig

	processorMetrics []*ingestProcessorMetric
}

// NewNodesIngestProcessors defines the per-processor ingest metrics.
func NewNodesIngestProcessors(cfg collectorConfig) (Collector, error) {
	return &NodesIngestProcessors{
		logger: cfg.logger,
		hc:     cfg.hc,
		u:      cfg.u,
		cfg:    cfg.nodes,

		processorMetrics: []*ingestProcessorMetric{
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_processor", "count"),
					"Documents processed by the ingest processor",
					defaultIngestProcessorLabels, nil,
				),
				Value: func(ingestProcessorStats NodeStatsIngestStats) float64 {
					return float64(ingestProcessorStats.Count)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline, processor, processorType string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline, processor, processorType)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_processor", "time_in_millis"),
					"Cumulative time spent preprocessing documents in the ingest processor (ms)",
					defaultIngestProcessorLabels, nil,
				),
				Value: func(ingestProcessorStats NodeStatsIngestStats) float64 {
					return float64(ingestProcessorStats.TimeInMillis)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline, processor, processorType string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline, processor, processorType)
				},
			},
			{
				Type: prometheus.CounterValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_processor", "failed"),
					"Cumulative failed operations in the ingest processor",
					defaultIngestProcessorLabels, nil,
				),
				Value: func(ingestProcessorStats NodeStatsIngestStats) float64 {
					return float64(ingestProcessorStats.Failed)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline, processor, processorType string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline, processor, processorType)
				},
			},
			{
				Type: prometheus.GaugeValue,
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, "ingest_processor", "current"),
					"Documents actively being preprocessed by the ingest processor right now",
					defaultIngestProcessorLabels, nil,
				),
				Value: func(ingestProcessorStats NodeStatsIngestStats) float64 {
					return float64(ingestProcessorStats.Current)
				},
				Labels: func(cluster string, node NodeStatsNodeResponse, pipeline, processor, processorType string) []string {
					return append(defaultNodeLabelValues(cluster, node), pipeline, processor, processorType)
				},
			},
		},
	}, nil
}

// Update gets ingest processor metric values.
func (c *NodesIngestProcessors) Update(ctx context.Context, _ UpdateContext, ch chan<- prometheus.Metric) error {
	resp, err := fetchNodesIngestStats(ctx, c.hc, c.logger, c.u, c.cfg)
	if err != nil {
		return fmt.Errorf("failed to fetch and decode node ingest stats: %w", err)
	}

	for _, node := range resp.Nodes {
		for pipeline, pstats := range node.Ingest.Pipelines {
			for _, processors := range pstats.Processors {
				for processor, procStats := range processors {
					processorType := procStats.Type
					if processorType == "" {
						// Elasticsearch 6.x does not report the type, the name is "<type>[:<tag>]"
						processorType, _, _ = strings.Cut(processor, ":")
					}
					for _, metric := range c.processorMetrics {
						ch <- prometheus.MustNewConstMetric(
							metric.Desc,
							metric.Type,
							metric.Value(procStats.Stats),
							metric.Labels(resp.ClusterName, node, pipeline, processor, processorType)...,
						)
					}
				}
			}
		}
	}
	return nil
}
