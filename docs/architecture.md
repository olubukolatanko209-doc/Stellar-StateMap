# StateMap Architecture

## Overview

StateMap is a read-only indexer for Soroban contract storage. It reads Stellar
ledger close metadata, extracts `ContractData`, `ContractCode`, and `TTL` entry
changes, and maintains a queryable inventory of every storage entry and its
expiry.

```
┌──────────────┐     ┌──────────────┐
│  Data lake    │     │  Stellar RPC │
│  (backfill)   │     │  (live tail)  │
└──────┬───────┘     └──────┬───────┘
       │    LedgerCloseMeta  │
       └────────┬───────────┘
                ▼
        ┌───────────────┐
        │   Ingester    │
        │  (Go daemon)  │
        └──────┬────────┘
               ▼
        ┌───────────────┐
        │     Store     │
        │ SQLite/Postgres│
        └──────┬────────┘
       ┌───────┼────────┐
       ▼       ▼        ▼
    REST API   CLI    Exporters
```

## Components

### Ledger backends (`internal/ingester/backend`)

Two implementations of the `LedgerBackend` interface:

- **RPCBackend** streams via `getLedgers` with cursor-based pagination,
  polling every ~6s when at the chain tip. Used for live-tail ingestion.
- **DataLakeBackend** reads zstd-compressed XDR objects from a SEP-54 layout
  data lake (e.g. the public AWS bucket). Used for historical backfill.

### Change extraction (`internal/ingester/processor`)

Per-entry-type parsers:

- `ContractData` keys: contract ID, durability, ScVal key
- `ContractCode` keys: WASM hash
- `TTL` entries: key hash + liveUntilLedgerSeq
- Evicted keys (Protocol 23+ `LedgerCloseMetaV2.evictedKeys`)
- Restored entries (CAP-66 `LEDGER_ENTRY_RESTORE`)

### Hash join (`internal/ingester/hashing.go`)

The core correctness challenge: TTL entries reference their associated
entry by the SHA-256 hash of the XDR `LedgerKey`. StateMap computes the same
hash for each data/code key it sees and joins the two in-memory per ledger.
Correctness is verified by `statemap verify` against RPC.

### Store (`internal/store`)

- `PostgresStore`: production, multi-contract mode
- `SQLiteStore`: single-contract / local mode
- `MockStore`: in-memory, for unit tests

All three implement the `Store` interface.

### Reconciler (`internal/reconciler`)

Periodically samples up to 200 entries (the RPC batch limit) and compares
`liveUntilLedgerSeq` against stored values. Drift is logged as a warning.

### API (`internal/api`)

Chi-based REST server under `/v1`. Binary fields (hashes, XDR, WASM) are
base64-encoded in JSON responses.

### Exporters (`internal/exporter`)

Five formats: `keys-json`, `keys-xdr`, `sorokeep`, `sentinel`, `soroprobe`.
Formats for the three named tools are provisional pending maintainer
agreement.

## Data flow per ledger

1. Backend delivers raw `LedgerCloseMeta` XDR
2. Ingester parses entry changes (tx meta + upgrade meta + evicted keys)
3. TTL changes are extracted into a hash → liveUntil map
4. The map is merged into the data/code changes (the hash join)
5. Changes become `Entry` + `EntryEvent` records
6. Batch upsert into the store inside one transaction
7. Ingestion cursor advances

## Failure modes

| Failure | Behaviour |
|---|---|
| RPC unavailable | Ingester logs and retries; cursor is unchanged |
| Data lake 404 | Backfill ends cleanly (end of available data) |
| Malformed XDR | Ledger is logged and skipped; error counter incremented |
| Store write failure | Ledger processing aborts; cursor does not advance; ledger is retried on restart |
| Drift detected | Reconciler logs; `statemap verify` exits 1 for CI |

## Design decisions

- **Read-only.** StateMap never signs or submits. Operational risk is limited
  to parsing untrusted XDR and serving the API.
- **No hard-coded network params.** Fee and TTL parameters are read from
  `getNetworkConfig` and labelled as estimates.
- **Ledger metadata is the source of truth.** RPC is only used for
  verification and the live tail, not for state.
- **Hash join computed locally.** Matching TTL entries depends on computing
  the LedgerKey hash exactly as core does; this is fixture-tested.
