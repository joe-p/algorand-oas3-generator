// Command algorand-oas3-generator generates the algod and indexer REST client code of the
// Algorand SDKs from the OpenAPI specs of go-algorand and indexer.
//
// Usage:
//
//	algorand-oas3-generator <go|java|python|rust|swift|typescript> -sdk path/to/sdk \
//		-algod path/to/algod.oas3.yml -indexer path/to/indexer.oas2.json
//
// The first argument selects the SDK. Both specs are required: algod and indexer share model
// files, which are generated from both.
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
	"github.com/joe-p/algorand-oas3-generator/internal/rust"
	"github.com/joe-p/algorand-oas3-generator/internal/spec"
	"github.com/joe-p/algorand-oas3-generator/internal/swift"
	"github.com/joe-p/algorand-oas3-generator/internal/typescript"
)

// generator generates an SDK's code in sdkDir from the algod and indexer spec files.
type generator func(sdkDir, algodSpec, indexerSpec string) error

// languages maps each language argument to its generator.
var languages = map[string]generator{
	"go":         legacy(golang.Generate),
	"java":       legacy(java.Generate),
	"typescript": legacy(typescript.Generate),
	"python":     legacy(python.Generate),
	"rust":       rust.Generate,
	"swift":      swift.Generate,
}

const name = "algorand-oas3-generator"

func main() {
	names := make([]string, 0, len(languages))
	for n := range languages {
		names = append(names, n)
	}
	sort.Strings(names)
	usage := func() {
		fmt.Fprintf(os.Stderr, "usage: %s <%s> -sdk dir -algod spec -indexer spec\n", name, strings.Join(names, "|"))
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
	sdkDir := fs.String("sdk", "", "root of the SDK repository")
	fs.Parse(os.Args[2:])
	if *sdkDir == "" || fs.NArg() > 0 {
		fs.Usage()
		os.Exit(2)
	}
	// Generating from one spec would regenerate the shared models without the other API's
	// properties, silently dropping fields from the SDK.
	if *algodSpec == "" || *indexerSpec == "" {
		fmt.Fprintf(os.Stderr, "%s: both -algod and -indexer are required\n", name)
		fs.Usage()
		os.Exit(2)
	}
	if err := languages[lang](*sdkDir, *algodSpec, *indexerSpec); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(1)
	}
}

// legacy adapts the generator of an SDK whose generated API must stay compatible with the legacy
// specs: it parses both specs with the legacy settings and runs gen on them.
func legacy(gen func(sdkDir string, algod, indexer *spec.API) error) generator {
	return func(sdkDir, algodSpec, indexerSpec string) error {
		// Parse every spec before touching the output directories.
		algod, err := spec.Load(algodSpec, spec.AlgodCompat)
		if err != nil {
			return err
		}
		indexer, err := spec.Load(indexerSpec, spec.IndexerCompat)
		if err != nil {
			return err
		}
		return gen(sdkDir, algod, indexer)
	}
}
