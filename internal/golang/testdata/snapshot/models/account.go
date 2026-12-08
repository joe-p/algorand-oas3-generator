package models

import "github.com/algorand/go-algorand-sdk/v2/types"

// Account account information.
// Definition:
// data/basics/userBalance.go : AccountData
type Account struct {
	// Address the account public key
	Address string `json:"address"`

	// Amount (algo) total number of MicroAlgos in the account
	Amount uint64 `json:"amount"`

	// Args byte arguments
	Args [][]byte `json:"args,omitempty"`

	// Assets assets held
	Assets []AssetHolding `json:"assets,omitempty"`

	// AuthAddr the address against which signing should be checked
	AuthAddr string `json:"auth-addr,omitempty"`

	// KeyValue a key-value store
	KeyValue []TealKeyValue `json:"key-value,omitempty"`

	// LastProposed last proposed round
	LastProposed uint64 `json:"last-proposed,omitempty"`

	// Participation participation keys
	Participation AccountParticipation `json:"participation,omitempty"`

	// Pending a pending transaction
	Pending types.SignedTxn `json:"pending,omitempty"`

	// Status delegation status
	Status string `json:"status,omitempty"`

	// TxnId a transaction id
	TxnId string `json:"txn-id"`
}
