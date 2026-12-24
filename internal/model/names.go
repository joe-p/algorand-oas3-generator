package model

import (
	"regexp"
	"strings"
	"unicode"
)

// Initialisms are the words that Go, and so x-go-name, writes in one case, such as "ID" in
// AssetID. Names derived from spec keys follow the same rule, so a property with x-go-name
// AssetID and one named asset-id both normalize to AssetID.
var Initialisms = map[string]bool{
	"ACL": true, "API": true, "ASCII": true, "CPU": true, "CSS": true, "DNS": true, "EOF": true,
	"GUID": true, "HTML": true, "HTTP": true, "HTTPS": true, "ID": true, "IP": true, "JSON": true,
	"KV": true, "QPS": true, "RAM": true, "RPC": true, "SLA": true, "SMTP": true, "SQL": true,
	"SSH": true, "TCP": true, "TLS": true, "TTL": true, "UDP": true, "UI": true, "UID": true,
	"UUID": true, "URI": true, "URL": true, "UTF8": true, "VM": true, "XML": true,
}

// canonicalMemberRenames gives readable UpperCamel names to struct fields, allOf members, and
// tagged union members where the spec's wire key or Go field name would produce a keyword, terse
// abbreviation, or awkward member name. Keyed by "<Schema>.<wire-key>" (or
// "<Schema>.<EmbeddedSchema>" for allOf parts).
var canonicalMemberRenames = map[string]string{
	"AccountDeltas.Accts":                "Accounts",
	"AppResourceRecord.Addr":             "Address",
	"AppResourceRecord.Aidx":             "AppID",
	"ApplyData.apid":                     "ApplicationIndex",
	"AssetResourceRecord.Addr":           "Address",
	"AssetResourceRecord.Aidx":           "AssetID",
	"BalanceRecord.Addr":                 "Address",
	"Block.txns":                         "Transactions",
	"BlockHeader.prev":                   "PreviousBlockHash",
	"BlockHeader.prev512":                "PreviousBlockHash512",
	"BlockHeader.ts":                     "Timestamp",
	"EquivocationVoteAuthenticator.cred": "Credential",
	"EquivocationVoteAuthenticator.sig":  "Signatures",
	"Genesis.alloc":                      "Allocations",
	"Genesis.id":                         "ID",
	"Genesis.proto":                      "Protocol",
	"GenesisAccountData.sel":             "SelectionPK",
	"GenesisAccountData.stprf":           "StateProofPK",
	"GenesisAccountData.vote":            "VotePK",
	"HeartbeatTxnFields.a":               "Address",
	"HeartbeatTxnFields.c":               "ChallengeDiscount",
	"HeartbeatTxnFields.kd":              "KeyDilution",
	"HeartbeatTxnFields.prf":             "Proof",
	"HeartbeatTxnFields.sd":              "Seed",
	"HeartbeatTxnFields.vid":             "VoteID",
	"LedgerStateDelta.Accts":             "Accounts",
	"LedgerStateDelta.Hdr":               "Header",
	"MultisigSignature.subsig":           "Subsignatures",
	"MultisigSubsig.pk":                  "PublicKey",
	"MultisigSubsig.s":                   "Signature",
	"SigSlotCommit.l":                    "LowerSigWeight",
	"SigSlotCommit.s":                    "Signature",
	"SignedTransaction.txn":              "Transaction",
	"StateProofParticipant.p":            "Verifier",
	"StateProofReveal.p":                 "Participant",
	"StateProofTrackingData.n":           "NextRound",
	"StateProofTrackingData.t":           "OnlineTotalWeight",
	"StateProofTrackingData.v":           "VotersCommitment",
	"StateProofTxnFields.spmsg":          "StateProofMessage",
	"Transaction.TransactionHeader":      "Header",
	"Transaction.type":                   "TxnType",
	"TxnCommitments.txn":                 "TransactionsRoot",
	"TxnCommitments.txn256":              "TransactionsRootSha256",
	"TxnCommitments.txn512":              "TransactionsRootSha512",
	"TxnEvalDelta.sa":                    "SharedAccounts",
	"UpgradeVote.upgradedelay":           "UpgradeDelay",
	"VoteAuthenticator.cred":             "Credential",
	"VoteAuthenticator.sig":              "Signature",
}

// DefaultMemberRenames returns the standard member renames formatted by format (which receives
// the UpperCamel name, such as "PreviousBlockHash").
func DefaultMemberRenames(format func(string) string) map[string]string {
	out := make(map[string]string, len(canonicalMemberRenames))
	for k, v := range canonicalMemberRenames {
		out[k] = format(v)
	}
	return out
}

// UpperCamel converts a spec name, such as "amount-without-pending-rewards", "tx_type", or
// "PrevTimestamp", to upper camel case with Go's initialisms: "AmountWithoutPendingRewards",
// "TxType", "PrevTimestamp". "asset-id" becomes "AssetID".
func UpperCamel(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' || r == '.' })
	var b strings.Builder
	for _, w := range words {
		if up := strings.ToUpper(w); Initialisms[up] {
			b.WriteString(up)
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	return b.String()
}

// CamelWords splits an upper camel name, such as an x-go-name, into its words: "AppID" is
// "App" and "ID", "KVMods" is "KV" and "Mods", and "IDs", an initialism's plural, is one word.
// Digits stay with the word before them.
func CamelWords(s string) []string {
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
		case j-i > 1 && r[j] == 's' && Initialisms[string(r[i:j])] && !isLower(j+1):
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

// Snake converts an upper camel name to snake case: "AppID" becomes "app_id", "KVMods"
// becomes "kv_mods", "URL" becomes "url", and "IDs" becomes "ids".
func Snake(s string) string {
	return strings.ToLower(strings.Join(CamelWords(s), "_"))
}

// LowerCamel converts an upper camel name to lower camel case following initialism rules:
// leading initialisms are lowercased ("URL" -> "url", "KVMods" -> "kvMods", "IDs" -> "ids",
// "UTF8Name" -> "utf8Name"), while non-leading initialisms keep their case ("AppID" -> "appID").
func LowerCamel(s string) string {
	words := CamelWords(s)
	if len(words) == 0 {
		return ""
	}
	words[0] = strings.ToLower(words[0])
	return strings.Join(words, "")
}

// listItemRE matches a markdown list item.
var listItemRE = regexp.MustCompile(`^([-*+]|[0-9]+[.)]) `)

// BulletSpaceRE matches the marker of a bullet list item followed by more than one space, as in
// "*  Online", which the specs use to align their lists.
var BulletSpaceRE = regexp.MustCompile(`^( *[-*+])  +`)

// ListItemRE matches a markdown list item.
var ListItemRE = listItemRE

// summaryLength is the length beyond which a description's first paragraph is split after its
// first sentence, so that a documentation tool's summary of the item stays short.
const summaryLength = 100

// abbreviations are the words whose period does not end a sentence.
var abbreviations = map[string]bool{"e.g.": true, "i.e.": true, "etc.": true, "vs.": true, "approx.": true, "ie.": true, "eg.": true}

// SplitSummary returns desc with its first sentence as a paragraph of its own, if desc's first
// paragraph is a single long line of more than one sentence.
func SplitSummary(desc string) string {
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

// msgpackAdviceRE matches the spec's advice to request msgpack, such as "Use format=msgpack for
// lossless encoding.", which a caller of the client cannot follow: the client picks the format.
var msgpackAdviceRE = regexp.MustCompile("Use `?format=msgpack`?(?: \\([^)]*\\))? for (?:fully )?lossless encoding\\.")

// ClientPicksMsgpack replaces the spec's advice to request msgpack in doc with note, which says
// what the client does instead.
func ClientPicksMsgpack(doc, note string) string {
	return msgpackAdviceRE.ReplaceAllLiteralString(doc, note)
}
