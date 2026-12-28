---
title: Connecting to Elasticsearch
sort_rank: 3
---
# Connecting to Elasticsearch

This page applies to OpenSearch as well, unless noted otherwise.

## How the exporter connects

The exporter talks to the cluster's HTTP API, at a URL such as `https://my-elasticsearch-host:9200`. On each scrape it sends one or more requests per enabled collector. Apart from the cluster name, which is cached for `--es.clusterinfo.interval` (default `5m`), nothing is cached: every scrape puts load on the cluster. See [Scrape cost](configuration.md#scrape-cost).

The standard `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables are honored.

## Single-target mode

In single-target mode, the exporter scrapes the one cluster given by `--es.uri` and serves its metrics at `/metrics`.

```bash
./elasticsearch_exporter --es.uri="https://my-elasticsearch-host:9200" --es.all
```

Credentials come from environment variables — see [Secrets](secrets.md).

If `--es.uri` is empty, the exporter runs in multi-target mode only and logs a message saying so.

### Choosing which nodes to report

Two flags control which nodes the `nodes` collector reports on:

| Flag | Default | Effect |
|---|---|---|
| `--es.node` | `_local` | Report on this node only. `_local` is the node that answers the request. |
| `--es.all` | `false` | Report on every node in the cluster. Overrides `--es.node`. |

Use `--es.all` with one exporter per cluster. It is also the right choice when `--es.uri` points at a load balancer: with `_local`, each scrape could report on a different node.

If you instead run one exporter next to each node, keep `_local`. Cluster-wide and per-index metrics would then be collected once per exporter, so enable those collectors on only one of them, and disable `cluster-health` on the others with `--no-collector.cluster-health`.

## Multi-target mode (`/probe`)

The exporter supports the [multi-target pattern](https://prometheus.io/docs/guides/multi-target-exporter/): a single exporter process can scrape many different clusters, chosen per request. `/probe` is always available, whether or not `--es.uri` is set.

Send the target as a query parameter:

```
http://exporter:9114/probe?target=https://my-elasticsearch-host:9200&auth_module=prod
```

| Parameter | Required | Meaning |
|---|---|---|
| `target` | yes | URL of the cluster. Only `http` and `https` are accepted; without a scheme, `http` is used. |
| `auth_module` | no | Name of an entry under `auth_modules` in the [config file](configuration.md#config-file). |

Prometheus is typically configured to do this via relabeling so the target list can come from service discovery:

```yaml
scrape_configs:
  - job_name: elasticsearch
    metrics_path: /probe
    params:
      auth_module: [prod]
    static_configs:
      - targets:
          - https://es-one:9200
          - https://es-two:9200
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        replacement: 127.0.0.1:9114 # the exporter's real host:port
```

To use a different module for some of the targets, set the `__param_auth_module` label on them.

Things to know about `/probe`:

- The collector flags, `--es.all`, `--es.node`, `--es.timeout`, and the `--es.*` TLS flags apply to every target. There are no per-target collector settings.
- `ES_USERNAME`, `ES_PASSWORD`, `ES_API_KEY`, and the `--aws.*` flags do **not** apply. Credentials come from the `auth_module`.
- An invalid request, such as an unknown `auth_module`, gets a `400` response. An unreachable cluster or rejected credentials don't: the response is `200` with `elasticsearch_scrape_success` at `0`.
- Anyone who can reach `/probe` can make the exporter send requests, with the credentials of any module, to a host they choose. Restrict access to it — see [Secrets](secrets.md#exporter-http-endpoint).

## TLS

Use an `https://` URL to connect over TLS. These flags configure it:

| Flag | Purpose |
|---|---|
| `--es.ca` | PEM file with the CA certificates to trust, in place of the system's. |
| `--es.client-cert` | PEM file with a client certificate, for clusters that use them for authentication. Requires `--es.client-private-key`. |
| `--es.client-private-key` | PEM file with the client certificate's private key. |
| `--es.ssl-skip-verify` | Don't verify the server's certificate. For testing only: anyone able to intercept the connection can read the credentials. |

The client certificate and key are read again for new connections, so they can be rotated without a restart. Changing the CA file requires a restart.

For `/probe`, an auth module can override these with its own [`tls` section](configuration.md#config-file).

## Timeouts

`--es.timeout` (default `5s`) limits each request to the cluster. A collector whose request times out fails, and the others still return their metrics.

Set it lower than the `scrape_timeout` of the Prometheus job, which isn't passed to the exporter. Otherwise Prometheus gives up first and the whole scrape is lost. Large clusters often need both raised, for example `--es.timeout=25s` with a `scrape_timeout` of `30s`. Some collectors, such as `snapshots`, send several requests in a row, so they can take longer than `--es.timeout` in total.
