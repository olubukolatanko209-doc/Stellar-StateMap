# StateMap CLI Reference

The `statemap` binary provides local access to the inventory. All commands
read the environment (or a `.env` file) for `NETWORK`, `RPC_URL`, `DATABASE_URL`
or `SQLITE_PATH`, and the other variables documented in `.env.example`.

## Global flags

| Flag | Description |
|---|---|
| `--config <path>` | Path to a `.env` file (default: `.env` in the working directory) |
| `--network, -n` | `mainnet` or `testnet` (default `testnet`) |
| `--rpc-url` | Stellar RPC endpoint URL |
| `--db` | Postgres DSN or SQLite file path |
| `--log-level` | `debug`, `info`, `warn`, `error` |
| `--log-format` | `text` or `json` |

## Commands

### `statemap inventory <CONTRACT_ID>`

Indexes a contract's storage by ingesting ledger metadata from RPC, then
prints a table of every entry with its durability, state, and time-to-expiry.

- `--follow, -f` keeps the ingester running after the initial inventory,
  updating as new ledgers close.

The start ledger comes from the stored cursor when resuming, or from
7 days back (approximately 120,960 ledgers) on a fresh start.

### `statemap expiring <CONTRACT_ID> --within <window>`

Lists entries whose `live_until_ledger` falls within the window relative to
the current network ledger.

`--within` accepts a raw ledger count (`17280`) or a duration string
(`14d`, `7d`, `2h`, `30m`, `45s`). Duration strings are converted using the
assumed close time (default 5 s); the CLI prints an explicit note when the
value is an estimate.

### `statemap export <CONTRACT_ID> --format <fmt>`

Writes storage keys to stdout in a format another TTL tool can consume.

| Format | Consumer |
|---|---|
| `keys-json` | Generic JSON array |
| `keys-xdr` | Newline-separated base64 `LedgerKey` XDR |
| `sorokeep` | Sorokeep `--storage-keys` |
| `sentinel` | soroban-state-sentinel `--keys` |
| `soroprobe` | SoroProbe `--key-file` |

`--include-archived` adds archived entries; TTL tools cannot extend them
without restoration, so they are excluded by default.

### `statemap verify <CONTRACT_ID> --sample 200`

Samples up to 200 entries (the `getLedgerEntries` batch limit) and compares
the stored `live_until_ledger` with the network. Exits 1 when drift is
detected, so it can gate CI.

### `statemap summary <CONTRACT_ID>`

Counts per durability and state, soonest expiry, code entry status.

### `statemap history <LEDGER_KEY_HASH>`

The append-only lifecycle event log for one entry: created, updated,
ttl_extended, evicted, restored, deleted.

### `statemap contracts`

The multi-contract view: every indexed contract with live/archived counts
and expiry ranges.

### `statemap wasm <CONTRACT_ID>`

The WASM code entries a contract references, with first-seen ledgers.

### `statemap serve`

Starts the REST API server (see `docs/openapi.yml`).

### `statemap fixture record --ledger <seq>`

Records a real ledger's XDR to `fixtures/` for tests. Update the fixture
index in `fixtures/README.md` after recording.
