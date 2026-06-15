# Architecture

## Overview

Terraform Drift Detector compares **expected** infrastructure (from Terraform state) with **actual** infrastructure (from cloud APIs). The core engine is cloud-agnostic; provider-specific logic lives behind a plugin-style interface.

## Data Flow

```
Terraform State → State Parser → Normalizer ─┐
                                               ├→ Drift Engine → Reports (JSON / CLI)
Cloud APIs → Provider Fetch → Normalizer ─────┘
```

## Packages

| Package | Responsibility |
|---------|----------------|
| `cmd/drift-detector` | CLI entrypoint (scan, serve, providers) |
| `internal/state` | Parse Terraform state JSON |
| `internal/model` | Cloud-agnostic domain types |
| `internal/normalizer` | Convert state/cloud data to normalized resources |
| `internal/drift` | Compare expected vs actual, emit drift items |
| `internal/provider` | Provider interface and registry |
| `internal/provider/aws` | AWS SDK integration and resource handlers |
| `internal/report` | JSON and CLI formatters |
| `internal/scheduler` | Cron-based scheduled scans |
| `internal/config` | Viper configuration loading |
| `pkg/scanner` | Orchestration API for scans |

## Drift Detection

Resources are matched by `(type, id)`. For each expected resource:

1. **Missing** — not returned by cloud fetch
2. **Modified** — comparable attribute differs
3. **Tag change** — tag added, removed, or value changed

When `--detect-extra` is enabled, cloud resources of types present in state but not in the state ID set are reported as **extra**.

## Extensibility

New cloud providers implement `provider.Provider` and register resource handlers. The drift engine and reporters require no changes.

## Design Decisions

- **Read-only** — no mutations to cloud or state
- **State as source of truth** — expected values come from Terraform state
- **Attribute allowlists** — per resource type, only meaningful attributes are compared
- **Graceful not-found** — deleted cloud resources surface as missing drift, not scan failures

## Scheduling

The `serve` command uses `robfig/cron` with `SkipIfStillRunning` to avoid overlapping scans. Reports are written to `report_dir` with UTC timestamps.
