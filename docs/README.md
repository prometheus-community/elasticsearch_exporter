---
title: elasticsearch_exporter Documentation
nav_title: Overview
sort_rank: 1
---
# elasticsearch_exporter Documentation

`elasticsearch_exporter` is a [Prometheus](https://prometheus.io/) exporter for Elasticsearch and OpenSearch metrics. It connects to a cluster over its HTTP API, queries the built-in monitoring endpoints on each scrape, and exposes the results as Prometheus metrics over HTTP.

It is a [Prometheus Community](https://github.com/prometheus-community) project.

## What it collects

The exporter only sends read requests to the cluster's own APIs, and needs no plugin on the cluster. Metrics are grouped into [collectors](configuration.md#collectors) that can be enabled or disabled individually, covering areas such as:

- **Cluster health** — cluster status, node counts, unassigned and relocating shards, pending tasks.
- **Nodes** — JVM memory and garbage collection, CPU and load, filesystem usage, thread pools, circuit breakers, caches, indexing and search activity.
- **Indices and shards** — document counts, store size, and indexing and search statistics per index or per shard (opt-in).
- **Index configuration** — mapped field counts, replica and shard settings, read-only indices (opt-in).
- **Lifecycle and backups** — ILM and SLM state, snapshot results and age (opt-in).
- **Cluster settings** — disk watermarks, shard limits, and allocation settings (opt-in).

Metrics from the cluster are prefixed with `elasticsearch_`, for OpenSearch too. Each collector's own result is exposed as `elasticsearch_scrape_success` and `elasticsearch_scrape_duration_seconds`. The [metrics list](/metrics.md) describes individual metrics.

Run `elasticsearch_exporter --help` for the authoritative list of collectors and flags in the version you're running.

## Supported versions

The exporter supports all currently supported versions of Elasticsearch and OpenSearch. Older versions often still work, but compatibility with them is best effort.

Some collectors use APIs that only Elasticsearch has: `ilm`, `slm`, and `health-report` don't work with OpenSearch. `health-report` also requires Elasticsearch 8.7 or newer.

## Deployment modes

The exporter can be run in either of two ways:

- **Single-target.** One exporter process per cluster, set with `--es.uri`, serving that cluster's metrics at `/metrics`.
- **Multi-target (`/probe`).** One exporter process scrapes many clusters, with the target chosen per HTTP request.

See [Connecting to Elasticsearch](connecting.md) for details on both.

## Documentation

**Start here**

- [Getting Started](getting-started.md) — run the exporter and scrape your first metrics.
- [Docker Images](docker.md) — where the images live and how to run them.

**Configuration and operation**

- [Configuring the Exporter](configuration.md) — collectors, flags, environment variables, and the config file.
- [Connecting to Elasticsearch](connecting.md) — single-target vs. multi-target, choosing nodes, TLS, timeouts.
- [Security Privileges](permissions.md) — the privileges the exporter's user needs.
- [Secrets](secrets.md) — ways to supply credentials without putting them on the command line.

**Environment-specific**

- [Running Against Amazon OpenSearch Service](aws-opensearch.md) — IAM authentication and setup notes.

## Dashboards and alerts

The repository ships a [Prometheus mixin](/elasticsearch-mixin/README.md) containing a Grafana dashboard built on these metrics, and [example alerting and recording rules](https://github.com/prometheus-community/elasticsearch_exporter/tree/master/examples/prometheus).

## Getting help

- Bugs and feature requests: [GitHub issues](https://github.com/prometheus-community/elasticsearch_exporter/issues).
- Questions and discussion: the `#prometheus` channel on [CNCF Slack](https://slack.cncf.io/).
