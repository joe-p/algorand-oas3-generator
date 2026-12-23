package rust

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

const (
	schemaPrefix    = "#/components/schemas/"
	responsePrefix  = "#/components/responses/"
	parameterPrefix = "#/components/parameters/"
)

// field is a field of a struct.
type field struct {
	key  string // the key in the spec, such as "amount" or "snd"
	name string // the Rust identifier, escaped if it is a keyword
	doc  string
	typ  string // the Rust type, without Option
	// optional is true when the field is an Option.
	optional bool
	// zeroIsNone is true for an optional field of a protocol structure marked
	// x-algorand-zero-is-none, whose zero value means that it is unset: it decodes as None, and
	// Some holding the zero value is omitted when encoding, as None is.
	zeroIsNone bool
	// emptyDefault is true for an array or map of a REST model that may be absent, which is
	// empty when absent and omitted when empty, rather than an Option.
	emptyDefault bool
	// embedded is true for a member built from an allOf $ref, whose fields are encoded in the
	// struct's own map, as Go encodes an embedded struct. key is empty.
	embedded bool
	// union is the enum of an x-algorand-exclusive property set, which this optional field holds
	// in place of the set's properties, or nil. key is empty: each case has its own.
	union *unionDecl
	// tagged is the enum of a named x-algorand-tagged union, which this field holds in place of
	// its members, or nil. key is empty.
	tagged *taggedDecl
}

// structDecl is a generated struct, from a schema with properties.
type structDecl struct {
	name string
	doc  string
	// canonical is true for the protocol structures that algod encodes with Algorand's canonical
	// msgpack encoding, such as Block and SignedTransaction: every field may be absent, which
	// means its zero value (its Default), and zero values are omitted when encoding.
	canonical bool
	fields    []field
}

// enumDecl is a generated open string enum: a variant per value, and Unknown for any other.
type enumDecl struct {
	name   string
	doc    string
	values []string
	// variants names each value's variant, from x-enum-varnames or the value itself.
	variants []string
	// docs documents each value, from x-enum-descriptions, or is empty.
	docs []string
}

// intEnumDecl is a generated open integer enum, from an integer schema with enum and
// x-enum-varnames, such as OnCompletion: a variant per value, and Unknown for any other.
type intEnumDecl struct {
	name    string
	doc     string
	rawType string // the Rust integer type, such as "u64"
	cases   []intEnumCase
}

// intEnumCase is a named value of an intEnumDecl.
type intEnumCase struct {
	name    string // the name in x-enum-varnames, such as "NoOp"
	variant string // the Rust variant name, such as "NoOp"
	value   string // the value, such as "0"
	doc     string // from x-enum-descriptions
}

// unionDecl is a generated enum from x-algorand-exclusive: the properties of a protocol
// structure of which a valid one sets at most one, such as SignedTransaction's signatures. Each
// case holds one property's value and is encoded under that property's key.
type unionDecl struct {
	name string
	doc  string
	// kind is the string enum whose values are the cases' keys, such as SigType.
	kind  string
	cases []unionCase
}

// unionCase is a case of a unionDecl.
type unionCase struct {
	key  string // the property's key, a value of the kind enum, such as "msig"
	name string // the Rust variant name, such as "Msig"
	// kindVariant is the kind enum's variant for key, such as "Msig".
	kindVariant string
	typ         string // the Rust type of the property
	doc         string // the kind enum's x-enum-descriptions entry, or the property's description
}

// taggedDecl is a generated enum from x-algorand-tagged: the part of a protocol structure whose
// tag property, which references an enum, decides which of its other properties or allOf parts it
// uses. Without a name it is the whole structure, such as ValueDelta; with one, it is a field of
// the structure's struct, such as Transaction's fields. It has a case for each of the tag enum's
// values, holding the property or part that value uses, if any, and an Unknown case for any other
// tag, holding the tag and the map's other entries as they were decoded (raw), so that a tag
// added later, with fields of its own, encodes again unchanged.
type taggedDecl struct {
	name string
	doc  string
	// tag is the member that holds the tag, such as ValueDelta's "at".
	tag field
	// members are the allOf parts that the variants use, as embedded fields, in allOf order, then
	// the properties, the tag among them, in key order.
	members []field
	// rawExcluded lists the keys that the Unknown case's raw entries leave out: the tag, and the keys
	// of the struct's members outside the union, which decode them.
	rawExcluded []string
	variants    []taggedVariant
	// standalone is true when the union is the schema itself, without a name, rather than a
	// field of the schema's struct; it then implements Wire.
	standalone bool
	// tagCopy is true when the tag's type is Copy, an integer enum.
	tagCopy bool
}

// taggedVariant is a case of a taggedDecl.
type taggedVariant struct {
	name       string // the Rust variant name, such as "SetBytes"
	doc        string // the tag enum's x-enum-descriptions entry
	tagVariant string // the tag enum's variant, such as "SetBytes"
	// member indexes the member that the case holds, or is -1 for a case that holds none.
	member int
	// unused indexes the members that the case does not use, apart from the tag.
	unused []int
	// zeroTag is true when the case's tag is the tag's zero value, "" or 0.
	zeroTag bool
}

// hasEmbedded reports whether one of d's members is an allOf part.
func (d *taggedDecl) hasEmbedded() bool {
	for _, m := range d.members {
		if m.embedded {
			return true
		}
	}
	return false
}

// rawMember is the name of the field of a taggedDecl's Unknown case that holds the map's entries
// other than the tag.
const rawMember = "raw"

type decl interface{ declName() string }

func (d *structDecl) declName() string  { return d.name }
func (d *enumDecl) declName() string    { return d.name }
func (d *intEnumDecl) declName() string { return d.name }
func (d *unionDecl) declName() string   { return d.name }
func (d *taggedDecl) declName() string  { return d.name }

// param is a parameter of an operation.
type param struct {
	name     string // the name in the spec
	ident    string // the Rust argument or field name
	doc      string
	typ      string // the Rust type, without Option
	required bool
}

// resultKind is how an operation's response body is returned.
type resultKind int

const (
	resultVoid resultKind = iota
	// resultModel decodes the body as JSON or msgpack.
	resultModel
	// resultData returns the body as bytes.
	resultData
	// resultText returns the body as a string.
	resultText
)

// operation is a client method.
type operation struct {
	method string // the HTTP method, such as "GET"
	path   string
	name   string // the Rust method name
	doc    string

	pathParams  []param
	queryParams []param
	body        *param
	// bodyContentType is the media type of the body.
	bodyContentType string
	// bodyRaw is true when the body is the parameter's bytes rather than an encoded model.
	bodyRaw bool
	// paramsStruct names the struct of the operation's optional parameters, which the method
	// takes as its last argument, or is "" when it has none. Rust has no default arguments.
	paramsStruct string

	result     string // the Rust result type, or "" for none
	resultKind resultKind
	// msgpack is true when the response is requested and decoded as msgpack.
	msgpack bool
	// formatParam is true when the operation takes the format query parameter, which the client
	// sets itself.
	formatParam bool
}

// optionalParams returns the parameters that the operation's params struct holds.
func (o *operation) optionalParams() []param {
	var out []param
	for _, p := range o.queryParams {
		if !p.required {
			out = append(out, p)
		}
	}
	if o.body != nil && !o.body.required {
		out = append(out, *o.body)
	}
	return out
}

// api is the generated form of one spec.
type api struct {
	name       string // "algod" or "indexer"
	namespace  string // "Algod"
	client     string // "AlgodClient"
	authHeader string
	doc        string
	decls      map[string]decl
	// protocol holds the declarations of the protocol crate: the schemas marked
	// x-algorand-consensus and everything they reference. The API's crate uses them from there.
	protocol map[string]decl
	ops      []operation
}

// protocolRoots returns the component schemas marked x-algorand-consensus: the structures fixed by
// consensus, whose encoding can only gain fields. The protocol crate declares them and every
// schema they reference. A node's own structures, such as LedgerStateDelta, are not marked and
// stay in the API's crate.
func protocolRoots(root *spec.Obj) []string {
	schemas := root.Obj("components").Obj("schemas")
	var names []string
	for _, name := range schemas.Keys {
		if schemas.Obj(name).Get("x-algorand-consensus") == true {
			names = append(names, name)
		}
	}
	return names
}

// builder builds an api from a normalized document. Models are generated only for the schemas
// and responses that the included operations use.
type builder struct {
	root *spec.Obj
	api  *api
	// sources records what each top-level declaration was built from, so that two sources that
	// would get the same name are an error instead of one silently replacing the other.
	sources map[string]string
	// canonical holds the component schemas encoded with Algorand's canonical msgpack encoding:
	// those with x-algorand-format and everything they reference.
	canonical map[string]bool
	// protocol holds the component schemas declared in the protocol crate.
	protocol map[string]bool
}

// site describes where a type is used, which decides the names of inline types and the types of
// map keys.
type site struct {
	// owner is the struct whose inline types are named after it, or nil.
	owner *structDecl
	// path names the property in errors and inline type sources, such as "TxnEvalDelta.ld".
	path string
	// nestedName names an inline object or enum, such as "State" for a property "state". An
	// inline object is declared at the top level as the owner's name followed by nestedName,
	// since Rust has no nested types.
	nestedName string
	// enumFallback names an inline enum whose nestedName another enum has taken. It defaults to
	// the owner's name followed by nestedName.
	enumFallback string
	canonical    bool
	// protocol is true inside a struct of the protocol crate, whose inline types are declared in
	// that crate.
	protocol bool
	// inArray is true for the items of an array; an inline object there is named "...Item".
	inArray bool
	// lossy is true for the items of an array with x-algorand-lossy-json, whose strings hold
	// raw bytes.
	lossy bool
}

func buildAPI(root *spec.Obj, compat spec.Compat) (*api, error) {
	ns := strings.ToUpper(compat.Name[:1]) + compat.Name[1:]
	b := &builder{
		root: root,
		api: &api{
			name:       compat.Name,
			namespace:  ns,
			client:     ns + "Client",
			authHeader: compat.AuthHeader,
			doc:        root.Obj("info").Str("description"),
			decls:      map[string]decl{},
			protocol:   map[string]decl{},
		},
		sources:   map[string]string{},
		canonical: canonicalSchemas(root),
		protocol:  map[string]bool{},
	}
	// The protocol schemas are declared first, so that an enum they share with the API's own
	// models is declared in the protocol crate, where both can use it.
	schemas := root.Obj("components").Obj("schemas")
	roots := protocolRoots(root)
	for _, name := range roots {
		if !schemas.Obj(name).Has("x-algorand-format") {
			// The legacy SDKs keep these structures opaque through the hint; without it they
			// would generate the whole structure as a model.
			return nil, fmt.Errorf("schema %s is marked x-algorand-consensus but has no x-algorand-format", name)
		}
		for n := range referencedSchemas(root, name) {
			b.protocol[n] = true
		}
	}
	for _, name := range roots {
		if err := b.schemaModel(name, schemas.Obj(name)); err != nil {
			return nil, err
		}
	}
	paths := root.Obj("paths")
	for _, path := range paths.Keys {
		item := paths.Obj(path)
		for _, method := range item.Keys {
			op := item.Obj(method)
			if !httpMethods[method] || hasIgnoredTag(op) {
				continue
			}
			o, err := b.operation(path, method, item, op)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", method, path, err)
			}
			b.api.ops = append(b.api.ops, o)
		}
	}
	sort.SliceStable(b.api.ops, func(i, j int) bool { return b.api.ops[i].name < b.api.ops[j].name })
	for i := 1; i < len(b.api.ops); i++ {
		if b.api.ops[i].name == b.api.ops[i-1].name {
			return nil, fmt.Errorf("two operations are named %s", b.api.ops[i].name)
		}
	}
	if err := checkNames(b.api); err != nil {
		return nil, err
	}
	return b.api, checkRecursion(b.api)
}

var httpMethods = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true, "options": true, "head": true, "patch": true,
}

// hasIgnoredTag reports whether an operation is left out of the SDK, as the other SDKs leave out
// private and experimental operations.
func hasIgnoredTag(o *spec.Obj) bool {
	for _, t := range o.Arr("tags") {
		if t == "private" || t == "experimental" {
			return true
		}
	}
	return false
}

// canonicalSchemas returns the component schemas with x-algorand-format and the schemas they
// reference, transitively.
func canonicalSchemas(root *spec.Obj) map[string]bool {
	var names []string
	for _, name := range root.Obj("components").Obj("schemas").Keys {
		if root.Obj("components").Obj("schemas").Obj(name).Has("x-algorand-format") {
			names = append(names, name)
		}
	}
	return referencedSchemas(root, names...)
}

// referencedSchemas returns the named component schemas and the schemas they reference,
// transitively.
func referencedSchemas(root *spec.Obj, names ...string) map[string]bool {
	schemas := root.Obj("components").Obj("schemas")
	out := map[string]bool{}
	var visit func(name string)
	var walk func(node any)
	walk = func(node any) {
		switch n := node.(type) {
		case []any:
			for _, v := range n {
				walk(v)
			}
		case *spec.Obj:
			if ref := n.Str("$ref"); strings.HasPrefix(ref, schemaPrefix) {
				visit(ref[len(schemaPrefix):])
			}
			for _, k := range n.Keys {
				walk(n.Get(k))
			}
		}
	}
	visit = func(name string) {
		if out[name] {
			return
		}
		out[name] = true
		walk(schemas.Obj(name))
	}
	for _, name := range names {
		visit(name)
	}
	return out
}

// addDecl adds a top-level declaration built from source, to the protocol crate if protocol is
// true and to the API's crate otherwise. The two share one set of names, so that the API crate
// can import both without ambiguity. Adding the same source again returns the existing
// declaration.
func (b *builder) addDecl(d decl, source string, protocol bool) (decl, error) {
	name := d.declName()
	if prev, ok := b.sources[name]; ok {
		if prev != source {
			return nil, fmt.Errorf("%s and %s would both generate %s", prev, source, name)
		}
		if existing, ok := b.api.protocol[name]; ok {
			return existing, nil
		}
		if protocol {
			// Protocol schemas are declared first, so this is a bug in the builder.
			return nil, fmt.Errorf("%s is needed by the protocol models but is declared in %s", name, b.api.name)
		}
		return b.api.decls[name], nil
	}
	b.sources[name] = source
	if protocol {
		b.api.protocol[name] = d
	} else {
		b.api.decls[name] = d
	}
	return d, nil
}

// checkSupported rejects schema constructs that the generated types cannot represent.
// normalize has already rewritten nullable references and type lists.
func checkSupported(s *spec.Obj) error {
	for _, k := range []string{"oneOf", "anyOf", "not"} {
		if s.Has(k) {
			return fmt.Errorf("%s is not supported", k)
		}
	}
	for _, v := range s.Arr("allOf") {
		part, ok := v.(*spec.Obj)
		if !ok || part.Str("$ref") == "" && !part.Has("properties") {
			return fmt.Errorf("allOf parts must be a $ref or an object with properties")
		}
		if part.Str("$ref") == "" {
			if err := checkSupported(part); err != nil {
				return err
			}
			if part.Has("allOf") || part.Has("additionalProperties") {
				return fmt.Errorf("an inline allOf part may only declare properties")
			}
		}
	}
	return nil
}

// composed reports whether a schema is an object composed with allOf, rather than a reference
// to another schema wrapped in a single-element allOf.
func composed(s *spec.Obj) bool {
	all := s.Arr("allOf")
	return len(all) > 1 || len(all) == 1 && (schemaRef(s) == "" || s.Has("properties"))
}

// schemaRef returns the $ref of a schema, including one wrapped in a single-element allOf.
func schemaRef(s *spec.Obj) string {
	if ref := s.Str("$ref"); ref != "" {
		return ref
	}
	if all := s.Arr("allOf"); len(all) == 1 && !s.Has("properties") {
		if first, ok := all[0].(*spec.Obj); ok {
			return first.Str("$ref")
		}
	}
	return ""
}

// hasMapValue reports whether a schema is a map with a typed value.
func hasMapValue(s *spec.Obj) bool {
	ap, ok := s.Get("additionalProperties").(*spec.Obj)
	return ok && len(ap.Keys) > 0
}

// resolve returns the Rust type of a schema used at st, declaring the models and enums it
// needs. Every type it returns implements Default, which is its zero value in a protocol
// structure.
func (b *builder) resolve(s *spec.Obj, st site) (string, error) {
	if s == nil {
		return "", fmt.Errorf("missing schema")
	}
	if err := checkSupported(s); err != nil {
		return "", err
	}

	if ref := schemaRef(s); ref != "" {
		if !strings.HasPrefix(ref, schemaPrefix) {
			return "", fmt.Errorf("unsupported $ref %s", ref)
		}
		name := ref[len(schemaPrefix):]
		target, ok := spec.ResolvePointer(b.root, ref).(*spec.Obj)
		if !ok {
			return "", fmt.Errorf("unresolvable $ref %s", ref)
		}
		switch {
		case target.Has("properties") || composed(target):
			if err := b.schemaModel(name, target); err != nil {
				return "", err
			}
			return typeName(name), nil
		case target.Has("enum") && target.Str("type") == "integer":
			return b.intEnum(name, target, b.protocol[name])
		case target.Has("enum"):
			return b.enum(name, "", target, b.protocol[name])
		default:
			// An alias, such as a named array, is used inline.
			return b.resolve(target, st)
		}
	}

	if s.Has("enum") && s.Str("type") == "integer" {
		return b.intEnum(st.nestedName, s, st.protocol)
	}
	if s.Has("enum") {
		if t := s.Str("type"); t != "string" && t != "" {
			return "", fmt.Errorf("enum of type %s is not supported", t)
		}
		fallback := st.enumFallback
		if fallback == "" && st.owner != nil {
			fallback = st.owner.name + st.nestedName
		}
		return b.enum(st.nestedName, fallback, s, st.protocol)
	}

	switch t := s.Str("type"); t {
	case "integer":
		return integerType(s)
	case "number":
		return "f64", nil
	case "boolean":
		return "bool", nil
	case "string":
		switch {
		case s.Get("x-algorand-lossy-json") == true || st.lossy:
			return "ByteString", nil
		case s.Str("x-algorand-format") == "Address":
			return "Address", nil
		case s.Str("x-algorand-format") == "BlockHash":
			return "BlockHash", nil
		case s.Str("x-algorand-format") == "Digest":
			return "Sha512_256Digest", nil
		case s.Str("format") == "byte", s.Str("format") == "binary", s.Str("x-algorand-format") == "base64":
			if n := s.Get("x-algorand-byte-length"); n != nil {
				num, _ := n.(json.Number)
				length, err := strconv.Atoi(string(num))
				if err != nil || length < 1 {
					return "", fmt.Errorf("x-algorand-byte-length %v is not a positive integer", n)
				}
				return fmt.Sprintf("[u8; %d]", length), nil
			}
			return "Bytes", nil
		}
		return "String", nil
	case "array":
		items := s.Obj("items")
		if items == nil {
			return "", fmt.Errorf("array without items")
		}
		ist := st
		ist.inArray = true
		ist.lossy = s.Get("x-algorand-lossy-json") == true
		elem, err := b.resolve(items, ist)
		if err != nil {
			return "", err
		}
		return "Vec<" + elem + ">", nil
	case "object", "":
		switch {
		case s.Has("properties") || composed(s):
			name := st.nestedName
			if st.inArray {
				name += "Item"
			}
			if st.owner != nil {
				name = st.owner.name + name
			}
			d, err := b.structDecl(name, s, s.Str("description"), st.canonical, st.protocol, st.path)
			if err != nil {
				return "", err
			}
			if _, err := b.addDecl(d, "property "+st.path, st.protocol); err != nil {
				return "", err
			}
			return name, nil
		case hasMapValue(s):
			key, err := mapKeyType(s, st.canonical)
			if err != nil {
				return "", err
			}
			vst := st
			vst.inArray, vst.lossy = false, false
			value, err := b.resolve(s.Obj("additionalProperties"), vst)
			if err != nil {
				return "", err
			}
			return "BTreeMap<" + key + ", " + value + ">", nil
		case t == "object":
			// A free-form object.
			return "WireValue", nil
		}
	}
	return "", fmt.Errorf("schema has neither a type nor a $ref")
}

// mapKeyType returns the Rust key type of a map from its x-algorand-key-format, which gives
// the Go key type: JSON object keys are strings, while msgpack keeps the Go type. String keys in
// a protocol structure are Go strings that may hold raw bytes. A map in a protocol structure
// must have the hint, so that a new one cannot get a key type that fails to decode it.
func mapKeyType(s *spec.Obj, canonical bool) (string, error) {
	switch f := s.Str("x-algorand-key-format"); f {
	case "uint64":
		return "u64", nil
	case "string":
		if canonical {
			return "ByteString", nil
		}
		return "String", nil
	case "bytes":
		return "Bytes", nil
	case "object":
		return "WireValue", nil
	case "":
		if canonical {
			return "", fmt.Errorf("map in a protocol structure has no x-algorand-key-format")
		}
		return "String", nil
	default:
		return "", fmt.Errorf("unsupported x-algorand-key-format %q", f)
	}
}

// integerType maps an integer's format to a Rust type. Integers without a format are unsigned,
// as Algorand's are.
func integerType(s *spec.Obj) (string, error) {
	format := s.Str("format")
	if format == "" {
		format = s.Str("x-algorand-format")
	}
	switch format {
	case "", "uint64":
		return "u64", nil
	case "int64":
		return "i64", nil
	case "uint32":
		return "u32", nil
	case "int32":
		return "i32", nil
	case "uint16":
		return "u16", nil
	case "uint8":
		return "u8", nil
	}
	return "", fmt.Errorf("unsupported integer format %q", format)
}

// schemaModel declares the struct of a component schema.
func (b *builder) schemaModel(name string, s *spec.Obj) error {
	source := "schema " + name
	rustName := typeName(name)
	if b.sources[rustName] == source {
		return nil
	}
	if s.Has("x-algorand-tagged") && !s.Obj("x-algorand-tagged").Has("name") {
		d := &taggedDecl{name: rustName}
		if _, err := b.addDecl(d, source, b.protocol[name]); err != nil {
			return err
		}
		if err := b.tagged(d, s); err != nil {
			return fmt.Errorf("schema %s: x-algorand-tagged: %w", name, err)
		}
		return nil
	}
	// Reserve the name before building, so that a recursive reference finds it.
	d := &structDecl{name: rustName}
	if _, err := b.addDecl(d, source, b.protocol[name]); err != nil {
		return err
	}
	built, err := b.structDecl(rustName, s, s.Str("description"), b.canonical[name], b.protocol[name], name)
	if err != nil {
		return fmt.Errorf("schema %s: %w", name, err)
	}
	*d = *built
	return nil
}

// structDecl builds the struct of an object schema. protocol is true for a struct in the
// protocol crate. path names it in errors.
//
// An allOf part that references a schema becomes an embedded member, which holds that schema's
// struct and is encoded in this struct's own map, as Go encodes an embedded struct. The
// properties of inline parts are this struct's own. Embedded members come first, in allOf order,
// followed by the properties sorted by key.
func (b *builder) structDecl(name string, s *spec.Obj, doc string, canonical, protocol bool, path string) (*structDecl, error) {
	if err := checkSupported(s); err != nil {
		return nil, err
	}
	d := &structDecl{name: name, doc: doc, canonical: canonical}
	type property struct {
		p        *spec.Obj
		required bool
	}
	props := map[string]property{}
	// keys records what declares each wire key, so that two members cannot encode the same one.
	keys := map[string]string{}
	addKey := func(key, source string) error {
		if prev, ok := keys[key]; ok {
			return fmt.Errorf("key %s is declared by both %s and %s", key, prev, source)
		}
		keys[key] = source
		return nil
	}
	addProps := func(o *spec.Obj, source string) error {
		required := map[string]bool{}
		for _, r := range o.Arr("required") {
			if k, ok := r.(string); ok {
				required[k] = true
			}
		}
		if p := o.Obj("properties"); p != nil {
			for _, key := range p.Keys {
				if err := addKey(key, source); err != nil {
					return err
				}
				props[key] = property{p.Obj(key), required[key]}
			}
		}
		return nil
	}
	names := map[string]string{}
	addName := func(rustName, source string) error {
		if !validIdent(rustName) {
			return fmt.Errorf("%s would be named %s, which is not an identifier", source, rustName)
		}
		if prev, ok := names[rustName]; ok {
			return fmt.Errorf("%s and %s would both be named %s", prev, source, rustName)
		}
		names[rustName] = source
		return nil
	}

	// A named x-algorand-tagged union is one field, which takes the place of the first of its
	// members: the allOf parts and properties that its variants use, and its tag.
	var tagged *taggedDecl
	var taggedField *field
	var taggedKeys, taggedRefs map[string]bool
	if ext := s.Obj("x-algorand-tagged"); ext != nil {
		if !canonical {
			return nil, fmt.Errorf("x-algorand-tagged: only protocol structures can be tagged unions")
		}
		tagged = &taggedDecl{name: ext.Str("name"), doc: ext.Str("description")}
		if !validTypeName(tagged.name) {
			return nil, fmt.Errorf("x-algorand-tagged: name %q is not a type name", tagged.name)
		}
		taggedKeys, taggedRefs = taggedMembers(ext)
		fieldName := ext.Str("field")
		if fieldName == "" {
			fieldName = tagged.name
		}
		taggedField = &field{name: ident(snake(fieldName)), doc: tagged.doc, typ: tagged.name, tagged: tagged}
		if err := addName(taggedField.name, "x-algorand-tagged "+tagged.name); err != nil {
			return nil, err
		}
	}
	placeTagged := func() {
		if taggedField != nil {
			d.fields = append(d.fields, *taggedField)
			taggedField = nil
		}
	}

	for i, v := range s.Arr("allOf") {
		part := v.(*spec.Obj)
		ref := part.Str("$ref")
		if ref == "" {
			if err := addProps(part, fmt.Sprintf("allOf[%d]", i)); err != nil {
				return nil, err
			}
			continue
		}
		if !strings.HasPrefix(ref, schemaPrefix) {
			return nil, fmt.Errorf("unsupported $ref %s", ref)
		}
		embedded := ref[len(schemaPrefix):]
		target, ok := spec.ResolvePointer(b.root, ref).(*spec.Obj)
		if !ok {
			return nil, fmt.Errorf("unresolvable $ref %s", ref)
		}
		if !target.Has("properties") && !composed(target) {
			return nil, fmt.Errorf("allOf part %s is not an object schema", embedded)
		}
		wireKeys, err := b.wireKeys(target)
		if err != nil {
			return nil, fmt.Errorf("allOf part %s: %w", embedded, err)
		}
		for _, key := range wireKeys {
			if err := addKey(key, embedded); err != nil {
				return nil, err
			}
		}
		// An x-go-name next to the $ref names the member, as it names a property.
		goName := part.Str("x-go-name")
		if goName == "" {
			goName = embedded
		}
		rustName := ident(snake(goName))
		if r, ok := memberRenames[d.name+"."+embedded]; ok {
			rustName = r
		}
		st := site{owner: d, path: path + "." + embedded, nestedName: embedded, canonical: canonical, protocol: protocol}
		typ, err := b.resolve(part, st)
		if err != nil {
			return nil, fmt.Errorf("allOf part %s: %w", embedded, err)
		}
		f := field{name: rustName, doc: target.Str("description"), typ: typ, embedded: true}
		if taggedRefs[ref] {
			placeTagged()
			if err := tagged.addMember(f, "allOf part "+embedded); err != nil {
				return nil, err
			}
			continue
		}
		if err := addName(rustName, "allOf part "+embedded); err != nil {
			return nil, err
		}
		d.fields = append(d.fields, f)
	}
	if err := addProps(s, "properties"); err != nil {
		return nil, err
	}

	// The properties of an x-algorand-exclusive set become one field, which takes the place of
	// the first of them in key order.
	var union *unionDecl
	var unionField *field
	inUnion := map[string]bool{}
	if ext := s.Obj("x-algorand-exclusive"); ext != nil {
		var err error
		if union, err = b.exclusiveKeys(ext, s, canonical, path); err != nil {
			return nil, fmt.Errorf("x-algorand-exclusive: %w", err)
		}
		for _, c := range union.cases {
			inUnion[c.key] = true
		}
		fieldName := ident(snake(union.name))
		if err := addName(fieldName, "x-algorand-exclusive "+union.name); err != nil {
			return nil, err
		}
		unionField = &field{name: fieldName, doc: union.doc, typ: union.name, optional: true, union: union}
	}

	sorted := make([]string, 0, len(props))
	for key := range props {
		sorted = append(sorted, key)
	}
	sort.Strings(sorted)
	for _, key := range sorted {
		if taggedKeys[key] {
			placeTagged()
			if err := b.taggedProperty(tagged, d, props[key].p, key, path+"."+key); err != nil {
				return nil, fmt.Errorf("x-algorand-tagged: %w", err)
			}
			continue
		}
		if inUnion[key] {
			if unionField != nil {
				d.fields = append(d.fields, *unionField)
				unionField = nil
			}
			continue
		}
		p, isRequired := props[key].p, props[key].required
		goName := p.Str("x-go-name")
		if goName == "" {
			goName = upperCamel(key)
		}
		rustName := ident(snake(goName))
		if r, ok := memberRenames[d.name+"."+key]; ok {
			rustName = r
		}
		if err := addName(rustName, "property "+key); err != nil {
			return nil, err
		}
		propPath := path + "." + key
		st := site{
			owner:      d,
			path:       propPath,
			nestedName: upperCamel(goName),
			canonical:  canonical,
			protocol:   protocol,
		}
		typ, err := b.resolve(p, st)
		if err != nil {
			return nil, fmt.Errorf("property %s: %w", key, err)
		}
		nullable := p.Get("x-nullable") == true
		f := field{key: key, name: rustName, doc: propertyDoc(p, b.root), typ: typ}
		zeroIsNone := p.Get("x-algorand-zero-is-none") == true
		if zeroIsNone && (!canonical || schemaRef(p) != "" || nullable) {
			return nil, fmt.Errorf("property %s: x-algorand-zero-is-none is only for a protocol structure's inline, non-nullable properties", key)
		}
		if canonical {
			// A nil Go map or slice encodes like an empty one, so only a nullable reference,
			// a pointer to a struct, is optional.
			f.optional = nullable && schemaRef(p) != "" || zeroIsNone
			f.zeroIsNone = zeroIsNone
		} else {
			f.optional = nullable || !isRequired
			if f.optional && (strings.HasPrefix(typ, "Vec<") || strings.HasPrefix(typ, "BTreeMap<")) {
				f.optional, f.emptyDefault = false, true
			}
		}
		d.fields = append(d.fields, f)
	}
	if tagged != nil {
		if err := b.taggedVariants(tagged, s.Obj("x-algorand-tagged"), s.Obj("properties")); err != nil {
			return nil, fmt.Errorf("x-algorand-tagged: %w", err)
		}
		// The Unknown case's raw entries are those that the struct's other members do not decode.
		unionKeys := map[string]bool{}
		for key := range taggedKeys {
			unionKeys[key] = true
		}
		for ref := range taggedRefs {
			target, _ := spec.ResolvePointer(b.root, ref).(*spec.Obj)
			partKeys, err := b.wireKeys(target)
			if err != nil {
				return nil, fmt.Errorf("x-algorand-tagged: %w", err)
			}
			for _, key := range partKeys {
				unionKeys[key] = true
			}
		}
		tagged.rawExcluded = []string{tagged.tag.key}
		for key := range keys {
			if !unionKeys[key] {
				tagged.rawExcluded = append(tagged.rawExcluded, key)
			}
		}
		sort.Strings(tagged.rawExcluded[1:])
		if _, err := b.addDecl(tagged, "x-algorand-tagged of "+path, protocol); err != nil {
			return nil, err
		}
	}
	if union != nil {
		if err := b.unionCases(union, s, protocol, d, path); err != nil {
			return nil, fmt.Errorf("x-algorand-exclusive: %w", err)
		}
		if _, err := b.addDecl(union, "x-algorand-exclusive of "+path, protocol); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// exclusiveKeys reads the x-algorand-exclusive object ext of the object schema s and returns its
// enum, with the kind and the cases' keys set. kinds references a string enum whose values are
// keys of s's own properties.
func (b *builder) exclusiveKeys(ext, s *spec.Obj, canonical bool, path string) (*unionDecl, error) {
	if !canonical {
		// Absent means zero only in Algorand's canonical encoding.
		return nil, fmt.Errorf("only protocol structures can have exclusive properties")
	}
	name := ext.Str("name")
	if !validTypeName(name) {
		return nil, fmt.Errorf("name %q is not a type name", name)
	}
	kinds := ext.Obj("kinds")
	if kinds == nil || !strings.HasPrefix(kinds.Str("$ref"), schemaPrefix) {
		return nil, fmt.Errorf("kinds must reference a component schema")
	}
	target, ok := spec.ResolvePointer(b.root, kinds.Str("$ref")).(*spec.Obj)
	if !ok || !target.Has("enum") || target.Str("type") != "string" {
		return nil, fmt.Errorf("kinds %s is not a string enum", kinds.Str("$ref"))
	}
	kind, err := b.resolve(kinds, site{path: path + ".x-algorand-exclusive", protocol: b.protocol[kinds.Str("$ref")[len(schemaPrefix):]]})
	if err != nil {
		return nil, fmt.Errorf("kinds: %w", err)
	}
	u := &unionDecl{name: name, doc: ext.Str("description"), kind: kind}
	props := s.Obj("properties")
	descriptions, varnames := target.Arr("x-enum-descriptions"), target.Arr("x-enum-varnames")
	variants := map[string]string{}
	for i, v := range target.Arr("enum") {
		key, _ := v.(string)
		if props == nil || props.Obj(key) == nil {
			return nil, fmt.Errorf("kind %q is not a property", key)
		}
		if props.Obj(key).Get("x-nullable") == true {
			return nil, fmt.Errorf("property %s is nullable", key)
		}
		// The kind's name in x-enum-varnames, already checked by enum, or else its value.
		named := key
		if i < len(varnames) {
			named = fmt.Sprint(varnames[i])
		}
		variant := upperCamel(named)
		if !validIdent(variant) {
			return nil, fmt.Errorf("kind %q would be named %s, which is not an identifier", key, variant)
		}
		if prev, ok := variants[variant]; ok {
			return nil, fmt.Errorf("kinds %q and %q would both be named %s", prev, key, variant)
		}
		variants[variant] = key
		c := unionCase{key: key, name: variant, kindVariant: enumVariantName(named), doc: propertyDoc(props.Obj(key), b.root)}
		if i < len(descriptions) {
			c.doc = fmt.Sprint(descriptions[i])
		}
		u.cases = append(u.cases, c)
	}
	if len(u.cases) == 0 {
		return nil, fmt.Errorf("kinds %s has no values", kind)
	}
	return u, nil
}

// tagged builds d from the object schema s, which has x-algorand-tagged without a name, so that
// the schema itself is the union: every property is a member, and the tag and the variants'
// properties must be all of them.
func (b *builder) tagged(d *taggedDecl, s *spec.Obj) error {
	ext := s.Obj("x-algorand-tagged")
	if !b.canonical[d.name] {
		// Absent means zero only in Algorand's canonical encoding.
		return fmt.Errorf("only protocol structures can be tagged unions")
	}
	if s.Has("allOf") || s.Has("additionalProperties") {
		return fmt.Errorf("a tagged union without a name may only declare properties")
	}
	d.doc = s.Str("description")
	d.standalone = true
	props := s.Obj("properties")
	if props == nil {
		return fmt.Errorf("a tagged union needs properties")
	}
	keys := append([]string(nil), props.Keys...)
	sort.Strings(keys)
	owner := &structDecl{name: d.name}
	for _, key := range keys {
		if err := b.taggedProperty(d, owner, props.Obj(key), key, d.name+"."+key); err != nil {
			return err
		}
	}
	if err := b.taggedVariants(d, ext, props); err != nil {
		return err
	}
	d.rawExcluded = []string{d.tag.key}
	for _, m := range d.members {
		if !d.usedMember(m) {
			return fmt.Errorf("property %s is used by no variant", m.key)
		}
	}
	return nil
}

// taggedMembers returns the tag, the properties, and the allOf parts that the x-algorand-tagged
// object ext makes members of its union: the tag and those its variants use.
func taggedMembers(ext *spec.Obj) (keys, refs map[string]bool) {
	keys, refs = map[string]bool{ext.Str("tag"): true}, map[string]bool{}
	for _, v := range ext.Arr("variants") {
		variant, ok := v.(*spec.Obj)
		if !ok {
			continue
		}
		if ref := variant.Obj("schema").Str("$ref"); ref != "" {
			refs[ref] = true
		}
		for _, u := range variant.Arr("properties") {
			if key, ok := u.(string); ok {
				keys[key] = true
			}
		}
	}
	return keys, refs
}

// taggedProperty adds the property p to d's members, typed as owner's field would be.
func (b *builder) taggedProperty(d *taggedDecl, owner *structDecl, p *spec.Obj, key, path string) error {
	if p.Get("x-nullable") == true {
		return fmt.Errorf("property %s is nullable", key)
	}
	goName := p.Str("x-go-name")
	if goName == "" {
		goName = upperCamel(key)
	}
	st := site{owner: owner, path: path, nestedName: upperCamel(goName), canonical: true, protocol: b.protocol[owner.name]}
	typ, err := b.resolve(p, st)
	if err != nil {
		return fmt.Errorf("property %s: %w", key, err)
	}
	name := ident(snake(goName))
	if r, ok := memberRenames[owner.name+"."+key]; ok {
		name = r
	}
	return d.addMember(field{key: key, name: name, doc: propertyDoc(p, b.root), typ: typ}, "property "+key)
}

// addMember adds a member to d, whose name must be unique among its members.
func (d *taggedDecl) addMember(f field, source string) error {
	if !validIdent(f.name) {
		return fmt.Errorf("%s would be named %s, which is not an identifier", source, f.name)
	}
	for _, m := range d.members {
		if m.name == f.name {
			return fmt.Errorf("%s would be named %s, as another member of %s is", source, f.name, d.name)
		}
	}
	d.members = append(d.members, f)
	return nil
}

// usedMember reports whether m is d's tag or the member of one of its variants.
func (d *taggedDecl) usedMember(m field) bool {
	if m.key != "" && m.key == d.tag.key {
		return true
	}
	for _, v := range d.variants {
		if v.member >= 0 && d.members[v.member].name == m.name {
			return true
		}
	}
	return false
}

// taggedVariants sets d's tag and variants from the x-algorand-tagged object ext, once d's members
// are built: the tag property of props references an enum, and variants lists, for each of the
// enum's values, the allOf part (schema) or the properties (zero or one) that value uses.
func (b *builder) taggedVariants(d *taggedDecl, ext, props *spec.Obj) error {
	byKey, byRef := map[string]int{}, map[string]int{}
	for i, m := range d.members {
		if m.embedded {
			byRef[schemaPrefix+m.typ] = i
		} else {
			byKey[m.key] = i
		}
	}
	tagKey := ext.Str("tag")
	i, ok := byKey[tagKey]
	if !ok {
		return fmt.Errorf("tag %q is not a property", tagKey)
	}
	d.tag = d.members[i]
	if d.tag.name == rawMember {
		return fmt.Errorf("tag %s would be named %s, as the Unknown case's raw entries are", tagKey, rawMember)
	}
	ref := schemaRef(props.Obj(tagKey))
	enum, _ := spec.ResolvePointer(b.root, ref).(*spec.Obj)
	if !strings.HasPrefix(ref, schemaPrefix) || enum == nil || !enum.Has("enum") {
		return fmt.Errorf("tag %s does not reference an enum schema", tagKey)
	}
	values, varnames, descriptions := enum.Arr("enum"), enum.Arr("x-enum-varnames"), enum.Arr("x-enum-descriptions")
	d.tagCopy = enum.Str("type") == "integer"

	used := map[int]bool{i: true}
	variantNames := map[string]bool{unknownVariant: true}
	covered := map[int]bool{}
	for _, v := range ext.Arr("variants") {
		variant, ok := v.(*spec.Obj)
		if !ok {
			return fmt.Errorf("invalid variant %v", v)
		}
		// The spec is decoded with json.Number, so values compare by their text.
		value := fmt.Sprint(variant.Get("value"))
		pos := -1
		for j, ev := range values {
			if fmt.Sprint(ev) == value {
				pos = j
			}
		}
		if pos < 0 {
			return fmt.Errorf("variant %s is not a value of %s", value, ref)
		}
		if covered[pos] {
			return fmt.Errorf("variant %s is listed twice", value)
		}
		covered[pos] = true
		named := value
		if pos < len(varnames) {
			named = fmt.Sprint(varnames[pos])
		}
		tv := taggedVariant{name: enumVariantName(named), tagVariant: enumVariantName(named), member: -1, zeroTag: value == "" || value == "0"}
		if !validIdent(tv.name) || variantNames[tv.name] {
			return fmt.Errorf("variant %s would be named %s, which is not an identifier or is taken", value, tv.name)
		}
		variantNames[tv.name] = true
		if pos < len(descriptions) {
			tv.doc = fmt.Sprint(descriptions[pos])
		}
		var members []int
		if part := variant.Obj("schema"); part != nil {
			j, ok := byRef[part.Str("$ref")]
			if !ok || variant.Has("properties") {
				return fmt.Errorf("variant %s: schema %s is not an allOf part, or the variant also lists properties", value, part.Str("$ref"))
			}
			members = append(members, j)
		}
		uses := variant.Arr("properties")
		if len(uses) > 1 {
			return fmt.Errorf("variant %s uses %d properties; a variant with more than one is not supported yet", value, len(uses))
		}
		for _, u := range uses {
			key, _ := u.(string)
			j, ok := byKey[key]
			if !ok || key == tagKey {
				return fmt.Errorf("variant %s uses %q, which is not a property other than the tag", value, key)
			}
			members = append(members, j)
		}
		for _, j := range members {
			if used[j] {
				return fmt.Errorf("member %s is used by two variants", d.members[j].name)
			}
			used[j] = true
			tv.member = j
		}
		d.variants = append(d.variants, tv)
	}
	if len(covered) != len(values) {
		return fmt.Errorf("x-algorand-tagged needs a variant for each of the %d values of %s", len(values), ref)
	}
	for vi := range d.variants {
		for j, m := range d.members {
			if m.key != tagKey && j != d.variants[vi].member {
				d.variants[vi].unused = append(d.variants[vi].unused, j)
			}
		}
	}
	return nil
}

// unionCases resolves the types of u's cases, the properties of the object schema s, as owner's
// fields would be.
func (b *builder) unionCases(u *unionDecl, s *spec.Obj, protocol bool, owner *structDecl, path string) error {
	for i, c := range u.cases {
		p := s.Obj("properties").Obj(c.key)
		goName := p.Str("x-go-name")
		if goName == "" {
			goName = upperCamel(c.key)
		}
		st := site{owner: owner, path: path + "." + c.key, nestedName: upperCamel(goName), canonical: true, protocol: protocol}
		typ, err := b.resolve(p, st)
		if err != nil {
			return fmt.Errorf("property %s: %w", c.key, err)
		}
		u.cases[i].typ = typ
	}
	return nil
}

// wireKeys returns the keys that an object schema encodes, including those of its allOf parts.
func (b *builder) wireKeys(s *spec.Obj) ([]string, error) {
	var keys []string
	for _, v := range s.Arr("allOf") {
		part, ok := v.(*spec.Obj)
		if !ok {
			return nil, fmt.Errorf("invalid allOf part")
		}
		if ref := part.Str("$ref"); ref != "" {
			target, ok := spec.ResolvePointer(b.root, ref).(*spec.Obj)
			if !ok {
				return nil, fmt.Errorf("unresolvable $ref %s", ref)
			}
			part = target
		}
		partKeys, err := b.wireKeys(part)
		if err != nil {
			return nil, err
		}
		keys = append(keys, partKeys...)
	}
	if p := s.Obj("properties"); p != nil {
		keys = append(keys, p.Keys...)
	}
	return keys, nil
}

// propertyDoc returns a property's description, or the description of the schema it
// references.
func propertyDoc(p *spec.Obj, root *spec.Obj) string {
	if d := p.Str("description"); d != "" {
		return d
	}
	if ref := schemaRef(p); ref != "" {
		if target, ok := spec.ResolvePointer(root, ref).(*spec.Obj); ok {
			return target.Str("description")
		}
	}
	return ""
}

// enum declares a top-level enum, in the protocol crate if protocol is true, and returns its
// name. Enums with the same name and values, such as a property's and a parameter's, are one
// declaration. An enum whose name is taken by a different one is named fallback instead, if
// fallback is not empty. x-enum-descriptions documents its values, and x-enum-varnames, if
// present, names their constants.
func (b *builder) enum(name, fallback string, s *spec.Obj, protocol bool) (string, error) {
	d := &enumDecl{name: name, doc: s.Str("description")}
	seen := map[string]string{}
	varnames := s.Arr("x-enum-varnames")
	if len(varnames) != 0 && len(varnames) != len(s.Arr("enum")) {
		return "", fmt.Errorf("x-enum-varnames has %d entries for %d values", len(varnames), len(s.Arr("enum")))
	}
	for i, v := range s.Arr("enum") {
		str, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("enum value %v is not a string", v)
		}
		constName := str
		if len(varnames) != 0 {
			if constName, ok = varnames[i].(string); !ok || constName == "" {
				return "", fmt.Errorf("x-enum-varnames entry %v is not a name", varnames[i])
			}
		}
		c := enumVariantName(constName)
		if !validIdent(c) || c == unknownVariant {
			return "", fmt.Errorf("enum value %q would be named %s, which is not an identifier or is %s", str, c, unknownVariant)
		}
		if prev, ok := seen[c]; ok {
			return "", fmt.Errorf("enum values %q and %q would both be named %s", prev, str, c)
		}
		seen[c] = str
		d.values = append(d.values, str)
		d.variants = append(d.variants, c)
	}
	docs := s.Arr("x-enum-descriptions")
	if len(docs) != 0 && len(docs) != len(d.values) {
		return "", fmt.Errorf("x-enum-descriptions has %d entries for %d values", len(docs), len(d.values))
	}
	for _, doc := range docs {
		d.docs = append(d.docs, fmt.Sprint(doc))
	}
	source := "enum (" + strings.Join(d.values, ", ") + ")"
	if len(varnames) != 0 {
		source = "enum (" + strings.Join(d.variants, ", ") + " = " + strings.Join(d.values, ", ") + ")"
	}
	if prev, ok := b.sources[name]; (ok && prev != source || !validTypeName(name)) && fallback != "" {
		d.name = fallback
	}
	_, err := b.addDecl(d, source, protocol)
	return d.name, err
}

// intEnum declares a top-level integer enum, in the protocol crate if protocol is true, and
// returns its name. x-enum-varnames names its values and x-enum-descriptions documents them.
// Enums with the same name and values are one declaration. Its zero value is 0, so the case
// whose value is 0 is omitted in canonical encoding.
func (b *builder) intEnum(name string, s *spec.Obj, protocol bool) (string, error) {
	raw, err := integerType(s)
	if err != nil {
		return "", err
	}
	values, names, docs := s.Arr("enum"), s.Arr("x-enum-varnames"), s.Arr("x-enum-descriptions")
	if len(names) != len(values) {
		return "", fmt.Errorf("integer enum needs a name in x-enum-varnames for each of its %d values", len(values))
	}
	if len(docs) != 0 && len(docs) != len(values) {
		return "", fmt.Errorf("x-enum-descriptions has %d entries for %d values", len(docs), len(values))
	}
	d := &intEnumDecl{name: name, doc: s.Str("description"), rawType: raw}
	seenCase, seenValue := map[string]string{}, map[string]bool{}
	var parts []string
	for i, v := range values {
		// The spec is decoded with json.Number, so integers keep their exact text.
		n, ok := v.(json.Number)
		if !ok {
			return "", fmt.Errorf("integer enum value %v is not an integer", v)
		}
		if _, err := strconv.ParseUint(n.String(), 10, 64); err != nil {
			if _, err := strconv.ParseInt(n.String(), 10, 64); err != nil {
				return "", fmt.Errorf("integer enum value %v is not an integer", v)
			}
		}
		value := n.String()
		caseName, ok := names[i].(string)
		if !ok || caseName == "" {
			return "", fmt.Errorf("x-enum-varnames entry %v is not a name", names[i])
		}
		c := enumVariantName(caseName)
		if !validIdent(c) || c == unknownVariant {
			return "", fmt.Errorf("enum name %q would be named %s, which is not an identifier or is %s", caseName, c, unknownVariant)
		}
		if prev, ok := seenCase[c]; ok {
			return "", fmt.Errorf("enum names %q and %q would both be named %s", prev, caseName, c)
		}
		if seenValue[value] {
			return "", fmt.Errorf("enum value %s is listed twice", value)
		}
		seenCase[c], seenValue[value] = caseName, true
		ec := intEnumCase{name: caseName, variant: c, value: value}
		if len(docs) != 0 {
			ec.doc = fmt.Sprint(docs[i])
		}
		d.cases = append(d.cases, ec)
		parts = append(parts, value+"="+caseName)
	}
	_, err = b.addDecl(d, "enum ("+strings.Join(parts, ", ")+")", protocol)
	return name, err
}

// operation builds the client method of an operation.
func (b *builder) operation(path, method string, item, op *spec.Obj) (operation, error) {
	opID := op.Str("operationId")
	if opID == "" {
		return operation{}, fmt.Errorf("no operationId")
	}
	pascal := upperCamel(opID)
	// The method and its parameters struct drop a leading "Get", as Rust names do not start with
	// get_: getBlock is block. The response keeps the operation's name.
	methodPascal := pascal
	if rest, ok := strings.CutPrefix(pascal, "Get"); ok && rest != "" && rest[0] >= 'A' && rest[0] <= 'Z' {
		methodPascal = rest
	}
	o := operation{
		method: strings.ToUpper(method),
		path:   path,
		name:   ident(snake(methodPascal)),
		doc:    op.Str("description"),
	}
	if o.doc == "" {
		o.doc = op.Str("summary")
	}
	if !validIdent(o.name) || clientMethods[o.name] {
		return o, fmt.Errorf("operation %s would be named %s", opID, o.name)
	}

	// An operation parameter replaces a path item parameter with the same name and location.
	type entry struct {
		p         *spec.Obj
		component string
	}
	var order []string
	byKey := map[string]entry{}
	for _, list := range [][]any{item.Arr("parameters"), op.Arr("parameters")} {
		for _, v := range list {
			p, ok := v.(*spec.Obj)
			if !ok {
				return o, fmt.Errorf("invalid parameter")
			}
			component := ""
			if ref := p.Str("$ref"); ref != "" {
				if !strings.HasPrefix(ref, parameterPrefix) {
					return o, fmt.Errorf("unsupported parameter $ref %s", ref)
				}
				component = ref[len(parameterPrefix):]
				if p, ok = spec.ResolvePointer(b.root, ref).(*spec.Obj); !ok {
					return o, fmt.Errorf("unresolvable parameter %s", ref)
				}
			}
			key := p.Str("in") + " " + p.Str("name")
			if _, ok := byKey[key]; !ok {
				order = append(order, key)
			}
			byKey[key] = entry{p, component}
		}
	}

	respFormats := map[string]bool{}
	resp, respName, err := b.successResponse(op)
	if err != nil {
		return o, err
	}
	if resp != nil {
		for _, ct := range resp.Arr("x-content-types") {
			respFormats[fmt.Sprint(ct)] = true
		}
	}
	o.msgpack = respFormats["application/msgpack"]

	idents := map[string]string{}
	for _, key := range order {
		e := byKey[key]
		p := e.p
		name := p.Str("name")
		in := p.Str("in")
		if in == "query" && name == "format" {
			// The client picks the format itself: msgpack where the response offers it, since
			// JSON loses bytes of some protocol fields.
			o.formatParam = true
			continue
		}
		// A parameter's inline enum is named after the parameter, or after the operation and
		// the parameter when another enum has that name.
		st := site{path: opID + "." + name, nestedName: upperCamel(name), enumFallback: pascal + upperCamel(name)}
		if e.component != "" {
			st.nestedName = upperCamel(e.component)
		}
		var typ string
		if in == "body" {
			typ, err = b.bodyType(p, st, &o)
		} else {
			if p.Has("type") || schemaRef(p) != "" || p.Has("enum") {
				typ, err = b.resolve(p, st)
			} else {
				err = fmt.Errorf("parameter has no type")
			}
		}
		if err != nil {
			return o, fmt.Errorf("parameter %s: %w", name, err)
		}
		if in != "body" && (strings.Contains(typ, "BTreeMap<") || strings.Contains(typ, "WireValue") || strings.Contains(typ, "ByteString")) {
			return o, fmt.Errorf("parameter %s: type %s cannot be used in a path or query", name, typ)
		}
		id := ident(snake(upperCamel(name)))
		if !validIdent(id) {
			return o, fmt.Errorf("parameter %s would be named %s, which is not an identifier", name, id)
		}
		if prev, ok := idents[id]; ok {
			return o, fmt.Errorf("parameters %s and %s would both be named %s", prev, name, id)
		}
		idents[id] = name
		prm := param{name: name, ident: id, doc: p.Str("description"), typ: typ, required: p.Get("required") == true || in == "path"}
		switch in {
		case "path":
			o.pathParams = append(o.pathParams, prm)
		case "query":
			o.queryParams = append(o.queryParams, prm)
		case "body":
			o.body = &prm
		default:
			return o, fmt.Errorf("parameter %s: %s parameters are not supported", name, in)
		}
	}
	// Path parameters follow the path; query parameters are sorted by name.
	sort.SliceStable(o.pathParams, func(i, j int) bool {
		return strings.Index(path, "{"+o.pathParams[i].name+"}") < strings.Index(path, "{"+o.pathParams[j].name+"}")
	})
	for _, p := range o.pathParams {
		if !strings.Contains(path, "{"+p.name+"}") {
			return o, fmt.Errorf("path parameter %s is not in the path", p.name)
		}
	}
	sort.SliceStable(o.queryParams, func(i, j int) bool { return o.queryParams[i].name < o.queryParams[j].name })

	if len(o.optionalParams()) > 0 {
		if prev, ok := idents[paramsArg]; ok {
			return o, fmt.Errorf("parameter %s would be named %s, the argument of the optional parameters", prev, paramsArg)
		}
		o.paramsStruct = methodPascal + "Params"
		source := "optional parameters of " + opID
		if prev, ok := b.sources[o.paramsStruct]; ok {
			return o, fmt.Errorf("%s and %s would both generate %s", prev, source, o.paramsStruct)
		}
		b.sources[o.paramsStruct] = source
	}

	if err := b.result(&o, resp, respName, pascal, respFormats); err != nil {
		return o, err
	}
	return o, nil
}

// paramsArg is the name of the argument that holds an operation's optional parameters.
const paramsArg = "params"

// clientMethods are the client's own methods, which an operation cannot be named.
var clientMethods = map[string]bool{"new": true, "with_transport": true, "transport": true}

// bodyType returns the type of a body parameter and sets how the body is sent.
func (b *builder) bodyType(p *spec.Obj, st site, o *operation) (string, error) {
	types := map[string]bool{}
	var first string
	for _, ct := range p.Arr("x-content-types") {
		s := fmt.Sprint(ct)
		types[s] = true
		if first == "" {
			first = s
		}
	}
	s := p.Obj("schema")
	if s == nil {
		return "", fmt.Errorf("body has no schema")
	}
	if s.Str("type") == "string" && (s.Str("format") == "binary" || s.Str("format") == "byte") {
		o.bodyRaw = true
		o.bodyContentType = first
		if o.bodyContentType == "" {
			o.bodyContentType = "application/octet-stream"
		}
		return "Vec<u8>", nil
	}
	switch {
	case types["application/msgpack"]:
		o.bodyContentType = "application/msgpack"
	case types["application/json"] || len(types) == 0:
		o.bodyContentType = "application/json"
	default:
		return "", fmt.Errorf("unsupported body media type %s", first)
	}
	return b.resolve(s, st)
}

// successResponse returns the operation's 200 response, or its first 2xx response, resolved,
// and the name of the component response it references.
func (b *builder) successResponse(op *spec.Obj) (*spec.Obj, string, error) {
	responses := op.Obj("responses")
	code := ""
	for _, c := range responses.Keys {
		if c == "200" || (code == "" && strings.HasPrefix(c, "2")) {
			code = c
		}
	}
	if code == "" {
		return nil, "", nil
	}
	resp := responses.Obj(code)
	if ref := resp.Str("$ref"); ref != "" {
		if !strings.HasPrefix(ref, responsePrefix) {
			return nil, "", fmt.Errorf("unsupported response $ref %s", ref)
		}
		r, ok := spec.ResolvePointer(b.root, ref).(*spec.Obj)
		if !ok {
			return nil, "", fmt.Errorf("unresolvable response %s", ref)
		}
		return r, ref[len(responsePrefix):], nil
	}
	return resp, "", nil
}

// result sets the operation's result type.
func (b *builder) result(o *operation, resp *spec.Obj, respName, pascal string, formats map[string]bool) error {
	s := resp.Obj("schema")
	if s == nil {
		o.resultKind = resultVoid
		return nil
	}
	if s.Str("type") == "string" && schemaRef(s) == "" && !s.Has("enum") {
		if s.Str("format") == "binary" {
			o.result, o.resultKind = "Vec<u8>", resultData
			return nil
		}
		if !formats["application/json"] && !formats["application/msgpack"] {
			o.result, o.resultKind = "String", resultText
			return nil
		}
	}
	o.resultKind = resultModel
	if s.Has("properties") && schemaRef(s) == "" {
		name, source := respName, "response "+respName
		if name == "" {
			name, source = pascal+"Response", "response of "+pascal
		}
		if b.sources[name] != source {
			d := &structDecl{name: name}
			if _, err := b.addDecl(d, source, false); err != nil {
				return err
			}
			built, err := b.structDecl(name, s, resp.Str("description"), false, false, name)
			if err != nil {
				return fmt.Errorf("%s: %w", source, err)
			}
			*d = *built
		}
		o.result = name
		return nil
	}
	typ, err := b.resolve(s, site{path: pascal + ".response", nestedName: pascal + "Response"})
	o.result = typ
	return err
}

// reservedNames are the types that generated code refers to, the runtime's types, and the
// standard prelude's common names; a declaration with one of these names would shadow it or
// make a glob import ambiguous.
var reservedNames = map[string]bool{
	// The standard library.
	"Option": true, "Result": true, "Some": true, "None": true, "Ok": true, "Err": true,
	"String": true, "Vec": true, "Default": true, "Clone": true, "Copy": true, "Debug": true,
	"PartialEq": true, "Eq": true, "PartialOrd": true, "Ord": true, "Hash": true, "Send": true,
	"Sync": true, "Sized": true, "Into": true, "From": true, "ToString": true, "ToOwned": true,
	"AsRef": true, "Iterator": true, "Drop": true, "Fn": true, "FnMut": true, "FnOnce": true,
	"BTreeMap": true, "Arc": true, "Cow": true, "Self": true, "Box": true,
	// Too vague for a crate's top level; an inline enum of a "type" property takes its
	// fallback name, the owner's name followed by "Type".
	"Type": true,
	// algorand-protocol's runtime.
	"Wire": true, "WireKey": true, "WireValue": true, "WireFormat": true, "WireContext": true,
	"WireError": true, "WireObject": true, "WireObjectBuilder": true, "QueryValue": true,
	"Bytes": true, "ByteString": true, "Address": true, "BlockHash": true,
	"Sha512_256Digest": true, "TransactionId": true,
	// algorand-http's runtime.
	"HttpRequest": true, "HttpResponse": true, "HttpTransport": true, "BoxFuture": true,
	"TransportError": true, "Error": true, "ApiError": true, "ApiRequest": true,
	"QueryItems": true, "ReqwestTransport": true, "Method": true, "ParseError": true,
	"UnknownValue": true, "OpenEnum": true,
}

// validTypeName reports whether a declaration can have the given name: it must be an identifier
// that does not shadow a type that the generated code uses.
func validTypeName(name string) bool {
	return identRE.MatchString(name) && !reservedNames[name] && !rustKeywords[name] && !unrawable[name]
}

// checkNames rejects declarations that would shadow a type the generated code refers to, and
// declarations whose module files would have the same name.
func checkNames(a *api) error {
	names := map[string]bool{a.client: true}
	for _, o := range a.ops {
		if o.paramsStruct != "" {
			names[o.paramsStruct] = true
		}
	}
	for _, set := range []map[string]decl{a.protocol, a.decls} {
		for name := range set {
			names[name] = true
		}
	}
	for _, set := range []map[string]decl{a.protocol, a.decls} {
		for name := range set {
			if name == a.client {
				return fmt.Errorf("%s would shadow the client", name)
			}
		}
	}
	modules := map[string]string{}
	for name := range names {
		if !validTypeName(name) {
			return fmt.Errorf("%s would shadow a type that the generated code uses", name)
		}
		if prev, ok := modules[snake(name)]; ok {
			return fmt.Errorf("%s and %s would both be in the module %s", prev, name, snake(name))
		}
		modules[snake(name)] = name
	}
	return nil
}

// checkRecursion rejects structs that contain themselves without an indirection, which Rust
// cannot lay out. A Vec or BTreeMap is an indirection; a field or an Option is not.
func checkRecursion(a *api) error {
	// all holds, for each struct and tagged union, the types it holds directly.
	all := map[string][]string{}
	for _, set := range []map[string]decl{a.protocol, a.decls} {
		for name, d := range set {
			switch d := d.(type) {
			case *structDecl:
				for _, f := range d.fields {
					if f.tagged != nil {
						// A tagged union holds its members directly, as fields would.
						for _, m := range f.tagged.members {
							all[name] = append(all[name], m.typ)
						}
						continue
					}
					if f.union == nil {
						all[name] = append(all[name], f.typ)
						continue
					}
					// A union holds its cases' values directly, as a field would.
					for _, c := range f.union.cases {
						all[name] = append(all[name], c.typ)
					}
				}
			case *taggedDecl:
				all[name] = []string{}
				for _, m := range d.members {
					all[name] = append(all[name], m.typ)
				}
			}
		}
	}
	state := map[string]int{} // 1 while visiting, 2 when done
	var visit func(name string, path []string) error
	visit = func(name string, path []string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("%s contains itself without a Vec or map: %s", name, strings.Join(append(path, name), " -> "))
		case 2:
			return nil
		}
		state[name] = 1
		for _, typ := range all[name] {
			if _, ok := all[typ]; ok {
				if err := visit(typ, append(path, name)); err != nil {
					return err
				}
			}
		}
		state[name] = 2
		return nil
	}
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := visit(name, nil); err != nil {
			return err
		}
	}
	return nil
}
