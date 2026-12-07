package processor

import (
	"encoding/binary"
	"fmt"
)

// InstanceEntryFields holds the fields extracted from a contract instance
// ContractData entry. The instance entry is a persistent ContractData entry
// keyed by SCV_LEDGER_KEY_CONTRACT_INSTANCE; it stores the contract's
// executable (WASM hash) and storage.
type InstanceEntryFields struct {
	// IsInstance reports whether the key marks the contract instance entry.
	IsInstance bool
	// WasmHash is the executable's WASM hash, extracted from the entry
	// value (the ContractExecutable Wasm variant).
	WasmHash []byte
	// StoragePresent reports whether the instance has internal storage.
	StoragePresent bool
}

// ParseInstanceEntry extracts the WASM hash from a contract instance entry
// value. The value is a ContractDataEntry whose val is an SCContractInstance
// XDR struct:
//
//	SCContractInstance {
//	  executable: union { Wasm(Hash) | BuiltinEntrypoint(u32) },
//	  storage: option<map<ScVal, ScVal>>
//	}
//
// XDR layout after the LedgerKey prefix and instance key marker:
//	executable discriminant (4 bytes): 0 = Wasm, 1 = Builtin
//	Wasm hash (32 bytes) when discriminant = 0
//	storage option (4 bytes): 0 = none, has entries otherwise
func ParseInstanceEntry(valueXDR []byte) (*InstanceEntryFields, error) {
	if len(valueXDR) < 4 {
		return nil, fmt.Errorf("processor: instance entry value too short (%d bytes)", len(valueXDR))
	}

	fields := &InstanceEntryFields{IsInstance: true}

	execTag := binary.BigEndian.Uint32(valueXDR[0:4])
	switch execTag {
	case 0: // Wasm
		if len(valueXDR) < 36 {
			return nil, fmt.Errorf("processor: wasm instance entry too short for hash (%d bytes)", len(valueXDR))
		}
		fields.WasmHash = make([]byte, 32)
		copy(fields.WasmHash, valueXDR[4:36])

		// Storage option follows the hash (plus possible padding).
		if len(valueXDR) >= 40 {
			storageTag := binary.BigEndian.Uint32(valueXDR[36:40])
			fields.StoragePresent = storageTag != 0
		}
	case 1: // Builtin entrypoint
		fields.StoragePresent = len(valueXDR) > 8 && valueXDR[7] != 0
	default:
		return nil, fmt.Errorf("processor: unknown executable discriminant %d", execTag)
	}

	return fields, nil
}
