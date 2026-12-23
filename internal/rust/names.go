package rust

import (
	"regexp"
	"strings"
	"unicode"
)

// initialisms are the words that Go, and so x-go-name, writes in one case, such as "ID" in
// AssetID. Names derived from spec keys follow the same rule, so a property with x-go-name
// AssetID and one named asset-id both become asset_id.
var initialisms = map[string]bool{
	"ACL": true, "API": true, "ASCII": true, "CPU": true, "CSS": true, "DNS": true, "EOF": true,
	"GUID": true, "HTML": true, "HTTP": true, "HTTPS": true, "ID": true, "IP": true, "JSON": true,
	"KV": true, "QPS": true, "RAM": true, "RPC": true, "SLA": true, "SMTP": true, "SQL": true,
	"SSH": true, "TCP": true, "TLS": true, "TTL": true, "UDP": true, "UI": true, "UID": true,
	"UUID": true, "URI": true, "URL": true, "UTF8": true, "VM": true, "XML": true,
}

// typeRenames gives Rust names to schemas whose own names would be poor Rust type names, such as
// algod's Box, which would shadow std's Box in code that glob-imports a crate.
var typeRenames = map[string]string{"Box": "AppBox"}

// typeName returns the Rust type name of the schema name.
func typeName(schema string) string {
	if r, ok := typeRenames[schema]; ok {
		return r
	}
	return schema
}

// memberRenames gives Rust names to struct fields, allOf members, and tagged union members,
// keyed by "<Schema>.<wire-key>" (or "<Schema>.<EmbeddedSchema>" for allOf parts), where the
// spec's wire key or Go field name would produce a keyword, terse abbreviation, or awkward
// Rust field name.
var memberRenames = map[string]string{
	"AccountDeltas.Accts":                "accounts",
	"AppResourceRecord.Addr":             "address",
	"AppResourceRecord.Aidx":             "app_id",
	"ApplyData.apid":                     "application_index",
	"AssetResourceRecord.Addr":           "address",
	"AssetResourceRecord.Aidx":           "asset_id",
	"BalanceRecord.Addr":                 "address",
	"Block.txns":                         "transactions",
	"BlockHeader.prev":                   "previous_block_hash",
	"BlockHeader.prev512":                "previous_block_hash512",
	"BlockHeader.ts":                     "timestamp",
	"EquivocationVoteAuthenticator.cred": "credential",
	"EquivocationVoteAuthenticator.sig":  "signatures",
	"Genesis.alloc":                      "allocations",
	"Genesis.id":                         "id",
	"Genesis.proto":                      "protocol",
	"GenesisAccountData.sel":             "selection_pk",
	"GenesisAccountData.stprf":           "state_proof_pk",
	"GenesisAccountData.vote":            "vote_pk",
	"HeartbeatTxnFields.a":               "address",
	"HeartbeatTxnFields.c":               "challenge_discount",
	"HeartbeatTxnFields.kd":              "key_dilution",
	"HeartbeatTxnFields.prf":             "proof",
	"HeartbeatTxnFields.sd":              "seed",
	"HeartbeatTxnFields.vid":             "vote_id",
	"LedgerStateDelta.Accts":             "accounts",
	"LedgerStateDelta.Hdr":               "header",
	"MultisigSignature.subsig":           "subsignatures",
	"MultisigSubsig.pk":                  "public_key",
	"MultisigSubsig.s":                   "signature",
	"SigSlotCommit.l":                    "lower_sig_weight",
	"SigSlotCommit.s":                    "signature",
	"SignedTransaction.txn":              "transaction",
	"StateProofParticipant.p":            "verifier",
	"StateProofReveal.p":                 "participant",
	"StateProofTrackingData.n":           "next_round",
	"StateProofTrackingData.t":           "online_total_weight",
	"StateProofTrackingData.v":           "voters_commitment",
	"StateProofTxnFields.spmsg":          "state_proof_message",
	"Transaction.TransactionHeader":      "header",
	"Transaction.type":                   "txn_type",
	"TxnCommitments.txn":                 "transactions_root",
	"TxnCommitments.txn256":              "transactions_root_sha256",
	"TxnCommitments.txn512":              "transactions_root_sha512",
	"TxnEvalDelta.sa":                    "shared_accounts",
	"UpgradeVote.upgradedelay":           "upgrade_delay",
	"VoteAuthenticator.cred":             "credential",
	"VoteAuthenticator.sig":              "signature",
}

// rustKeywords are the strict and reserved keywords, which must be written as raw identifiers
// (r#type) to be used as names.
var rustKeywords = map[string]bool{
	"as": true, "async": true, "await": true, "break": true, "const": true, "continue": true,
	"dyn": true, "else": true, "enum": true, "extern": true, "false": true, "fn": true, "for": true,
	"gen": true, "if": true, "impl": true, "in": true, "let": true, "loop": true, "match": true,
	"mod": true, "move": true, "mut": true, "pub": true, "ref": true, "return": true,
	"static": true, "struct": true, "trait": true, "true": true, "type": true, "unsafe": true,
	"use": true, "where": true, "while": true, "abstract": true, "become": true, "box": true,
	"do": true, "final": true, "macro": true, "override": true, "priv": true, "try": true,
	"typeof": true, "unsized": true, "virtual": true, "yield": true,
}

// unrawable are the keywords that cannot be raw identifiers; they get a trailing underscore.
var unrawable = map[string]bool{"self": true, "Self": true, "super": true, "crate": true, "_": true}

var identRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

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

// camelWords splits an upper camel name, such as an x-go-name, into its words: "AppID" is
// "App" and "ID", "KVMods" is "KV" and "Mods", and "IDs", an initialism's plural, is one word.
// Digits stay with the word before them.
func camelWords(s string) []string {
	r := []rune(s)
	var words []string
	isLower := func(i int) bool { return i < len(r) && (unicode.IsLower(r[i]) || unicode.IsDigit(r[i])) }
	for i := 0; i < len(r); {
		if !unicode.IsUpper(r[i]) {
			j := i
			for j < len(r) && !unicode.IsUpper(r[j]) {
				j++
			}
			words = append(words, string(r[i:j]))
			i = j
			continue
		}
		// A run of capitals and digits.
		j := i
		for j < len(r) && (unicode.IsUpper(r[j]) || unicode.IsDigit(r[j])) {
			j++
		}
		switch {
		case j == len(r) || !unicode.IsLower(r[j]):
			words = append(words, string(r[i:j]))
			i = j
		case j-i > 1 && r[j] == 's' && initialisms[string(r[i:j])] && !isLower(j+1):
			// A plural initialism, as in "IDs".
			words = append(words, string(r[i:j+1]))
			i = j + 1
		case j-i > 1:
			// The last capital starts the next word, as in "KVMods".
			words = append(words, string(r[i:j-1]))
			i = j - 1
		default:
			k := j
			for isLower(k) {
				k++
			}
			words = append(words, string(r[i:k]))
			i = k
		}
	}
	return words
}

// snake converts an upper camel name to snake case: "AppID" becomes "app_id", "KVMods"
// becomes "kv_mods", "URL" becomes "url", and "IDs" becomes "ids".
func snake(s string) string {
	return strings.ToLower(strings.Join(camelWords(s), "_"))
}

// ident escapes a name for use as an identifier.
func ident(name string) string {
	switch {
	case unrawable[name]:
		return name + "_"
	case rustKeywords[name]:
		return "r#" + name
	}
	return name
}

// bareIdent returns an identifier without its raw prefix, as rustdoc and file names write it.
func bareIdent(name string) string { return strings.TrimPrefix(name, "r#") }

// validIdent reports whether a name, without a raw prefix, is a valid identifier.
func validIdent(name string) bool { return identRE.MatchString(bareIdent(name)) }

// enumVariantName returns the variant name for an enum value, or for its x-enum-varnames name:
// "Pay" for "pay", "CloseTo" for "close-to", and "NoOp" for "NoOp". An empty value is "Empty",
// a leading digit gets a "V" prefix, and "Self", which cannot be a variant, is "Self_".
func enumVariantName(value string) string {
	name := upperCamel(value)
	if name == "" {
		name = "Empty"
	}
	if unicode.IsDigit([]rune(name)[0]) {
		name = "V" + name
	}
	if unrawable[name] {
		name += "_"
	}
	return name
}

// unknownVariant is the variant of a generated enum or tagged union that holds a value it does
// not list.
const unknownVariant = "Unknown"

// listItemRE matches a markdown list item.
var listItemRE = regexp.MustCompile(`^([-*+]|[0-9]+[.)]) `)

// bulletSpaceRE matches the marker of a bullet list item followed by more than one space, as in
// "*  Online", which the specs use to align their lists.
var bulletSpaceRE = regexp.MustCompile(`^( *[-*+])  +`)

// summaryLength is the length beyond which a description's first paragraph is split after its
// first sentence, so that rustdoc's summary of the item, its first paragraph, stays short.
const summaryLength = 100

// abbreviations are the words whose period does not end a sentence.
var abbreviations = map[string]bool{"e.g.": true, "i.e.": true, "etc.": true, "vs.": true, "approx.": true, "ie.": true, "eg.": true}

// splitSummary returns desc with its first sentence as a paragraph of its own, if desc's first
// paragraph is a single long line of more than one sentence.
func splitSummary(desc string) string {
	first, rest, _ := strings.Cut(desc, "\n")
	if len(first) <= summaryLength || listItemRE.MatchString(first) || strings.HasPrefix(first, "#") ||
		strings.HasPrefix(first, "```") || (rest != "" && !strings.HasPrefix(rest, "\n")) {
		return desc
	}
	depth, code := 0, false
	for i := 0; i+2 < len(first); i++ {
		switch first[i] {
		case '`':
			code = !code
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case '.':
			next := first[i+2]
			if code || depth != 0 || first[i+1] != ' ' || next < 'A' || next > 'Z' {
				continue
			}
			word := first[strings.LastIndexByte(first[:i], ' ')+1 : i+1]
			if abbreviations[strings.ToLower(word)] || len(word) <= 2 {
				continue
			}
			split := first[:i+1] + "\n\n" + first[i+2:]
			if rest != "" {
				split += "\n" + rest
			}
			return split
		}
	}
	return desc
}

// docComment formats a description as a /// comment at the given indentation, or returns ""
// for an empty description. rustdoc runs indented and fenced code blocks as doctests, so lines
// are indented by at most three spaces and fences are marked as text. A long first paragraph is
// split after its first sentence (splitSummary).
func docComment(desc, indent string) string {
	desc = splitSummary(strings.TrimSpace(desc))
	if desc == "" {
		return ""
	}
	var b strings.Builder
	inFence, inList := false, false
	for _, line := range strings.Split(desc, "\n") {
		line = strings.TrimRight(strings.ReplaceAll(line, "\t", "    "), " ")
		if !inFence {
			line = bulletSpaceRE.ReplaceAllString(line, "$1 ")
		}
		trimmed := strings.TrimLeft(line, " ")
		if !inFence {
			// A line that follows a list without indentation starts a paragraph of its own;
			// markdown would otherwise continue the last item with it.
			switch {
			case listItemRE.MatchString(trimmed):
				inList = true
			case line == "":
				inList = false
			case inList && trimmed == line:
				b.WriteString(indent + "///\n")
				inList = false
			}
		}
		if n := len(line) - len(trimmed); n > 3 {
			line = "   " + trimmed
		}
		if strings.HasPrefix(trimmed, "```") {
			// An opening fence without a language would be compiled as Rust.
			if !inFence && strings.TrimSpace(trimmed[3:]) == "" {
				line = strings.Replace(line, "```", "```text", 1)
			}
			inFence = !inFence
		}
		if !inFence {
			line = escapeBrackets(line)
		}
		if line == "" {
			b.WriteString(indent + "///\n")
		} else {
			b.WriteString(indent + "/// " + line + "\n")
		}
	}
	return b.String()
}

// escapeBrackets escapes the brackets of a doc line, such as those of "map[uint64]", which
// rustdoc would take for a link to an item. Brackets already escaped, and those of a markdown
// link "[text](url)", are kept.
func escapeBrackets(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\' && i+1 < len(line):
			b.WriteByte(c)
			b.WriteByte(line[i+1])
			i++
		case c == '[':
			if end := strings.IndexByte(line[i:], ']'); end > 0 && strings.HasPrefix(line[i+end:], "](") {
				b.WriteString(line[i : i+end+1])
				i += end
			} else {
				b.WriteString(`\[`)
			}
		case c == ']':
			b.WriteString(`\]`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
