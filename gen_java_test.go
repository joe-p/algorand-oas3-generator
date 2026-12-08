package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateJavaTo runs the Java generator on spec in an empty SDK directory and returns the
// generated files by path relative to the v2 client directory.
func generateJavaTo(t *testing.T, spec string) map[string]string {
	t.Helper()
	api, err := load(spec, testCompat)
	if err != nil {
		t.Fatal(err)
	}
	sdk := t.TempDir()
	if err := runJava(sdk, []*target{{spec: spec, compat: testCompat, api: api}}); err != nil {
		t.Fatal(err)
	}
	return readTree(t, javaDir(sdk))
}

// TestSnapshotJava checks the Java code generated for testdata/api.oas3.json against
// testdata/snapshot-java, and that the Swagger 2.0 form of the spec generates the same code.
func TestSnapshotJava(t *testing.T) {
	snapshot := filepath.Join("testdata", "snapshot-java")
	got := generateJavaTo(t, filepath.Join("testdata", "api.oas3.json"))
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
	compareTrees(t, "api.oas2.json", got, generateJavaTo(t, filepath.Join("testdata", "api.oas2.json")))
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
