# Operating StateMap

## Deployment shapes

| Shape | Store | Use case |
|---|---|---|
| Single binary | SQLite file | One contract, a laptop, `statemap inventory` on demand |
| Compose stack | Postgres | Self-hosted service for a team |
| Kubernetes | Postgres (managed) | Multi-contract production inventory |

The ingester and API are separate processes reading the same database, so
they scale independently. One ingester per network; the API is stateless
and horizontally scalable.

## Health and lag

`GET /v1/health` returns `latest_ingested_ledger`, `network_latest_ledger`,
and the difference. Alert when lag exceeds a few hundred ledgers for more
than a minute (a healthy ingester tracks the tip within seconds).

`statemap doctor` runs the same checks from a shell and exits non-zero on
failure.

## Reconciliation

The reconciler samples up to 200 entries per run (the RPC batch limit) and
compares `liveUntilLedgerSeq` against the store. Drift classes:

- **entry missing on network** — the entry was evicted; if the ingester
  missed the eviction, restart it and check the P23 evictedKeys handling.
- **store stale (ingestion lag)** — usually benign right after startup;
  persistent occurrence means ingestion is not advancing.
- **store ahead (possible ingestion bug)** — file an issue; this should
  not happen.

`statemap verify <CONTRACT_ID>` runs the same check on demand and exits 1
on drift, suitable for CI.

## Backups

SQLite: copy the file while the ingester is stopped (or rely on WAL
snapshots). Postgres: standard `pg_dump`; the schema is small
(`entries`, `entry_events`, `ingest_cursors`, `contract_wasm_refs`).

The database is rebuildable from ledger metadata, so backups are a
convenience, not a correctness requirement: a full re-ingest restores
identical state.

## Resource notes

- The ingester buffers at most `INGESTER_LEDGER_BUFFER` ledgers in memory.
- `WATCH_CONTRACTS` empty means every contract — storage and compute grow
  with mainnet's full Soroban state. Start with an explicit list.
- Reconciliation rate is one RPC batch (≤ 200 keys) per interval; the
  default hourly cadence is negligible load.

## Upgrades

- Schema changes ship as numbered migrations under
  `internal/store/migrations/`; the store runs them on startup.
- Protocol upgrades that change `LedgerCloseMeta` framing are handled by
  the version-aware parser; deploy the new binary before the protocol
  activates.
