package swift

import (
	"strings"
	"unicode"
)

// initialisms are the words that Go, and so x-go-name, writes in one case, such as "ID" in
// AssetID. Names derived from spec keys follow the same rule, so a property with x-go-name
// AssetID and one named asset-id both become assetID.
var initialisms = map[string]bool{
	"ACL": true, "API": true, "ASCII": true, "CPU": true, "CSS": true, "DNS": true, "EOF": true,
	"GUID": true, "HTML": true, "HTTP": true, "HTTPS": true, "ID": true, "IP": true, "JSON": true,
	"KV": true, "QPS": true, "RAM": true, "RPC": true, "SLA": true, "SMTP": true, "SQL": true,
	"SSH": true, "TCP": true, "TLS": true, "TTL": true, "UDP": true, "UI": true, "UID": true,
	"UUID": true, "URI": true, "URL": true, "UTF8": true, "VM": true, "XML": true,
}

// swiftKeywords are the words that must be escaped with backticks to be used as names.
var swiftKeywords = map[string]bool{
	"associatedtype": true, "class": true, "deinit": true, "enum": true, "extension": true,
	"fileprivate": true, "func": true, "import": true, "init": true, "inout": true, "internal": true,
	"let": true, "open": true, "operator": true, "private": true, "precedencegroup": true,
	"protocol": true, "public": true, "rethrows": true, "static": true, "struct": true,
	"subscript": true, "typealias": true, "var": true, "break": true, "case": true, "catch": true,
	"continue": true, "default": true, "defer": true, "do": true, "else": true, "fallthrough": true,
	"for": true, "guard": true, "if": true, "in": true, "repeat": true, "return": true,
	"throw": true, "switch": true, "where": true, "while": true, "as": true, "false": true,
	"is": true, "nil": true, "self": true, "Self": true, "super": true, "throws": true,
	"true": true, "try": true, "Any": true, "Type": true, "Protocol": true, "await": true,
	"async": true,
}

// upperCamel converts a spec name, such as "amount-without-pending-rewards", "tx_type", or
// "PrevTimestamp", to upper camel case with Go's initialisms: "AmountWithoutPendingRewards",
// "TxType", "PrevTimestamp". "asset-id" becomes "AssetID".
func upperCamel(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' || r == '.' })
	var b strings.Builder
	for _, w := range words {
		if up := strings.ToUpper(w); initialisms[up] {
			b.WriteString(up)
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	return b.String()
}

// lowerCamel converts an upper camel name, such as an x-go-name, to lower camel case: "AppID"
// becomes "appID", "KVMods" becomes "kvMods", "URL" becomes "url", and "IDs" becomes "ids".
func lowerCamel(s string) string {
	r := []rune(s)
	n := 0
	for n < len(r) && (unicode.IsUpper(r[n]) || (n > 0 && unicode.IsDigit(r[n]))) {
		n++
	}
	if n == 0 {
		return s
	}
	if n < len(r) && n > 1 && unicode.IsLower(r[n]) {
		plural := r[n] == 's' && initialisms[string(r[:n])] && (n+1 == len(r) || !unicode.IsLower(r[n+1]))
		if !plural {
			// The last capital starts the next word, as in "KVMods".
			n--
		}
	}
	return strings.ToLower(string(r[:n])) + string(r[n:])
}

// ident escapes a name for use as an identifier.
func ident(name string) string {
	if swiftKeywords[name] {
		return "`" + name + "`"
	}
	return name
}

// enumCaseName returns the name of the static constant for an enum value, such as "pay" for
// "pay" and "closeTo" for "close-to". "none" and "some" would be ambiguous with Optional's
// cases, so they get a "Value" suffix.
func enumCaseName(value string) string {
	name := lowerCamel(upperCamel(value))
	if name == "" {
		name = "empty"
	}
	if unicode.IsDigit([]rune(name)[0]) {
		name = "v" + name
	}
	if name == "none" || name == "some" {
		name += "Value"
	}
	return ident(name)
}

// docComment formats a description as a /// comment at the given indentation, or returns ""
// for an empty description.
func docComment(desc, indent string) string {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return ""
	}
	desc = strings.NewReplacer(`\[`, "[", `\]`, "]").Replace(desc)
	var b strings.Builder
	for _, line := range strings.Split(desc, "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			b.WriteString(indent + "///\n")
		} else {
			b.WriteString(indent + "/// " + line + "\n")
		}
	}
	return b.String()
}
