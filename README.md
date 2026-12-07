# StateMap

**A complete, self-hostable inventory of every Soroban contract's storage — every key, its durability, and its live-until ledger.**

StateMap indexes Stellar ledger metadata to answer a question Stellar RPC cannot: *"What storage entries does this contract have, and when does each one expire?"* It exposes the answer through a REST API, a CLI, and exports that existing TTL tools can consume, so teams stop hand-maintaining lists of storage keys.

> **Status: pre-alpha / design phase.** This README describes the target design. Sections marked *(planned)* are not built yet. Interfaces may change before `v0.1.0`.

---

## Table of contents

- [The problem](#the-problem)
- [What StateMap does](#what-statemap-does)
- [How it relates to existing tools](#how-it-relates-to-existing-tools)
- [How it works](#how-it-works)
- [Data model](#data-model)
- [API (planned)](#api-planned)
- [CLI (planned)](#cli-planned)
- [Exports for TTL tools (planned)](#exports-for-ttl-tools-planned)
- [Getting started (planned)](#getting-started-planned)
- [Configuration (planned)](#configuration-planned)
- [Network facts the design depends on](#network-facts-the-design-depends-on)
- [Known limitations and open questions](#known-limitations-and-open-questions)
- [Roadmap](#roadmap)
- [Contributing (Stellar Wave on Drips)](#contributing-stellar-wave-on-drips)
- [Security](#security)
- [License](#license)
- [References](#references)

---

## The problem

On Soroban, contract state expires. Every contract data entry and contract code entry carries a `liveUntilLedger`; once the current ledger passes it, the entry is no longer live. What happens next depends on the storage type:

| Storage type | On expiry | Restorable? | TTL |
|---|---|---|---|
| **Temporary** | Permanently deleted | No | Per entry |
| **Persistent** | Archived | Yes | Per entry |
| **Instance** | Archived | Yes | Shared with the contract instance |
| **Contract code (WASM)** | Archived | Yes | Per code entry |

Since Protocol 23 (CAP-66), archived persistent and instance entries can be restored automatically when a transaction is simulated and the entries appear in its restore list. Restoration still costs fees, restored entries come back at only the minimum TTL, and manually built transactions that skip simulation fail on archived entries. Losing track of expiry is still a real operational risk.

Several tools now monitor TTLs and extend entries automatically. **All of them share one blind spot: they must already know which storage keys exist.**

- Stellar RPC's `getLedgerEntries` returns TTL data (`liveUntilLedgerSeq`) **only for keys you supply**, up to 200 per request.
- No RPC method lists all storage entries belonging to a contract.
- Instance storage and the WASM code entry can be found from the contract ID alone. Persistent and temporary entries are often keyed by user addresses, IDs, or composite values (for example `Balance(Address)`), and they cannot be guessed.

So existing monitors either ask the operator to list keys by hand, or collect keys only from transactions they happen to observe after they start running. Any entry written before that, or through a path the operator forgot, goes unmonitored until it is archived.

## What StateMap does

StateMap reads ledger close metadata, which records every change to every ledger entry, and builds a continuously updated table of:

- every `ContractData` entry per contract: key (raw XDR and decoded), durability, last-modified ledger
- every `ContractCode` entry and which contracts reference it
- the matching `TTL` entry for each one, so `liveUntilLedgerSeq` is always current
- lifecycle events: created, updated, TTL extended, evicted or archived, restored, deleted

Then it makes that inventory useful:

- **Inventory API**: list all entries for a contract, filter by durability, sort by time to expiry.
- **Expiry views**: entries expiring within N ledgers or days, across one contract or many.
- **Exports**: key lists in formats that existing TTL monitors and extenders accept, so StateMap feeds them instead of competing with them.
- **History**: when an entry was created, how often its TTL was extended, when it was archived or restored.

StateMap is **read-only**. It never holds keys, signs, or submits transactions.

## How it relates to existing tools

StateMap is designed to **complement** the tools below, not replace them. The comparison reflects their public READMEs as of December 2026. Please open an issue if anything here is out of date.

| Tool | What it does well | Where StateMap fits |
|---|---|---|
| **Sorokeep** (TypeScript) | Monitoring daemon, alerts, automatic extension, restore, cost tracking | Finds keys from instance and code entries, transactions it observes, and manual `--storage-keys`. StateMap can supply the full key list. |
| **soroban-state-sentinel** (Rust) | TTL health bands, exact rent cost, unsigned extend and restore transactions, CI exit codes | Needs persistent keys passed with `--keys` and notes that RPC cannot enumerate them. StateMap can supply them. |
| **SoroProbe** | CI-oriented TTL health checks and simulation | Takes keys through `--key` and `--key-file`. StateMap can generate the key file. |
| **Hubble** (SDF BigQuery dataset) | Full history in `contract_data`, `ttl`, and snapshot tables | Requires BigQuery and SQL, is batch-oriented, and is not a self-hosted API. StateMap is a lightweight, self-hostable service with an API focused on TTL. |
| **Event indexers and explorers** | Contract events and decoded instance storage | Events don't reveal every storage key, and instance storage is only one entry. StateMap tracks every data entry and its TTL. |

## How it works

```
 ┌──────────────────────────┐     ┌──────────────────────────┐
 │  Ledger data lake        │     │  Stellar RPC             │
 │  (Galexie / public S3)   │     │  getLedgers (live tail)  │
 │  backfill from genesis   │     │  getLedgerEntries        │
 └────────────┬─────────────┘     └────────────┬─────────────┘
              │ LedgerCloseMeta (XDR)          │
              └───────────────┬────────────────┘
                              ▼
                 ┌──────────────────────────┐
                 │  Ingester                │
                 │  - walk tx + upgrade meta│
                 │  - ContractData/Code/TTL │
                 │    entry changes         │
                 │  - evicted keys          │
                 └────────────┬─────────────┘
                              ▼
                 ┌──────────────────────────┐
                 │  Store (Postgres/SQLite) │
                 │  entries · ttl · events  │
                 └────────────┬─────────────┘
              ┌───────────────┼────────────────┐
              ▼               ▼                ▼
        REST API          CLI            Exporters
                                   (Sorokeep / sentinel /
                                    SoroProbe key files)
```

### 1. Ledger sources

- **Live tail**: Stellar RPC `getLedgers` returns full `LedgerCloseMeta` for recent ledgers. Self-hosted RPC keeps about 7 days by default (`HISTORY_RETENTION_WINDOW`).
- **Backfill**: to build a complete inventory for a contract deployed months ago, StateMap must replay from the contract's deployment ledger. Ledger metadata from genesis is available from Galexie-built data lakes, including the public AWS Open Data bucket `s3://aws-public-blockchain/v1.1/stellar/ledgers/pubnet` (SEP-54 layout). RPC 23.0+ can also serve older ledgers through `getLedgers` when it is connected to a data lake.

The ingester is a Go service built on the official Stellar Ingest SDK ledger backends. The SDK has backends for data lakes and for RPC, so backfill and live tail share one code path.

### 2. Change extraction

For each ledger, the ingester walks the ledger entry changes in transaction metadata and records:

- `CONTRACT_DATA` and `CONTRACT_CODE` changes: created, updated, removed
- `TTL` entry changes. A `TTLEntry` is `{ keyHash, liveUntilLedgerSeq }`, where `keyHash` is the hash of the associated `LedgerKey`. StateMap computes the same hash for each data or code key it sees and joins the two.
- **Protocol 23+ eviction and restoration**: core emits `LedgerCloseMetaV2`. Evicted keys, both persistent and temporary, are listed in `evictedKeys`. An evicted persistent entry moves to the Hot Archive and its TTL entry is deleted. Restored entries appear as `LEDGER_ENTRY_RESTORE` changes. Only the key is present for evicted entries, not the full entry, so StateMap keeps the last known value from earlier changes.

### 3. Reconciliation

The ledger metadata is the source of truth, but StateMap checks itself against the live network. It periodically samples entries with `getLedgerEntries`, in batches of 200 or fewer keys, compares `liveUntilLedgerSeq` and `lastModifiedLedgerSeq` with its own records, and flags any drift.

### 4. Cost estimates

StateMap does not hard-code fee rates. Where it shows rent or restore estimates, it reads the current network configuration settings. Estimates are labelled as estimates. The authoritative cost of any transaction is what simulation returns.

## Data model

```sql
-- One row per live, archived, or deleted storage/code entry
CREATE TABLE entries (
  ledger_key_hash      BYTEA PRIMARY KEY,   -- hash of the XDR LedgerKey (joins to TTL)
  contract_id          TEXT,                -- C... (NULL for code entries)
  entry_type           TEXT NOT NULL,       -- 'contract_data' | 'contract_code'
  durability           TEXT,                -- 'persistent' | 'temporary' | 'instance'
  key_xdr              BYTEA NOT NULL,
  key_decoded          JSONB,               -- best-effort ScVal decoding
  wasm_hash            BYTEA,               -- for code entries / instance references
  live_until_ledger    BIGINT,              -- from the TTL entry
  last_modified_ledger BIGINT NOT NULL,
  state                TEXT NOT NULL,       -- 'live' | 'archived' | 'deleted'
  created_ledger       BIGINT,
  updated_at           TIMESTAMPTZ NOT NULL
);

-- Append-only lifecycle log
CREATE TABLE entry_events (
  ledger_key_hash  BYTEA NOT NULL,
  ledger_seq       BIGINT NOT NULL,
  tx_hash          BYTEA,               -- NULL for eviction (not tx-driven)
  event            TEXT NOT NULL,       -- created|updated|ttl_extended|evicted|restored|deleted
  old_live_until   BIGINT,
  new_live_until   BIGINT
);

CREATE INDEX ON entries (contract_id, live_until_ledger);
```

## API *(planned)*

```
GET /v1/contracts/{contractId}/entries
      ?durability=persistent|temporary|instance
      &state=live|archived|deleted
      &expiring_within_ledgers=17280
      &sort=live_until_asc
      &cursor=...

GET /v1/contracts/{contractId}/summary
      → counts per durability and state, soonest expiry, code entry status

GET /v1/entries/{ledgerKeyHash}

GET /v1/entries/{ledgerKeyHash}/history

GET /v1/expiring?within_ledgers=120960&contracts=C...,C...

GET /v1/contracts/{contractId}/export?format=keys-json|keys-xdr|sorokeep|sentinel|soroprobe

GET /v1/health   → latest ingested ledger, lag vs network, backfill status
```

## CLI *(planned)*

```bash
# Inventory a contract (backfills from its deployment ledger if not yet indexed)
statemap inventory CABC...XYZ --network mainnet

# Show entries expiring in the next 14 days (~241,920 ledgers at ~5s/ledger)
statemap expiring CABC...XYZ --within 14d

# Export keys for another tool
statemap export CABC...XYZ --format sentinel > keys.txt

# Check StateMap's records against live RPC
statemap verify CABC...XYZ --sample 200
```

## Exports for TTL tools *(planned)*

| Target | Format | Status |
|---|---|---|
| Generic | JSON array of `{ key_xdr, durability, live_until_ledger }` | planned |
| Generic | Newline-separated base64 `LedgerKey` XDR | planned |
| Sorokeep | `--storage-keys` input | planned |
| soroban-state-sentinel | `--keys` input | planned |
| SoroProbe | `--key-file` input | planned |

## Getting started *(planned)*

```bash
git clone https://github.com/<org>/statemap
cd statemap
cp .env.example .env          # set NETWORK, RPC_URL, DATASTORE_*
docker compose up -d          # postgres + ingester + api
statemap inventory <CONTRACT_ID>
```

Requirements: Docker, plus access to a Stellar RPC endpoint and, for backfill, a ledger data lake (the public AWS bucket works for mainnet).

### Building from source

```bash
go build -o bin/statemap ./cmd/statemap
go build -o bin/ingester ./cmd/ingester
bin/statemap --help
```

See `docs/cli.md` for the full command reference and the `Makefile` for
test, lint, and Docker targets. The TypeScript SDK and dashboard build
with `make sdk-build` and `make dashboard-build` respectively.

## Configuration *(planned)*

| Variable | Description | Example |
|---|---|---|
| `NETWORK` | `mainnet` \| `testnet` | `testnet` |
| `RPC_URL` | Stellar RPC endpoint for the live tail and verification | `https://soroban-testnet.stellar.org` |
| `DATASTORE_TYPE` | Data lake backend | `S3` / `GCS` |
| `DATASTORE_PATH` | Data lake path | `aws-public-blockchain/v1.1/stellar/ledgers/pubnet` |
| `DATABASE_URL` | Postgres connection, or a SQLite file for single-contract mode | `postgres://...` |
| `WATCH_CONTRACTS` | Comma-separated contract IDs. Empty means every contract. | `CABC...,CDEF...` |
| `LEDGER_CLOSE_SECONDS` | Assumed close time used to convert durations | `5` |
| `WATCHDOG_WITHIN_LEDGERS` | Expiry warning window for the ingester's watchdog | `60480` |

## Network facts the design depends on

| Fact | Value / behaviour | Checked |
|---|---|---|
| Average ledger close time | ~5 seconds (approximate) | Dec 2026 |
| `minPersistentTTL` (mainnet) | 2,073,600 ledgers (~120 days) | Dec 2026 |
| Max entry TTL | Network parameter, read from config. Not hard-coded. | — |
| `getLedgerEntries` batch limit | 200 keys per request | Dec 2026 |
| RPC default history retention | ~7 days (120,960 ledgers) | Dec 2026 |
| Archived persistent entries | Cannot be re-created, only restored | Dec 2026 |
| Auto-restore (P23, CAP-66) | Only for entries in the transaction's restore list. Restored at minimum TTL. Fees apply. | Dec 2026 |

## Known limitations and open questions

1. **Backfill cost.** Replaying from a contract's deployment ledger means reading many ledger files from the data lake.
2. **Deployment ledger discovery.** Finding where to start backfill for an arbitrary contract needs a lookup.
3. **Key decoding.** Human-readable decoding works best when the contract spec is available.
4. **Evicted entry values.** From Protocol 23, eviction metadata carries only the key.
5. **Hash join correctness.** Matching TTL entries to data and code entries depends on computing the `LedgerKey` hash exactly as core does.
6. **Historic protocol differences.** Backfill across protocol boundaries needs version-aware parsing.

## Roadmap

| Milestone | Scope | Status |
|---|---|---|
| **M0: Foundations** | Repo, CI, XDR fixtures from real testnet ledgers, `LedgerKey` to TTL hash join with tests | scaffolded (fixtures pending recording) |
| **M1: Single-contract inventory** | Ingester (RPC live tail), SQLite store, `inventory` and `expiring` CLI commands, `verify` against RPC | scaffolded |
| **M2: Backfill** | Data-lake backfill from the deployment ledger, Protocol 23 eviction and restore handling, resumable cursors | scaffolded (SDK XDR walker pending) |
| **M3: API & exports** | REST API, Postgres store, generic JSON and XDR exports, OpenAPI spec | scaffolded |
| **M4: Ecosystem integrations** | Exporters for Sorokeep, sentinel, SoroProbe. TypeScript client SDK. | formats provisional; SDK drafted |
| **M5: Dashboard** | Web UI with an expiry timeline per contract, entry history, multi-contract view | skeleton |
| **M6: Scale** | Multi-contract and all-contract modes, benchmarks, Prometheus metrics, Helm chart | metrics groundwork only |

## Contributing (Stellar Wave on Drips)

StateMap participates in the [Stellar Wave Program](https://www.drips.network/wave) on Drips.

| Tier | Points | Typical StateMap work |
|---|---|---|
| Trivial | 100 | Docs, a CLI flag, an error message, one test fixture |
| Medium | 150 | A new export format, an API filter, parsing a specific change type |
| High | 200 | Data-lake backfill, Protocol 23 eviction handling, the dashboard expiry timeline |

Please read [`CONTRIBUTING.md`](./CONTRIBUTING.md) for setup, code style, and how to record new XDR fixtures.

## Security

StateMap is read-only and handles no secret keys. If you find a vulnerability, please report it privately as described in [`SECURITY.md`](./SECURITY.md).

## License

Apache-2.0. See [`LICENSE`](./LICENSE).

## References

- Stellar Docs: [State Archival](https://developers.stellar.org/docs/learn/fundamentals/contract-development/storage/state-archival)
- Stellar Docs: [`getLedgerEntries`](https://developers.stellar.org/docs/data/apis/rpc/api-reference/methods/getLedgerEntries)
- Stellar Docs: [Galexie](https://developers.stellar.org/docs/data/galexie)
- Hubble: [Contract Data Snapshot](https://developers.stellar.org/docs/data/analytics/hubble/data-catalog/data-dictionary/silver/contract-data-snapshot)
- Related tools: [Sorokeep](https://github.com/TegoLabs/sorokeep), [soroban-state-sentinel](https://github.com/stellar-archival-labs/soroban-state-sentinel)
- Drips: [Participating in a Wave](https://docs.drips.network/wave/maintainers/participating-in-a-wave)
