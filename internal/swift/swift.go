// Package swift generates a Swift package's algod and indexer clients and models. There is no
// earlier Swift SDK to stay compatible with, so it reads the specs as written
// (spec.AlgodNoLegacy) rather than through the legacy settings that the other languages use:
//
//   - Names come from x-go-name where the spec has one, and otherwise from the spec name with
//     Go's initialisms, so AssetID and asset-id both become assetID.
//   - Algod's protocol structures (Block, SignedTransaction, LedgerStateDelta, and the schemas
//     they reference) are generated as full models instead of opaque values, with Algorand's
//     canonical encoding rules.
//   - Operations that offer msgpack are requested as msgpack, which keeps the bytes that JSON
//     loses (x-algorand-lossy-json).
//
// The generated code depends only on Foundation; its runtime support (JSON and msgpack coding,
// addresses, and HTTP) is copied from the runtime directory.
package swift

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// Module is the name of the generated Swift module.
const Module = "AlgorandClient"

//go:embed runtime/*.swift
var runtimeFS embed.FS

// Generate generates the Swift module in sdkDir/Sources/AlgorandClient from the algod and
// indexer specs. It replaces the module's Runtime, Algod, and Indexer directories, and writes a
// Package.swift if sdkDir has none.
func Generate(sdkDir, algodSpec, indexerSpec string) error {
	// Parse every spec before touching the output directory.
	files, err := generateSpecs(algodSpec, indexerSpec)
	if err != nil {
		return err
	}

	moduleDir := filepath.Join(sdkDir, "Sources", Module)
	for _, dir := range []string{"Runtime", "Algod", "Indexer"} {
		if err := os.RemoveAll(filepath.Join(moduleDir, dir)); err != nil {
			return err
		}
	}
	for rel, src := range files {
		path := filepath.Join(moduleDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
	}
	manifest := filepath.Join(sdkDir, "Package.swift")
	if _, err := os.Stat(manifest); os.IsNotExist(err) {
		return os.WriteFile(manifest, []byte(packageManifest), 0o644)
	}
	return nil
}

// generateSpecs parses the algod and indexer specs and returns the generated files, keyed by
// their paths relative to the module's source directory.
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

// packageManifest is the Package.swift written into an SDK directory that has none.
const packageManifest = `// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "` + Module + `",
    platforms: [.macOS(.v12), .iOS(.v15), .tvOS(.v15), .watchOS(.v8)],
    products: [
        .library(name: "` + Module + `", targets: ["` + Module + `"]),
    ],
    targets: [
        .target(name: "` + Module + `"),
    ]
)
`

// generateFiles returns the module's files by slash-separated path relative to the module
// directory.
func generateFiles(apis []*api) (map[string]string, error) {
	files := map[string]string{}
	entries, err := runtimeFS.ReadDir("runtime")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		data, err := runtimeFS.ReadFile("runtime/" + e.Name())
		if err != nil {
			return nil, err
		}
		files["Runtime/"+e.Name()] = string(data)
	}
	for _, a := range apis {
		dir := a.namespace
		files[dir+"/"+a.client+".swift"] = clientFile(a)
		names := make([]string, 0, len(a.decls))
		for n := range a.decls {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			// SwiftPM needs file names that are unique within the module.
			files[dir+"/Models/"+a.namespace+"."+n+".swift"] = modelFile(a, a.decls[n])
		}
	}
	return files, nil
}
