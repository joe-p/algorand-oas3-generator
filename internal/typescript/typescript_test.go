package typescript

import (
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// TestSnapshot checks the TypeScript models generated from the specs in sources/ against
// testdata/snapshot, before prettier formatting.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.LoadSources(t)
	got := map[string]string{}
	for _, api := range []*spec.API{algod, indexer} {
		src, err := genTSModels(api.Models, api.Name == "indexer")
		if err != nil {
			t.Fatal(err)
		}
		got[api.Name+"/types.ts"] = src
	}
	snapshot.Check(t, "sources", got)
}

// TestSpecForms checks that the OpenAPI 3.1 and Swagger 2.0 forms of the test spec generate the
// same code.
func TestSpecForms(t *testing.T) {
	gen := func(name string) map[string]string {
		src, err := genTSModels(snapshot.Load(t, name).Models, false)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"types.ts": src}
	}
	snapshot.Compare(t, "api.oas2.json", gen("api.oas3.json"), gen("api.oas2.json"))
}
