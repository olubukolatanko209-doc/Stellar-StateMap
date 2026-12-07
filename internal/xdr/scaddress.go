package xdr

import (
	"encoding/binary"
	"fmt"
)

// ScAddressType distinguishes Stellar account addresses from contract
// addresses in the XDR ScAddress union.
type ScAddressType int

const (
	// ScAddressTypeAccount is a Stellar account (ed25519 public key).
	ScAddressTypeAccount ScAddressType = 0
	// ScAddressTypeContract is a Soroban contract ID.
	ScAddressTypeContract ScAddressType = 1
)

// ParseScAddress reads an ScAddress from raw XDR bytes at offset 0 and
// returns its type and the 32-byte address payload, plus the bytes consumed.
//
// XDR layout of ScAddress:
//	discriminant (4 bytes): 0 = SC_ADDRESS_TYPE_ACCOUNT, 1 = SC_ADDRESS_TYPE_CONTRACT
//	account: 4 + 32 (uint256)
//	contract: 4 + 32 (Hash)
func ParseScAddress(raw []byte) (ScAddressType, []byte, int, error) {
	if len(raw) < 36 {
		return 0, nil, 0, fmt.Errorf("xdr: ScAddress too short (%d bytes)", len(raw))
	}

	disc := binary.BigEndian.Uint32(raw[0:4])
	var addrType ScAddressType
	switch disc {
	case 0:
		addrType = ScAddressTypeAccount
	case 1:
		addrType = ScAddressTypeContract
	default:
		return 0, nil, 0, fmt.Errorf("xdr: unknown ScAddress discriminant %d", disc)
	}

	payload := make([]byte, 32)
	copy(payload, raw[4:36])
	return addrType, payload, 36, nil
}

// IsContractAddress reports whether the raw XDR ScAddress is a contract.
func IsContractAddress(raw []byte) (bool, error) {
	t, _, _, err := ParseScAddress(raw)
	if err != nil {
		return false, err
	}
	return t == ScAddressTypeContract, nil
}

// ContractIDFromScAddress extracts the 32-byte contract ID from an
// ScAddress XDR blob.
func ContractIDFromScAddress(raw []byte) ([32]byte, error) {
	t, payload, _, err := ParseScAddress(raw)
	if err != nil {
		return [32]byte{}, err
	}
	if t != ScAddressTypeContract {
		return [32]byte{}, fmt.Errorf("xdr: ScAddress is an account, not a contract")
	}
	var id [32]byte
	copy(id[:], payload)
	return id, nil
}
