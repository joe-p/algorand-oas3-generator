package models

// LedgerStateDeltaForTransactionGroup contains a ledger delta for a single
// transaction group
type LedgerStateDeltaForTransactionGroup struct {
	// Delta ledger StateDelta object describing the state changes for a round or
	// transaction group.
	Delta *map[string]interface{} `json:"Delta"`

	// Ids
	Ids []string `json:"Ids"`
}
