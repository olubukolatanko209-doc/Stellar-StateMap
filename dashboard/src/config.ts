/**
 * Shared dashboard configuration helpers.
 */

export interface DashboardConfig {
  apiBase: string;
}

/**
 * Resolves the API base URL: explicit parameter wins, then the
 * VITE_API_BASE build variable, then localhost.
 */
export function resolveApiBase(explicit?: string): string {
  if (explicit) {
    return trimSlash(explicit);
  }
  const env = (import.meta as unknown as { env?: Record<string, string> }).env;
  if (env?.VITE_API_BASE) {
    return trimSlash(env.VITE_API_BASE);
  }
  return 'http://localhost:8080';
}

/** Builds the entries URL for a contract. */
export function entriesUrl(apiBase: string, contractId: string): string {
  return `${trimSlash(apiBase)}/v1/contracts/${encodeURIComponent(contractId)}/entries`;
}

/** Builds the summary URL for a contract. */
export function summaryUrl(apiBase: string, contractId: string): string {
  return `${trimSlash(apiBase)}/v1/contracts/${encodeURIComponent(contractId)}/summary`;
}

/** Builds the expiring URL with a ledger window. */
export function expiringUrl(apiBase: string, withinLedgers: number, contracts?: string[]): string {
  const params = new URLSearchParams({ within_ledgers: String(withinLedgers) });
  if (contracts?.length) {
    params.set('contracts', contracts.join(','));
  }
  return `${trimSlash(apiBase)}/v1/expiring?${params.toString()}`;
}

function trimSlash(url: string): string {
  return url.replace(/\/+$/, '');
}
