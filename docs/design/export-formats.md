# Export Format Design

## Goal

Each monitoring tool in the Soroban TTL ecosystem must be able to consume a
complete key list from StateMap with zero manual key management by the
operator. Exports feed existing tools; StateMap does not compete with them.

## Inventory

| Format | Selector | Consumer | Contract |
|---|---|---|---|
| `keys-json` | `--format keys-json` | Generic | JSON array of `{key_xdr, durability, live_until_ledger, state}` |
| `keys-xdr` | `--format keys-xdr` | Generic | One base64 `LedgerKey` XDR per line |
| `csv` | `--format csv` | Spreadsheets | Header row + one row per entry |
| `sorokeep` | `--format sorokeep` | Sorokeep | JSON array of `{key, durability}` for `--storage-keys` |
| `sentinel` | `--format sentinel` | soroban-state-sentinel | base64 XDR lines for `--keys` |
| `soroprobe` | `--format soroprobe` | SoroProbe | JSON array of `{key, liveUntilLedger}` for `--key-file` |

## Design rules

1. **Live entries only by default.** Archived entries cannot be extended
   without restoration, so including them in a key list destined for a TTL
   extender would produce failing transactions. `--include-archived` opts in.

2. **No tool-specific logic in the core.** Each named format is a thin
   serialiser in `internal/exporter`. Generic formats (json, xdr, csv) are
   always exact.

3. **Formats marked provisional** until confirmed with each maintainer.
   The `sorokeep`, `sentinel`, and `soroprobe` shapes are our best-guess
   alignments from their public READMEs as of December 2026. We open issues
   in each repo before M4 ships to confirm the exact field names and
   structure.

4. **Base64, never hex, for XDR keys.** Stellar RPC and the tools all speak
   base64 XDR; hex is used only for the internal ledger_key_hash.

5. **Durability always included** where the consumer supports it. Temporary
   and persistent entries have different archival semantics, and tools that
   extend TTLs need to know which entries are restorable.

## Naming

The selector strings (`keys-json`, etc.) are stable API surface. Adding a
format never removes or renames an existing one; `statemap export
--format` with an unknown string is an error, not a fallback.

## Open questions

- Should `keys-xdr` include a header comment line with the source contract
  and current ledger? Sorokeep and sentinel ignore comments, but a strict
  parser would reject them. Currently: no header.
- SoroProbe's `--key-file` may accept a plain-text list rather than JSON.
  Confirm before finalising `soroprobe`.
