/**
 * TTL arithmetic helpers shared by clients and dashboards.
 */

import type { ContractEntry, HealthResponse } from './types.js';

/** Default assumed ledger close time, in seconds. */
export const DEFAULT_LEDGER_CLOSE_SECONDS = 5;

/** Ledgers per day at the assumed close time (estimate). */
export function ledgersPerDay(closeSeconds: number = DEFAULT_LEDGER_CLOSE_SECONDS): number {
  return 86400 / closeSeconds;
}

/** Convert a duration string like "14d" or "2h" to a ledger count (estimate). */
export function durationToLedgers(
  duration: string,
  closeSeconds: number = DEFAULT_LEDGER_CLOSE_SECONDS,
): number {
  const m = /^(\d+)(d|h|m|s)$/.exec(duration);
  if (!m) {
    throw new Error(`cannot parse duration: ${duration}`);
  }
  const n = Number(m[1]);
  let seconds: number;
  switch (m[2]) {
    case 'd':
      seconds = n * 86400;
      break;
    case 'h':
      seconds = n * 3600;
      break;
    case 'm':
      seconds = n * 60;
      break;
    default:
      seconds = n;
      break;
  }
  return Math.floor(seconds / closeSeconds);
}

/** Remaining ledgers for an entry, given the current ledger. */
export function ledgersLeft(entry: ContractEntry, currentLedger: number): number | null {
  if (entry.live_until_ledger == null) return null;
  return entry.live_until_ledger - currentLedger;
}

/** Estimated days until expiry (labelled as an estimate). */
export function daysLeft(
  entry: ContractEntry,
  currentLedger: number,
  closeSeconds: number = DEFAULT_LEDGER_CLOSE_SECONDS,
): number | null {
  const left = ledgersLeft(entry, currentLedger);
  if (left == null) return null;
  return (left * closeSeconds) / 86400;
}

/** Current ledger from a health response. */
export function currentLedger(health: HealthResponse): number {
  return health.network_latest_ledger ?? health.latest_ingested_ledger;
}
