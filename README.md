# algorand-oas3-generator

`algorand-oas3-generator` generates the algod and indexer REST client code of
the Algorand SDKs from the OpenAPI specs of go-algorand and indexer. It
replaces the Java/Velocity generator in
[algorand/generator](https://github.com/algorand/generator), and it reads
OpenAPI 3.0 and 3.1 specs directly.

```bash
go run . -lang go -sdk path/to/go-algorand-sdk \
  -algod path/to/go-algorand/daemon/algod/api/algod.oas3.yml \
  -indexer path/to/indexer/api/indexer.oas2.json
```

`-lang` selects the SDK and what is generated:

| `-lang` | SDK | Output |
| --- | --- | --- |
| `go` (default) | go-algorand-sdk | `client/v2`: models in `common/models`, clients and queries in `algod` and `indexer` |
| `java` | java-algorand-sdk | `src/main/java/com/algorand/algosdk/v2/client`: `model` (including the merged `Enums.java`), `algod`, `indexer`, and `common/AlgodClient.java` and `common/IndexerClient.java` |
| `typescript` | js-algorand-sdk | `src/client/v2/{algod,indexer}/models/types.ts` (the clients are hand-written) |
| `python` | py-algorand-sdk | `algosdk/v2client/models`: one module per model and `__init__.py` (the clients and `simulate_request.py` are hand-written) |

With a single spec (`-algod` or `-indexer` alone), only that API's files are
regenerated, and stale shared model files are kept.

The TypeScript output is formatted with the SDK's own prettier
(`node_modules/.bin/prettier`) when it is installed; otherwise run
`npm run format` in the SDK afterwards.

## Compatibility

The output is meant to match the Java generator's output, so regenerating
never breaks SDK users: compared with the SDKs as last generated, only
documentation text and declaration order change. The Java generator's naming
and typing rules are ported as they were, including their quirks. For example, `txId` becomes
`Txid`, and enum fields always get `omitempty`. Names and exceptions that keep
the hand-written parts of the API stable live in `compat.go`.

Inputs:

- **algod** uses `algod.oas3.yml`, the OpenAPI 3.1 source of truth.
- **indexer** uses `indexer.oas2.json`. `indexer.oas3.yml` is produced from it
  by converter.swagger.io, which inlines response references and drops
  `format: byte` on arrays. Generating from that file would change 16 query
  return types to `string` and remove 13 response models. Swagger 2.0 input is
  supported for this reason; switch indexer to OpenAPI 3 once its spec keeps
  that information.

OpenAPI 3 constructs are normalized before parsing (see `normalize` in
`spec.go`):

- Nullable references (`anyOf: [{$ref}, {type: null}]`) and type lists
  (`["integer", "null"]`) become the plain reference or type.
- A reference to a schema with `x-algorand-format` (for example
  `SignedTransaction` or `BlockHeader`) is treated as that hint, which maps to
  an SDK `types` package type.
- A `requestBody` becomes a body parameter named by `x-body-name`.
- For algod, a few settings in `algodCompat` reproduce the types of the legacy
  `algod.oas2.json` (they mirror `ALGOD_NAMED_OPAQUE_SCHEMAS` and
  `ALGOD_LEGACY_OVERRIDES` in go-algorand's `oas3to2.py`): `LedgerStateDelta`
  stays a named opaque schema, and integer formats that the legacy spec left
  out are dropped, so Java keeps `Long` rather than `BigInteger`.

Python has no Java-generator template, so its models follow the
openapi-generator style of the SDK's existing model files. Algod and indexer
models with the same name are merged: the class has every property of both,
and algod's type and description win. Constructor parameters that existed
before keep their positions (`pySDKCompat` in `gen_py.go` records them); every
other parameter is keyword-only, so later spec additions cannot shift
positional arguments.

Models are generated only for schemas reachable from operations that are not
tagged `private` or `experimental`. Schemas used only inside an
`x-algorand-format` schema are also left out.

## Layout

| File | Purpose |
| --- | --- |
| `node.go` | JSON object type that keeps key order (client methods follow spec order) |
| `spec.go` | Loading, Swagger 2.0 mapping, and OpenAPI 3 normalization |
| `parse.go` | Spec to models and queries, ported from the Java `OpenApiParser` |
| `main.go` | Command line and the `-lang` dispatch |
| `gen_go*.go` | Go emitters, ported from `go_templates` |
| `gen_java.go` | Java emitter, ported from the Java generator's `JavaGenerator` |
| `gen_ts.go`, `gen_ts_compat.go` | TypeScript emitter and type overrides, ported from `typescript_templates` |
| `gen_py.go` | Python emitter in the style of the SDK's openapi-generator models |
| `compat.go` | Spec normalization settings and Go naming and exception tables |
| `strings.go` | Case conversion and comment wrapping, matching the Java generator |

## Tests

`TestSnapshot` generates Go code from `testdata/api.oas3.json`, a small spec
written for the test, and compares it with `testdata/snapshot`.
`TestSnapshotJava`, `TestSnapshotTypeScript`, and `TestSnapshotPython` do the
same for the other languages (`testdata/snapshot-java`, `snapshot-ts`, and
`snapshot-python`; the TypeScript snapshot is not run through prettier). The snapshot
is this generator's own reviewed output, not code from the SDK, so the test
catches unintended output changes rather than proving SDK compatibility. Each
test also checks that the Swagger 2.0 form of the same spec
(`testdata/api.oas2.json`, converted with go-algorand's `oas3to2.py`)
generates identical code. After an intended output change, run:

```bash
go test -run TestSnapshot -update
```

To check SDK compatibility, generate into a clean checkout of each SDK and
review `git diff`: only documentation and ordering changes are expected.
