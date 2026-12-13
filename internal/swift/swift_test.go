package swift

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/joe-p/algorand-oas3-generator/internal/snapshot"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

var swiftBuild = flag.Bool("swift", false, "build the Swift package generated from the specs in sources/ and run its tests")

func TestNames(t *testing.T) {
	for _, c := range []struct{ in, upper, lower string }{
		{"amount-without-pending-rewards", "AmountWithoutPendingRewards", "amountWithoutPendingRewards"},
		{"asset-id", "AssetID", "assetID"},
		{"tx_type", "TxType", "txType"},
		{"PrevTimestamp", "PrevTimestamp", "prevTimestamp"},
		{"KVMods", "KVMods", "kvMods"},
		{"URL", "URL", "url"},
		{"url", "URL", "url"},
		{"IDs", "IDs", "ids"},
		{"AppID", "AppID", "appID"},
		{"txid", "Txid", "txid"},
	} {
		if got := upperCamel(c.in); got != c.upper {
			t.Errorf("upperCamel(%q) = %q, want %q", c.in, got, c.upper)
		}
		if got := lowerCamel(upperCamel(c.in)); got != c.lower {
			t.Errorf("lowerCamel(upperCamel(%q)) = %q, want %q", c.in, got, c.lower)
		}
	}
	for in, want := range map[string]string{"pay": "pay", "close-to": "closeTo", "none": "noneValue", "default": "`default`", "1x": "v1x"} {
		if got := enumCaseName(in); got != want {
			t.Errorf("enumCaseName(%q) = %q, want %q", in, got, want)
		}
	}
}

// generateTestSpec generates the files for the test spec, without the runtime files, which are
// copied verbatim.
func generateTestSpec(t *testing.T, name string) map[string]string {
	t.Helper()
	compat := spec.AlgodNoLegacy
	doc, err := spec.LoadDocument(snapshot.Spec(name), compat)
	if err != nil {
		t.Fatal(err)
	}
	a, err := buildAPI(doc, compat)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generateFiles([]*api{a})
	if err != nil {
		t.Fatal(err)
	}
	for rel := range files {
		if strings.HasPrefix(rel, "Runtime/") {
			delete(files, rel)
		}
	}
	return files
}

// TestSnapshot checks the code generated for api.oas3.json against testdata/snapshot. The
// Swagger 2.0 form of the spec is not compared, because the conversion drops x-go-name and the
// msgpack media types.
func TestSnapshot(t *testing.T) {
	snapshot.Check(t, "api.oas3.json", generateTestSpec(t, "api.oas3.json"))
}

// TestSwiftBuild generates the package from the algod and indexer specs in sources/, builds it,
// and runs the Swift tests in testdata/SwiftTests. It needs the sources submodules and a Swift
// toolchain, so it runs only with -swift.
func TestSwiftBuild(t *testing.T) {
	if !*swiftBuild {
		t.Skip("run with -swift to build the generated Swift package")
	}
	_, file, _, _ := runtime.Caller(0)
	repo := filepath.Join(filepath.Dir(file), "..", "..")
	algod := filepath.Join(repo, "sources", "go-algorand", "daemon", "algod", "api", "algod.oas3.yml")
	indexer := filepath.Join(repo, "sources", "indexer", "api", "indexer.oas2.json")

	dir := t.TempDir()
	if err := Generate(dir, algod, indexer); err != nil {
		t.Fatal(err)
	}
	manifest := strings.Replace(packageManifest, `        .target(name: "`+Module+`"),`,
		`        .target(name: "`+Module+`"),
        .testTarget(name: "`+Module+`Tests", dependencies: ["`+Module+`"]),`, 1)
	if err := os.WriteFile(filepath.Join(dir, "Package.swift"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := filepath.Join(dir, "Tests", Module+"Tests")
	if err := os.MkdirAll(tests, 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("testdata", "SwiftTests", "AlgorandClientTests.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tests, "AlgorandClientTests.swift"), src, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("swift", "test")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("swift test: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}
