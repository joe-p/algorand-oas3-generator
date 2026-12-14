# Rules a new language generator must follow

Each rule names where the Rust generator implements it. Paths are relative to the repository
root; `model.go`, `emit.go`, `names.go`, and `rust.go` are in `internal/rust/`.

## Checklist

Use this as the review list for a new generator.

- [ ] Specs loaded with `spec.AlgodNoLegacy` / `spec.IndexerNoLegacy`; both parsed before any output is written
- [ ] Only operations without `private`/`experimental` tags; only schemas they reach
- [ ] Protocol module = `x-algorand-consensus` roots + transitive references, built first
- [ ] Canonical = `x-algorand-format` schemas + transitive references (includes `LedgerStateDelta`)
- [ ] Canonical fields: zero defaults, absent decodes to zero, zero omitted on encode
- [ ] Canonical optionality: only nullable `$ref`s and `x-algorand-zero-is-none` fields are optional; a zero-is-none field decodes its zero value as absent and never encodes a zero
- [ ] Address raw bytes only in canonical msgpack
- [ ] Go strings in canonical structures are byte strings, not text
- [ ] Msgpack writer sorts map keys canonically and uses minimal integer encodings
- [ ] JSON reader keeps full uint64 and int64 precision
- [ ] `allOf` `$ref` parts are members encoded flattened into the parent map; repeated keys rejected
- [ ] Integers without a format are unsigned 64-bit
- [ ] `x-algorand-format` Address / BlockHash / Digest / base64 mapped; `x-algorand-lossy-json` → byte string
- [ ] `x-algorand-key-format` mapped; required for maps in canonical structures
- [ ] Integer map keys are decimal strings in JSON
- [ ] Enums are open; integer enums use `x-enum-varnames` / `x-enum-descriptions`; string enums use `x-enum-varnames` when present; zero case omitted
- [ ] Enums de-duplicated by name + values, with fallback names on clash
- [ ] `x-algorand-exclusive` property sets are one optional tagged union; zero counts as absent; more than one set fails to decode
- [ ] `x-algorand-tagged` schemas are enums by tag value plus an `Unknown` case keeping the tag and the raw entries outside the struct's other members; unused fields set fail to decode
- [ ] Names from `x-go-name`, else Go-initialism camel case
- [ ] Every collision is an error (types, members, params, wire keys, enum cases, shadowing, reserved names)
- [ ] Language-specific hazards checked (Rust: recursive structs, rustdoc doctests/links, glob-import ambiguity)
- [ ] `format` query param removed from the API and set by the client; msgpack only if the response content lists it
- [ ] Success response = 200 or first 2xx; text / bytes / void / model result kinds
- [ ] Body: raw bytes vs encoded model; msgpack preferred over JSON
- [ ] Operation params override path-item params; arg order path → required → optional; query sorted
- [ ] Query/path encoding: arrays comma-joined, bytes base64, digests/addresses base32, `/` escaped in path segments
- [ ] Errors expose status and the body's `message`
- [ ] Auth header from `Compat.AuthHeader`
- [ ] Generator deletes only the paths it owns; does not overwrite an existing manifest

## Spec loading

- `spec.LoadDocument` + the `NoLegacy` settings, not `spec.Load`. `spec.API` reproduces the Java
  generator's quirks. `keepEncodedSchemas` keeps the properties of `Block`, `SignedTransaction`, and
  the other `x-algorand-format` schemas instead of turning them into opaque hints.
- After `normalize` (`internal/spec/spec.go`): nullable refs and type lists become plain
  schemas with `x-nullable: true`; `requestBody` becomes an `in: body` parameter named by
  `x-body-name`; response and body media types are in `x-content-types`; parameter schema keywords
  are on the parameter itself.
- `IndexerNoLegacy.addedDigestHints` adds `Digest` to indexer's `txid` parameters. Indexer's
  `group-id` stays bytes because indexer parses it as base64.
- `algod.oas3.yml` is JSON despite its extension. The decoder uses `json.Number`, so enum integers
  keep their exact text.

## Scope and modules

- `buildAPI`, `hasIgnoredTag`: skip operations tagged `private` or `experimental`.
- `protocolRoots`, `referencedSchemas`: schemas marked `x-algorand-consensus: true` (`Block`,
  `BlockCertificate`, `SignedTransaction`) and everything they reference form the protocol module,
  so code that reads blocks does not need the HTTP clients. A consensus schema without
  `x-algorand-format` is an error.
- Protocol schemas are declared first, so an enum shared with API models lands in the protocol
  module.
- `canonicalSchemas`: everything with `x-algorand-format` and its references is canonically
  encoded. `LedgerStateDelta` is canonical but not consensus (its encoding may change), so it
  stays in `algorand-algod`.
- `addDecl`: the protocol crate and an API crate share one name set.
- Algod and indexer models are separate (`algorand_algod::Account`, `algorand_indexer::Account`);
  they are not merged like Go/Java/Python models.
- Rust-specific: `algorand-indexer` re-exports only `algorand_protocol::runtime`, not the protocol
  models, because indexer's own `Transaction` would make `use algorand_indexer::*` ambiguous. Check
  the target's import/lookup rules for similar clashes.

## Canonical encoding

go-algorand encodes protocol structures with `codec` `omitempty` on every field, and sorted keys.

- `structDecl`: in a canonical struct every non-optional field has a zero value (its `Default`),
  and decoding uses `or_zero(key)` (`emit.go` `writeStruct`).
- Encoding uses `set_if_non_zero`. A canonical struct has its own `is_wire_zero` (all fields zero),
  so an all-zero nested struct is omitted too.
- Optionality: only `x-nullable` + `$ref` (a Go pointer to a struct) is optional. A nil Go slice or
  map encodes like an empty one, so those are never optional. Non-canonical models instead use
  `optional = nullable || !required` (`Option<T>`).
- `WireContext.canonical` (`runtime/algorand-protocol/wire.rs`; used in `bytes.rs`): an `Address` is 32 raw bytes
  only in msgpack *and* inside a canonical structure. REST models encode addresses as base32 strings
  even in msgpack. `BlockHash` and digests are bytes in all msgpack.
- Go strings can hold any bytes and go-algorand writes them as msgpack `str`. Strings in canonical
  structures, string map keys in canonical structures, and strings under `x-algorand-lossy-json`
  (including array items) are `ByteString`. In JSON, algod replaces invalid UTF-8 with U+FFFD, which
  is why msgpack is preferred.
- `runtime/algorand-protocol/encoding.rs` (`canonical_order`): msgpack maps are written with keys sorted (integers by
  value, negative before non-negative, then strings and bytes by raw bytes). Integers use the
  smallest encoding. Floats are float64. `bin` and `str` are distinct (`WireValue::Bytes` vs
  `String`/`BinaryString`).
- Decoding must accept a map key as `str` or `bin` (`WireObject`).
- Proof: `canonical_vectors` in `testdata/tests/algorand_client.rs` hash `"TX" + encoding` and the block header encoding and compare
  them with IDs computed by go-algorand.

Out of scope for the generator (belongs to the SDK built on top): computing transaction/group IDs,
the bytes each signature type signs, restoring genesis ID/hash on a block's transactions,
multisig merging.

## allOf composition

- `checkSupported`, `composed`, `schemaRef`, `structDecl`, `wireKeys`.
- `allOf` describes a Go struct embedding others. Each `$ref` part becomes a member named
  `snake(SchemaName)`, encoded **into the parent's own map** (`WireObjectBuilder::embed`; decode
  by passing the whole map to the member's `from_wire`).
- Inline parts may only declare properties; their properties are the parent's own.
- Embedded members come first, in `allOf` order, then properties sorted by key.
- Two parts that would encode the same wire key are an error (checked through nested `allOf`).
- `allOf: [$ref]` alone, with no properties, is just a reference.
- `oneOf`, `anyOf` (other than nullable), and `not` are errors.

## Types

`resolve`, `integerType`, `mapKeyType`:

| Schema | Rust type | Zero (`Default`) |
| --- | --- | --- |
| integer, no format or `uint64` | `u64` | `0` |
| `int64`, `uint32`, `int32`, `uint16`, `uint8` | matching width | `0` |
| number | `f64` | `0` |
| boolean | `bool` | `false` |
| string | `String` | `""` |
| string + `x-algorand-lossy-json` (or lossy array item) | `ByteString` | empty |
| string + `x-algorand-format: Address` | `Address` | all-zero |
| string + `BlockHash` | `BlockHash` (`blk-` + base32 in JSON) | all-zero |
| string + `Digest` | `Sha512_256Digest` (base64 in JSON, base32 in path/query/description) | all-zero |
| string + `format: byte`/`binary` or `x-algorand-format: base64` | `Bytes` (newtype over `Vec<u8>`, msgpack bin) | empty |
| byte string + `x-algorand-byte-length: N` | `[u8; N]` (same encoding; other lengths fail to decode) | all-zero |
| array | `Vec<T>` | empty |
| object with properties / composed | generated struct (inline ones top-level, named after the owner) | `Default` |
| object with typed `additionalProperties` | `BTreeMap<K, V>`, K from `x-algorand-key-format` | empty |
| free-form object | `WireValue` (dynamic) | `Null` |
| `$ref` to an alias (e.g. named array) | the alias's type, inline | |

- The integer format can also come from `x-algorand-format`. An unknown format is an error.
- `x-algorand-key-format`: `uint64`, `string` (a byte string in canonical structures), `bytes`,
  `object`. A map in a canonical structure without it is an error, so a new map cannot silently
  get a key type that fails to decode.
- Integer map keys are decimal strings in JSON and integers in msgpack (`WireKey` impls in
  `wire.rs`).
- Integer decoding must accept JSON floats that are exact integers.
- `x-algorand-zero-is-none` on a protocol structure's inline property (an address, digest, byte
  array, or ID such as `rekey`, `grp`, `lx`, `apid`) makes it optional: absent or zero decodes as
  `None` (`WireObject::non_zero`), and `Some(zero)` is omitted like `None`
  (`set_if_present_non_zero`), so each encoding has one meaning. On a `$ref`, a nullable
  property, or a REST model it is an error.

## Enums

`enum`, `intEnum`, `enumVariantName`, `writeEnum`, `writeIntEnum`.

- Open: unknown values decode and round-trip.
- String enums have zero value `""`. Their variants are named after `x-enum-varnames` when present
  (`ResourceRefType::Address` for `"d"`), else after the values. Integer enums take variant names
  from `x-enum-varnames` (one per value, required) and docs from `x-enum-descriptions` (optional,
  same length). Their zero value is the case whose value is 0 (`OnCompletion::NoOp`), so that
  case is omitted in canonical encoding.
- Enums are top-level declarations. Two with the same name and values are one declaration. On a
  clash, a property enum is named owner + property and a parameter enum operation + parameter
  (`enumFallback`).
- Variant names: `close-to` → `CloseTo`; leading digit → `V` prefix; empty → `Empty`; `Self` →
  `Self_`; `Unknown` is reserved and an error. Upper-camel variants cannot clash with Rust's
  lowercase keywords, and generated code always qualifies them (`TransactionType::None` would
  not shadow `Option::None`); check the target's equivalents.
- Rust enums are real enums with `Unknown(String)` or `Unknown(<int>)` for unlisted values, so
  they can be matched; `new` maps a value to its variant (so `Unknown` never holds a listed
  value after decoding), `as_str`/`value` give it back, and an integer enum's `Display` uses
  the `x-enum-varnames` name. `Default` is the variant for `""`/0, else `Unknown` holding it.
  Union decoders `match` on the tag enum.
- Duplicate case names or values are errors.

## Exclusive properties

`exclusiveKeys`, `unionCases`, `writeUnion`, `WireObject::exclusive` in `wire.rs`.

- `x-algorand-exclusive` on a protocol structure (`SignedTransaction`, `LogicSignature`,
  `ResourceRef`) names properties of which a valid structure sets at most one. `kinds` is a `$ref`
  to a string enum (`SigType`, `LogicSigDelegationType`, `ResourceRefType`) whose values are the
  properties' keys, in case order, whose `x-enum-descriptions` document the cases, and whose
  `x-enum-varnames`, if present, name them (`ResourceRefType`'s keys are single letters); `name`
  names the union type and, in snake case, its field; `description` documents both.
- The properties become one optional field holding the union, placed where the first of them
  would be in key order. Each case holds the property's type and is encoded under its key.
- Decoding: a property absent or holding its zero value is not set; a second set property is an
  error naming its key. Encoding writes the case's key unless its value is zero, and the field is
  zero when it is `None` or its case's value is zero.
- The union offers the kind of its case (`Signature::sig_type`), so the kinds enum is in the
  protocol module: `referencedSchemas` follows the `$ref` inside the extension.
- Only canonical structures may have it, a kind that is not a property or is nullable is an error,
  and `checkRecursion` follows the cases' types, since a union holds them without indirection.

## Tagged unions

`tagged`, `taggedVariants`, `structDecl` (named form), `writeTagged`, `WireObject::unused` and
`unused_embedded` in `wire.rs`.

- `x-algorand-tagged` without a `name` on a protocol structure (`ValueDelta`) makes the schema an
  enum. `tag` names the property that references an enum (`at`, `DeltaAction`); `variants` lists,
  for each of the enum's values, the properties that value uses (zero or one; more is an error for
  now). Every enum value needs a variant, every property is the tag or used by exactly one
  variant, and the enum's `x-enum-varnames` and `x-enum-descriptions` name and document the cases.
- Cases: a unit case for a variant without properties, a one-field case otherwise, and `Unknown`
  for a tag not listed, holding the tag and `raw`: the map's entries other than the tag and the
  keys of the struct's other members (`rawExcluded`; for `Transaction`, the header's), as decoded
  (`WireValue::map_without`), unknown keys included. `Default` is `Unknown` with a zero tag and no
  entries, which is also the zero value; the union offers its tag (`delta_action`).
- Decoding reads the tag, then for a listed one checks that the members its case does not use
  are zero (an error naming the key otherwise) and reads its member; any other tag gives
  `Unknown`. Encoding writes the tag and the case's member unless zero, or the tag and the raw
  entries as they are (`WireObjectBuilder::extend_raw`), so that a msgpack value with a tag added
  later re-encodes to the same bytes. Raw entries stay in the encoding they were decoded from.
- With a `name` (`Transaction`), the union is a field of the struct, named by `field` (else
  `name`), placed where its first member would be. Its members are the tag, the properties its
  variants list, and the allOf parts they name with `schema` (embedded members, decoded from the
  whole map and encoded with `embed`); the struct keeps the other parts and properties
  (`TransactionHeader`). A variant naming a part holds that part's struct; checking that an
  unused part is zero decodes it from the whole map (`WireObject::unused_embedded`). The union
  emits `from_wire_fields`, `to_wire_fields`, and `fields_are_zero` for its struct; without a
  name, it implements `Wire` with them.
- `x-go-name` next to an allOf `$ref` names that embedded member (`header`).

## Names

`names.go`, `structDecl`, `operation`.

- Members: `x-go-name` if present, else `upperCamel(key)` with Go's initialisms (`initialisms`),
  then `snake` (word split by `camelWords`). `asset-id` and `AssetID` → `asset_id`; `KVMods` →
  `kv_mods`; `IDs` → `ids`; `URL` → `url`; `txid` → `txid`.
- Keywords: raw identifiers (`r#type`) via `ident`; `self`/`Self`/`super`/`crate`/`_` cannot be raw
  and get a trailing `_` (`unrawable`).
- Inline object types: top-level types named owner + `UpperCamel(goName)` (Rust has no nested
  types), plus `Item` for array items. Inline responses: the component response name, else
  `<OperationID>Response`.
- Methods: `snake(upperCamel(operationId))`. Optional parameters go in a generated
  `<Operation>Params` struct, the last argument.
- Errors, never silent overwrites: two sources for one top-level name (`addDecl`), two members with
  one name, two parameters with one name, duplicate operation names, nested types shadowing
  top-level ones, and declarations named like a runtime type (`reservedNames`, `checkNames`).
  Update the reserved list with every type the runtime defines. Rust also reserves prelude names
  (`Result`, `String`, `Option`...) and `Type`, but not `Box`: algod's `Box` schema is renamed
  `AppBox` (`typeRenames`), so that it does not shadow `alloc::boxed::Box`.

## Operations and clients

`operation`, `bodyType`, `successResponse`, `result`, `writeOperation`,
`runtime/algorand-http/http.rs`.

- The `format` query parameter is removed from the method. The client adds `format=msgpack` only
  when the **success response's content** lists `application/msgpack`. The parameter's enum is not
  enough: account information accepts `format=msgpack` but returns a different structure (raw
  `AccountData`), and its response content lists only JSON.
- Success response: `200`, else the first `2xx`. No schema → void. String with `format: binary` →
  bytes. String whose content is neither JSON nor msgpack → text. Otherwise a model decoded as
  msgpack or JSON.
- Body: `string` + `binary`/`byte` → raw bytes with the first content type (default
  `application/octet-stream`). Otherwise encode the model as msgpack if offered, else JSON; other
  media types are errors.
- Operation-level parameters replace path-item parameters with the same `in` + `name`.
  Component parameters (`$ref`) name their inline enums after the component.
- Argument order: path params in path order, then required, then optional. Query params are added
  sorted by name. Every path param must appear in the path.
- Maps, dynamic values, and byte strings cannot be path/query parameters (error).
- Query values: arrays comma-joined, bytes base64, digests and addresses base32, enums by raw
  value. Path segments are percent-encoded with `/` escaped.
- Non-2xx → an error with status, raw body, and `message` from a JSON or msgpack body (by
  `Content-Type`), else the body text.
- Auth: `X-Algo-API-Token` / `X-Indexer-API-Token` from `Compat.AuthHeader`; `with_transport` takes any
  `HttpTransport`; `new(base_url, token)` exists with the `reqwest` feature.

## Output

- `Generate` removes and rewrites only `generatedPaths()`, so hand-written files in the SDK
  survive. It writes a package manifest only if none exists.
- Runtime files are embedded (`//go:embed runtime`) and copied verbatim. The snapshot includes them
  and the scaffold (`Cargo.toml`s, `lib.rs`, from `scaffoldFiles`), so it builds as is.
- File names must be unique and valid where the target's build tool requires it (Rust model files
  are `snake(name).rs`, without the `r#` prefix).
- Every generated file starts with a "Code generated by algorand-oas3-generator. DO NOT EDIT."
  header.
- Doc comments: `docComment` unescapes `\[`/`\]` from the spec and keeps paragraph breaks. For
  rustdoc it also limits indentation (no accidental doctests), marks fences `text`, and escapes
  brackets that are not links (`escapeBrackets`).
- Rust-only: a struct that contains itself without a `Vec`/map in between is an error
  (`checkRecursion`).
