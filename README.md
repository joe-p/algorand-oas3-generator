# algorand-oas3-generator

`algorand-oas3-generator` generates the algod and indexer REST client code of
the Algorand SDKs from the OpenAPI specs of go-algorand and indexer. It
replaces the Java/Velocity generator in
[algorand/generator](https://github.com/algorand/generator), and it reads
OpenAPI 3.0 and 3.1 specs directly.

The first argument selects the SDK (`go`, `java`, `typescript`, `python`,
`swift`, or `rust`):

```bash
go run . go -sdk path/to/go-algorand-sdk \
  -algod path/to/go-algorand/daemon/algod/api/algod.oas3.yml \
  -indexer path/to/indexer/api/indexer.oas2.json
```

What each language generates:

| Language | SDK | Output |
| --- | --- | --- |
| `go` | go-algorand-sdk | `client/v2`: models in `common/models`, clients and queries in `algod` and `indexer` |
| `java` | java-algorand-sdk | `src/main/java/com/algorand/algosdk/v2/client`: `model` (including the merged `Enums.java`), `algod`, `indexer`, and `common/AlgodClient.java` and `common/IndexerClient.java` |
| `typescript` | js-algorand-sdk | `src/client/v2/{algod,indexer}/models/types.ts` (the clients are hand-written) |
| `python` | py-algorand-sdk | `algosdk/v2client/models`: one module per model and `__init__.py` (the clients and `simulate_request.py` are hand-written) |
| `swift` | a Swift package | `Sources/AlgorandProtocol` (`Block` and the models it uses), `Sources/AlgorandHTTP`, and `Sources/AlgorandAlgod` and `Sources/AlgorandIndexer`, each with its client and `Models` (see "Swift" below) |
| `rust` | a Cargo workspace | `algorand-protocol` (`Block` and the models it uses), `algorand-http`, and `algorand-algod` and `algorand-indexer`, each with its `client.rs` and `models` (see "Rust" below) |

Both `-algod` and `-indexer` are required. The two APIs share model files (see
"Algod and indexer models" below), so generating from one spec alone would
silently drop the other API's fields from the shared models.

The TypeScript output is formatted with the SDK's own prettier
(`node_modules/.bin/prettier`) when it is installed; otherwise run
`npm run format` in the SDK afterwards.

## Compatibility

The output is meant to match the Java generator's output, so regenerating
never breaks SDK users: compared with the SDKs as last generated, only
documentation text and declaration order change, and fields are added (see
"Algod and indexer models" below). The Java generator's naming
and typing rules are ported as they were, including their quirks. For example, `txId` becomes
`Txid`, and enum fields always get `omitempty`. Names and exceptions that keep
the hand-written parts of the API stable live in each language package, such
as `internal/golang/compat.go`; spec settings shared by all languages live in
`internal/spec/compat.go`.

Inputs:

- **algod** uses `algod.oas3.yml`, the OpenAPI 3.1 source of truth.
- **indexer** uses `indexer.oas2.json`. `indexer.oas3.yml` is produced from it
  by converter.swagger.io, which inlines response references and drops
  `format: byte` on arrays. Generating from that file would change 16 query
  return types to `string` and remove 13 response models. Swagger 2.0 input is
  supported for this reason; switch indexer to OpenAPI 3 once its spec keeps
  that information.

OpenAPI 3 constructs are normalized before parsing (see `normalize` in
`internal/spec/spec.go`):

- Nullable references (`anyOf: [{$ref}, {type: null}]`) and type lists
  (`["integer", "null"]`) become the plain reference or type.
- A reference to a schema with `x-algorand-format` (for example
  `SignedTransaction` or `BlockHeader`) is treated as that hint, which maps to
  an SDK `types` package type.
- A `requestBody` becomes a body parameter named by `x-body-name`.
- For algod, a few settings in `AlgodCompat` reproduce the types of the legacy
  `algod.oas2.json` (they mirror `ALGOD_NAMED_OPAQUE_SCHEMAS`,
  `ALGOD_INLINED_ENUM_SCHEMAS`, and `ALGOD_LEGACY_OVERRIDES` in go-algorand's
  `oas3to2.py`): `LedgerStateDelta` stays a named opaque schema; integer
  formats that the legacy spec left out are dropped, so Java keeps `Long`
  rather than `BigInteger`; references to the named enum schemas, such as
  `TransactionType` and `SigType`, are inlined as the legacy spec declared
  them; and the account information and transaction proof endpoints use the
  shared `format` parameter again, which the spec gives only `json` there.
  Schemas whose references are inlined are removed, as `oas3to2.py` drops the
  definitions that are then unreferenced.

Schema constructs that the generated types cannot represent are errors rather
than being dropped (see `checkSupported` in `internal/spec/parse.go`): `oneOf`,
`anyOf` other than a nullable reference, `not`, `allOf` with anything other
than a single `$ref`, `additionalProperties` with a schema (a map's value type
would be lost), and a property with neither a type nor a `$ref` (such as one
with only `const`). Only schemas the SDK models actually use are checked, so
these constructs may still appear inside `x-algorand-format` or opaque schemas. Swift and Rust, which generate those schemas in full, also accept `allOf` composition (see "Swift" below).

Python has no Java-generator template, so its models follow the
openapi-generator style of the SDK's existing model files. Constructor
parameters that existed before keep their positions (`pySDKCompat` in
`internal/python` records them); every other parameter is keyword-only, so
later spec additions cannot shift positional arguments.

### Algod and indexer models

Go, Java, and Python keep both APIs' models in one directory, so a model that
both specs define (19 of them, such as `Account`, `ApplicationParams`, and
`AssetHolding`) gets one merged definition, with algod as the source of truth
(`spec.ShareModels`):

- The model's description is algod's.
- The model has every property of both specs, so algod-only fields such as
  `ApplicationParams.family-box-access` and indexer-only fields such as
  `Account.deleted` are both present.
- A property in both specs takes algod's description, requiredness, and
  type. In Go, requiredness decides `omitempty`.
- Java is the exception for types (`spec.LastType`): where the specs disagree
  on a property's type, it keeps indexer's, because the SDK's shared models
  were generated from indexer. Algod gives integers such as `Account.amount`
  `format: uint64`, which Java would turn from `Long` into `BigInteger`. Go and
  Python map both forms to the same type.

In Java's `Enums.java`, enum values from both specs are merged, and an enum
that algod documents keeps algod's description.

TypeScript keeps a separate `types.ts` per API, so its models are not merged:
each file follows its own spec.

## Swift

There is no earlier Swift SDK, so the Swift generator (`internal/swift`) is not
bound by the compatibility rules above. It reads the specs as written
(`spec.AlgodNoLegacy` and `spec.IndexerNoLegacy`) and walks the normalized
document itself instead of using `spec.API`:

- **Names** come from `x-go-name` where the spec has one, and otherwise from
  the spec name with Go's initialisms, so `x-go-name: AssetID` and `asset-id`
  both become `assetID`. Algod and indexer models live in separate
  namespaces (`Algod.Account`, `Indexer.Account`) instead of being merged.
- **Protocol structures**: `Block`, `BlockCertificate`, `LedgerStateDelta`,
  `SignedTransaction`, and every schema they reference are generated as full
  models rather than opaque values. They follow Algorand's canonical encoding:
  an absent field holds its zero value, zero values are omitted when encoding,
  and in msgpack addresses are 32 raw bytes.
- **Composition**: a schema composed with `allOf`, which describes a Go struct
  that embeds others, is a struct with a member for each referenced schema,
  encoded in the struct's own map as Go encodes embedded structs. For example,
  `SignedTransactionInBlock` has `signedTransaction` and `applyData` members and
  its own `hasGenesisID` and `hasGenesisHash`. The properties of an inline
  `allOf` part are the struct's own. Two parts that encode the same key are an
  error.
- **Modules**: the structures fixed by consensus, which the spec marks
  `x-algorand-consensus: true` (`Block`, `BlockCertificate`, and
  `SignedTransaction`), and every schema they reference (such as
  `Transaction` and `SignedTransactionInBlock`) are top-level types of their
  own module, `AlgorandProtocol`, so that code working with blocks does not
  need the clients. Their encoding can only gain fields, since nodes must keep
  decoding old blocks. `LedgerStateDelta` is a node's own structure, whose
  encoding can change, so the spec does not mark it and it stays in `Algod`. Each API is a module of its own: `AlgorandAlgod` holds
  `AlgodClient` and the `Algod` models, and `AlgorandIndexer` holds
  `IndexerClient` and the `Indexer` models. Both depend on `AlgorandProtocol`
  and on `AlgorandHTTP`, the HTTP runtime they share, and re-export both, so
  importing one API module is enough to use it. The API modules are not named
  after their clients because Swift resolves a module-qualified name such as
  `AlgodClient.Algod` against a type with the module's name. The types of
  `AlgorandProtocol` share one set of names with `Algod`, so a name cannot mean different
  types in the two modules.
- **Encodings**: models decode from and encode to both JSON and msgpack.
  Operations that offer msgpack are requested as msgpack, which keeps the bytes
  that JSON loses (`x-algorand-lossy-json`). Go strings that may hold raw bytes
  are `ByteString`.
- **Clients**: `AlgodClient` and `IndexerClient` have one `async throws`
  method per operation, over a replaceable `HTTPTransport` (`URLSession` by
  default). Enums accept values they do not list. An integer enum, such as
  `Transaction.onCompletion`, takes its value names from `x-enum-varnames`
  and their documentation from `x-enum-descriptions`.

The generated modules depend only on Foundation. Their runtime is copied from
`internal/swift/runtime`, which has a directory per module: JSON and msgpack
coding, `Address`, `BlockHash`, `SHA512_256Digest`, and `ByteString` go into
`AlgorandProtocol`, and HTTP into `AlgorandHTTP`. The runtime covers only
what the models need to decode and encode exactly. Behaviour that consensus
defines over the models, such as transaction and group IDs, the bytes each
kind of signature is made over, restoring the genesis ID and hash of a block's
transactions, and merging multisig signatures, belongs in the SDK built on
these modules. The Swift tests still check transaction IDs and block hashes
from go-algorand, computed in the tests, because they show that the canonical
encoding is byte-exact. The generator replaces `Runtime` and `Models` under
`Sources/AlgorandProtocol`, `Runtime` under `Sources/AlgorandHTTP`, and the
client file and `Models` under each API module. It writes a `Package.swift`,
with library products for `AlgorandProtocol`, `AlgorandAlgod`, and
`AlgorandIndexer`, if the SDK directory has none. An existing `Package.swift`
is left alone, so one written for an earlier layout needs its targets updated
by hand.

The spec's encoding hints describe what its JSON types cannot:
`x-algorand-format: Address` and `BlockHash`, whose msgpack and JSON forms
differ, `Digest`, a SHA-512/256 digest such as a group ID or genesis hash, which
becomes `SHA512_256Digest` rather than `Data` (named after CryptoKit's digest
types, so as not to clash with CryptoKit's `Digest` protocol, which it conforms
to where CryptoKit exists; on a path or query parameter, such as a transaction
ID, it is base32), and `x-algorand-key-format`, the Go key type of a map, which msgpack
keeps (see go-algorand's `daemon/algod/api/README.md`). A map in a protocol
structure without a key format fails to generate. For the legacy languages,
`AlgodCompat` drops the address hints that the legacy spec did not have, as
go-algorand's `ALGOD_LEGACY_OVERRIDES` does for `algod.oas2.json`; the legacy
generators ignore the `Digest` and `OnCompletion` hints and the
`x-algorand-consensus` marker, and never see `OnCompletion`'s enum, since
`Transaction` is inside a schema they treat as opaque. The indexer spec has no
`Digest` hints, so `IndexerNoLegacy` adds them to its `txid` parameters
(`addedDigestHints`). Its `group-id` parameter stays bytes, since indexer takes
it as base64.

Models are generated only for schemas reachable from operations that are not
tagged `private` or `experimental`. Schemas used only inside an
`x-algorand-format` schema are also left out.

## Rust

The Rust generator (`internal/rust`) follows the Swift generator: the same
document walk (`model.go` is a port of Swift's), the same protocol structures,
canonical encoding, `allOf` composition, and client rules. Only the mapping
to Rust differs:

- **Crates**: a Cargo workspace with `algorand-protocol` (the
  `x-algorand-consensus` structures, the schemas they reference, and the
  encoding runtime), `algorand-http` (the HTTP runtime), and `algorand-algod`
  and `algorand-indexer`, each with its client and models. The crates separate
  the APIs as Swift's namespaces do, so `algorand_algod::Account` and
  `algorand_indexer::Account` are different types. Each API crate re-exports
  `algorand-http` and `algorand-protocol`, so `use algorand_algod::*` is
  enough to call the client. `algorand-indexer` re-exports only the protocol
  runtime (`algorand_protocol::runtime`), not its models: indexer's own
  `Transaction` would otherwise make the glob imports ambiguous.
- **Names** are snake case from the same words as Swift's camel case
  (`x-go-name: AssetID` and `asset-id` both become `asset_id`; `KVMods`
  becomes `kv_mods`). Keywords become raw identifiers (`r#type`). Inline
  objects are top-level types named after their owner, since Rust has no
  nested types (`GenesisAllocationState`). Types keep their spec names, so
  algod's `Box` schema is `algorand_algod::Box`; it shadows std's `Box` under a
  glob import, and the generated code writes `std::boxed::Box` in full. Names
  the generated code relies on, such as `Result`, `String`, `Error`, and the
  runtime's types, are reserved (`reservedNames`), as is `Type`, which is too
  vague for a crate's top level.
- **Fields**: every type implements `Default`, which is the zero value of a
  canonical field, so a model is built with
  `Transaction { amount: 5, ..Default::default() }`. Optional fields are
  `Option<T>`. Byte arrays are `Bytes`, a newtype over `Vec<u8>`, because a
  blanket `Vec<T>` encoding cannot also encode `Vec<u8>` as msgpack bin.
  A struct that contains itself without a `Vec` or map in between cannot be
  laid out in Rust and is an error (`checkRecursion`).
- **Enums** are open newtypes with associated constants:
  `TransactionType(Cow<'static, str>)` with `TransactionType::PAY`, and
  `OnCompletion(u64)` with `OnCompletion::NO_OP`, whose `Display` is the
  value's name from `x-enum-varnames`.
- **Encoding**: the `Wire` trait converts to and from `WireValue`, and
  `decode` and `encode` read and write JSON or msgpack. The JSON and msgpack
  coders are hand-written, as in Swift, because general-purpose crates round
  large integers or cannot keep raw bytes in a msgpack str or sort keys
  canonically.
- **Clients**: one `async fn` per operation returning `Result<T, Error>`.
  Path parameters and other required parameters are arguments. The optional
  ones are fields of a generated `<Operation>Params` struct, the last argument,
  since Rust has no default arguments. Pass `Default::default()` for none. The
  clients send requests through `HttpTransport`, a trait with boxed futures
  that works as a trait object without the `async-trait` crate.
  `with_transport` takes any implementation. With the `reqwest` feature,
  `algorand-http` adds `ReqwestTransport` and the clients add
  `new(base_url, token)`.
- **Docs**: rustdoc compiles indented and fenced code blocks as doctests and
  reads `[x]` as a link, so `docComment` limits indentation, marks fences as
  `text`, and escapes brackets that are not markdown links.

The crates have no dependencies but each other, and `reqwest` behind the
feature. SHA-512/256, base32, and base64 are hand-written in the runtime,
which is copied from `internal/rust/runtime`, one directory per crate. As with
Swift, transaction IDs and other consensus behaviour belong in the SDK built on
these crates. `sha512_256` is public, because the SDK needs it for them.

The generator replaces `src/runtime` and `src/models` in `algorand-protocol`,
`src/runtime` in `algorand-http`, and `src/models` and `src/client.rs` in each
API crate. It writes the workspace `Cargo.toml` and each crate's `Cargo.toml`
and `src/lib.rs` only where they are missing, so they can be edited. One kept
from an earlier layout needs updating by hand.

## Layout

| Package | Purpose |
| --- | --- |
| `.` (`main.go`) | Command line: the language argument and flags |
| `internal/spec` | Loading, Swagger 2.0 mapping, OpenAPI 3 normalization and its compat settings (`spec.go`, `compat.go`); JSON objects that keep key order (`node.go`); spec to models and queries, ported from the Java `OpenApiParser` (`parse.go`); case conversion and comment wrapping matching the Java generator (`strings.go`) |
| `internal/golang` | Go emitter, ported from `go_templates`, and its naming and exception tables |
| `internal/java` | Java emitter, ported from the Java generator's `JavaGenerator` |
| `internal/typescript` | TypeScript emitter and type overrides, ported from `typescript_templates` |
| `internal/python` | Python emitter in the style of the SDK's openapi-generator models |
| `internal/swift` | Swift emitter: the document walk (`model.go`), source output (`emit.go`), naming (`names.go`), and the Swift runtime of each module (`runtime`) |
| `internal/rust` | Rust emitter: the document walk ported from Swift (`model.go`), source output (`emit.go`), naming (`names.go`), the workspace and its scaffold (`rust.go`), and the Rust runtime of each crate (`runtime`) |
| `internal/snapshot` | Helpers for the snapshot tests |

Each language package exports one function, `Generate`. The legacy languages
take the parsed APIs (`Generate(sdkDir string, algod, indexer *spec.API) error`);
Swift and Rust take the spec paths (`Generate(sdkDir, algodSpec, indexerSpec string) error`).

## Tests

The tests need the go-algorand and indexer submodules, and fail without them:

```bash
git submodule update --init sources/go-algorand sources/indexer
```

Each language package's `TestSnapshot` generates code from the algod and
indexer specs in `sources/` (`algod.oas3.yml` and `indexer.oas2.json`) and
compares it with the package's `testdata/snapshot`. The snapshots are this
generator's own reviewed output, not code from the SDKs, so the tests catch
unintended output changes rather than proving SDK compatibility. The
TypeScript snapshot is not run through prettier, and the Swift and Rust
snapshots leave out the runtime files, which are copied verbatim. The Rust
snapshot includes the manifests and `lib.rs` files that Generate writes when
missing. The Python snapshot passes
`black -l 79 --check` with black 23; later versions reformat the docstring in
`__init__.py`. After an intended output change, or after moving a submodule,
run:

```bash
go test ./internal/golang ./internal/java ./internal/python ./internal/typescript ./internal/swift ./internal/rust -run TestSnapshot -update
```

To check SDK compatibility, generate into a clean checkout of each SDK and
review `git diff`: only documentation and ordering changes are expected.

The legacy languages' `TestSpecForms` checks that the two forms of
`internal/spec/testdata/api.oas3.json`, a small spec written for the tests,
generate identical code: the OpenAPI 3.1 spec and its Swagger 2.0 form
(`api.oas2.json`, converted with go-algorand's `oas3to2.py`). The real specs
cannot be compared this way: `algod.oas2.json` is the legacy-compatible spec,
not an input of this generator. Swift and Rust skip the check, because the conversion
drops `x-go-name` and the msgpack media types.

`TestSwiftBuild` generates the Swift package from the specs in `sources/`,
builds it, and runs the Swift tests in `internal/swift/testdata/SwiftTests`. It
needs a Swift toolchain, so it runs only when asked:

```bash
go test ./internal/swift -run TestSwiftBuild -swift
```

`TestRustBuild` generates the Rust workspace from the specs in `sources/`,
adds a crate with the tests in `internal/rust/testdata/tests`, and runs
`cargo test` with warnings as errors. It then checks the crates with the
`reqwest` feature, which needs reqwest from the network or the cargo cache.
It needs a Rust toolchain, so it runs only when asked:

```bash
go test ./internal/rust -run TestRustBuild -rust
```
