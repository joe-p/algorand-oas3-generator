// Command algorand-oas3-generator generates the algod and indexer REST client code of the
// Algorand SDKs from the OpenAPI specs of go-algorand and indexer.
//
// Usage:
//
//	algorand-oas3-generator <go|java|typescript|python> -sdk path/to/sdk \
//		-algod path/to/algod.oas3.yml -indexer path/to/indexer.oas2.json
//
// The first argument selects the SDK. The algod spec is processed before the indexer spec; with
// only one of them, only that API's files are regenerated.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/golang"
	"github.com/joe-p/algorand-oas3-generator/internal/java"
	"github.com/joe-p/algorand-oas3-generator/internal/python"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
	"github.com/joe-p/algorand-oas3-generator/internal/typescript"
)

// generator generates an SDK's code in sdkDir from the parsed APIs, in order (algod before
// indexer); either may be absent.
type generator func(sdkDir string, apis []*spec.API) error

// languages maps each language argument to its generator.
var languages = map[string]generator{
	"go":         golang.Generate,
	"java":       java.Generate,
	"typescript": typescript.Generate,
	"python":     python.Generate,
}

const name = "algorand-oas3-generator"

func main() {
	names := make([]string, 0, len(languages))
	for n := range languages {
		names = append(names, n)
	}
	sort.Strings(names)
	usage := func() {
		fmt.Fprintf(os.Stderr, "usage: %s <%s> -sdk dir [-algod spec] [-indexer spec]\n", name, strings.Join(names, "|"))
	}
	if len(os.Args) < 2 || languages[os.Args[1]] == nil {
		usage()
		os.Exit(2)
	}
	lang := os.Args[1]

	fs := flag.NewFlagSet(name+" "+lang, flag.ExitOnError)
	fs.Usage = func() {
		usage()
		fs.PrintDefaults()
	}
	algodSpec := fs.String("algod", "", "path to algod.oas3.yml")
	indexerSpec := fs.String("indexer", "", "path to indexer.oas2.json or indexer.oas3.yml")
	// With only one spec, stale shared model files are kept because the other API may still use
	// them.
	sdkDir := fs.String("sdk", "", "root of the SDK repository")
	fs.Parse(os.Args[2:])
	if *sdkDir == "" || (*algodSpec == "" && *indexerSpec == "") || fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	if err := run(languages[lang], *algodSpec, *indexerSpec, *sdkDir); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(1)
	}
}

// run loads the given specs (an empty path skips that API) and runs gen on them.
func run(gen generator, algodSpec, indexerSpec, sdkDir string) error {
	// Parse every spec before touching the output directories.
	var apis []*spec.API
	for _, t := range []struct {
		path   string
		compat spec.Compat
	}{{algodSpec, spec.AlgodCompat}, {indexerSpec, spec.IndexerCompat}} {
		if t.path == "" {
			continue
		}
		api, err := spec.Load(t.path, t.compat)
		if err != nil {
			return err
		}
		apis = append(apis, api)
	}
	return gen(sdkDir, apis)
}
