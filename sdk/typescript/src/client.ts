/**
 * StateMap API client.
 *
 * Usage:
 *   const client = new StateMapClient('http://localhost:8080');
 *   const entries = await client.listEntries('CABC...');
 *   const expiring = await client.listExpiring('CABC...', 241920);
 */

import type {
  ContractSummary,
  EntriesResponse,
  EntryEvent,
  HealthResponse,
  ListEntriesOptions,
} from './types.js';

export class StateMapClient {
  private readonly baseUrl: string;

  constructor(baseUrl: string) {
    // Trim trailing slash so path joins are predictable.
    this.baseUrl = baseUrl.replace(/\/+$/, '');
  }

  /** GET /v1/health */
  async health(): Promise<HealthResponse> {
    return this.get<HealthResponse>('/v1/health');
  }

  /** GET /v1/contracts/{contractId}/entries */
  async listEntries(
    contractId: string,
    options: ListEntriesOptions = {},
  ): Promise<EntriesResponse> {
    const params = new URLSearchParams();
    if (options.durability) params.set('durability', options.durability);
    if (options.state) params.set('state', options.state);
    if (options.expiringWithinLedgers != null) {
      params.set('expiring_within_ledgers', String(options.expiringWithinLedgers));
    }
    if (options.sort) params.set('sort', options.sort);
    if (options.limit != null) params.set('limit', String(options.limit));
    if (options.cursor) params.set('cursor', options.cursor);
    const qs = params.toString();
    const path = `/v1/contracts/${encodeURIComponent(contractId)}/entries${qs ? `?${qs}` : ''}`;
    return this.get<EntriesResponse>(path);
  }

  /** GET /v1/contracts/{contractId}/summary */
  async contractSummary(contractId: string): Promise<ContractSummary> {
    return this.get<ContractSummary>(
      `/v1/contracts/${encodeURIComponent(contractId)}/summary`,
    );
  }

  /** GET /v1/entries/{ledgerKeyHash}/history */
  async entryHistory(
    ledgerKeyHash: string,
  ): Promise<{ ledger_key_hash: string; events: EntryEvent[]; count: number }> {
    return this.get(`/v1/entries/${encodeURIComponent(ledgerKeyHash)}/history`);
  }

  /** GET /v1/expiring?within_ledgers=N&contracts=... */
  async listExpiring(
    withinLedgers: number,
    contracts?: string[],
  ): Promise<{ within_ledgers: number; entries: unknown[]; count: number }> {
    const params = new URLSearchParams({
      within_ledgers: String(withinLedgers),
    });
    if (contracts?.length) {
      params.set('contracts', contracts.join(','));
    }
    return this.get(`/v1/expiring?${params.toString()}`);
  }

  /** GET /v1/contracts/{contractId}/export?format=... */
  async exportKeys(
    contractId: string,
    format: 'keys-json' | 'keys-xdr' | 'sorokeep' | 'sentinel' | 'soroprobe' = 'keys-json',
  ): Promise<string> {
    const resp = await fetch(
      `${this.baseUrl}/v1/contracts/${encodeURIComponent(contractId)}/export?format=${format}`,
    );
    if (!resp.ok) {
      throw new Error(`StateMap export failed: ${resp.status} ${resp.statusText}`);
    }
    return resp.text();
  }

  private async get<T>(path: string): Promise<T> {
    const resp = await fetch(`${this.baseUrl}${path}`, {
      headers: { Accept: 'application/json' },
    });
    if (!resp.ok) {
      throw new Error(`StateMap request failed: ${resp.status} ${resp.statusText} (${path})`);
    }
    return (await resp.json()) as T;
  }
}
