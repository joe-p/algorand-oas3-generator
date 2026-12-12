// Package typescript generates js-algorand-sdk's src/client/v2/{algod,indexer}/models/types.ts.
// It is a port of typescript_templates/model.vm of the Java generator
// (github.com/algorand/generator). Only the models are generated; the clients are hand-written.
package typescript

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// Generate writes each API's types.ts in sdkDir and then formats them with the SDK's prettier,
// as the SDK's own formatting step would.
func Generate(sdkDir string, algod, indexer *spec.API) error {
	var written []string
	for _, api := range []*spec.API{algod, indexer} {
		src, err := genTSModels(api.Models, api.Name == "indexer")
		if err != nil {
			return fmt.Errorf("%s: %w", api.Name, err)
		}
		path := filepath.Join(sdkDir, "src", "client", "v2", api.Name, "models", "types.ts")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
		written = append(written, path)
	}
	return formatWith(sdkDir, filepath.Join("node_modules", ".bin", "prettier"), "npm run format", written,
		"--write")
}

// formatWith runs the SDK's formatter tool, relative to sdkDir, on files. If the tool is not
// installed, it prints how to format the files instead.
func formatWith(sdkDir, tool, manual string, files []string, args ...string) error {
	bin := filepath.Join(sdkDir, tool)
	if _, err := os.Stat(bin); err != nil {
		fmt.Fprintf(os.Stderr, "%s not found; run %q in %s to format the generated code\n", tool, manual, sdkDir)
		return nil
	}
	cmd := exec.Command(bin, append(args, files...)...)
	cmd.Dir = sdkDir
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("formatting with %s: %w", tool, err)
	}
	return nil
}

// tsModel holds what the templates compute for one model.
type tsModel struct {
	def       spec.StructDef
	overrides map[string]string
}

func (m tsModel) override(p spec.TypeDef) string { return m.overrides[m.def.Name+"_"+tsName(p)] }

// tsName is the TypeScript field name of a property.
func tsName(p spec.TypeDef) string {
	return spec.KebabToCamel(strings.ReplaceAll(p.PropertyName, "_", "-"))
}

func genTSModels(models []spec.StructDef, indexer bool) (string, error) {
	overrides := tsAlgodOverrides
	if indexer {
		overrides = tsIndexerOverrides
	}
	sorted := append([]spec.StructDef(nil), models...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })

	var b strings.Builder
	b.WriteString(`/**
 * NOTICE: This file was generated. Editing this file manually is not recommended.
 */

/* eslint-disable no-use-before-define */
import { ensureBigInt, ensureSafeInteger } from '../../../../utils/utils.js';
import { Encodable, Schema } from '../../../../encoding/encoding.js';
import { NamedMapSchema, ArraySchema, Uint64Schema, StringSchema, BooleanSchema, ByteArraySchema, OptionalSchema } from '../../../../encoding/schema/index.js';
import { base64ToBytes } from '../../../../encoding/binarydata.js';
`)
	if !indexer {
		b.WriteString(`import { Block } from '../../../../types/block.js';
import { LedgerStateDelta } from '../../../../types/statedelta.js';
import { SignedTransaction } from '../../../../signedTransaction.js';
`)
	}
	b.WriteString(`import { Address } from '../../../../encoding/address.js';
import { UntypedValue } from '../../untypedmodel.js';

`)
	for _, def := range sorted {
		if err := (tsModel{def: def, overrides: overrides}).write(&b); err != nil {
			return "", fmt.Errorf("model %s: %w", def.Name, err)
		}
	}
	return b.String(), nil
}

// propsRequiredFirst returns the properties with required ones first, keeping their order
// otherwise.
func propsRequiredFirst(props []spec.TypeDef) []spec.TypeDef {
	sorted := append([]spec.TypeDef(nil), props...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Required && !sorted[j].Required })
	return sorted
}

func (m tsModel) write(b *strings.Builder) error {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	def := m.def
	props := propsRequiredFirst(def.Props)

	type field struct {
		name, argType, fieldType, schema, assign, toData, fromData string
		p                                                          spec.TypeDef
	}
	fields := make([]field, len(props))
	for i, p := range props {
		f := field{name: tsName(p), p: p}
		var err error
		if f.argType, err = m.sdkType(p, true); err != nil {
			return err
		}
		if f.fieldType, err = m.sdkType(p, false); err != nil {
			return err
		}
		if f.schema, err = m.schema(p); err != nil {
			return err
		}
		if f.assign, err = tsConstructorAssign(f.name, f.argType, f.fieldType, p); err != nil {
			return err
		}
		f.toData = tsToEncodingData(p)
		f.fromData = tsFromEncodingData(fmt.Sprintf("data.get('%s')", p.PropertyName), p)
		fields[i] = f
	}

	if def.HasDoc {
		w("/**\n * %s\n */\n", spec.FormatDoc(def.Doc, " * "))
	}
	w("export class %s implements Encodable {\n\n", def.Name)
	w(`  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
`)
	for _, f := range fields {
		w("        { key: '%s', valueSchema: %s, omitEmpty: true },\n", f.p.PropertyName, f.schema)
	}
	w(`      );
    }
    return this.encodingSchemaValue;
  }

`)
	for _, f := range fields {
		if f.p.Doc != "" {
			w("  /**\n   * %s\n   */\n", spec.FormatDoc(f.p.Doc, "   * "))
		}
		w("  public %s%s: %s;\n\n", f.name, tsOptional(f.p), f.fieldType)
	}

	w("  /**\n   * Creates a new `%s` object.\n", def.Name)
	for _, f := range fields {
		w("   * @param %s - %s\n", f.name, spec.FormatDoc(f.p.Doc, "   * "))
	}
	w("   */\n")
	// The SDK's constructors take an object whenever the model has properties, so that adding or
	// reordering properties does not break callers.
	if len(fields) > 0 {
		w("  constructor({\n")
		for _, f := range fields {
			w("    %s,\n", f.name)
		}
		w("  }: {\n")
		for _, f := range fields {
			w("    %s%s: %s\n", f.name, tsOptional(f.p), f.argType)
		}
		w("  }) {\n")
	} else {
		w("  constructor(\n  ) {\n")
	}
	for _, f := range fields {
		w("    this.%s = %s;\n", f.name, f.assign)
	}
	w("  }\n\n")

	w(`  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return %s.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
`, def.Name)
	for _, f := range fields {
		w("    ['%s', %s],\n", f.p.PropertyName, f.toData)
	}
	w(`    ]);
  }

  static fromEncodingData(data: unknown): %s {
    if (!(data instanceof Map)) {
      throw new Error(`+"`Invalid decoded %s: ${data}`"+`);
    }
`, def.Name, def.Name)
	if len(fields) > 0 {
		w("    return new %s({\n", def.Name)
		for _, f := range fields {
			w("      %s: %s,\n", f.name, f.fromData)
		}
		w("    });\n")
	} else {
		w("    return new %s(\n    );\n", def.Name)
	}
	w("  }\n}\n\n")
	return nil
}

func tsOptional(p spec.TypeDef) string {
	if p.Required {
		return ""
	}
	return "?"
}

// sdkType is the TypeScript type of a field (arg false) or of its constructor argument (arg true).
func (m tsModel) sdkType(p spec.TypeDef, arg bool) (string, error) {
	override := m.override(p)
	pick := func(argType, fieldType string) string {
		if arg {
			return argType
		}
		return fieldType
	}
	var t string
	switch {
	case p.AlgorandFormat == "SignedTransaction":
		t = "SignedTransaction"
	case p.AlgorandFormat == "Address":
		t = pick("(Address | string)", "Address")
	case p.AlgorandFormat == "BlockHeader":
		t = "Block"
	case p.AlgorandFormat == "StateDelta":
		t = "LedgerStateDelta"
	case override == "bigint" || (p.AlgorandFormat == "uint64" && override == ""):
		t = pick("(number | bigint)", "bigint")
	case p.Type == "object":
		t = "UntypedValue"
	case override == "number" || ((p.Type == "integer" || p.ArrayType == "integer") && override == ""):
		t = pick("(number | bigint)", "number")
	case p.Type == "boolean":
		t = "boolean"
	case p.Type == "address":
		t = "string"
	case p.Type == "binary":
		t = "Uint8Array"
	case p.ArrayType != "" && p.Format == "byte":
		t = "Uint8Array"
	case (p.Type == "string" && p.Format == "byte") || override == "binary":
		t = pick("string | Uint8Array", "Uint8Array")
	case p.Type == "string" || p.ArrayType == "string":
		t = "string"
	case p.ArrayType != "":
		t = p.ArrayType
	case p.RefType != "":
		t = p.RefType
	default:
		return "", tsUnhandled("type", p)
	}
	if p.ArrayType != "" {
		t += "[]"
	}
	return t, nil
}

func tsUnhandled(what string, p spec.TypeDef) error {
	return fmt.Errorf("unhandled %s for %q: ref=%q type=%q arrayType=%q format=%q algorandFormat=%q",
		what, p.PropertyName, p.RefType, p.Type, p.ArrayType, p.Format, p.AlgorandFormat)
}

// schema is the expression for a property's encoding schema.
func (m tsModel) schema(p spec.TypeDef) (string, error) {
	var s string
	switch {
	case p.AlgorandFormat == "BlockHeader":
		s = "Block.encodingSchema"
	case p.AlgorandFormat == "StateDelta":
		s = "LedgerStateDelta.encodingSchema"
	case p.AlgorandFormat == "SignedTransaction":
		s = "SignedTransaction.encodingSchema"
	case p.Type == "object" || p.ArrayType == "object":
		s = "UntypedValue.encodingSchema"
	case p.AlgorandFormat == "Address":
		// Addresses are encoded as strings, as the msgpack REST API does.
		s = "new StringSchema()"
	case p.AlgorandFormat == "uint64" || p.Type == "integer" || p.ArrayType == "integer":
		s = "new Uint64Schema()"
	case p.Type == "boolean" || p.ArrayType == "boolean":
		s = "new BooleanSchema()"
	case ((p.Type == "string" || p.ArrayType == "string") && (p.Format == "byte" || p.Format == "binary")) ||
		m.override(p) == "binary":
		s = "new ByteArraySchema()"
	case p.Type == "string" || p.ArrayType == "string":
		s = "new StringSchema()"
	case tsIsClassType(p):
		if p.ArrayType != "" {
			s = p.ArrayType + ".encodingSchema"
		} else {
			s = p.RefType + ".encodingSchema"
		}
	default:
		return "", tsUnhandled("schema type", p)
	}
	if p.ArrayType != "" {
		s = "new ArraySchema(" + s + ")"
	}
	if !p.Required {
		s = "new OptionalSchema(" + s + ")"
	}
	return s, nil
}

// tsIsClassType reports whether a property's type is a generated model class.
func tsIsClassType(p spec.TypeDef) bool {
	switch {
	case p.AlgorandFormat == "SignedTransaction", p.AlgorandFormat == "Address",
		p.AlgorandFormat == "BlockHeader", p.AlgorandFormat == "StateDelta", p.AlgorandFormat == "uint64",
		p.Type == "object", p.Type == "integer" || p.ArrayType == "integer", p.Type == "boolean",
		p.Type == "address", p.Type == "binary", p.ArrayType != "" && p.Format == "byte",
		p.Type == "string" && p.Format == "byte", p.Type == "string" || p.ArrayType == "string":
		return false
	}
	return true
}

// tsIsPrimitive reports whether a property's value is encoded as is.
func tsIsPrimitive(p spec.TypeDef) bool {
	switch {
	case p.AlgorandFormat == "uint64" || p.Type == "integer" || p.ArrayType == "integer":
		return true
	case p.Type == "boolean" || p.ArrayType == "boolean":
		return true
	case p.Type == "string" || p.ArrayType == "string":
		return p.AlgorandFormat != "Address" && p.AlgorandFormat != "SignedTransaction"
	}
	return false
}

// tsConstructorAssign is the expression that converts a constructor argument to the field type.
func tsConstructorAssign(name, argType, fieldType string, p spec.TypeDef) (string, error) {
	ifDefined := func(expr string) string {
		if p.Required {
			return expr
		}
		return fmt.Sprintf("typeof %s === 'undefined' ? undefined : %s", name, expr)
	}
	switch {
	case argType == fieldType:
		return name, nil
	case argType == "(Address | string)" && fieldType == "Address":
		return fmt.Sprintf("typeof %s === 'string' ? Address.fromString(%s) : %s", name, name, name), nil
	case argType == "(Address | string)[]" && fieldType == "Address[]":
		expr := name + ".map(addr => typeof addr === 'string' ? Address.fromString(addr) : addr)"
		if p.Required {
			return expr, nil
		}
		return fmt.Sprintf("typeof %s !== 'undefined' ? %s : undefined", name, expr), nil
	case argType == "string | Uint8Array" && fieldType == "Uint8Array":
		return fmt.Sprintf("typeof %s === 'string' ? base64ToBytes(%s) : %s", name, name, name), nil
	case argType == "(number | bigint)" && fieldType == "bigint":
		return ifDefined("ensureBigInt(" + name + ")"), nil
	case argType == "(number | bigint)[]" && fieldType == "bigint[]":
		return ifDefined(name + ".map(ensureBigInt)"), nil
	case argType == "(number | bigint)" && fieldType == "number":
		return ifDefined("ensureSafeInteger(" + name + ")"), nil
	case argType == "(number | bigint)[]" && fieldType == "number[]":
		return ifDefined(name + ".map(ensureSafeInteger)"), nil
	}
	return "", fmt.Errorf("unhandled constructor conversion for %q from %s to %s", p.PropertyName, argType, fieldType)
}

// tsToEncodingData is the expression for a field's value in toEncodingData.
func tsToEncodingData(p spec.TypeDef) string {
	value := "this." + tsName(p)
	prim := tsIsPrimitive(p)
	mapArray := p.ArrayType != "" && !prim
	var expr string
	if mapArray {
		expr = value + ".map(v => "
		value = "v"
	}
	switch {
	case p.AlgorandFormat == "Address":
		expr += value + ".toString()"
	case prim:
		expr += value
	default:
		expr += value + ".toEncodingData()"
	}
	if mapArray {
		expr += ")"
	}
	if !prim && !p.Required {
		expr = fmt.Sprintf("typeof this.%s !== \"undefined\" ? %s : undefined", tsName(p), expr)
	}
	return expr
}

// tsFromEncodingData is the expression that decodes a field from value in fromEncodingData.
func tsFromEncodingData(value string, p spec.TypeDef) string {
	// Addresses are encoded as strings, so they decode as primitives.
	prim := tsIsPrimitive(p) || p.AlgorandFormat == "Address"
	if prim {
		return value
	}
	orig := value
	mapArray := p.ArrayType != ""
	var expr string
	switch {
	case mapArray && p.Required:
		expr = "(" + value + " ?? []).map((v: unknown) => "
		value = "v"
	case mapArray:
		expr = value + ".map((v: unknown) => "
		value = "v"
	case p.Required:
		value = "(" + value + " ?? new Map())"
	}
	var class string
	switch {
	case p.AlgorandFormat == "SignedTransaction":
		class = "SignedTransaction"
	case p.AlgorandFormat == "BlockHeader":
		class = "Block"
	case p.AlgorandFormat == "StateDelta":
		class = "LedgerStateDelta"
	case p.Type == "object":
		class = "UntypedValue"
	case p.ArrayType != "":
		class = p.ArrayType
	default:
		class = p.RefType
	}
	expr += class + ".fromEncodingData(" + value + ")"
	if mapArray {
		expr += ")"
	}
	if !p.Required {
		expr = fmt.Sprintf("typeof %s !== \"undefined\" ? %s : undefined", orig, expr)
	}
	return expr
}
