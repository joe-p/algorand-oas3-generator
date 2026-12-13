// Package swift generates a Swift package's algod and indexer clients and models. There is no
// earlier Swift SDK to stay compatible with, so it reads the specs as written
// (spec.AlgodNoLegacy) rather than through the legacy settings that the other languages use:
//
//   - Names come from x-go-name where the spec has one, and otherwise from the spec name with
//     Go's initialisms, so AssetID and asset-id both become assetID.
//   - Algod's protocol structures (Block, SignedTransaction, LedgerStateDelta, and the schemas
//     they reference) are generated as full models instead of opaque values, with Algorand's
//     canonical encoding rules. The structures fixed by consensus (x-algorand-consensus) and the schemas
//     they reference form their own module, AlgorandProtocol, with the runtime that encodes them.
//   - A schema composed with allOf, which describes a Go struct that embeds others, has a member
//     for each referenced schema, encoded in the struct's own map.
//   - The algod and indexer clients and their models are separate modules, AlgorandAlgod and
//     AlgorandIndexer, which share the HTTP runtime in AlgorandHTTP.
//   - Operations that offer msgpack are requested as msgpack, which keeps the bytes that JSON
//     loses (x-algorand-lossy-json).
//
// The generated code depends only on Foundation; its runtime support is copied from the runtime
// directory: JSON and msgpack coding and addresses into AlgorandProtocol, and HTTP into
// AlgorandHTTP.
package swift

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// The generated package's modules. ProtocolModule holds the protocol structures, Block and
// every schema it references, and the runtime that encodes them. HTTPModule holds the HTTP
// runtime that the clients share. Each API has a module of its own, named by apiModule, with its
// client and models; it depends on ProtocolModule and HTTPModule and re-exports both.
const (
	PackageName    = "AlgorandClient"
	ProtocolModule = "AlgorandProtocol"
	HTTPModule     = "AlgorandHTTP"
)

// apiModule returns the name of an API's module, such as AlgorandAlgod for the namespace Algod.
// The module is not named after its client, because Swift resolves a module-qualified name
// such as AlgodClient.Algod against a type with the module's name.
func apiModule(namespace string) string { return "Algorand" + namespace }

// apiModules are the modules of the APIs that Generate generates, in dependency order.
var apiModules = []string{apiModule("Algod"), apiModule("Indexer")}

//go:embed runtime
var runtimeFS embed.FS

// generatedPaths are the directories and files under Sources that Generate replaces.
func generatedPaths() []string {
	paths := []string{ProtocolModule + "/Runtime", ProtocolModule + "/Models", HTTPModule + "/Runtime"}
	for _, ns := range []string{"Algod", "Indexer"} {
		paths = append(paths, apiModule(ns)+"/Models", apiModule(ns)+"/"+ns+"Client.swift")
	}
	return paths
}

// Generate generates the package's modules in sdkDir/Sources from the algod and indexer specs.
// It replaces the modules' generated directories and files (generatedPaths), and writes a
// Package.swift if sdkDir has none.
func Generate(sdkDir, algodSpec, indexerSpec string) error {
	// Parse every spec before touching the output directory.
	files, err := generateSpecs(algodSpec, indexerSpec)
	if err != nil {
		return err
	}

	sources := filepath.Join(sdkDir, "Sources")
	for _, path := range generatedPaths() {
		if err := os.RemoveAll(filepath.Join(sources, filepath.FromSlash(path))); err != nil {
			return err
		}
	}
	for rel, src := range files {
		path := filepath.Join(sources, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
	}
	manifest := filepath.Join(sdkDir, "Package.swift")
	if _, err := os.Stat(manifest); os.IsNotExist(err) {
		return os.WriteFile(manifest, []byte(packageManifest()), 0o644)
	}
	return nil
}

// generateSpecs parses the algod and indexer specs and returns the generated files, keyed by
// their paths relative to the package's Sources directory.
func generateSpecs(algodSpec, indexerSpec string) (map[string]string, error) {
	var apis []*api
	for _, in := range []struct {
		path   string
		compat spec.Compat
	}{{algodSpec, spec.AlgodNoLegacy}, {indexerSpec, spec.IndexerNoLegacy}} {
		doc, err := spec.LoadDocument(in.path, in.compat)
		if err != nil {
			return nil, err
		}
		a, err := buildAPI(doc, in.compat)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", in.path, err)
		}
		apis = append(apis, a)
	}
	return generateFiles(apis)
}

// packageManifest returns the Package.swift written into an SDK directory that has none. Each
// API module and the protocol module are library products; the HTTP module is reached through
// the API modules, which re-export it.
func packageManifest() string {
	var products, targets []string
	products = append(products, fmt.Sprintf(`.library(name: "%s", targets: ["%s"]),`, ProtocolModule, ProtocolModule))
	targets = append(targets,
		fmt.Sprintf(`.target(name: "%s"),`, ProtocolModule),
		fmt.Sprintf(`.target(name: "%s", dependencies: ["%s"]),`, HTTPModule, ProtocolModule))
	for _, m := range apiModules {
		products = append(products, fmt.Sprintf(`.library(name: "%s", targets: ["%s"]),`, m, m))
		targets = append(targets, fmt.Sprintf(`.target(name: "%s", dependencies: ["%s", "%s"]),`, m, ProtocolModule, HTTPModule))
	}
	const in = "\n        "
	return `// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "` + PackageName + `",
    platforms: [.macOS(.v12), .iOS(.v15), .tvOS(.v15), .watchOS(.v8)],
    products: [` + in + strings.Join(products, in) + `
    ],
    targets: [` + in + strings.Join(targets, in) + `
    ]
)
`
}

// generateFiles returns the package's files by slash-separated path relative to its Sources
// directory. The runtime directory holds each module's runtime files under the module's name.
func generateFiles(apis []*api) (map[string]string, error) {
	files := map[string]string{}
	for _, module := range []string{ProtocolModule, HTTPModule} {
		entries, err := runtimeFS.ReadDir("runtime/" + module)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			data, err := runtimeFS.ReadFile("runtime/" + module + "/" + e.Name())
			if err != nil {
				return nil, err
			}
			files[module+"/Runtime/"+e.Name()] = string(data)
		}
	}
	for _, a := range apis {
		for _, n := range sortedNames(a.protocol) {
			path := ProtocolModule + "/Models/" + n + ".swift"
			if _, ok := files[path]; ok {
				return nil, fmt.Errorf("two APIs declare %s.%s", ProtocolModule, n)
			}
			files[path] = protocolModelFile(a.protocol[n])
		}
		dir := apiModule(a.namespace)
		files[dir+"/"+a.client+".swift"] = clientFile(a)
		for _, n := range sortedNames(a.decls) {
			// SwiftPM needs file names that are unique within the module.
			files[dir+"/Models/"+a.namespace+"."+n+".swift"] = modelFile(a, a.decls[n])
		}
	}
	return files, nil
}

func sortedNames(decls map[string]decl) []string {
	names := make([]string, 0, len(decls))
	for n := range decls {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
