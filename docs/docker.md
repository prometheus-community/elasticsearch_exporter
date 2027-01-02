---
title: Docker Images
nav_title: Docker
sort_rank: 7
---
# Docker Images

Official images are published to three registries, kept in sync on every release:

- Docker Hub: [`prometheuscommunity/elasticsearch-exporter`](https://hub.docker.com/r/prometheuscommunity/elasticsearch-exporter)
- Quay.io: [`quay.io/prometheuscommunity/elasticsearch-exporter`](https://quay.io/repository/prometheuscommunity/elasticsearch-exporter)
- GHCR: [`ghcr.io/prometheus-community/elasticsearch-exporter`](https://github.com/prometheus-community/elasticsearch_exporter/pkgs/container/elasticsearch-exporter)

All three are the same image; there's no functional difference between them — use whichever registry your infrastructure prefers. Note that the GHCR organization is `prometheus-community` (hyphenated, matching the GitHub org), while Docker Hub and Quay use `prometheuscommunity`. GHCR has images from v1.11.0 onward.

## Tags

- `latest` — the most recent release.
- `vX.Y.Z` — a specific release, e.g. `v1.11.0`. Pin to a specific tag for production deployments so upgrades are intentional.
- `master` — the latest build from the `master` branch, which may be unstable. Use this only for testing or development.

Available tags are listed on the [Docker Hub tags page](https://hub.docker.com/r/prometheuscommunity/elasticsearch-exporter/tags).

## Image details

- Based on a minimal `busybox` image.
- The exporter binary is at `/bin/elasticsearch_exporter` and is also the container `ENTRYPOINT`, so flags can be passed directly as container arguments.
- The exporter listens on port `9114`.
- The process runs as the `nobody` user, uid/gid `65534`. If you mount files into the container (e.g. for `--es.ca` or `--config.file`), make sure they're readable by that uid/gid.

## Running

[Getting Started](getting-started.md) covers the basic invocation. Because the binary is the `ENTRYPOINT`, flags go straight on the end of the `docker run` line. This example also mounts a CA certificate:

```bash
docker run \
  -p 9114:9114 \
  -e ES_USERNAME=elasticsearch_exporter \
  -e ES_PASSWORD=password \
  -v /path/to/ca.pem:/etc/elasticsearch_exporter/ca.pem:ro \
  quay.io/prometheuscommunity/elasticsearch-exporter \
  --es.uri="https://my-elasticsearch-host:9200" \
  --es.ca=/etc/elasticsearch_exporter/ca.pem \
  --es.all --log.level=debug
```

With Docker Compose:

```yaml
services:
  elasticsearch_exporter:
    image: quay.io/prometheuscommunity/elasticsearch-exporter:latest
    command:
      - '--es.uri=http://elasticsearch:9200'
    restart: always
    ports:
      - "127.0.0.1:9114:9114"
```

See [Secrets](secrets.md) for all the supported ways to supply credentials.

## Health checks

`/healthz` returns `200` while the exporter is running. It doesn't check the connection to the cluster, so it is suitable for liveness and readiness probes.

## Building the image yourself

```bash
make promu
promu crossbuild -p linux/amd64 -p linux/armv7 -p linux/arm64 -p linux/ppc64le
make docker
```

This produces local images tagged `prometheuscommunity/elasticsearch-exporter-linux-<arch>:${branch}`.
