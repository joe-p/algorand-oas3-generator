package spec

// This file holds the spec settings that keep the generated code of every SDK compatible with
// the SDKs' existing API, which was generated from the legacy OAS 2.0 specs.

// Compat configures the loading of one API (algod or indexer).
type Compat struct {
	// Name is the API's name, "algod" or "indexer".
	Name string
	// AuthHeader is the header that carries the API token.
	AuthHeader string
	// untypedSchemas lists component schemas whose references the SDK models as an untyped
	// value (*map[string]interface{} for an object) instead of a generated struct.
	untypedSchemas []string
	// modelSkip lists component schemas and responses that do not become models, and
	// operations (by capitalized query name) that do not become queries.
	modelSkip []string
	// inlinedEnumSchemas lists enum component schemas whose references are inlined, without
	// the schema's own description, x-enum-descriptions, and x-enum-varnames, because the legacy
	// spec declared those enums inline.
	inlinedEnumSchemas []string
	// sharedParameters lists operation parameters, as "method path name", that are replaced by
	// a reference to the component parameter with the same name, because the legacy spec used
	// the shared parameter there.
	sharedParameters []string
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
	// droppedAddressHints lists JSON pointers, into the normalized OpenAPI 3 document, of strings
	// whose x-algorand-format Address hint the legacy spec did not have. The SDKs map the hint to
	// an address type, which would change their field types.
	droppedAddressHints []string
	// addedDigestHints lists operation parameters, as "method path name", that take a transaction
	// ID but whose spec has no x-algorand-format Digest hint for it.
	addedDigestHints []string
	// addedByteFormats lists JSON pointers, into the normalized OpenAPI 3 document, of strings
	// that the API encodes as base64 bytes but whose spec has no format: byte.
	addedByteFormats []string
	// keepEncodedSchemas keeps component schemas with x-algorand-format, such as Block and
	// SignedTransaction, as ordinary schemas with their properties instead of inlining their
	// references as opaque hints. Only LoadDocument honors it; Load's parser maps the hints to
	// hand-written SDK types.
	keepEncodedSchemas bool
}

// AlgodCompat configures algod.
var AlgodCompat = Compat{
	Name:       "algod",
	AuthHeader: "X-Algo-API-Token",
	// CompileResponse.sourcemap was an untyped object before the spec described its structure.
	untypedSchemas: []string{"SourceMap"},
	ignoredEnums:   []string{"Account.status"},
	// The participation key models were excluded by the Java generator's default filter.
	modelSkip:     []string{"PostParticipationResponse", "ParticipationKey", "ParticipationKeysResponse"},
	privateModels: []string{"GetPeersResponse"},
	// The settings below reproduce the types of the legacy algod.oas2.json; they mirror
	// algodOAS2Options in go-algorand's daemon/algod/api/specgen/oas2.go.
	namedOpaqueSchemas: []string{"LedgerStateDelta"},
	// These mirror inlinedEnumSchemas.
	inlinedEnumSchemas: []string{
		"AccountApplicationsInclude", "AccountInformationExclude", "AccountStatus", "BoxesInclude",
		"JsonResponseFormat", "PeerStatusConnectionType", "PeerStatusNetworkType", "ProofHashType",
		"ResponseFormat", "SigType", "TransactionType",
	},
	// The endpoints whose msgpack response does not have the documented schema document only
	// JSON for their format parameter; the legacy spec offered both through the shared one.
	sharedParameters: []string{
		"get /v2/accounts/{address} format",
		"get /v2/accounts/{address}/applications/{application-id} format",
		"get /v2/accounts/{address}/assets/{asset-id} format",
		"get /v2/blocks/{round}/transactions/{txid}/proof format",
	},
	dropGoTypedIntegerFormats: true,
	keptIntegerFormats: []string{
		"get /v2/applications/{application-id}/boxes round",
		"post /v2/participation/generate/{address} first",
		"post /v2/participation/generate/{address} last",
	},
	droppedFormats: []string{
		"#/components/schemas/GenesisAccountData/properties/onl",
		"#/components/schemas/LightBlockHeaderProof/properties/treedepth",
		"#/components/schemas/PendingTransactionResponse/properties/close-rewards",
		"#/components/responses/PendingTransactionsResponse/schema/properties/total-transactions",
	},
	// These mirror the x-algorand-format removals in specgen/oas2.go.
	droppedAddressHints: []string{
		"#/components/parameters/address",
		"#/components/schemas/Account/properties/address",
		"#/components/schemas/AccountStateDelta/properties/address",
		"#/components/schemas/AssetParams/properties/clawback",
		"#/components/schemas/AssetParams/properties/creator",
		"#/components/schemas/AssetParams/properties/freeze",
		"#/components/schemas/AssetParams/properties/manager",
		"#/components/schemas/AssetParams/properties/reserve",
		"#/components/schemas/GenesisAllocation/properties/addr",
	},
}

// IndexerCompat configures indexer.
var IndexerCompat = Compat{
	Name:       "indexer",
	AuthHeader: "X-Indexer-API-Token",
	modelSkip:  []string{"PostParticipationResponse", "ParticipationKey", "ParticipationKeysResponse"},
}

// AlgodNoLegacy configures algod for an SDK with no legacy API to keep (Rust): the spec is
// read as written, and the msgpack-encoded protocol schemas keep their properties.
var AlgodNoLegacy = Compat{Name: "algod", AuthHeader: "X-Algo-API-Token", keepEncodedSchemas: true}

// IndexerNoLegacy configures indexer for an SDK with no legacy API to keep.
var IndexerNoLegacy = Compat{
	Name:               "indexer",
	AuthHeader:         "X-Indexer-API-Token",
	keepEncodedSchemas: true,
	// The indexer spec has no Digest hints. Its group-id parameter is base64 rather than the
	// base32 form of a Digest parameter, so it stays a string.
	addedDigestHints: []string{"get /v2/transactions txid", "get /v2/transactions/{txid} txid"},
	// Indexer also base64-encodes application state keys and values, which its spec leaves as
	// plain strings.
	addedByteFormats: []string{
		"#/components/schemas/EvalDelta/properties/bytes",
		"#/components/schemas/EvalDeltaKeyValue/properties/key",
		"#/components/schemas/TealKeyValue/properties/key",
		"#/components/schemas/TealValue/properties/bytes",
	},
}

// Contains reports whether list contains s.
func Contains(list []string, s string) bool {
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
