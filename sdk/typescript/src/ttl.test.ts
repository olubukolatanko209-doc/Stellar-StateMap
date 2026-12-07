import { describe, expect, it } from 'vitest';
import {
  DEFAULT_LEDGER_CLOSE_SECONDS,
  currentLedger,
  daysLeft,
  durationToLedgers,
  ledgersLeft,
  ledgersPerDay,
} from './ttl.js';
import type { ContractEntry, HealthResponse } from './types.js';

describe('ttl helpers', () => {
  it('ledgersPerDay uses the close time', () => {
    expect(ledgersPerDay(5)).toBe(17280);
    expect(ledgersPerDay(1)).toBe(86400);
  });

  it('DEFAULT_LEDGER_CLOSE_SECONDS is 5', () => {
    expect(DEFAULT_LEDGER_CLOSE_SECONDS).toBe(5);
  });

  it('durationToLedgers converts days', () => {
    expect(durationToLedgers('14d')).toBe(241_920);
    expect(durationToLedgers('1d')).toBe(17_280);
  });

  it('durationToLedgers converts hours', () => {
    expect(durationToLedgers('2h')).toBe(1_440);
  });

  it('durationToLedgers rejects invalid input', () => {
    expect(() => durationToLedgers('14days')).toThrow();
    expect(() => durationToLedgers('abc')).toThrow();
  });

  it('ledgersLeft computes the difference', () => {
    const entry = { live_until_ledger: 2_000_000 } as ContractEntry;
    expect(ledgersLeft(entry, 1_999_000)).toBe(1_000);
  });

  it('ledgersLeft returns null for unknown TTL', () => {
    const entry = { live_until_ledger: null } as ContractEntry;
    expect(ledgersLeft(entry, 100)).toBeNull();
  });

  it('daysLeft estimates days', () => {
    const entry = { live_until_ledger: 2_000_000 } as ContractEntry;
    // 17280 ledgers = 1 day at 5s.
    expect(daysLeft(entry, 2_000_000 - 17_280)).toBeCloseTo(1);
  });

  it('currentLedger prefers the network ledger', () => {
    const health = {
      latest_ingested_ledger: 100,
      network_latest_ledger: 150,
    } as HealthResponse;
    expect(currentLedger(health)).toBe(150);
  });

  it('currentLedger falls back to ingested', () => {
    const health = { latest_ingested_ledger: 100 } as HealthResponse;
    expect(currentLedger(health)).toBe(100);
  });
});
