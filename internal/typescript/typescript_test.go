package typescript

import (
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
)

// TestSnapshot checks the TypeScript models generated for api.oas3.json against
// testdata/snapshot/types.ts, before prettier formatting, and that the Swagger 2.0 form of the
// spec generates the same code.
func TestSnapshot(t *testing.T) {
	gen := func(name string) map[string]string {
		src, err := genTSModels(snapshot.Load(t, name).Models, false)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"types.ts": src}
	}
	got := gen("api.oas3.json")
	snapshot.Check(t, "api.oas3.json", got)
	snapshot.Compare(t, "api.oas2.json", got, gen("api.oas2.json"))
}
