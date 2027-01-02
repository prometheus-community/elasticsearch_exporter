# Elasticsearch Exporter

[![CircleCI](https://circleci.com/gh/prometheus-community/elasticsearch_exporter.svg?style=svg)](https://circleci.com/gh/prometheus-community/elasticsearch_exporter)
[![Go Report Card](https://goreportcard.com/badge/github.com/prometheus-community/elasticsearch_exporter)](https://goreportcard.com/report/github.com/prometheus-community/elasticsearch_exporter)

Prometheus exporter for various metrics about Elasticsearch and OpenSearch, written in Go.

## Supported Versions

We support all currently supported versions of Elasticsearch and OpenSearch. This project will make reasonable attempts to maintain compatibility with previous versions but considerations will be made for code maintainability and favoring supported versions. Where Elasticsearch and OpenSearch diverge, this project will make reasonable attempts to maintain compatibility with both. Some collectors may only be compatible with one or the other.

## Quick start

```bash
docker run --rm -p 9114:9114 \
  -e ES_USERNAME=elasticsearch_exporter \
  -e ES_PASSWORD=password \
  quay.io/prometheuscommunity/elasticsearch-exporter:latest \
  --es.uri="https://my-elasticsearch-host:9200"
```

Metrics are then served at <http://localhost:9114/metrics>. Leave out the two variables if the cluster doesn't require authentication.

Prebuilt binaries are on the [releases page](https://github.com/prometheus-community/elasticsearch_exporter/releases), and there is a [Helm chart](https://github.com/prometheus-community/helm-charts/tree/main/charts/prometheus-elasticsearch-exporter) for Kubernetes. See [Getting Started](docs/getting-started.md) for all the ways to install the exporter and how to scrape it with Prometheus.

## Documentation

- [Overview](docs/README.md)
- [Getting Started](docs/getting-started.md): install the exporter and scrape your first metrics.
- [Docker Images](docs/docker.md): registries, tags, and Docker Compose.
- [Configuration](docs/configuration.md): collectors, flags, environment variables, and the config file.
- [Connecting to Elasticsearch](docs/connecting.md): choosing nodes, scraping many clusters through `/probe`, TLS, and timeouts.
- [Security Privileges](docs/permissions.md): the privileges each collector needs, with a ready-made role.
- [Secrets](docs/secrets.md): supplying credentials and protecting the exporter's endpoint.
- [Amazon OpenSearch Service](docs/aws-opensearch.md): IAM authentication.

Run `elasticsearch_exporter --help` for the flags in the version you're running.

## Metrics

See the [metrics documentation](metrics.md)

## Mixin, Dashboards, Alerts & Recording Rules

The [Elasticsearch mixin](elasticsearch-mixin/README.md) is a [Prometheus monitoring mixin](https://monitoring.mixins.dev/) with a [Grafana](https://grafana.com) dashboard built on this exporter's metrics. Import the [compiled dashboard](elasticsearch-mixin/compiled/dashboards/cluster.json) into Grafana as is, or use the Jsonnet source to customize it or include it in your own monitoring setup.

We also provide example [Prometheus](https://prometheus.io) [alerts and recording rules](examples/prometheus/elasticsearch.rules.yml) and a [Kubernetes](https://kubernetes.io) [Deployment](examples/kubernetes/deployment.yml).

The example dashboard needs the [node_exporter](https://github.com/prometheus/node_exporter) installed. In order to select the nodes that belong to the Elasticsearch cluster, we rely on a label `cluster`.
Depending on your setup, it can derived from the platform metadata:

For example on [GCE](https://cloud.google.com)

```
- source_labels: [__meta_gce_metadata_Cluster]
  separator: ;
  regex: (.*)
  target_label: cluster
  replacement: ${1}
  action: replace
```

Please refer to the [Prometheus SD documentation](https://prometheus.io/docs/operating/configuration/) to see which metadata labels can be used to create the `cluster` label.

## Credit & License

`elasticsearch_exporter` is maintained by the [Prometheus Community](https://www.prometheus.io/community/).

`elasticsearch_exporter` was then maintained by the nice folks from [JustWatch](https://www.justwatch.com/).
Then transferred this repository to the Prometheus Community in May 2021.

This package was originally created and maintained by [Eric Richardson](https://github.com/ewr),
who transferred this repository to us in January 2017.

Please refer to the Git commit log for a complete list of contributors.

## Contributing

We welcome any contributions. Please fork the project on GitHub and open
Pull Requests for any proposed changes.

Please note that we will not merge any changes that encourage insecure
behaviour. If in doubt please open an Issue first to discuss your proposal.
