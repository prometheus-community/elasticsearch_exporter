---
title: Getting Started
sort_rank: 2
---
# Getting Started

## Install

The exporter is a single static binary with no runtime dependencies, distributed as a container image and as release tarballs. Pick whichever fits your environment — the rest of this page is the same either way.

### Docker

```bash
docker pull quay.io/prometheuscommunity/elasticsearch-exporter
```

See [Docker Images](docker.md) for the other registries, the tagging scheme, and details about the image itself.

### Prebuilt binary

Download the tarball for your platform from the [releases page](https://github.com/prometheus-community/elasticsearch_exporter/releases) and extract it:

```bash
VERSION=1.11.0
curl -LO "https://github.com/prometheus-community/elasticsearch_exporter/releases/download/v${VERSION}/elasticsearch_exporter-${VERSION}.linux-amd64.tar.gz"
tar xzf "elasticsearch_exporter-${VERSION}.linux-amd64.tar.gz"
cd "elasticsearch_exporter-${VERSION}.linux-amd64"
```

Builds are published for Linux, macOS, Windows, and several BSDs across a range of architectures.

### Kubernetes

The `prometheus-elasticsearch-exporter` [Helm chart](https://github.com/prometheus-community/helm-charts/tree/main/charts/prometheus-elasticsearch-exporter) is the usual way to deploy the exporter on Kubernetes:

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install [RELEASE_NAME] prometheus-community/prometheus-elasticsearch-exporter
```

It's a Prometheus Community project like this one, but it lives in the [helm-charts](https://github.com/prometheus-community/helm-charts) repository and has its own maintainers — report chart problems there, not here.

### From source

```bash
git clone https://github.com/prometheus-community/elasticsearch_exporter.git
cd elasticsearch_exporter
make build
```

### Elsewhere

Third parties may also package the exporter. Those packages are not produced or supported by this project; their contents and versions may differ from the official releases above.

## Run the exporter

Point the exporter at an existing cluster with `--es.uri`. There is no default: without it, `/metrics` contains no Elasticsearch metrics. With Docker:

```bash
docker run \
  -p 9114:9114 \
  -e ES_USERNAME=elasticsearch_exporter \
  -e ES_PASSWORD=password \
  quay.io/prometheuscommunity/elasticsearch-exporter \
  --es.uri="https://my-elasticsearch-host:9200"
```

Or, with the binary:

```bash
export ES_USERNAME=elasticsearch_exporter
export ES_PASSWORD=password
./elasticsearch_exporter --es.uri="https://my-elasticsearch-host:9200"
```

Leave out the two variables if the cluster doesn't require authentication. If its certificate is signed by a private CA, as with the certificates Elasticsearch generates on first start, also pass the CA with [`--es.ca`](connecting.md#tls).

By default, node metrics cover only the node the exporter connects to. Add `--es.all` to cover every node in the cluster — see [Choosing which nodes to report](connecting.md#choosing-which-nodes-to-report).

## Verify it's working

By default the exporter listens on port `9114` and serves metrics at `/metrics`:

```bash
curl "http://localhost:9114/metrics"
```

You should see metrics prefixed with `elasticsearch_`, along with the exporter's own internal metrics (`go_*`, `promhttp_*`, etc). Check that each collector succeeded:

```
elasticsearch_scrape_success{collector="cluster-health"} 1
elasticsearch_scrape_success{collector="cluster-info"} 1
elasticsearch_scrape_success{collector="nodes"} 1
```

A value of `0` means the collector failed; the exporter's log has the reason. A `403` there means the user lacks a [privilege](permissions.md).

## Point Prometheus at it

Add a scrape job to your Prometheus configuration:

```yaml
scrape_configs:
  - job_name: elasticsearch
    static_configs:
      - targets: ["127.0.0.1:9114"] # replace with the exporter's actual host:port
```

`/metrics` still responds successfully when the cluster is unreachable, so Prometheus's `up` metric only tells you about the exporter. Alert on `elasticsearch_scrape_success == 0` as well.

## Next steps

- [Configure](configuration.md) which collectors are enabled.
- Give the exporter's user the right [privileges](permissions.md).
- Review [secrets](secrets.md) options before running this in anything beyond a local test.
