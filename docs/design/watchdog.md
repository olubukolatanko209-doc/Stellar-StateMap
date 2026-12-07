# Watchdog and Reconciliation Design

## Two safety nets, different jobs

| | Reconciler | Watchdog |
|---|---|---|
| Question | "Is our data wrong?" | "Is something about to expire?" |
| Source | RPC `getLedgerEntries` vs the store | The store itself |
| Cadence | `RECONCILE_INTERVAL_SECONDS` (default 1h) | `WATCHDOG_INTERVAL_SECONDS` (default 5m) |
| On hit | Logs drift, classified | Fans out to notifiers |

They are deliberately separate: correctness and urgency are different
concerns, and they fail independently.

## Reconciler

Samples up to 200 entries per run — the `getLedgerEntries` batch limit —
randomly from the live set, fetches their current `liveUntilLedgerSeq`
from RPC, and classifies each discrepancy (`ClassifyDrift`):

- **entry missing on network (evicted or deleted)** — the ingester
  missed an eviction; check Protocol 23 `evictedKeys` handling.
- **store stale (missing TTL record)** — the hash join never matched:
  a correctness bug, highest priority.
- **store stale (ingestion lag)** — benign right after startup.
- **store ahead (possible ingestion bug)** — should never happen.

`statemap verify` exposes the same check on demand and exits 1 on drift
for CI use.

## Watchdog

Evaluates a warning window (`WATCHDOG_WITHIN_LEDGERS`, default 60,480
≈ 3.5 days at the assumed 5 s close time) against the store. When live
entries fall inside the window it emits an `Alert` to every registered
`Notifier`.

Notifiers shipped:

- `LogNotifier` — structured warn-level log line. Always on.
- `WebhookNotifier` — JSON POST to `WATCHDOG_WEBHOOK_URL`
  (`event: "entries_expiring"`), suitable for Slack relays or incident
  systems.

StateMap does not sign or submit transactions, so the watchdog cannot
extend TTLs itself — that is the job of the tools StateMap feeds (Sorokeep,
sentinel, SoroProbe) via exports. The watchdog's contract is: tell a
human early, hand them the exact key list.
