package golang

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// query wraps a QueryDef with the SDK names derived from it.
type query struct {
	spec.QueryDef
	compat apiCompat
	// Type is the SDK's query type name.
	Type string
}

func newQuery(q spec.QueryDef, compat apiCompat) query {
	return query{QueryDef: q, compat: compat, Type: queryTypeMapper(spec.Capitalize(q.Name))}
}

func (q query) skipped() bool { return spec.Contains(q.compat.querySkip, q.Type) }

func (q query) filename() string { return spec.Uncapitalize(q.Name) + ".go" }

// returnType is the Go type the generic Do method returns.
func (q query) returnType() string {
	if q.ReturnType == "String" {
		return "string"
	}
	return "models." + returnTypeMapper(q.ReturnType)
}

// paramGoType returns the Go type of a path, body, or query parameter. setter selects the type
// that the client method or setter takes rather than the one stored in the query.
func paramGoType(p spec.TypeDef, setter bool) (string, error) {
	switch {
	case p.AlgorandFormat == "RFC3339 String":
		return "string", nil
	case p.AlgorandFormat == "BlockHeader":
		return "types.Block", nil
	case setter && (p.AlgorandFormat == "base64" || p.Type == "binary" || p.Format == "binary"):
		return "[]byte", nil
	case p.Type == "string" && p.Format == "byte":
		return "[]byte", nil
	case p.Type == "binary":
		return "string", nil
	case p.Type == "integer":
		return "uint64", nil
	case p.Type == "string":
		return "string", nil
	case p.Type == "boolean":
		return "bool", nil
	case p.ArrayType == "string":
		return "[]string", nil
	case p.RefType != "":
		return "models." + p.RefType, nil
	}
	return "", fmt.Errorf("unhandled parameter type for %q: ref=%q type=%q arrayType=%q format=%q algorandFormat=%q",
		p.PropertyName, p.RefType, p.Type, p.ArrayType, p.Format, p.AlgorandFormat)
}

// queryParamType is the type a query parameter's setter takes.
func (q query) queryParamType(p spec.TypeDef, setter bool) (string, error) {
	if isBoxNameSpecialCase(q.Type, p) {
		return "[]byte", nil
	}
	return paramGoType(p, setter)
}

// queryParamName is the Go name of a query parameter's field (setter false) or of its setter
// method and client argument (setter true). A required parameter's setter is unexported, because
// the client method that creates the query takes the value.
func (q query) queryParamName(p spec.TypeDef, setter bool) string {
	name := spec.KebabToUpperCamel(p.PropertyName)
	if p.Required && setter {
		name = spec.KebabToCamel(p.PropertyName)
	}
	return queryParamTypeNameMapper(q.Type, strings.ReplaceAll(name, "Id", "ID"))
}

var pathParamRE = regexp.MustCompile(`\{.*}`)

func (q query) hasPathParams() bool { return pathParamRE.MatchString(q.Path) }

// pathExpr returns the Go expression for the request path.
func (q query) pathExpr() string {
	if !q.hasPathParams() {
		return fmt.Sprintf("%q", q.Path)
	}
	var format strings.Builder
	var args []string
	for _, part := range strings.Split(q.Path, "/") {
		if part == "" {
			continue
		}
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			format.WriteString("/%s")
			args = append(args, "s."+spec.KebabToCamel(part[1:len(part)-1]))
		} else {
			format.WriteString("/" + part)
		}
	}
	return fmt.Sprintf("fmt.Sprintf(%q, common.EscapeParams(%s)...)", format.String(), strings.Join(args, ", "))
}

func genQuery(q query) (string, error) {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	hasParams := len(q.QueryParams) > 0
	returnType := q.returnType()

	// Imports.
	std := []string{"context"}
	for _, p := range q.QueryParams {
		if p.AlgorandFormat == "base64" || isBoxNameSpecialCase(q.Type, p) {
			std = append(std, "encoding/base64")
			break
		}
	}
	if q.hasPathParams() {
		std = append(std, "fmt")
	}
	if q.Type == "SendRawTransaction" {
		std = append(std, "strings")
	}
	for _, p := range q.QueryParams {
		if p.AlgorandFormat == "RFC3339 String" {
			std = append(std, "time")
			break
		}
	}
	sdk := []string{"github.com/algorand/go-algorand-sdk/v2/client/v2/common"}
	if strings.Contains(returnType, "model") && q.Type != "GetLedgerStateDelta" && q.Type != "GetLedgerStateDeltaForTransactionGroup" {
		sdk = append(sdk, "github.com/algorand/go-algorand-sdk/v2/client/v2/common/models")
	}
	if spec.Contains(queriesReturningSDKTypes, q.Type) {
		sdk = append(sdk, "github.com/algorand/go-algorand-sdk/v2/types")
	}
	for _, p := range q.BodyParams {
		t, err := paramGoType(p, true)
		if err != nil {
			return "", err
		}
		if strings.HasPrefix(t, "models.") {
			sdk = append(sdk, "github.com/algorand/go-algorand-sdk/v2/encoding/msgpack")
		}
	}
	w("package %s\n\nimport (\n", q.compat.pkg)
	for _, imp := range std {
		w("\t%q\n", imp)
	}
	w("\n")
	for _, imp := range sdk {
		w("\t%q\n", imp)
	}
	w(")\n")

	// Query parameters struct.
	paramsType := q.Type + "Params"
	if hasParams {
		w("\n// %s contains all of the query parameters for url serialization.\n", paramsType)
		w("type %s struct {\n", paramsType)
		for _, p := range q.QueryParams {
			name := q.queryParamName(p, false)
			w("\n\t// %s\n", spec.FormatDoc(name+" "+spec.Uncapitalize(p.Doc), "\t// "))
			switch {
			case p.ArrayType == "string":
				w("\t%s []string `url:\"%s,omitempty,comma\"`\n", name, p.PropertyName)
			case name == "CurrencyGreaterThan":
				w("\t%s *uint64 `url:\"%s,omitempty\"`\n", name, p.PropertyName)
			default:
				t, err := paramGoType(p, false)
				if err != nil {
					return "", err
				}
				w("\t%s %s `url:\"%s,omitempty\"`\n", name, t, p.PropertyName)
			}
		}
		w("}\n")
	}

	// Query struct.
	w("\n// %s\n", spec.FormatDoc(q.Type+" "+spec.Uncapitalize(q.Description), "// "))
	w("type %s struct {\n\tc *Client\n", q.Type)
	for i, group := range [][]spec.TypeDef{q.PathParams, q.BodyParams} {
		if len(group) > 0 {
			w("\n")
		}
		for _, p := range group {
			// Body parameters store the type the client method takes.
			t, err := paramGoType(p, i == 1)
			if err != nil {
				return "", err
			}
			w("\t%s %s\n", spec.KebabToCamel(p.PropertyName), t)
		}
	}
	if hasParams {
		w("\n\tp %s\n", paramsType)
	}
	w("}\n")

	// Setters. Format has none because Do sets it when the SDK decodes msgpack.
	for _, p := range q.QueryParams {
		field := q.queryParamName(p, false)
		name := q.queryParamName(p, true)
		if name == "Format" {
			continue
		}
		doc := spec.FormatDoc(name+" "+spec.Uncapitalize(p.Doc), "// ")
		if p.AlgorandFormat == "RFC3339 String" {
			t, err := paramGoType(p, false)
			if err != nil {
				return "", err
			}
			w("\n// %s\n", spec.FormatDoc(name+"String "+spec.Uncapitalize(p.Doc), "// "))
			w("func (s *%s) %sString(%s %s) *%s {\n\ts.p.%s = %s\n\n\treturn s\n}\n", q.Type, name, name, t, q.Type, field, name)
			w("\n// %s\n", doc)
			w("func (s *%s) %s(%s time.Time) *%s {\n\t%sStr := %s.Format(time.RFC3339)\n\n\treturn s.%sString(%sStr)\n}\n",
				q.Type, name, name, q.Type, name, name, name, name)
			continue
		}
		t, err := q.queryParamType(p, true)
		if err != nil {
			return "", err
		}
		var body string
		switch {
		case isBoxNameSpecialCase(q.Type, p):
			body = fmt.Sprintf("s.p.%s = \"b64:\" + base64.StdEncoding.EncodeToString(%s)", field, name)
		case p.AlgorandFormat == "base64":
			body = fmt.Sprintf("s.p.%s = base64.StdEncoding.EncodeToString(%s)", field, name)
		case p.Type == "integer" || p.Type == "string" || p.Type == "boolean" || p.ArrayType != "":
			if field == "CurrencyGreaterThan" {
				body = fmt.Sprintf("s.p.%s = &%s", field, name)
			} else {
				body = fmt.Sprintf("s.p.%s = %s", field, name)
			}
		default:
			return "", fmt.Errorf("query %s: unhandled setter type for %q: type=%q arrayType=%q", q.Type, p.PropertyName, p.Type, p.ArrayType)
		}
		w("\n// %s\n", doc)
		w("func (s *%s) %s(%s %s) *%s {\n\t%s\n\n\treturn s\n}\n", q.Type, name, name, t, q.Type, body)
	}

	queryArg := "nil"
	if hasParams {
		queryArg = "s.p"
	}
	w("\n// Do performs the HTTP request\n")
	w("%s", doMethod(q, returnType, queryArg))
	return b.String(), nil
}

// doMethod returns the query's Do method. Several queries have hand-written Do methods because
// their return values differ from the response model.
func doMethod(q query, returnType, queryArg string) string {
	path := q.pathExpr()
	switch {
	case q.Type == "PendingTransactionsByAddress":
		return `func (s *PendingTransactionsByAddress) Do(ctx context.Context, headers ...*common.Header) (total uint64, topTransactions []types.SignedTxn, err error) {
	s.p.Format = "msgpack"
	response := models.PendingTransactionsResponse{}
	err = s.c.getMsgpack(ctx, &response, fmt.Sprintf("/v2/accounts/%s/transactions/pending", s.address), s.p, headers)
	total = response.TotalTransactions
	topTransactions = response.TopTransactions
	return
}
`
	case q.Type == "PendingTransactionInformation":
		return `func (s *PendingTransactionInformation) Do(ctx context.Context, headers ...*common.Header) (response models.PendingTransactionInfoResponse, stxn types.SignedTxn, err error) {
	s.p.Format = "msgpack"
	err = s.c.getMsgpack(ctx, &response, fmt.Sprintf("/v2/transactions/pending/%s", s.txid), s.p, headers)
	stxn = response.Transaction
	return
}
`
	case q.Type == "PendingTransactions":
		return `func (s *PendingTransactions) Do(ctx context.Context, headers ...*common.Header) (total uint64, topTransactions []types.SignedTxn, err error) {
	s.p.Format = "msgpack"
	response := models.PendingTransactionsResponse{}
	err = s.c.getMsgpack(ctx, &response, "/v2/transactions/pending", s.p, headers)
	total = response.TotalTransactions
	topTransactions = response.TopTransactions
	return
}
`
	case q.Type == "LookupAccountByID":
		return `func (s *LookupAccountByID) Do(ctx context.Context, headers ...*common.Header) (validRound uint64, result models.Account, err error) {
	response := models.AccountResponse{}
	err = s.c.get(ctx, &response, fmt.Sprintf("/v2/accounts/%s", s.accountId), s.p, headers)
	validRound = response.CurrentRound
	result = response.Account
	return
}
`
	case q.Type == "LookupAssetByID":
		return `func (s *LookupAssetByID) Do(ctx context.Context, headers ...*common.Header) (validRound uint64, result models.Asset, err error) {
	response := models.AssetResponse{}
	err = s.c.get(ctx, &response, fmt.Sprintf("/v2/assets/%d", s.assetId), s.p, headers)
	validRound = response.CurrentRound
	result = response.Asset
	return
}
`
	case q.compat.pkg == "algod" && q.Type == "Block":
		return `func (s *Block) Do(ctx context.Context, headers ...*common.Header) (result types.Block, err error) {
	var response models.BlockResponse

	s.p.Format = "msgpack"
	err = s.c.getMsgpack(ctx, &response, fmt.Sprintf("/v2/blocks/%d", s.round), s.p, headers)
	if err != nil {
		return
	}

	result = response.Block
	return
}
`
	case q.compat.pkg == "algod" && q.Type == "HealthCheck":
		return `func (s *HealthCheck) Do(ctx context.Context, headers ...*common.Header) error {
	return s.c.get(ctx, nil, "/health", nil, headers)
}
`
	case q.Type == "SendRawTransaction":
		return `func (s *SendRawTransaction) Do(ctx context.Context, headers ...*common.Header) (txid string, err error) {
	var response models.PostTransactionsResponse
	// Set default Content-Type, if the user didn't specify it.
	addContentType := true
	for _, header := range headers {
		if strings.ToLower(header.Key) == "content-type" {
			addContentType = false
			break
		}
	}
	if addContentType {
		headers = append(headers, &common.Header{Key: "Content-Type", Value: "application/x-binary"})
	}
	err = s.c.post(ctx, &response, "/v2/transactions", nil, headers, s.rawtxn)
	txid = response.Txid
	return
}
`
	case q.Type == "SuggestedParams":
		return `func (s *SuggestedParams) Do(ctx context.Context, headers ...*common.Header) (params types.SuggestedParams, err error) {
	var response models.TransactionParametersResponse
	err = s.c.get(ctx, &response, "/v2/transactions/params", nil, headers)
	params = types.SuggestedParams{
		Fee:              types.MicroAlgos(response.Fee),
		GenesisID:        response.GenesisId,
		GenesisHash:      response.GenesisHash,
		FirstRoundValid:  types.Round(response.LastRound),
		LastRoundValid:   types.Round(response.LastRound + 1000),
		ConsensusVersion: response.ConsensusVersion,
		MinFee:           response.MinFee,
	}
	return
}
`
	case q.Type == "TealCompile":
		return `func (s *TealCompile) Do(ctx context.Context, headers ...*common.Header) (response models.CompileResponse, err error) {
	err = s.c.post(ctx, &response, "/v2/teal/compile", s.p, headers, s.source)
	return
}
`
	case q.Type == "TealDryrun":
		return `func (s *TealDryrun) Do(ctx context.Context, headers ...*common.Header) (response models.DryrunResponse, err error) {
	err = s.c.post(ctx, &response, "/v2/teal/dryrun", nil, headers, msgpack.Encode(&s.request))
	return
}
`
	case q.Type == "TealDisassemble":
		return `func (s *TealDisassemble) Do(ctx context.Context, headers ...*common.Header) (response models.DisassembleResponse, err error) {
	err = s.c.post(ctx, &response, "/v2/teal/disassemble", nil, headers, s.source)
	return
}
`
	case q.Type == "UnsetSyncRound":
		return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response %s, err error) {
	err = s.c.delete(ctx, &response, %s, nil, headers)
	return
}
`, q.Type, returnType, path)
	case q.Type == "SetSyncRound" || q.Type == "SetBlockTimeStampOffset":
		return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response %s, err error) {
	err = s.c.post(ctx, &response, %s, nil, headers, nil)
	return
}
`, q.Type, returnType, path)
	case q.Type == "SimulateTransaction":
		return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response %s, err error) {
	err = s.c.post(ctx, &response, %s, s.p, headers, msgpack.Encode(&s.request))
	return
}
`, q.Type, returnType, path)
	case q.Type == "GetTransactionGroupLedgerStateDeltasForRound" || q.Type == "GetBlockHeader":
		return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response %s, err error) {
	s.p.Format = "msgpack"
	err = s.c.getMsgpack(ctx, &response, %s, s.p, headers)
	return
}
`, q.Type, returnType, path)
	case q.Type == "GetLedgerStateDeltaForTransactionGroup" || q.Type == "GetLedgerStateDelta":
		return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response types.LedgerStateDelta, err error) {
	s.p.Format = "msgpack"
	err = s.c.getMsgpack(ctx, &response, %s, s.p, headers)
	return
}
`, q.Type, path)
	}
	return fmt.Sprintf(`func (s *%s) Do(ctx context.Context, headers ...*common.Header) (response %s, err error) {
	err = s.c.get(ctx, &response, %s, %s, headers)
	return
}
`, q.Type, returnType, path, queryArg)
}
