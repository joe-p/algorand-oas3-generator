package python

import (
	"reflect"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// TestSnapshot checks the Python models generated from the specs in sources/ against
// testdata/snapshot. The snapshot is black-formatted: `black -l 79 --check testdata/snapshot`
// must pass.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.LoadSources(t)
	files, err := genPython(spec.ShareModels([]*spec.API{algod, indexer}, spec.FirstType), pySDKCompat)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Check(t, "sources", files)
}

// pyTestCompat exercises the legacy parameter order and a retired property.
var pyTestCompat = pyCompat{
	legacyParams: map[string][]string{"Account": {"status", "address", "retired", "amount"}},
	retiredProps: map[string]pyProp{
		"Account.retired": {TypeDef: spec.TypeDef{PropertyName: "retired", Doc: "A property the spec dropped."}, Attr: "retired", PyType: "str"},
	},
}

// TestSpecForms checks that the OpenAPI 3.1 and Swagger 2.0 forms of the test spec generate the
// same code.
func TestSpecForms(t *testing.T) {
	gen := func(name string) map[string]string {
		files, err := genPython([]*spec.API{snapshot.Load(t, name)}, pyTestCompat)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	snapshot.Compare(t, "api.oas2.json", gen("api.oas3.json"), gen("api.oas2.json"))
}

// TestMergePyModels checks that a model in both APIs gets the union of their properties, with
// the first API's definition of a shared property.
func TestMergePyModels(t *testing.T) {
	algod := &spec.API{Models: []spec.StructDef{{Name: "Account", Props: []spec.TypeDef{
		{PropertyName: "shared", Type: "integer", Doc: "algod"},
		{PropertyName: "z-algod-only", Type: "string"},
	}}}}
	indexer := &spec.API{Models: []spec.StructDef{{Name: "Account", Props: []spec.TypeDef{
		{PropertyName: "a-indexer-only", Type: "boolean"},
		{PropertyName: "shared", Type: "string", Doc: "indexer"},
	}}}}
	models, err := mergePyModels([]*spec.API{algod, indexer}, pyCompat{legacyParams: map[string][]string{"Account": {"z_algod_only"}}})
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

	if _, err := mergePyModels([]*spec.API{algod}, pyCompat{legacyParams: map[string][]string{"Account": {"gone"}}}); err == nil {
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
