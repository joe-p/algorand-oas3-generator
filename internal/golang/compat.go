package golang

import "github.com/joe-p/algorand-oas3-generator/internal/spec"

// This file holds the names and exceptions that keep the generated code compatible with the
// SDK's existing, partly hand-written API. Each table matches a helper or property file of the
// Java generator (github.com/algorand/generator, go_templates and GoHelpers.java).

// querySkip lists, by API, query types that get neither a file nor a client method.
var querySkip = map[string][]string{
	"algod": {"Metrics", "SwaggerJSON"},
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
func isBoxNameSpecialCase(queryType string, p spec.TypeDef) bool {
	return (queryType == "GetApplicationBoxByName" || queryType == "LookupApplicationBoxByIDAndName") &&
		p.PropertyName == "name"
}

// queriesReturningSDKTypes lists the query types whose Do method uses the SDK's types package.
var queriesReturningSDKTypes = []string{
	"PendingTransactionsByAddress", "PendingTransactionInformationByAddress",
	"PendingTransactionInformation", "PendingTransactions", "Block", "SuggestedParams",
	"GetLedgerStateDelta", "GetLedgerStateDeltaForTransactionGroup",
}
