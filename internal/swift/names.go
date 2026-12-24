package swift

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
)

// typeRenames maps schema names that would collide with Swift standard library types.
// Unlike Rust, Swift has no stdlib Box type, so algod's Box keeps its name.
var typeRenames = map[string]string{}

// memberRenames gives idiomatic Swift lowerCamelCase names to struct fields, allOf members, and
// tagged union members, keyed by "<Schema>.<wire-key>" (or "<Schema>.<EmbeddedSchema>").
var memberRenames = model.DefaultMemberRenames(func(upper string) string { return ident(lowerCamel(upper)) })

// swiftKeywords are Swift keywords that must be escaped with backticks when used as identifiers.
var swiftKeywords = map[string]bool{
	"associatedtype": true, "class": true, "deinit": true, "enum": true, "extension": true,
	"fileprivate": true, "func": true, "import": true, "init": true, "inout": true,
	"internal": true, "let": true, "open": true, "operator": true, "private": true,
	"precedencegroup": true, "protocol": true, "public": true, "rethrows": true, "static": true,
	"struct": true, "subscript": true, "typealias": true, "var": true, "break": true,
	"case": true, "catch": true, "continue": true, "default": true, "defer": true, "do": true,
	"else": true, "fallthrough": true, "for": true, "guard": true, "if": true, "in": true,
	"repeat": true, "return": true, "throw": true, "switch": true, "where": true, "while": true,
	"as": true, "any": true, "Any": true, "false": true, "is": true, "nil": true, "super": true,
	"true": true, "try": true, "throws": true, "async": true, "await": true, "some": true,
	"consume": true, "borrowing": true, "consuming": true, "nonisolated": true, "isolated": true,
	"sending": true,
}

// unbacktickable are identifiers that have special syntactic roles in Swift even when backticked
// (or cannot be backticked cleanly in all positions); they get a trailing underscore.
var unbacktickable = map[string]bool{"self": true, "Self": true, "_": true, "Type": true, "Protocol": true}

var identRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func upperCamel(s string) string { return model.UpperCamel(s) }
func lowerCamel(s string) string { return model.LowerCamel(s) }

// ident escapes a name for use as a Swift identifier.
func ident(name string) string {
	switch {
	case unbacktickable[name]:
		return name + "_"
	case swiftKeywords[name]:
		return "`" + name + "`"
	}
	return name
}

// bareIdent returns an identifier without surrounding backticks.
func bareIdent(name string) string {
	return strings.TrimSuffix(strings.TrimPrefix(name, "`"), "`")
}

// validIdent reports whether a name, without backticks, is a valid Swift identifier.
func validIdent(name string) bool { return identRE.MatchString(bareIdent(name)) }

// enumCaseName returns the lowerCamelCase Swift enum case name for an enum value or
// x-enum-varnames entry: "pay" for "pay", "closeTo" for "close-to", "noOp" for "NoOp",
// "empty" for "", "v1x" for "1x", "`default`" for "default", "self_" for "self".
func enumCaseName(value string) string {
	name := upperCamel(value)
	if name == "" {
		name = "Empty"
	}
	if unicode.IsDigit([]rune(name)[0]) {
		name = "V" + name
	}
	return ident(lowerCamel(name))
}

// unknownVariant is the case of a generated open enum or tagged union that holds an unlisted value.
const unknownVariant = "unknown"

// docComment formats a description as a Swift DocC /// comment at the given indentation, or
// returns "" for an empty description.
func docComment(desc, indent string) string {
	desc = model.SplitSummary(strings.TrimSpace(desc))
	if desc == "" {
		return ""
	}
	var b strings.Builder
	inFence, inList := false, false
	for _, line := range strings.Split(desc, "\n") {
		line = strings.TrimRight(strings.ReplaceAll(line, "\t", "    "), " ")
		if !inFence {
			line = model.BulletSpaceRE.ReplaceAllString(line, "$1 ")
			line = strings.NewReplacer(`\[`, `[`, `\]`, `]`).Replace(line)
		}
		trimmed := strings.TrimLeft(line, " ")
		if !inFence {
			switch {
			case model.ListItemRE.MatchString(trimmed):
				inList = true
			case line == "":
				inList = false
			case inList && trimmed == line:
				b.WriteString(indent + "///\n")
				inList = false
			}
		}
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
		}
		if line == "" {
			b.WriteString(indent + "///\n")
		} else {
			b.WriteString(indent + "/// " + line + "\n")
		}
	}
	return b.String()
}
