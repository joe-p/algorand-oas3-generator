package golang

import (
	"fmt"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

const clientHeader = `package %s

import (
	"context"
	"net/http"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/common"
%s)

const authHeader = "%s"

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
`

// clientFilename returns the name of the file that declares Client.
func clientFilename(compat apiCompat) string { return compat.pkg + ".go" }

func genClient(queries []query, compat apiCompat) (string, error) {
	var b strings.Builder

	extraImports := ""
	for _, q := range queries {
		if q.Type == "SimulateTransaction" {
			extraImports = "\t\"github.com/algorand/go-algorand-sdk/v2/client/v2/common/models\"\n"
		}
	}
	fmt.Fprintf(&b, clientHeader, compat.pkg, extraImports, compat.authHeader)

	for _, q := range queries {
		if q.skipped() {
			continue
		}
		var args []string
		init := []string{"c: c"}
		var requiredSetters []string
		for _, p := range q.PathParams {
			t, err := paramGoType(p, false)
			if err != nil {
				return "", err
			}
			name := spec.KebabToCamel(p.PropertyName)
			args = append(args, name+" "+t)
			init = append(init, name+": "+name)
		}
		for _, p := range q.BodyParams {
			t, err := paramGoType(p, true)
			if err != nil {
				return "", err
			}
			name := spec.KebabToCamel(p.PropertyName)
			args = append(args, name+" "+t)
			init = append(init, name+": "+name)
		}
		for _, p := range q.QueryParams {
			if !p.Required {
				continue
			}
			t, err := q.queryParamType(p, true)
			if err != nil {
				return "", err
			}
			name := q.queryParamName(p, true)
			args = append(args, name+" "+t)
			requiredSetters = append(requiredSetters, fmt.Sprintf(".%s(%s)", name, name))
		}
		expr := fmt.Sprintf("&%s{%s}", q.Type, strings.Join(init, ", "))
		if len(requiredSetters) > 0 {
			expr = "(" + expr + ")" + strings.Join(requiredSetters, "")
		}
		fmt.Fprintf(&b, "\nfunc (c *Client) %s(%s) *%s {\n\treturn %s\n}\n", q.Type, strings.Join(args, ", "), q.Type, expr)
	}

	// BlockRaw is hand-written in blockRaw.go and has no operation in the spec.
	if compat.pkg == "algod" {
		b.WriteString("\nfunc (c *Client) BlockRaw(round uint64) *BlockRaw {\n\treturn &BlockRaw{c: c, round: round}\n}\n")
	}
	return b.String(), nil
}
