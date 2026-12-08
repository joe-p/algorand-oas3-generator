package models

// AccountParticipation defines a model for AccountParticipation.
type AccountParticipation struct {
	// VoteKey root participation public key
	VoteKey []byte `json:"vote-key"`
}
