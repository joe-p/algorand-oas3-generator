// Package java generates java-algorand-sdk's v2 client: the models in model, the query classes
// in algod and indexer, AlgodClient and IndexerClient in common, and model/Enums.java. It ports
// the "java" command of github.com/algorand/generator (JavaGenerator.java and the Java-specific
// parts of OpenApiParser.java), whose output the SDK's public API depends on.
package java

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

const javaTab = "    "

const (
	javaBasePackage  = "com.algorand.algosdk.v2.client"
	javaModelPackage = javaBasePackage + ".model"
)

// javaHandWritten lists files in the SDK's model directory that are maintained by hand, or that
// are read before they are regenerated.
var javaHandWritten = map[string]bool{
	"LedgerStateDelta.java": true,
	"Enums.java":            true,
}

// javaAPI configures the client of one API.
type javaAPI struct {
	clientName    string
	tokenName     string
	tokenOptional bool
}

func javaAPIFor(api *spec.API) javaAPI {
	// The algod token is required, so only the indexer client has a constructor without one.
	if api.Name == "algod" {
		return javaAPI{clientName: "AlgodClient", tokenName: api.AuthHeader}
	}
	return javaAPI{clientName: "IndexerClient", tokenName: api.AuthHeader, tokenOptional: true}
}

func javaDir(sdkDir string, parts ...string) string {
	return filepath.Join(append([]string{sdkDir, "src", "main", "java", "com", "algorand", "algosdk", "v2", "client"}, parts...)...)
}

// Generate generates java-algorand-sdk's v2 client in sdkDir from the algod and indexer APIs.
func Generate(sdkDir string, algod, indexer *spec.API) error {
	return generate(sdkDir, []*spec.API{algod, indexer})
}

// generate generates the v2 client from apis, algod before indexer. Only the snapshot test passes
// a single API.
func generate(sdkDir string, apis []*spec.API) error {
	// Both APIs write to model, so a model in both gets one definition, from algod first. Where
	// the specs disagree on a field's type, indexer's is kept: the SDK's shared models were
	// generated from indexer, and algod's format uint64 would turn their Long fields into
	// BigInteger.
	apis = spec.ShareModels(apis, spec.LastType)
	modelDir := javaDir(sdkDir, "model")
	enumsPath := filepath.Join(modelDir, "Enums.java")
	enums, err := loadJavaEnums(enumsPath)
	if err != nil {
		return err
	}

	if err := javaClean(modelDir); err != nil {
		return err
	}
	for _, api := range apis {
		if err := javaClean(javaDir(sdkDir, api.Name)); err != nil {
			return err
		}
	}

	files := map[string]string{}
	for i, api := range apis {
		// An enum documented by algod keeps algod's documentation.
		if i > 0 {
			enums.lockDocs()
		}
		g := &javaGen{
			api:      javaAPIFor(api),
			pkg:      api.Name,
			modelDir: modelDir,
			queryDir: javaDir(sdkDir, api.Name),
			client:   javaDir(sdkDir, "common", javaAPIFor(api).clientName+".java"),
			enums:    enums,
			files:    files,
		}
		if err := g.generate(api); err != nil {
			return fmt.Errorf("%s: %w", api.Name, err)
		}
	}
	files[enumsPath] = enums.file()

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(files[p]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func javaClean(dir string) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || javaHandWritten[e.Name()] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// javaGen generates the code of one API. Files are collected in files, by path.
type javaGen struct {
	api      javaAPI
	pkg      string
	modelDir string
	queryDir string
	client   string
	enums    *javaEnums
	files    map[string]string

	// pending is the model whose file the Java generator had not yet written. Its enums are
	// recorded when it is written, which affects the merged enum documentation.
	pending *spec.StructDef
}

func (g *javaGen) generate(api *spec.API) error {
	// Schemas are processed in name order, enums and models interleaved, then responses, then
	// queries. A model is written when the next one starts, and the last one at the end.
	var schemaModels, responseModels []spec.StructDef
	for _, m := range api.Models {
		if m.FromResponse {
			responseModels = append(responseModels, m)
		} else {
			schemaModels = append(schemaModels, m)
		}
	}
	enums := api.EnumSchemas
	for len(enums) > 0 || len(schemaModels) > 0 {
		if len(enums) > 0 && (len(schemaModels) == 0 || enums[0].PropertyName < schemaModels[0].Name) {
			jt, err := javaTypeOf(&enums[0])
			if err != nil {
				return fmt.Errorf("enum %s: %w", enums[0].PropertyName, err)
			}
			if jt.is("enum") {
				g.enums.store(enums[0].PropertyName, enums[0].Doc, jt.enumValues)
			}
			enums = enums[1:]
			continue
		}
		if err := g.startModel(&schemaModels[0]); err != nil {
			return err
		}
		schemaModels = schemaModels[1:]
	}
	for i := range responseModels {
		if err := g.startModel(&responseModels[i]); err != nil {
			return err
		}
	}

	var imports, entries strings.Builder
	for _, qd := range api.Queries {
		if err := g.writeQuery(qd, &imports, &entries); err != nil {
			return err
		}
	}
	if err := g.startModel(nil); err != nil {
		return err
	}
	g.files[g.client] = g.clientFile(imports.String(), entries.String())
	return nil
}

func (g *javaGen) startModel(def *spec.StructDef) error {
	if g.pending != nil {
		if err := g.writeModel(*g.pending); err != nil {
			return err
		}
	}
	g.pending = def
	return nil
}

// jtype is a property's or parameter's Java type, as OpenApiParser.getType describes it.
type jtype struct {
	// name is the Java type, such as "Long" or "List<Address>".
	name string
	// raw is the generator's type tag, such as "binary", "address", or "time".
	raw string
	// kinds lists the type's flags: "enum", "array", and "getterSetter".
	kinds      []string
	enumValues []string
}

func (t jtype) is(kind string) bool { return spec.Contains(t.kinds, kind) }

// javaTypeOf follows OpenApiParser.getType of the Java generator, with asObject set. It fails on
// a definition without a type, which would otherwise produce a declaration without one.
func javaTypeOf(td *spec.TypeDef) (jtype, error) {
	if td.Enum != nil {
		return jtype{name: "Enums." + javaCamel(td.PropertyName, true), raw: td.Type, kinds: []string{"enum"}, enumValues: td.Enum}, nil
	}
	if td.Type == "" && td.RefType != "" {
		return jtype{name: td.RefType, raw: td.RefType}, nil
	}
	switch td.EffectiveFormat {
	case "uint64":
		return jtype{name: "java.math.BigInteger", raw: td.Type}, nil
	case "RFC3339 String":
		return jtype{name: "Date", raw: "time"}, nil
	case "Address":
		return jtype{name: "Address", raw: "address", kinds: []string{"getterSetter"}}, nil
	case "SignedTransaction":
		return jtype{name: "SignedTransaction", raw: "SignedTransaction"}, nil
	case "binary", "byte", "base64", "digest", "TEALProgram":
		if td.Type == "array" {
			raw := td.ArrayType
			if td.EffectiveFormat == "byte" {
				raw = "byte"
			}
			return jtype{name: "", raw: raw, kinds: []string{"getterSetter", "array"}}, nil
		}
		return jtype{name: "byte[]", raw: "binary", kinds: []string{"getterSetter"}}, nil
	case "BlockCertificate", "BlockHeader":
		return jtype{name: "HashMap<String,Object>", raw: td.Type}, nil
	}
	switch td.Type {
	case "integer":
		return jtype{name: "Long", raw: td.Type}, nil
	case "object":
		return jtype{name: "HashMap<String,Object>", raw: td.Type}, nil
	case "string":
		return jtype{name: "String", raw: td.Type}, nil
	case "boolean":
		return jtype{name: "Boolean", raw: td.Type}, nil
	case "array":
		if td.Items == nil {
			return jtype{name: "List<>", raw: "", kinds: []string{"array"}}, nil
		}
		inner, err := javaTypeOf(td.Items)
		if err != nil {
			return jtype{}, err
		}
		t := jtype{name: "List<" + inner.name + ">", raw: inner.raw, kinds: []string{"array"}}
		if inner.is("getterSetter") {
			t.kinds = append(t.kinds, "getterSetter")
		}
		if strings.HasPrefix(inner.name, "Enums") {
			t.kinds = append(t.kinds, "enum")
			t.enumValues = td.Items.Enum
		}
		return t, nil
	}
	if td.Type == "" {
		return jtype{}, fmt.Errorf("unhandled type for %q: ref=%q type=%q arrayType=%q format=%q algorandFormat=%q",
			td.PropertyName, td.RefType, td.Type, td.ArrayType, td.Format, td.AlgorandFormat)
	}
	return jtype{name: td.Type, raw: td.Type}, nil
}

// javaCamel ports Tools.getCamelCase: it removes hyphens and capitalizes the letter after each.
// firstCap capitalizes the first letter; otherwise the first letter is lowered.
func javaCamel(name string, firstCap bool) string {
	var b strings.Builder
	capNext := firstCap
	for i, r := range name {
		switch {
		case r == '-':
			capNext = true
		case capNext:
			b.WriteString(strings.ToUpper(string(r)))
			capNext = false
		case !firstCap && i == 0:
			b.WriteString(strings.ToLower(string(r)))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// javaComment ports Tools.formatComment. full selects a complete /** */ block; otherwise the
// lines continue an enclosing comment.
func javaComment(comment, tab string, full bool) string {
	if comment == "" {
		return ""
	}
	var b strings.Builder
	if full {
		b.WriteString(tab + "/**\n" + tab + " *")
	} else {
		b.WriteString(tab + " *")
	}
	comment = strings.ReplaceAll(comment, `\[`, "(")
	comment = strings.ReplaceAll(comment, `\]`, ")")
	comment = strings.ReplaceAll(comment, "\n", " __NEWLINE__ ")
	line := 0
	for _, tok := range strings.FieldsFunc(comment, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
	}) {
		if tok == "__NEWLINE__" {
			if line != 0 {
				line = 0
				b.WriteString("\n" + tab + " *")
			}
			continue
		}
		n := spec.UTF16Len(tok)
		if line+n > 80 {
			line = 0
			b.WriteString("\n" + tab + " *")
		}
		b.WriteString(" " + strings.ReplaceAll(tok, "*", " "))
		line += n + 1
	}
	if full {
		b.WriteString("\n" + tab + " */\n")
	}
	return b.String()
}

// javaImports collects import statements, grouped by their first package component.
type javaImports map[string]map[string]bool

func (im javaImports) add(imp string) {
	key := imp[:strings.IndexByte(imp, '.')]
	if im[key] == nil {
		im[key] = map[string]bool{}
	}
	im[key][imp] = true
}

// String ports Tools.getImports.
func (im javaImports) String() string {
	var b strings.Builder
	group := func(key string) {
		names := make([]string, 0, len(im[key]))
		for n := range im[key] {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			b.WriteString("import " + n + ";\n")
		}
	}
	if im["java"] != nil {
		group("java")
		if im["org"] != nil || im["com"] != nil {
			b.WriteString("\n")
		}
	}
	if im["org"] != nil {
		group("org")
		if im["com"] != nil {
			b.WriteString("\n")
		}
	}
	group("com")
	b.WriteString("\n")
	return b.String()
}

// setImportOf ports JavaGenerator.setImportOf.
func (im javaImports) setImportOf(t jtype, forModel bool) {
	if t.is("array") {
		if forModel {
			im.add("java.util.ArrayList")
		}
		im.add("java.util.List")
	}
	if t.is("enum") {
		if !forModel {
			im.add(javaModelPackage + ".Enums")
		}
		return
	}
	switch t.raw {
	case "object":
		if t.name == "HashMap<String,Object>" {
			im.add("java.util.HashMap")
		}
	case "SignedTransaction":
		im.add("com.algorand.algosdk.transaction.SignedTransaction")
	case "time":
		im.add("java.util.Date")
		im.add(javaBasePackage + ".common.Utils")
	}
	if t.raw == "binary" || t.raw == "byte" {
		im.add("com.algorand.algosdk.util.Encoder")
		return
	}
	if strings.EqualFold(t.name, "Address") || strings.EqualFold(t.name, "List<Address>") {
		if forModel {
			im.add("java.security.NoSuchAlgorithmException")
		}
		im.add("com.algorand.algosdk.crypto.Address")
	}
}

// writeModel ports JavaModelWriter. A model without properties gets no file.
func (g *javaGen) writeModel(def spec.StructDef) error {
	if len(def.Props) == 0 {
		return nil
	}
	className := javaCamel(def.Name, true)
	imports := javaImports{}
	imports.add("java.util.Objects")
	imports.add(javaBasePackage + ".common.PathResponse")
	imports.add("com.fasterxml.jackson.annotation.JsonProperty")

	var b strings.Builder
	if def.HasDoc {
		b.WriteString(javaComment(def.Doc, "", true))
	}
	b.WriteString("public class " + className + " extends PathResponse {\n\n")

	// Properties are ordered by Java name; a later property replaces one with the same name.
	byName := map[string]spec.TypeDef{}
	for _, p := range def.Props {
		byName[javaCamel(p.PropertyName, false)] = p
	}
	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, n := range names {
		p := byName[n]
		t, err := javaTypeOf(&p)
		if err != nil {
			return fmt.Errorf("model %s: %w", def.Name, err)
		}
		imports.setImportOf(t, true)
		b.WriteString(javaComment(p.Doc, javaTab, true))
		if err := g.writeProperty(&b, imports, p, t); err != nil {
			return fmt.Errorf("model %s: %w", def.Name, err)
		}
		b.WriteString("\n")
	}

	b.WriteString("    @Override\n" +
		"    public boolean equals(Object o) {\n" +
		"\n" +
		"        if (this == o) return true;\n" +
		"        if (o == null) return false;\n" +
		"\n")
	b.WriteString("        " + className + " other = (" + className + ") o;\n")
	for _, n := range names {
		jn := javaCamel(n, false)
		b.WriteString("        if (!Objects.deepEquals(this." + jn + ", other." + jn + ")) return false;\n")
	}
	b.WriteString("\n        return true;\n    }\n}\n")

	g.files[filepath.Join(g.modelDir, className+".java")] = "package " + javaModelPackage + ";\n\n" + imports.String() + b.String()
	return nil
}

// writeProperty ports JavaModelWriter.getPropertyWithJsonSetter.
func (g *javaGen) writeProperty(b *strings.Builder, imports javaImports, p spec.TypeDef, t jtype) error {
	prop := p.PropertyName
	name := javaCamel(prop, false)
	if t.is("getterSetter") {
		imports.setImportOf(t, true)
		switch {
		case strings.EqualFold(t.name, "Address"):
			b.WriteString(javaTab + "@JsonProperty(\"" + prop + "\")\n" +
				"    public void " + name + "(String " + name + ") throws NoSuchAlgorithmException {\n" +
				"        this." + name + " = new Address(" + name + ");\n" +
				"    }\n" +
				"    @JsonProperty(\"" + prop + "\")\n" +
				"    public String " + name + "() throws NoSuchAlgorithmException {\n" +
				"        if (this." + name + " != null) {\n" +
				"            return this." + name + ".encodeAsString();\n" +
				"        } else {\n" +
				"            return null;\n" +
				"        }\n" +
				"    }\n" +
				"    public Address " + name + ";\n")
		case strings.EqualFold(t.name, "List<Address>"):
			// The setter's name is "accounts" for every property, as in the Java generator.
			b.WriteString("    @JsonProperty(\"" + prop + "\")\n" +
				"    public void accounts(List<String> " + name + ") throws NoSuchAlgorithmException {\n" +
				"        this." + name + " = new ArrayList<Address>();\n" +
				"        for (String val : " + name + ") {\n" +
				"            this." + name + ".add(new Address(val));\n" +
				"        }\n" +
				"    }\n" +
				"    @JsonProperty(\"" + prop + "\")\n" +
				"    public List<String> " + name + "() throws NoSuchAlgorithmException {\n" +
				"        ArrayList<String> ret = new ArrayList<String>();\n" +
				"        for (Address val : this." + name + ") {\n" +
				"            ret.add(val.encodeAsString());\n" +
				"        }\n" +
				"        return ret;\n" +
				"    }\n" +
				"    public List<Address> " + name + " = new ArrayList<Address>();\n")
		}
		if t.raw == "binary" || t.raw == "byte" {
			if t.name == "byte[]" {
				b.WriteString("    @JsonProperty(\"" + prop + "\")\n" +
					"    public void " + name + "(String base64Encoded) {\n" +
					"        this." + name + " = Encoder.decodeFromBase64(base64Encoded);\n" +
					"    }\n" +
					"    public String " + name + "() {\n" +
					"        return Encoder.encodeToBase64(this." + name + ");\n" +
					"    }\n" +
					"    public byte[] " + name + ";\n")
				return nil
			}
			imports.add("com.fasterxml.jackson.annotation.JsonIgnore")
			b.WriteString("    @JsonProperty(\"" + prop + "\")\n" +
				"    public List<byte[]> " + name + " = new ArrayList<byte[]>();\n" +
				"    @JsonIgnore\n" +
				"    public void " + name + "(List<String> base64Encoded) {\n" +
				"        this." + name + " = new ArrayList<byte[]>();\n" +
				"        for (String val : base64Encoded) {\n" +
				"            this." + name + ".add(Encoder.decodeFromBase64(val));\n" +
				"        }\n" +
				"    }\n" +
				"    @JsonIgnore\n" +
				"    public List<String> " + name + "() {\n" +
				"        ArrayList<String> ret = new ArrayList<String>();\n" +
				"        for (byte[] val : this." + name + ") {\n" +
				"            ret.add(Encoder.encodeToBase64(val));\n" +
				"        }\n" +
				"        return ret; \n" +
				"    }\n")
		}
		return nil
	}
	if t.is("enum") {
		g.enums.store(p.PropertyName, p.Doc, t.enumValues)
	}
	b.WriteString(javaTab + "@JsonProperty(\"" + prop + "\")\n")
	b.WriteString(javaTab + "public " + t.name + " " + name)
	if t.is("array") {
		b.WriteString(" = new Array" + t.name + "()")
	}
	b.WriteString(";\n")
	return nil
}

// javaParam is a query parameter with its location.
type javaParam struct {
	spec.TypeDef
	inQuery, inPath, inBody bool
}

// writeQuery ports JavaQueryWriter. It appends the query's client method to entries and its
// import to imports.
func (g *javaGen) writeQuery(qd spec.QueryDef, clientImports, entries *strings.Builder) error {
	className := javaCamel(qd.Name, true)
	discAndPath := qd.Description + "\n" + qd.Path

	imports := javaImports{}
	for _, c := range []string{"Client", "HttpMethod", "Query", "QueryData", "Response"} {
		imports.add(javaBasePackage + ".common." + c)
	}
	if rt := strings.ToLower(qd.ReturnType); rt != "integer" && rt != "string" {
		imports.add(javaModelPackage + "." + qd.ReturnType)
	}

	entries.WriteString(javaComment(discAndPath, javaTab, true))
	entries.WriteString("    public " + className + " " + qd.Name + "(")

	var params []javaParam
	for _, p := range qd.QueryParams {
		params = append(params, javaParam{TypeDef: p, inQuery: true})
	}
	for _, p := range qd.PathParams {
		params = append(params, javaParam{TypeDef: p, inPath: true})
	}
	for _, p := range qd.BodyParams {
		params = append(params, javaParam{TypeDef: p, inBody: true})
	}
	sort.Slice(params, func(i, j int) bool { return params[i].PropertyName < params[j].PropertyName })

	var decls, builders, ctorHeader, ctorBody, checks, entryArgs strings.Builder
	var ctorComments []string
	pAdded, formatMsgpack := false, false
	for _, p := range params {
		t, err := javaTypeOf(&p.TypeDef)
		if err != nil {
			return fmt.Errorf("query %s: %w", className, err)
		}
		name := javaCamel(p.PropertyName, false)
		if t.name == "Enums.Format" {
			// The format parameter is not exposed. Queries other than these request msgpack.
			if className != "AccountInformation" && className != "AccountApplicationInformation" && className != "AccountAssetInformation" {
				formatMsgpack = true
			}
			continue
		}
		if !(t.raw == "binary" && p.inBody) {
			imports.setImportOf(t, false)
		}
		if p.inPath {
			if t.is("enum") {
				return fmt.Errorf("query %s: enum path parameter %s is not supported", qd.Name, p.PropertyName)
			}
			decls.WriteString(javaTab + "private " + t.name + " " + name + ";\n")
			ctorComments = append(ctorComments, javaComment("@param "+name+" "+p.Doc, javaTab, false))
			ctorHeader.WriteString(", " + t.name + " " + name)
			ctorBody.WriteString("        this." + name + " = " + name + ";\n")
			if pAdded {
				entries.WriteString(",\n            ")
			}
			entries.WriteString(t.name + " " + name)
			entryArgs.WriteString(", " + name)
			pAdded = true
		} else {
			exception := ""
			if p.inBody && t.name == "DryrunRequest" {
				exception = "JsonProcessingException"
			}
			desc := p.Doc
			if exception != "" {
				desc += "\n@throws " + exception
			}
			builders.WriteString(javaComment(desc, javaTab, true))
			if t.is("enum") {
				g.enums.store(p.PropertyName, p.Doc, t.enumValues)
			}
			throws := ""
			if exception != "" {
				throws = "throws " + exception + " "
			}
			builders.WriteString(javaTab + "public " + className + " " + name + "(" + t.name + " " + name + ") " + throws + "{\n")
			var value string
			switch {
			case t.is("array"):
				value = "StringUtils.join(" + name + ", \",\")"
				imports.add("org.apache.commons.lang3.StringUtils")
			case t.name == "Date":
				value = "Utils.getDateString(" + name + ")"
			case t.name == "byte[]":
				value = "Encoder.encodeToBase64(" + name + ")"
			default:
				value = "String.valueOf(" + name + ")"
			}
			if p.inBody {
				body := name
				switch t.name {
				case "DryrunRequest":
					imports.add("com.algorand.algosdk.util.Encoder")
					imports.add(javaModelPackage + ".DryrunRequest")
					imports.add("com.fasterxml.jackson.core.JsonProcessingException")
					body = "Encoder.encodeToMsgPack(" + name + ")"
				case "SimulateRequest":
					imports.add(javaModelPackage + ".SimulateRequest")
				}
				builders.WriteString(javaTab + javaTab + "addToBody(" + body + ");\n")
			} else {
				builders.WriteString(javaTab + javaTab + "addQuery(\"" + p.PropertyName + "\", " + value + ");\n")
			}
			builders.WriteString(javaTab + javaTab + "return this;\n" + javaTab + "}\n\n")
		}
		if p.Required {
			switch {
			case p.inBody:
				checks.WriteString("        if (qd.bodySegments.isEmpty()) {\n")
			case p.inQuery:
				checks.WriteString("        if (!qd.queries.containsKey(\"" + name + "\")) {\n")
			case p.inPath:
				checks.WriteString("        if (this." + name + " == null) {\n")
			}
			checks.WriteString("            throw new RuntimeException(\"" + p.PropertyName + " is not set. It is a required parameter.\");\n        }\n")
		}
	}

	clientImports.WriteString("import " + javaBasePackage + "." + g.pkg + "." + className + ";\n")
	entries.WriteString(") {\n")
	entries.WriteString("        return new " + className + "((Client) this" + entryArgs.String() + ");\n    }\n\n")

	var b strings.Builder
	b.WriteString("package " + javaBasePackage + "." + g.pkg + ";\n\n")
	b.WriteString(imports.String())
	b.WriteString("\n")
	b.WriteString(javaComment(discAndPath, "", true))
	b.WriteString("public class " + className + " extends Query {\n\n")
	b.WriteString(decls.String())
	if decls.Len() > 0 {
		b.WriteString("\n")
	}
	if len(ctorComments) > 0 {
		b.WriteString("    /**")
		for _, c := range ctorComments {
			b.WriteString("\n" + c)
		}
		b.WriteString("\n     */\n")
	}
	b.WriteString("    public " + className + "(Client client" + ctorHeader.String() + ") {\n        super(client, new HttpMethod(\"" + qd.Method + "\"));\n")
	if formatMsgpack {
		b.WriteString("        addQuery(\"format\", \"msgpack\");\n")
	}
	b.WriteString(ctorBody.String())
	b.WriteString("    }\n\n")
	b.WriteString(builders.String())
	b.WriteString(javaExecuteMethods(qd.ReturnType))
	b.WriteString("    protected QueryData getRequestString() {\n")
	b.WriteString(checks.String())
	for _, part := range strings.Split(qd.Path, "/") {
		if part == "" {
			continue
		}
		seg := "\"" + part + "\""
		if part[0] == '{' {
			seg = javaCamel(part[1:len(part)-1], false)
		}
		b.WriteString("        addPathSegment(String.valueOf(" + seg + "));\n")
	}
	b.WriteString("\n        return qd;\n    }")
	b.WriteString("\n}\n")
	g.files[filepath.Join(g.queryDir, className+".java")] = b.String()
	return nil
}

func javaExecuteMethods(returnType string) string {
	return "   /**\n" +
		"    * Execute the query.\n" +
		"    * @return the query response object.\n" +
		"    * @throws Exception\n" +
		"    */\n" +
		"    @Override\n" +
		"    public Response<" + returnType + "> execute() throws Exception {\n" +
		"        Response<" + returnType + "> resp = baseExecute();\n" +
		"        resp.setValueType(" + returnType + ".class);\n" +
		"        return resp;\n" +
		"    }\n\n" +
		"   /**\n" +
		"    * Execute the query with custom headers, there must be an equal number of keys and values\n" +
		"    * or else an error will be generated.\n" +
		"    * @param headers an array of header keys\n" +
		"    * @param values an array of header values\n" +
		"    * @return the query response object.\n" +
		"    * @throws Exception\n" +
		"    */\n" +
		"    @Override\n" +
		"    public Response<" + returnType + "> execute(String[] headers, String[] values) throws Exception {\n" +
		"        Response<" + returnType + "> resp = baseExecute(headers, values);\n" +
		"        resp.setValueType(" + returnType + ".class);\n" +
		"        return resp;\n" +
		"    }\n\n"
}

// clientFile ports JavaGenerator.generateClientFile.
func (g *javaGen) clientFile(imports, entries string) string {
	name, token := g.api.clientName, g.api.tokenName
	var b strings.Builder
	b.WriteString("package " + javaBasePackage + ".common;\n\n")
	b.WriteString(imports)
	b.WriteString("import com.algorand.algosdk.crypto.Address;")
	b.WriteString("\n\n")
	b.WriteString("public class " + name + " extends Client {\n\n")
	b.WriteString("    /**\n" +
		"     * Construct an " + name + " for communicating with the REST API.\n" +
		"     * @param host using a URI format. If the scheme is not supplied the client will use HTTP.\n" +
		"     * @param port REST server port.\n" +
		"     * @param token authentication token.\n" +
		"     */\n" +
		"    public " + name + "(String host, int port, String token) {\n" +
		"        super(host, port, token, \"" + token + "\");\n" +
		"    }\n")
	if g.api.tokenOptional {
		b.WriteString("\n    /**\n" +
			"     * Construct an " + name + " for communicating with the REST API.\n" +
			"     * @param host using a URI format. If the scheme is not supplied the client will use HTTP.\n" +
			"     * @param port REST server port.\n" +
			"     */\n" +
			"    public " + name + "(String host, int port) {\n" +
			"        super(host, port, \"\", \"" + token + "\");\n" +
			"    }\n")
	}
	b.WriteString("\n    /**\n" +
		"     * Construct an " + name + " with custom token key for communicating with the REST API.\n" +
		"     * @param host using a URI format. If the scheme is not supplied the client will use HTTP.\n" +
		"     * @param port REST server port.\n" +
		"     * @param token authentication token.\n" +
		"     * @param tokenKey authentication token key.\n" +
		"     */\n" +
		"    public " + name + "(String host, int port, String token, String tokenKey) {\n" +
		"        super(host, port, token, tokenKey);\n" +
		"    }\n\n")
	b.WriteString(entries)
	b.WriteString("}\n")
	return b.String()
}

// javaEnums accumulates the enums of Enums.java, by Java name.
type javaEnums struct {
	m map[string]*javaEnum
}

type javaEnum struct {
	doc    string
	values []string
	// locked keeps doc when the enum is stored again.
	locked bool
}

var (
	javaEnumRE      = regexp.MustCompile(`(?s)public enum (\w+)\s*\{([^}]*?)@JsonProperty\(""\) UNKNOWN`)
	javaEnumValueRE = regexp.MustCompile(`@JsonProperty\("([^"]+)"\)\s+\w+\("[^"]+"\)`)
)

// loadJavaEnums reads the enums of an existing Enums.java, whose values are kept when it is
// regenerated, as the Java generator did. Documentation is not kept.
func loadJavaEnums(path string) (*javaEnums, error) {
	e := &javaEnums{m: map[string]*javaEnum{}}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return e, nil
	}
	if err != nil {
		return nil, err
	}
	for _, m := range javaEnumRE.FindAllStringSubmatch(string(data), -1) {
		if e.m[m[1]] != nil {
			continue
		}
		var values []string
		for _, v := range javaEnumValueRE.FindAllStringSubmatch(m[2], -1) {
			values = append(values, v[1])
		}
		if len(values) > 0 {
			e.m[m[1]] = &javaEnum{values: values}
		}
	}
	return e, nil
}

// store records an enum named after propName, adding values that it does not have yet. The
// documentation replaces any earlier one unless it is locked.
func (e *javaEnums) store(propName, doc string, values []string) {
	name := javaCamel(propName, true)
	en := e.m[name]
	if en == nil {
		en = &javaEnum{}
		e.m[name] = en
	}
	if !en.locked {
		en.doc = doc
	}
	for _, v := range values {
		if !spec.Contains(en.values, v) {
			en.values = append(en.values, v)
		}
	}
}

// lockDocs keeps the documentation of every documented enum.
func (e *javaEnums) lockDocs() {
	for _, en := range e.m {
		en.locked = en.doc != ""
	}
}

func (e *javaEnums) file() string {
	names := make([]string, 0, len(e.m))
	for n := range e.m {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("package " + javaModelPackage + ";\n\n")
	b.WriteString("import com.fasterxml.jackson.annotation.JsonCreator;\n")
	b.WriteString("import com.fasterxml.jackson.annotation.JsonProperty;\n\n")
	b.WriteString("public class Enums {\n\n")
	for _, n := range names {
		b.WriteString(javaEnumDefinition(n, e.m[n]))
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// javaEnumDefinition ports JavaGenerator.buildEnumDefinition.
func javaEnumDefinition(name string, en *javaEnum) string {
	const t, t2, t3, t4 = javaTab, javaTab + javaTab, javaTab + javaTab + javaTab, javaTab + javaTab + javaTab + javaTab
	var b strings.Builder
	b.WriteString(javaComment(en.doc, t, true))
	b.WriteString(t + "public enum " + name + " {\n")
	for _, v := range en.values {
		b.WriteString(t2 + "@JsonProperty(\"" + v + "\") " + strings.ToUpper(javaCamel(v, true)) + "(\"" + v + "\"),\n")
	}
	b.WriteString(t2 + "@JsonProperty(\"\") UNKNOWN(\"\");\n\n")
	b.WriteString(t2 + "final String serializedName;\n")
	b.WriteString(t2 + name + "(String name) {\n")
	b.WriteString(t3 + "this.serializedName = name;\n")
	b.WriteString(t2 + "}\n\n")
	b.WriteString(t2 + "@Override\n")
	b.WriteString(t2 + "public String toString() {\n")
	b.WriteString(t3 + "return this.serializedName;\n")
	b.WriteString(t2 + "}\n\n")
	b.WriteString(t2 + "@JsonCreator\n")
	b.WriteString(t2 + "public static " + name + " forValue(String value) {\n")
	b.WriteString(t3 + "for (" + name + " t : values()) {\n")
	b.WriteString(t4 + "if (t.serializedName.equalsIgnoreCase(value)) {\n")
	b.WriteString(t4 + javaTab + "return t;\n")
	b.WriteString(t4 + "}\n")
	b.WriteString(t3 + "}\n")
	b.WriteString(t3 + "return UNKNOWN;\n")
	b.WriteString(t2 + "}\n\n")
	b.WriteString(t + "}\n")
	return b.String()
}
