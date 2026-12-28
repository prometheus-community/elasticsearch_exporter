---
title: Security Privileges
nav_title: Privileges
sort_rank: 4
---
# Security Privileges

If security is enabled on the cluster, the exporter needs a user or API key with enough privileges for the enabled collectors. Create a dedicated one rather than using a superuser such as `elastic`.

## What each collector needs

| Collector or flag | Cluster privileges | Index privileges |
|---|---|---|
| Default collectors (`cluster-health`, `cluster-info`, `nodes`) | `monitor` | |
| `--collector.clustersettings` | `monitor` | |
| `--collector.health-report` | `monitor` | |
| `--collector.nodes_hot_threads` | `monitor` | |
| `--collector.tasks` | `monitor` | |
| `--es.indices`, `--es.shards` | `monitor` | `monitor`, `view_index_metadata` |
| `--collector.shards` | `monitor` | `monitor` |
| `--collector.data-stream` | `monitor` | `monitor` |
| `--collector.indices-settings` | `monitor` | `monitor` or `view_index_metadata` |
| `--collector.indices-mappings` | `monitor` | `view_index_metadata` |
| `--collector.ilm` | `monitor`, `read_ilm` | `view_index_metadata` |
| `--collector.snapshots` | `monitor`, `monitor_snapshot` | |
| `--collector.slm` | `monitor`, `manage_slm` | |

`--es.indices` and `--es.shards` need `view_index_metadata` only to read aliases. If aliases can't be read, **no** per-index metrics are exported, so either grant it or turn aliases off with `--no-es.aliases`.

`manage_slm` also allows changing snapshot lifecycle policies. The narrower `read_slm` doesn't cover the statistics API the collector uses. To avoid granting `manage_slm`, grant `read_slm` together with the individual action `cluster:admin/slm/stats`.

The built-in `remote_monitoring_collector` role covers the default collectors, but not everything in this table.

Grant index privileges on `*` for complete metrics.

## Elasticsearch

This role covers every collector except `slm`:

```
PUT /_security/role/elasticsearch_exporter
{
  "cluster": ["monitor", "monitor_snapshot", "read_ilm"],
  "indices": [
    {
      "names": ["*"],
      "privileges": ["monitor", "view_index_metadata"]
    }
  ]
}
```

With only the default collectors, `"cluster": ["monitor"]` is enough and `indices` can be left out.

Then create a user with that role:

```
PUT /_security/user/elasticsearch_exporter
{
  "password": "a-long-random-password",
  "roles": ["elasticsearch_exporter"]
}
```

Or create an API key instead:

```
POST /_security/api_key
{
  "name": "elasticsearch_exporter",
  "role_descriptors": {
    "elasticsearch_exporter": {
      "cluster": ["monitor", "monitor_snapshot", "read_ilm"],
      "indices": [
        {
          "names": ["*"],
          "privileges": ["monitor", "view_index_metadata"]
        }
      ]
    }
  }
}
```

The exporter takes the `encoded` value from the response. See [Secrets](secrets.md#cluster-credentials) for how to pass it.

## OpenSearch

OpenSearch's security plugin has its own permission names, so the table above doesn't apply directly. See [Permissions](https://docs.opensearch.org/latest/security/access-control/permissions/) in the OpenSearch documentation. The [exporter's log](#finding-missing-privileges) shows which collectors are being refused.

## Finding missing privileges

A missing privilege makes only the affected collector fail. Its `elasticsearch_scrape_success` is `0` and the log has a line like this:

```
level=WARN msg="collector failed" name=ilm err="failed to load ILM status: HTTP Request failed with code 403"
```

`--es.indices` and `--es.shards` have no `elasticsearch_scrape_success` series. If their metrics are missing, look for errors in the log.
