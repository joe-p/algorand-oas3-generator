# Rules a new language generator must follow

Each rule names where the Swift generator implements it. Paths are relative to the repository
root; `model.go`, `emit.go`, and `names.go` are in `internal/swift/`.

## Checklist

Use this as the review list for a new generator.

- [ ] Specs loaded with `spec.AlgodNoLegacy` / `spec.IndexerNoLegacy`; both parsed before any output is written
- [ ] Only operations without `private`/`experimental` tags; only schemas they reach
- [ ] Protocol module = `x-algorand-consensus` roots + transitive references, built first
- [ ] Canonical = `x-algorand-format` schemas + transitive references (includes `LedgerStateDelta`)
- [ ] Canonical fields: zero defaults, absent decodes to zero, zero omitted on encode
- [ ] Canonical optionality: only nullable `$ref`s are optional
- [ ] Address raw bytes only in canonical msgpack
- [ ] Go strings in canonical structures are byte strings, not text
- [ ] Msgpack writer sorts map keys canonically and uses minimal integer encodings
- [ ] JSON reader keeps full uint64 and int64 precision
- [ ] `allOf` `$ref` parts are members encoded flattened into the parent map; repeated keys rejected
- [ ] Integers without a format are unsigned 64-bit
- [ ] `x-algorand-format` Address / BlockHash / Digest / base64 mapped; `x-algorand-lossy-json` → byte string
- [ ] `x-algorand-key-format` mapped; required for maps in canonical structures
- [ ] Integer map keys are decimal strings in JSON
- [ ] Enums are open; integer enums use `x-enum-varnames` / `x-enum-descriptions`; zero case omitted
- [ ] Enums de-duplicated by name + values, with fallback names on clash
- [ ] Names from `x-go-name`, else Go-initialism camel case
- [ ] Every collision is an error (types, members, params, wire keys, enum cases, shadowing, reserved names)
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
  stays in the Algod namespace.
- `addDecl`: the protocol module and an API namespace share one name set.
- Algod and indexer models are separate (`Algod.Account`, `Indexer.Account`); they are not merged
  like Go/Java/Python models.
- Swift-specific: API modules are named `AlgorandAlgod`, not `AlgodClient`, because Swift resolves
  `AlgodClient.Algod` against the type named like the module. Check for similar lookup rules in
  the target language.

## Canonical encoding

go-algorand encodes protocol structures with `codec` `omitempty` on every field, and sorted keys.

- `structDecl`: in a canonical struct every non-optional field has a zero value (`field.zero`), and
  decoding uses `optional(key) ?? zero` (`emit.go` `writeStruct`).
- Encoding uses `setIfNonZero`. A canonical struct has its own `isWireZero` (all fields zero), so
  an all-zero nested struct is omitted too.
- Optionality: only `x-nullable` + `$ref` (a Go pointer to a struct) is optional. A nil Go slice or
  map encodes like an empty one, so those are never optional. Non-canonical models instead use
  `optional = nullable || !required`.
- `WireContext.canonical` (`runtime/AlgorandProtocol/Wire.swift`): an `Address` is 32 raw bytes
  only in msgpack *and* inside a canonical structure. REST models encode addresses as base32 strings
  even in msgpack. `BlockHash` and digests are bytes in all msgpack.
- Go strings can hold any bytes and go-algorand writes them as msgpack `str`. Strings in canonical
  structures, string map keys in canonical structures, and strings under `x-algorand-lossy-json`
  (including array items) are `ByteString`. In JSON, algod replaces invalid UTF-8 with U+FFFD, which
  is why msgpack is preferred.
- `runtime/AlgorandProtocol/Encoding.swift`: msgpack maps are written with keys sorted (integers by
  value, negative before non-negative, then strings and bytes by raw bytes). Integers use the
  smallest encoding. Floats are float64. `bin` and `str` are distinct (`.bytes` vs
  `.string`/`.binaryString`).
- Decoding must accept a map key as `str` or `bin` (`WireObject`).
- Proof: `CanonicalVectorTests` hash `"TX" + encoding` and the block header encoding and compare
  them with IDs computed by go-algorand.

Out of scope for the generator (belongs to the SDK built on top): computing transaction/group IDs,
the bytes each signature type signs, restoring genesis ID/hash on a block's transactions,
multisig merging.

## allOf composition

- `checkSupported`, `composed`, `schemaRef`, `structDecl`, `wireKeys`.
- `allOf` describes a Go struct embedding others. Each `$ref` part becomes a member named
  `lowerCamel(SchemaName)`, encoded **into the parent's own map** (`WireObjectBuilder.embed`; decode
  by passing the whole map to the member's decoder).
- Inline parts may only declare properties; their properties are the parent's own.
- Embedded members come first, in `allOf` order, then properties sorted by key.
- Two parts that would encode the same wire key are an error (checked through nested `allOf`).
- `allOf: [$ref]` alone, with no properties, is just a reference.
- `oneOf`, `anyOf` (other than nullable), and `not` are errors.

## Types

`resolve`, `integerType`, `mapKeyType`:

| Schema | Swift type | Zero |
| --- | --- | --- |
| integer, no format or `uint64` | `UInt64` | `0` |
| `int64`, `uint32`, `int32`, `uint16`, `uint8` | matching width | `0` |
| number | `Double` | `0` |
| boolean | `Bool` | `false` |
| string + `x-algorand-lossy-json` (or lossy array item) | `ByteString` | empty |
| string + `x-algorand-format: Address` | `Address` | `.zero` |
| string + `BlockHash` | `BlockHash` (`blk-` + base32 in JSON) | `.zero` |
| string + `Digest` | `SHA512_256Digest` (base64 in JSON, base32 in path/query/description) | `.zero` |
| string + `format: byte`/`binary` or `x-algorand-format: base64` | `Data` | empty |
| array | `[T]` | `[]` |
| object with properties / composed | generated struct (inline ones nested in the owner) | `.init()` |
| object with typed `additionalProperties` | `[K: V]`, K from `x-algorand-key-format` | `[:]` |
| free-form object | `WireValue` (dynamic) | `.null` |
| `$ref` to an alias (e.g. named array) | the alias's type, inline | |

- The integer format can also come from `x-algorand-format`. An unknown format is an error.
- `x-algorand-key-format`: `uint64`, `string` (a byte string in canonical structures), `bytes`,
  `object`. A map in a canonical structure without it is an error, so a new map cannot silently
  get a key type that fails to decode.
- Integer map keys are decimal strings in JSON and integers in msgpack (`WireInteger.wireKey`).
- Integer decoding must accept JSON floats that are exact integers.

## Enums

`enum`, `intEnum`, `enumCaseName`, `writeEnum`, `writeIntEnum`.

- Open: unknown values decode and round-trip.
- String enums have zero value `""`. Integer enums take case names from `x-enum-varnames` (one per
  value, required) and docs from `x-enum-descriptions` (optional, same length). Their zero value
  is the case whose value is 0 (`OnCompletion.NoOp`), so that case is omitted in canonical encoding.
- Enums are top-level declarations. Two with the same name and values are one declaration. On a
  clash, a property enum is named owner + property and a parameter enum operation + parameter
  (`enumFallback`).
- Case names: `close-to` → `closeTo`; leading digit → `v` prefix; empty → `empty`; `none`/`some` →
  `noneValue`/`someValue` (Swift Optional clash: check the target's equivalents); keywords escaped.
- Duplicate case names or values are errors.

## Names

`names.go`, `structDecl`, `operation`.

- Members: `x-go-name` if present, else `upperCamel(key)` with Go's initialisms (`initialisms`),
  then lower camel. `asset-id` and `AssetID` → `assetID`; `KVMods` → `kvMods`; `IDs` → `ids`;
  `URL` → `url`; `txid` → `txid`.
- Inline object types: `UpperCamel(goName)`, plus `Item` for array items, prefixed with the owner
  name if the name is reserved. Inline responses: the component response name, else
  `<OperationID>Response`.
- Methods: `lowerCamel(upperCamel(operationId))`.
- Errors, never silent overwrites: two sources for one top-level name (`addDecl`), two members with
  one name, two parameters with one name, duplicate operation names, nested types shadowing
  top-level ones, and declarations named like a runtime type (`reservedNames`, `checkNames`).
  Update the reserved list with every type the runtime defines.

## Operations and clients

`operation`, `bodyType`, `successResponse`, `result`, `writeOperation`,
`runtime/AlgorandHTTP/HTTP.swift`.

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
- Auth: `X-Algo-API-Token` / `X-Indexer-API-Token` from `Compat.AuthHeader`; constructor with base
  URL + optional token, plus one taking a custom transport.

## Output

- `Generate` removes and rewrites only `generatedPaths()`, so hand-written files in the SDK
  survive. It writes a package manifest only if none exists.
- Runtime files are embedded (`//go:embed runtime`) and copied verbatim; they are excluded from the
  snapshot.
- File names must be unique where the target's build tool requires it (Swift prefixes model files
  with the namespace).
- Every generated file starts with a "Code generated by algorand-oas3-generator. DO NOT EDIT."
  header.
- Doc comments: `docComment` unescapes `\[`/`\]` from the spec and keeps paragraph breaks.
