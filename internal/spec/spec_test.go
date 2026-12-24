package spec

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTestSpec(t *testing.T, src string, compat Compat) *Obj {
	t.Helper()
	path := filepath.Join(t.TempDir(), "spec.json")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadSpec(path, compat)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestNormalize(t *testing.T) {
	doc := loadTestSpec(t, `{
  "openapi": "3.1.0",
  "components": {
    "schemas": {
      "Holder": {
        "type": "object",
        "properties": {
          "nullable-ref": {"anyOf": [{"type": "null"}, {"$ref": "#/components/schemas/Other"}], "description": "next to anyOf"},
          "nullable-type": {"type": ["integer", "null"]},
          "opaque": {"$ref": "#/components/schemas/Txn"},
          "opaque-described": {"$ref": "#/components/schemas/Txn", "description": "next to ref"},
          "untyped": {"$ref": "#/components/schemas/Map"}
        }
      },
      "Other": {"type": "object", "properties": {"a": {"type": "string"}}},
      "Txn": {"type": "object", "x-algorand-format": "SignedTransaction", "description": "a txn", "properties": {"sig": {"type": "string"}}},
      "Map": {"type": "object", "description": "a map", "properties": {"k": {"type": "string"}}}
    },
    "parameters": {
      "limit": {"name": "limit", "in": "query", "x-algorand-format": "uint64", "schema": {"type": "integer", "x-algorand-format": "other"}}
    }
  },
  "paths": {
    "/v2/thing": {
      "post": {
        "operationId": "PostThing",
        "requestBody": {"x-body-name": "rawtxn", "required": true, "content": {"application/x-binary": {"schema": {"type": "string", "format": "binary"}}}},
        "responses": {"200": {"description": "ok", "content": {"application/msgpack": {"schema": {"type": "string"}}, "application/json": {"schema": {"$ref": "#/components/schemas/Other"}}}}}
      }
    }
  }
}`, Compat{untypedSchemas: []string{"Map"}})

	props := doc.Obj("components").Obj("schemas").Obj("Holder").Obj("properties")
	check := func(prop, key string, want any) {
		t.Helper()
		if got := props.Obj(prop).Get(key); got != want {
			t.Errorf("%s.%s = %v, want %v", prop, key, got, want)
		}
	}
	check("nullable-ref", "$ref", "#/components/schemas/Other")
	check("nullable-ref", "description", "next to anyOf")
	check("nullable-type", "type", "integer")
	check("opaque", "x-algorand-format", "SignedTransaction")
	check("opaque", "description", "a txn")
	check("opaque", "$ref", nil)
	check("opaque-described", "description", "next to ref")
	check("untyped", "type", "object")
	check("untyped", "description", "a map")
	check("untyped", "properties", nil)

	limit := doc.Obj("components").Obj("parameters").Obj("limit")
	if limit.Has("schema") || limit.Get("type") != "integer" || limit.Get("x-algorand-format") != "uint64" {
		t.Errorf("parameter schema not merged: %v", limit.M)
	}

	op := doc.Obj("paths").Obj("/v2/thing").Obj("post")
	params := op.Arr("parameters")
	if len(params) != 1 {
		t.Fatalf("requestBody not converted: %v", op.M)
	}
	body := params[0].(*Obj)
	if body.Get("in") != "body" || body.Get("name") != "rawtxn" || body.Obj("schema").Get("format") != "binary" {
		t.Errorf("unexpected body parameter: %v", body.M)
	}
	if got := op.Obj("responses").Obj("200").Obj("schema").Get("$ref"); got != "#/components/schemas/Other" {
		t.Errorf("response schema = %v, want the JSON schema", got)
	}
}

func TestSwagger2Refs(t *testing.T) {
	doc := loadTestSpec(t, `{
  "swagger": "2.0",
  "definitions": {"A": {"type": "object", "properties": {"b": {"$ref": "#/definitions/B"}}}, "B": {"type": "object", "properties": {}}},
  "parameters": {"p": {"name": "p", "in": "query", "type": "string"}},
  "responses": {"R": {"description": "", "schema": {"$ref": "#/definitions/A"}}},
  "paths": {"/x": {"get": {"operationId": "X", "parameters": [{"$ref": "#/parameters/p"}], "responses": {"200": {"$ref": "#/responses/R"}}}}}
}`, Compat{})

	components := doc.Obj("components")
	if got := components.Obj("schemas").Obj("A").Obj("properties").Obj("b").Get("$ref"); got != "#/components/schemas/B" {
		t.Errorf("schema ref = %v", got)
	}
	if got := components.Obj("responses").Obj("R").Obj("schema").Get("$ref"); got != "#/components/schemas/A" {
		t.Errorf("response schema ref = %v", got)
	}
	op := doc.Obj("paths").Obj("/x").Obj("get")
	if got := op.Arr("parameters")[0].(*Obj).Get("$ref"); got != "#/components/parameters/p" {
		t.Errorf("parameter ref = %v", got)
	}
	if got := op.Obj("responses").Obj("200").Get("$ref"); got != "#/components/responses/R" {
		t.Errorf("response ref = %v", got)
	}
}

func TestNormalizeErrors(t *testing.T) {
	cases := map[string]struct {
		spec   string
		compat Compat
	}{
		"type list": {
			spec: `{"openapi": "3.1.0", "components": {"schemas": {"A": {"type": ["string", "integer"]}}}}`,
		},
		"missing untyped schema": {
			spec:   `{"openapi": "3.1.0", "components": {"schemas": {}}}`,
			compat: Compat{untypedSchemas: []string{"SourceMap"}},
		},
		"missing ignored enum": {
			spec:   `{"openapi": "3.1.0", "components": {"schemas": {"Account": {"type": "object", "properties": {"status": {"type": "string"}}}}}}`,
			compat: Compat{ignoredEnums: []string{"Account.status"}},
		},
		"inlined enum schema without an enum": {
			spec:   `{"openapi": "3.1.0", "components": {"schemas": {"Kind": {"type": "string"}}}}`,
			compat: Compat{inlinedEnumSchemas: []string{"Kind"}},
		},
		"shared parameter without a component": {
			spec: `{"openapi": "3.1.0", "paths": {"/x": {"get": {"parameters": [{"name": "format", "in": "query"}]}}},
				"components": {"parameters": {}}}`,
			compat: Compat{sharedParameters: []string{"get /x format"}},
		},
		"shared parameter not in the operation": {
			spec: `{"openapi": "3.1.0", "paths": {"/x": {"get": {"parameters": []}}},
				"components": {"parameters": {"format": {"name": "format", "in": "query"}}}}`,
			compat: Compat{sharedParameters: []string{"get /x format"}},
		},
		"unsupported version": {
			spec: `{"openapi": "4.0.0"}`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "spec.json")
			if err := os.WriteFile(path, []byte(c.spec), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := loadSpec(path, c.compat); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

// TestInlinedEnumSchemas checks that a reference to an inlined enum schema becomes the enum with
// the reference's description alone, that the schema is removed, and that a shared parameter
// becomes a reference to the component parameter.
func TestInlinedEnumSchemas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spec.json")
	src := `{"openapi": "3.1.0",
  "paths": {"/x": {"get": {"parameters": [{"name": "format", "in": "query", "schema": {"$ref": "#/components/schemas/Kind"}}]}}},
  "components": {
    "parameters": {"format": {"name": "format", "in": "query", "schema": {"type": "string"}}},
    "schemas": {
      "Kind": {"description": "schema doc", "enum": ["a"], "type": "string", "x-enum-descriptions": ["A."], "x-enum-varnames": ["Alpha"]},
      "X": {"type": "object", "properties": {"k": {"$ref": "#/components/schemas/Kind", "description": "k"}}}}}}`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadDocument(path, Compat{inlinedEnumSchemas: []string{"Kind"}, sharedParameters: []string{"get /x format"}})
	if err != nil {
		t.Fatal(err)
	}
	schemas := doc.Obj("components").Obj("schemas")
	k := schemas.Obj("X").Obj("properties").Obj("k")
	if k.Str("description") != "k" || k.Has("x-enum-descriptions") || k.Has("x-enum-varnames") || len(k.Arr("enum")) != 1 {
		t.Errorf("inlined enum = %v", k.M)
	}
	if schemas.Has("Kind") {
		t.Error("the inlined enum schema was kept")
	}
	param := doc.Obj("paths").Obj("/x").Obj("get").Arr("parameters")[0].(*Obj)
	if param.Str("$ref") != "#/components/parameters/format" {
		t.Errorf("shared parameter = %v", param.M)
	}
}

// TestUnreachableEnumSchemas checks that only the enum schemas that an included operation reaches
// are generated, so that one used only inside a schema with x-algorand-format is left out.
func TestUnreachableEnumSchemas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spec.json")
	src := `{"openapi": "3.1.0",
  "paths": {"/x": {"get": {"operationId": "GetX", "responses": {"200": {"description": "",
    "content": {"application/json": {"schema": {"$ref": "#/components/schemas/X"}}}}}}}},
  "components": {"schemas": {
    "Used": {"enum": ["a"], "type": "string"},
    "Hidden": {"enum": ["b"], "type": "string"},
    "Opaque": {"type": "object", "x-algorand-format": "Opaque", "properties": {"h": {"$ref": "#/components/schemas/Hidden"}}},
    "X": {"type": "object", "properties": {"u": {"$ref": "#/components/schemas/Used"}, "o": {"$ref": "#/components/schemas/Opaque"}}}}}}`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	api, err := Load(path, Compat{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range api.EnumSchemas {
		names = append(names, e.PropertyName)
	}
	if len(names) != 1 || names[0] != "Used" {
		t.Errorf("enum schemas = %v, want [Used]", names)
	}
}

// loadWithProperty parses a spec whose only model, X, has the property prop (a JSON schema).
func loadWithProperty(t *testing.T, prop string) error {
	t.Helper()
	src := `{
  "openapi": "3.1.0",
  "paths": {"/x": {"get": {"operationId": "GetX", "responses": {"200": {"description": "",
    "content": {"application/json": {"schema": {"$ref": "#/components/schemas/X"}}}}}}}},
  "components": {"schemas": {
    "A": {"type": "object", "properties": {"a": {"type": "integer"}}},
    "B": {"type": "object", "properties": {"b": {"type": "string"}}},
    "Arr": {"type": "array", "items": {"oneOf": [{"type": "string"}, {"type": "integer"}]}},
    "X": {"type": "object", "properties": {"p": ` + prop + `}}
  }}
}`
	path := filepath.Join(t.TempDir(), "spec.json")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path, Compat{Name: "algod"})
	return err
}

// TestAddedByteFormats checks that addedByteFormats marks base64-encoded string properties as
// byte and rejects pointers that do not name a plain string schema.
func TestAddedByteFormats(t *testing.T) {
	doc := loadTestSpec(t, `{"openapi": "3.1.0", "components": {"schemas": {
		"Value": {"type": "object", "properties": {"data": {"type": "string"}}},
		"Formatted": {"type": "object", "properties": {"data": {"type": "string", "format": "byte"}}},
		"Number": {"type": "object", "properties": {"data": {"type": "integer"}}}}}}`,
		Compat{addedByteFormats: []string{"#/components/schemas/Value/properties/data"}})
	if got := doc.Obj("components").Obj("schemas").Obj("Value").Obj("properties").Obj("data").Str("format"); got != "byte" {
		t.Errorf("format = %q, want byte", got)
	}

	// A pointer into a partial spec that does not have the schema is ignored.
	if doc := loadTestSpec(t, `{"openapi": "3.1.0"}`, Compat{addedByteFormats: []string{"#/components/schemas/Missing/properties/data"}}); doc == nil {
		t.Fatal("missing schema pointer failed")
	}

	for _, ptr := range []string{
		"#/components/schemas/Formatted/properties/data",
		"#/components/schemas/Number/properties/data",
	} {
		path := filepath.Join(t.TempDir(), "spec.json")
		if err := os.WriteFile(path, []byte(`{"openapi": "3.1.0", "components": {"schemas": {
			"Formatted": {"type": "object", "properties": {"data": {"type": "string", "format": "byte"}}},
			"Number": {"type": "object", "properties": {"data": {"type": "integer"}}}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadDocument(path, Compat{addedByteFormats: []string{ptr}}); err == nil {
			t.Errorf("LoadDocument accepted added byte format %q", ptr)
		}
	}
}

func TestUnsupportedSchemas(t *testing.T) {
	unsupported := map[string]string{
		"oneOf":                      `{"oneOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]}`,
		"anyOf":                      `{"anyOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]}`,
		"not":                        `{"type": "string", "not": {"enum": ["x"]}}`,
		"allOf of two refs":          `{"allOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]}`,
		"allOf without a ref":        `{"allOf": [{"type": "object", "properties": {"a": {"type": "string"}}}]}`,
		"typed additionalProperties": `{"type": "object", "additionalProperties": {"type": "integer"}}`,
		"const":                      `{"const": "fixed"}`,
		"oneOf in array items":       `{"type": "array", "items": {"oneOf": [{"type": "string"}, {"type": "integer"}]}}`,
		"oneOf behind a ref":         `{"$ref": "#/components/schemas/Arr"}`,
	}
	for name, prop := range unsupported {
		t.Run(name, func(t *testing.T) {
			err := loadWithProperty(t, prop)
			if err == nil {
				t.Fatal("expected an error")
			}
			t.Log(err)
		})
	}

	supported := map[string]string{
		"nullable ref":                 `{"anyOf": [{"$ref": "#/components/schemas/A"}, {"type": "null"}]}`,
		"allOf of one ref":             `{"allOf": [{"$ref": "#/components/schemas/A"}]}`,
		"untyped additionalProperties": `{"type": "object", "additionalProperties": true}`,
		"empty additionalProperties":   `{"type": "object", "additionalProperties": {}}`,
		"enum":                         `{"type": "string", "enum": ["a", "b"]}`,
	}
	for name, prop := range supported {
		t.Run(name, func(t *testing.T) {
			if err := loadWithProperty(t, prop); err != nil {
				t.Error(err)
			}
		})
	}
}
