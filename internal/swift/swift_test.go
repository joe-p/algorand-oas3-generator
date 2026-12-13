package swift

import (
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
	} {
		if got := upperCamel(c.in); got != c.upper {
			t.Errorf("upperCamel(%q) = %q, want %q", c.in, got, c.upper)
		}
		if got := lowerCamel(upperCamel(c.in)); got != c.lower {
			t.Errorf("lowerCamel(upperCamel(%q)) = %q, want %q", c.in, got, c.lower)
		}
	}
	for in, want := range map[string]string{"pay": "pay", "close-to": "closeTo", "none": "noneValue", "default": "`default`", "1x": "v1x"} {
		if got := enumCaseName(in); got != want {
			t.Errorf("enumCaseName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSnapshot checks the code generated from the algod and indexer specs in sources/ against
// testdata/snapshot. The runtime files are copied verbatim, so they are left out.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.SourceSpecs(t)
	files, err := generateSpecs(algod, indexer)
	if err != nil {
		t.Fatal(err)
	}
	for rel := range files {
		if strings.Contains(rel, "/Runtime/") {
			delete(files, rel)
		}
	}
	snapshot.Check(t, "sources", files)
}

// TestSwiftBuild generates the package from the algod and indexer specs in sources/, builds it,
// and runs the Swift tests in testdata/SwiftTests. It needs a Swift toolchain, so it runs only
// with -swift.
func TestSwiftBuild(t *testing.T) {
	if !*swiftBuild {
		t.Skip("run with -swift to build the generated Swift package")
	}
	algod, indexer := snapshot.SourceSpecs(t)

	dir := t.TempDir()
	if err := Generate(dir, algod, indexer); err != nil {
		t.Fatal(err)
	}
	last := fmt.Sprintf(`.target(name: "%s", dependencies: ["%s", "%s"]),`, apiModules[len(apiModules)-1], ProtocolModule, HTTPModule)
	deps := `"` + strings.Join(append([]string{ProtocolModule, HTTPModule}, apiModules...), `", "`) + `"`
	manifest := strings.Replace(packageManifest(), last, last+`
        .testTarget(name: "`+PackageName+`Tests", dependencies: [`+deps+`]),`, 1)
	if manifest == packageManifest() {
		t.Fatal("the test target was not added to the package manifest")
	}
	if err := os.WriteFile(filepath.Join(dir, "Package.swift"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := filepath.Join(dir, "Tests", PackageName+"Tests")
	if err := os.MkdirAll(tests, 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("testdata", "SwiftTests", "AlgorandClientTests.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tests, "AlgorandClientTests.swift"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("swift", "test")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("swift test: %v\n%s", err, out)
	}
	t.Logf("%s", out)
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
	path := filepath.Join(t.TempDir(), "spec.json")
	doc := `{"openapi": "3.1.0", "paths": {}, "components": {"schemas": {` + strings.Join(schemas, ",") + `}}}`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := spec.LoadDocument(path, spec.AlgodNoLegacy)
	if err != nil {
		t.Fatal(err)
	}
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

	b := &builder{root: root, api: &api{namespace: "Test", decls: map[string]decl{}, protocol: map[string]decl{}},
		sources: map[string]string{}, canonical: map[string]bool{}, protocol: map[string]bool{}}
	err = b.schemaModel("Repeated", components.Obj("Repeated"))
	if err == nil || !strings.Contains(err.Error(), "key k is declared by both A and allOf[1]") {
		t.Errorf("schemaModel with a repeated key: got %v", err)
	}
}
