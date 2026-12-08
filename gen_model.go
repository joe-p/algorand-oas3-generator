package main

import (
	"fmt"
	"regexp"
	"strings"
)

// modelFieldType returns the Go type of a model field.
func modelFieldType(p TypeDef) (string, error) {
	prefix := ""
	if p.ArrayType != "" {
		prefix = "[]"
	}
	var t string
	switch {
	case p.AlgorandFormat == "SignedTransaction":
		t = "types.SignedTxn"
	case p.AlgorandFormat == "BlockHeader":
		t = "types.Block"
	case p.Type == "object":
		t = "*map[string]interface{}"
	case p.Type == "integer" || p.ArrayType == "integer":
		t = "uint64"
	case p.Type == "boolean":
		t = "bool"
	case p.Type == "binary":
		t = "[]byte"
	case p.ArrayType != "" && p.Format == "byte":
		t = "[]byte"
	case p.Type == "string" && p.Format == "byte":
		t = "[]byte"
	case p.Type == "string" || p.ArrayType == "string":
		t = "string"
	case p.ArrayType != "":
		t = p.ArrayType
	case p.RefType != "":
		t = p.RefType
	default:
		return "", fmt.Errorf("unhandled type for %q: ref=%q type=%q arrayType=%q format=%q algorandFormat=%q",
			p.PropertyName, p.RefType, p.Type, p.ArrayType, p.Format, p.AlgorandFormat)
	}
	return prefix + t, nil
}

var sdkTypesRE = regexp.MustCompile(`^(\[\])?types\.`)

func modelFilename(def StructDef) string {
	return upperCamelToUnderscore(capitalize(def.Name)) + ".go"
}

func genModel(def StructDef) (string, error) {
	var b strings.Builder
	b.WriteString("package models\n\n")

	fields := make([]string, len(def.Props))
	importTypes := false
	for i, p := range def.Props {
		t, err := modelFieldType(p)
		if err != nil {
			return "", fmt.Errorf("model %s: %w", def.Name, err)
		}
		fields[i] = t
		importTypes = importTypes || sdkTypesRE.MatchString(t)
	}
	if importTypes {
		b.WriteString("import \"github.com/algorand/go-algorand-sdk/v2/types\"\n\n")
	}

	if def.HasDoc {
		fmt.Fprintf(&b, "// %s\n", formatDoc(def.Name+" "+uncapitalize(def.Doc), "// "))
	} else {
		fmt.Fprintf(&b, "// %s defines a model for %s.\n", def.Name, def.Name)
	}
	fmt.Fprintf(&b, "type %s struct {\n", def.Name)
	for i, p := range def.Props {
		if i > 0 {
			b.WriteString("\n")
		}
		name := modelParamNameMapper(kebabToUpperCamel(p.PropertyName))
		omit := ",omitempty"
		if p.Required {
			omit = ""
		}
		fmt.Fprintf(&b, "\t// %s\n", formatDoc(name+" "+uncapitalize(p.Doc), "\t// "))
		fmt.Fprintf(&b, "\t%s %s `json:\"%s%s\"`\n", name, fields[i], p.PropertyName, omit)
	}
	b.WriteString("}\n")
	return b.String(), nil
}
