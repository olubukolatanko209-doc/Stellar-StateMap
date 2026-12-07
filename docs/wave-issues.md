# Wave Issue Scoping Guide

This document defines how StateMap issues are written for the
[Drips Wave Program](https://www.drips.network/wave), so contributors can
start work without guessing intent.

## Every Wave issue contains

1. **Context** — why the work matters, linking to the relevant design doc
   (`docs/design/*.md`) and code paths (`internal/...`).
2. **Acceptance criteria** — testable statements. An issue closes only when
   each criterion is demonstrably true (unit test, fixture test, or
   documented output).
3. **Pointers** — file paths, function names, and related tests.
4. **Tier** — Trivial (100 pts), Medium (150 pts), High (200 pts), using the
   complexity tiers Drips publishes for the Wave.

## Tier calibration

| Tier | Points | What it looks like in this repo |
|---|---|---|
| Trivial | 100 | A CLI flag, an error message, a docs section, one fixture recording |
| Medium | 150 | A new export format, an API filter, parsing a specific change type, a watchdog notifier |
| High | 200 | Data-lake backfill hardening, Protocol 23 eviction handling, the dashboard expiry timeline |

When in doubt between two tiers, scope at the lower one and split the rest
into a follow-up issue.

## Worked example (Medium, 150 pts)

> **Title:** Add `json-lines` export format
>
> **Context.** Exports currently ship JSON, XDR, CSV, and three
> tool-specific shapes. Stream-processing consumers (shell pipelines, log
> shippers) want newline-delimited JSON. See
> `docs/design/export-formats.md` and `internal/exporter/exporter.go`.
>
> **Acceptance criteria.**
> - `statemap export <C> --format json-lines` emits one JSON object per line.
> - Each line contains `key_xdr`, `durability`, `live_until_ledger`.
> - `exporter.ParseFormat("json-lines")` succeeds and is listed in
>   `KnownFormats`.
> - Unit tests cover empty input, single entry, and multi-entry output.
> - The format table in `docs/design/export-formats.md` gains a row.
>
> **Pointers.** `internal/exporter/exporter.go` (format switch),
> `internal/exporter/exporter_test.go` (test pattern),
> `internal/api/handler/handler.go` (`contentTypeForFormat`).

## Anti-patterns

- Issues titled "improve X" without measurable criteria.
- Bundling two subsystems in one issue (backfill + API, say) — split them.
- Acceptance criteria that require a live network. Everything an issue
  needs must be reproducible offline with fixtures or mocks.
