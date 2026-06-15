# AWS Resource Support

Initial AWS resource types supported by the drift detector.

## Supported Types

| Terraform Type | AWS API | Compared Attributes |
|----------------|---------|---------------------|
| `aws_instance` | EC2 DescribeInstances | `instance_type`, `ami`, `subnet_id`, `vpc_security_group_ids`, tags |
| `aws_s3_bucket` | S3 HeadBucket, GetBucketTagging, GetBucketLocation | `bucket`, `region`, tags |
| `aws_vpc` | EC2 DescribeVpcs, DescribeVpcAttribute | `cidr_block`, `enable_dns_hostnames`, `enable_dns_support`, tags |
| `aws_subnet` | EC2 DescribeSubnets | `cidr_block`, `availability_zone`, `vpc_id`, tags |
| `aws_security_group` | EC2 DescribeSecurityGroups | `name`, `description`, `vpc_id`, `ingress`, `egress`, tags |
| `aws_iam_role` | IAM GetRole, ListRoleTags | `name`, `assume_role_policy`, tags |
| `aws_db_instance` | RDS DescribeDBInstances, ListTagsForResource | `instance_class`, `engine`, `allocated_storage`, `db_name`, tags |

## Credentials

Uses AWS SDK v2 default credential chain:

1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`)
2. Shared config/credentials file (`~/.aws/credentials`)
3. IAM role (EC2 instance profile, ECS task role, etc.)

Override region with `--region` or `aws_region` in config. Override profile with `--profile` or `aws_profile`.

## Ignored Attributes

Computed or volatile attributes are excluded from comparison by default, including:

- `arn`, `owner_id`, `requester_id`
- `cpu_core_count`, `primary_network_interface_id` (EC2)
- `endpoint` (RDS)

Configure additional ignores in `ignore_attributes` in config.

## Extra Resource Detection

When `--detect-extra` is enabled, the provider lists resources for each type present in state within the configured region and reports IDs not found in state.

Supported list operations:

- EC2: instances, VPCs, subnets, security groups
- S3: buckets
- RDS: DB instances

IAM roles do not support list-based extra detection in v1.

## Known Limitations

- Compares state vs live API metadata, not a full `terraform plan`
- Security group rules are normalized but complex rule sets may differ in representation
- Multi-region states use per-resource `region` from state attributes
- S3 bucket region uses GetBucketLocation (us-east-1 when empty)
- IAM role matching uses role **name** as ID (consistent with Terraform state)

## Example

```bash
drift-detector scan \
  --state terraform.tfstate \
  --provider aws \
  --region us-east-1 \
  --detect-extra \
  --output report.json
```
