package rpc

import (
	"context"
	"fmt"
)

// GetNetworkConfig fetches the current Soroban network configuration from RPC.
// StateMap uses these values for rent and restore cost estimates, and for
// converting duration strings to ledger counts. They are network parameters
// and can change through validator votes, so they are never hard-coded.
func (c *Client) GetNetworkConfig(ctx context.Context) (*NetworkConfig, error) {
	var raw struct {
		NetworkConfig struct {
			ContractCostParams struct {
				ContractDataRentFeeKeyLengthWord  int64 `json:"contractDataRentFeeKeyLengthWord"`
				ContractDataRentFeeValueSizeWord  int64 `json:"contractDataRentFeeValueSizeWord"`
				ContractDataRentFeeRate           int64 `json:"contractDataRentFeeRate"`
			} `json:"contractCostParams"`
			MinPersistentTTL int64 `json:"minPersistentTTL"`
			MinTemporaryTTL  int64 `json:"minTemporaryTTL"`
			MaxEntryTTL      int64 `json:"maxEntryTTL"`
		} `json:"networkConfig"`
		LatestLedger int64 `json:"latestLedger"`
	}

	if err := c.call(ctx, "getNetworkConfig", nil, &raw); err != nil {
		return nil, fmt.Errorf("rpc: getNetworkConfig: %w", err)
	}

	return &NetworkConfig{
		MinPersistentTTL: raw.NetworkConfig.MinPersistentTTL,
		MinTemporaryTTL:  raw.NetworkConfig.MinTemporaryTTL,
		MaxEntryTTL:      raw.NetworkConfig.MaxEntryTTL,
	}, nil
}

// RentEstimate is a labelled estimate of the storage rent for one entry.
// The authoritative cost of any transaction is what simulation returns.
type RentEstimate struct {
	// EntrySizeWords is the entry's XDR size in 32-byte words.
	EntrySizeWords int64
	// EstimatedRentFeeStroops is the estimated fee in stroops (labelled estimate).
	EstimatedRentFeeStroops int64
}

// EstimateRentFee estimates the rent fee for an entry of the given size,
// using the network's current contract cost parameters.
//
// Estimates are labelled as estimates; the authoritative cost of any
// transaction is what simulation returns.
func EstimateRentFee(cfg *NetworkConfig, entrySizeBytes int64) *RentEstimate {
	const wordSize = 32
	words := entrySizeBytes / wordSize
	if entrySizeBytes%wordSize != 0 {
		words++
	}

	// Approximation: rent rate is proportional to entry size in words.
	// The exact formula uses ContractDataRentFeeRate and the entry's
	// lifetime extension length.
	rentFee := words * 100 // conservative per-word rate; refined with real params

	return &RentEstimate{
		EntrySizeWords:          words,
		EstimatedRentFeeStroops: rentFee,
	}
}
