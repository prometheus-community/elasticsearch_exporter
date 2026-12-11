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
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/blang/semver/v4"
	"github.com/imdario/mergo"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	registerCollector("clustersettings", defaultDisabled, NewClusterSettings)
}

type ClusterSettingsCollector struct {
	logger *slog.Logger
	u      *url.URL
	hc     *http.Client
}

func NewClusterSettings(cfg collectorConfig) (Collector, error) {
	return &ClusterSettingsCollector{
		logger: cfg.logger,
		u:      cfg.u,
		hc:     cfg.hc,
	}, nil
}

var clusterSettingsDesc = map[string]*prometheus.Desc{
	"shardAllocationEnabled": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_stats", "shard_allocation_enabled"),
		"Current mode of cluster wide shard routing allocation settings.",
		nil, nil,
	),

	"maxShardsPerNode": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_stats", "max_shards_per_node"),
		"Current maximum number of shards per node setting.",
		nil, nil,
	),

	"thresholdEnabled": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation", "threshold_enabled"),
		"Is disk allocation decider enabled.",
		nil, nil,
	),

	"floodStageRatio": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "flood_stage_ratio"),
		"Flood stage watermark as a ratio.",
		nil, nil,
	),

	"highRatio": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "high_ratio"),
		"High watermark for disk usage as a ratio.",
		nil, nil,
	),

	"lowRatio": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "low_ratio"),
		"Low watermark for disk usage as a ratio.",
		nil, nil,
	),

	"floodStageBytes": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "flood_stage_bytes"),
		"Flood stage watermark as in bytes.",
		nil, nil,
	),

	"highBytes": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "high_bytes"),
		"High watermark for disk usage in bytes.",
		nil, nil,
	),

	"lowBytes": prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "clustersettings_allocation_watermark", "low_bytes"),
		"Low watermark for disk usage in bytes.",
		nil, nil,
	),
}

// clusterSettingsResponse is a representation of a Elasticsearch Cluster Settings
type clusterSettingsResponse struct {
	Defaults   clusterSettingsSection `json:"defaults"`
	Persistent clusterSettingsSection `json:"persistent"`
	Transient  clusterSettingsSection `json:"transient"`
}

// clusterSettingsSection is a representation of a Elasticsearch Cluster Settings
type clusterSettingsSection struct {
	Cluster clusterSettingsCluster `json:"cluster"`
}

// clusterSettingsCluster is a representation of a Elasticsearch clusterSettingsCluster Settings
type clusterSettingsCluster struct {
	Routing clusterSettingsRouting `json:"routing"`
	// This can be either a JSON object (which does not contain the value we are interested in) or a string
	MaxShardsPerNode interface{} `json:"max_shards_per_node"`
}

// clusterSettingsRouting is a representation of a Elasticsearch Cluster shard routing configuration
type clusterSettingsRouting struct {
	Allocation clusterSettingsAllocation `json:"allocation"`
}

// clusterSettingsAllocation is a representation of a Elasticsearch Cluster shard routing allocation settings
type clusterSettingsAllocation struct {
	Enabled string              `json:"enable"`
	Disk    clusterSettingsDisk `json:"disk"`
}

// clusterSettingsDisk is a representation of a Elasticsearch Cluster shard routing disk allocation settings
type clusterSettingsDisk struct {
	ThresholdEnabled string                   `json:"threshold_enabled"`
	Watermark        clusterSettingsWatermark `json:"watermark"`
}

// clusterSettingsWatermark is representation of Elasticsearch Cluster shard routing disk allocation watermark settings
type clusterSettingsWatermark struct {
	FloodStage interface{} `json:"flood_stage"`
	High       interface{} `json:"high"`
	Low        interface{} `json:"low"`
}

func (c *ClusterSettingsCollector) Update(ctx context.Context, uc UpdateContext, ch chan<- prometheus.Metric) error {
	u := c.u.ResolveReference(&url.URL{Path: "_cluster/settings"})
	q := u.Query()
	q.Set("include_defaults", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			c.logger.Warn("failed to close response body", "err", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP Request failed with code %d", resp.StatusCode)
	}

	bts, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var data clusterSettingsResponse
	if err := json.Unmarshal(bts, &data); err != nil {
		return err
	}

	// Merge all settings into one struct
	merged := data.Defaults

	err = mergo.Merge(&merged, data.Persistent, mergo.WithOverride)
	if err != nil {
		return err
	}
	err = mergo.Merge(&merged, data.Transient, mergo.WithOverride)
	if err != nil {
		return err
	}

	// Max shards per node
	maxShardsPerNodeValue := merged.Cluster.MaxShardsPerNode
	if ignoreDefaultMaxShardsPerNode(ctx, uc) &&
		!isString(data.Persistent.Cluster.MaxShardsPerNode) &&
		!isString(data.Transient.Cluster.MaxShardsPerNode) {
		// Elasticsearch < 7.9 reads cluster.max_shards_per_node only from the
		// cluster state (persistent and transient settings) when it enforces the
		// shard limit. A value in elasticsearch.yml shows up under "defaults" but
		// is ignored, so the effective limit is the built-in default.
		maxShardsPerNodeValue = defaultMaxShardsPerNode
	}
	if maxShardsPerNodeString, ok := maxShardsPerNodeValue.(string); ok {
		maxShardsPerNode, err := strconv.ParseInt(maxShardsPerNodeString, 10, 64)
		if err == nil {
			ch <- prometheus.MustNewConstMetric(
				clusterSettingsDesc["maxShardsPerNode"],
				prometheus.GaugeValue,
				float64(maxShardsPerNode),
			)
		}
	}

	// Shard allocation enabled
	shardAllocationMap := map[string]int{
		"all":           0,
		"primaries":     1,
		"new_primaries": 2,
		"none":          3,
	}

	ch <- prometheus.MustNewConstMetric(
		clusterSettingsDesc["shardAllocationEnabled"],
		prometheus.GaugeValue,
		float64(shardAllocationMap[merged.Cluster.Routing.Allocation.Enabled]),
	)

	// Threshold enabled
	thresholdMap := map[string]int{
		"false": 0,
		"true":  1,
	}

	ch <- prometheus.MustNewConstMetric(
		clusterSettingsDesc["thresholdEnabled"],
		prometheus.GaugeValue,
		float64(thresholdMap[merged.Cluster.Routing.Allocation.Disk.ThresholdEnabled]),
	)

	// Watermark bytes or ratio metrics
	watermarkFlood, err := parseWatermarkValue(merged.Cluster.Routing.Allocation.Disk.Watermark.FloodStage)
	if err != nil {
		c.logger.Error("failed to parse flood stage watermark", "err", err)
	} else {
		if strings.HasSuffix(strings.ToLower(watermarkFlood), "b") {
			floodStageBytes, err := getValueInBytes(watermarkFlood)
			if err != nil {
				c.logger.Error("failed to parse flood_stage bytes", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["floodStageBytes"],
					prometheus.GaugeValue,
					floodStageBytes,
				)
			}
		} else {
			floodStageRatio, err := getValueAsRatio(watermarkFlood)
			if err != nil {
				c.logger.Error("failed to parse flood_stage ratio", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["floodStageRatio"],
					prometheus.GaugeValue,
					floodStageRatio,
				)
			}
		}
	}

	watermarkHigh, err := parseWatermarkValue(merged.Cluster.Routing.Allocation.Disk.Watermark.High)
	if err != nil {
		c.logger.Error("failed to parse high watermark", "err", err)
	} else {
		if strings.HasSuffix(strings.ToLower(watermarkHigh), "b") {
			highBytes, err := getValueInBytes(watermarkHigh)
			if err != nil {
				c.logger.Error("failed to parse high bytes", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["highBytes"],
					prometheus.GaugeValue,
					highBytes,
				)
			}
		} else {
			highRatio, err := getValueAsRatio(watermarkHigh)
			if err != nil {
				c.logger.Error("failed to parse high ratio", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["highRatio"],
					prometheus.GaugeValue,
					highRatio,
				)
			}
		}
	}

	watermarkLow, err := parseWatermarkValue(merged.Cluster.Routing.Allocation.Disk.Watermark.Low)
	if err != nil {
		c.logger.Error("failed to parse low watermark", "err", err)
	} else {
		if strings.HasSuffix(strings.ToLower(watermarkLow), "b") {
			lowBytes, err := getValueInBytes(watermarkLow)
			if err != nil {
				c.logger.Error("failed to parse low bytes", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["lowBytes"],
					prometheus.GaugeValue,
					lowBytes,
				)
			}
		} else {
			lowRatio, err := getValueAsRatio(watermarkLow)
			if err != nil {
				c.logger.Error("failed to parse low ratio", "err", err)
			} else {
				ch <- prometheus.MustNewConstMetric(
					clusterSettingsDesc["lowRatio"],
					prometheus.GaugeValue,
					lowRatio,
				)
			}
		}
	}

	return nil
}

// defaultMaxShardsPerNode is the built-in default of cluster.max_shards_per_node.
const defaultMaxShardsPerNode = "1000"

// shardLimitReadsNodeSettings is the first version where the shard limit
// validator reads cluster.max_shards_per_node from node settings
// (elasticsearch.yml) as well as from the cluster state.
var shardLimitReadsNodeSettings = semver.MustParse("7.9.0")

// ignoreDefaultMaxShardsPerNode reports whether the cluster runs a version that
// ignores a cluster.max_shards_per_node value set in elasticsearch.yml. It
// returns false when the version is unknown.
func ignoreDefaultMaxShardsPerNode(ctx context.Context, uc UpdateContext) bool {
	if uc == nil {
		return false
	}
	info, err := uc.GetClusterInfo(ctx)
	if err != nil || info.Version.Number == "" {
		return false
	}
	v, err := semver.ParseTolerant(info.Version.Number)
	if err != nil {
		return false
	}
	return v.LT(shardLimitReadsNodeSettings)
}

func isString(v interface{}) bool {
	_, ok := v.(string)
	return ok
}

func parseWatermarkValue(value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case map[string]interface{}:
		if val, ok := v["value"].(string); ok {
			return val, nil
		}
		return "", fmt.Errorf("unexpected structure in watermark value: %v", v)
	default:
		return "", fmt.Errorf("unsupported type for watermark value: %T", v)
	}
}

func getValueInBytes(value string) (float64, error) {
	type UnitValue struct {
		unit string
		val  float64
	}

	unitValues := []UnitValue{
		{"pb", 1024 * 1024 * 1024 * 1024 * 1024},
		{"tb", 1024 * 1024 * 1024 * 1024},
		{"gb", 1024 * 1024 * 1024},
		{"mb", 1024 * 1024},
		{"kb", 1024},
		{"b", 1},
	}

	lowerValue := strings.ToLower(value)
	for _, uv := range unitValues {
		if strings.HasSuffix(lowerValue, uv.unit) {
			numberStr := strings.TrimSuffix(lowerValue, uv.unit)

			number, err := strconv.ParseFloat(numberStr, 64)
			if err != nil {
				return 0, err
			}
			return number * uv.val, nil
		}
	}

	return 0, fmt.Errorf("failed to convert unit %s to bytes", value)
}

func getValueAsRatio(value string) (float64, error) {
	if strings.HasSuffix(value, "%") {
		percentValue, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
		if err != nil {
			return 0, err
		}

		return percentValue / 100, nil
	}

	ratio, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}

	return ratio, nil
}
