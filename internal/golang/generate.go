// Package golang generates go-algorand-sdk's client/v2. It is a port of the go_templates of the
// Java generator (github.com/algorand/generator).
package golang

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// goHandWritten lists files in go-algorand-sdk's generated directories that are maintained by
// hand.
var goHandWritten = map[string]bool{
	"account_error_response.go": true,
	"blockRaw.go":               true,
	"dryrun.go":                 true,
	"shim.go":                   true,
}

// apiCompat holds the Go-specific settings of one API.
type apiCompat struct {
	// pkg is the Go package of the client and query files.
	pkg string
	// authHeader is the header that carries the API token.
	authHeader string
	// querySkip lists query types that get neither a file nor a client method.
	querySkip []string
}

func compatFor(api *spec.API) apiCompat {
	return apiCompat{pkg: api.Name, authHeader: api.AuthHeader, querySkip: querySkip[api.Name]}
}

// Generate generates go-algorand-sdk's client/v2 in sdkDir from the algod and indexer APIs:
// models in common/models, and the client and query files in algod and indexer.
func Generate(sdkDir string, algod, indexer *spec.API) error {
	// Both APIs write to common/models, so a model in both gets one definition, from algod first.
	apis := spec.ShareModels([]*spec.API{algod, indexer}, spec.FirstType)
	modelsDir := filepath.Join(sdkDir, "client", "v2", "common", "models")

	// Remove previously generated files, so files for removed models and queries go away.
	if err := goClean(modelsDir); err != nil {
		return err
	}
	for _, api := range apis {
		if err := goClean(goQueryDir(sdkDir, compatFor(api))); err != nil {
			return err
		}
	}
	for _, api := range apis {
		if err := generateGo(api, compatFor(api), modelsDir, goQueryDir(sdkDir, compatFor(api))); err != nil {
			return fmt.Errorf("%s: %w", api.Name, err)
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

func generateGo(api *spec.API, compat apiCompat, modelsDir, queryDir string) error {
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
