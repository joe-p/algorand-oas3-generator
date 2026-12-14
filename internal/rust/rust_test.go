package rust

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

var rustBuild = flag.Bool("rust", false, "build the Rust crates generated from the specs in sources/ and run their tests")

func TestNames(t *testing.T) {
	for _, c := range []struct{ in, upper, snake string }{
		{"amount-without-pending-rewards", "AmountWithoutPendingRewards", "amount_without_pending_rewards"},
		{"asset-id", "AssetID", "asset_id"},
		{"tx_type", "TxType", "tx_type"},
		{"PrevTimestamp", "PrevTimestamp", "prev_timestamp"},
		{"KVMods", "KVMods", "kv_mods"},
		{"URL", "URL", "url"},
		{"url", "URL", "url"},
		{"IDs", "IDs", "ids"},
		{"AppID", "AppID", "app_id"},
		{"txid", "Txid", "txid"},
		{"PrevBlockHash512", "PrevBlockHash512", "prev_block_hash512"},
		{"UTF8Name", "UTF8Name", "utf8_name"},
	} {
		if got := upperCamel(c.in); got != c.upper {
			t.Errorf("upperCamel(%q) = %q, want %q", c.in, got, c.upper)
		}
		if got := snake(upperCamel(c.in)); got != c.snake {
			t.Errorf("snake(upperCamel(%q)) = %q, want %q", c.in, got, c.snake)
		}
	}
	for in, want := range map[string]string{
		"pay": "Pay", "close-to": "CloseTo", "none": "None", "default": "Default", "1x": "V1x", "NoOp": "NoOp", "": "Empty",
		"url": "URL", "self": "Self_",
	} {
		if got := enumVariantName(in); got != want {
			t.Errorf("enumVariantName(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"type": "r#type", "self": "self_", "amount": "amount", "box": "r#box"} {
		if got := ident(in); got != want {
			t.Errorf("ident(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDocComment(t *testing.T) {
	for in, want := range map[string]string{
		"a map[uint64] of \\[x\\]":  "/// a map\\[uint64\\] of \\[x\\]\n",
		"see [the docs](https://x)": "/// see [the docs](https://x)\n",
		"code:\n\n    let x = 1;":   "/// code:\n///\n///    let x = 1;\n",
		"```\nfoo[0]\n```\nafter":   "/// ```text\n/// foo[0]\n/// ```\n/// after\n",
		"* a\n*  b  - c":            "/// * a\n/// * b  - c\n",
		"Returns the account's status, balance, and spendable amounts at the round. Use it to poll e.g. Rewards.":    "/// Returns the account's status, balance, and spendable amounts at the round.\n///\n/// Use it to poll e.g. Rewards.\n",
		"Returns the status of the account (e.g. Online or Offline), with its balance and the round it was read at.": "/// Returns the status of the account (e.g. Online or Offline), with its balance and the round it was read at.\n",
	} {
		if got := docComment(in, ""); got != want {
			t.Errorf("docComment(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSnapshot checks the code generated from the algod and indexer specs in sources/ against
// testdata/snapshot. The snapshot is the whole workspace that Generate writes into an empty
// directory, including the runtime and the scaffold, so it builds as is with cargo.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.SourceSpecs(t)
	apis, err := buildAPIs(algod, indexer)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generateFiles(apis)
	if err != nil {
		t.Fatal(err)
	}
	for rel, src := range scaffoldFiles(apis) {
		files[rel] = src
	}
	if err := formatRust(files); errors.Is(err, errNoRustfmt) {
		t.Skip("the snapshot is formatted with rustfmt, which is not installed")
	} else if err != nil {
		t.Fatal(err)
	}
	snapshot.Check(t, "sources", files)
}

// TestGenerateKeepsScaffold checks that Generate replaces only the paths it owns.
func TestGenerateKeepsScaffold(t *testing.T) {
	algod, indexer := snapshot.SourceSpecs(t)
	dir := t.TempDir()
	keep := map[string]string{
		"Cargo.toml":                           "# edited\n",
		apiCrate("algod") + "/src/lib.rs":      "// edited\n",
		apiCrate("algod") + "/src/extra.rs":    "// hand-written\n",
		ProtocolCrate + "/src/models/stale.rs": "// removed\n",
	}
	for rel, src := range keep {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Generate(dir, algod, indexer); err != nil {
		t.Fatal(err)
	}
	for rel, src := range keep {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if strings.HasSuffix(rel, "stale.rs") {
			if err == nil {
				t.Errorf("%s was not removed", rel)
			}
			continue
		}
		if err != nil || string(data) != src {
			t.Errorf("%s was changed: %q, %v", rel, data, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, apiCrate("indexer"), "src", "lib.rs")); err != nil {
		t.Errorf("the missing indexer lib.rs was not written: %v", err)
	}
}

// TestRustBuild generates the workspace from the algod and indexer specs in sources/, builds it
// with warnings as errors, and runs the Rust tests in testdata/tests. It needs a Rust toolchain,
// so it runs only with -rust. It also checks the crates with the reqwest feature, which needs
// reqwest from the network or the local cargo cache, and builds them for a no_std target if it is
// installed.
func TestRustBuild(t *testing.T) {
	if !*rustBuild {
		t.Skip("run with -rust to build the generated Rust crates")
	}
	algod, indexer := snapshot.SourceSpecs(t)

	dir := t.TempDir()
	if err := Generate(dir, algod, indexer); err != nil {
		t.Fatal(err)
	}
	// A crate that depends on every generated crate holds the tests.
	const testCrate = "algorand-tests"
	workspace := filepath.Join(dir, "Cargo.toml")
	manifest, err := os.ReadFile(workspace)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(manifest), "members = [", `members = ["`+testCrate+`", `, 1)
	if updated == string(manifest) {
		t.Fatal("the test crate was not added to the workspace")
	}
	var deps []string
	for _, crate := range append([]string{ProtocolCrate, HTTPCrate}, apiCrate("algod"), apiCrate("indexer")) {
		deps = append(deps, fmt.Sprintf("%s = { path = \"../%s\" }", crate, crate))
	}
	files := map[string]string{
		"Cargo.toml": updated,
		testCrate + "/Cargo.toml": "[package]\nname = \"" + testCrate + "\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n\n" +
			"[dev-dependencies]\n" + strings.Join(deps, "\n") + "\n",
		testCrate + "/src/lib.rs": "//! The tests of the generated crates are in tests/.\n",
	}
	src, err := os.ReadFile(filepath.Join("testdata", "tests", "algorand_client.rs"))
	if err != nil {
		t.Fatal(err)
	}
	files[testCrate+"/tests/algorand_client.rs"] = string(src)
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cargo := func(args ...string) (string, error) {
		cmd := exec.Command("cargo", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "RUSTFLAGS=-Dwarnings", "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	out, err := cargo("test", "--workspace")
	if err != nil {
		t.Fatalf("cargo test: %v\n%s", err, out)
	}
	t.Logf("%s", out)

	// The generated code is formatted as cargo fmt formats it.
	out, err = cargo("fmt", "--all", "--check")
	if err != nil {
		t.Fatalf("cargo fmt --check: %v\n%s", err, out)
	}

	out, err = cargo("check", "--workspace", "--features", apiCrate("algod")+"/reqwest,"+apiCrate("indexer")+"/reqwest")
	if err != nil {
		t.Fatalf("cargo check with the reqwest feature: %v\n%s", err, out)
	}

	// The crates are no_std: without the reqwest feature, they build for a target that has no
	// standard library, if its core and alloc are installed.
	const noStdTarget = "thumbv7em-none-eabihf"
	sysroot, err := exec.Command("rustc", "--print", "sysroot").Output()
	if err != nil {
		t.Fatalf("rustc --print sysroot: %v", err)
	}
	if _, err := os.Stat(filepath.Join(strings.TrimSpace(string(sysroot)), "lib", "rustlib", noStdTarget)); err != nil {
		t.Logf("skipping the no_std build: install the target with rustup target add %s", noStdTarget)
		return
	}
	args := []string{"build", "--target", noStdTarget}
	for _, crate := range []string{ProtocolCrate, HTTPCrate, apiCrate("algod"), apiCrate("indexer")} {
		args = append(args, "-p", crate)
	}
	out, err = cargo(args...)
	if err != nil {
		t.Fatalf("cargo build for %s: %v\n%s", noStdTarget, err, out)
	}
}

// TestAllOf checks which allOf forms are composed into a struct and which are rejected.
func TestAllOf(t *testing.T) {
	composedSchemas := map[string]bool{
		`{"allOf": [{"$ref": "#/components/schemas/A"}]}`:                                          false,
		`{"allOf": [{"$ref": "#/components/schemas/A"}], "properties": {"b": {"type": "string"}}}`: true,
		`{"allOf": [{"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}]}`:      true,
		`{"allOf": [{"properties": {"b": {"type": "string"}}}]}`:                                   true,
	}
	unsupported := []string{
		`{"allOf": [{"type": "string"}]}`,
		`{"allOf": [{"properties": {"a": {"type": "string"}}, "additionalProperties": {"type": "string"}}]}`,
		`{"allOf": [{"properties": {"a": {"type": "string"}}, "allOf": [{"$ref": "#/components/schemas/A"}]}]}`,
		`{"allOf": [{"properties": {"a": {"type": "string"}}, "oneOf": []}]}`,
	}
	schemas := []string{
		`"A": {"properties": {"k": {"type": "string"}}}`,
		`"B": {"properties": {"b": {"type": "string"}}}`,
		// Two parts that encode the same key.
		`"Repeated": {"allOf": [{"$ref": "#/components/schemas/A"}, {"properties": {"k": {"type": "string"}}}]}`,
	}
	var composedNames []string
	for src := range composedSchemas {
		composedNames = append(composedNames, src)
	}
	for i, src := range composedNames {
		schemas = append(schemas, fmt.Sprintf(`"C%d": %s`, i, src))
	}
	for i, src := range unsupported {
		schemas = append(schemas, fmt.Sprintf(`"U%d": %s`, i, src))
	}
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {`+strings.Join(schemas, ",")+`}}}`)
	components := root.Obj("components").Obj("schemas")
	for i, src := range composedNames {
		if got := composed(components.Obj(fmt.Sprintf("C%d", i))); got != composedSchemas[src] {
			t.Errorf("composed(%s) = %t, want %t", src, got, composedSchemas[src])
		}
	}
	for i, src := range unsupported {
		if err := checkSupported(components.Obj(fmt.Sprintf("U%d", i))); err == nil {
			t.Errorf("checkSupported(%s) accepted an unsupported allOf", src)
		}
	}

	b := newTestBuilder(root)
	err := b.schemaModel("Repeated", components.Obj("Repeated"))
	if err == nil || !strings.Contains(err.Error(), "key k is declared by both A and allOf[1]") {
		t.Errorf("schemaModel with a repeated key: got %v", err)
	}
}

// TestRecursion checks that a struct containing itself is accepted through a Vec and rejected
// without one, since Rust cannot lay it out.
func TestRecursion(t *testing.T) {
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Tree": {"properties": {"children": {"type": "array", "items": {"$ref": "#/components/schemas/Tree"}}}},
		"Loop": {"properties": {"next": {"$ref": "#/components/schemas/Loop"}}}}}}`)
	components := root.Obj("components").Obj("schemas")
	for name, ok := range map[string]bool{"Tree": true, "Loop": false} {
		b := newTestBuilder(root)
		if err := b.schemaModel(name, components.Obj(name)); err != nil {
			t.Fatal(err)
		}
		err := checkRecursion(b.api)
		if ok && err != nil || !ok && (err == nil || !strings.Contains(err.Error(), "Loop -> Loop")) {
			t.Errorf("checkRecursion(%s) = %v", name, err)
		}
	}
}

// TestReservedNames checks that a schema named like a type the generated code uses is an error,
// and that an inline enum with such a name takes its fallback name.
func TestReservedNames(t *testing.T) {
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Result": {"properties": {"a": {"type": "string"}}},
		"Txn": {"properties": {"type": {"type": "string", "enum": ["pay"]}}}}}}`)
	components := root.Obj("components").Obj("schemas")
	b := newTestBuilder(root)
	if err := b.schemaModel("Result", components.Obj("Result")); err != nil {
		t.Fatal(err)
	}
	if err := checkNames(b.api); err == nil || !strings.Contains(err.Error(), "Result") {
		t.Errorf("checkNames accepted a struct named Result: %v", err)
	}
	b = newTestBuilder(root)
	if err := b.schemaModel("Txn", components.Obj("Txn")); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.api.decls["TxnType"]; !ok {
		t.Errorf("the enum of Txn.type was not named TxnType: %v", sortedNames(b.api.decls))
	}
}

// TestExclusive checks that an x-algorand-exclusive property set becomes one optional union
// field, and that the extension is rejected where it cannot be generated.
func TestExclusive(t *testing.T) {
	ext := func(kinds string) string {
		return `"x-algorand-exclusive": {"name": "Auth", "description": "d", "kinds": {"$ref": "#/components/schemas/` + kinds + `"}}`
	}
	props := `"properties": {"a": {"type": "string", "format": "byte"}, "b": {"$ref": "#/components/schemas/Inner"}, "c": {"type": "integer"}}`
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Inner": {"properties": {"k": {"type": "integer"}}},
		"Kind": {"type": "string", "enum": ["a", "b"], "x-enum-descriptions": ["A.", "B."]},
		"Missing": {"type": "string", "enum": ["a", "z"]},
		"Good": {`+props+`, `+ext("Kind")+`},
		"NotAProperty": {`+props+`, `+ext("Missing")+`},
		"NotAnEnum": {`+props+`, `+ext("Inner")+`}}}}`)
	components := root.Obj("components").Obj("schemas")

	b := newTestBuilder(root)
	b.canonical = map[string]bool{"Good": true, "Inner": true}
	if err := b.schemaModel("Good", components.Obj("Good")); err != nil {
		t.Fatal(err)
	}
	d := b.api.decls["Good"].(*structDecl)
	var got []string
	for _, f := range d.fields {
		got = append(got, f.name+":"+fieldType(f))
	}
	if want := []string{"auth:Option<Auth>", "c:u64"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("Good fields = %v, want %v", got, want)
	}
	u, ok := b.api.decls["Auth"].(*unionDecl)
	if !ok || u.kind != "Kind" || len(u.cases) != 2 || u.cases[0] != (unionCase{"a", "A", "A", "Bytes", "A."}) || u.cases[1].typ != "Inner" {
		t.Errorf("Auth = %+v", u)
	}

	for name, want := range map[string]string{
		"NotAProperty": `kind "z" is not a property`,
		"NotAnEnum":    "is not a string enum",
	} {
		b := newTestBuilder(root)
		b.canonical = map[string]bool{name: true, "Inner": true}
		if err := b.schemaModel(name, components.Obj(name)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("schemaModel(%s) = %v, want %q", name, err, want)
		}
	}
	b = newTestBuilder(root)
	if err := b.schemaModel("Good", components.Obj("Good")); err == nil || !strings.Contains(err.Error(), "only protocol structures") {
		t.Errorf("schemaModel of a non-canonical struct = %v", err)
	}
}

// TestZeroIsNone checks that x-algorand-zero-is-none makes a protocol field optional, that
// x-algorand-byte-length gives a fixed-size array, and that both are rejected where they cannot
// be generated.
func TestZeroIsNone(t *testing.T) {
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Inner": {"properties": {"k": {"type": "integer"}}},
		"Good": {"properties": {
			"to": {"type": "string", "x-algorand-format": "Address", "x-algorand-zero-is-none": true},
			"lx": {"type": "string", "format": "byte", "x-algorand-byte-length": 32, "x-algorand-zero-is-none": true},
			"id": {"type": "integer", "x-algorand-zero-is-none": true},
			"amt": {"type": "integer"}}},
		"OnRef": {"properties": {"in": {"$ref": "#/components/schemas/Inner", "x-algorand-zero-is-none": true}}},
		"BadLength": {"properties": {"lx": {"type": "string", "format": "byte", "x-algorand-byte-length": 0}}}}}}`)
	components := root.Obj("components").Obj("schemas")

	b := newTestBuilder(root)
	b.canonical = map[string]bool{"Good": true}
	if err := b.schemaModel("Good", components.Obj("Good")); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range b.api.decls["Good"].(*structDecl).fields {
		got = append(got, fmt.Sprintf("%s:%s:%v", f.name, fieldType(f), f.zeroIsNone))
	}
	want := []string{"amt:u64:false", "id:Option<u64>:true", "lx:Option<[u8; 32]>:true", "to:Option<Address>:true"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("Good fields = %v, want %v", got, want)
	}

	for name, want := range map[string]string{
		"OnRef":     "x-algorand-zero-is-none is only for",
		"BadLength": "is not a positive integer",
	} {
		b := newTestBuilder(root)
		b.canonical = map[string]bool{name: true, "Inner": true}
		if err := b.schemaModel(name, components.Obj(name)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("schemaModel(%s) = %v, want %q", name, err, want)
		}
	}
	b = newTestBuilder(root)
	if err := b.schemaModel("Good", components.Obj("Good")); err == nil || !strings.Contains(err.Error(), "x-algorand-zero-is-none is only for") {
		t.Errorf("schemaModel of a non-canonical struct = %v", err)
	}
}

// TestTagged checks that a tagged schema becomes an enum with a case per tag value and an Unknown
// case, and that the extension is rejected where it cannot be generated.
func TestTagged(t *testing.T) {
	tagged := func(variants string) string {
		return `{"properties": {"t": {"$ref": "#/components/schemas/Kind"}, "a": {"type": "string", "format": "byte"}, "n": {"type": "integer"}},
			"x-algorand-tagged": {"tag": "t", "variants": [` + variants + `]}}`
	}
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Kind": {"type": "integer", "enum": [1, 2, 3], "x-enum-varnames": ["Bytes", "Number", "Empty"], "x-enum-descriptions": ["B.", "N.", "E."]},
		"Good": `+tagged(`{"value": 1, "properties": ["a"]}, {"value": 2, "properties": ["n"]}, {"value": 3, "properties": []}`)+`,
		"Missing": `+tagged(`{"value": 1, "properties": ["a"]}, {"value": 2, "properties": ["n"]}`)+`,
		"Twice": `+tagged(`{"value": 1, "properties": ["a"]}, {"value": 2, "properties": ["a", "n"]}, {"value": 3, "properties": []}`)+`,
		"Unused": `+tagged(`{"value": 1, "properties": ["a"]}, {"value": 2, "properties": []}, {"value": 3, "properties": []}`)+`,
		"NotAValue": `+tagged(`{"value": 1, "properties": ["a"]}, {"value": 2, "properties": ["n"]}, {"value": 4, "properties": []}`)+`}}}`)
	components := root.Obj("components").Obj("schemas")

	b := newTestBuilder(root)
	b.canonical = map[string]bool{"Good": true}
	if err := b.schemaModel("Good", components.Obj("Good")); err != nil {
		t.Fatal(err)
	}
	d, ok := b.api.decls["Good"].(*taggedDecl)
	if !ok {
		t.Fatalf("Good = %T", b.api.decls["Good"])
	}
	var got []string
	for _, v := range d.variants {
		got = append(got, fmt.Sprintf("%s:%s:%d:%v", v.name, v.tagVariant, v.member, v.unused))
	}
	// The members are a, n, t in key order.
	want := []string{"Bytes:Bytes:0:[1]", "Number:Number:1:[0]", "Empty:Empty:-1:[0 1]"}
	if strings.Join(got, " ") != strings.Join(want, " ") || d.tag.key != "t" || d.tag.typ != "Kind" {
		t.Errorf("Good variants = %v, tag %+v; want %v", got, d.tag, want)
	}

	for name, want := range map[string]string{
		"Missing":   "needs a variant for each of the 3 values",
		"Twice":     "more than one is not supported yet",
		"Unused":    "property n is used by no variant",
		"NotAValue": "variant 4 is not a value",
	} {
		b := newTestBuilder(root)
		b.canonical = map[string]bool{name: true}
		if err := b.schemaModel(name, components.Obj(name)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("schemaModel(%s) = %v, want %q", name, err, want)
		}
	}
	b = newTestBuilder(root)
	if err := b.schemaModel("Good", components.Obj("Good")); err == nil || !strings.Contains(err.Error(), "only protocol structures") {
		t.Errorf("schemaModel of a non-canonical union = %v", err)
	}
}

// TestNamedTagged checks that a named tagged union is a field of its struct, holding the allOf
// parts and properties that its variants use, beside the struct's other members.
func TestNamedTagged(t *testing.T) {
	named := func(variants string) string {
		return `{"allOf": [{"$ref": "#/components/schemas/Head", "x-go-name": "Header"}, {"$ref": "#/components/schemas/A"}, {"$ref": "#/components/schemas/B"}],
			"properties": {"t": {"$ref": "#/components/schemas/Kind"}, "c": {"type": "integer"}, "z": {"type": "integer"}},
			"x-algorand-tagged": {"name": "Body", "field": "Fields", "description": "d", "tag": "t", "variants": [` + variants + `]}}`
	}
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Kind": {"type": "string", "enum": ["a", "b", "c"]},
		"Head": {"properties": {"h": {"type": "integer"}}},
		"A": {"properties": {"a": {"type": "integer"}}},
		"B": {"properties": {"b": {"type": "integer"}}},
		"Good": `+named(`{"value": "a", "schema": {"$ref": "#/components/schemas/A"}}, {"value": "b", "schema": {"$ref": "#/components/schemas/B"}}, {"value": "c", "properties": ["c"]}`)+`,
		"NotAPart": `+named(`{"value": "a", "schema": {"$ref": "#/components/schemas/Kind"}}, {"value": "b", "schema": {"$ref": "#/components/schemas/B"}}, {"value": "c", "properties": ["c"]}`)+`}}}`)
	components := root.Obj("components").Obj("schemas")
	canonical := map[string]bool{"Good": true, "NotAPart": true, "Head": true, "A": true, "B": true}

	b := newTestBuilder(root)
	b.canonical = canonical
	if err := b.schemaModel("Good", components.Obj("Good")); err != nil {
		t.Fatal(err)
	}
	d := b.api.decls["Good"].(*structDecl)
	var fields []string
	for _, f := range d.fields {
		fields = append(fields, f.name+":"+f.typ)
	}
	if want := "header:Head fields:Body z:u64"; strings.Join(fields, " ") != want {
		t.Errorf("Good fields = %v, want %s", fields, want)
	}
	u, ok := b.api.decls["Body"].(*taggedDecl)
	if !ok || u.standalone {
		t.Fatalf("Body = %+v", b.api.decls["Body"])
	}
	var members, variants []string
	for _, m := range u.members {
		members = append(members, fmt.Sprintf("%s:%s:%t", m.name, m.typ, m.embedded))
	}
	for _, v := range u.variants {
		variants = append(variants, fmt.Sprintf("%s:%d:%v", v.name, v.member, v.unused))
	}
	if want := "a:A:true b:B:true c:u64:false t:Kind:false"; strings.Join(members, " ") != want {
		t.Errorf("Body members = %v, want %s", members, want)
	}
	if want := "A:0:[1 2] B:1:[0 2] C:2:[0 1]"; strings.Join(variants, " ") != want {
		t.Errorf("Body variants = %v, want %s", variants, want)
	}
	// Unknown's raw entries leave out the tag and the keys of the struct's other members.
	if want := "t h z"; strings.Join(u.rawExcluded, " ") != want {
		t.Errorf("Body rawExcluded = %v, want %s", u.rawExcluded, want)
	}

	b = newTestBuilder(root)
	b.canonical = canonical
	if err := b.schemaModel("NotAPart", components.Obj("NotAPart")); err == nil || !strings.Contains(err.Error(), "is not an allOf part") {
		t.Errorf("schemaModel(NotAPart) = %v", err)
	}
}

func loadTestDoc(t *testing.T, doc string) *spec.Obj {
	t.Helper()
	path := filepath.Join(t.TempDir(), "spec.json")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := spec.LoadDocument(path, spec.AlgodNoLegacy)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func newTestBuilder(root *spec.Obj) *builder {
	return &builder{root: root, api: &api{name: "test", namespace: "Test", client: "TestClient", decls: map[string]decl{}, protocol: map[string]decl{}},
		sources: map[string]string{}, canonical: map[string]bool{}, protocol: map[string]bool{}}
}
