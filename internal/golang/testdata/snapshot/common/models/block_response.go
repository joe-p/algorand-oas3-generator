package models

import "github.com/algorand/go-algorand-sdk/v2/types"

// BlockResponse encoded block object.
type BlockResponse struct {
	// Block block header data and optional payset of transactions.
	Block types.Block `json:"block"`

	// Cert cryptographic certificate proving agreement was reached on a block. Only
	// included when format is msgpack.
	Cert *map[string]interface{} `json:"cert,omitempty"`
}
