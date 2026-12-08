# algorand-oas3-generator

`algorand-oas3-generator` generates the algod and indexer REST clients in
[go-algorand-sdk](https://github.com/algorand/go-algorand-sdk)'s `client/v2`
from the OpenAPI specs of go-algorand and indexer. It replaces the Java/Velocity
generator in [algorand/generator](https://github.com/algorand/generator) for
the Go SDK, and it reads OpenAPI 3.0 and 3.1 specs directly.

```bash
go run . -sdk path/to/go-algorand-sdk \
  -algod path/to/go-algorand/daemon/algod/api/algod.oas3.yml \
  -indexer path/to/indexer/api/indexer.oas2.json
```

With a single spec (`-algod` or `-indexer` alone), only that API's query
directory is cleaned, and stale model files are kept.

## Compatibility

The output is meant to match the Java generator's output, so regenerating
never breaks SDK users. The Java generator's naming and typing rules are
ported as they were, including their quirks. For example, `txId` becomes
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

Models are generated only for schemas reachable from operations that are not
tagged `private` or `experimental`. Schemas used only inside an
`x-algorand-format` schema are also left out.

## Layout

| File | Purpose |
| --- | --- |
| `node.go` | JSON object type that keeps key order (client methods follow spec order) |
| `spec.go` | Loading, Swagger 2.0 mapping, and OpenAPI 3 normalization |
| `parse.go` | Spec to models and queries, ported from the Java `OpenApiParser` |
| `gen_model.go`, `gen_query.go`, `gen_client.go` | Go code emitters, ported from `go_templates` |
| `compat.go` | SDK naming and exception tables |
| `strings.go` | Case conversion and comment wrapping, matching the Java generator |

## Tests

`TestSnapshot` generates code from `testdata/api.oas3.json`, a small spec
written for the test, and compares it with `testdata/snapshot`. The snapshot
is this generator's own reviewed output, not code from the SDK, so the test
catches unintended output changes rather than proving SDK compatibility. It also checks that the Swagger 2.0 form of the same spec
(`testdata/api.oas2.json`, converted with go-algorand's `oas3to2.py`)
generates identical code. After an intended output change, run:

```bash
go test -run TestSnapshot -update
```
