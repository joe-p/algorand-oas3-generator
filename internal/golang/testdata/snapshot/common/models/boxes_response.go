package models

// BoxesResponse boxes of an application
type BoxesResponse struct {
	// ApplicationId (appidx) application index.
	ApplicationId uint64 `json:"application-id"`

	// Boxes
	Boxes []BoxDescriptor `json:"boxes"`

	// NextToken used for pagination, when making another request provide this token
	// with the next parameter. The next token is the box name to use as the pagination
	// cursor, encoded in the goal app call arg form.
	NextToken string `json:"next-token,omitempty"`

	// Round the round for which this information is relevant.
	Round uint64 `json:"round,omitempty"`
}
