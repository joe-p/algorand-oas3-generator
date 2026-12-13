package java

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// generateJavaTo runs the Java generator on the test spec name in an empty SDK directory and
// returns the generated files by path relative to the v2 client directory.
func generateJavaTo(t *testing.T, name string) map[string]string {
	t.Helper()
	sdk := t.TempDir()
	if err := generate(sdk, []*spec.API{snapshot.Load(t, name)}); err != nil {
		t.Fatal(err)
	}
	return snapshot.ReadTree(t, javaDir(sdk))
}

// TestSnapshot checks the Java code generated from the specs in sources/ against
// testdata/snapshot.
func TestSnapshot(t *testing.T) {
	algod, indexer := snapshot.LoadSources(t)
	sdk := t.TempDir()
	if err := Generate(sdk, algod, indexer); err != nil {
		t.Fatal(err)
	}
	snapshot.Check(t, "sources", snapshot.ReadTree(t, javaDir(sdk)))
}

// TestSpecForms checks that the OpenAPI 3.1 and Swagger 2.0 forms of the test spec generate the
// same code.
func TestSpecForms(t *testing.T) {
	snapshot.Compare(t, "api.oas2.json", generateJavaTo(t, "api.oas3.json"), generateJavaTo(t, "api.oas2.json"))
}

// TestJavaEnumsMerge checks that regenerating Enums.java keeps the values of the existing file,
// adds new values after them, and drops the documentation of enums read back from the file.
func TestJavaEnumsMerge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Enums.java")
	old := &javaEnums{m: map[string]*javaEnum{
		"TxType":  {doc: "Old doc.", values: []string{"pay", "keyreg"}},
		"SigType": {values: []string{"sig"}},
	}}
	if err := os.WriteFile(path, []byte(old.file()), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := loadJavaEnums(path)
	if err != nil {
		t.Fatal(err)
	}
	e.store("tx-type", "New doc.", []string{"axfer", "pay"})
	src := e.file()

	for _, want := range []string{
		`@JsonProperty("pay") PAY("pay"),
        @JsonProperty("keyreg") KEYREG("keyreg"),
        @JsonProperty("axfer") AXFER("axfer"),`,
		"     * New doc.\n     */\n    public enum TxType {",
		"    public enum SigType {\n        @JsonProperty(\"sig\") SIG(\"sig\"),",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Enums.java lacks %q:\n%s", want, src)
		}
	}
	if strings.Index(src, "enum SigType") > strings.Index(src, "enum TxType") {
		t.Errorf("Enums.java is not in name order:\n%s", src)
	}
	if strings.Contains(src, "Old doc.") {
		t.Errorf("Enums.java kept documentation read back from the file:\n%s", src)
	}
}
