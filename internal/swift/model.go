package swift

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

// field is a property of a struct.
type field struct {
	key  string // the key in the spec, such as "amount" or "snd"
	name string // the Swift identifier, escaped if it is a keyword
	doc  string
	typ  string // the Swift type, without Optional
	// optional is true when the Swift property is Optional.
	optional bool
	// zero is the default value of a non-optional property of a canonical struct.
	zero string
	// embedded is true for a member built from an allOf $ref, whose fields are encoded in the
	// struct's own map, as Go encodes an embedded struct. key is empty.
	embedded bool
}

// structDecl is a generated struct, from a schema with properties.
type structDecl struct {
	name string
	doc  string
	// canonical is true for the protocol structures that algod encodes with Algorand's canonical
	// msgpack encoding, such as Block and SignedTransaction: every field may be absent, which
	// means its zero value, and zero values are omitted when encoding.
	canonical bool
	fields    []field
	// nested holds the structs of inline objects. Enums are declared at the top level, so
	// that a property and a parameter with the same values share one type.
	nested []decl
}

// enumDecl is a generated open string enum.
type enumDecl struct {
	name   string
	doc    string
	values []string
	// docs documents each value, from x-enum-descriptions, or is empty.
	docs []string
}

// intEnumDecl is a generated open integer enum, from an integer schema with enum and
// x-enum-varnames, such as OnCompletion.
type intEnumDecl struct {
	name    string
	doc     string
	rawType string // the Swift integer type, such as "UInt64"
	cases   []intEnumCase
}

// intEnumCase is a named value of an intEnumDecl.
type intEnumCase struct {
	name  string // the name in x-enum-varnames, such as "NoOp"
	value string // the value, such as "0"
	doc   string // from x-enum-descriptions
}

type decl interface{ declName() string }

func (d *structDecl) declName() string  { return d.name }
func (d *enumDecl) declName() string    { return d.name }
func (d *intEnumDecl) declName() string { return d.name }

// param is a parameter of an operation.
type param struct {
	name     string // the name in the spec
	ident    string // the Swift argument name
	doc      string
	typ      string // the Swift type, without Optional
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
	name   string // the Swift method name
	doc    string

	pathParams  []param
	queryParams []param
	body        *param
	// bodyContentType is the media type of the body.
	bodyContentType string
	// bodyRaw is true when the body is the parameter's bytes rather than an encoded model.
	bodyRaw bool

	result     string // the Swift result type, or "" for none
	resultKind resultKind
	// msgpack is true when the response is requested and decoded as msgpack.
	msgpack bool
	// formatParam is true when the operation takes the format query parameter, which the client
	// sets itself.
	formatParam bool
}

// api is the generated form of one spec.
type api struct {
	name       string // "algod" or "indexer"
	namespace  string // "Algod"
	client     string // "AlgodClient"
	authHeader string
	doc        string
	decls      map[string]decl
	// protocol holds the top-level declarations of the AlgorandProtocol module: the schemas
	// marked x-algorand-consensus and everything they reference. They are declared at the module's
	// top level rather than in the API's namespace.
	protocol map[string]decl
	ops      []operation
}

// protocolRoots returns the component schemas marked x-algorand-consensus: the structures fixed by
// consensus, whose encoding can only gain fields. The AlgorandProtocol module declares them and
// every schema they reference. A node's own structures, such as LedgerStateDelta, are not marked
// and stay in the API's namespace.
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
	// protocol holds the component schemas declared in the AlgorandProtocol module.
	protocol map[string]bool
}

// site describes where a type is used, which decides the names of inline types and the types of
// map keys.
type site struct {
	// owner is the struct that declares inline types, or nil to declare them at the top level.
	owner *structDecl
	// path names the property in errors and inline type sources, such as "TxnEvalDelta.ld".
	path string
	// nestedName names an inline object or enum, such as "State" for a property "state".
	// Inline enums are declared at the top level.
	nestedName string
	// enumFallback names an inline enum whose nestedName another enum has taken. It defaults to
	// the owner's name followed by nestedName.
	enumFallback string
	// prefix qualifies references to top-level declarations, such as "Algod." in a client.
	prefix    string
	canonical bool
	// protocol is true inside a struct of the AlgorandProtocol module, whose inline enums are
	// declared in that module.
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
	// models is declared in the AlgorandProtocol module, where both can use it.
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
	return b.api, checkNames(b.api)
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

// addDecl adds a top-level declaration built from source, to the AlgorandProtocol module if
// protocol is true and to the API's namespace otherwise. The two share one set of names, so that
// an unqualified reference to a protocol type cannot resolve to a namespace member. Adding the
// same source again returns the existing declaration.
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
			return nil, fmt.Errorf("%s is needed by the protocol models but is declared in %s", name, b.api.namespace)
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

// typeRef returns the reference at st to a top-level declaration: unqualified for one in the
// AlgorandProtocol module, and with st's prefix for one in the API's namespace.
func (b *builder) typeRef(name string, st site) string {
	if _, ok := b.api.protocol[name]; ok {
		return name
	}
	return st.prefix + name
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

// resolve returns the Swift type of a schema used at st, and the zero value of that type,
// declaring the models and enums it needs.
func (b *builder) resolve(s *spec.Obj, st site) (typ, zero string, err error) {
	if s == nil {
		return "", "", fmt.Errorf("missing schema")
	}
	if err := checkSupported(s); err != nil {
		return "", "", err
	}

	if ref := schemaRef(s); ref != "" {
		if !strings.HasPrefix(ref, schemaPrefix) {
			return "", "", fmt.Errorf("unsupported $ref %s", ref)
		}
		name := ref[len(schemaPrefix):]
		target, ok := spec.ResolvePointer(b.root, ref).(*spec.Obj)
		if !ok {
			return "", "", fmt.Errorf("unresolvable $ref %s", ref)
		}
		switch {
		case target.Has("properties") || composed(target):
			if err := b.schemaModel(name, target); err != nil {
				return "", "", err
			}
			return b.typeRef(name, st), ".init()", nil
		case target.Has("enum") && target.Str("type") == "integer":
			declared, zero, err := b.intEnum(name, target, b.protocol[name])
			if err != nil {
				return "", "", err
			}
			return b.typeRef(declared, st), zero, nil
		case target.Has("enum"):
			declared, err := b.enum(name, "", target, b.protocol[name])
			if err != nil {
				return "", "", err
			}
			return b.typeRef(declared, st), `.init(rawValue: "")`, nil
		default:
			// An alias, such as a named array, is used inline.
			return b.resolve(target, st)
		}
	}

	if s.Has("enum") && s.Str("type") == "integer" {
		declared, zero, err := b.intEnum(st.nestedName, s, st.protocol)
		if err != nil {
			return "", "", err
		}
		return b.typeRef(declared, st), zero, nil
	}
	if s.Has("enum") {
		if t := s.Str("type"); t != "string" && t != "" {
			return "", "", fmt.Errorf("enum of type %s is not supported", t)
		}
		fallback := st.enumFallback
		if fallback == "" && st.owner != nil {
			fallback = st.owner.name + st.nestedName
		}
		declared, err := b.enum(st.nestedName, fallback, s, st.protocol)
		if err != nil {
			return "", "", err
		}
		return b.typeRef(declared, st), `.init(rawValue: "")`, nil
	}

	switch t := s.Str("type"); t {
	case "integer":
		typ, err := integerType(s)
		return typ, "0", err
	case "number":
		return "Double", "0", nil
	case "boolean":
		return "Bool", "false", nil
	case "string":
		switch {
		case s.Get("x-algorand-lossy-json") == true || st.lossy:
			return "ByteString", "ByteString()", nil
		case s.Str("x-algorand-format") == "Address":
			return "Address", ".zero", nil
		case s.Str("x-algorand-format") == "BlockHash":
			return "BlockHash", ".zero", nil
		case s.Str("x-algorand-format") == "Digest":
			return "SHA512_256Digest", ".zero", nil
		case s.Str("format") == "byte", s.Str("format") == "binary", s.Str("x-algorand-format") == "base64":
			return "Data", "Data()", nil
		}
		return "String", `""`, nil
	case "array":
		items := s.Obj("items")
		if items == nil {
			return "", "", fmt.Errorf("array without items")
		}
		ist := st
		ist.inArray = true
		ist.lossy = s.Get("x-algorand-lossy-json") == true
		elem, _, err := b.resolve(items, ist)
		if err != nil {
			return "", "", err
		}
		return "[" + elem + "]", "[]", nil
	case "object", "":
		switch {
		case s.Has("properties") || composed(s):
			name := st.nestedName
			if st.inArray {
				name += "Item"
			}
			if !validTypeName(name) && st.owner != nil {
				name = st.owner.name + name
			}
			d, err := b.structDecl(name, s, s.Str("description"), st.canonical, st.protocol, st.path)
			if err != nil {
				return "", "", err
			}
			if st.owner != nil {
				st.owner.nested = append(st.owner.nested, d)
				return name, ".init()", nil
			}
			if _, err := b.addDecl(d, "property "+st.path, st.protocol); err != nil {
				return "", "", err
			}
			return b.typeRef(name, st), ".init()", nil
		case hasMapValue(s):
			key, err := mapKeyType(s, st.canonical)
			if err != nil {
				return "", "", err
			}
			vst := st
			vst.inArray, vst.lossy = false, false
			value, _, err := b.resolve(s.Obj("additionalProperties"), vst)
			if err != nil {
				return "", "", err
			}
			return "[" + key + ": " + value + "]", "[:]", nil
		case t == "object":
			// A free-form object.
			return "WireValue", ".null", nil
		}
	}
	return "", "", fmt.Errorf("schema has neither a type nor a $ref")
}

// mapKeyType returns the Swift key type of a map from its x-algorand-key-format, which gives
// the Go key type: JSON object keys are strings, while msgpack keeps the Go type. String keys in
// a protocol structure are Go strings that may hold raw bytes. A map in a protocol structure
// must have the hint, so that a new one cannot get a key type that fails to decode it.
func mapKeyType(s *spec.Obj, canonical bool) (string, error) {
	switch f := s.Str("x-algorand-key-format"); f {
	case "uint64":
		return "UInt64", nil
	case "string":
		if canonical {
			return "ByteString", nil
		}
		return "String", nil
	case "bytes":
		return "Data", nil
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

// integerType maps an integer's format to a Swift type. Integers without a format are unsigned,
// as Algorand's are.
func integerType(s *spec.Obj) (string, error) {
	format := s.Str("format")
	if format == "" {
		format = s.Str("x-algorand-format")
	}
	switch format {
	case "", "uint64":
		return "UInt64", nil
	case "int64":
		return "Int64", nil
	case "uint32":
		return "UInt32", nil
	case "int32":
		return "Int32", nil
	case "uint16":
		return "UInt16", nil
	case "uint8":
		return "UInt8", nil
	}
	return "", fmt.Errorf("unsupported integer format %q", format)
}

// schemaModel declares the struct of a component schema.
func (b *builder) schemaModel(name string, s *spec.Obj) error {
	source := "schema " + name
	if b.sources[name] == source {
		return nil
	}
	// Reserve the name before building, so that a recursive reference finds it.
	d := &structDecl{name: name}
	if _, err := b.addDecl(d, source, b.protocol[name]); err != nil {
		return err
	}
	built, err := b.structDecl(name, s, s.Str("description"), b.canonical[name], b.protocol[name], name)
	if err != nil {
		return fmt.Errorf("schema %s: %w", name, err)
	}
	*d = *built
	return nil
}

// structDecl builds the struct of an object schema. protocol is true for a struct in the
// AlgorandProtocol module. path names it in errors.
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
	addName := func(swiftName, source string) error {
		if prev, ok := names[swiftName]; ok {
			return fmt.Errorf("%s and %s would both be named %s", prev, source, swiftName)
		}
		names[swiftName] = source
		return nil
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
		swiftName := lowerCamel(embedded)
		if err := addName(swiftName, "allOf part "+embedded); err != nil {
			return nil, err
		}
		st := site{owner: d, path: path + "." + embedded, nestedName: embedded, canonical: canonical, protocol: protocol}
		typ, zero, err := b.resolve(part, st)
		if err != nil {
			return nil, fmt.Errorf("allOf part %s: %w", embedded, err)
		}
		d.fields = append(d.fields, field{name: ident(swiftName), doc: target.Str("description"), typ: typ, zero: zero, embedded: true})
	}
	if err := addProps(s, "properties"); err != nil {
		return nil, err
	}

	sorted := make([]string, 0, len(props))
	for key := range props {
		sorted = append(sorted, key)
	}
	sort.Strings(sorted)
	for _, key := range sorted {
		p, isRequired := props[key].p, props[key].required
		goName := p.Str("x-go-name")
		if goName == "" {
			goName = upperCamel(key)
		}
		swiftName := lowerCamel(goName)
		if err := addName(swiftName, "property "+key); err != nil {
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
		typ, zero, err := b.resolve(p, st)
		if err != nil {
			return nil, fmt.Errorf("property %s: %w", key, err)
		}
		nullable := p.Get("x-nullable") == true
		f := field{key: key, name: ident(swiftName), doc: propertyDoc(p, b.root), typ: typ}
		if canonical {
			// A nil Go map or slice encodes like an empty one, so only a nullable reference,
			// a pointer to a struct, is optional.
			f.optional = nullable && schemaRef(p) != ""
			f.zero = zero
		} else {
			f.optional = nullable || !isRequired
		}
		d.fields = append(d.fields, f)
	}
	return d, nil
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

// enum declares a top-level enum, in the AlgorandProtocol module if protocol is true, and returns
// its name. Enums with the same name and values, such as a property's and a parameter's, are one
// declaration. An enum whose name is taken by a different one is named fallback instead, if
// fallback is not empty. x-enum-descriptions documents its values.
func (b *builder) enum(name, fallback string, s *spec.Obj, protocol bool) (string, error) {
	d := &enumDecl{name: name, doc: s.Str("description")}
	seen := map[string]string{}
	for _, v := range s.Arr("enum") {
		str, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("enum value %v is not a string", v)
		}
		c := enumCaseName(str)
		if prev, ok := seen[c]; ok {
			return "", fmt.Errorf("enum values %q and %q would both be named %s", prev, str, c)
		}
		seen[c] = str
		d.values = append(d.values, str)
	}
	docs := s.Arr("x-enum-descriptions")
	if len(docs) != 0 && len(docs) != len(d.values) {
		return "", fmt.Errorf("x-enum-descriptions has %d entries for %d values", len(docs), len(d.values))
	}
	for _, doc := range docs {
		d.docs = append(d.docs, fmt.Sprint(doc))
	}
	source := "enum (" + strings.Join(d.values, ", ") + ")"
	if prev, ok := b.sources[name]; (ok && prev != source || !validTypeName(name)) && fallback != "" {
		d.name = fallback
	}
	_, err := b.addDecl(d, source, protocol)
	return d.name, err
}

// intEnum declares a top-level integer enum, in the AlgorandProtocol module if protocol is true,
// and returns its name and zero value. x-enum-varnames names its values and x-enum-descriptions
// documents them. Enums with the same name and values are one declaration.
func (b *builder) intEnum(name string, s *spec.Obj, protocol bool) (string, string, error) {
	raw, err := integerType(s)
	if err != nil {
		return "", "", err
	}
	values, names, docs := s.Arr("enum"), s.Arr("x-enum-varnames"), s.Arr("x-enum-descriptions")
	if len(names) != len(values) {
		return "", "", fmt.Errorf("integer enum needs a name in x-enum-varnames for each of its %d values", len(values))
	}
	if len(docs) != 0 && len(docs) != len(values) {
		return "", "", fmt.Errorf("x-enum-descriptions has %d entries for %d values", len(docs), len(values))
	}
	d := &intEnumDecl{name: name, doc: s.Str("description"), rawType: raw}
	zero := ".init(rawValue: 0)"
	seenCase, seenValue := map[string]string{}, map[string]bool{}
	var parts []string
	for i, v := range values {
		// The spec is decoded with json.Number, so integers keep their exact text.
		n, ok := v.(json.Number)
		if !ok {
			return "", "", fmt.Errorf("integer enum value %v is not an integer", v)
		}
		if _, err := strconv.ParseUint(n.String(), 10, 64); err != nil {
			if _, err := strconv.ParseInt(n.String(), 10, 64); err != nil {
				return "", "", fmt.Errorf("integer enum value %v is not an integer", v)
			}
		}
		value := n.String()
		caseName, ok := names[i].(string)
		if !ok || caseName == "" {
			return "", "", fmt.Errorf("x-enum-varnames entry %v is not a name", names[i])
		}
		c := enumCaseName(caseName)
		if prev, ok := seenCase[c]; ok {
			return "", "", fmt.Errorf("enum names %q and %q would both be named %s", prev, caseName, c)
		}
		if seenValue[value] {
			return "", "", fmt.Errorf("enum value %s is listed twice", value)
		}
		seenCase[c], seenValue[value] = caseName, true
		ec := intEnumCase{name: caseName, value: value}
		if len(docs) != 0 {
			ec.doc = fmt.Sprint(docs[i])
		}
		d.cases = append(d.cases, ec)
		parts = append(parts, value+"="+caseName)
		if value == "0" {
			zero = "." + c
		}
	}
	_, err = b.addDecl(d, "enum ("+strings.Join(parts, ", ")+")", protocol)
	return name, zero, err
}

// operation builds the client method of an operation.
func (b *builder) operation(path, method string, item, op *spec.Obj) (operation, error) {
	opID := op.Str("operationId")
	if opID == "" {
		return operation{}, fmt.Errorf("no operationId")
	}
	pascal := upperCamel(opID)
	o := operation{
		method: strings.ToUpper(method),
		path:   path,
		name:   ident(lowerCamel(pascal)),
		doc:    op.Str("description"),
	}
	if o.doc == "" {
		o.doc = op.Str("summary")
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
		st := site{path: opID + "." + name, nestedName: upperCamel(name), enumFallback: pascal + upperCamel(name),
			prefix: b.api.namespace + "."}
		if e.component != "" {
			st.nestedName = upperCamel(e.component)
		}
		var typ string
		if in == "body" {
			typ, err = b.bodyType(p, st, &o)
		} else {
			if p.Has("type") || schemaRef(p) != "" || p.Has("enum") {
				typ, _, err = b.resolve(p, st)
			} else {
				err = fmt.Errorf("parameter has no type")
			}
		}
		if err != nil {
			return o, fmt.Errorf("parameter %s: %w", name, err)
		}
		if in != "body" && (strings.HasPrefix(typ, "[") && strings.Contains(typ, ":") || typ == "WireValue" || typ == "ByteString") {
			return o, fmt.Errorf("parameter %s: type %s cannot be used in a path or query", name, typ)
		}
		id := ident(lowerCamel(upperCamel(name)))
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

	if err := b.result(&o, resp, respName, pascal, respFormats); err != nil {
		return o, err
	}
	return o, nil
}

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
		return "Data", nil
	}
	switch {
	case types["application/msgpack"]:
		o.bodyContentType = "application/msgpack"
	case types["application/json"] || len(types) == 0:
		o.bodyContentType = "application/json"
	default:
		return "", fmt.Errorf("unsupported body media type %s", first)
	}
	typ, _, err := b.resolve(s, st)
	return typ, err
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
			o.result, o.resultKind = "Data", resultData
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
		o.result = b.api.namespace + "." + name
		return nil
	}
	typ, _, err := b.resolve(s, site{path: pascal + ".response", nestedName: pascal + "Response", prefix: b.api.namespace + "."})
	o.result = typ
	return err
}

// reservedNames are the types that generated code refers to; a declaration with one of these
// names would shadow it.
var reservedNames = map[string]bool{
	"Data": true, "String": true, "Bool": true, "Int": true, "Int32": true, "Int64": true,
	"UInt8": true, "UInt16": true, "UInt32": true, "UInt64": true, "Double": true, "Array": true,
	"Dictionary": true, "Optional": true, "Error": true, "URL": true, "URLSession": true,
	"Address": true, "BlockHash": true, "SHA512_256Digest": true, "TransactionID": true, "ByteString": true, "WireValue": true, "WireContext": true, "WireObject": true,
	"WireObjectBuilder": true, "WireError": true, "WireStringEnum": true, "WireIntegerEnum": true, "WireConvertible": true,
	"QueryItems": true, "APIRequest": true, "APIError": true, "HTTPTransport": true,
	ProtocolModule: true, HTTPModule: true, "AlgorandAlgod": true, "AlgorandIndexer": true,
}

// validTypeName reports whether a declaration can have the given name: Swift reserves some
// names for type members, and the others would shadow a type that the generated code uses.
func validTypeName(name string) bool {
	return !reservedNames[name] && name != "Type" && name != "Self" && name != "Protocol" && name != "Any"
}

// checkNames rejects declarations that would shadow a type the generated code refers to.
func checkNames(a *api) error {
	var check func(d decl, scope string) error
	check = func(d decl, scope string) error {
		if !validTypeName(d.declName()) || d.declName() == a.namespace || d.declName() == a.client {
			return fmt.Errorf("%s%s would shadow a type that the generated code uses", scope, d.declName())
		}
		if s, ok := d.(*structDecl); ok {
			for _, n := range s.nested {
				if err := check(n, scope+s.name+"."); err != nil {
					return err
				}
			}
		}
		return nil
	}
	// A nested type with the name of a top-level one, in the namespace or the AlgorandProtocol
	// module, would shadow it inside its struct.
	topLevel := func(name string) (string, bool) {
		if _, ok := a.protocol[name]; ok {
			return ProtocolModule + "." + name, true
		}
		if _, ok := a.decls[name]; ok {
			return a.namespace + "." + name, true
		}
		return "", false
	}
	var checkNested func(s *structDecl, scope string) error
	checkNested = func(s *structDecl, scope string) error {
		for _, n := range s.nested {
			if shadowed, ok := topLevel(n.declName()); ok {
				return fmt.Errorf("%s%s.%s would shadow %s", scope, s.name, n.declName(), shadowed)
			}
			if ns, ok := n.(*structDecl); ok {
				if err := checkNested(ns, scope+s.name+"."); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, set := range []struct {
		decls map[string]decl
		scope string
	}{{a.protocol, ProtocolModule + "."}, {a.decls, a.namespace + "."}} {
		for _, d := range set.decls {
			if err := check(d, set.scope); err != nil {
				return err
			}
			if s, ok := d.(*structDecl); ok {
				if err := checkNested(s, set.scope); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
