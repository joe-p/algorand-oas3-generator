package spec

import (
	"fmt"
	"sort"
)

// TypeDef describes a model property or a query parameter.
type TypeDef struct {
	// PropertyName is the name in the spec, such as "amount-without-pending-rewards".
	PropertyName string
	Doc          string
	Required     bool

	// RefType is the name of the referenced schema, if any.
	RefType string
	// Type is the OpenAPI type. It is empty for a reference to a schema with properties.
	Type string
	// ArrayType is the element type of an array: an OpenAPI type or a schema name.
	ArrayType string
	// Format is the OpenAPI format, or the element format of an array.
	Format string
	// AlgorandFormat is the x-algorand-format hint.
	AlgorandFormat string
	// Enum lists the allowed values of an enum, or of an array's enum items.
	Enum []string
	// EffectiveFormat is the format that selects the type: x-algorand-format if present,
	// otherwise the OpenAPI format, with address-named strings treated as "Address" and "base64"
	// as "byte". It is empty for a reference to a schema with properties.
	EffectiveFormat string
	// Items describes the elements of an array whose type is not selected by its format.
	Items *TypeDef
}

// StructDef describes a model.
type StructDef struct {
	Name string
	Doc  string
	// HasDoc is false when the schema has no description. A response with an empty description
	// still has one.
	HasDoc bool
	Props  []TypeDef
	// FromResponse is true for a model generated from a component response rather than a schema.
	FromResponse bool
}

// QueryDef describes an operation.
type QueryDef struct {
	// Name is the operationId without hyphens.
	Name string
	// ReturnType is the model the operation returns, or "String" when there is none.
	ReturnType  string
	Path        string
	Description string
	Method      string

	QueryParams []TypeDef
	PathParams  []TypeDef
	BodyParams  []TypeDef
}

// API is the parsed form of one spec.
type API struct {
	// Name is the API's name, "algod" or "indexer".
	Name string
	// AuthHeader is the header that carries the API token.
	AuthHeader string

	Models  []StructDef
	Queries []QueryDef
	// EnumSchemas describes the component schemas, in name order, that are enums or arrays of
	// enums, named by their schema names. Tagged schemas and schemas that no included
	// operation reaches are left out.
	EnumSchemas []TypeDef
}

type parser struct {
	root   *Obj
	compat Compat
}

func parse(root *Obj, compat Compat) (*API, error) {
	p := &parser{root: root, compat: compat}
	api := &API{Name: compat.Name, AuthHeader: compat.AuthHeader}

	for _, name := range compat.privateModels {
		if !root.Obj("components").Obj("responses").Has(name) {
			return nil, fmt.Errorf("private model %s is not a component response", name)
		}
	}
	reachable := p.reachable()
	schemas := root.Obj("components").Obj("schemas")
	for _, name := range sortedKeys(schemas) {
		s := schemas.Obj(name)
		// Like models, enums are generated only when an included operation reaches them, so that
		// an enum used only inside a schema with x-algorand-format, such as ResourceRefType, is
		// left out.
		if reachable[schemaRefPrefix+name] && !hasIgnoredTag(s) && (s.Has("enum") || s.Obj("items").Has("enum")) {
			td, err := p.getType(s, name, false, false)
			if err != nil {
				return nil, fmt.Errorf("schema %s: %w", name, err)
			}
			api.EnumSchemas = append(api.EnumSchemas, td)
		}
		if !reachable[schemaRefPrefix+name] || hasIgnoredTag(s) || s.Has("x-algorand-format") || !hasProperties(s) || Contains(compat.modelSkip, name) {
			continue
		}
		def, err := p.structDef(name, s, s.Obj("properties"), s.Str("description"), s.Has("description"))
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}
		api.Models = append(api.Models, def)
	}

	responses := root.Obj("components").Obj("responses")
	for _, name := range responses.keys() {
		r := responses.Obj(name)
		schema := r.Obj("schema")
		// A response that only references a schema returns that schema's model.
		if !reachable[responseRefPrefix+name] || hasIgnoredTag(r) || schema == nil || schema.Has("$ref") || !schema.Has("properties") || Contains(compat.modelSkip, name) {
			continue
		}
		desc := r.Str("description")
		if desc == "(empty)" {
			desc = ""
		}
		def, err := p.structDef(name, schema, schema.Obj("properties"), desc, true)
		if err != nil {
			return nil, fmt.Errorf("response %s: %w", name, err)
		}
		def.FromResponse = true
		api.Models = append(api.Models, def)
	}

	paths := root.Obj("paths")
	for _, path := range paths.keys() {
		item := paths.Obj(path)
		for _, method := range item.keys() {
			if !httpMethods[method] {
				continue
			}
			op := item.Obj(method)
			if hasIgnoredTag(op) {
				continue
			}
			opID := op.Str("operationId")
			if opID == "" {
				return nil, fmt.Errorf("%s %s has no operationId", method, path)
			}
			if Contains(compat.modelSkip, Capitalize(operationName(opID))) {
				continue
			}
			q, err := p.queryDef(path, method, item.Arr("parameters"), op, opID)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", method, path, err)
			}
			api.Queries = append(api.Queries, q)
		}
	}
	return api, nil
}

const responseRefPrefix = "#/components/responses/"

// reachable returns the references reachable from the operations that the SDK includes. Models
// are generated only for those, so schemas used only by private operations, or only inside a
// schema with x-algorand-format, are left out.
func (p *parser) reachable() map[string]bool {
	seen := map[string]bool{}
	var walk func(node any)
	walk = func(node any) {
		switch n := node.(type) {
		case []any:
			for _, v := range n {
				walk(v)
			}
		case *Obj:
			if ref := n.Str("$ref"); ref != "" && !seen[ref] {
				seen[ref] = true
				walk(resolvePointer(p.root, ref))
			}
			for _, k := range n.Keys {
				walk(n.M[k])
			}
		}
	}
	for _, name := range p.compat.privateModels {
		root := newObj()
		root.Set("$ref", responseRefPrefix+name)
		walk(root)
	}
	paths := p.root.Obj("paths")
	for _, path := range paths.keys() {
		item := paths.Obj(path)
		for _, method := range item.keys() {
			if op := item.Obj(method); httpMethods[method] && !hasIgnoredTag(op) {
				walk(item.Get("parameters"))
				walk(op)
			}
		}
	}
	return seen
}

func sortedKeys(o *Obj) []string {
	keys := append([]string(nil), o.keys()...)
	sort.Strings(keys)
	return keys
}

func hasIgnoredTag(o *Obj) bool {
	for _, t := range o.Arr("tags") {
		if s, ok := t.(string); ok && ignoredTag(s) {
			return true
		}
	}
	return false
}

func hasProperties(o *Obj) bool {
	return o.Has("properties") || o.Obj("schema").Has("properties")
}

func isRequired(o *Obj) bool {
	b, _ := o.Get("required").(bool)
	return b
}

func (p *parser) structDef(name string, schema, props *Obj, desc string, hasDoc bool) (StructDef, error) {
	required := map[string]bool{}
	for _, r := range schema.Arr("required") {
		if s, ok := r.(string); ok {
			required[s] = true
		}
	}
	def := StructDef{Name: name, Doc: desc, HasDoc: hasDoc}
	for _, prop := range sortedKeys(props) {
		td, err := p.getType(props.Obj(prop), prop, true, required[prop])
		if err != nil {
			return def, fmt.Errorf("property %s: %w", prop, err)
		}
		def.Props = append(def.Props, td)
	}
	return def, nil
}

// typeFormat returns the format that selects a property's Go type: x-algorand-format if present,
// otherwise the OpenAPI format. Address-named strings are treated as addresses.
func typeFormat(typeNode *Obj, propName string) string {
	if typeNode == nil {
		return ""
	}
	format := typeNode.Str("x-algorand-format")
	if format == "" {
		format = typeNode.Str("format")
	}
	if (propName == "address" || propName == "account-id" || propName == "AccountID") && typeNode.Str("type") == "string" {
		format = "Address"
	}
	if format == "base64" {
		format = "byte"
	}
	return format
}

// checkSupported rejects schema constructs that the generated types cannot represent, so that a
// spec starting to use one fails to generate instead of producing a wrong or partial type.
// Nullable references (anyOf of a $ref and {type: null}) were already rewritten by normalize.
func checkSupported(s *Obj) error {
	if s == nil {
		return nil
	}
	for _, k := range []string{"oneOf", "anyOf", "not"} {
		if s.Has(k) {
			return fmt.Errorf("%s is not supported", k)
		}
	}
	if all := s.Arr("allOf"); len(all) > 0 {
		if first, ok := all[0].(*Obj); len(all) > 1 || !ok || first.Str("$ref") == "" {
			return fmt.Errorf("allOf is only supported with a single $ref")
		}
	}
	if ap, ok := s.Get("additionalProperties").(*Obj); ok && len(ap.Keys) > 0 {
		return fmt.Errorf("additionalProperties with a schema is not supported (its values would be untyped)")
	}
	return nil
}

// getType describes the property or parameter prop. It follows OpenApiParser.getType of the Java
// generator, which the SDK's field types depend on.
func (p *parser) getType(prop *Obj, propName string, forModel, requiredInStruct bool) (TypeDef, error) {
	td := TypeDef{
		PropertyName: propName,
		Doc:          prop.Str("description"),
		Required:     requiredInStruct || isRequired(prop),
	}
	if err := checkSupported(prop); err != nil {
		return td, err
	}
	if err := checkSupported(prop.Obj("schema")); err != nil {
		return td, err
	}

	ref := prop.Str("$ref")
	if ref == "" {
		ref = prop.Obj("schema").Str("$ref")
	}
	if ref == "" && len(prop.Arr("allOf")) > 0 {
		if first, ok := prop.Arr("allOf")[0].(*Obj); ok {
			ref = first.Str("$ref")
			td.AlgorandFormat = prop.Str("x-algorand-format")
		}
	}
	if ref != "" {
		refType := refName(ref)
		target, _ := resolvePointer(p.root, ref).(*Obj)
		if target == nil {
			td.RefType = refType
			td.Required = requiredInStruct
			return td, nil
		}
		td.Required = requiredInStruct || isRequired(target)
		if td.Doc == "" {
			td.Doc = target.Str("description")
		}
		if hasProperties(target) {
			td.RefType = refType
			return td, nil
		}
		// A schema without properties, such as an array, is described inline.
		if err := checkSupported(target); err != nil {
			return td, fmt.Errorf("%s: %w", refType, err)
		}
		prop = target
		td.RefType = refType
	}

	typeNode := prop
	if !prop.Has("type") {
		typeNode = prop.Obj("schema")
	}
	format := typeFormat(typeNode, propName)
	td.EffectiveFormat = format
	var items *Obj
	if typeNode != nil {
		td.Type = typeNode.Str("type")
		td.Format = typeNode.Str("format")
		td.AlgorandFormat = typeNode.Str("x-algorand-format")
		items = typeNode.Obj("items")
	}
	td.ArrayType = items.Str("type")
	if td.Format == "" {
		td.Format = items.Str("format")
	}
	if td.Type == "" && td.RefType == "" && !prop.Has("enum") {
		return td, fmt.Errorf("schema has neither a type nor a $ref")
	}

	if prop.Has("enum") {
		td.Enum = enumValues(prop)
		// Enums ignore the parent's required list, so the SDK gives them omitempty.
		td.RefType = ""
		td.Type = prop.Str("type")
		td.Required = isRequired(prop)
		return td, nil
	}

	switch format {
	case "uint64", "RFC3339 String", "Address", "SignedTransaction":
		td.RefType = ""
		return td, nil
	case "binary", "byte", "base64", "digest", "TEALProgram":
		if td.Type == "array" && !forModel {
			return td, fmt.Errorf("array of byte[] cannot be used in a path or query")
		}
		return td, nil
	case "BlockCertificate", "BlockHeader":
		return td, nil
	}

	if td.Type == "array" {
		if items == nil {
			return td, fmt.Errorf("array without items")
		}
		inner, err := p.getType(items, propName, forModel, td.Required)
		if err != nil {
			return td, err
		}
		td.Items = &inner
		td.ArrayType = inner.Type
		if inner.RefType != "" {
			td.ArrayType = inner.RefType
		}
		td.AlgorandFormat = inner.AlgorandFormat
	}
	return td, nil
}

func (p *parser) queryDef(path, method string, pathParams []any, op *Obj, opID string) (QueryDef, error) {
	q := QueryDef{
		Name:        operationName(opID),
		ReturnType:  "String",
		Path:        path,
		Description: op.Str("description"),
		Method:      method,
	}
	if q.Description == "" {
		q.Description = op.Str("summary")
	}

	if ok := op.Obj("responses").Obj("200"); ok != nil {
		if ref := ok.Str("$ref"); ref != "" {
			resp, _ := resolvePointer(p.root, ref).(*Obj)
			if sref := resp.Obj("schema").Str("$ref"); sref != "" {
				q.ReturnType = refName(sref)
			} else {
				q.ReturnType = Capitalize(operationName(refName(ref)))
			}
		} else if sref := ok.Obj("schema").Str("$ref"); sref != "" {
			q.ReturnType = refName(sref)
		}
	}

	// Parameters are sorted by name, and an operation parameter replaces a path item parameter
	// with the same name.
	byName := map[string]*Obj{}
	for _, list := range [][]any{pathParams, op.Arr("parameters")} {
		for _, v := range list {
			param := v.(*Obj)
			if ref := param.Str("$ref"); ref != "" {
				resolved, ok := resolvePointer(p.root, ref).(*Obj)
				if !ok {
					return q, fmt.Errorf("unresolvable parameter %s", ref)
				}
				param = resolved
			}
			byName[param.Str("name")] = param
		}
	}
	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		param := byName[name]
		td, err := p.getType(param, name, false, false)
		if err != nil {
			return q, fmt.Errorf("parameter %s: %w", name, err)
		}
		switch param.Str("in") {
		case "path":
			q.PathParams = append(q.PathParams, td)
		case "body":
			q.BodyParams = append(q.BodyParams, td)
		default:
			q.QueryParams = append(q.QueryParams, td)
		}
	}
	return q, nil
}

func enumValues(o *Obj) []string {
	var vals []string
	for _, v := range o.Arr("enum") {
		vals = append(vals, fmt.Sprint(v))
	}
	return vals
}

// Load reads, normalizes, and parses the spec at path.
func Load(path string, compat Compat) (*API, error) {
	doc, err := loadSpec(path, compat)
	if err != nil {
		return nil, err
	}
	api, err := parse(doc, compat)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return api, nil
}
