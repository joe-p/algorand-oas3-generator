// Package snapshot supports the generators' snapshot tests, which compare generated files with
// a reviewed copy under the package's testdata/snapshot directory.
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

// ReadTree returns the files under root by slash-separated path relative to root.
func ReadTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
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
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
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
