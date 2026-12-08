package models

import "github.com/algorand/go-algorand-sdk/v2/types"

// PendingTransactionsResponse a potentially truncated list of transactions.
type PendingTransactionsResponse struct {
	// TopTransactions an array of signed transaction objects
	TopTransactions []types.SignedTxn `json:"top-transactions"`

	// TotalTransactions total number of transactions in the pool
	TotalTransactions uint64 `json:"total-transactions"`
}
