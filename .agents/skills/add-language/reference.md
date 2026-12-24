# Rules a new language generator must follow

Each rule names where the Rust generator implements it. Paths are relative to the repository
root; `model.go`, `emit.go`, `names.go`, `protocol_impls.go`, and `rust.go` are in `internal/rust/`.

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
- [ ] Protocol runtime ports `runtime/algorand-protocol/protocol.rs`: `HashId` (48 prefixes), `SigScheme`, `Hashable`, domain-separated SHA-512/256 / SHA-512 / SHA-256, signing preimages, derived addresses (including `edwards25519.Point.SetBytes`-compatible curve check and canonical salt), `inner_transaction_id`, `tx_group_id`, and flat/genesis payset commitments
- [ ] Protocol model methods port `protocol_impls.go`: `Transaction`, `SignedTransaction`, `BlockHeader`, `Block`, `SignedTransactionInBlock`, `MultisigSignature`, `SaltedKeySignature`, `LogicSignature`, and algod's `Genesis` (custom `hash_rep`)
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
  `x-body-name` or `x-codegen-request-body-name`; response and body media types are in
  `x-content-types`; parameter schema keywords are on the parameter itself.
- `IndexerNoLegacy.addedDigestHints` adds `Digest` to indexer's `txid` parameters. Indexer's
  `group-id` stays bytes because indexer parses it as base64. `IndexerNoLegacy.addedByteFormats`
  adds `format: byte` to indexer's base64-encoded application state keys and values so models
  decode them to bytes automatically.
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

## Protocol runtime and model helpers

Port the deterministic protocol helpers from `runtime/algorand-protocol/protocol.rs` and the model
methods from `protocol_impls.go` verbatim in behavior. Re-export the protocol runtime's public
types and functions from the API packages (as `scaffoldFiles` in `rust.go` does), and add any
runtime type names that could collide with models to the reserved-name set.

Out of scope (stays out of the runtime): signature creation and verification (callers sign the
returned bytes with their chosen crypto library), fee or minimum-balance (MBR) checks, ledger or
consensus state rules, participation logic, merkle trees, and AVM execution.

### Protocol runtime (`runtime/algorand-protocol/protocol.rs`)

- **Types and constants**: `ProtocolError`, `TransactionId` (alias for `Sha512_256Digest`, in
  `bytes.rs`), `MAX_TX_GROUP_SIZE = 16`, `MULTISIG_ADDR_PREFIX = b"MultisigAddr"`.
- **`HashId`**: open/non-exhaustive enum of all 48 domain-separation prefixes from go-algorand's
  `protocol/hash.go` (in the same order, with `ALL`, string/byte representation, and display):
  `AppIndex` (`"appID"`), `ArcReserved` (`"arc"`), `AuctionBid` (`"aB"`), `AuctionDeposit`
  (`"aD"`), `AuctionOutcomes` (`"aO"`), `AuctionParams` (`"aP"`), `AuctionSettlement` (`"aS"`),
  `AgreementSelector` (`"AS"`), `BlockHeader256` (`"B256"`), `BlockHeader` (`"BH"`),
  `BalanceRecord` (`"BR"`), `Credential` (`"CR"`), `Genesis` (`"GE"`), `KeysInMss` (`"KP"`),
  `MerkleArrayNode` (`"MA"`), `MerkleVectorCommitmentBottomLeaf` (`"MB"`), `Message` (`"MX"`),
  `MultisigProgram` (`"MsigProgram"`), `NetIdentityChallenge` (`"NIC"`),
  `NetIdentityChallengeResponse` (`"NIR"`), `NetIdentityVerificationMessage` (`"NIV"`),
  `NetPrioResponse` (`"NPR"`), `OnlineAccount` (`"OA"`), `OnlineRoundParams` (`"ORP"`),
  `OneTimeSigKey1` (`"OT1"`), `OneTimeSigKey2` (`"OT2"`), `PaysetFlat` (`"PF"`), `Payload`
  (`"PL"`), `PostQuantumAddress` (`"PQA"`), `PostQuantumKey` (`"PQK"`),
  `PostQuantumDelegatedProgram` (`"PQProgram"`), `Program` (`"Program"`), `ProgramData`
  (`"ProgData"`), `ProposerSeed` (`"PS"`), `ParticipationKeys` (`"PK"`), `Seed` (`"SD"`),
  `SpecialAddr` (`"SpecialAddr"`), `SignedTxnInBlock` (`"STIB"`), `StateProofCoin` (`"spc"`),
  `StateProofMessage` (`"spm"`), `StateProofPart` (`"spp"`), `StateProofSig` (`"sps"`),
  `StateProofVerCtx` (`"spv"`), `TestHashable` (`"TE"`), `TxGroup` (`"TG"`), `TxnMerkleLeaf`
  (`"TL"`), `Transaction` (`"TX"`), `Vote` (`"VO"`).
- **`SigScheme`**: 2-byte account authorization scheme identifier with constants `ED25519` (`ed`),
  `FALCON_1024` (`f1`), `FALCON_512` (`f5`), `ML_DSA_44` (`m4`), `ML_DSA_65` (`m6`), `ML_DSA_87`
  (`m8`), `SECP256K1` (`k1`), `SECP256R1` (`r1`), and `LOGIC_SIG` (`ls`), plus `public_key_size`
  (`ed`: 32, `f1`: 1793, `f5`: 897, `m4`: 1312, `m6`: 1952, `m8`: 2592, `k1`/`r1`: 33; `None` for
  `ls`/other) and `max_signature_size` (`ed`: 64, `f1`: 1423, `f5`: 713, `m4`: 2420, `m6`: 3309,
  `m8`: 4627, `k1`/`r1`: 64; `None` for `ls`/other).
- **Canonical encoding and hashing**:
  - `canonical_bytes(value)`: canonical msgpack encoding (`WireFormat::Msgpack` with canonical
    context).
  - `prefixed_bytes(id, data)`: `id || data`.
  - `hash_bytes(id, data)`: `SHA-512/256(id || data)` → `Sha512_256Digest`.
  - `hash_sha512(id, data)`: `SHA-512(id || data)` → `Bytes` (64 bytes).
  - `hash_sha256(id, data)`: `SHA-256(id || data)` → `Sha512_256Digest` (32 bytes).
  - `Hashable` interface/trait with `HASH_ID`: `hash_rep()` (`prefixed_bytes(HASH_ID, canonical_bytes(self))`),
    `signing_bytes()` (defaults to `hash_rep()`; Ed25519/Falcon sign directly, ECDSA hashes with
    SHA-256 first), `hash_obj()` (`SHA-512/256(hash_rep())`), and `hash_obj_sha512()`
    (`SHA-512(hash_rep())`).
- **Signing preimages**:
  - `message_signing_bytes(message)`: `"MX" || message`.
  - `program_signing_bytes(program)`: `"Program" || program`.
  - `multisig_program_signing_bytes(authorizer, program)`: `"MsigProgram" || authorizer(32B) || program`.
  - `salted_key_program_signing_bytes(authorizer, program)`: `"PQProgram" || authorizer(32B) || program`.
  - `teal_sign_data(data, contract_address)`: `"ProgData" || contract_address(32B) || data`.
- **Derived addresses**:
  - `logic_signature_address(program)`: `Address(SHA-512/256("Program" || program))`.
  - `multisig_address(version, threshold, public_keys)`: rejects `version != 1`, `threshold == 0`,
    empty `public_keys`, `threshold > len(public_keys)`, or any key with `len != 32`; returns
    `Address(SHA-512/256("MultisigAddr" || version(u8) || threshold(u8) || keys...))`.
  - `app_address(app_id)`: `Address(SHA-512/256("appID" || be64(app_id)))`.
  - `special_address(name)`: `Address(SHA-512/256("SpecialAddr" || name))`;
    `state_proof_sender()` = `special_address("StateProofSender")`.
  - `salted_address(scheme, salt, public_key)`:
    `Address(SHA-512/256("PQA" || scheme(2B) || salt(u8) || public_key))`.
  - `is_edwards25519_point(encoded)` and `Address::is_off_ed25519_curve()`: must match Go's
    `edwards25519.Point.SetBytes` decoding rules — 32 bytes only, reduces `y` mod $2^{255} - 19$
    **accepting non-canonical field encodings** ($\ge p$) and a zero `x`-coordinate with either
    sign bit, checks whether $(y^2 - 1)/(d y^2 + 1)$ is a square mod $p$, and does **not** check
    subgroup membership. Port the self-contained field arithmetic from `protocol.rs` rather than
    relying on a strict crypto library whose decoder may disagree on canonical-salt selection.
  - `canonical_address_salt(scheme, public_key)`: returns the lowest `(salt, address)` in
    `0..=255` where `address.is_off_ed25519_curve()`, or an error if none.
- **Transaction, group, and payset hashes**:
  - `inner_transaction_id(parent, index, encoded)`:
    `SHA-512/256("TX" || parent(32B) || be64(index) || encoded)`.
  - `tx_group_id(txids)`: `SHA-512/256("TG" || msgpack({"txlist": [txids...]}))`; an empty slice
    omits `"txlist"` (encodes an empty map `{}`).
  - `payset_commit_flat(payset)`: `SHA-512/256("PF" || msgpack(payset))`, encoding an empty payset
    as msgpack `nil` (non-genesis blocks).
  - `payset_commit_genesis(payset)`: same, except an empty payset encodes as an empty array `[]`.

### Model methods (`protocol_impls.go`, emitted by `emit.go` / `rust.go`)

- **`Transaction`** (`Hashable` with `HashId::Transaction`):
  - `id()` → `hash_obj()`; `id_without_group()` clears `header.group` and returns `id()`;
    `inner_id(parent, index)` → `inner_transaction_id(parent, index, canonical_bytes(self))`;
    `signing_bytes()` → `Hashable::signing_bytes()`.
  - `group_id(transactions)`: rejects `len > 16` or any transaction with a non-zero `header.group`;
    returns `tx_group_id` of each transaction's `id_without_group()`.
  - `assign_group(transactions)`: computes `group_id` and assigns it to every transaction's
    `header.group`.
  - `check_group(transactions)`: empty slice or single transaction with no/zero group returns
    `TransactionId::ZERO`; multi-transaction group requires every transaction to have the same
    non-zero group, rejects duplicate `id_without_group()` values, and verifies `tx_group_id`
    matches the group.
- **`SignedTransaction`**:
  - `authorizer()` → `auth_addr` if set, else `transaction.header.sender`.
  - `id()` → `transaction.id()`; `signing_bytes()` → `transaction.signing_bytes()`.
  - `merge_multisig(other)`: requires equal `transaction`, equal `auth_addr`, and `Signature::Msig`
    on both; merges via `MultisigSignature::merge`.
- **`BlockHeader`** (`Hashable` with `HashId::BlockHeader`):
  - `hash()` → `BlockHash(hash_obj().0)`; `hash_512()` → `hash_obj_sha512()`.
  - `decode_signed_transaction(in_block)`: current block format rules — errors if the in-block
    transaction already sets `genesis_id` or `genesis_hash` or has `has_genesis_hash == true`;
    restores `genesis_id` from the header when `has_genesis_id` is true, always sets `genesis_hash`
    from the header, and returns `(SignedTransaction, ApplyData)`.
  - `encode_signed_transaction(signed, apply_data)`: current block format rules — if `genesis_id`
    is non-empty, requires it to match the header, clears it, and sets `has_genesis_id = true`;
    requires `genesis_hash` to match the header and clears it; sets `has_genesis_hash = false`;
    returns `SignedTransactionInBlock`.
- **`Block`**: `hash()` (`block_header.hash()`), `payset_commit_flat()`, `payset_commit_genesis()`.
- **`SignedTransactionInBlock`** (`Hashable` with `HashId::SignedTxnInBlock`): `hash()` → `hash_obj()`.
- **`MultisigSignature`**:
  - `address()`: checks `version` and `threshold` fit in `u8`, calls `multisig_address`.
  - `signature_count()`: number of subsignatures with non-empty `signature`.
  - `delegation_signing_bytes(program)`: `multisig_program_signing_bytes(self.address()?, program)`.
  - `merge(other)`: checks matching `version`, `threshold`, subsignature count, and per-index
    `public_key`; fills empty signatures from `other` and errors on conflicting non-empty
    signatures (without cryptographic verification).
- **`SaltedKeySignature`**:
  - `address()`: checks 2-byte `scheme` and `u8` `salt`, calls `salted_address`.
  - `is_logic_sig()`: `scheme == b"ls"`.
  - `delegation_signing_bytes(program)`: `salted_key_program_signing_bytes(self.address()?, program)`.
- **`LogicSignature`**:
  - `program_address()` → `logic_signature_address(&logic)`.
  - `program_signing_bytes()` → `program_signing_bytes(&logic)`.
  - `delegation_signing_bytes(authorizer)`: `Delegation::Lmsig` →
    `multisig_program_signing_bytes(authorizer, &logic)`, `Delegation::SaltedKeySig` →
    `salted_key_program_signing_bytes(authorizer, &logic)`, otherwise →
    `program_signing_bytes(&logic)`.
- **`Genesis`** (in the algod API package via `apiImpls`, not the protocol package; `Hashable`
  with `HashId::Genesis`):
  - `hash()` → `hash_obj()`.
  - Overrides `hash_rep()` because `Genesis` is a non-canonical REST model whose hash uses
    go-algorand's specific msgpack layout: omits empty/zero/false top-level keys (`"id"`,
    `"network"`, `"proto"`, `"alloc"`, `"rwd"`, `"fees"`, `"timestamp"`, `"comment"`, `"devmode"`
    only when `true`); each allocation entry always writes `"addr"` (address string), `"comment"`,
    and `"state"` (omitting zero/empty fields `"algo"`, `"onl"`, `"sel"`, `"stprf"`, `"vote"`,
    `"voteFst"`, `"voteLst"`, `"voteKD"`), prefixed with `HashId::Genesis` (`"GE"`).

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
  `kv_mods`; `IDs` → `ids`; `URL` → `url`; `txid` → `txid`. `memberRenames` overrides awkward or
  terse protocol field and `allOf` member names, keyed by `<Schema>.<wire-key>` or
  `<Schema>.<EmbeddedSchema>`.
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
