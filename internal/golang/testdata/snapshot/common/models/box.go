package models

// Box box name and its content.
type Box struct {
	// Name the box name, base64 encoded
	Name []byte `json:"name"`

	// Round the round for which this information is relevant
	Round uint64 `json:"round"`

	// Value the box value, base64 encoded.
	Value []byte `json:"value"`
}
