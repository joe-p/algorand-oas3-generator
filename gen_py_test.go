package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// pyTestCompat exercises the legacy parameter order and a retired property.
var pyTestCompat = pyCompat{
	legacyParams: map[string][]string{"Account": {"status", "address", "retired", "amount"}},
	retiredProps: map[string]pyProp{
		"Account.retired": {TypeDef: TypeDef{PropertyName: "retired", Doc: "A property the spec dropped."}, Attr: "retired", PyType: "str"},
	},
}

// TestSnapshotPython checks the Python models generated for testdata/api.oas3.json against
// testdata/snapshot-python, and that the Swagger 2.0 form of the spec generates the same code.
// The snapshot is black-formatted: `black -l 79 --check testdata/snapshot-python` must pass.
func TestSnapshotPython(t *testing.T) {
	snapshot := filepath.Join("testdata", "snapshot-python")
	gen := func(spec string) map[string]string {
		api, err := load(filepath.Join("testdata", spec), testCompat)
		if err != nil {
			t.Fatal(err)
		}
		files, err := genPython([]*API{api}, pyTestCompat)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	got := gen("api.oas3.json")
	if *update {
		if err := os.RemoveAll(snapshot); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(snapshot, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, src := range got {
			if err := os.WriteFile(filepath.Join(snapshot, name), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	compareTrees(t, "api.oas3.json", readTree(t, snapshot), got)
	compareTrees(t, "api.oas2.json", got, gen("api.oas2.json"))
}

// TestMergePyModels checks that a model in both APIs gets the union of their properties, with
// the first API's definition of a shared property.
func TestMergePyModels(t *testing.T) {
	algod := &API{Models: []StructDef{{Name: "Account", Props: []TypeDef{
		{PropertyName: "shared", Type: "integer", Doc: "algod"},
		{PropertyName: "z-algod-only", Type: "string"},
	}}}}
	indexer := &API{Models: []StructDef{{Name: "Account", Props: []TypeDef{
		{PropertyName: "a-indexer-only", Type: "boolean"},
		{PropertyName: "shared", Type: "string", Doc: "indexer"},
	}}}}
	models, err := mergePyModels([]*API{algod, indexer}, pyCompat{legacyParams: map[string][]string{"Account": {"z_algod_only"}}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range models[0].Props {
		got = append(got, p.Attr+":"+p.PyType+":"+p.Doc)
	}
	want := []string{"z_algod_only:str:", "a_indexer_only:bool:", "shared:int:algod"}
	if !reflect.DeepEqual(got, want) || models[0].Positional != 1 {
		t.Errorf("got %v (positional %d), want %v (positional 1)", got, models[0].Positional, want)
	}

	if _, err := mergePyModels([]*API{algod}, pyCompat{legacyParams: map[string][]string{"Account": {"gone"}}}); err == nil {
		t.Error("a legacy parameter missing from the spec was not reported")
	}
}

func TestPySnake(t *testing.T) {
	for in, want := range map[string]string{
		"ApplicationKVStorage":           "application_kv_storage",
		"amount-without-pending-rewards": "amount_without_pending_rewards",
		"TealValue":                      "teal_value",
		"txn-id":                         "txn_id",
	} {
		if got := pySnake(in); got != want {
			t.Errorf("pySnake(%q) = %q, want %q", in, got, want)
		}
	}
}
