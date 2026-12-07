package ingester

import (
	"context"
	"fmt"

	"github.com/statemap/statemap/internal/store"
)

// WasmRef records that a contract references a WASM code entry.
type WasmRef struct {
	ContractID      string
	WasmHash        []byte
	FirstSeenLedger int64
}

// RecordWasmRef writes a contract→WASM reference to the store.
// The reference is discovered when the ingester sees the contract's
// instance entry (which carries the WASM hash) or a code entry upload.
func RecordWasmRef(ctx context.Context, s store.Store, ref *WasmRef) error {
	if ref.ContractID == "" || len(ref.WasmHash) == 0 {
		return nil
	}
	if err := s.UpsertWasmRef(ctx, ref.ContractID, ref.WasmHash, ref.FirstSeenLedger); err != nil {
		return fmt.Errorf("ingester: record wasm ref: %w", err)
	}
	return nil
}
