// Command algorand-oas3-generator generates the algod and indexer REST clients and their
// models in go-algorand-sdk's client/v2 from the OpenAPI specs of go-algorand and indexer.
//
// Usage:
//
//	algorand-oas3-generator -sdk path/to/go-algorand-sdk \
//		-algod path/to/algod.oas3.yml -indexer path/to/indexer.oas2.json
//
// The algod spec is processed first. Models with the same name in both specs are written by the
// indexer pass, whose models are a superset of algod's.
package main

import (
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
)

// handWritten lists files in the generated directories that are maintained by hand.
var handWritten = map[string]bool{
	"account_error_response.go": true,
	"blockRaw.go":               true,
	"dryrun.go":                 true,
	"shim.go":                   true,
}

func main() {
	algodSpec := flag.String("algod", "", "path to algod.oas3.yml")
	indexerSpec := flag.String("indexer", "", "path to indexer.oas3.yml")
	// With only one spec, stale model files are kept because the other API may still use them.
	sdkDir := flag.String("sdk", "", "root of the go-algorand-sdk repository")
	flag.Parse()
	if *sdkDir == "" || (*algodSpec == "" && *indexerSpec == "") {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*algodSpec, *indexerSpec, *sdkDir); err != nil {
		fmt.Fprintln(os.Stderr, "algorand-oas3-generator:", err)
		os.Exit(1)
	}
}

func run(algodSpec, indexerSpec, sdkDir string) error {
	modelsDir := filepath.Join(sdkDir, "client", "v2", "common", "models")
	type target struct {
		spec   string
		compat apiCompat
		api    *API
	}
	var targets []*target
	for _, t := range []*target{{spec: algodSpec, compat: algodCompat}, {spec: indexerSpec, compat: indexerCompat}} {
		if t.spec != "" {
			targets = append(targets, t)
		}
	}

	// Parse every spec before touching the output directories.
	for _, t := range targets {
		api, err := load(t.spec, t.compat)
		if err != nil {
			return err
		}
		t.api = api
	}

	// Remove previously generated files, so files for removed models and queries go away.
	if len(targets) == 2 {
		if err := clean(modelsDir); err != nil {
			return err
		}
	}
	for _, t := range targets {
		if err := clean(queryDir(sdkDir, t.compat)); err != nil {
			return err
		}
	}
	for _, t := range targets {
		if err := generate(t.api, t.compat, modelsDir, queryDir(sdkDir, t.compat)); err != nil {
			return fmt.Errorf("%s: %w", t.compat.pkg, err)
		}
	}
	return nil
}

func queryDir(sdkDir string, compat apiCompat) string {
	return filepath.Join(sdkDir, "client", "v2", compat.pkg)
}

func load(path string, compat apiCompat) (*API, error) {
	doc, err := loadSpec(path, compat)
	if err != nil {
		return nil, err
	}
	api, err := parse(doc, compat)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return api, nil
}

func clean(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || handWritten[name] || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func generate(api *API, compat apiCompat, modelsDir, queryDir string) error {
	for _, def := range api.Models {
		src, err := genModel(def)
		if err != nil {
			return err
		}
		if err := writeGo(filepath.Join(modelsDir, modelFilename(def)), src); err != nil {
			return err
		}
	}

	queries := make([]query, len(api.Queries))
	for i, qd := range api.Queries {
		q := newQuery(qd, compat)
		queries[i] = q
		if q.skipped() {
			continue
		}
		src, err := genQuery(q)
		if err != nil {
			return err
		}
		if err := writeGo(filepath.Join(queryDir, q.filename()), src); err != nil {
			return err
		}
	}

	src, err := genClient(queries, compat)
	if err != nil {
		return err
	}
	return writeGo(filepath.Join(queryDir, clientFilename(compat)), src)
}

// writeGo formats src as gofmt does and writes it to path.
func writeGo(path, src string) error {
	formatted, err := format.Source([]byte(src))
	if err != nil {
		return fmt.Errorf("formatting %s: %w\n%s", path, err, src)
	}
	return os.WriteFile(path, formatted, 0o644)
}
