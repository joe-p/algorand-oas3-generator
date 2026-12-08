package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSnapshotTypeScript checks the TypeScript models generated for testdata/api.oas3.json
// against testdata/snapshot-ts/types.ts, before prettier formatting, and that the Swagger 2.0
// form of the spec generates the same code.
func TestSnapshotTypeScript(t *testing.T) {
	snapshot := filepath.Join("testdata", "snapshot-ts", "types.ts")
	gen := func(spec string) string {
		api, err := load(filepath.Join("testdata", spec), testCompat)
		if err != nil {
			t.Fatal(err)
		}
		src, err := genTSModels(api.Models, false)
		if err != nil {
			t.Fatal(err)
		}
		return src
	}
	got := gen("api.oas3.json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(snapshot), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(snapshot, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("api.oas3.json: types.ts differs:\n--- got\n%s\n--- want\n%s", got, want)
	}
	if oas2 := gen("api.oas2.json"); oas2 != got {
		t.Errorf("api.oas2.json: types.ts differs from api.oas3.json's:\n%s", oas2)
	}
}
