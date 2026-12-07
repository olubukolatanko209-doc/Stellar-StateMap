# Contributing to StateMap

Thank you for your interest in contributing. StateMap participates in the [Stellar Wave Program](https://www.drips.network/wave) on Drips, where contributors earn Points for resolved issues during each Wave cycle.

## Table of contents

- [Code of conduct](#code-of-conduct)
- [Stellar Wave issues](#stellar-wave-issues)
- [Development setup](#development-setup)
- [Project layout](#project-layout)
- [Code style](#code-style)
- [Running tests](#running-tests)
- [Recording XDR fixtures](#recording-xdr-fixtures)
- [Pull request checklist](#pull-request-checklist)
- [Non-Wave contributions](#non-wave-contributions)

---

## Code of conduct

StateMap follows the [Contributor Covenant v2.1](https://www.contributor-covenant.org/version/2/1/code_of_conduct/). Be respectful and constructive.

---

## Stellar Wave issues

Wave issues are tagged `wave` in the issue tracker. Each issue has:

- **Context**: why this matters, relevant design docs.
- **Acceptance criteria**: exactly what must be true for the issue to be closed.
- **Pointers**: file paths and function names to start from.
- **Complexity tier**: Trivial (100 pts) / Medium (150 pts) / High (200 pts).

**Workflow**:

1. Apply to the issue in the [Drips Wave app](https://www.drips.network/wave) and **wait to be assigned** before starting work.
2. Branch from `main`: `git checkout -b your-handle/short-description`.
3. Keep the PR focused on one issue. Split unrelated improvements into separate PRs.
4. Put `Closes #<issue>` in the PR description so the issue closes automatically on merge.
5. CI must pass (lint, unit tests, fixture tests).
6. Rebase if your branch falls behind `main` (do not merge `main` into your branch).

---

## Development setup

### Prerequisites

- Go 1.22 or later
- Docker and Docker Compose (for the Postgres integration tests)
- `golangci-lint` v1.57 or later (`go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`)

### Clone and build

```bash
git clone https://github.com/<org>/statemap
cd statemap
go mod download
go build ./...
```

### Environment

```bash
cp .env.example .env
# Edit .env to point at a testnet RPC endpoint
source .env
```

---

## Project layout

```
statemap/
├── cmd/
│   ├── statemap/       # CLI entrypoint (cobra)
│   └── ingester/       # long-running ingester daemon entrypoint
├── internal/
│   ├── xdr/            # LedgerKey hashing, XDR parsing helpers
│   ├── ingester/       # change extraction, ledger walking
│   │   ├── backend/    # RPC and data-lake ledger backends
│   │   └── processor/  # per-entry-type change processors
│   ├── store/          # database layer (SQLite + Postgres)
│   │   └── migrations/ # SQL migration files
│   ├── api/            # REST API (chi router)
│   │   └── handler/    # per-route handlers
│   └── exporter/       # key-file exporters
├── fixtures/           # real XDR ledger fixtures for tests
├── docs/               # OpenAPI spec, architecture diagrams
└── deploy/             # Dockerfile, docker-compose, Helm chart stub
```

---

## Code style

- Run `gofmt` and `goimports` before committing. CI enforces this via `golangci-lint`.
- Exported types and functions must have doc comments.
- Error messages are lowercase and do not end with punctuation (Go convention).
- Avoid `panic` outside of `main` and test helpers. Return errors.
- Configuration is passed through explicit structs, not global state.
- Tests live alongside the code they test (`_test.go` files in the same package), except integration tests which live in `internal/<pkg>/integration_test.go` and are gated with `//go:build integration`.

---

## Running tests

```bash
# Unit tests
go test ./...

# Unit tests with race detector
go test -race ./...

# Integration tests (requires Docker)
docker compose -f deploy/docker-compose.test.yml up -d
go test -tags integration ./...
docker compose -f deploy/docker-compose.test.yml down
```

---

## Recording XDR fixtures

Fixture XDR blobs in `fixtures/` are base64-encoded `LedgerCloseMeta` from real testnet ledgers. They are the ground truth for hash-join and parsing tests.

To record a new fixture:

```bash
# Fetch a specific ledger from testnet RPC and save it
statemap fixture record --ledger <seq> --network testnet --out fixtures/testnet_<seq>.b64
```

Document the fixture in `fixtures/README.md`: ledger sequence, network, protocol version, and what makes it interesting (eviction, restoration, code upload, etc.).

Do **not** commit fixtures larger than 1 MB. For large ledgers, record only the relevant subset of changes.

---

## Pull request checklist

- [ ] `go build ./...` succeeds.
- [ ] `go test ./...` passes (including the race detector if you touched concurrent code).
- [ ] `golangci-lint run` reports no new errors.
- [ ] New public functions and types have doc comments.
- [ ] New behaviour is covered by at least one test (unit or fixture).
- [ ] `Closes #<issue>` is in the PR description (for Wave issues).
- [ ] The PR description explains *what* changed and *why*, not just *how*.

---

## Non-Wave contributions

Bug reports, design feedback, documentation improvements, and new fixture contributions are always welcome and do not require Wave assignment. Open an issue or PR as normal.

For significant design changes (new backends, schema changes, API extensions), open a discussion issue first so we can align before you spend time on implementation.


---

## Build verification before pushing

The module dependencies are pinned in `go.mod`. On a machine with network
access, generate the checksums once and commit the result:

```bash
go mod tidy
go mod verify
```

`go.sum` is intentionally not committed to the scaffold branch until the
first maintainer build generates it; CI runs `go mod download` and will
fail loudly on any mismatch, which is the desired behaviour.

## Wave issue tracking

Issues scoped for the Wave program follow the template in
[`docs/wave-issues.md`](docs/wave-issues.md): context, acceptance criteria,
pointers, and a tier. Read that document before filing.
