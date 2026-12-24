package rust

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
)

// typeRenames gives Rust names to schemas whose own names would be poor Rust type names, such as
// algod's Box, which would shadow std's Box in code that glob-imports a crate.
var typeRenames = map[string]string{"Box": "AppBox"}

// memberRenames gives Rust names to struct fields, allOf members, and tagged union members,
// keyed by "<Schema>.<wire-key>" (or "<Schema>.<EmbeddedSchema>" for allOf parts).
var memberRenames = model.DefaultMemberRenames(func(upper string) string { return ident(snake(upper)) })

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

func upperCamel(s string) string { return model.UpperCamel(s) }
func snake(s string) string      { return model.Snake(s) }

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

// docComment formats a description as a /// comment at the given indentation, or returns ""
// for an empty description. rustdoc runs indented and fenced code blocks as doctests, so lines
// are indented by at most three spaces and fences are marked as text. A long first paragraph is
// split after its first sentence (model.SplitSummary).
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
		if n := len(line) - len(trimmed); n > 3 {
			line = "   " + trimmed
		}
		if strings.HasPrefix(trimmed, "```") {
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
