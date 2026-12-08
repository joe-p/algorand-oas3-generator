package algod

import (
	"context"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/common"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/common/models"
)

// GetPendingTransactionsPageParams contains all of the query parameters for url serialization.
type GetPendingTransactionsPageParams struct {

	// Max truncated number of transactions to display.
	Max uint64 `url:"max,omitempty"`
}

// GetPendingTransactionsPage get a page of pending transactions.
type GetPendingTransactionsPage struct {
	c *Client

	p GetPendingTransactionsPageParams
}

// Max truncated number of transactions to display.
func (s *GetPendingTransactionsPage) Max(Max uint64) *GetPendingTransactionsPage {
	s.p.Max = Max

	return s
}

// Do performs the HTTP request
func (s *GetPendingTransactionsPage) Do(ctx context.Context, headers ...*common.Header) (response models.PendingTransactionsResponse, err error) {
	err = s.c.get(ctx, &response, "/v2/pending", s.p, headers)
	return
}
