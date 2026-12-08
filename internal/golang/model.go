package golang

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// modelFieldType returns the Go type of a model field.
func modelFieldType(p spec.TypeDef) (string, error) {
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

func modelFilename(def spec.StructDef) string {
	return spec.UpperCamelToUnderscore(spec.Capitalize(def.Name)) + ".go"
}

func genModel(def spec.StructDef) (string, error) {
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
		fmt.Fprintf(&b, "// %s\n", spec.FormatDoc(def.Name+" "+spec.Uncapitalize(def.Doc), "// "))
	} else {
		fmt.Fprintf(&b, "// %s defines a model for %s.\n", def.Name, def.Name)
	}
	fmt.Fprintf(&b, "type %s struct {\n", def.Name)
	for i, p := range def.Props {
		if i > 0 {
			b.WriteString("\n")
		}
		name := modelParamNameMapper(spec.KebabToUpperCamel(p.PropertyName))
		omit := ",omitempty"
		if p.Required {
			omit = ""
		}
		fmt.Fprintf(&b, "\t// %s\n", spec.FormatDoc(name+" "+spec.Uncapitalize(p.Doc), "\t// "))
		fmt.Fprintf(&b, "\t%s %s `json:\"%s%s\"`\n", name, fields[i], p.PropertyName, omit)
	}
	b.WriteString("}\n")
	return b.String(), nil
}
