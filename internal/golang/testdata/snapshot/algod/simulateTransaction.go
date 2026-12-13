package algod

import (
	"context"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/common"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/common/models"
	"github.com/algorand/go-algorand-sdk/v2/encoding/msgpack"
)

// SimulateTransactionParams contains all of the query parameters for url serialization.
type SimulateTransactionParams struct {

	// Format configures whether the response object is JSON or MessagePack encoded. If
	// not provided, defaults to JSON.
	Format string `url:"format,omitempty"`
}

// SimulateTransaction simulates a raw transaction or transaction group as it would
// be evaluated on the network. The simulation will use blockchain state from the
// latest committed round. JSON encoding is lossy for non-UTF-8 bytes in asset
// parameters (apar.{an,un,au}, including inside inner-txns) in both request bodies
// and responses; logs, state deltas, execution traces, and initial states in the
// response are base64-encoded and lossless. Use application/msgpack and
// format=msgpack for fully lossless encoding.
type SimulateTransaction struct {
	c *Client

	request models.SimulateRequest

	p SimulateTransactionParams
}

// Do performs the HTTP request
func (s *SimulateTransaction) Do(ctx context.Context, headers ...*common.Header) (response models.SimulateResponse, err error) {
	err = s.c.post(ctx, &response, "/v2/transactions/simulate", s.p, headers, msgpack.Encode(&s.request))
	return
}
