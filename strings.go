package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// The case conversions below reproduce Guava's CaseFormat, which the Java generator used. Every
// word after the first keeps only its first letter's case, so "txId" becomes "Txid". The SDK's
// exported names depend on this.

// kebabToUpperCamel converts "genesis-hash" to "GenesisHash".
func kebabToUpperCamel(s string) string {
	var b strings.Builder
	for _, w := range strings.Split(s, "-") {
		b.WriteString(firstCharOnlyToUpper(w))
	}
	return b.String()
}

// kebabToCamel converts "application-id" to "applicationId".
func kebabToCamel(s string) string {
	words := strings.Split(s, "-")
	var b strings.Builder
	b.WriteString(asciiLower(words[0]))
	for _, w := range words[1:] {
		b.WriteString(firstCharOnlyToUpper(w))
	}
	return b.String()
}

// upperCamelToUnderscore converts "ApplicationKVStorage" to "application_k_v_storage".
func upperCamelToUnderscore(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

func firstCharOnlyToUpper(w string) string {
	if w == "" {
		return w
	}
	return asciiUpper(w[:1]) + asciiLower(w[1:])
}

func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

func asciiUpper(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - ('a' - 'A')
		}
		return r
	}, s)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func uncapitalize(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

// operationName converts an operationId to a query name by removing hyphens and capitalizing the
// letter after each one. The first letter keeps its case.
func operationName(id string) string {
	var b strings.Builder
	capNext := false
	for _, r := range id {
		if r == '-' {
			capNext = true
			continue
		}
		if capNext {
			r = unicode.ToUpper(r)
			capNext = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// formatDoc wraps a description at 80 columns and joins the lines with sep, which carries the
// comment marker for every line after the first. Blank lines in the description are dropped.
func formatDoc(comment, sep string) string {
	comment = strings.ReplaceAll(comment, `\[`, "(")
	comment = strings.ReplaceAll(comment, `\]`, ")")
	return strings.Join(lineSplit(comment, 80), "\n"+sep)
}

func lineSplit(comment string, limit int) []string {
	const newline = "__NEWLINE__"
	comment = strings.ReplaceAll(comment, "\n", " "+newline+" ")
	var result []string
	var sb strings.Builder
	line := 0
	// strings.FieldsFunc with these separators matches java.util.StringTokenizer's defaults.
	tokens := strings.FieldsFunc(comment, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
	})
	for _, tok := range tokens {
		if tok == newline {
			if line != 0 {
				line = 0
				result = append(result, sb.String())
				sb.Reset()
			}
			continue
		}
		if line+utf16Len(tok) > limit {
			line = 0
			result = append(result, sb.String())
			sb.Reset()
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(tok)
		line += utf16Len(tok) + 1
	}
	if line > 0 {
		result = append(result, sb.String())
	}
	return result
}

// utf16Len returns the length of s as Java's String.length counts it.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}
