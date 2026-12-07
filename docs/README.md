# Documentation Index

| Document | Contents |
|---|---|
| [`architecture.md`](architecture.md) | Component breakdown, data flow per ledger, failure modes |
| [`cli.md`](cli.md) | Full command reference for the `statemap` binary |
| [`operations.md`](operations.md) | Deployment shapes, health, reconciliation, backups, upgrades |
| [`openapi.yml`](openapi.yml) | REST API contract (OpenAPI 3.1) |
| [`design/hash-join.md`](design/hash-join.md) | The LedgerKey → TTL hash join: why it is correctness-critical and how it is verified |
| [`design/backfill.md`](design/backfill.md) | Backfill cost model, ledger sources, deployment-ledger discovery |
| [`design/export-formats.md`](design/export-formats.md) | Export format inventory, provisional-format rules, open questions |

## Repository-level documents

- [`README.md`](../README.md) — the project overview, roadmap, and network facts
- [`CONTRIBUTING.md`](../CONTRIBUTING.md) — Wave workflow, code style, fixture recording
- [`SECURITY.md`](../SECURITY.md) — vulnerability reporting policy
- [`CHANGELOG.md`](../CHANGELOG.md) — release history
- [`fixtures/README.md`](../fixtures/README.md) — fixture format and index

## Where to start

- **I want to run it locally**: `README.md` → Getting started, then `docs/cli.md`.
- **I want to integrate with the API**: `docs/openapi.yml`, or the
  TypeScript SDK under `sdk/typescript/`.
- **I want to contribute code**: `CONTRIBUTING.md`, then
  `docs/architecture.md` for orientation.
- **I want to understand a specific subsystem**: the design docs under
  `docs/design/`.
