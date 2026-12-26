# The store's layout, and the config file

With `store=true` a generated server imports protoc-gen-store's repository
packages, so it must spell every database, schema, table and package exactly
as the store did. This plugin does not import the store: it derives the names
itself, from kiln's API graph, in
[`protoc-gen-service/internal/layout`](../protoc-gen-service/internal/layout).

<p align="center">
  <img src="assets/store-names.svg" alt="The store's names are derived in internal/layout from kiln's API graph, the entity.v1 options and the config file, and agree with protoc-gen-store's." width="900">
</p>

The figure shows what the layout reads, and the store output it must agree with.

## What agrees with the store, and how that is checked

The target is protoc-gen-store v1.10.1.

- By construction: `internal/layout` builds a table from each resource message
  of the files to generate, and from each message a table reaches through a
  field, and names them from the `entity.v1` options of the protos, the layout
  keys of the config file and the `google.api.resource` of the message.
- By test: [`agreement_test.go`](../protoc-gen-service/internal/layout/agreement_test.go)
  takes every case of [`protoc-gen-service/testdata`](../protoc-gen-service/testdata)
  that has the output of protoc-gen-store (`testdata/_baseline/store/CASE`) and
  checks that every repository the layout names is there: the directory
  `repository/DATABASE/SCHEMA`, the package clause of its files, and the table.
- By compilation: [`scripts/compile-with-store.sh`](../scripts/compile-with-store.sh)
  runs the plugin on every Go case with `store=true`, lays out the output
  beside the frozen output of protoc-gen-store v1.10.1, and runs `go build` and
  `go vet` on the service module.

The Go directory of a database follows protoc-gen-store: the database name
lowercased with underscores dropped. For a datasource database that contains an
underscore (`database: shop_db`), the repository is imported as
`repository/shopdb/shop`, as protoc-gen-store writes it. This is a bug fix: the
previous release imported `repository/shop_db/shop`, which did not compile with
the store's output (see [the known differences](../README.md#differences-from-v080)).

The import of protoc-gen-cache's package is the exception: it keeps the raw
database name, `<cache_module>/shop_db/<schema>cache`, because protoc-gen-cache
v0.6.0 writes its files there (`cache=true`, [caching.md](caching.md)).

## What is read

Only the `entity.v1` options are read, as the store reads them (store v1.10.1):

| Option | On | Field |
|---|---|---|
| `entity.v1.datasource` | file | 51000: `database`, `schema`, `provider` |
| `entity.v1.table` | message | 51001: `table`, `skip`, `id` (ULID or UUID) |
| `entity.v1.column` | field | 51002: `column`, `skip` |

The deprecated `orm.v1` and `store.v1` spellings are not read, as in v0.8.0. No Go package of
`entity.v1` is linked: the options are decoded from the values kiln carries.

## The config file

`config=PATH` names one YAML file with two parts: the layout keys of
protoc-gen-store, which this plugin repeats so that it names the repository
packages as the store did, and `bindings`, which are this plugin's own. The
examples use one file for both plugins
([`examples/layout.yaml`](../examples/layout.yaml), given to
protoc-gen-store and protoc-gen-service as `config=`). A key the plugin does not
know is refused: `service: parse config PATH: ...`; a file that cannot be read is
`service: read config PATH: ...`.

| Key | |
|---|---|
| `strip_version` | Drop the API version from every derived schema name (`bookstore.v1` is schema `bookstore`). Never applies to `(entity.v1.datasource).schema`. |
| `datasources` | Rules, first match wins: `match` (a dotted glob over the package: a trailing `**` matches the rest, `*` one segment), `database`, `schema` (a name, or a template with `{leaf}`, the last package segment without its version), `schema_depth` (with no `schema`, join the first N segments with `_`), `strip_version` (overrides the file's for the rule). |
| `dedupe_schema_table` | Rename a table whose name stutters with its schema. |
| `keep_eponymous_tables` | With `dedupe_schema_table`, leave the schema's eponymous table under its own name. |
| `documents` | Rules (`match`, a glob over the full name of a message) for message types stored whole, as one column. |
| `bindings` | See below. |

```yaml
strip_version: true
datasources:
  - match: "acme.**"
    database: acme
    schema: "{leaf}"
```

## Bindings

`bindings` places the gRPC, gateway and MCP packages of the proto packages that
match, first match wins; an unset template falls back to the parameter of the
same name ([parameters.md](parameters.md)):

```yaml
bindings:
  - match: "protobuf.**"
    grpc_package: "buf.build/gen/go/the-protobuf-project/rfc/grpc/go/{proto_dir}/{package}grpc"
    gateway_package: "example.com/gen/rfc/{proto_dir}/{package}gw"
    mcp_package: "example.com/gen/rfc/{proto_dir}/{package}mcp"
```

Imports are never aliased. When two would declare one name, generation fails
and names the setting that separates them (a `datasources:` schema name, or a
binding template).
