package golang

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// generateTo runs the generator on the test spec name and returns the generated files by path
// relative to the output directory.
func generateTo(t *testing.T, name string) map[string]string {
	t.Helper()
	api := snapshot.Load(t, name)
	out := t.TempDir()
	modelsDir := filepath.Join(out, "models")
	queryDir := filepath.Join(out, "algod")
	for _, dir := range []string{modelsDir, queryDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateGo(api, compatFor(api), modelsDir, queryDir); err != nil {
		t.Fatal(err)
	}
	return snapshot.ReadTree(t, out)
}

// TestSnapshot checks the code generated from the specs in sources/ against testdata/snapshot.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.LoadSources(t)
	sdk := t.TempDir()
	for _, api := range []*spec.API{algod, indexer} {
		if err := os.MkdirAll(goQueryDir(sdk, compatFor(api)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(sdk, "client", "v2", "common", "models"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Generate(sdk, algod, indexer); err != nil {
		t.Fatal(err)
	}
	snapshot.Check(t, "sources", snapshot.ReadTree(t, filepath.Join(sdk, "client", "v2")))
}

// TestSpecForms checks that the OpenAPI 3.1 and Swagger 2.0 forms of the test spec, api.oas3.json
// and api.oas2.json (converted by go-algorand's oas3to2.py), generate the same code.
func TestSpecForms(t *testing.T) {
	snapshot.Compare(t, "api.oas2.json", generateTo(t, "api.oas3.json"), generateTo(t, "api.oas2.json"))
}
