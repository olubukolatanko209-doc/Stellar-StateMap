import { describe, expect, it } from 'vitest';
import { entriesUrl, expiringUrl, resolveApiBase, summaryUrl } from './config.js';

describe('dashboard config', () => {
  it('resolveApiBase prefers the explicit value', () => {
    expect(resolveApiBase('http://example.com/')).toBe('http://example.com');
  });

  it('resolveApiBase falls back to localhost', () => {
    expect(resolveApiBase()).toBe('http://localhost:8080');
  });

  it('entriesUrl encodes the contract ID', () => {
    expect(entriesUrl('http://api', 'CABC DEF')).toBe(
      'http://api/v1/contracts/CABC%20DEF/entries',
    );
  });

  it('summaryUrl builds the summary path', () => {
    expect(summaryUrl('http://api/', 'CABC')).toBe(
      'http://api/v1/contracts/CABC/summary',
    );
  });

  it('expiringUrl includes the window', () => {
    expect(expiringUrl('http://api', 241920)).toBe(
      'http://api/v1/expiring?within_ledgers=241920',
    );
  });

  it('expiringUrl joins contracts', () => {
    expect(expiringUrl('http://api', 100, ['A', 'B'])).toBe(
      'http://api/v1/expiring?within_ledgers=100&contracts=A%2CB',
    );
  });
});
