package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
)

// goHandWritten lists files in go-algorand-sdk's generated directories that are maintained by
// hand.
var goHandWritten = map[string]bool{
	"account_error_response.go": true,
	"blockRaw.go":               true,
	"dryrun.go":                 true,
	"shim.go":                   true,
}

// runGo generates go-algorand-sdk's client/v2: models in common/models, and the client and
// query files in algod and indexer.
func runGo(sdkDir string, targets []*target) error {
	modelsDir := filepath.Join(sdkDir, "client", "v2", "common", "models")

	// Remove previously generated files, so files for removed models and queries go away.
	if len(targets) == 2 {
		if err := goClean(modelsDir); err != nil {
			return err
		}
	}
	for _, t := range targets {
		if err := goClean(goQueryDir(sdkDir, t.compat)); err != nil {
			return err
		}
	}
	for _, t := range targets {
		if err := generateGo(t.api, t.compat, modelsDir, goQueryDir(sdkDir, t.compat)); err != nil {
			return fmt.Errorf("%s: %w", t.compat.pkg, err)
		}
	}
	return nil
}

func goQueryDir(sdkDir string, compat apiCompat) string {
	return filepath.Join(sdkDir, "client", "v2", compat.pkg)
}

func goClean(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || goHandWritten[name] || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func generateGo(api *API, compat apiCompat, modelsDir, queryDir string) error {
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
