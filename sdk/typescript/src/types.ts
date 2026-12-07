/**
 * Entry types mirror the StateMap API v1 response shapes.
 */

export type Durability = 'persistent' | 'temporary' | 'instance';

export type EntryState = 'live' | 'archived' | 'deleted';

export type EntryType = 'contract_data' | 'contract_code';

export type EventType =
  | 'created'
  | 'updated'
  | 'ttl_extended'
  | 'evicted'
  | 'restored'
  | 'deleted';

export interface ContractEntry {
  /** Base64-encoded 32-byte SHA-256 hash of the XDR LedgerKey. */
  ledger_key_hash: string;
  /** Stellar contract address (C... encoding), null for code entries. */
  contract_id: string | null;
  entry_type: EntryType;
  durability: Durability | null;
  /** Base64-encoded XDR LedgerKey. */
  key_xdr: string;
  key_decoded: Record<string, unknown> | null;
  wasm_hash: string | null;
  live_until_ledger: number | null;
  last_modified_ledger: number;
  state: EntryState;
  created_ledger: number | null;
  updated_at: string;
}

export interface EntriesResponse {
  contract_id: string;
  latest_ingested_ledger: number;
  entries: ContractEntry[];
  count: number;
}

export interface ContractSummary {
  contract_id: string;
  total_live: number;
  total_archived: number;
  total_deleted: number;
  persistent_live: number;
  temporary_live: number;
  instance_live: number;
  soonest_expiry_ledger: number | null;
  code_entry_state: EntryState | null;
}

export interface EntryEvent {
  id: number;
  ledger_key_hash: string;
  ledger_seq: number;
  tx_hash: string | null;
  event: EventType;
  old_live_until: number | null;
  new_live_until: number | null;
}

export interface HealthResponse {
  status: string;
  latest_ingested_ledger: number;
  network_latest_ledger?: number;
  lag_ledgers?: number;
  updated_at: string;
}

export interface ExpiringEntry extends ContractEntry {
  ledgers_left: number;
}

export interface ListEntriesOptions {
  durability?: Durability;
  state?: EntryState;
  expiringWithinLedgers?: number;
  sort?: 'live_until_asc';
  limit?: number;
  cursor?: string;
}
