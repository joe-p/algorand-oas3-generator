// Package rust generates a Cargo workspace of algod and indexer clients and models in Rust. It
// reads the specs as written (spec.AlgodNoLegacy) rather than through the legacy settings that
// the older languages use:
//
//   - Names come from x-go-name where the spec has one, and otherwise from the spec name with
//     Go's initialisms, in snake case, so AssetID and asset-id both become asset_id.
//   - Algod's protocol structures (Block, SignedTransaction, LedgerStateDelta, and the schemas
//     they reference) are generated as full models with Algorand's canonical encoding. The
//     structures fixed by consensus (x-algorand-consensus) and the schemas they reference form
//     their own crate, algorand-protocol, with the runtime that encodes them.
//   - A schema composed with allOf, which describes a Go struct that embeds others, has a field
//     for each referenced schema, encoded in the struct's own map.
//   - The algod and indexer clients and their models are separate crates, algorand-algod and
//     algorand-indexer, which share the HTTP runtime in algorand-http.
//   - Operations that offer msgpack are requested as msgpack, which keeps the bytes that JSON
//     loses (x-algorand-lossy-json).
//
// The generated crates have no dependencies but each other; algorand-http depends on reqwest only
// with its reqwest feature. Their runtime support is copied from the runtime directory.
package rust

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// The generated workspace's crates and their library names. ProtocolCrate holds the protocol
// structures, Block and every schema it references, and the runtime that encodes them.
// HTTPCrate holds the HTTP runtime that the clients share. Each API has a crate of its own, named
// by apiCrate, with its client and models; it depends on both and re-exports them.
const (
	ProtocolCrate = "algorand-protocol"
	ProtocolLib   = "algorand_protocol"
	HTTPCrate     = "algorand-http"
	HTTPLib       = "algorand_http"
)

// apiCrate returns the name of an API's crate, such as algorand-algod for the API algod.
func apiCrate(name string) string { return "algorand-" + name }

// apiNames are the APIs that Generate generates, in dependency order.
var apiNames = []string{"algod", "indexer"}

//go:embed runtime
var runtimeFS embed.FS

// generatedPaths are the directories and files, relative to the workspace, that Generate
// replaces.
func generatedPaths() []string {
	paths := []string{ProtocolCrate + "/src/runtime", ProtocolCrate + "/src/models", HTTPCrate + "/src/runtime"}
	for _, name := range apiNames {
		paths = append(paths, apiCrate(name)+"/src/models", apiCrate(name)+"/src/client.rs")
	}
	return paths
}

// Generate generates the workspace's crates in sdkDir from the algod and indexer specs. It
// replaces the crates' generated directories and files (generatedPaths), and writes the
// manifests and lib.rs files (scaffoldFiles) that sdkDir does not have.
func Generate(sdkDir, algodSpec, indexerSpec string) error {
	// Parse every spec before touching the output directory.
	apis, err := buildAPIs(algodSpec, indexerSpec)
	if err != nil {
		return err
	}
	files, err := generateFiles(apis)
	if err != nil {
		return err
	}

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
	for rel, src := range scaffoldFiles(apis) {
		if _, err := os.Stat(filepath.Join(sdkDir, filepath.FromSlash(rel))); os.IsNotExist(err) {
			if err := write(rel, src); err != nil {
				return err
			}
		}
	}
	return nil
}

// buildAPIs parses the algod and indexer specs.
func buildAPIs(algodSpec, indexerSpec string) ([]*api, error) {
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
	return apis, nil
}

// generateSpecs parses the algod and indexer specs and returns the generated files, keyed by
// their paths relative to the workspace.
func generateSpecs(algodSpec, indexerSpec string) (map[string]string, error) {
	apis, err := buildAPIs(algodSpec, indexerSpec)
	if err != nil {
		return nil, err
	}
	return generateFiles(apis)
}

// generateFiles returns the files that Generate replaces, by slash-separated path relative to the
// workspace. The runtime directory holds each crate's runtime files under the crate's name.
func generateFiles(apis []*api) (map[string]string, error) {
	files := map[string]string{}
	for _, crate := range []string{ProtocolCrate, HTTPCrate} {
		entries, err := runtimeFS.ReadDir("runtime/" + crate)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			data, err := runtimeFS.ReadFile("runtime/" + crate + "/" + e.Name())
			if err != nil {
				return nil, err
			}
			files[crate+"/src/runtime/"+e.Name()] = string(data)
		}
	}
	protocol := map[string]decl{}
	for _, a := range apis {
		for n, d := range a.protocol {
			if _, ok := protocol[n]; ok {
				return nil, fmt.Errorf("two APIs declare %s::%s", ProtocolLib, n)
			}
			protocol[n] = d
		}
	}
	protocolEq := eqTypes(protocol)
	for n, d := range protocol {
		files[ProtocolCrate+"/src/models/"+bareIdent(ident(snake(n)))+".rs"] = modelFile(d, "crate::runtime::*", protocol, protocolEq)
	}
	for _, a := range apis {
		// An API's models refer to its own declarations and to the protocol models.
		all := map[string]decl{}
		for n, d := range protocol {
			all[n] = d
		}
		for n, d := range a.decls {
			all[n] = d
		}
		eq := eqTypes(all)
		dir := apiCrate(a.name) + "/src/"
		files[dir+"client.rs"] = clientFile(a)
		for n, d := range a.decls {
			files[dir+"models/"+bareIdent(ident(snake(n)))+".rs"] = modelFile(d, protocolImport(a), a.decls, eq)
		}
		files[dir+"models/mod.rs"] = modelsModule(a.decls, a.protocol)
	}
	files[ProtocolCrate+"/src/models/mod.rs"] = modelsModule(protocol, nil)
	return files, nil
}

// scaffoldFiles returns the workspace's manifests and the crates' lib.rs files, which Generate
// writes only where the workspace has none, so that they can be edited.
func scaffoldFiles(apis []*api) map[string]string {
	crates := []string{ProtocolCrate, HTTPCrate}
	for _, a := range apis {
		crates = append(crates, apiCrate(a.name))
	}
	files := map[string]string{
		"Cargo.toml": "[workspace]\nresolver = \"2\"\nmembers = [\"" + strings.Join(crates, "\", \"") + "\"]\n",
	}
	manifest := func(crate, description, deps, features string) string {
		s := "[package]\nname = \"" + crate + "\"\nversion = \"0.1.0\"\nedition = \"2021\"\n" +
			"description = \"" + description + "\"\n"
		if features != "" {
			s += "\n[features]\n" + features
		}
		return s + "\n[dependencies]\n" + deps
	}
	dep := func(crate string) string {
		return crate + " = { path = \"../" + crate + "\", version = \"0.1.0\" }\n"
	}

	files[ProtocolCrate+"/Cargo.toml"] = manifest(ProtocolCrate,
		"Algorand's protocol structures in their canonical encoding", "", "")
	files[ProtocolCrate+"/src/lib.rs"] = "//! Algorand's protocol structures, such as blocks and signed transactions, in their\n" +
		"//! canonical encoding, and the runtime that encodes them as JSON and msgpack.\n\n" +
		"mod models;\npub mod runtime;\n\npub use models::*;\npub use runtime::*;\n"

	files[HTTPCrate+"/Cargo.toml"] = manifest(HTTPCrate,
		"The HTTP runtime of the Algorand REST API clients",
		dep(ProtocolCrate)+"reqwest = { version = \"0.13\", optional = true }\n",
		"# Adds ReqwestTransport, an HttpTransport that sends requests with reqwest.\nreqwest = [\"dep:reqwest\"]\n")
	files[HTTPCrate+"/src/lib.rs"] = "//! The HTTP runtime that the Algorand REST API clients share.\n\nmod runtime;\n\npub use runtime::*;\n"

	for _, a := range apis {
		crate := apiCrate(a.name)
		files[crate+"/Cargo.toml"] = manifest(crate,
			"A client for the Algorand "+a.name+" REST API",
			dep(ProtocolCrate)+dep(HTTPCrate),
			"# Adds "+a.client+"::new, which sends requests with reqwest.\nreqwest = [\""+HTTPCrate+"/reqwest\"]\n")
		files[crate+"/src/lib.rs"] = fmt.Sprintf("//! A client for the %s REST API, %s, and its models.\n", a.name, a.client) +
			"//!\n//! The rest of the runtime is in the re-exported " + HTTPLib + " and " + ProtocolLib + " crates.\n\n" +
			"mod client;\nmod models;\n\n" +
			"pub use " + HTTPLib + ";\npub use " + ProtocolLib + ";\n\n" +
			"pub use " + HTTPLib + "::{ApiError, BoxFuture, Error, HttpRequest, HttpResponse, HttpTransport, Method, TransportError};\n" +
			"#[cfg(feature = \"reqwest\")]\npub use " + HTTPLib + "::ReqwestTransport;\n" +
			"pub use " + ProtocolLib + "::runtime::{\n" +
			"    Address, BlockHash, ByteString, Bytes, OpenEnum, ParseError, Sha512_256Digest, TransactionId, UnknownValue,\n" +
			"    Wire, WireError, WireFormat, WireValue,\n};\n\n" +
			"pub use client::*;\npub use models::*;\n"
	}
	return files
}
