# Parameters

The parameters of protoc-gen-service. They are the ones the plugin had before
it moved to kiln, with the same names, defaults and refusals except those listed
in [the known differences](../README.md#differences-from-v080); the list is
`parseParams` in [`protoc-gen-service/servicecmd/params.go`](../protoc-gen-service/servicecmd/params.go),
and the checks that need no API graph are in
[`validate.go`](../protoc-gen-service/servicecmd/validate.go).

They are written the way each tool takes plugin parameters:

```sh
# kiln: one -C service.KEY=VALUE for each
kiln --emit=service=gen -C service.go_module=example.com/gen/service -C service.store=true api/

# protoc: one comma-separated string
protoc --service_out=gen --service_opt=go_module=example.com/gen/service,store=true api/*.proto

# buf: the opt list of buf.gen.yaml (see ../buf.gen.example.yaml)
```

A parameter the plugin does not know is an error, and the first bad one in
the string is the one reported. An empty name between commas is ignored.

## Parameters

| Parameter | Default | |
|---|---|---|
| `lang` | `go` | The language to generate: `go` or `rust`. |
| `go_module` | required for `lang=go` | Import path of the out directory; the generated servers import servicex under it. |
| `store` | `false` | Repository-backed servers over protoc-gen-store's repositories; without it, the handler model. |
| `repository_module` | required with `store=true` (Go) | protoc-gen-store's repository `go_module`. |
| `cache` | `false` | With `store=true`: wire protoc-gen-cache's caches from `cache.v1` annotations. Refused without `store=true`. See [caching.md](caching.md). |
| `cache_module` | required with `cache=true` (Go) | protoc-gen-cache's output import path. |
| `config` | | The config file: the store's layout keys and `bindings`. See [layout.md](layout.md). |
| `package_suffix` | `svc` | Suffix of each generated package's name: `<go package><suffix>`. |
| `grpc_package`, `gateway_package`, `mcp_package` | `{import_path}` | Where the gRPC stubs, the grpc-gateway package and protoc-gen-mcp's package live: templates over `{import_path}`, `{package}`, `{proto_dir}`. |
| `gateway`, `mcp` | `true` | Register REST handlers (for services with `google.api.http` rules) and protoc-gen-mcp's `Serve<Service>MCP`. |
| `error_domain` | each service's `google.api.default_host` | The `google.rpc.ErrorInfo` domain. Applies in every language. |
| `app` | | Also generate the application shell of this name ([Go](go.md#the-application-shell), [Rust](rust.md#the-application-shell)). Go: needs `store=true`. |
| `rust_proto_module` | `crate::pb` | Rust: the module with the prost/tonic packages. |
| `rust_service_module` | `crate::service` | Rust: the module the generated `mod.rs` is mounted at. |
| `rust_servicex_module` | `grpc::servicex` | Rust: the servicex runtime the generated services build on (runtime-rs `tpp-grpc`, depended on as `grpc`). |
| `rust_repository_module` | `crate::repository` | Rust, `store=true`: where protoc-gen-store's `lang=rust` repositories live (`<module>::<package path>`), with protoc-gen-cache's `cache` module beside each. |
| `rust_database` | `postgres` | Rust app shell, `store=true`: the database it opens: `postgres`, `mysql`, `sqlite` or `d1` (Cloudflare D1). Another value is refused with `store=true`. |
| `rust_cdn` | `false` | Rust app shell: also open a Cloudflare CDN purger from `[cdn]` (`app::open_cdn`; needs `tpp-cache` with `features = ["cdn"]`). |
| `strict` | | Absent or empty: nothing. With a value it is refused (`service: strict=V: the schema rules of strict= are not available in the kiln port yet; remove the strict parameter`): the rules are not in the kiln port yet. |

Rust module values must be identifiers joined by `::`.

## protoc-gen-go's parameters

`module`, `paths`, `annotate_code`, `default_api_level`, `M<file>=<import path>` and
`apilevelM<file>` belong to protoc-gen-go. The plugin takes them (they decide
the Go import path of each proto file, which the generated code imports) and
never treats them as unknown. Without a `go_package` or an `M` for a file,
generation stops with `FILE has no Go import path: give the file a go_package
option, or the plugin the parameter MFILE=IMPORT_PATH`.

`module=PREFIX` is protoc-gen-go's: the prefix is trimmed from the names of the
generated files with `lang=go`, and a generated file outside the prefix is refused
(`NAME: generated file does not match prefix "PREFIX"`). `annotate_code=true` is
accepted and its value is validated, but no `.go.meta` files are written (a known
difference). `paths=`, a bad `annotate_code` value and bad API levels are
refused with protoc-gen-go's texts.

`module=` with `lang=rust` is always refused, as in v0.8.0: the `mod.rs` at the
root is never under a prefix.

## The kiln version

The plugin needs kiln 0.4.2 or later and checks it, under kiln and under protoc
and buf: `service: this plugin needs kiln 0.4.2 or later, and found kiln X;
upgrade kiln`. A source build (`0.0.0-dev`) and a pre-release of 0.4.2 are
refused; a later pre-release passes.

## The handler model and `store=true`

`store=false` (the default) generates the handler model: every RPC is
answered by a registered handler. `store=true` answers the standard methods
from protoc-gen-store's repositories. The README compares them in
[Two models](../README.md#two-models-handlers-default-and-storetrue).

## `bindings`

`bindings` of the config file places the bindings per proto package, for a
module whose stubs live elsewhere (the BSR's `.../grpc/go/.../<pkg>grpc` layout,
a standalone gateway). It is read from the file named by `config=`; see
[layout.md](layout.md#bindings).
