---
title: Running Against Amazon OpenSearch Service
nav_title: Amazon OpenSearch Service
sort_rank: 8
---
# Running Against Amazon OpenSearch Service

Amazon OpenSearch Service domains, including those running Elasticsearch, can use AWS IAM for authentication. The exporter supports this by signing its requests with Signature Version 4 (SigV4).

OpenSearch Serverless isn't supported: the exporter signs requests for the `es` service only.

## Single-target mode

Set `--aws.region` to turn on request signing:

```bash
./elasticsearch_exporter \
  --es.uri="https://my-domain.us-east-1.es.amazonaws.com" \
  --aws.region=us-east-1 \
  --es.all
```

Use `--es.all`, because the domain endpoint can send each request to a different node.

To assume an IAM role first, for example for a domain in another account, add `--aws.role-arn=arn:aws:iam::123456789012:role/monitoring`.

AWS credentials come from the [default credential chain](https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html) of the AWS SDK: environment variables, shared config files, or the role of the EC2 instance, ECS task, or EKS pod. If the exporter can't get credentials at startup, it logs an error and exits.

## Multi-target mode

For [`/probe`](connecting.md#multi-target-mode-probe), define an auth module of type `aws`:

```yaml
auth_modules:
  aws_prod:
    type: aws
    aws:
      region: us-east-1
      role_arn: arn:aws:iam::123456789012:role/monitoring # optional
```

Always set `region`. The `--aws.*` flags aren't used for `/probe`, and the region isn't taken from the environment for signing.

Don't use an auth module of type `tls` for these domains: Amazon OpenSearch Service typically doesn't support client certificate authentication. That type is meant for self-managed clusters.

## Permissions

The IAM identity must be allowed to send `GET` requests to the domain, which is the only kind the exporter sends:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "es:ESHttpGet",
      "Resource": "arn:aws:es:us-east-1:123456789012:domain/my-domain/*"
    }
  ]
}
```

If the domain uses fine-grained access control, also map the IAM role to an OpenSearch role that has the permissions the collectors need. See [Security Privileges](permissions.md#opensearch).

## Collectors

The `ilm`, `slm`, and `health-report` collectors don't work with OpenSearch, so leave them disabled. The service also [restricts some API operations](https://docs.aws.amazon.com/opensearch-service/latest/developerguide/supported-operations.html). After enabling a collector, check its `elasticsearch_scrape_success` metric.
