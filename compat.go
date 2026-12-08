package main

// This file holds the names and exceptions that keep the generated code compatible with the
// SDK's existing, partly hand-written API. Each table matches a helper or property file of the
// Java generator (github.com/algorand/generator, go_templates and GoHelpers.java).

// apiCompat configures the generation of one API (algod or indexer).
type apiCompat struct {
	// pkg is the Go package of the client and query files.
	pkg string
	// authHeader is the header that carries the API token.
	authHeader string
	// querySkip lists query types that get neither a file nor a client method.
	querySkip []string
	// untypedSchemas lists component schemas whose references the SDK models as an untyped
	// value (*map[string]interface{} for an object) instead of a generated struct.
	untypedSchemas []string
	// modelSkip lists component schemas and responses that do not become models, and
	// operations (by capitalized query name) that do not become queries.
	modelSkip []string
	// ignoredEnums lists "Schema.property" names whose enum is ignored. An enum property never
	// gets a required JSON tag, so adding an enum to a required property would change its tag.
	ignoredEnums []string
	// privateModels lists responses used only by private operations that are generated
	// anyway, because the SDK has always included them.
	privateModels []string
	// namedOpaqueSchemas lists component schemas with x-algorand-format that keep their
	// references and become opaque (type, hint, and description only), instead of being
	// inlined. A response that references one returns the schema's name.
	namedOpaqueSchemas []string
	// dropGoTypedIntegerFormats removes the format of every integer with x-go-type, which the
	// legacy OAS 2.0 spec left without one. SDKs map format uint64 to a wider type than a plain
	// integer (BigInteger in Java).
	dropGoTypedIntegerFormats bool
	// keptIntegerFormats lists operation parameters, as "method path name", whose integer format
	// is kept by dropGoTypedIntegerFormats.
	keptIntegerFormats []string
	// droppedFormats lists JSON pointers, into the normalized OpenAPI 3 document, of integers
	// without x-go-type whose format the legacy spec left out.
	droppedFormats []string
}

var algodCompat = apiCompat{
	pkg:        "algod",
	authHeader: "X-Algo-API-Token",
	querySkip:  []string{"Metrics", "SwaggerJSON"},
	// CompileResponse.sourcemap was an untyped object before the spec described its structure.
	untypedSchemas: []string{"SourceMap"},
	ignoredEnums:   []string{"Account.status"},
	// The participation key models were excluded by the Java generator's default filter.
	modelSkip:     []string{"PostParticipationResponse", "ParticipationKey", "ParticipationKeysResponse"},
	privateModels: []string{"GetPeersResponse"},
	// The settings below reproduce the types of the legacy algod.oas2.json; they mirror
	// ALGOD_NAMED_OPAQUE_SCHEMAS and ALGOD_LEGACY_OVERRIDES in go-algorand's oas3to2.py.
	namedOpaqueSchemas:        []string{"LedgerStateDelta"},
	dropGoTypedIntegerFormats: true,
	keptIntegerFormats: []string{
		"get /v2/applications/{application-id}/boxes round",
		"post /v2/participation/generate/{address} first",
		"post /v2/participation/generate/{address} last",
	},
	droppedFormats: []string{
		"#/components/schemas/GenesisAllocation/properties/state/properties/onl",
		"#/components/schemas/LightBlockHeaderProof/properties/treedepth",
		"#/components/schemas/PendingTransactionResponse/properties/close-rewards",
		"#/components/responses/PendingTransactionsResponse/schema/properties/total-transactions",
	},
}

var indexerCompat = apiCompat{
	pkg:        "indexer",
	authHeader: "X-Indexer-API-Token",
	modelSkip:  []string{"PostParticipationResponse", "ParticipationKey", "ParticipationKeysResponse"},
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ignoredTag reports whether operations, schemas, and responses with this tag are left out of the
// SDK.
func ignoredTag(tag string) bool {
	return tag == "private" || tag == "experimental"
}

// queryTypeMapper maps an operation's query name to the SDK's query type name.
func queryTypeMapper(name string) string {
	switch name {
	case "SearchForAccounts":
		return "SearchAccounts"
	case "GetStatus":
		return "Status"
	case "GetBlock":
		return "Block"
	case "GetVersion":
		return "Versions"
	case "GetSupply":
		return "Supply"
	case "GetPendingTransactionsByAddress":
		return "PendingTransactionsByAddress"
	case "GetPendingTransactions":
		return "PendingTransactions"
	case "RawTransaction":
		return "SendRawTransaction"
	case "WaitForBlock":
		return "StatusAfterBlock"
	case "TransactionParams":
		return "SuggestedParams"
	case "MakeHealthCheck":
		return "HealthCheck"
	}
	return name
}

// returnTypeMapper maps a response model name to the SDK type a query returns. The SDK declares
// the mapped names in client/v2/common/models/shim.go.
func returnTypeMapper(name string) string {
	switch name {
	case "SupplyResponse":
		return "Supply"
	case "NodeStatusResponse":
		return "NodeStatus"
	case "PendingTransactionResponse":
		return "PendingTransactionInfo"
	case "HealthCheck":
		return "HealthCheckResponse"
	}
	return name
}

// queryParamTypeNameMapper maps a query parameter's Go name for a query type (after
// queryTypeMapper) to the SDK's name.
func queryParamTypeNameMapper(queryType, name string) string {
	switch queryType {
	case "SearchAccounts":
		switch name {
		case "Next":
			return "NextToken"
		case "ApplicationID":
			return "ApplicationId"
		case "AuthAddr":
			return "AuthAddress"
		}
	case "SearchForTransactions", "SearchForAssets", "LookupAccountTransactions",
		"LookupAssetBalances", "LookupAssetTransactions":
		switch name {
		case "Address":
			return "AddressString"
		case "ApplicationID":
			return "ApplicationId"
		case "Txid":
			return "TXID"
		case "Next":
			return "NextToken"
		}
	case "SearchForApplications":
		if name == "ApplicationID" {
			return "ApplicationId"
		}
	}
	return name
}

// modelParamNameMapper maps a model field's Go name to the SDK's name.
func modelParamNameMapper(name string) string {
	switch name {
	case "TxType":
		return "Type"
	case "Txn":
		return "Transaction"
	case "Build_number":
		return "BuildNumber"
	case "Commit_hash":
		return "CommitHash"
	case "Genesis_id":
		return "GenesisID"
	case "Genesis_hash_b64":
		return "GenesisHash"
	}
	return name
}

// isBoxNameSpecialCase reports whether a query parameter is a box name, which the SDK takes as
// raw bytes and sends base64 encoded with a "b64:" prefix.
func isBoxNameSpecialCase(queryType string, p TypeDef) bool {
	return (queryType == "GetApplicationBoxByName" || queryType == "LookupApplicationBoxByIDAndName") &&
		p.PropertyName == "name"
}

// queriesReturningSDKTypes lists the query types whose Do method uses the SDK's types package.
var queriesReturningSDKTypes = []string{
	"PendingTransactionsByAddress", "PendingTransactionInformationByAddress",
	"PendingTransactionInformation", "PendingTransactions", "Block", "SuggestedParams",
	"GetLedgerStateDelta", "GetLedgerStateDeltaForTransactionGroup",
}
