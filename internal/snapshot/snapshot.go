// Package snapshot supports the generators' snapshot tests, which compare the files generated
// from the specs in the sources/ submodules with a reviewed copy under the package's
// testdata/snapshot directory. It also loads the small test spec in internal/spec/testdata,
// whose OpenAPI 3.1 and Swagger 2.0 forms must generate the same code.
package snapshot

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// TestCompat configures the test specs: an API named algod without any spec settings.
var TestCompat = spec.Compat{Name: "algod", AuthHeader: "X-Algo-API-Token"}

var update = flag.Bool("update", false, "rewrite testdata/snapshot from the generator's output")

// Spec returns the path of a test spec in internal/spec/testdata, such as "api.oas3.json".
func Spec(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "spec", "testdata", name)
}

// Load parses the test spec name, such as "api.oas3.json", with TestCompat.
func Load(t *testing.T, name string) *spec.API {
	t.Helper()
	api, err := spec.Load(Spec(name), TestCompat)
	if err != nil {
		t.Fatal(err)
	}
	return api
}

// SourceSpecs returns the paths of the algod and indexer specs in the sources/ submodules. It
// fails the test when the submodules are not checked out.
func SourceSpecs(t *testing.T) (algod, indexer string) {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	repo := filepath.Join(filepath.Dir(file), "..", "..")
	algod = filepath.Join(repo, "sources", "go-algorand", "daemon", "algod", "api", "algod.oas3.yml")
	indexer = filepath.Join(repo, "sources", "indexer", "api", "indexer.oas2.json")
	for _, path := range []string{algod, indexer} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%v; run git submodule update --init sources/go-algorand sources/indexer", err)
		}
	}
	return algod, indexer
}

// LoadSources parses the algod and indexer specs in the sources/ submodules with the legacy
// settings, as the generator does for the legacy languages.
func LoadSources(t *testing.T) (algod, indexer *spec.API) {
	t.Helper()
	algodPath, indexerPath := SourceSpecs(t)
	algod, err := spec.Load(algodPath, spec.AlgodCompat)
	if err != nil {
		t.Fatal(err)
	}
	indexer, err = spec.Load(indexerPath, spec.IndexerCompat)
	if err != nil {
		t.Fatal(err)
	}
	return algod, indexer
}

// buildOutput are the files and directories that building a snapshot in place creates, such as
// cargo's target directory and lock file. They are not part of the snapshot: ReadTree skips
// them and Check -update keeps them.
var buildOutput = map[string]bool{"target": true, "Cargo.lock": true, ".build": true, "Package.resolved": true}

// ReadTree returns the files under root by slash-separated path relative to root, without build
// output.
func ReadTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && buildOutput[d.Name()] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Check compares got, generated from the spec called name, with the files in
// testdata/snapshot. With -update, it first rewrites testdata/snapshot from got.
func Check(t *testing.T, name string, got map[string]string) {
	t.Helper()
	dir := filepath.Join("testdata", "snapshot")
	if *update {
		if _, err := os.Stat(dir); err == nil {
			for rel := range ReadTree(t, dir) {
				if err := os.Remove(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
					t.Fatal(err)
				}
			}
		}
		for rel, src := range got {
			path := filepath.Join(dir, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	Compare(t, name, ReadTree(t, dir), got)
}

// Compare reports every file that differs between want and got, or is missing from either.
func Compare(t *testing.T, name string, want, got map[string]string) {
	t.Helper()
	for rel, w := range want {
		g, ok := got[rel]
		switch {
		case !ok:
			t.Errorf("%s: %s was not generated", name, rel)
		case g != w:
			t.Errorf("%s: %s differs:\n--- got\n%s\n--- want\n%s", name, rel, g, w)
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			t.Errorf("%s: unexpected file %s", name, rel)
		}
	}
}
