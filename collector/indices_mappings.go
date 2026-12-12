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
	"log/slog"
	"net/http"
	"net/url"
	"path"

	"github.com/prometheus/client_golang/prometheus"
)

var indicesMappingsFields = prometheus.NewDesc(
	prometheus.BuildFQName(namespace, "indices_mappings_stats", "fields"),
	"Current number fields within cluster.",
	[]string{"index"}, nil,
)

func init() {
	registerCollector("indices-mappings", defaultDisabled, NewIndicesMappings)
}

// IndicesMappings information struct
type IndicesMappings struct {
	logger *slog.Logger
	hc     *http.Client
	u      *url.URL
}

// IndicesMappingsResponse is a representation of elasticsearch mappings for each index
type IndicesMappingsResponse map[string]IndexMapping

// IndexMapping defines the struct of the tree for the mappings of each index
type IndexMapping struct {
	Mappings IndexMappings `json:"mappings"`
}

// IndexMappings defines all index mappings
type IndexMappings struct {
	Properties IndexMappingProperties `json:"properties"`
}

// IndexMappingProperties defines all the properties of the current mapping
type IndexMappingProperties map[string]*IndexMappingProperty

// IndexMappingFields defines all the fields of the current mapping
type IndexMappingFields map[string]*IndexMappingField

// IndexMappingProperty defines a single property of the current index properties
type IndexMappingProperty struct {
	Type       *string                `json:"type"`
	Properties IndexMappingProperties `json:"properties"`
	Fields     IndexMappingFields     `json:"fields"`
}

// IndexMappingField defines a single property of the current index field
type IndexMappingField struct {
	Type       *string                `json:"type"`
	Properties IndexMappingProperties `json:"properties"`
	Fields     IndexMappingFields     `json:"fields"`
}

// NewIndicesMappings defines Indices IndexMappings Prometheus metrics
func NewIndicesMappings(cfg collectorConfig) (Collector, error) {
	return &IndicesMappings{
		logger: cfg.logger,
		hc:     cfg.hc,
		u:      cfg.u,
	}, nil
}

func countFieldsRecursive(properties IndexMappingProperties, fieldCounter float64) float64 {
	// iterate over all properties
	for _, property := range properties {
		if property.Type != nil && *property.Type != "object" {
			// property has a type set - counts as a field unless the value is object
			// as the recursion below will handle counting that
			fieldCounter++

			// iterate over all fields of that property
			for _, field := range property.Fields {
				// field has a type set - counts as a field
				if field.Type != nil {
					fieldCounter++
				}
			}
		}

		// count recursively in case the property has more properties
		if property.Properties != nil {
			fieldCounter = 1 + countFieldsRecursive(property.Properties, fieldCounter)
		}
	}

	return fieldCounter
}

// Update gets all indices mappings metric values
func (im *IndicesMappings) Update(ctx context.Context, _ UpdateContext, ch chan<- prometheus.Metric) error {
	var imr IndicesMappingsResponse
	u := *im.u
	u.Path = path.Join(u.Path, "/_all/_mappings")

	if err := getAndDecodeURL(ctx, im.hc, im.logger, u.String(), &imr); err != nil {
		return err
	}

	for indexName, mappings := range imr {
		ch <- prometheus.MustNewConstMetric(
			indicesMappingsFields,
			prometheus.GaugeValue,
			countFieldsRecursive(mappings.Mappings.Properties, 0),
			indexName,
		)
	}
	return nil
}
