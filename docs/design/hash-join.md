# The LedgerKey → TTL Hash Join

## The problem

Every Soroban ledger entry (contract data, contract code) has a companion
`TTL` entry that carries its `liveUntilLedgerSeq`. The TTL entry does not
embed the key it belongs to; instead it stores `keyHash` — the SHA-256 of the
XDR-serialised `LedgerKey` of the associated entry.

To answer "when does this storage entry expire?", StateMap must:

1. see the data or code entry (from `CONTRACT_DATA` / `CONTRACT_CODE` changes), and
2. find the matching TTL entry by computing the same hash Stellar core does.

This is the single most correctness-critical piece of the pipeline. If the
hash differs by one byte of serialisation, the join silently fails and
`live_until_ledger` stays null — the inventory looks complete but every
entry appears to have unknown expiry, which is worse than no data.

## How the join works

Per ledger, the ingester:

1. Extracts every change from transaction and upgrade metadata.
2. Partitions changes into entry changes (data/code) and TTL changes
   (`SplitChangesByType`).
3. Builds a map `hex(SHA-256(keyXDR)) → liveUntil` from the TTL changes
   (`ExtractTTLMap`). A liveUntil of 0 means the TTL entry was removed:
   temporary entries are permanently deleted, persistent entries are
   archived.
4. Merges the map into the entry changes (`MergeTTLIntoChanges`), setting
   `PostLiveUntil` on each matching change.

The map is per-ledger and in-memory: a TTL change and the entry change it
governs always appear in the same ledger (extension transactions update
both footprints atomically).

## Why the hash must be byte-exact

Stellar core hashes the canonical XDR encoding of the `LedgerKey` union. Any
difference — field padding, discriminant width, union arm ordering — yields a
different hash. Consequences:

- StateMap hashes the raw key bytes exactly as they appear in ledger
  metadata. It never re-serialises a parsed key back to bytes, because a
  parse→serialise round-trip is where canonical-encoding bugs creep in.
- When backfilling across protocol versions, the `LedgerKey` XDR itself has
  been stable since Protocol 20, but the change framing around it has not.
  The version-aware parser (see `protocol_versions.go`) selects the correct
  frame per protocol.

## Verifying the join

Three layers of verification:

1. **Fixture tests.** Recorded blobs from real testnet ledgers. A fixture
   with a known TTL extension must produce an entry whose
   `live_until_ledger` equals the on-chain value. Fixtures cover
   temporary, persistent, instance, and code entries.

2. **`statemap verify`.** Samples up to 200 entries (the
   `getLedgerEntries` batch limit) and compares stored `live_until_ledger`
   with the network. Exits 1 on drift, so it can gate CI.

3. **The reconciler.** Runs the same comparison continuously in the
   ingester daemon and logs drift as a warning.

## Failure modes

| Symptom | Likely cause |
|---|---|
| All entries have `live_until_ledger: null` | Hash mismatch (join never matches) |
| Occasional null TTL | TTL change landed in a different ledger than the entry change — should not happen on-chain; investigate |
| `verify` reports "store ahead" | Ingestion wrote a TTL the network does not have (bug) |
| `verify` reports "entry missing on network" | Entry evicted; ingester missed the eviction (P23 handling) |
