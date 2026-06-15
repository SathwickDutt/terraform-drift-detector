# Terraform Drift Detector

Continuously compare Terraform state files against live cloud infrastructure to detect configuration drift.

## Features

- Read Terraform state files (v4 JSON)
- Fetch live infrastructure metadata from cloud APIs
- Normalize state and cloud data into cloud-agnostic Go structs
- Detect missing resources, modified attributes, tag changes, and extra resources
- Generate JSON and CLI reports
- Extensible provider framework (AWS supported initially)
- Scheduled scans via cron

## Quick Start

### Prerequisites

- Go 1.18+
- AWS credentials configured (for AWS scans)
- Terraform state file (local path)

### Build

```bash
make build
```

### Run a scan

```bash
./bin/drift-detector scan \
  --state ./terraform.tfstate \
  --provider aws \
  --region us-east-1 \
  --output drift-report.json
```

### List supported providers

```bash
./bin/drift-detector providers
```

### Scheduled scans

```bash
cp drift-detector.yaml.example drift-detector.yaml
# edit drift-detector.yaml
./bin/drift-detector serve --config drift-detector.yaml
```

## CLI Reference

### `scan`

| Flag | Description |
|------|-------------|
| `--state`, `-s` | Path to Terraform state file (required) |
| `--provider`, `-p` | Provider name (default: `aws`) |
| `--region`, `-r` | AWS region override |
| `--profile` | AWS shared config profile |
| `--output`, `-o` | JSON report output path |
| `--config`, `-c` | Config file path |
| `--detect-extra` | Detect cloud resources not in state |
| `--fail-on-drift` | Exit with error when drift found (default: true) |
| `--no-color` | Disable colored CLI output |
| `--verbose`, `-v` | Debug logging |

### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success, no drift (or `--fail-on-drift=false`) |
| 1 | Drift detected or command error |

## CI/CD Example

```yaml
- name: Terraform drift detection
  run: |
    make build
    ./bin/drift-detector scan \
      --state terraform.tfstate \
      --region us-east-1 \
      --output drift-report.json
  env:
    AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID }}
    AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
```

## Architecture

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Adding Providers

See [docs/PROVIDERS.md](docs/PROVIDERS.md).

## AWS Support

See [docs/AWS_RESOURCES.md](docs/AWS_RESOURCES.md).

## Development

```bash
make test
make test-cover
make lint
```

## License

MIT
