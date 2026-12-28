---
title: Configuring the Exporter
nav_title: Configuration
sort_rank: 5
---
# Configuring the Exporter

The exporter is configured through a combination of command-line flags, environment variables, and (optionally) a YAML config file. This page covers collectors and general settings; the connection and credentials are covered separately in [Connecting to Elasticsearch](connecting.md) and [Secrets](secrets.md).

## Collectors

Metrics are grouped into collectors. Most are enabled or disabled with `--collector.<name>` / `--no-collector.<name>`; the per-index and per-shard statistics use the older `--es.indices` and `--es.shards` flags.

Collectors are off by default when they're expensive, produce high-cardinality metrics, or need additional privileges. The [Security Privileges](permissions.md) page lists what each one requires.

### Cluster and nodes

| Collector | Default | What it tells you |
|---|---|---|
| `cluster-health` | enabled | Cluster status (green, yellow, red), number of nodes, active, relocating, initializing and unassigned shards, and pending tasks. The first thing to alert on. From `/_cluster/health`. |
| `cluster-info` | enabled | The `elasticsearch_version` metric: constant 1 with the cluster name, cluster UUID, and version as labels. From `/`. |
| `nodes` | enabled | Per node: JVM memory and garbage collection, CPU and load, filesystem usage, thread pools, circuit breakers, caches, and indexing, search, and merge activity. The workhorse collector. Covers only one node unless `--es.all` is set — see [Choosing which nodes to report](connecting.md#choosing-which-nodes-to-report). From `/_nodes/stats`. |
| `clustersettings` | disabled | Disk watermarks, whether disk-based allocation is enabled, the shard allocation mode, and the maximum shards per node. From `/_cluster/settings`. |
| `health-report` | disabled | **Elasticsearch 8.7+ only.** Elasticsearch's own assessment of master stability, shard availability, disk, shard capacity, repositories, ILM, and SLM. From `/_health_report`. |
| `nodes_hot_threads` | disabled | CPU usage of each node's busiest threads. See [Hot threads](#hot-threads). From `/_nodes/hot_threads`. |
| `tasks` | disabled | Number of running tasks per action. `--tasks.actions` chooses which actions to count, in the format of the task management API; the default is `indices:*`. From `/_tasks`. |

### Indices and shards

| Collector or flag | Default | What it tells you |
|---|---|---|
| `--es.indices` | disabled | Per index: document counts, store size, segments, and indexing, search, merge, and cache statistics. From `/_all/_stats`. |
| `--es.shards` | disabled | Everything from `--es.indices`, plus statistics for each shard. Emits several series per shard, so it is the most expensive option here. |
| `--es.aliases` | enabled | Adds `elasticsearch_indices_aliases`, which maps aliases to indices. Only has an effect together with `--es.indices` or `--es.shards`. From `/_alias`. |
| `shards` | disabled | Number of started shards on each node, as `elasticsearch_node_shards_total`. Independent of `--es.shards`. From `/_cat/shards`. |
| `indices-settings` | disabled | Per index: number of shards and replicas, field limit, and creation time. Also the number of indices that were made read-only, which happens when a disk passes the flood stage watermark. From `/_all/_settings`. |
| `indices-mappings` | disabled | Number of mapped fields per index. Compare it with the field limit from `indices-settings` to catch mapping explosions. From `/_all/_mappings`. |
| `data-stream` | disabled | Per data stream: number of backing indices and store size. From `/_data_stream/*/_stats`. |

### Lifecycle and backups

| Collector | Default | What it tells you |
|---|---|---|
| `ilm` | disabled | **Elasticsearch only.** Whether index lifecycle management is running, and the phase, action, and step each index is in. From `/_all/_ilm/explain` and `/_ilm/status`. |
| `slm` | disabled | **Elasticsearch only.** Whether snapshot lifecycle management is running, and snapshots taken, failed, and deleted, in total and per policy. From `/_slm/status` and `/_slm/stats`. |
| `snapshots` | disabled | Per repository: number of snapshots, the time of the oldest and latest, and the results of the last one. Alert on the age of the latest snapshot. Lists every snapshot in every repository on each scrape, which can be slow. From `/_snapshot`. |

### Hot threads

On each scrape, `nodes_hot_threads` makes the selected nodes sample their threads for the length of the interval below. On large clusters, use a longer scrape interval or select fewer nodes.

| Flag | Default | Effect |
|---|---|---|
| `--collector.nodes_hot_threads.nodes` | `_all` | Nodes to sample, as an Elasticsearch node specification (e.g. `_local`). |
| `--collector.nodes_hot_threads.threads` | `3` | Number of threads to report per node. |
| `--collector.nodes_hot_threads.interval` | `500ms` | How long to sample. Must be at least `1ms` and shorter than `--es.timeout`. |

### When a collector fails

Collectors fail independently: if one errors — insufficient privileges, an unsupported version, a timeout — its metrics are absent and the error is logged, but the rest of the scrape still succeeds. `elasticsearch_scrape_success` is then `0` for that collector. `--es.indices` and `--es.shards` are an exception: they have no `elasticsearch_scrape_success` series, so failures only show in the log.

Run `elasticsearch_exporter --help` for the exact, current list of flags — new collectors are added over time and these tables can drift.

## Scrape cost

The exporter queries the cluster on every scrape, so a short scrape interval can put load on it, on the master nodes in particular. The requests behind `--es.all`, `--es.indices`, and `--es.shards` are usually the heaviest. To judge whether your scrape interval is too short, look at `elasticsearch_scrape_duration_seconds`, and measure how long `/_nodes/stats` and `/_all/_stats` take on your cluster.

The per-index and per-shard options also produce series in proportion to the number of indices or shards. If cardinality becomes a problem, look there first.

To scrape the expensive collectors less often, run a second exporter with only those enabled, and scrape it from a separate job with a longer `scrape_interval`.

## Common flags

Flags specific to this exporter:

| Flag | Purpose |
|---|---|
| `--es.uri` | URL of the cluster in single-target mode. No default. See [Connecting](connecting.md#single-target-mode). |
| `--es.timeout` | Timeout for each request to the cluster. Default `5s`. See [Connecting](connecting.md#timeouts). |
| `--es.all`, `--es.node` | Which nodes to report on. See [Connecting](connecting.md#choosing-which-nodes-to-report). |
| `--es.ca`, `--es.client-cert`, `--es.client-private-key`, `--es.ssl-skip-verify` | TLS settings for the connection to the cluster. See [Connecting](connecting.md#tls). |
| `--es.clusterinfo.interval` | How long to cache the cluster name used in the `cluster` label. Default `5m`. |
| `--aws.region`, `--aws.role-arn` | AWS IAM authentication. See [Running Against Amazon OpenSearch Service](aws-opensearch.md). |
| `--config.file` | Path to the [config file](#config-file). No default. |
| `--web.telemetry-path` | Metrics path. Default `/metrics`. |
| `--log.output` | Where to write logs: `stdout` (default) or `stderr`. |

### Flags from the Prometheus toolkit

The exporter's HTTP server is provided by [exporter-toolkit](https://github.com/prometheus/exporter-toolkit), which is shared across Prometheus exporters — so these flags behave the same way here as in `node_exporter` and friends, and the toolkit's own documentation is the authoritative reference:

| Flag | Purpose |
|---|---|
| `--web.listen-address` | Address to serve on. Default `:9114`. Repeatable, to listen on several addresses. |
| `--web.config.file` | Enables TLS and/or basic auth on the exporter's own HTTP server. File format: [web-configuration.md](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md). See also [Secrets](secrets.md#exporter-http-endpoint). |
| `--web.systemd-socket` | Use systemd socket activation instead of binding a port. Linux only — the flag doesn't exist on other platforms. |

Logging flags come from the shared [`prometheus/common`](https://github.com/prometheus/common) library and are likewise common to all exporters:

| Flag | Purpose |
|---|---|
| `--log.level` | Logging verbosity: `debug`, `info` (default), `warn`, or `error`. |
| `--log.format` | Log output format: `logfmt` (default) or `json`. |

## Environment variables

| Variable | Purpose |
|---|---|
| `ES_USERNAME`, `ES_PASSWORD` | Basic authentication for the cluster in `--es.uri`. Both must be set. |
| `ES_API_KEY` | API key for the cluster in `--es.uri`. |

See [Secrets](secrets.md#cluster-credentials). They don't apply to `/probe`. No other flag has an environment variable equivalent.

## Config file

The config file (`--config.file`) is only needed for [multi-target `/probe`](connecting.md#multi-target-mode-probe) authentication. It defines `auth_modules`, each with a name that `/probe` requests refer to:

```yaml
auth_modules:
  prod: # referenced as ?auth_module=prod on /probe requests
    type: userpass
    userpass:
      username: monitoring_user
      password: monitoring_password

  staging:
    type: apikey
    apikey: "bXktaWQ6bXkta2V5" # Base64 of id:key
    tls:
      ca_file: /etc/elasticsearch_exporter/staging-ca.pem

  aws:
    type: aws
    aws:
      region: us-east-1

  client_cert:
    type: tls
    tls:
      ca_file: /etc/elasticsearch_exporter/ca.pem
      cert_file: /etc/elasticsearch_exporter/client.pem
      key_file: /etc/elasticsearch_exporter/client-key.pem
```

| Type | Required settings | Authentication |
|---|---|---|
| `userpass` | `userpass.username`, `userpass.password` | HTTP basic authentication. |
| `apikey` | `apikey` | API key, in the Base64 `encoded` form that Elasticsearch returns. |
| `aws` | `aws.region` | AWS SigV4. `aws.role_arn` is optional. See [Running Against Amazon OpenSearch Service](aws-opensearch.md). |
| `tls` | `tls.cert_file`, `tls.key_file` | Client certificate. Can't be combined with the settings of another type. |

Every type accepts a `tls` section with `ca_file`, `cert_file`, `key_file`, and `insecure_skip_verify`. Settings given there replace the matching `--es.*` [TLS flags](connecting.md#tls) for that module.

An optional `options` map adds query parameters to the target URL. Not every collector passes them on to the cluster.

The file is read at startup. If it is invalid, or a certificate file it names doesn't exist, the exporter exits with an error. Restart the exporter to apply changes. The repository has a [longer example](https://github.com/prometheus-community/elasticsearch_exporter/blob/master/examples/auth_modules.yml).
