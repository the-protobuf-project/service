# Rust

Setup is in [Getting started → Rust](getting-started.md#rust-setup); the parameters are in [parameters.md](parameters.md). Generation needs `rustfmt` on the
generator's `PATH`: it formats and parses every Rust file using Rust 2024 style
and an isolated configuration, and missing rustfmt or invalid output fails
generation. Use the same rustfmt version when checking reproducible generated
fixtures. Rust generation does not need `go_package`, `go_module` or
`repository_module`; `rust_proto_module` (default `crate::pb`) and
`rust_service_module` (default `crate::service`) name where the messages and
the generated tree are mounted. `error_domain` applies in every language.

## Layout and handlers

The output uses the proto package hierarchy (`acme/directory/v1/`), with
`mod.rs` files exposing the same package-level API. Each service has its own
file (`organizations.rs`); `feeds.rs`, `errors.rs`, and `adapters.rs` are emitted
when needed. Shared behavior is runtime-rs's `grpc::servicex`, which the
generated root re-exports as `servicex`, so `crate::service::servicex` paths
keep working (`rust_servicex_module` names it otherwise). Every file carries
the same provenance header in every language.

When upgrading from an output that generated `servicex/` itself (before
protoc-gen-service v0.4.0), delete that directory and add the `tpp-grpc`
dependency; from the older flat layout, also remove `servicex.rs` and the
`<proto.package>.svc.rs` files before regenerating.

Every RPC is answered by a **handler** the application registers: the
request message in, the response message out -- a Diesel query, a call to
another service, any business logic. The plugin never generates the database
layer; it runs [the standard methods](../README.md#the-standard-methods)' checks and hooks
around its handler.

```rust
let handlers = ds::OrganizationsHandlers::default()
    .get_organization(|ctx, req: pb::GetOrganizationRequest| async move { db.get(&req.name).await })
    .create_organization(|ctx, req: pb::CreateOrganizationRequest| async move { db.insert(req).await })
    // ... one per RPC
    ;
let server = ds::OrganizationsServer::new(options, handlers)?   // MissingHandlers names any RPC left out
    .with_organization_hooks(MyHooks);                          // servicex::Hooks, optional
tonic::transport::Server::builder().add_service(server.into_service());
```

A server is never built with an RPC nothing answers: `new` returns
`servicex::MissingHandlers` listing them. Handlers that write enforce the etag
in the write. Handlers and hooks receive request metadata and extensions
through `servicex::Context`. `Options` takes a `prost_reflect::DescriptorPool`
containing your schema and its imports; it supplies field behavior and mask
metadata.

Change feeds and the event and idempotency record adapters read through the
`servicex::Repository<M>` trait, implemented over the same persistence layer.

## `store=true`

With `store=true` each service also gets `<S>Repositories`, one
`Arc<dyn database::repository::Repository<M>>` per resource (runtime-rs's
`tpp-database`), and `<S>Handlers::with_repositories(&repos)`, which answers
every standard method from them; custom methods stay yours to register. The
checks and hooks above run around these handlers unchanged, so the semantics
are those of every language's repository-backed servers: name checks, `ParentCheck`,
OUTPUT_ONLY clearing, REQUIRED and IMMUTABLE checks, `validate_only`,
`allow_missing` (an update finding nothing creates), etags (the update's
record carries the caller's, delete and undelete pass it as `if_match`),
soft delete (Delete returns the record as `get` still reads it), and List's
paging, filter, order, `show_deleted` and parent (`ListInput.parent`, AIP-159
`-` ids included). A create without an id leaves the name to the repository,
`<parent>/<collection>/` for a nested resource, and it mints a ULID, the same
name a Go repository mints. Repository errors map to the same codes and reasons
in both languages:

| `database::Error` | Code | Reason |
|---|---|---|
| `NotFound` | NOT_FOUND | `NOT_FOUND` |
| `AlreadyExists` | ALREADY_EXISTS | `ALREADY_EXISTS` |
| `Conflict` | ABORTED | `CONCURRENT_MODIFICATION` |
| `Invalid` | INVALID_ARGUMENT | `INVALID_ARGUMENT` |
| `Timeout` / `Unimplemented` (e.g. undelete without soft delete) / other | DEADLINE_EXCEEDED / UNIMPLEMENTED / INTERNAL | |

The crate depends on `tpp-database` (with the `orm-*` feature of
`rust_database`, or `d1`). With `app=<name>`, the shell adds `[database]` (`url`,
`max_connections`) to the configuration, `app::open_database`,
`app::Repositories` with `app::repositories(db, pool)` (calling each proto
package's `repositories` from `rust_repository_module`, which protoc-gen-store
`lang=rust target=repository` generates), and `app::Handlers::with_repositories`;
`app::run` opens the database, builds the repositories and fills the
handlers before assembling. See [examples/rust-store](../examples/rust-store).

`rust_database=d1` opens Cloudflare D1 instead of a sqlx pool, through
`tpp-database`'s `d1` feature: `[database]` is `account_id`, `database_id`
and `api_token` (set through `<NAME>_DATABASE__API_TOKEN`), and
`app::open_database` reads the database once, so a wrong id or a token
without access fails at startup. D1 is SQLite served over HTTP with no
interactive transactions, and has no local server its REST API reaches, so
the dev profile points at a development database too
(`wrangler d1 create <name>-dev`).

## The application shell

`app=<name>` generates the application shell under `app/`, over runtime-rs
(`tpp-config`, `tpp-grpc`), with or without `store=true`:

| Item | What |
|---|---|
| `app::config` | `AppConfig` (identity; the server's listeners, MCP, TLS, CORS and shutdown) with its `Validate` check; `loader()` over the embedded `<name>.release.toml` and `<name>.dev.toml`, then files and `<NAME>_SECTION__KEY` variables, which override everything; `load()` |
| `app::Handlers`, `app::Hooks` | Every service's handlers and every resource's hooks, in one place |
| `app::assemble` | Every server built from them, or `MissingHandlers` for every service with an RPC left unanswered |
| `app::hybrid_server` | Every service on runtime-rs's hybrid gRPC/REST/MCP server, with reflection and buf.validate over the descriptors, and CORS, TLS, MCP and the shutdown timeout from the configuration |
| `app::run` | Load, assemble, serve until SIGINT or SIGTERM, stop gracefully |

```rust
#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut handlers = app::Handlers::default();
    handlers.organizations = handlers.organizations.get_organization(|ctx, req| async move { db.get(&req.name).await });
    // ... one per RPC
    app::run(app::Provision::new(DESCRIPTORS, handlers)).await?;
    Ok(())
}
```

The crate depends on `tpp-config` and `tpp-grpc` (with its `tls` feature), and
`serde` with `derive`; with `store=true` also `tpp-database`, and with
`cache=true` `tpp-cache`.

The crate's other dependencies are tonic 0.14, prost/prost-types 0.14, tonic-types 0.14,
prost-reflect 0.16 with `serde`, futures-core 0.3, and serde_json 1. See the
[compilable Rust example](../examples/rust) for dependencies and behavior tests.
Not generated for Rust yet, where Go has them: an event dispatcher over the
feeds, and bridges from the record adapters to runtime-rs's persistence and
idempotency traits. Without `app=`, a Rust service registers on tonic only; the
shell's hybrid server adds REST and MCP.

