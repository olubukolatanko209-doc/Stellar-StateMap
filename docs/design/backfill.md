# Backfill Design

## Goal

Build a complete inventory for a contract deployed before the live tail
started, by replaying ledger history from the contract's deployment ledger
(or the earliest available ledger).

## Ledger sources

- **Data lake (primary).** Galexie-built buckets following SEP-54, including
  the public AWS Open Data bucket
  `s3://aws-public-blockchain/v1.1/stellar/ledgers/pubnet`. Objects are
  zstd-compressed XDR addressed by zero-padded sequence.
- **RPC 23.0+ (secondary).** `getLedgers` can serve older ledgers when the
  RPC node is connected to a data lake. Subject to rate limits; treat as a
  convenience path, not the main one.

## Cost model

Replaying N ledgers means fetching N objects. Single-contract backfill from
a recent deployment is practical on a laptop. All-contract backfill from
genesis (mainnet is past 500M+ ledgers) is a serious storage and compute
project — that is M6 scope, with benchmarks as the milestone deliverable.

Practical implication: StateMap backfills per contract, from the ledger
where the contract first appears, not from genesis.

## Deployment ledger discovery

To know where to start, StateMap must find the contract's first ledger.
Candidate approaches:

1. RPC `getContractData` for the instance entry, then walk
   `lastModifiedLedgerSeq` backwards — incomplete, since the instance
   entry's last-modified changes over time.
2. Hubble's `contract_data` / transactions tables — precise but requires
   BigQuery access.
3. Explorer API (e.g. stellar.expert) — simple, third-party dependency.
4. Binary search on the data lake: probe ledgers for the contract's code
   hash. O(log n) fetches, no external dependency.

The current design favours (4) with (2) as an optional accelerator, but the
decision is explicitly open (see README, known limitations #2).

## Resumability

The `ingest_cursors` table records the last fully processed ledger per
network. The `Backfill` runner (internal/ingester/backfill.go) streams from
the data lake, processes each ledger through the same `processLedger` path
as the live tail, and skips bad ledgers with an error log — progress is
prioritised, and the reconciler surfaces gaps later.

Backfill and live tail share one code path by design: both deliver
`LedgerCloseMeta` XDR through the same processor, so eviction and restore
handling cannot diverge between them.

## Protocol boundaries

Backfilling from before Protocol 23 must handle:

- Pre-P23 eviction metadata (`evictedTemporaryLedgerKeys`), renamed in P23.
- The hot archive artifact's absence before P22.
- `LEDGER_ENTRY_RESTORE` changes only existing from P23 (CAP-66).

The protocol feature table (`internal/ingester/protocol_versions.go`)
gates which fields each version's parser reads.
