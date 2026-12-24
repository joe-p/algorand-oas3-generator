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
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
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
	// The scaffold is formatted with the generated files, since rustfmt reads the modules that
	// lib.rs declares.
	scaffold := scaffoldFiles(apis)
	all := map[string]string{}
	for _, set := range []map[string]string{files, scaffold} {
		for rel, src := range set {
			all[rel] = src
		}
	}
	if err := formatRust(all); errors.Is(err, errNoRustfmt) {
		fmt.Fprintf(os.Stderr, "rustfmt was not found; run cargo fmt in %s\n", sdkDir)
	} else if err != nil {
		return err
	}
	for _, set := range []map[string]string{files, scaffold} {
		for rel := range set {
			set[rel] = all[rel]
		}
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
	return model.BuildAPIs(algodSpec, indexerSpec, rustConfig())
}

// generateFiles returns the files that Generate replaces, by slash-separated path relative to the
// workspace. The runtime directory holds each crate's runtime files under the crate's name.
func generateFiles(apis []*model.API) (map[string]string, error) {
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
	protocol := map[string]model.Decl{}
	for _, a := range apis {
		for n, d := range a.Protocol {
			if _, ok := protocol[n]; ok {
				return nil, fmt.Errorf("two APIs declare %s::%s", ProtocolLib, n)
			}
			protocol[n] = d
		}
	}
	protocolPublic, protocolPrivate, err := runtimeNames(ProtocolCrate)
	if err != nil {
		return nil, err
	}
	httpRuntime, _, err := runtimeNames(HTTPCrate)
	if err != nil {
		return nil, err
	}
	protocolSources := func(path string) []importSource {
		return []importSource{{path, protocolPublic}, {path + "::__private", protocolPrivate}}
	}
	protocolEq := eqTypes(protocol)
	for n, d := range protocol {
		files[ProtocolCrate+"/src/models/"+bareIdent(ident(snake(n)))+".rs"] =
			modelFile(d, declNames(protocol), protocolSources("crate::runtime"), protocolEq, protocolImpls[d.DeclName()])
	}
	for _, a := range apis {
		all := map[string]model.Decl{}
		for n, d := range protocol {
			all[n] = d
		}
		for n, d := range a.Decls {
			all[n] = d
		}
		eq := eqTypes(all)
		dir := apiCrate(a.Name) + "/src/"
		models := declNames(a.Decls, a.Protocol)
		runtime := protocolSources(ProtocolLib)
		files[dir+"client.rs"] = clientFile(a, models, importSource{HTTPLib, httpRuntime}, runtime)
		for n, d := range a.Decls {
			files[dir+"models/"+bareIdent(ident(snake(n)))+".rs"] = modelFile(d, models, runtime, eq, apiImpls[a.Name][d.DeclName()])
		}
		files[dir+"models/mod.rs"] = modelsModule(a.Decls, a.Protocol)
	}
	files[ProtocolCrate+"/src/models/mod.rs"] = modelsModule(protocol, nil)
	return files, nil
}

// errNoRustfmt is the error of formatRust when rustfmt is not installed.
var errNoRustfmt = errors.New("rustfmt not found")

// formatRust formats the Rust files of files, by slash-separated path, in place with rustfmt and
// its default settings, which cargo fmt applies to the generated workspace too. It fails with
// errNoRustfmt if rustfmt is not installed.
func formatRust(files map[string]string) error {
	rustfmt, err := exec.LookPath("rustfmt")
	if err != nil {
		return errNoRustfmt
	}
	dir, err := os.MkdirTemp("", "algorand-rustfmt-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "rustfmt.toml"), nil, 0o644); err != nil {
		return err
	}
	var paths []string
	for rel, src := range files {
		if !strings.HasSuffix(rel, ".rs") {
			continue
		}
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	cmd := exec.Command(rustfmt, append([]string{"--edition", "2021"}, paths...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rustfmt: %w\n%s", err, out)
	}
	for rel := range files {
		if !strings.HasSuffix(rel, ".rs") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		files[rel] = string(data)
	}
	return nil
}

// runtimeItemRE matches the declaration of a public top-level item of a runtime file.
var runtimeItemRE = regexp.MustCompile(`(?m)^pub (?:struct|enum|trait|type|const|(?:async )?fn) ([A-Za-z_][A-Za-z0-9_]*)`)

const privateRuntimeFile = "codegen.rs"

func runtimeNames(crate string) (public, private map[string]bool, err error) {
	entries, err := runtimeFS.ReadDir("runtime/" + crate)
	if err != nil {
		return nil, nil, err
	}
	public, private = map[string]bool{}, map[string]bool{}
	for _, e := range entries {
		data, err := runtimeFS.ReadFile("runtime/" + crate + "/" + e.Name())
		if err != nil {
			return nil, nil, err
		}
		names := public
		if e.Name() == privateRuntimeFile {
			names = private
		}
		for _, m := range runtimeItemRE.FindAllStringSubmatch(string(data), -1) {
			names[m[1]] = true
		}
	}
	return public, private, nil
}

const noStd = "#![no_std]\n\nextern crate alloc;\n\n"

func scaffoldFiles(apis []*model.API) map[string]string {
	crates := []string{ProtocolCrate, HTTPCrate}
	for _, a := range apis {
		crates = append(crates, apiCrate(a.Name))
	}
	files := map[string]string{
		"Cargo.toml": "[workspace]\nresolver = \"2\"\nmembers = [\"" + strings.Join(crates, "\", \"") + "\"]\n",
	}
	manifest := func(crate, description, deps, features string) string {
		s := "[package]\nname = \"" + crate + "\"\nversion = \"0.1.0\"\nedition = \"2021\"\n" +
			"rust-version = \"1.82\"\n" +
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
		"Algorand's protocol structures in their canonical encoding",
		"data-encoding = { version = \"2.9\", default-features = false, features = [\"alloc\"] }\n"+
			"sha2 = { version = \"0.10\", default-features = false }\n", "")
	files[ProtocolCrate+"/src/lib.rs"] = "//! Algorand's protocol structures, such as blocks and signed transactions, in their\n" +
		"//! canonical encoding, and the runtime that encodes them as JSON and msgpack.\n\n" +
		noStd + "mod models;\nmod runtime;\n\npub use models::*;\npub use runtime::*;\n"

	files[HTTPCrate+"/Cargo.toml"] = manifest(HTTPCrate,
		"The HTTP runtime of the Algorand REST API clients",
		dep(ProtocolCrate)+"reqwest = { version = \"0.13\", optional = true }\n",
		"# Adds ReqwestTransport, an HttpTransport that sends requests with reqwest.\nreqwest = [\"dep:reqwest\"]\n")
	files[HTTPCrate+"/src/lib.rs"] = "//! The HTTP runtime that the Algorand REST API clients share.\n\n" + noStd + "mod runtime;\n\npub use runtime::*;\n"

	for _, a := range apis {
		crate := apiCrate(a.Name)
		files[crate+"/Cargo.toml"] = manifest(crate,
			"A client for the Algorand "+a.Name+" REST API",
			dep(ProtocolCrate)+dep(HTTPCrate),
			"# Adds "+a.Client+"::new, which sends requests with reqwest.\nreqwest = [\""+HTTPCrate+"/reqwest\"]\n")
		files[crate+"/src/lib.rs"] = fmt.Sprintf("//! A client for the %s REST API, %s, and its models.\n", a.Name, a.Client) +
			"//!\n//! The rest of the runtime is in the re-exported " + HTTPLib + " and " + ProtocolLib + " crates.\n\n" +
			noStd + "mod client;\nmod models;\n\n" +
			"pub use " + HTTPLib + ";\npub use " + ProtocolLib + ";\n\n" +
			"pub use " + HTTPLib + "::{ApiError, BoxFuture, Error, HttpRequest, HttpResponse, HttpTransport, Method, TransportError};\n" +
			"#[cfg(feature = \"reqwest\")]\npub use " + HTTPLib + "::ReqwestTransport;\n" +
			"pub use " + ProtocolLib + "::{\n" +
			"    app_address, canonical_address_salt, canonical_bytes, hash_bytes, hash_sha256, hash_sha512,\n" +
			"    inner_transaction_id, is_edwards25519_point, logic_signature_address, message_signing_bytes,\n" +
			"    multisig_address, multisig_program_signing_bytes, payset_commit_flat, payset_commit_genesis,\n" +
			"    program_signing_bytes,\n" +
			"    salted_address, salted_key_program_signing_bytes, special_address,\n" +
			"    state_proof_sender, teal_sign_data, tx_group_id,\n" +
			"    Address, BlockHash, ByteString, Bytes, HashId, Hashable, OpenEnum, ParseError, ProtocolError,\n" +
			"    Sha512_256Digest, SigScheme, TransactionId, UnknownValue, Wire, WireError, WireFormat,\n" +
			"    WireValue, MAX_TX_GROUP_SIZE, MULTISIG_ADDR_PREFIX,\n};\n\n" +
			"pub use client::*;\npub use models::*;\n"
	}
	return files
}
