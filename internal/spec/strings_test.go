package spec

import (
	"strings"
	"testing"
)

func TestCaseConversions(t *testing.T) {
	cases := []struct {
		fn   func(string) string
		in   string
		want string
	}{
		{KebabToUpperCamel, "amount-without-pending-rewards", "AmountWithoutPendingRewards"},
		// Later letters of each word are lowercased, which the SDK's field names depend on.
		{KebabToUpperCamel, "txId", "Txid"},
		{KebabToUpperCamel, "StateProof", "Stateproof"},
		{KebabToUpperCamel, "genesis_hash_b64", "Genesis_hash_b64"},
		{KebabToCamel, "application-id", "applicationId"},
		{KebabToCamel, "txid", "txid"},
		{UpperCamelToUnderscore, "ApplicationKVStorage", "application_k_v_storage"},
		{UpperCamelToUnderscore, "AccountResponse", "account_response"},
		{operationName, "GetStatus", "GetStatus"},
		{operationName, "lookup-account-by-id", "lookupAccountById"},
		{Capitalize, "getStatus", "GetStatus"},
		{Uncapitalize, "Round", "round"},
	}
	for _, c := range cases {
		if got := c.fn(c.in); got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatDoc(t *testing.T) {
	// Lines wrap before exceeding 80 columns, blank lines are dropped, and escaped brackets
	// become parentheses.
	in := "Name \\[nm\\] the " + strings.Repeat("word ", 20) + "end.\n\nSecond paragraph."
	want := "Name (nm) the word word word word word word word word word word word word word\n" +
		"// word word word word word word word end.\n" +
		"// Second paragraph."
	if got := FormatDoc(in, "// "); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if got := FormatDoc("Name ", "// "); got != "Name" {
		t.Errorf("empty description: got %q", got)
	}
}
