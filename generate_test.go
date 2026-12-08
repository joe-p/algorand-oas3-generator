package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/snapshot from the generator's output")

var testCompat = apiCompat{
	pkg:        "algod",
	authHeader: "X-Algo-API-Token",
	querySkip:  []string{"Metrics"},
}

// generateTo runs the generator on spec and returns the generated files by path relative to the
// output directory.
func generateTo(t *testing.T, spec string) map[string]string {
	t.Helper()
	api, err := load(spec, testCompat)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	modelsDir := filepath.Join(out, "models")
	queryDir := filepath.Join(out, "algod")
	for _, dir := range []string{modelsDir, queryDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateGo(api, testCompat, modelsDir, queryDir); err != nil {
		t.Fatal(err)
	}
	return readTree(t, out)
}

func readTree(t *testing.T, root string) map[string]string {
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

// TestSnapshot checks the generated code for testdata/api.oas3.json against
// testdata/snapshot, a recording of this generator's earlier output, and that its Swagger 2.0
// equivalent, testdata/api.oas2.json (converted by go-algorand's oas3to2.py), generates the same
// code.
func TestSnapshot(t *testing.T) {
	snapshot := filepath.Join("testdata", "snapshot")
	got := generateTo(t, filepath.Join("testdata", "api.oas3.json"))

	if *update {
		if err := os.RemoveAll(snapshot); err != nil {
			t.Fatal(err)
		}
		for rel, src := range got {
			path := filepath.Join(snapshot, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	compareTrees(t, "api.oas3.json", readTree(t, snapshot), got)
	compareTrees(t, "api.oas2.json", got, generateTo(t, filepath.Join("testdata", "api.oas2.json")))
}

func compareTrees(t *testing.T, name string, want, got map[string]string) {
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
