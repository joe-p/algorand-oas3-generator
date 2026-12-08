package main

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTestSpec(t *testing.T, src string, compat apiCompat) *Obj {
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
}`, apiCompat{untypedSchemas: []string{"Map"}})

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
}`, apiCompat{})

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
		compat apiCompat
	}{
		"type list": {
			spec: `{"openapi": "3.1.0", "components": {"schemas": {"A": {"type": ["string", "integer"]}}}}`,
		},
		"missing untyped schema": {
			spec:   `{"openapi": "3.1.0", "components": {"schemas": {}}}`,
			compat: apiCompat{untypedSchemas: []string{"SourceMap"}},
		},
		"missing ignored enum": {
			spec:   `{"openapi": "3.1.0", "components": {"schemas": {"Account": {"type": "object", "properties": {"status": {"type": "string"}}}}}}`,
			compat: apiCompat{ignoredEnums: []string{"Account.status"}},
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
