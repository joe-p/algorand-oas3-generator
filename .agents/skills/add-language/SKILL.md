---
name: add-language
description: Add a new target language (SDK) to algorand-oas3-generator, modeled on the Rust generator (no legacy compatibility), or audit a Rust-style generator for missing behavior. Use when the user wants to generate algod/indexer clients or models for a new language, port the Rust generator to another language, or asks what a language generator must handle beyond the OpenAPI spec. Not for the existing legacy SDK generators (Go, Java, TypeScript, Python).
---

# Adding a language to algorand-oas3-generator

A language generator turns the algod and indexer OpenAPI specs into an SDK's models and clients.
Most of the hard parts are **not in the spec**: they come from how go-algorand encodes its
structures. `internal/rust` is the reference implementation for a new language; read it before
writing anything. `reference.md` (next to this file) lists every rule with the code that
implements it.

## Step 1: Start from Rust, not the legacy languages

Every new language follows Rust. The legacy generators (`internal/golang`, `java`, `typescript`,
`python`) exist only to keep the current SDKs compatible with the old Java/Velocity generator's
output; do not copy them or use their spec path. Concretely:

- Load with `spec.LoadDocument(path, spec.AlgodNoLegacy)` / `spec.IndexerNoLegacy` and walk the
  normalized document yourself. Never use `spec.Load`, `spec.API`, `spec.AlgodCompat`,
  `spec.IndexerCompat`, `spec.ShareModels`, or a `compat.go` of renames and exceptions.
- Signature: `Generate(sdkDir, algodSpec, indexerSpec string) error`, registered directly in
  `main.go`'s `languages` map (not through `legacy(...)`).

## Step 2: Read before designing

1. `README.md`, sections "Rust" and "Tests".
2. `internal/rust/model.go`: the document walk. This is where nearly every non-obvious rule lives.
3. `internal/rust/emit.go`: how the walk's output becomes source.
4. `internal/rust/rust.go`: output paths, embedded runtime, and the scaffold written only if missing.
5. `internal/rust/runtime/`: what the generated code needs at runtime, including
   `algorand-protocol/protocol.rs` (domain-separated hashing, derived addresses, signing preimages,
   transaction/group IDs, payset commitments, Ed25519 curve-point check).
6. `internal/rust/protocol_impls.go`: protocol methods attached to generated protocol models and
   algod's `Genesis`.
7. `internal/rust/testdata/tests/algorand_client.rs`: the behavior the output must have,
   including byte-exact canonical encoding and protocol helper test vectors from go-algorand.
8. `internal/spec/spec.go` (`normalize`) and `internal/spec/compat.go`: what the document looks like
   after loading.

## Step 3: Plan the language mapping

Before writing code, write down (and confirm with the user) the target's choice for each item.
Each one is a decision Rust had to make:

| Concern | Rust's answer |
| --- | --- |
| Package/module layout | Cargo workspace: `algorand-protocol` (consensus structures + encoding and protocol runtime), `algorand-http`, `algorand-algod`, `algorand-indexer` |
| How algod and indexer models are kept apart | Separate crates (`algorand_algod::Account`, `algorand_indexer::Account`); protocol types live in `algorand-protocol` |
| Re-exports that keep imports unambiguous | API crates re-export http + protocol runtime (including protocol helpers); indexer omits protocol models (its own `Transaction` would clash) |
| JSON parser that keeps uint64/int64 exact | Hand-written reader (general-purpose crates round large integers) |
| Msgpack with `bin` vs `str`, non-string keys, canonical key order | Hand-written reader/writer |
| Byte array vs generic array encoding | `Bytes` newtype over `Vec<u8>` (a blanket `Vec<T>` impl cannot encode bin) |
| Byte string that may be invalid UTF-8 | `ByteString` |
| Address, BlockHash, SHA-512/256 digest types | `Address`, `BlockHash`, `Sha512_256Digest` (with `TransactionId` alias) |
| Protocol runtime and model helpers | Port `runtime/algorand-protocol/protocol.rs` (`HashId`, `SigScheme`, `Hashable`, derived addresses + Ed25519 point check, signing preimages, tx/group IDs, payset commitments) and `protocol_impls.go` model methods (`Transaction`, `SignedTransaction`, `BlockHeader`, `Block`, `SignedTransactionInBlock`, `MultisigSignature`, `SaltedKeySignature`, `LogicSignature`, algod `Genesis`); no signature verification, fee/MBR, or merkle trees |
| Open enums (accept unknown values) | Rust enums with an `Unknown` variant (`TransactionType::Payment`, `OnCompletion::Unknown(9)`) |
| Optional vs zero-default fields | `Option<T>` vs `T` with `Default` |
| Optional operation parameters | Generated `<Operation>Params` struct as last argument (no default arguments) |
| Async HTTP with a replaceable transport | `HttpTransport` trait with boxed futures; `reqwest` behind a feature |
| Self-referential types | Error unless a `Vec`/map breaks the cycle (`checkRecursion`) |
| Doc comment pitfalls | rustdoc doctests and `[x]` links (`docComment`) |
| Third-party dependencies | `sha2` (SHA-512/256, SHA-512, SHA-256) and `data-encoding` (no `std` features), and optional `reqwest` |
| Platform support | `#![no_std]` + `alloc` in every crate; `TestRustBuild` builds for `thumbv7em-none-eabihf` |
| Identifier escaping and reserved words | Raw identifiers (`r#type`), trailing `_` for `self`/`super`/...; `rustKeywords`, `reservedNames` |
| Output paths the generator owns | `generatedPaths()`; manifests and `lib.rs` written only if missing (`scaffoldFiles`) |

Prefer no runtime dependencies on msgpack/JSON libraries unless they can do everything in
`reference.md` section "Encoding": most cannot keep raw bytes in `str`, sort keys canonically,
or round-trip uint64 through JSON.

## Step 4: Implement

Create `internal/<lang>/` with, by analogy to Rust:

- `<lang>.go`: `Generate`, `generateSpecs` (parse **both** specs before touching the output
  directory), `generatedPaths`, embedded `runtime/`, package manifest scaffold.
- `model.go`: the walk. Start by porting `internal/rust/model.go` nearly as is; it is mostly
  language-neutral (`builder`, `site`, `resolve`, `structDecl`, `operation`, `result`). Replace
  only the type names it returns (`"u64"`, `"ByteString"`, `"Vec<"`, `"BTreeMap<"`...), the
  reserved names, and Rust-only checks such as `checkRecursion` if the target does not need them.
  Consider factoring the neutral part into a shared package once a second language uses it; ask
  the user before refactoring Rust.
- `names.go`: casing with Go's initialisms, keyword escaping, enum case names, `typeRenames`, and `memberRenames`.
- `emit.go`: source text.
- `protocol_impls.go`: protocol methods attached to generated models (`Transaction`,
  `SignedTransaction`, `BlockHeader`, `Block`, `SignedTransactionInBlock`, `MultisigSignature`,
  `SaltedKeySignature`, `LogicSignature`, and algod's `Genesis`), porting the exact logic of
  `internal/rust/protocol_impls.go`.
- `runtime/`: hand-written support code, copied verbatim into the output. The protocol runtime
  must port all logic in `internal/rust/runtime/algorand-protocol/protocol.rs` (in addition to
  wire/JSON/msgpack/bytes and HTTP support) — see `reference.md` section "Protocol runtime and
  model helpers".

Register the language in `main.go` (`languages` map, directly, not wrapped in `legacy`) and the
usage comment.

Go through **every item in `reference.md`'s checklist**. Each one has broken real output before.

## Step 5: Tests

Mirror `internal/rust/rust_test.go`:

- `TestNames`: casing and enum case names (copy Rust's cases; `txid` → `txid`, `IDs` → `ids`,
  `KVMods` → `kv_mods`, `AppID` → `app_id`), plus keyword escaping.
- `TestDocComment` if the target's doc tool interprets comment text.
- `TestSnapshot`: `snapshot.SourceSpecs(t)` + `snapshot.Check` over everything `Generate` writes
  into an empty directory (runtime and scaffold included), so the snapshot is a package that builds
  as is. Create it with `go test ./internal/<lang> -run TestSnapshot -update`, **review it**, and
  build it in place. If the build leaves output in the snapshot, add its names to `buildOutput` in
  `internal/snapshot/snapshot.go` and to `.gitignore`.
- `TestGenerateKeepsScaffold`: existing manifests survive regeneration.
- `TestAllOf`: which compositions are accepted and rejected, and the repeated-key error.
- `TestReservedNames` (and `TestRecursion` where relevant).
- `Test<Lang>Build`, behind a flag (like `-rust`): generate into a temp dir, build, and run tests
  written in the target language under `testdata/`. Port the Rust tests, especially:
  - large integers survive JSON; canonical msgpack key order; zero fields omitted; absent fields
    decode as zero;
  - embedded (`allOf`) structs encode flattened;
  - invalid-UTF-8 strings and map keys round-trip in msgpack;
  - the go-algorand transaction ID / block hash vectors in `canonical_vectors` (they prove the
    encoding is byte-exact);
  - the protocol runtime and model helper vectors in `mod protocol`: all 48 `HashId` prefixes,
    signing preimages (`message`, `program`, `multisig_program`, `salted_key_program`,
    `teal_sign_data`), derived addresses (`app_address`, `state_proof_sender`,
    `logic_signature_address`, `multisig_address` and error cases, `salted_address`,
    `canonical_address_salt`, and `is_edwards25519_point` including non-canonical field encodings
    and zero-x sign bits), `Transaction` (`id`, `id_without_group`, `inner_id`, `group_id`,
    `assign_group`, `check_group`), `SignedTransaction` (`authorizer`, `merge_multisig`),
    `Block`/`BlockHeader` (`hash`, `hash_512`, `payset_commit_flat`, `payset_commit_genesis`,
    `decode_signed_transaction` / `encode_signed_transaction`), `SignedTransactionInBlock.hash`,
    `MultisigSignature`/`SaltedKeySignature`/`LogicSignature` helpers, and `Genesis.hash`;
  - client requests through a stub transport: `format=msgpack` added only where the response
    offers msgpack, account information stays JSON, digests base32 in paths, query encoding.
- Skip `TestSpecForms`; the Swagger 2.0 conversion drops `x-go-name` and msgpack media types.

Run `go vet ./... && go test ./...` and the build test, if the toolchain is available. If it is not,
say so instead of claiming the output builds.

## Step 6: Document

Update `README.md`: the language table, a section like "Rust" for the language's layout and
choices, the "Layout" table, and the test commands. Keep the README's style: explain why, name the
spec extensions involved.
