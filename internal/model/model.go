// Package model walks normalized OpenAPI 3 documents (loaded with spec.AlgodNoLegacy /
// spec.IndexerNoLegacy) into a language-neutral representation of protocol models, API models,
// enums, exclusive unions, tagged unions, and client operations.
package model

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

// TypeKind identifies the semantic kind of a resolved schema type.
type TypeKind int

const (
	TypeUint64 TypeKind = iota
	TypeInt64
	TypeUint32
	TypeInt32
	TypeUint16
	TypeUint8
	TypeFloat64
	TypeBool
	TypeString
	TypeByteString
	TypeAddress
	TypeBlockHash
	TypeDigest
	TypeBytes
	TypeFixedBytes
	TypeRawBytes
	TypeWireValue
	TypeArray
	TypeMap
	TypeNamed
)

// Type is a language-neutral resolved type.
type Type struct {
	Kind   TypeKind
	Name   string // language type name for TypeNamed
	Schema string // original schema name for TypeNamed when built from a component schema
	Length int    // byte length for TypeFixedBytes
	Key    *Type  // key type for TypeMap
	Elem   *Type  // element type for TypeArray and value type for TypeMap
}

// ContainsKind reports whether t or any nested Key/Elem type has one of kinds.
func (t Type) ContainsKind(kinds ...TypeKind) bool {
	for _, k := range kinds {
		if t.Kind == k {
			return true
		}
	}
	if t.Key != nil && t.Key.ContainsKind(kinds...) {
		return true
	}
	if t.Elem != nil && t.Elem.ContainsKind(kinds...) {
		return true
	}
	return false
}

// Config configures how Build maps names and checks constraints for a target language.
type Config struct {
	// TypeRenames maps component schema names to target type names (e.g. "Box" -> "AppBox").
	TypeRenames map[string]string
	// MemberRenames overrides member names, keyed by "<TypeName>.<wire-key>" or
	// "<TypeName>.<EmbeddedSchema>".
	MemberRenames map[string]string
	// MemberName formats an UpperCamel Go/spec name into a struct field / parameter identifier.
	MemberName func(goName string) string
	// MethodName formats an UpperCamel operation name (after stripping leading "Get") into a
	// client method identifier.
	MethodName func(pascal string) string
	// EnumVariant formats an enum value or x-enum-varnames entry into a case name.
	EnumVariant func(name string) string
	// UnionVariant formats an exclusive-union case name. If nil, EnumVariant is used.
	UnionVariant func(name string) string
	// UnknownVariant is the reserved case name for unlisted enum/tagged values (e.g. "Unknown"
	// or "unknown").
	UnknownVariant string
	// RawMember is the name of the field in a tagged union's unknown case holding raw entries.
	RawMember string
	// ParamsArg is the parameter name for an operation's optional params struct (e.g. "params").
	ParamsArg string
	// ClientMethods are method names reserved by the client type itself.
	ClientMethods map[string]bool
	// ValidIdent reports whether a formatted identifier (field, param, enum case, method) is valid.
	ValidIdent func(string) bool
	// ValidTypeName reports whether a top-level declaration name is valid and not reserved.
	ValidTypeName func(string) bool
	// FileKey maps a top-level type name to its file/module key to detect filename collisions.
	// If nil, no filename-collision check is performed.
	FileKey func(typeName string) string
	// CheckRecursion rejects value-type cycles not broken by an array or map.
	CheckRecursion bool
}

func (c Config) typeName(schema string) string {
	if r, ok := c.TypeRenames[schema]; ok {
		return r
	}
	return schema
}

func (c Config) unionVariant(name string) string {
	if c.UnionVariant != nil {
		return c.UnionVariant(name)
	}
	return c.EnumVariant(name)
}

// Field is a field of a StructDecl.
type Field struct {
	Key  string // the key in the spec, such as "amount" or "snd"
	Name string // the language identifier, escaped if it is a keyword
	Doc  string
	Type Type // the type, without optional wrapper
	// Optional is true when the field is optional (Option<T> / T?).
	Optional bool
	// ZeroIsNone is true for an optional field of a protocol structure marked
	// x-algorand-zero-is-none, whose zero value means that it is unset.
	ZeroIsNone bool
	// EmptyDefault is true for an array or map of a REST model that may be absent, which is
	// empty when absent and omitted when empty, rather than optional.
	EmptyDefault bool
	// Embedded is true for a member built from an allOf $ref, whose fields are encoded in the
	// struct's own map, as Go encodes an embedded struct. Key is empty.
	Embedded bool
	// Union is the enum of an x-algorand-exclusive property set, which this optional field holds
	// in place of the set's properties, or nil. Key is empty: each case has its own.
	Union *UnionDecl
	// Tagged is the enum of a named x-algorand-tagged union, which this field holds in place of
	// its members, or nil. Key is empty.
	Tagged *TaggedDecl
}

// StructDecl is a generated struct, from a schema with properties.
type StructDecl struct {
	Name string
	Doc  string
	// Canonical is true for the protocol structures that algod encodes with Algorand's canonical
	// msgpack encoding, such as Block and SignedTransaction.
	Canonical bool
	Fields    []Field
}

// EnumDecl is a generated open string enum: a variant per value, and unknown for any other.
type EnumDecl struct {
	Name     string
	Doc      string
	Values   []string
	Variants []string
	Docs     []string
}

// IntEnumDecl is a generated open integer enum, from an integer schema with enum and
// x-enum-varnames, such as OnCompletion.
type IntEnumDecl struct {
	Name    string
	Doc     string
	RawType Type
	Cases   []IntEnumCase
}

// IntEnumCase is a named value of an IntEnumDecl.
type IntEnumCase struct {
	Name    string // the name in x-enum-varnames, such as "NoOp"
	Variant string // the target variant name
	Value   string // the value, such as "0"
	Doc     string // from x-enum-descriptions
}

// UnionDecl is a generated enum from x-algorand-exclusive.
type UnionDecl struct {
	Name  string
	Doc   string
	Kind  string // the string enum whose values are the cases' keys, such as SigType
	Cases []UnionCase
}

// UnionCase is a case of a UnionDecl.
type UnionCase struct {
	Key         string // the property's key, a value of the kind enum, such as "msig"
	Name        string // the target variant name
	KindVariant string // the kind enum's variant for Key
	Type        Type   // the type of the property
	Doc         string // the kind enum's x-enum-descriptions entry, or the property's description
}

// TaggedDecl is a generated enum from x-algorand-tagged.
type TaggedDecl struct {
	Name        string
	Doc         string
	Tag         Field
	Members     []Field
	RawExcluded []string
	Variants    []TaggedVariant
	Standalone  bool
	TagInt      bool
}

// TaggedVariant is a case of a TaggedDecl.
type TaggedVariant struct {
	Name       string
	Doc        string
	TagVariant string
	Member     int
	Unused     []int
	ZeroTag    bool
}

// HasEmbedded reports whether one of d's members is an allOf part.
func (d *TaggedDecl) HasEmbedded() bool {
	for _, m := range d.Members {
		if m.Embedded {
			return true
		}
	}
	return false
}

// Decl is any top-level generated type declaration.
type Decl interface{ DeclName() string }

func (d *StructDecl) DeclName() string  { return d.Name }
func (d *EnumDecl) DeclName() string    { return d.Name }
func (d *IntEnumDecl) DeclName() string { return d.Name }
func (d *UnionDecl) DeclName() string   { return d.Name }
func (d *TaggedDecl) DeclName() string  { return d.Name }

// Param is a parameter of an Operation.
type Param struct {
	Name     string // the name in the spec
	Ident    string // the target argument or field name
	Doc      string
	Type     Type // the type, without optional wrapper
	Required bool
}

// ResultKind is how an operation's response body is returned.
type ResultKind int

const (
	ResultVoid ResultKind = iota
	ResultModel
	ResultData
	ResultText
)

// Operation is a client method.
type Operation struct {
	Method          string
	Path            string
	Name            string
	Doc             string
	PathParams      []Param
	QueryParams     []Param
	Body            *Param
	BodyContentType string
	BodyRaw         bool
	ParamsStruct    string
	Result          *Type
	ResultKind      ResultKind
	Msgpack         bool
	FormatParam     bool
}

// OptionalParams returns the parameters that the operation's params struct holds.
func (o *Operation) OptionalParams() []Param {
	var out []Param
	for _, p := range o.QueryParams {
		if !p.Required {
			out = append(out, p)
		}
	}
	if o.Body != nil && !o.Body.Required {
		out = append(out, *o.Body)
	}
	return out
}

// RequiredParams returns the operation's path parameters followed by its other required
// parameters.
func (o *Operation) RequiredParams() []Param {
	params := append([]Param(nil), o.PathParams...)
	for _, p := range o.QueryParams {
		if p.Required {
			params = append(params, p)
		}
	}
	if o.Body != nil && o.Body.Required {
		params = append(params, *o.Body)
	}
	return params
}

// API is the walked form of one spec.
type API struct {
	Name       string // "algod" or "indexer"
	Namespace  string // "Algod"
	Client     string // "AlgodClient"
	AuthHeader string
	Doc        string
	Decls      map[string]Decl
	Protocol   map[string]Decl
	Ops        []Operation
}

// SortedNames returns the sorted keys of decls.
func SortedNames(decls map[string]Decl) []string {
	names := make([]string, 0, len(decls))
	for n := range decls {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// BuildAPIs loads and builds both the algod and indexer specs with the NoLegacy settings.
func BuildAPIs(algodSpec, indexerSpec string, cfg Config) ([]*API, error) {
	var apis []*API
	for _, in := range []struct {
		path   string
		compat spec.Compat
	}{{algodSpec, spec.AlgodNoLegacy}, {indexerSpec, spec.IndexerNoLegacy}} {
		doc, err := spec.LoadDocument(in.path, in.compat)
		if err != nil {
			return nil, err
		}
		a, err := Build(doc, in.compat, cfg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", in.path, err)
		}
		apis = append(apis, a)
	}
	return apis, nil
}

// Builder builds an API from a normalized document. Exported for unit tests.
type Builder struct {
	Root      *spec.Obj
	API       *API
	Cfg       Config
	Sources   map[string]string
	Canonical map[string]bool
	Protocol  map[string]bool
}

// NewBuilder returns an initialized Builder for unit tests.
func NewBuilder(root *spec.Obj, cfg Config) *Builder {
	return &Builder{
		Root: root,
		API: &API{
			Name:      "test",
			Namespace: "Test",
			Client:    "TestClient",
			Decls:     map[string]Decl{},
			Protocol:  map[string]Decl{},
		},
		Cfg:       cfg,
		Sources:   map[string]string{},
		Canonical: map[string]bool{},
		Protocol:  map[string]bool{},
	}
}

type site struct {
	owner        *StructDecl
	path         string
	nestedName   string
	enumFallback string
	canonical    bool
	protocol     bool
	inArray      bool
	lossy        bool
}

// Build walks a normalized OpenAPI document into an API according to cfg.
func Build(root *spec.Obj, compat spec.Compat, cfg Config) (*API, error) {
	ns := strings.ToUpper(compat.Name[:1]) + compat.Name[1:]
	b := &Builder{
		Root: root,
		API: &API{
			Name:       compat.Name,
			Namespace:  ns,
			Client:     ns + "Client",
			AuthHeader: compat.AuthHeader,
			Doc:        root.Obj("info").Str("description"),
			Decls:      map[string]Decl{},
			Protocol:   map[string]Decl{},
		},
		Cfg:       cfg,
		Sources:   map[string]string{},
		Canonical: canonicalSchemas(root),
		Protocol:  map[string]bool{},
	}
	schemas := root.Obj("components").Obj("schemas")
	roots := protocolRoots(root)
	for _, name := range roots {
		if !schemas.Obj(name).Has("x-algorand-format") {
			return nil, fmt.Errorf("schema %s is marked x-algorand-consensus but has no x-algorand-format", name)
		}
		for n := range referencedSchemas(root, name) {
			b.Protocol[n] = true
		}
	}
	for _, name := range roots {
		if err := b.SchemaModel(name, schemas.Obj(name)); err != nil {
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
			b.API.Ops = append(b.API.Ops, o)
		}
	}
	sort.SliceStable(b.API.Ops, func(i, j int) bool { return b.API.Ops[i].Name < b.API.Ops[j].Name })
	for i := 1; i < len(b.API.Ops); i++ {
		if b.API.Ops[i].Name == b.API.Ops[i-1].Name {
			return nil, fmt.Errorf("two operations are named %s", b.API.Ops[i].Name)
		}
	}
	if err := CheckNames(b.API, cfg); err != nil {
		return nil, err
	}
	if cfg.CheckRecursion {
		if err := CheckRecursion(b.API); err != nil {
			return nil, err
		}
	}
	return b.API, nil
}

var httpMethods = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true, "options": true, "head": true, "patch": true,
}

func hasIgnoredTag(o *spec.Obj) bool {
	for _, t := range o.Arr("tags") {
		if t == "private" || t == "experimental" {
			return true
		}
	}
	return false
}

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

func canonicalSchemas(root *spec.Obj) map[string]bool {
	var names []string
	for _, name := range root.Obj("components").Obj("schemas").Keys {
		if root.Obj("components").Obj("schemas").Obj(name).Has("x-algorand-format") {
			names = append(names, name)
		}
	}
	return referencedSchemas(root, names...)
}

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

func (b *Builder) addDecl(d Decl, source string, protocol bool) (Decl, error) {
	name := d.DeclName()
	if prev, ok := b.Sources[name]; ok {
		if prev != source {
			return nil, fmt.Errorf("%s and %s would both generate %s", prev, source, name)
		}
		if existing, ok := b.API.Protocol[name]; ok {
			return existing, nil
		}
		if protocol {
			return nil, fmt.Errorf("%s is needed by the protocol models but is declared in %s", name, b.API.Name)
		}
		return b.API.Decls[name], nil
	}
	b.Sources[name] = source
	if protocol {
		b.API.Protocol[name] = d
	} else {
		b.API.Decls[name] = d
	}
	return d, nil
}

// CheckSupported rejects schema constructs that the generated types cannot represent.
func CheckSupported(s *spec.Obj) error {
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
			if err := CheckSupported(part); err != nil {
				return err
			}
			if part.Has("allOf") || part.Has("additionalProperties") {
				return fmt.Errorf("an inline allOf part may only declare properties")
			}
		}
	}
	return nil
}

// Composed reports whether a schema is an object composed with allOf, rather than a reference
// to another schema wrapped in a single-element allOf.
func Composed(s *spec.Obj) bool {
	all := s.Arr("allOf")
	return len(all) > 1 || len(all) == 1 && (schemaRef(s) == "" || s.Has("properties"))
}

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

func hasMapValue(s *spec.Obj) bool {
	ap, ok := s.Get("additionalProperties").(*spec.Obj)
	return ok && len(ap.Keys) > 0
}

func (b *Builder) resolve(s *spec.Obj, st site) (Type, error) {
	if s == nil {
		return Type{}, fmt.Errorf("missing schema")
	}
	if err := CheckSupported(s); err != nil {
		return Type{}, err
	}

	if ref := schemaRef(s); ref != "" {
		if !strings.HasPrefix(ref, schemaPrefix) {
			return Type{}, fmt.Errorf("unsupported $ref %s", ref)
		}
		name := ref[len(schemaPrefix):]
		target, ok := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
		if !ok {
			return Type{}, fmt.Errorf("unresolvable $ref %s", ref)
		}
		switch {
		case target.Has("properties") || Composed(target):
			if err := b.SchemaModel(name, target); err != nil {
				return Type{}, err
			}
			return Type{Kind: TypeNamed, Name: b.Cfg.typeName(name), Schema: name}, nil
		case target.Has("enum") && target.Str("type") == "integer":
			enumName, err := b.intEnum(name, target, b.Protocol[name])
			if err != nil {
				return Type{}, err
			}
			return Type{Kind: TypeNamed, Name: enumName, Schema: name}, nil
		case target.Has("enum"):
			enumName, err := b.enum(name, "", target, b.Protocol[name])
			if err != nil {
				return Type{}, err
			}
			return Type{Kind: TypeNamed, Name: enumName, Schema: name}, nil
		default:
			return b.resolve(target, st)
		}
	}

	if s.Has("enum") && s.Str("type") == "integer" {
		enumName, err := b.intEnum(st.nestedName, s, st.protocol)
		if err != nil {
			return Type{}, err
		}
		return Type{Kind: TypeNamed, Name: enumName}, nil
	}
	if s.Has("enum") {
		if t := s.Str("type"); t != "string" && t != "" {
			return Type{}, fmt.Errorf("enum of type %s is not supported", t)
		}
		fallback := st.enumFallback
		if fallback == "" && st.owner != nil {
			fallback = st.owner.Name + st.nestedName
		}
		enumName, err := b.enum(st.nestedName, fallback, s, st.protocol)
		if err != nil {
			return Type{}, err
		}
		return Type{Kind: TypeNamed, Name: enumName}, nil
	}

	switch t := s.Str("type"); t {
	case "integer":
		return integerType(s)
	case "number":
		return Type{Kind: TypeFloat64}, nil
	case "boolean":
		return Type{Kind: TypeBool}, nil
	case "string":
		switch {
		case s.Get("x-algorand-lossy-json") == true || st.lossy:
			return Type{Kind: TypeByteString}, nil
		case s.Str("x-algorand-format") == "Address":
			return Type{Kind: TypeAddress}, nil
		case s.Str("x-algorand-format") == "BlockHash":
			return Type{Kind: TypeBlockHash}, nil
		case s.Str("x-algorand-format") == "Digest":
			return Type{Kind: TypeDigest}, nil
		case s.Str("format") == "byte", s.Str("format") == "binary", s.Str("x-algorand-format") == "base64":
			if n := s.Get("x-algorand-byte-length"); n != nil {
				num, _ := n.(json.Number)
				length, err := strconv.Atoi(string(num))
				if err != nil || length < 1 {
					return Type{}, fmt.Errorf("x-algorand-byte-length %v is not a positive integer", n)
				}
				return Type{Kind: TypeFixedBytes, Length: length}, nil
			}
			return Type{Kind: TypeBytes}, nil
		}
		return Type{Kind: TypeString}, nil
	case "array":
		items := s.Obj("items")
		if items == nil {
			return Type{}, fmt.Errorf("array without items")
		}
		ist := st
		ist.inArray = true
		ist.lossy = s.Get("x-algorand-lossy-json") == true
		elem, err := b.resolve(items, ist)
		if err != nil {
			return Type{}, err
		}
		return Type{Kind: TypeArray, Elem: &elem}, nil
	case "object", "":
		switch {
		case s.Has("properties") || Composed(s):
			name := st.nestedName
			if st.inArray {
				name += "Item"
			}
			if st.owner != nil {
				name = st.owner.Name + name
			}
			d, err := b.structDecl(name, s, s.Str("description"), st.canonical, st.protocol, st.path)
			if err != nil {
				return Type{}, err
			}
			if _, err := b.addDecl(d, "property "+st.path, st.protocol); err != nil {
				return Type{}, err
			}
			return Type{Kind: TypeNamed, Name: name}, nil
		case hasMapValue(s):
			key, err := mapKeyType(s, st.canonical)
			if err != nil {
				return Type{}, err
			}
			vst := st
			vst.inArray, vst.lossy = false, false
			value, err := b.resolve(s.Obj("additionalProperties"), vst)
			if err != nil {
				return Type{}, err
			}
			return Type{Kind: TypeMap, Key: &key, Elem: &value}, nil
		case t == "object":
			return Type{Kind: TypeWireValue}, nil
		}
	}
	return Type{}, fmt.Errorf("schema has neither a type nor a $ref")
}

func mapKeyType(s *spec.Obj, canonical bool) (Type, error) {
	switch f := s.Str("x-algorand-key-format"); f {
	case "uint64":
		return Type{Kind: TypeUint64}, nil
	case "string":
		if canonical {
			return Type{Kind: TypeByteString}, nil
		}
		return Type{Kind: TypeString}, nil
	case "bytes":
		return Type{Kind: TypeBytes}, nil
	case "object":
		return Type{Kind: TypeWireValue}, nil
	case "":
		if canonical {
			return Type{}, fmt.Errorf("map in a protocol structure has no x-algorand-key-format")
		}
		return Type{Kind: TypeString}, nil
	default:
		return Type{}, fmt.Errorf("unsupported x-algorand-key-format %q", f)
	}
}

func integerType(s *spec.Obj) (Type, error) {
	format := s.Str("format")
	if format == "" {
		format = s.Str("x-algorand-format")
	}
	switch format {
	case "", "uint64":
		return Type{Kind: TypeUint64}, nil
	case "int64":
		return Type{Kind: TypeInt64}, nil
	case "uint32":
		return Type{Kind: TypeUint32}, nil
	case "int32":
		return Type{Kind: TypeInt32}, nil
	case "uint16":
		return Type{Kind: TypeUint16}, nil
	case "uint8":
		return Type{Kind: TypeUint8}, nil
	}
	return Type{}, fmt.Errorf("unsupported integer format %q", format)
}

// SchemaModel declares the model of a component schema.
func (b *Builder) SchemaModel(name string, s *spec.Obj) error {
	source := "schema " + name
	targetName := b.Cfg.typeName(name)
	if b.Sources[targetName] == source {
		return nil
	}
	if s.Has("x-algorand-tagged") && !s.Obj("x-algorand-tagged").Has("name") {
		d := &TaggedDecl{Name: targetName}
		if _, err := b.addDecl(d, source, b.Protocol[name]); err != nil {
			return err
		}
		if err := b.tagged(d, name, s); err != nil {
			return fmt.Errorf("schema %s: x-algorand-tagged: %w", name, err)
		}
		return nil
	}
	d := &StructDecl{Name: targetName}
	if _, err := b.addDecl(d, source, b.Protocol[name]); err != nil {
		return err
	}
	built, err := b.structDecl(targetName, s, s.Str("description"), b.Canonical[name], b.Protocol[name], name)
	if err != nil {
		return fmt.Errorf("schema %s: %w", name, err)
	}
	*d = *built
	return nil
}

func (b *Builder) structDecl(name string, s *spec.Obj, doc string, canonical, protocol bool, path string) (*StructDecl, error) {
	if err := CheckSupported(s); err != nil {
		return nil, err
	}
	d := &StructDecl{Name: name, Doc: doc, Canonical: canonical}
	type property struct {
		p        *spec.Obj
		required bool
	}
	props := map[string]property{}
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
	addName := func(memberName, source string) error {
		if !b.Cfg.ValidIdent(memberName) {
			return fmt.Errorf("%s would be named %s, which is not an identifier", source, memberName)
		}
		if prev, ok := names[memberName]; ok {
			return fmt.Errorf("%s and %s would both be named %s", prev, source, memberName)
		}
		names[memberName] = source
		return nil
	}

	var tagged *TaggedDecl
	var taggedField *Field
	var taggedKeys, taggedRefs map[string]bool
	if ext := s.Obj("x-algorand-tagged"); ext != nil {
		if !canonical {
			return nil, fmt.Errorf("x-algorand-tagged: only protocol structures can be tagged unions")
		}
		tagged = &TaggedDecl{Name: ext.Str("name"), Doc: ext.Str("description")}
		if !b.Cfg.ValidTypeName(tagged.Name) {
			return nil, fmt.Errorf("x-algorand-tagged: name %q is not a type name", tagged.Name)
		}
		taggedKeys, taggedRefs = taggedMembers(ext)
		fieldName := ext.Str("field")
		if fieldName == "" {
			fieldName = tagged.Name
		}
		taggedField = &Field{
			Name:   b.Cfg.MemberName(fieldName),
			Doc:    tagged.Doc,
			Type:   Type{Kind: TypeNamed, Name: tagged.Name},
			Tagged: tagged,
		}
		if err := addName(taggedField.Name, "x-algorand-tagged "+tagged.Name); err != nil {
			return nil, err
		}
	}
	placeTagged := func() {
		if taggedField != nil {
			d.Fields = append(d.Fields, *taggedField)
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
		target, ok := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
		if !ok {
			return nil, fmt.Errorf("unresolvable $ref %s", ref)
		}
		if !target.Has("properties") && !Composed(target) {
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
		goName := part.Str("x-go-name")
		if goName == "" {
			goName = embedded
		}
		memberName := b.Cfg.MemberName(goName)
		if r, ok := b.Cfg.MemberRenames[d.Name+"."+embedded]; ok {
			memberName = r
		}
		st := site{owner: d, path: path + "." + embedded, nestedName: embedded, canonical: canonical, protocol: protocol}
		typ, err := b.resolve(part, st)
		if err != nil {
			return nil, fmt.Errorf("allOf part %s: %w", embedded, err)
		}
		f := Field{Name: memberName, Doc: target.Str("description"), Type: typ, Embedded: true}
		if taggedRefs[ref] {
			placeTagged()
			if err := b.addTaggedMember(tagged, f, "allOf part "+embedded); err != nil {
				return nil, err
			}
			continue
		}
		if err := addName(memberName, "allOf part "+embedded); err != nil {
			return nil, err
		}
		d.Fields = append(d.Fields, f)
	}
	if err := addProps(s, "properties"); err != nil {
		return nil, err
	}

	var union *UnionDecl
	var unionField *Field
	inUnion := map[string]bool{}
	if ext := s.Obj("x-algorand-exclusive"); ext != nil {
		var err error
		if union, err = b.exclusiveKeys(ext, s, canonical, path); err != nil {
			return nil, fmt.Errorf("x-algorand-exclusive: %w", err)
		}
		for _, c := range union.Cases {
			inUnion[c.Key] = true
		}
		fieldName := b.Cfg.MemberName(union.Name)
		if err := addName(fieldName, "x-algorand-exclusive "+union.Name); err != nil {
			return nil, err
		}
		unionField = &Field{
			Name:     fieldName,
			Doc:      union.Doc,
			Type:     Type{Kind: TypeNamed, Name: union.Name},
			Optional: true,
			Union:    union,
		}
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
				d.Fields = append(d.Fields, *unionField)
				unionField = nil
			}
			continue
		}
		p, isRequired := props[key].p, props[key].required
		goName := p.Str("x-go-name")
		if goName == "" {
			goName = UpperCamel(key)
		}
		memberName := b.Cfg.MemberName(goName)
		if r, ok := b.Cfg.MemberRenames[d.Name+"."+key]; ok {
			memberName = r
		}
		if err := addName(memberName, "property "+key); err != nil {
			return nil, err
		}
		propPath := path + "." + key
		st := site{
			owner:      d,
			path:       propPath,
			nestedName: UpperCamel(goName),
			canonical:  canonical,
			protocol:   protocol,
		}
		typ, err := b.resolve(p, st)
		if err != nil {
			return nil, fmt.Errorf("property %s: %w", key, err)
		}
		nullable := p.Get("x-nullable") == true
		f := Field{Key: key, Name: memberName, Doc: propertyDoc(p, b.Root), Type: typ}
		zeroIsNone := p.Get("x-algorand-zero-is-none") == true
		if zeroIsNone && (!canonical || schemaRef(p) != "" || nullable) {
			return nil, fmt.Errorf("property %s: x-algorand-zero-is-none is only for a protocol structure's inline, non-nullable properties", key)
		}
		if canonical {
			f.Optional = nullable && schemaRef(p) != "" || zeroIsNone
			f.ZeroIsNone = zeroIsNone
		} else {
			f.Optional = nullable || !isRequired
			if f.Optional && (typ.Kind == TypeArray || typ.Kind == TypeMap) {
				f.Optional, f.EmptyDefault = false, true
			}
		}
		d.Fields = append(d.Fields, f)
	}
	if tagged != nil {
		if err := b.taggedVariants(tagged, s.Obj("x-algorand-tagged"), s.Obj("properties")); err != nil {
			return nil, fmt.Errorf("x-algorand-tagged: %w", err)
		}
		unionKeys := map[string]bool{}
		for key := range taggedKeys {
			unionKeys[key] = true
		}
		for ref := range taggedRefs {
			target, _ := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
			partKeys, err := b.wireKeys(target)
			if err != nil {
				return nil, fmt.Errorf("x-algorand-tagged: %w", err)
			}
			for _, key := range partKeys {
				unionKeys[key] = true
			}
		}
		tagged.RawExcluded = []string{tagged.Tag.Key}
		for key := range keys {
			if !unionKeys[key] {
				tagged.RawExcluded = append(tagged.RawExcluded, key)
			}
		}
		sort.Strings(tagged.RawExcluded[1:])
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

func (b *Builder) exclusiveKeys(ext, s *spec.Obj, canonical bool, path string) (*UnionDecl, error) {
	if !canonical {
		return nil, fmt.Errorf("only protocol structures can have exclusive properties")
	}
	name := ext.Str("name")
	if !b.Cfg.ValidTypeName(name) {
		return nil, fmt.Errorf("name %q is not a type name", name)
	}
	kinds := ext.Obj("kinds")
	if kinds == nil || !strings.HasPrefix(kinds.Str("$ref"), schemaPrefix) {
		return nil, fmt.Errorf("kinds must reference a component schema")
	}
	target, ok := spec.ResolvePointer(b.Root, kinds.Str("$ref")).(*spec.Obj)
	if !ok || !target.Has("enum") || target.Str("type") != "string" {
		return nil, fmt.Errorf("kinds %s is not a string enum", kinds.Str("$ref"))
	}
	kind, err := b.resolve(kinds, site{path: path + ".x-algorand-exclusive", protocol: b.Protocol[kinds.Str("$ref")[len(schemaPrefix):]]})
	if err != nil {
		return nil, fmt.Errorf("kinds: %w", err)
	}
	u := &UnionDecl{Name: name, Doc: ext.Str("description"), Kind: kind.Name}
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
		named := key
		if i < len(varnames) {
			named = fmt.Sprint(varnames[i])
		}
		variant := b.Cfg.unionVariant(named)
		if !b.Cfg.ValidIdent(variant) {
			return nil, fmt.Errorf("kind %q would be named %s, which is not an identifier", key, variant)
		}
		if prev, ok := variants[variant]; ok {
			return nil, fmt.Errorf("kinds %q and %q would both be named %s", prev, key, variant)
		}
		variants[variant] = key
		c := UnionCase{Key: key, Name: variant, KindVariant: b.Cfg.EnumVariant(named), Doc: propertyDoc(props.Obj(key), b.Root)}
		if i < len(descriptions) {
			c.Doc = fmt.Sprint(descriptions[i])
		}
		u.Cases = append(u.Cases, c)
	}
	if len(u.Cases) == 0 {
		return nil, fmt.Errorf("kinds %s has no values", kind.Name)
	}
	return u, nil
}

func (b *Builder) tagged(d *TaggedDecl, schemaName string, s *spec.Obj) error {
	ext := s.Obj("x-algorand-tagged")
	if !b.Canonical[schemaName] {
		return fmt.Errorf("only protocol structures can be tagged unions")
	}
	if s.Has("allOf") || s.Has("additionalProperties") {
		return fmt.Errorf("a tagged union without a name may only declare properties")
	}
	d.Doc = s.Str("description")
	d.Standalone = true
	props := s.Obj("properties")
	if props == nil {
		return fmt.Errorf("a tagged union needs properties")
	}
	keys := append([]string(nil), props.Keys...)
	sort.Strings(keys)
	owner := &StructDecl{Name: d.Name}
	for _, key := range keys {
		if err := b.taggedProperty(d, owner, props.Obj(key), key, d.Name+"."+key); err != nil {
			return err
		}
	}
	if err := b.taggedVariants(d, ext, props); err != nil {
		return err
	}
	d.RawExcluded = []string{d.Tag.Key}
	for _, m := range d.Members {
		if !usedMember(d, m) {
			return fmt.Errorf("property %s is used by no variant", m.Key)
		}
	}
	return nil
}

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

func (b *Builder) taggedProperty(d *TaggedDecl, owner *StructDecl, p *spec.Obj, key, path string) error {
	if p.Get("x-nullable") == true {
		return fmt.Errorf("property %s is nullable", key)
	}
	goName := p.Str("x-go-name")
	if goName == "" {
		goName = UpperCamel(key)
	}
	st := site{owner: owner, path: path, nestedName: UpperCamel(goName), canonical: true, protocol: b.Protocol[owner.Name]}
	typ, err := b.resolve(p, st)
	if err != nil {
		return fmt.Errorf("property %s: %w", key, err)
	}
	name := b.Cfg.MemberName(goName)
	if r, ok := b.Cfg.MemberRenames[owner.Name+"."+key]; ok {
		name = r
	}
	return b.addTaggedMember(d, Field{Key: key, Name: name, Doc: propertyDoc(p, b.Root), Type: typ}, "property "+key)
}

func (b *Builder) addTaggedMember(d *TaggedDecl, f Field, source string) error {
	if !b.Cfg.ValidIdent(f.Name) {
		return fmt.Errorf("%s would be named %s, which is not an identifier", source, f.Name)
	}
	for _, m := range d.Members {
		if m.Name == f.Name {
			return fmt.Errorf("%s would be named %s, as another member of %s is", source, f.Name, d.Name)
		}
	}
	d.Members = append(d.Members, f)
	return nil
}

func usedMember(d *TaggedDecl, m Field) bool {
	if m.Key != "" && m.Key == d.Tag.Key {
		return true
	}
	for _, v := range d.Variants {
		if v.Member >= 0 && d.Members[v.Member].Name == m.Name {
			return true
		}
	}
	return false
}

func (b *Builder) taggedVariants(d *TaggedDecl, ext, props *spec.Obj) error {
	byKey, byRef := map[string]int{}, map[string]int{}
	for i, m := range d.Members {
		if m.Embedded {
			schema := m.Type.Schema
			if schema == "" {
				schema = m.Type.Name
			}
			byRef[schemaPrefix+schema] = i
		} else {
			byKey[m.Key] = i
		}
	}
	tagKey := ext.Str("tag")
	i, ok := byKey[tagKey]
	if !ok {
		return fmt.Errorf("tag %q is not a property", tagKey)
	}
	d.Tag = d.Members[i]
	if d.Tag.Name == b.Cfg.RawMember {
		return fmt.Errorf("tag %s would be named %s, as the %s case's raw entries are", tagKey, b.Cfg.RawMember, b.Cfg.UnknownVariant)
	}
	ref := schemaRef(props.Obj(tagKey))
	enum, _ := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
	if !strings.HasPrefix(ref, schemaPrefix) || enum == nil || !enum.Has("enum") {
		return fmt.Errorf("tag %s does not reference an enum schema", tagKey)
	}
	values, varnames, descriptions := enum.Arr("enum"), enum.Arr("x-enum-varnames"), enum.Arr("x-enum-descriptions")
	d.TagInt = enum.Str("type") == "integer"

	used := map[int]bool{i: true}
	variantNames := map[string]bool{b.Cfg.UnknownVariant: true}
	covered := map[int]bool{}
	for _, v := range ext.Arr("variants") {
		variant, ok := v.(*spec.Obj)
		if !ok {
			return fmt.Errorf("invalid variant %v", v)
		}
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
		vname := b.Cfg.EnumVariant(named)
		tv := TaggedVariant{Name: vname, TagVariant: vname, Member: -1, ZeroTag: value == "" || value == "0"}
		if !b.Cfg.ValidIdent(tv.Name) || variantNames[tv.Name] {
			return fmt.Errorf("variant %s would be named %s, which is not an identifier or is taken", value, tv.Name)
		}
		variantNames[tv.Name] = true
		if pos < len(descriptions) {
			tv.Doc = fmt.Sprint(descriptions[pos])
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
				return fmt.Errorf("member %s is used by two variants", d.Members[j].Name)
			}
			used[j] = true
			tv.Member = j
		}
		d.Variants = append(d.Variants, tv)
	}
	if len(covered) != len(values) {
		return fmt.Errorf("x-algorand-tagged needs a variant for each of the %d values of %s", len(values), ref)
	}
	for vi := range d.Variants {
		for j, m := range d.Members {
			if m.Key != tagKey && j != d.Variants[vi].Member {
				d.Variants[vi].Unused = append(d.Variants[vi].Unused, j)
			}
		}
	}
	return nil
}

func (b *Builder) unionCases(u *UnionDecl, s *spec.Obj, protocol bool, owner *StructDecl, path string) error {
	for i, c := range u.Cases {
		p := s.Obj("properties").Obj(c.Key)
		goName := p.Str("x-go-name")
		if goName == "" {
			goName = UpperCamel(c.Key)
		}
		st := site{owner: owner, path: path + "." + c.Key, nestedName: UpperCamel(goName), canonical: true, protocol: protocol}
		typ, err := b.resolve(p, st)
		if err != nil {
			return fmt.Errorf("property %s: %w", c.Key, err)
		}
		u.Cases[i].Type = typ
	}
	return nil
}

func (b *Builder) wireKeys(s *spec.Obj) ([]string, error) {
	var keys []string
	for _, v := range s.Arr("allOf") {
		part, ok := v.(*spec.Obj)
		if !ok {
			return nil, fmt.Errorf("invalid allOf part")
		}
		if ref := part.Str("$ref"); ref != "" {
			target, ok := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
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

func (b *Builder) enum(name, fallback string, s *spec.Obj, protocol bool) (string, error) {
	d := &EnumDecl{Name: name, Doc: s.Str("description")}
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
		c := b.Cfg.EnumVariant(constName)
		if !b.Cfg.ValidIdent(c) || c == b.Cfg.UnknownVariant {
			return "", fmt.Errorf("enum value %q would be named %s, which is not an identifier or is %s", str, c, b.Cfg.UnknownVariant)
		}
		if prev, ok := seen[c]; ok {
			return "", fmt.Errorf("enum values %q and %q would both be named %s", prev, str, c)
		}
		seen[c] = str
		d.Values = append(d.Values, str)
		d.Variants = append(d.Variants, c)
	}
	docs := s.Arr("x-enum-descriptions")
	if len(docs) != 0 && len(docs) != len(d.Values) {
		return "", fmt.Errorf("x-enum-descriptions has %d entries for %d values", len(docs), len(d.Values))
	}
	for _, doc := range docs {
		d.Docs = append(d.Docs, fmt.Sprint(doc))
	}
	source := "enum (" + strings.Join(d.Values, ", ") + ")"
	if len(varnames) != 0 {
		source = "enum (" + strings.Join(d.Variants, ", ") + " = " + strings.Join(d.Values, ", ") + ")"
	}
	if prev, ok := b.Sources[name]; (ok && prev != source || !b.Cfg.ValidTypeName(name)) && fallback != "" {
		d.Name = fallback
	}
	_, err := b.addDecl(d, source, protocol)
	return d.Name, err
}

func (b *Builder) intEnum(name string, s *spec.Obj, protocol bool) (string, error) {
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
	d := &IntEnumDecl{Name: name, Doc: s.Str("description"), RawType: raw}
	seenCase, seenValue := map[string]string{}, map[string]bool{}
	var parts []string
	for i, v := range values {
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
		c := b.Cfg.EnumVariant(caseName)
		if !b.Cfg.ValidIdent(c) || c == b.Cfg.UnknownVariant {
			return "", fmt.Errorf("enum name %q would be named %s, which is not an identifier or is %s", caseName, c, b.Cfg.UnknownVariant)
		}
		if prev, ok := seenCase[c]; ok {
			return "", fmt.Errorf("enum names %q and %q would both be named %s", prev, caseName, c)
		}
		if seenValue[value] {
			return "", fmt.Errorf("enum value %s is listed twice", value)
		}
		seenCase[c], seenValue[value] = caseName, true
		ec := IntEnumCase{Name: caseName, Variant: c, Value: value}
		if len(docs) != 0 {
			ec.Doc = fmt.Sprint(docs[i])
		}
		d.Cases = append(d.Cases, ec)
		parts = append(parts, value+"="+caseName)
	}
	_, err = b.addDecl(d, "enum ("+strings.Join(parts, ", ")+")", protocol)
	return name, err
}

func (b *Builder) operation(path, method string, item, op *spec.Obj) (Operation, error) {
	opID := op.Str("operationId")
	if opID == "" {
		return Operation{}, fmt.Errorf("no operationId")
	}
	pascal := UpperCamel(opID)
	methodPascal := pascal
	if rest, ok := strings.CutPrefix(pascal, "Get"); ok && rest != "" && rest[0] >= 'A' && rest[0] <= 'Z' {
		methodPascal = rest
	}
	o := Operation{
		Method: strings.ToUpper(method),
		Path:   path,
		Name:   b.Cfg.MethodName(methodPascal),
		Doc:    op.Str("description"),
	}
	if o.Doc == "" {
		o.Doc = op.Str("summary")
	}
	if !b.Cfg.ValidIdent(o.Name) || b.Cfg.ClientMethods[o.Name] {
		return o, fmt.Errorf("operation %s would be named %s", opID, o.Name)
	}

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
				if p, ok = spec.ResolvePointer(b.Root, ref).(*spec.Obj); !ok {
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
	o.Msgpack = respFormats["application/msgpack"]

	idents := map[string]string{}
	for _, key := range order {
		e := byKey[key]
		p := e.p
		name := p.Str("name")
		in := p.Str("in")
		if in == "query" && name == "format" {
			o.FormatParam = true
			continue
		}
		st := site{path: opID + "." + name, nestedName: UpperCamel(name), enumFallback: pascal + UpperCamel(name)}
		if e.component != "" {
			st.nestedName = UpperCamel(e.component)
		}
		var typ Type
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
		if in != "body" && typ.ContainsKind(TypeMap, TypeWireValue, TypeByteString) {
			return o, fmt.Errorf("parameter %s: type cannot be used in a path or query", name)
		}
		id := b.Cfg.MemberName(UpperCamel(name))
		if !b.Cfg.ValidIdent(id) {
			return o, fmt.Errorf("parameter %s would be named %s, which is not an identifier", name, id)
		}
		if prev, ok := idents[id]; ok {
			return o, fmt.Errorf("parameters %s and %s would both be named %s", prev, name, id)
		}
		idents[id] = name
		prm := Param{Name: name, Ident: id, Doc: p.Str("description"), Type: typ, Required: p.Get("required") == true || in == "path"}
		switch in {
		case "path":
			o.PathParams = append(o.PathParams, prm)
		case "query":
			o.QueryParams = append(o.QueryParams, prm)
		case "body":
			o.Body = &prm
		default:
			return o, fmt.Errorf("parameter %s: %s parameters are not supported", name, in)
		}
	}
	sort.SliceStable(o.PathParams, func(i, j int) bool {
		return strings.Index(path, "{"+o.PathParams[i].Name+"}") < strings.Index(path, "{"+o.PathParams[j].Name+"}")
	})
	for _, p := range o.PathParams {
		if !strings.Contains(path, "{"+p.Name+"}") {
			return o, fmt.Errorf("path parameter %s is not in the path", p.Name)
		}
	}
	sort.SliceStable(o.QueryParams, func(i, j int) bool { return o.QueryParams[i].Name < o.QueryParams[j].Name })

	if len(o.OptionalParams()) > 0 {
		if prev, ok := idents[b.Cfg.ParamsArg]; ok {
			return o, fmt.Errorf("parameter %s would be named %s, the argument of the optional parameters", prev, b.Cfg.ParamsArg)
		}
		o.ParamsStruct = methodPascal + "Params"
		source := "optional parameters of " + opID
		if prev, ok := b.Sources[o.ParamsStruct]; ok {
			return o, fmt.Errorf("%s and %s would both generate %s", prev, source, o.ParamsStruct)
		}
		b.Sources[o.ParamsStruct] = source
	}

	if err := b.result(&o, resp, respName, pascal, respFormats); err != nil {
		return o, err
	}
	return o, nil
}

func (b *Builder) bodyType(p *spec.Obj, st site, o *Operation) (Type, error) {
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
		return Type{}, fmt.Errorf("body has no schema")
	}
	if s.Str("type") == "string" && (s.Str("format") == "binary" || s.Str("format") == "byte") {
		o.BodyRaw = true
		o.BodyContentType = first
		if o.BodyContentType == "" {
			o.BodyContentType = "application/octet-stream"
		}
		return Type{Kind: TypeRawBytes}, nil
	}
	switch {
	case types["application/msgpack"]:
		o.BodyContentType = "application/msgpack"
	case types["application/json"] || len(types) == 0:
		o.BodyContentType = "application/json"
	default:
		return Type{}, fmt.Errorf("unsupported body media type %s", first)
	}
	return b.resolve(s, st)
}

func (b *Builder) successResponse(op *spec.Obj) (*spec.Obj, string, error) {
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
		r, ok := spec.ResolvePointer(b.Root, ref).(*spec.Obj)
		if !ok {
			return nil, "", fmt.Errorf("unresolvable response %s", ref)
		}
		return r, ref[len(responsePrefix):], nil
	}
	return resp, "", nil
}

func (b *Builder) result(o *Operation, resp *spec.Obj, respName, pascal string, formats map[string]bool) error {
	s := resp.Obj("schema")
	if s == nil {
		o.ResultKind = ResultVoid
		return nil
	}
	if s.Str("type") == "string" && schemaRef(s) == "" && !s.Has("enum") {
		if s.Str("format") == "binary" {
			t := Type{Kind: TypeRawBytes}
			o.Result, o.ResultKind = &t, ResultData
			return nil
		}
		if !formats["application/json"] && !formats["application/msgpack"] {
			t := Type{Kind: TypeString}
			o.Result, o.ResultKind = &t, ResultText
			return nil
		}
	}
	o.ResultKind = ResultModel
	if s.Has("properties") && schemaRef(s) == "" {
		name, source := respName, "response "+respName
		if name == "" {
			name, source = pascal+"Response", "response of "+pascal
		}
		if b.Sources[name] != source {
			d := &StructDecl{Name: name}
			if _, err := b.addDecl(d, source, false); err != nil {
				return err
			}
			built, err := b.structDecl(name, s, resp.Str("description"), false, false, name)
			if err != nil {
				return fmt.Errorf("%s: %w", source, err)
			}
			*d = *built
		}
		t := Type{Kind: TypeNamed, Name: name}
		o.Result = &t
		return nil
	}
	typ, err := b.resolve(s, site{path: pascal + ".response", nestedName: pascal + "Response"})
	o.Result = &typ
	return err
}

// CheckNames rejects declarations that would shadow a reserved type or the client, or produce
// colliding module/file names.
func CheckNames(a *API, cfg Config) error {
	names := map[string]bool{a.Client: true}
	for _, o := range a.Ops {
		if o.ParamsStruct != "" {
			names[o.ParamsStruct] = true
		}
	}
	for _, set := range []map[string]Decl{a.Protocol, a.Decls} {
		for name := range set {
			names[name] = true
		}
	}
	for _, set := range []map[string]Decl{a.Protocol, a.Decls} {
		for name := range set {
			if name == a.Client {
				return fmt.Errorf("%s would shadow the client", name)
			}
		}
	}
	modules := map[string]string{}
	for name := range names {
		if !cfg.ValidTypeName(name) {
			return fmt.Errorf("%s would shadow a type that the generated code uses", name)
		}
		if cfg.FileKey != nil {
			key := cfg.FileKey(name)
			if prev, ok := modules[key]; ok {
				return fmt.Errorf("%s and %s would both be in the module %s", prev, name, key)
			}
			modules[key] = name
		}
	}
	return nil
}

// CheckRecursion rejects value types (structs and tagged unions) that contain themselves without
// an array or map in between.
func CheckRecursion(a *API) error {
	all := map[string][]string{}
	for _, set := range []map[string]Decl{a.Protocol, a.Decls} {
		for name, d := range set {
			switch d := d.(type) {
			case *StructDecl:
				for _, f := range d.Fields {
					if f.Tagged != nil {
						for _, m := range f.Tagged.Members {
							if m.Type.Kind == TypeNamed {
								all[name] = append(all[name], m.Type.Name)
							}
						}
						continue
					}
					if f.Union != nil {
						for _, c := range f.Union.Cases {
							if c.Type.Kind == TypeNamed {
								all[name] = append(all[name], c.Type.Name)
							}
						}
						continue
					}
					if f.Type.Kind == TypeNamed {
						all[name] = append(all[name], f.Type.Name)
					}
				}
			case *TaggedDecl:
				all[name] = []string{}
				for _, m := range d.Members {
					if m.Type.Kind == TypeNamed {
						all[name] = append(all[name], m.Type.Name)
					}
				}
			}
		}
	}
	state := map[string]int{}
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
