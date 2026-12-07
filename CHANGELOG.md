# Changelog

All notable changes to this project are documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Repo foundation: Apache-2.0 license, security policy, contribution guide,
  CI (lint, unit tests, build, integration, release workflows).
- Domain model: `Entry`, `EntryEvent`, `IngestCursor`, `ContractSummary`
  with SQLite and Postgres stores behind one `Store` interface.
- `internal/xdr`: LedgerKey hashing (SHA-256, matching Stellar core),
  StrKey contract ID encode/decode with CRC-16, best-effort ScVal decoding
  for the `key_decoded` column.
- Ingestion: `LedgerBackend` interface with RPC live-tail and SEP-54
  data-lake backfill implementations, in-memory test backend, discriminant
  scanner for change extraction, and the LedgerKey → TTL hash join.
- Protocol 23 support groundwork: evicted-key parsing (`evictedKeys`),
  CAP-66 restore handling, protocol feature table for version-aware
  backfill.
- Per-type processors: ContractData, ContractCode, TTL, instance entries
  (WASM hash extraction), eviction and restoration.
- Reconciler: random sampling (≤ 200 keys, the RPC batch limit) against
  `getLedgerEntries` with drift classification and reporting.
- REST API (`/v1`): health, contract entries with filters, summary, entry
  and history by hash, hash-prefix lookup, cross-contract expiring view,
  exports, contracts listing, WASM refs, `/metrics` in Prometheus text
  format.
- Exporters: `keys-json`, `keys-xdr`, `csv`, and provisional `sorokeep`,
  `sentinel`, `soroprobe` shapes pending maintainer confirmation.
- CLI: `inventory`, `expiring`, `export`, `verify`, `summary`, `history`,
  `contracts`, `wasm`, `serve`, `fixture record` with duration-string
  parsing (14d ≈ 241,920 ledgers at ~5 s).
- Watchdog: expiry-window alerts with log and webhook notifiers.
- TypeScript SDK: typed client, TTL arithmetic helpers, vitest suites.
- Dashboard skeleton: Vite + summary view, dev proxy to the API.
- Deploy: docker-compose (dev + test), hardened Dockerfiles
  (multi-stage, non-root / scratch), Kubernetes manifests, goreleaser.
- Docs: OpenAPI 3.1 spec, architecture, CLI reference, design documents
  for the hash join and export formats.

### Notes

- Pre-alpha. Interfaces may change before v0.1.0.
- The `sorokeep`, `sentinel`, and `soroprobe` export formats are
  provisional until confirmed with each tool's maintainers.
- Network parameters (TTL bounds, fee rates) are read live from
  `getNetworkConfig`; nothing is hard-coded.
