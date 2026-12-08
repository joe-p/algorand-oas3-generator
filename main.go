// Command algorand-oas3-generator generates the algod and indexer REST client code of the
// Algorand SDKs from the OpenAPI specs of go-algorand and indexer.
//
// Usage:
//
//	algorand-oas3-generator -lang go -sdk path/to/go-algorand-sdk \
//		-algod path/to/algod.oas3.yml -indexer path/to/indexer.oas2.json
//
// The -lang flag selects the SDK: go, java, typescript, or python. The algod spec is processed
// first. Where both APIs write to a shared models directory, models with the same name in both
// specs are written by the indexer pass, whose models are a superset of algod's.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// target is one API (algod or indexer) to generate.
type target struct {
	spec   string
	compat apiCompat
	api    *API
}

// languages maps each -lang value to its generator. A generator receives the parsed targets in
// order (algod before indexer); either may be absent.
var languages = map[string]func(sdkDir string, targets []*target) error{
	"go":         runGo,
	"java":       runJava,
	"typescript": runTypeScript,
	"python":     runPython,
}

func main() {
	lang := flag.String("lang", "go", "SDK language: "+strings.Join(languageNames(), ", "))
	algodSpec := flag.String("algod", "", "path to algod.oas3.yml")
	indexerSpec := flag.String("indexer", "", "path to indexer.oas2.json or indexer.oas3.yml")
	// With only one spec, stale shared model files are kept because the other API may still use
	// them.
	sdkDir := flag.String("sdk", "", "root of the SDK repository")
	flag.Parse()
	gen, ok := languages[*lang]
	if *sdkDir == "" || (*algodSpec == "" && *indexerSpec == "") || !ok {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(gen, *algodSpec, *indexerSpec, *sdkDir); err != nil {
		fmt.Fprintln(os.Stderr, "algorand-oas3-generator:", err)
		os.Exit(1)
	}
}

func languageNames() []string {
	names := make([]string, 0, len(languages))
	for n := range languages {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func run(gen func(string, []*target) error, algodSpec, indexerSpec, sdkDir string) error {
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
	return gen(sdkDir, targets)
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
