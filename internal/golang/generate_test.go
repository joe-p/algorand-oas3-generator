package golang

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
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

// TestSnapshot checks the generated code for api.oas3.json against testdata/snapshot, a
// recording of this generator's earlier output, and that its Swagger 2.0 equivalent,
// api.oas2.json (converted by go-algorand's oas3to2.py), generates the same code.
func TestSnapshot(t *testing.T) {
	got := generateTo(t, "api.oas3.json")
	snapshot.Check(t, "api.oas3.json", got)
	snapshot.Compare(t, "api.oas2.json", got, generateTo(t, "api.oas2.json"))
}
