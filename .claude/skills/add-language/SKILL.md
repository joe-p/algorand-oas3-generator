---
name: add-language
description: Add a new target language (SDK) to algorand-oas3-generator, modeled on the Swift generator (no legacy compatibility), or audit a Swift-style generator for missing behavior. Use when the user wants to generate algod/indexer clients or models for a new language, port the Swift generator to another language, or asks what a language generator must handle beyond the OpenAPI spec. Not for the existing legacy SDK generators (Go, Java, TypeScript, Python).
---

# Adding a language to algorand-oas3-generator

A language generator turns the algod and indexer OpenAPI specs into an SDK's models and clients.
Most of the hard parts are **not in the spec**: they come from how go-algorand encodes its
structures. `internal/swift` is the reference implementation for a new language; read it before
writing anything. `reference.md` (next to this file) lists every rule with the code that
implements it.

## Step 1: Start from Swift, not the legacy languages

Every new language follows Swift. The legacy generators (`internal/golang`, `java`, `typescript`,
`python`) exist only to keep the current SDKs compatible with the old Java/Velocity generator's
output; do not copy them or use their spec path. Concretely:

- Load with `spec.LoadDocument(path, spec.AlgodNoLegacy)` / `spec.IndexerNoLegacy` and walk the
  normalized document yourself. Never use `spec.Load`, `spec.API`, `spec.AlgodCompat`,
  `spec.IndexerCompat`, `spec.ShareModels`, or a `compat.go` of renames and exceptions.
- Signature: `Generate(sdkDir, algodSpec, indexerSpec string) error`, registered directly in
  `main.go`'s `languages` map (not through `legacy(...)`).

## Step 2: Read before designing

1. `README.md`, sections "Swift" and "Tests".
2. `internal/swift/model.go`: the document walk. This is where nearly every non-obvious rule lives.
3. `internal/swift/emit.go`: how the walk's output becomes source.
4. `internal/swift/runtime/`: what the generated code needs at runtime.
5. `internal/swift/testdata/SwiftTests/AlgorandClientTests.swift`: the behavior the output must
   have, including byte-exact test vectors from go-algorand.
6. `internal/spec/spec.go` (`normalize`) and `internal/spec/compat.go`: what the document looks like
   after loading.

## Step 3: Plan the language mapping

Before writing code, write down (and confirm with the user) the target's choice for each item.
Each one is a decision Swift had to make:

| Concern | Swift's answer |
| --- | --- |
| Package/module layout | `AlgorandProtocol` (consensus structures + encoding runtime), `AlgorandHTTP`, `AlgorandAlgod`, `AlgorandIndexer` |
| How algod and indexer models are kept apart | Namespaces `Algod.X` / `Indexer.X`; protocol types are top-level |
| JSON parser that keeps uint64/int64 exact | Hand-written reader (Foundation rounds through Double) |
| Msgpack with `bin` vs `str`, non-string keys, canonical key order | Hand-written reader/writer |
| Byte string that may be invalid UTF-8 | `ByteString` |
| Address, BlockHash, SHA-512/256 digest types | `Address`, `BlockHash`, `SHA512_256Digest` |
| Open enums (accept unknown values) | Structs wrapping `rawValue` with static constants |
| Optional vs zero-default fields | `T?` vs `T = zero` |
| Async HTTP with a replaceable transport | `HTTPTransport` protocol, `URLSession` default |
| Third-party dependencies | None: runtime depends only on Foundation |
| Identifier escaping and reserved words | Backticks; `swiftKeywords`, `reservedNames` |
| Output paths the generator owns | `generatedPaths()`; manifest written only if missing |

Prefer no runtime dependencies on msgpack/JSON libraries unless they can do everything in
`reference.md` section "Encoding": most cannot keep raw bytes in `str`, sort keys canonically,
or round-trip uint64 through JSON.

## Step 4: Implement

Create `internal/<lang>/` with, by analogy to Swift:

- `<lang>.go`: `Generate`, `generateSpecs` (parse **both** specs before touching the output
  directory), `generatedPaths`, embedded `runtime/`, package manifest.
- `model.go`: the walk. Start by porting `internal/swift/model.go` nearly as is; it is mostly
  language-neutral (`builder`, `site`, `resolve`, `structDecl`, `operation`, `result`). Replace
  only the type names it returns (`"UInt64"`, `"ByteString"`, `".zero"`...) and the reserved names.
  Consider factoring the neutral part into a shared package if a second Swift-style language
  appears; ask the user before refactoring Swift.
- `names.go`: camel casing with Go's initialisms, keyword escaping, enum case names.
- `emit.go`: source text.
- `runtime/`: hand-written support code, copied verbatim into the output.

Register the language in `main.go` (`languages` map, directly, not wrapped in `legacy`) and the
usage comment.

Go through **every item in `reference.md`'s checklist**. Each one has broken real output before.

## Step 5: Tests

Mirror `internal/swift/swift_test.go`:

- `TestNames`: casing and enum case names (copy Swift's cases; `txid` → `txid`, `IDs` → `ids`, `KVMods` → `kvMods`).
- `TestSnapshot`: `snapshot.SourceSpecs(t)` + `snapshot.Check`, excluding runtime files. Create the
  snapshot with `go test ./internal/<lang> -run TestSnapshot -update` and **review it**.
- `TestAllOf`: which compositions are accepted and rejected, and the repeated-key error.
- `Test<Lang>Build`, behind a flag (like `-swift`): generate into a temp dir, build, and run tests
  written in the target language under `testdata/`. Port the Swift tests, especially:
  - large integers survive JSON; canonical msgpack key order; zero fields omitted;
  - embedded (`allOf`) structs encode flattened;
  - invalid-UTF-8 strings and map keys round-trip in msgpack;
  - the go-algorand transaction ID / block hash vectors in `CanonicalVectorTests` (they prove the
    encoding is byte-exact);
  - client requests through a stub transport: `format=msgpack` added only where the response
    offers msgpack, account information stays JSON, digests base32 in paths, query encoding.
- Skip `TestSpecForms`; the Swagger 2.0 conversion drops `x-go-name` and msgpack media types.

Run `go vet ./... && go test ./...` and the build test, if the toolchain is available. If it is not,
say so instead of claiming the output builds.

## Step 6: Document

Update `README.md`: the language table, a section like "Swift" for the language's layout and
choices, the "Layout" table, and the test commands. Keep the README's style: explain why, name the
spec extensions involved.
