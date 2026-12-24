# algorand-oas3-generator

`algorand-oas3-generator` generates the algod and indexer REST client code of
the Algorand SDKs from the OpenAPI specs of go-algorand and indexer. It
replaces the Java/Velocity generator in
[algorand/generator](https://github.com/algorand/generator), and it reads
OpenAPI 3.0 and 3.1 specs directly.

The first argument selects the SDK (`go`, `java`, `typescript`, `python`,
`rust`, or `swift`):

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
| `rust` | a Cargo workspace | `algorand-protocol` (`Block` and the models it uses), `algorand-http`, and `algorand-algod` and `algorand-indexer`, each with its `client.rs` and `models` (see "Rust" below) |
| `swift` | a SwiftPM package | `AlgorandProtocol` (consensus models, encoding, and protocol helpers), `AlgorandHTTP`, `AlgorandAlgod`, and `AlgorandIndexer` (see "Swift" below) |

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
- A `requestBody` becomes a body parameter named by `x-body-name` or
  `x-codegen-request-body-name`.
- For algod, a few settings in `AlgodCompat` reproduce the types of the legacy
  `algod.oas2.json` (they mirror `algodOAS2Options` in go-algorand's
  `daemon/algod/api/specgen/oas2.go`): `LedgerStateDelta` stays a named opaque schema; integer
  formats that the legacy spec left out are dropped, so Java keeps `Long`
  rather than `BigInteger`; references to the named enum schemas, such as
  `TransactionType` and `SigType`, are inlined as the legacy spec declared
  them; and the account information and transaction proof endpoints use the
  shared `format` parameter again, which the spec gives only `json` there.
  Schemas whose references are inlined are removed, as `specgen` drops the
  definitions that are then unreferenced.

Schema constructs that the generated types cannot represent are errors rather
than being dropped (see `checkSupported` in `internal/spec/parse.go`): `oneOf`,
`anyOf` other than a nullable reference, `not`, `allOf` with anything other
than a single `$ref`, `additionalProperties` with a schema (a map's value type
would be lost), and a property with neither a type nor a `$ref` (such as one
with only `const`). Only schemas the SDK models actually use are checked, so
these constructs may still appear inside `x-algorand-format` or opaque schemas. Rust, which generates those schemas in full, also accepts `allOf` composition (see "Rust" below).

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

## Rust

There is no earlier Rust SDK, so the Rust generator (`internal/rust`) is not
bound by the compatibility rules above. It reads the specs as written
(`spec.AlgodNoLegacy` and `spec.IndexerNoLegacy`) and walks the normalized
document itself (`model.go`) instead of using `spec.API`:

- **Names** come from `x-go-name` where the spec has one, and otherwise from
  the spec name with Go's initialisms, in snake case, so `x-go-name: AssetID`
  and `asset-id` both become `asset_id`, and `KVMods` becomes `kv_mods`.
  Keywords become raw identifiers (`r#type`). Inline objects are top-level
  types named after their owner, since Rust has no nested types
  (`GenesisAllocationState`). Types keep their spec names, except algod's
  `Box` schema, which is `AppBox` so that it does not shadow std's `Box`
  (`typeRenames`). Names the generated code relies on, such as `Result`,
  `String`, `Error`, and the runtime's types, are reserved (`reservedNames`),
  as is `Type`, which is too vague for a crate's top level. Operations drop a
  leading `get`, as Rust methods do: `getBlock` is `AlgodClient::block`, with
  `BlockParams`.
- **Protocol structures**: `Block`, `BlockCertificate`, `LedgerStateDelta`,
  `SignedTransaction`, and every schema they reference are generated as full
  models rather than opaque values. They follow Algorand's canonical encoding:
  an absent field holds its zero value, zero values are omitted when encoding,
  and in msgpack addresses are 32 raw bytes.
- **Composition**: a schema composed with `allOf`, which describes a Go struct
  that embeds others, is a struct with a field for each referenced schema,
  encoded in the struct's own map as Go encodes embedded structs. For example,
  `SignedTransactionInBlock` has `signed_transaction` and `apply_data` fields
  and its own `has_genesis_id` and `has_genesis_hash`. The properties of an
  inline `allOf` part are the struct's own. Two parts that encode the same key
  are an error.
- **Crates**: a Cargo workspace. The structures fixed by consensus, which the
  spec marks `x-algorand-consensus: true` (`Block`, `BlockCertificate`, and
  `SignedTransaction`), and every schema they reference (such as
  `Transaction` and `SignedTransactionInBlock`) are in `algorand-protocol`,
  with the encoding runtime, so that code working with blocks does not need
  the clients. Their encoding can only gain fields, since nodes must keep
  decoding old blocks. `LedgerStateDelta` is a node's own structure, whose
  encoding can change, so the spec does not mark it and it stays in
  `algorand-algod`. `algorand-http` holds the HTTP runtime, and
  `algorand-algod` and `algorand-indexer` each hold a client and models. The
  API crates keep their models apart instead of merging them, so
  `algorand_algod::Account` and `algorand_indexer::Account` are different
  types. The types of `algorand-protocol` share one set of names with
  `algorand-algod`, so a name cannot mean different types in the two crates.
  Each API crate re-exports `algorand-http` and `algorand-protocol`, so
  `use algorand_algod::*` is enough to call the client. `algorand-indexer`
  re-exports only the protocol runtime's types (such as `Address` and
  `WireValue`), not the protocol models: indexer's own `Transaction` would
  otherwise make that glob import ambiguous. `algorand-protocol` has one path
  for each public item, its root: its `runtime` module is private. The
  generated files themselves import each item they use by name (`useDecls`),
  with no glob imports.
- **Fields**: every type implements `Default`, which is the zero value of a
  canonical field, so a model is built with
  `PaymentTxnFields { amount: 5, ..Default::default() }`. Optional fields are
  `Option<T>`. A protocol structure's field is optional when the spec marks it
  `x-algorand-zero-is-none`, because its zero value means that it is unset,
  such as `rekey_to`, `close_remainder_to`, an asset's `manager`, or `group`:
  the zero value decodes as `None`, and `Some` holding it encodes as `None`
  does, since the canonical encoding cannot tell them apart. Byte arrays are
  `Bytes`, a newtype over `Vec<u8>`, because a blanket `Vec<T>` encoding cannot
  also encode `Vec<u8>` as msgpack bin; one with `x-algorand-byte-length`,
  such as `lease`, is a fixed-size `[u8; N]`.
  A struct that contains itself without a `Vec` or map in between cannot be
  laid out in Rust and is an error (`checkRecursion`).
- **Encodings**: models decode from and encode to both JSON and msgpack. The
  `Wire` trait converts to and from `WireValue`, and `decode` and `encode` read
  and write JSON or msgpack. Operations that offer msgpack are requested as
  msgpack, which keeps the bytes that JSON loses (`x-algorand-lossy-json`). Go
  strings that may hold raw bytes are `ByteString`. The JSON and msgpack
  coders are hand-written, because general-purpose crates round large
  integers or cannot keep raw bytes in a msgpack str or sort keys
  canonically.
- **Enums** accept values they do not list. They are Rust enums with a variant
  per value and `Unknown` holding any other, so that they can be matched:
  `TransactionType::Payment` or `TransactionType::Unknown(_)`, and
  `OnCompletion::NoOp` or `OnCompletion::Unknown(_)`, where `Unknown` holds an
  `UnknownValue`, which never holds a listed value. `From` and `str::parse`
  give a value's variant (`TransactionType::from("pay")` is `Payment`), and
  `as_str` or `value` the encoded value, by which values are ordered. Enums
  are `#[non_exhaustive]`, so that a value added to the spec is not a breaking
  change. Variants are named after the enum's
  `x-enum-varnames` (required for an integer enum, whose `Display` uses them),
  else after the values (`ResourceRefType::Address` for `"d"`, `TxType::Pay`
  for `"pay"`), and documented by `x-enum-descriptions`. The zero value, an
  enum's `Default`, is the variant for `""` or 0, else `Unknown` holding it.
- **Exclusive properties**: properties of which a valid protocol structure
  sets at most one, which the spec marks with `x-algorand-exclusive`, are one
  `Option` holding an enum with a case per property. `SignedTransaction` has
  `signature: Option<Signature>`, with `Signature::Sig`, `Msig`, `Lsig`, and
  `SaltedKeySig`, in place of its `sig`, `msig`, `lsig`, and `pqsig` fields. The
  cases come from the string enum that `kinds` references, `SigType`, whose
  values are the properties' keys and whose `x-enum-descriptions` document the
  cases, and `Signature::sig_type` returns the case's `SigType`. A property
  holding its zero value counts as absent, and decoding a structure with more
  than one of them is an error, since a node rejects it. `LogicSignature` has
  `delegation: Option<Delegation>` (`Sig`, `Msig`, `Lmsig`, `SaltedKeySig`; `None` for
  a contract account), and `ResourceRef` has `resource: Option<Resource>`
  (`Address`, `Asset`, `App`, `Holding`, `Locals`, `Box`; `None` for an entry
  that adds box quota), whose cases `ResourceRefType`'s `x-enum-varnames` name,
  since its keys are single letters. The legacy
  generators ignore the extension, since `SignedTransaction` is opaque to
  them.
- **Tagged unions**: a protocol structure whose tag property decides which of
  its other properties it uses, which the spec marks with
  `x-algorand-tagged`, is an enum with a case per value of the tag's enum.
  `ValueDelta` is `SetBytes(ByteString)`, `SetUint(u64)`, or `Delete`, by its
  `at` (`DeltaAction`), whose `x-enum-varnames` name the cases. A tag it does
  not list, including the zero value (its `Default`), decodes as `Unknown`,
  which keeps the tag and `raw`, the map's other entries as they were decoded
  (for `Transaction`, those outside its header), unknown keys included, so
  that a type or action added later re-encodes to the same bytes. A listed tag with
  a field its case does not use fails to decode. Without a `name`, the
  extension makes the schema itself the enum. With a `name`, the union is a
  field of the struct beside the members no variant uses, and a case can hold
  an `allOf` part: `Transaction` is
  `{ header: TransactionHeader, fields: TransactionFields }`, where
  `TransactionFields::Payment(PaymentTxnFields)` and the other types hold
  their embedded fields (`Heartbeat` holds `hb`), named after
  `TransactionType`'s `x-enum-varnames` (`TransactionType::Payment`). A
  transaction with fields of another type fails to decode, as a node rejects
  it. An `x-go-name` next to an `allOf` `$ref` names its field (`header`), and
  the extension's `field` names the union's (`fields`).
- **Clients**: `AlgodClient` and `IndexerClient` have one `async fn` per
  operation returning `Result<T, Error>`. Path parameters and other required
  parameters are arguments. The optional ones are fields of a generated
  `<Operation>Params` struct, the last argument, since Rust has no default
  arguments. Pass `Default::default()` for none. The clients send requests
  through `HttpTransport`, a trait with boxed futures that works as a trait
  object without the `async-trait` crate. `with_transport` takes any
  implementation. With the `reqwest` feature, `algorand-http` adds
  `ReqwestTransport` and the clients add `new(base_url, token)`.
- **Docs**: rustdoc compiles indented and fenced code blocks as doctests and
  reads `[x]` as a link, so `docComment` limits indentation, marks fences as
  `text`, and escapes brackets that are not markdown links. A long first
  paragraph is split after its first sentence, since rustdoc uses the first
  paragraph as the item's summary. Client methods document their arguments and
  errors under `# Arguments` and `# Errors`.
- **no_std**: every crate is `#![no_std]` and uses only `core` and `alloc`, so
  the crates build for targets without the standard library, such as
  embedded and `wasm32-unknown-unknown`. Generated files import the `alloc`
  items they use (`allocSources`), since they are not in the `no_std`
  prelude. `std::error::Error` is `core::error::Error`. The manifests declare
  `rust-version = "1.82"`, for `Option::is_none_or`. Only `ReqwestTransport` needs `std`, which reqwest
  brings with the feature.
- **Formatting**: the generated files are formatted with `rustfmt` and its
  default settings, as `cargo fmt` formats them. Without `rustfmt` on the
  `PATH`, `Generate` writes them unformatted and says to run `cargo fmt`.

The crates depend on each other, on `sha2` and `data-encoding` for
SHA-512/256, base32, and base64, both without their `std` features, and on
`reqwest` behind the feature. The
runtime is copied from `internal/rust/runtime`, one directory per crate: JSON
and msgpack coding, the `HashId` table, derived addresses, transaction and group
IDs, signing preimages, `Address`, `BlockHash`, `Sha512_256Digest`, `Bytes`, and
`ByteString` go into `algorand-protocol`, and HTTP into `algorand-http`. The
protocol runtime provides the deterministic protocol helpers in
`protocol.rs`: logic-sig, multisig, application, special, and salted/PQ
addresses (with canonical-salt selection and the Ed25519 point check),
transaction, inner-transaction, and group IDs, signing bytes for transactions,
programs, multisig/PQ delegations, messages, and TEAL data, block, genesis,
in-block transaction, and flat payset hashes, and restoration of a block
transaction's genesis ID and hash. It does not verify signatures, check fees or
minimum balances, or implement merkle trees; callers sign the returned bytes
with the cryptographic library of their choice. Multisig signature merging is
provided without verification. `WireValue` and every `Wire` type decode and
encode with the same pair of methods, `decode(data, format)` and
`encode(format)`.
The items that only generated code uses are not part of the documented API:
`WireObject`, `WireObjectBuilder`, and `QueryValue`, in the protocol
runtime's `codegen.rs`, are re-exported from the `#[doc(hidden)]` module
`algorand_protocol::__private`, and `QueryItems`, `path_component`,
`send_request`, and `decode_response` are `#[doc(hidden)]` in
`algorand-http`. The Rust tests still check transaction IDs and block hashes
from go-algorand, computed in the tests, because they show that the canonical
encoding is byte-exact.

The generator replaces `src/runtime` and `src/models` in `algorand-protocol`,
`src/runtime` in `algorand-http`, and `src/models` and `src/client.rs` in each
API crate. It writes the workspace `Cargo.toml` and each crate's `Cargo.toml`
and `src/lib.rs` only where they are missing, so they can be edited. One kept
from an earlier layout needs updating by hand.

The spec's encoding hints describe what its JSON types cannot:
`x-algorand-format: Address` and `BlockHash`, whose msgpack and JSON forms
differ, `Digest`, a SHA-512/256 digest such as a group ID or genesis hash,
which becomes `Sha512_256Digest` rather than `Bytes` (on a path or query
parameter, such as a transaction ID, it is base32), and
`x-algorand-key-format`, the Go key type of a map, which msgpack keeps,
`x-algorand-byte-length`, the length of a Go byte array, and
`x-algorand-zero-is-none`, a protocol field whose zero value means that it is
unset (see go-algorand's `daemon/algod/api/README.md`). A map in a protocol structure
without a key format fails to generate. For the legacy languages,
`AlgodCompat` drops the address hints that the legacy spec did not have, as
go-algorand's `ALGOD_LEGACY_OVERRIDES` does for `algod.oas2.json`; the legacy
generators ignore the `Digest` and `OnCompletion` hints and the
`x-algorand-consensus` marker, and never see `OnCompletion`'s enum, since
`Transaction` is inside a schema they treat as opaque. The indexer spec has no
`Digest` hints, so `IndexerNoLegacy` adds them to its `txid` parameters
(`addedDigestHints`). Its `group-id` parameter stays bytes, since indexer takes
it as base64. The indexer spec also leaves the base64-encoded application state
keys and values as plain strings, so `IndexerNoLegacy` adds `format: byte` to
them (`addedByteFormats`); Rust's generated models then use `Bytes` fields that
decode them automatically. Algod's spec marks its corresponding fields and
`CompileResponse.result` as `format: byte`.

Models are generated only for schemas reachable from operations that are not
tagged `private` or `experimental`. Schemas used only inside an
`x-algorand-format` schema are also left out.

## Swift

Like Rust, there is no earlier Swift SDK to stay compatible with, so the Swift
generator (`internal/swift`) reads the specs as written (`spec.AlgodNoLegacy`
and `spec.IndexerNoLegacy`) through the shared document walker in
`internal/model` and produces a Swift 6 SwiftPM package (`Package.swift`) with
zero third-party dependencies:

- **Modules**: `AlgorandProtocol` holds the consensus structures
  (`x-algorand-consensus` roots and everything they reference) plus the
  hand-written encoding and protocol runtime (pure Swift standard library, no
  Foundation or external crypto dependencies: self-contained SHA-512/256,
  SHA-512, SHA-256, RFC 4648 Base32/Base64, JSON, canonical msgpack, and
  Edwards25519 field arithmetic). `AlgorandHTTP` holds `HTTPTransport`,
  `URLSessionTransport` (with `FoundationNetworking` on Linux), and request/error
  helpers. `AlgorandAlgod` and `AlgorandIndexer` hold their clients and models
  in separate modules so `AlgorandAlgod.Account` and `AlgorandIndexer.Account`
  stay distinct. `AlgorandAlgod` re-exports `AlgorandProtocol` and `AlgorandHTTP`
  (`@_exported import`), while `AlgorandIndexer` re-exports `AlgorandHTTP` and
  typealiases only `AlgorandProtocol`'s runtime types so `AlgorandIndexer`'s own
  `Transaction` does not clash.
- **Names**: types use `UpperCamelCase`, and properties, parameters, methods,
  and enum cases use `lowerCamelCase` with Swift initialism rules (`appID`,
  `assetID`, `kvMods`, `url`, `ids`, `txid`). Keywords are escaped with
  backticks (`` `protocol` ``, `` `default` ``), and `self`/`Self`/`Type`/
  `Protocol` get a trailing underscore. Unlike Rust, Swift has no standard
  library `Box`, so algod's `Box` schema keeps its name. Protocol `Hashable` is
  named `AlgorandHashable` and the HTTP client error type is `ClientError` to
  avoid shadowing `Swift.Hashable` and `Swift.Error`. Operations drop a leading
  `get` (`getBlock` is `AlgodClient.block`).
- **Models & fields**: all generated models, enums, unions, and transports
  conform to `Sendable`, `Equatable`, and `Hashable`. Generated structs include
  a `public init(...)` with zero/`nil` defaults for every field and conform to
  `WireDefault` (`wireZero`), so callers can construct partial structs directly
  (`PaymentTxnFields(amount: 5, receiver: addr)`). Fixed-length byte arrays
  (`x-algorand-byte-length`) map to `FixedBytes<Length>` (with `Bytes32` for
  32-byte leases), `x-algorand-zero-is-none` fields are optional (`T?`),
  `x-algorand-exclusive` sets become optional Swift enums, and
  `x-algorand-tagged` schemas become enums with an `unknown` case keeping raw
  entries. Open enums include `case unknown(UnknownValue<Self>)`, preventing
  `unknown` from holding a listed value.
- **Protocol helpers**: ports the full deterministic protocol runtime and model
  extensions (`HashId` with all 48 cases, `SigScheme`, `AlgorandHashable`,
  signing preimages, derived addresses including the non-canonical
  Edwards25519 curve-point check and canonical salt selection, transaction/inner/
  group IDs, payset commitments, in-block genesis restoration, multisig merging,
  and `Genesis.hash()`).
- **Clients**: `AlgodClient` and `IndexerClient` expose `async throws` methods
  taking path and required parameters followed by `params: <Operation>Params = .init()`
  when the operation has optional parameters. They request `format=msgpack`
  wherever the success response lists `application/msgpack`.

The generator replaces `Sources/AlgorandProtocol/{Runtime,Models}`,
`Sources/AlgorandHTTP/Runtime`, `Sources/AlgorandAlgod/{Models,Client.swift}`,
and `Sources/AlgorandIndexer/{Models,Client.swift}`, and writes `Package.swift`
and `Exports.swift` only where they are missing.

## Layout

| Package | Purpose |
| --- | --- |
| `.` (`main.go`) | Command line: the language argument and flags |
| `internal/spec` | Loading, Swagger 2.0 mapping, OpenAPI 3 normalization and its compat settings (`spec.go`, `compat.go`); JSON objects that keep key order (`node.go`); spec to models and queries, ported from the Java `OpenApiParser` (`parse.go`); case conversion and comment wrapping matching the Java generator (`strings.go`) |
| `internal/model` | Language-neutral document walker (`model.go`) and naming/doc utilities (`names.go`) shared by non-legacy generators (`rust`, `swift`) |
| `internal/golang` | Go emitter, ported from `go_templates`, and its naming and exception tables |
| `internal/java` | Java emitter, ported from the Java generator's `JavaGenerator` |
| `internal/typescript` | TypeScript emitter and type overrides, ported from `typescript_templates` |
| `internal/python` | Python emitter in the style of the SDK's openapi-generator models |
| `internal/rust` | Rust emitter: type mapping (`model.go`), source output (`emit.go`), naming (`names.go`), the workspace and its scaffold (`rust.go`), protocol model methods (`protocol_impls.go`), and the Rust runtime of each crate (`runtime`) |
| `internal/swift` | Swift emitter: type mapping (`model.go`), source output (`emit.go`), naming (`names.go`), the SwiftPM package and its scaffold (`swift.go`), protocol model methods (`protocol_impls.go`), and the Swift runtime (`runtime`) |
| `internal/snapshot` | Helpers for the snapshot tests |

Each language package exports one function, `Generate`. The legacy languages
take the parsed APIs (`Generate(sdkDir string, algod, indexer *spec.API) error`);
Rust and Swift take the spec paths (`Generate(sdkDir, algodSpec, indexerSpec string) error`).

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
TypeScript snapshot is not run through prettier. The Rust snapshot is run
through `rustfmt`, and its `TestSnapshot` is skipped without it. It is the
whole workspace that Generate writes into an empty directory, runtime and
manifests included, so it builds as is: `cargo test` or `cargo doc` in
`internal/rust/testdata/snapshot` works, and its `target` and `Cargo.lock`
are ignored by git and by the snapshot tests. The Python snapshot passes
`black -l 79 --check` with black 23; later versions reformat the docstring in
`__init__.py`. After an intended output change, or after moving a submodule,
run:

```bash
go test ./internal/golang ./internal/java ./internal/python ./internal/typescript ./internal/rust ./internal/swift -run TestSnapshot -update
```

To check SDK compatibility, generate into a clean checkout of each SDK and
review `git diff`: only documentation and ordering changes are expected.

The legacy languages' `TestSpecForms` checks that the two forms of
`internal/spec/testdata/api.oas3.json`, a small spec written for the tests,
generate identical code: the OpenAPI 3.1 spec and its Swagger 2.0 form
(`api.oas2.json`, converted with go-algorand's `specgen`). The real specs
cannot be compared this way: `algod.oas2.json` is the legacy-compatible spec,
not an input of this generator. Rust skips the check, because the conversion
drops `x-go-name` and the msgpack media types.

`TestRustBuild` generates the Rust workspace from the specs in `sources/`,
adds a crate with the tests in `internal/rust/testdata/tests`, and runs
`cargo test` with warnings as errors and `cargo fmt --check`. It then checks the crates with the
`reqwest` feature, which needs reqwest from the network or the cargo cache,
and, if the `thumbv7em-none-eabihf` target is installed
(`rustup target add thumbv7em-none-eabihf`), builds the crates for it to
check that they are `no_std`.
It needs a Rust toolchain, so it runs only when asked:

```bash
go test ./internal/rust -run TestRustBuild -rust
```

`TestSwiftBuild` generates the Swift package from the specs in `sources/`, adds
the Swift Testing suite in `internal/swift/testdata/tests`, and runs `swift test`
with `-warnings-as-errors`. It needs a Swift 6 toolchain, so it runs only when
asked:

```bash
go test ./internal/swift -run TestSwiftBuild -swift
```
