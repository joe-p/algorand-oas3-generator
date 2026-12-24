package spec

import (
	"fmt"
	"os"
	"strings"
)

const schemaRefPrefix = "#/components/schemas/"

var httpMethods = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true, "options": true, "head": true, "patch": true,
}

// loadSpec reads an OpenAPI 3.0 or 3.1 document, or a Swagger 2.0 document, and normalizes it
// for the parser. The algod and indexer OpenAPI 3 specs are JSON documents even though their
// files are named *.yml.
//
// Swagger 2.0 is accepted because indexer.oas3.yml is converted from indexer.oas2.json by a
// converter that inlines response references and drops the format of byte arrays, both of
// which change the generated SDK.
func loadSpec(path string, compat Compat) (*Obj, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	v, err := parseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w (only JSON-formatted specs are supported)", path, err)
	}
	doc, ok := v.(*Obj)
	if !ok {
		return nil, fmt.Errorf("%s: top-level value is not an object", path)
	}
	switch version := doc.Str("openapi"); {
	case doc.Str("swagger") == "2.0":
		doc = fromSwagger2(doc)
	case !strings.HasPrefix(version, "3.0.") && !strings.HasPrefix(version, "3.1."):
		return nil, fmt.Errorf("%s: unsupported OpenAPI version %q, expected 3.0, 3.1, or Swagger 2.0", path, version)
	}
	if err := normalize(doc, compat); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc, nil
}

// LoadDocument reads and normalizes the spec at path, for generators that read the document
// rather than the API that Load parses from it.
func LoadDocument(path string, compat Compat) (*Obj, error) {
	return loadSpec(path, compat)
}

// ResolvePointer returns the value at a local JSON pointer such as "#/components/schemas/Foo",
// or nil.
func ResolvePointer(root *Obj, ref string) any { return resolvePointer(root, ref) }

// normalize rewrites OpenAPI 3.x constructs into the single shape the parser reads:
//   - A nullable reference (anyOf of a $ref and {type: null}) becomes the $ref, marked with
//     x-nullable as in Swagger 2.0.
//   - A type list such as ["string", "null"] becomes its single non-null type, marked with
//     x-nullable.
//   - A $ref to a component schema with x-algorand-format becomes an inline schema holding only
//     the type, the hint, and a description, because the SDK maps the hint to a hand-written
//     type. A description next to the $ref replaces the schema's own.
//   - A $ref to a schema listed in Compat.untypedSchemas becomes its JSON type and
//     description alone.
//   - A $ref to a schema listed in Compat.inlinedEnumSchemas becomes the enum schema, without
//     its own description, x-enum-descriptions, and x-enum-varnames.
//   - Schemas whose references were inlined are removed.
//   - Enums listed in Compat.ignoredEnums are removed.
//   - Parameters listed in Compat.sharedParameters become references to the component
//     parameter with the same name.
//   - A parameter's schema keywords move onto the parameter.
//   - A requestBody becomes a parameter with "in": "body".
//   - A response's content becomes a single schema.
//   - Both record their media types as x-content-types.
func normalize(doc *Obj, compat Compat) error {
	schemas := doc.Obj("components").Obj("schemas")

	inline := map[string]*Obj{}
	for _, name := range schemas.keys() {
		s := schemas.Obj(name)
		if f := s.Str("x-algorand-format"); f != "" && !compat.keepEncodedSchemas {
			if !s.Has("type") {
				return fmt.Errorf("schema %q has x-algorand-format but no type", name)
			}
			o := newObj()
			o.Set("type", s.Get("type"))
			o.Set("x-algorand-format", f)
			if s.Has("description") {
				o.Set("description", s.Get("description"))
			}
			inline[name] = o
		}
	}
	for _, name := range compat.namedOpaqueSchemas {
		o, ok := inline[name]
		if !ok {
			return fmt.Errorf("named opaque schema %q is not a component schema with x-algorand-format", name)
		}
		schemas.Set(name, o)
		delete(inline, name)
	}
	for _, name := range compat.untypedSchemas {
		s := schemas.Obj(name)
		if s == nil || s.Has("x-algorand-format") || !s.Has("type") {
			return fmt.Errorf("untyped schema %q is not a typed component schema without x-algorand-format", name)
		}
		o := newObj()
		o.Set("type", s.Get("type"))
		if s.Has("description") {
			o.Set("description", s.Get("description"))
		}
		inline[name] = o
	}

	for _, name := range compat.inlinedEnumSchemas {
		s := schemas.Obj(name)
		if s == nil || !s.Has("enum") || s.Has("x-algorand-format") {
			return fmt.Errorf("inlined enum schema %q is not a component enum schema without x-algorand-format", name)
		}
		o := s.Copy()
		o.Del("description")
		o.Del("x-enum-descriptions")
		o.Del("x-enum-varnames")
		inline[name] = o
	}

	rewritten, err := rewriteSchemas(doc, inline)
	if err != nil {
		return err
	}
	*doc = *rewritten.(*Obj)
	schemas = doc.Obj("components").Obj("schemas")

	// Nothing refers to an inlined schema any more, and specgen drops such definitions from the
	// legacy spec. A generator that walks every schema, such as Java's for Enums.java, would
	// otherwise find them.
	for name := range inline {
		schemas.Del(name)
	}

	// Enums are ignored after references are inlined, which may have brought them in.
	for _, name := range compat.ignoredEnums {
		schema, prop, _ := strings.Cut(name, ".")
		p := schemas.Obj(schema).Obj("properties").Obj(prop)
		if !p.Has("enum") {
			return fmt.Errorf("ignored enum %s is not an enum property", name)
		}
		p.Del("enum")
	}
	if err := shareParameters(doc, compat); err != nil {
		return err
	}

	components := doc.Obj("components")
	for _, name := range components.Obj("parameters").keys() {
		if err := normalizeParameter(components.Obj("parameters").Obj(name), schemas, compat.keepEncodedSchemas); err != nil {
			return fmt.Errorf("parameter %q: %w", name, err)
		}
	}
	for _, name := range components.Obj("responses").keys() {
		normalizeResponse(components.Obj("responses").Obj(name))
	}

	paths := doc.Obj("paths")
	for _, p := range paths.keys() {
		item := paths.Obj(p)
		for _, param := range item.Arr("parameters") {
			if err := normalizeParameter(param.(*Obj), schemas, compat.keepEncodedSchemas); err != nil {
				return fmt.Errorf("path %s: %w", p, err)
			}
		}
		for _, method := range item.keys() {
			if !httpMethods[method] {
				continue
			}
			op := item.Obj(method)
			for _, param := range op.Arr("parameters") {
				if err := normalizeParameter(param.(*Obj), schemas, compat.keepEncodedSchemas); err != nil {
					return fmt.Errorf("%s %s: %w", method, p, err)
				}
			}
			if rb := op.Obj("requestBody"); rb != nil {
				if rb.Has("$ref") {
					return fmt.Errorf("%s %s: requestBody $ref is not supported", method, p)
				}
				body := newObj()
				body.Set("in", "body")
				name := rb.Str("x-body-name")
				if name == "" {
					name = op.Str("x-codegen-request-body-name")
				}
				if name == "" {
					name = rb.Str("x-codegen-request-body-name")
				}
				if name == "" {
					name = "body"
				}
				body.Set("name", name)
				if rb.Has("description") {
					body.Set("description", rb.Get("description"))
				}
				if rb.Has("required") {
					body.Set("required", rb.Get("required"))
				}
				if s := pickContentSchema(rb.Obj("content")); s != nil {
					body.Set("schema", s)
				}
				body.Set("x-content-types", contentTypes(rb.Obj("content")))
				op.Set("parameters", append(op.Arr("parameters"), body))
				op.Del("requestBody")
			}
			responses := op.Obj("responses")
			for _, code := range responses.keys() {
				if r := responses.Obj(code); !r.Has("$ref") {
					normalizeResponse(r)
				}
			}
		}
	}
	if err := dropIntegerFormats(doc, compat); err != nil {
		return err
	}
	if err := addByteFormats(doc, compat); err != nil {
		return err
	}
	return addDigestHints(doc, compat)
}

// shareParameters replaces the parameters in Compat.sharedParameters with a reference to the
// component parameter of the same name.
func shareParameters(doc *Obj, compat Compat) error {
	for _, entry := range compat.sharedParameters {
		parts := strings.SplitN(entry, " ", 3)
		if len(parts) != 3 {
			return fmt.Errorf("shared parameter %q is not \"method path name\"", entry)
		}
		method, path, name := parts[0], parts[1], parts[2]
		if !doc.Obj("components").Obj("parameters").Has(name) {
			return fmt.Errorf("shared parameter %q has no component parameter %s", entry, name)
		}
		params := doc.Obj("paths").Obj(path).Obj(method).Arr("parameters")
		found := false
		for i, v := range params {
			if p, ok := v.(*Obj); ok && p.Str("name") == name && !p.Has("$ref") {
				ref := newObj()
				ref.Set("$ref", "#/components/parameters/"+name)
				params[i] = ref
				found = true
			}
		}
		if !found {
			return fmt.Errorf("shared parameter %q is not an inline parameter of the operation", entry)
		}
	}
	return nil
}

// addByteFormats sets format: byte on the schemas in Compat.addedByteFormats, which are strings
// that the API encodes as base64 bytes.
func addByteFormats(doc *Obj, compat Compat) error {
	for _, ptr := range compat.addedByteFormats {
		o, ok := resolvePointer(doc, ptr).(*Obj)
		if !ok {
			// The schema can be absent from a partial spec, such as one written for a test.
			continue
		}
		if o.Str("type") != "string" || o.Has("format") || o.Has("x-algorand-format") {
			return fmt.Errorf("added byte format %q is not a string schema without a format", ptr)
		}
		o.Set("format", "byte")
	}
	return nil
}

// addDigestHints sets x-algorand-format Digest on the parameters in Compat.addedDigestHints. A
// parameter that references a component parameter gets the hint on the component, so every
// operation that shares it does.
func addDigestHints(doc *Obj, compat Compat) error {
	for _, k := range compat.addedDigestHints {
		parts := strings.Fields(k)
		var param *Obj
		if len(parts) == 3 {
			for _, v := range doc.Obj("paths").Obj(parts[1]).Obj(parts[0]).Arr("parameters") {
				p, ok := v.(*Obj)
				if ok && p.Has("$ref") {
					p, _ = resolvePointer(doc, p.Str("$ref")).(*Obj)
				}
				if p != nil && p.Str("name") == parts[2] {
					param = p
				}
			}
		}
		if param.Str("type") != "string" || param.Has("x-algorand-format") {
			return fmt.Errorf("added digest hint %q is not a string parameter without a hint", k)
		}
		param.Set("x-algorand-format", "Digest")
	}
	return nil
}

// dropIntegerFormats applies Compat.dropGoTypedIntegerFormats, keptIntegerFormats, and
// droppedFormats to a normalized document, and removes Compat.droppedAddressHints.
func dropIntegerFormats(doc *Obj, compat Compat) error {
	if compat.dropGoTypedIntegerFormats {
		kept := map[*Obj]bool{}
		for _, k := range compat.keptIntegerFormats {
			parts := strings.Fields(k)
			var param *Obj
			if len(parts) == 3 {
				for _, v := range doc.Obj("paths").Obj(parts[1]).Obj(parts[0]).Arr("parameters") {
					if p, ok := v.(*Obj); ok && p.Str("name") == parts[2] {
						param = p
					}
				}
			}
			if !param.Has("format") {
				return fmt.Errorf("kept integer format %q is not a parameter with a format", k)
			}
			kept[param] = true
		}
		var walk func(node any)
		walk = func(node any) {
			switch n := node.(type) {
			case []any:
				for _, v := range n {
					walk(v)
				}
			case *Obj:
				if n.Get("type") == "integer" && n.Has("x-go-type") && !kept[n] {
					n.Del("format")
				}
				for _, k := range n.Keys {
					walk(n.M[k])
				}
			}
		}
		walk(doc)
	}
	for _, ptr := range compat.droppedFormats {
		o, ok := resolvePointer(doc, ptr).(*Obj)
		if !ok || !o.Has("format") {
			return fmt.Errorf("dropped format %q is not a schema with a format", ptr)
		}
		o.Del("format")
	}
	for _, ptr := range compat.droppedAddressHints {
		o, ok := resolvePointer(doc, ptr).(*Obj)
		if !ok || o.Str("x-algorand-format") != "Address" {
			return fmt.Errorf("dropped address hint %q is not a schema with x-algorand-format Address", ptr)
		}
		o.Del("x-algorand-format")
	}
	return nil
}

// keys returns the object's keys, or nil for a nil object.
func (o *Obj) keys() []string {
	if o == nil {
		return nil
	}
	return o.Keys
}

// nullableRef returns the $ref branch of an `anyOf: [{$ref}, {type: null}]` schema, or nil.
func nullableRef(o *Obj) *Obj {
	branches := o.Arr("anyOf")
	if len(branches) != 2 {
		return nil
	}
	var ref *Obj
	nulls := 0
	for _, b := range branches {
		bo, ok := b.(*Obj)
		if !ok {
			return nil
		}
		switch {
		case len(bo.Keys) == 1 && bo.Get("type") == "null":
			nulls++
		case bo.Has("$ref"):
			ref = bo
		}
	}
	if nulls != 1 || ref == nil {
		return nil
	}
	return ref
}

// rewriteSchemas applies the schema rewrites described on normalize to every node in the tree.
func rewriteSchemas(node any, inline map[string]*Obj) (any, error) {
	switch n := node.(type) {
	case []any:
		out := make([]any, len(n))
		for i, v := range n {
			r, err := rewriteSchemas(v, inline)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	case *Obj:
		if ref := nullableRef(n); ref != nil {
			merged := n.Copy()
			merged.Del("anyOf")
			merged.Set("$ref", ref.Get("$ref"))
			merged.Set("x-nullable", true)
			n = merged
		}
		if ref := n.Str("$ref"); strings.HasPrefix(ref, schemaRefPrefix) {
			if target, ok := inline[ref[len(schemaRefPrefix):]]; ok {
				out := target.Copy()
				if n.Has("description") {
					out.Set("description", n.Get("description"))
				}
				return out, nil
			}
		}
		out := newObj()
		for _, k := range n.Keys {
			v := n.M[k]
			if k == "type" {
				if list, ok := v.([]any); ok {
					var nonNull []any
					for _, t := range list {
						if t != "null" {
							nonNull = append(nonNull, t)
						}
					}
					if len(nonNull) != 1 {
						return nil, fmt.Errorf("type list %v has more than one non-null type", list)
					}
					out.Set(k, nonNull[0])
					if len(list) > 1 {
						out.Set("x-nullable", true)
					}
					continue
				}
			}
			r, err := rewriteSchemas(v, inline)
			if err != nil {
				return nil, err
			}
			out.Set(k, r)
		}
		return out, nil
	default:
		return node, nil
	}
}

// normalizeParameter moves the keywords of a parameter's schema onto the parameter. Keywords set
// on the parameter itself, such as x-algorand-format, take precedence.
//
// A schema that is a $ref to a component schema is copied onto the parameter, unless keepRef is
// true: then the parameter keeps the reference as a single-element allOf, so that a generator
// that names types after schemas, such as Rust's, uses the component schema's name.
func normalizeParameter(param *Obj, schemas *Obj, keepRef bool) error {
	if param.Has("$ref") {
		return nil
	}
	if param.Has("content") {
		return fmt.Errorf("parameter %q uses content, which is not supported", param.Str("name"))
	}
	schema := param.Obj("schema")
	if schema == nil {
		return nil
	}
	if ref := schema.Str("$ref"); ref != "" {
		target := schemas.Obj(strings.TrimPrefix(ref, schemaRefPrefix))
		if !strings.HasPrefix(ref, schemaRefPrefix) || target == nil {
			return fmt.Errorf("parameter %q has unresolvable schema $ref %q", param.Str("name"), ref)
		}
		if keepRef {
			part := newObj()
			part.Set("$ref", ref)
			param.Del("schema")
			param.Set("allOf", []any{part})
			return nil
		}
		schema = target
	}
	param.Del("schema")
	for _, k := range schema.Keys {
		if !param.Has(k) {
			param.Set(k, schema.M[k])
		}
	}
	return nil
}

// normalizeResponse replaces a response's content with a single schema, preferring JSON.
func normalizeResponse(resp *Obj) {
	content := resp.Obj("content")
	if content == nil {
		return
	}
	if s := pickContentSchema(content); s != nil {
		resp.Set("schema", s)
	}
	resp.Set("x-content-types", contentTypes(content))
	resp.Del("content")
}

// contentTypes returns the media types of a content object, which normalize records as
// x-content-types next to the schema it picks.
func contentTypes(content *Obj) []any {
	var types []any
	for _, ct := range content.keys() {
		types = append(types, ct)
	}
	return types
}

func pickContentSchema(content *Obj) *Obj {
	if s := content.Obj("application/json").Obj("schema"); s != nil {
		return s
	}
	for _, ct := range content.keys() {
		if s := content.Obj(ct).Obj("schema"); s != nil {
			return s
		}
	}
	return nil
}

// swagger2Sections maps the Swagger 2.0 sections that the parser reads to their OpenAPI 3
// components.
var swagger2Sections = []struct{ section, component string }{
	{"definitions", "schemas"},
	{"parameters", "parameters"},
	{"responses", "responses"},
}

// fromSwagger2 moves a Swagger 2.0 document's definitions, parameters, and responses under
// components and rewrites references to them. Swagger 2.0 parameters and responses already have
// the shape that normalize produces.
func fromSwagger2(doc *Obj) *Obj {
	components := newObj()
	for _, s := range swagger2Sections {
		if v := doc.Obj(s.section); v != nil {
			components.Set(s.component, v)
			doc.Del(s.section)
		}
	}
	doc.Set("components", components)
	return rewriteSwagger2Refs(doc).(*Obj)
}

func rewriteSwagger2Refs(node any) any {
	switch n := node.(type) {
	case []any:
		for i, v := range n {
			n[i] = rewriteSwagger2Refs(v)
		}
	case *Obj:
		for _, k := range n.Keys {
			if ref, ok := n.M[k].(string); ok && k == "$ref" {
				for _, s := range swagger2Sections {
					if prefix := "#/" + s.section + "/"; strings.HasPrefix(ref, prefix) {
						n.M[k] = "#/components/" + s.component + "/" + ref[len(prefix):]
					}
				}
				continue
			}
			n.M[k] = rewriteSwagger2Refs(n.M[k])
		}
	}
	return node
}
