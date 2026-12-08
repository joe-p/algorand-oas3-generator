package algod

import (
	"context"
	"net/http"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/common"
)

const authHeader = "X-Algo-API-Token"

type Client common.Client

// delete performs a DELETE request to the specific path against the server, assumes JSON response
func (c *Client) delete(ctx context.Context, response interface{}, path string, body interface{}, headers []*common.Header) error {
	return (*common.Client)(c).Delete(ctx, response, path, body, headers)
}

// get performs a GET request to the specific path against the server, assumes JSON response
func (c *Client) get(ctx context.Context, response interface{}, path string, body interface{}, headers []*common.Header) error {
	return (*common.Client)(c).Get(ctx, response, path, body, headers)
}

// getMsgpack performs a GET request to the specific path against the server, assumes msgpack response
func (c *Client) getMsgpack(ctx context.Context, response interface{}, path string, body interface{}, headers []*common.Header) error {
	return (*common.Client)(c).GetRawMsgpack(ctx, response, path, body, headers)
}

// getRaw performs a GET request to the specific path against the server, returning the raw response bytes
func (c *Client) getRaw(ctx context.Context, path string, body interface{}, headers []*common.Header) ([]byte, error) {
	return (*common.Client)(c).GetRaw(ctx, path, body, headers)
}

// post sends a POST request to the given path with the given request object.
// No query parameters will be sent if request is nil.
// response must be a pointer to an object as post writes the response there.
func (c *Client) post(ctx context.Context, response interface{}, path string, params interface{}, headers []*common.Header, body interface{}) error {
	return (*common.Client)(c).Post(ctx, response, path, params, headers, body)
}

// MakeClient is the factory for constructing a ClientV2 for a given endpoint.
func MakeClient(address string, apiToken string) (c *Client, err error) {
	commonClient, err := common.MakeClient(address, authHeader, apiToken)
	c = (*Client)(commonClient)
	return
}

// MakeClientWithHeaders is the factory for constructing a ClientV2 for a
// given endpoint with custom headers.
func MakeClientWithHeaders(address string, apiToken string, headers []*common.Header) (c *Client, err error) {
	commonClientWithHeaders, err := common.MakeClientWithHeaders(address, authHeader, apiToken, headers)
	c = (*Client)(commonClientWithHeaders)
	return
}

// MakeClientWithTransport is the factory for constructing a Client for a given endpoint with a
// custom HTTP Transport as well as optional additional user defined headers.
func MakeClientWithTransport(address string, apiToken string, headers []*common.Header, transport http.RoundTripper) (c *Client, err error) {
	commonClientWithTransport, err := common.MakeClientWithTransport(address, authHeader, apiToken, headers, transport)
	c = (*Client)(commonClientWithTransport)
	return
}

func (c *Client) AccountInformation(address string) *AccountInformation {
	return &AccountInformation{c: c, address: address}
}

func (c *Client) AccountAssetInformation(address string, assetId uint64, round uint64) *AccountAssetInformation {
	return (&AccountAssetInformation{c: c, address: address, assetId: assetId}).round(round)
}

func (c *Client) GetPendingTransactionsPage() *GetPendingTransactionsPage {
	return &GetPendingTransactionsPage{c: c}
}

func (c *Client) SendRawTransaction(rawtxn []byte) *SendRawTransaction {
	return &SendRawTransaction{c: c, rawtxn: rawtxn}
}

func (c *Client) BlockRaw(round uint64) *BlockRaw {
	return &BlockRaw{c: c, round: round}
}
