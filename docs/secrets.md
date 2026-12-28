---
title: Secrets
sort_rank: 6
---
# Secrets

There are several ways to supply the credentials the exporter connects with, and separately, ways to protect the exporter's own HTTP endpoint.

## Cluster credentials

In [single-target mode](connecting.md#single-target-mode), use one of these:

- **`ES_API_KEY`** — environment variable with an API key, in the Base64 `encoded` form that Elasticsearch returns when it creates the key.
- **`ES_USERNAME` and `ES_PASSWORD`** — environment variables for basic authentication. They only take effect when both are set, and then override any credentials in `--es.uri`.
- **A client certificate** — `--es.client-cert` and `--es.client-private-key`. See [TLS](connecting.md#tls).
- **AWS IAM** — `--aws.region`. See [Running Against Amazon OpenSearch Service](aws-opensearch.md).
- **In the URL** — `--es.uri="https://user:pass@host:9200"`. Special characters must be URL-encoded. Avoid this beyond local testing: flags are readable via `/proc/<pid>/cmdline` and, on Kubernetes, through the API.

Don't set an API key together with a username and password: the exporter would send both.

Environment variables are visible to anything that can read the process's environment (e.g. `/proc/<pid>/environ`, `docker inspect`). There are no flags for reading a password or API key from a file. To keep them out of the environment, put them in the config file described next, and scrape through `/probe`, even for a single cluster.

On Kubernetes, fill the environment variables from a Secret:

```yaml
env:
  - name: ES_API_KEY
    valueFrom:
      secretKeyRef:
        name: elasticsearch-exporter
        key: api-key
```

### Multi-target (`/probe`) credentials

For the multi-target `/probe` endpoint, credentials are defined in the [config file](configuration.md#config-file) under `auth_modules` instead of environment variables, and selected per request via `?auth_module=<name>`:

```yaml
auth_modules:
  prod:
    type: userpass
    userpass:
      username: monitoring_user
      password: monitoring_password
```

This keeps credentials out of Prometheus's target list and scrape URLs (which otherwise show up in Prometheus's UI and logs). The config file contains plaintext secrets, so restrict who can read it. In the official image, it must be readable by uid/gid `65534` — see [Docker Images](docker.md).

## Exporter HTTP endpoint

By default, the exporter serves plain HTTP with no authentication. Anyone who can reach the port can:

- read the metrics, which include index, node, and snapshot repository names;
- use `/probe` to send requests from the exporter to any host, with the credentials of any configured auth module;
- read Go profiling data under `/debug/pprof/`.

Restrict network access to the port (firewall rules, a private network, or a reverse proxy that terminates TLS/auth), or use `--web.config.file` to add TLS and/or HTTP basic auth to the exporter's own listener:

```bash
./elasticsearch_exporter --web.config.file=web-config.yml
```

The file format (certificate paths, basic auth username/bcrypt-hashed password) is documented in the [exporter-toolkit web-configuration docs](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md).

## Encrypting the connection to the cluster

Use an `https://` URL for connections that cross a network boundary: over plain `http://`, the credentials are sent unencrypted. See [TLS](connecting.md#tls).
