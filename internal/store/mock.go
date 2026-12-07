package store

import (
	"context"
	"sync"
	"time"
)

// MockStore is an in-memory Store implementation for use in unit tests.
// It is safe for concurrent use.
type MockStore struct {
	mu      sync.RWMutex
	entries map[string]*Entry   // keyed by hex(ledger_key_hash)
	events  map[string][]*EntryEvent
	cursor  map[string]*IngestCursor
	wasmRefs map[string]map[string]int64 // contractID → wasmHashB64 → firstSeen
}

// NewMockStore creates an empty MockStore.
func NewMockStore() *MockStore {
	return &MockStore{
		entries: make(map[string]*Entry),
		events:  make(map[string][]*EntryEvent),
		cursor:  make(map[string]*IngestCursor),
	}
}

func hashKey(h []byte) string { return string(h) }

func (m *MockStore) UpsertEntry(_ context.Context, e *Entry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[hashKey(e.LedgerKeyHash)] = e
	return nil
}

func (m *MockStore) UpsertEntries(ctx context.Context, entries []*Entry) error {
	for _, e := range entries {
		if err := m.UpsertEntry(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

func (m *MockStore) GetEntry(_ context.Context, ledgerKeyHash []byte) (*Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.entries[hashKey(ledgerKeyHash)]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (m *MockStore) ListEntries(_ context.Context, f EntryFilter) ([]*Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*Entry
	for _, e := range m.entries {
		if f.ContractID != "" && (e.ContractID == nil || *e.ContractID != f.ContractID) {
			continue
		}
		if f.Durability != nil && (e.Durability == nil || *e.Durability != *f.Durability) {
			continue
		}
		if f.State != nil && e.State != *f.State {
			continue
		}
		if f.ExpiringWithinLedgers != nil && (e.LiveUntilLedger == nil || *e.LiveUntilLedger > *f.ExpiringWithinLedgers) {
			continue
		}
		out = append(out, e)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out, nil
}

func (m *MockStore) GetContractSummary(_ context.Context, contractID string) (*ContractSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	sum := &ContractSummary{ContractID: contractID}
	for _, e := range m.entries {
		if e.ContractID == nil || *e.ContractID != contractID {
			continue
		}
		switch e.State {
		case EntryStateLive:
			sum.TotalLive++
			if e.Durability != nil {
				switch *e.Durability {
				case DurabilityPersistent:
					sum.PersistentLive++
				case DurabilityTemporary:
					sum.TemporaryLive++
				case DurabilityInstance:
					sum.InstanceLive++
				}
			}
		case EntryStateArchived:
			sum.TotalArchived++
		case EntryStateDeleted:
			sum.TotalDeleted++
		}
	}
	return sum, nil
}

func (m *MockStore) AppendEvent(_ context.Context, ev *EntryEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := hashKey(ev.LedgerKeyHash)
	m.events[k] = append(m.events[k], ev)
	return nil
}

func (m *MockStore) AppendEvents(ctx context.Context, events []*EntryEvent) error {
	for _, ev := range events {
		if err := m.AppendEvent(ctx, ev); err != nil {
			return err
		}
	}
	return nil
}

func (m *MockStore) ListEvents(_ context.Context, ledgerKeyHash []byte) ([]*EntryEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.events[hashKey(ledgerKeyHash)], nil
}

func (m *MockStore) GetCursor(_ context.Context, network string) (*IngestCursor, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.cursor[network]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (m *MockStore) SetCursor(_ context.Context, network string, lastIngestedLedger int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursor[network] = &IngestCursor{
		Network:            network,
		LastIngestedLedger: lastIngestedLedger,
		UpdatedAt:          time.Now().UTC(),
	}
	return nil
}

func (m *MockStore) Close() error               { return nil }
func (m *MockStore) Ping(_ context.Context) error { return nil }
func (m *MockStore) Migrate(_ context.Context) error { return nil }

// UpsertWasmRef records a contract→WASM reference (in-memory, for tests).
func (m *MockStore) UpsertWasmRef(_ context.Context, contractID string, wasmHash []byte, firstSeenLedger int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.wasmRefs == nil {
		m.wasmRefs = make(map[string]map[string]int64)
	}
	if m.wasmRefs[contractID] == nil {
		m.wasmRefs[contractID] = make(map[string]int64)
	}
	key := string(wasmHash)
	if _, exists := m.wasmRefs[contractID][key]; !exists {
		m.wasmRefs[contractID][key] = firstSeenLedger
	}
	return nil
}

// GetWasmRefs returns the WASM hashes referenced by a contract (mock).
func (m *MockStore) GetWasmRefs(_ context.Context, contractID string) ([]*WasmRefRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	refs := m.wasmRefs[contractID]
	out := make([]*WasmRefRecord, 0, len(refs))
	for hash, firstSeen := range refs {
		out = append(out, &WasmRefRecord{
			ContractID:      contractID,
			WasmHash:        []byte(hash),
			FirstSeenLedger: firstSeen,
		})
	}
	return out, nil
}

// GetEntryByHashPrefix finds an entry by hex hash prefix (mock).
func (m *MockStore) GetEntryByHashPrefix(_ context.Context, hashPrefix string) (*Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.entries {
		if hasHexPrefix(e.LedgerKeyHash, hashPrefix) {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
