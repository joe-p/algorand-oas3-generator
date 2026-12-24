// Package swift generates a Swift Package Manager package of algod and indexer clients,
// models, and protocol helpers in Swift. It reads the specs as written (spec.AlgodNoLegacy and
// spec.IndexerNoLegacy) via internal/model:
//
//   - Names follow Swift API Design Guidelines: UpperCamelCase for types and lowerCamelCase with
//     initialism rules for properties, methods, parameters, and enum cases.
//   - Consensus protocol structures (x-algorand-consensus) and everything they reference live in
//     AlgorandProtocol along with the zero-dependency encoding and protocol runtime.
//   - AlgorandHTTP holds the HTTPTransport protocol, URLSessionTransport, and request/response
//     helpers.
//   - AlgorandAlgod and AlgorandIndexer each hold a client and its models, kept apart in separate
//     modules.
package swift

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
)

// The generated SwiftPM package's target names.
const (
	ProtocolTarget = "AlgorandProtocol"
	HTTPTarget     = "AlgorandHTTP"
)

// apiTarget returns the SwiftPM target name for an API, such as AlgorandAlgod.
func apiTarget(name string) string {
	return "Algorand" + strings.ToUpper(name[:1]) + name[1:]
}

var apiNames = []string{"algod", "indexer"}

//go:embed runtime
var runtimeFS embed.FS

// generatedPaths are the directories and files, relative to the package root, that Generate
// replaces.
func generatedPaths() []string {
	paths := []string{
		"Sources/" + ProtocolTarget + "/Runtime",
		"Sources/" + ProtocolTarget + "/Models",
		"Sources/" + HTTPTarget + "/Runtime",
	}
	for _, name := range apiNames {
		t := apiTarget(name)
		paths = append(paths, "Sources/"+t+"/Models", "Sources/"+t+"/Client.swift")
	}
	return paths
}

// Generate generates the SwiftPM package in sdkDir from the algod and indexer specs. It replaces
// the generated directories and files (generatedPaths), and writes Package.swift and Exports.swift
// files (scaffoldFiles) only where sdkDir does not have them.
func Generate(sdkDir, algodSpec, indexerSpec string) error {
	// Parse both specs before touching the output directory.
	apis, err := buildAPIs(algodSpec, indexerSpec)
	if err != nil {
		return err
	}
	files, err := generateFiles(apis)
	if err != nil {
		return err
	}
	scaffold := scaffoldFiles(apis)

	for _, path := range generatedPaths() {
		if err := os.RemoveAll(filepath.Join(sdkDir, filepath.FromSlash(path))); err != nil {
			return err
		}
	}
	write := func(rel, src string) error {
		path := filepath.Join(sdkDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, []byte(src), 0o644)
	}
	for rel, src := range files {
		if err := write(rel, src); err != nil {
			return err
		}
	}
	for rel, src := range scaffold {
		if _, err := os.Stat(filepath.Join(sdkDir, filepath.FromSlash(rel))); os.IsNotExist(err) {
			if err := write(rel, src); err != nil {
				return err
			}
		}
	}
	return nil
}

// buildAPIs parses the algod and indexer specs.
func buildAPIs(algodSpec, indexerSpec string) ([]*model.API, error) {
	return model.BuildAPIs(algodSpec, indexerSpec, swiftConfig())
}

// generateFiles returns the files that Generate replaces, keyed by slash-separated path relative
// to the package root.
func generateFiles(apis []*model.API) (map[string]string, error) {
	files := map[string]string{}
	for _, target := range []string{ProtocolTarget, HTTPTarget} {
		entries, err := runtimeFS.ReadDir("runtime/" + target)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			data, err := runtimeFS.ReadFile("runtime/" + target + "/" + e.Name())
			if err != nil {
				return nil, err
			}
			files["Sources/"+target+"/Runtime/"+e.Name()] = string(data)
		}
	}

	protocol := map[string]model.Decl{}
	for _, a := range apis {
		for n, d := range a.Protocol {
			if _, ok := protocol[n]; ok {
				return nil, fmt.Errorf("two APIs declare %s.%s", ProtocolTarget, n)
			}
			protocol[n] = d
		}
	}

	if extra := extraByteLengths(protocol); len(extra) > 0 {
		var b strings.Builder
		b.WriteString(header + "\n")
		for _, n := range extra {
			fmt.Fprintf(&b, "public enum ByteLength%d: ByteLength {\n    public static let byteCount = %d\n}\n", n, n)
		}
		files["Sources/"+ProtocolTarget+"/Models/ByteLengths.swift"] = b.String()
	}

	for n, d := range protocol {
		files["Sources/"+ProtocolTarget+"/Models/"+n+".swift"] = modelFile(d, nil, protocolImpls[d.DeclName()])
	}

	for _, a := range apis {
		target := apiTarget(a.Name)
		files["Sources/"+target+"/Client.swift"] = clientFile(a)
		for n, d := range a.Decls {
			files["Sources/"+target+"/Models/"+n+".swift"] = modelFile(d, []string{ProtocolTarget}, apiImpls[a.Name][d.DeclName()])
		}
	}
	return files, nil
}

// scaffoldFiles returns Package.swift and module re-export files, which Generate writes only if
// missing so they can be edited.
func scaffoldFiles(apis []*model.API) map[string]string {
	var products, targets []string
	allTargets := []string{ProtocolTarget, HTTPTarget}
	for _, a := range apis {
		allTargets = append(allTargets, apiTarget(a.Name))
	}
	for _, t := range allTargets {
		products = append(products, fmt.Sprintf("        .library(name: %q, targets: [%q]),", t, t))
	}
	targets = append(targets,
		fmt.Sprintf("        .target(name: %q),", ProtocolTarget),
		fmt.Sprintf("        .target(name: %q, dependencies: [%q]),", HTTPTarget, ProtocolTarget),
	)
	for _, a := range apis {
		targets = append(targets, fmt.Sprintf("        .target(name: %q, dependencies: [%q, %q]),",
			apiTarget(a.Name), ProtocolTarget, HTTPTarget))
	}

	pkg := "// swift-tools-version: 6.0\n\n" +
		"import PackageDescription\n\n" +
		"let package = Package(\n" +
		"    name: \"Algorand\",\n" +
		"    platforms: [\n" +
		"        .macOS(.v13),\n" +
		"        .iOS(.v16),\n" +
		"        .tvOS(.v16),\n" +
		"        .watchOS(.v9),\n" +
		"    ],\n" +
		"    products: [\n" +
		strings.Join(products, "\n") + "\n" +
		"    ],\n" +
		"    targets: [\n" +
		strings.Join(targets, "\n") + "\n" +
		"    ]\n" +
		")\n"

	files := map[string]string{
		"Package.swift": pkg,
	}

	// AlgorandAlgod shares one name set with AlgorandProtocol, so re-exporting both
	// AlgorandProtocol and AlgorandHTTP keeps imports self-contained without ambiguity.
	files["Sources/"+apiTarget("algod")+"/Exports.swift"] =
		"@_exported import AlgorandHTTP\n" +
			"@_exported import AlgorandProtocol\n"

	// AlgorandIndexer defines its own Transaction model, so it re-exports AlgorandHTTP and
	// aliases only AlgorandProtocol's runtime types (not its consensus models).
	files["Sources/"+apiTarget("indexer")+"/Exports.swift"] =
		"@_exported import AlgorandHTTP\n" +
			"import AlgorandProtocol\n\n" +
			"public typealias Address = AlgorandProtocol.Address\n" +
			"public typealias AlgorandHashable = AlgorandProtocol.AlgorandHashable\n" +
			"public typealias BlockHash = AlgorandProtocol.BlockHash\n" +
			"public typealias ByteLength = AlgorandProtocol.ByteLength\n" +
			"public typealias ByteLength32 = AlgorandProtocol.ByteLength32\n" +
			"public typealias Bytes = AlgorandProtocol.Bytes\n" +
			"public typealias Bytes32 = AlgorandProtocol.Bytes32\n" +
			"public typealias ByteString = AlgorandProtocol.ByteString\n" +
			"public typealias FixedBytes = AlgorandProtocol.FixedBytes\n" +
			"public typealias HashId = AlgorandProtocol.HashId\n" +
			"public typealias OpenEnum = AlgorandProtocol.OpenEnum\n" +
			"public typealias ParseError = AlgorandProtocol.ParseError\n" +
			"public typealias ProtocolError = AlgorandProtocol.ProtocolError\n" +
			"public typealias Sha512_256Digest = AlgorandProtocol.Sha512_256Digest\n" +
			"public typealias SigScheme = AlgorandProtocol.SigScheme\n" +
			"public typealias TransactionId = AlgorandProtocol.TransactionId\n" +
			"public typealias UnknownValue = AlgorandProtocol.UnknownValue\n" +
			"public typealias Wire = AlgorandProtocol.Wire\n" +
			"public typealias WireContext = AlgorandProtocol.WireContext\n" +
			"public typealias WireDefault = AlgorandProtocol.WireDefault\n" +
			"public typealias WireError = AlgorandProtocol.WireError\n" +
			"public typealias WireFormat = AlgorandProtocol.WireFormat\n" +
			"public typealias WireKey = AlgorandProtocol.WireKey\n" +
			"public typealias WireValue = AlgorandProtocol.WireValue\n"

	return files
}
