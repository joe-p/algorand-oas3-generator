package swift

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

var swiftBuild = flag.Bool("swift", false, "build the Swift package generated from the specs in sources/ and run its tests")

func TestNames(t *testing.T) {
	for _, c := range []struct{ in, upper, lower string }{
		{"amount-without-pending-rewards", "AmountWithoutPendingRewards", "amountWithoutPendingRewards"},
		{"asset-id", "AssetID", "assetID"},
		{"tx_type", "TxType", "txType"},
		{"PrevTimestamp", "PrevTimestamp", "prevTimestamp"},
		{"KVMods", "KVMods", "kvMods"},
		{"URL", "URL", "url"},
		{"url", "URL", "url"},
		{"IDs", "IDs", "ids"},
		{"AppID", "AppID", "appID"},
		{"txid", "Txid", "txid"},
		{"PrevBlockHash512", "PrevBlockHash512", "prevBlockHash512"},
		{"UTF8Name", "UTF8Name", "utf8Name"},
	} {
		if got := upperCamel(c.in); got != c.upper {
			t.Errorf("upperCamel(%q) = %q, want %q", c.in, got, c.upper)
		}
		if got := lowerCamel(upperCamel(c.in)); got != c.lower {
			t.Errorf("lowerCamel(upperCamel(%q)) = %q, want %q", c.in, got, c.lower)
		}
	}
	for in, want := range map[string]string{
		"pay": "pay", "close-to": "closeTo", "none": "none", "default": "`default`",
		"1x": "v1x", "NoOp": "noOp", "": "empty", "url": "url", "self": "self_",
	} {
		if got := enumCaseName(in); got != want {
			t.Errorf("enumCaseName(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"protocol": "`protocol`", "default": "`default`", "self": "self_", "Self": "Self_",
		"Type": "Type_", "amount": "amount", "box": "box",
	} {
		if got := ident(in); got != want {
			t.Errorf("ident(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDocComment(t *testing.T) {
	for in, want := range map[string]string{
		"a map[uint64] of \\[x\\]":  "/// a map[uint64] of [x]\n",
		"see [the docs](https://x)": "/// see [the docs](https://x)\n",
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
// testdata/snapshot. The snapshot is the whole Swift package that Generate writes into an empty
// directory, including the runtime and scaffold, so it builds as is with swift build.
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
	snapshot.Check(t, "sources", files)
}

// TestGenerateKeepsScaffold checks that Generate replaces only the paths it owns.
func TestGenerateKeepsScaffold(t *testing.T) {
	algod, indexer := snapshot.SourceSpecs(t)
	dir := t.TempDir()
	keep := map[string]string{
		"Package.swift":                                            "// edited\n",
		"Sources/" + apiTarget("algod") + "/Exports.swift":         "// edited\n",
		"Sources/" + apiTarget("algod") + "/Extra.swift":           "// hand-written\n",
		"Sources/" + ProtocolTarget + "/Models/Stale.swift":        "// removed\n",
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
		if strings.HasSuffix(rel, "Stale.swift") {
			if err == nil {
				t.Errorf("%s was not removed", rel)
			}
			continue
		}
		if err != nil || string(data) != src {
			t.Errorf("%s was changed: %q, %v", rel, data, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "Sources", apiTarget("indexer"), "Exports.swift")); err != nil {
		t.Errorf("the missing indexer Exports.swift was not written: %v", err)
	}
}

// TestSwiftBuild generates the Swift package from the algod and indexer specs in sources/, adds
// the test target in testdata/tests, builds with warnings as errors, and runs swift test. It
// needs a Swift toolchain, so it runs only with -swift.
func TestSwiftBuild(t *testing.T) {
	if !*swiftBuild {
		t.Skip("run with -swift to build the generated Swift package")
	}
	algod, indexer := snapshot.SourceSpecs(t)

	dir := t.TempDir()
	if err := Generate(dir, algod, indexer); err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(dir, "Package.swift")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	testTarget := fmt.Sprintf("        .testTarget(name: \"AlgorandTests\", dependencies: [%q, %q, %q, %q]),\n    ]",
		ProtocolTarget, HTTPTarget, apiTarget("algod"), apiTarget("indexer"))
	idx := strings.LastIndex(string(manifest), "    ]")
	if idx < 0 {
		t.Fatal("could not add test target to Package.swift")
	}
	updated := string(manifest)[:idx] + testTarget + string(manifest)[idx+len("    ]"):]
	if err := os.WriteFile(manifestPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(filepath.Join("testdata", "tests"))
	if err != nil {
		t.Fatal(err)
	}
	testDir := filepath.Join(dir, "Tests", "AlgorandTests")
	if err := os.MkdirAll(testDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".swift") {
			continue
		}
		src, err := os.ReadFile(filepath.Join("testdata", "tests", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(testDir, e.Name()), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("swift", "test", "-Xswiftc", "-warnings-as-errors")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("swift test: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}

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
		if got := model.Composed(components.Obj(fmt.Sprintf("C%d", i))); got != composedSchemas[src] {
			t.Errorf("Composed(%s) = %t, want %t", src, got, composedSchemas[src])
		}
	}
	for i, src := range unsupported {
		if err := model.CheckSupported(components.Obj(fmt.Sprintf("U%d", i))); err == nil {
			t.Errorf("CheckSupported(%s) accepted an unsupported allOf", src)
		}
	}

	b := newTestBuilder(root)
	err := b.SchemaModel("Repeated", components.Obj("Repeated"))
	if err == nil || !strings.Contains(err.Error(), "key k is declared by both A and allOf[1]") {
		t.Errorf("SchemaModel with a repeated key: got %v", err)
	}
}

func TestRecursion(t *testing.T) {
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Tree": {"properties": {"children": {"type": "array", "items": {"$ref": "#/components/schemas/Tree"}}}},
		"Loop": {"properties": {"next": {"$ref": "#/components/schemas/Loop"}}}}}}`)
	components := root.Obj("components").Obj("schemas")
	for name, ok := range map[string]bool{"Tree": true, "Loop": false} {
		b := newTestBuilder(root)
		if err := b.SchemaModel(name, components.Obj(name)); err != nil {
			t.Fatal(err)
		}
		err := model.CheckRecursion(b.API)
		if ok && err != nil || !ok && (err == nil || !strings.Contains(err.Error(), "Loop -> Loop")) {
			t.Errorf("CheckRecursion(%s) = %v", name, err)
		}
	}
}

func TestReservedNames(t *testing.T) {
	root := loadTestDoc(t, `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {
		"Result": {"properties": {"a": {"type": "string"}}},
		"Txn": {"properties": {"type": {"type": "string", "enum": ["pay"]}}}}}}`)
	components := root.Obj("components").Obj("schemas")
	b := newTestBuilder(root)
	if err := b.SchemaModel("Result", components.Obj("Result")); err != nil {
		t.Fatal(err)
	}
	if err := model.CheckNames(b.API, swiftConfig()); err == nil || !strings.Contains(err.Error(), "Result") {
		t.Errorf("CheckNames accepted a struct named Result: %v", err)
	}
	b = newTestBuilder(root)
	if err := b.SchemaModel("Txn", components.Obj("Txn")); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.API.Decls["TxnType"]; !ok {
		t.Errorf("the enum of Txn.type was not named TxnType: %v", model.SortedNames(b.API.Decls))
	}
}

func TestBoxKept(t *testing.T) {
	algod, indexer := snapshot.SourceSpecs(t)
	apis, err := buildAPIs(algod, indexer)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := apis[0].Decls["Box"]; !ok {
		t.Errorf("expected algod Box schema to keep its name Box")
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

func newTestBuilder(root *spec.Obj) *model.Builder {
	return model.NewBuilder(root, swiftConfig())
}
