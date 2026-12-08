package models

// AssetHolding defines a model for AssetHolding.
type AssetHolding struct {
	// Amount number of units held
	Amount uint64 `json:"amount"`

	// AssetId asset ID of the holding
	AssetId uint64 `json:"asset-id"`
}
