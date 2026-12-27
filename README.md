<p align="center">
  <img src="docs/assets/logo.svg" alt="service" width="140">
</p>

<h1 align="center">service</h1>

<p align="center">
  Generates the AIP standard-method service layer for gRPC, in Go and Rust.<br>
  A server that runs each method's checks, and a hooks interface for the business logic around them.
</p>

service is a protoc plugin, `protoc-gen-service`. It generates the AIP standard-method service layer that
services otherwise write by hand, in **Go** and **Rust**: a server per gRPC
service that runs each standard method's checks (names, ids, masks, etags,
field behavior) and a hooks interface for the business logic around them; the
wiring that serves it; change feeds and record adapters; and error reasons
declared in proto (AIP-193).

It recognizes AIP-131..135 and AIP-164 by name and shape alone, so a
conforming API needs no annotation. A method that does not fit stays custom:
you write only those, and the generated server runs them through the same
tracing and error translation.

## Contents

- [What it is](#what-it-is)
- [Install](#install)
- [Use](#use)
- [Languages](#languages)
- [Editions](#editions)
- [Two models: handlers (default) and `store=true`](#two-models-handlers-default-and-storetrue)
- [The standard methods](#the-standard-methods)
- [The store](#the-store)
- [Bazel](#bazel)
- [Differences from v0.8.0](#differences-from-v080)
- [Documentation](#documentation)
- [License](#license)

## What it is

protoc-gen-service is a [kiln](https://github.com/the-protobuf-project/kiln)
plugin (`abi/go` v0.4.4; Go 1.27 to build it). It is also an ordinary protoc
plugin, so kiln, `protoc` and `buf` all run it, and they write the same files.

<p align="center">
  <img src="docs/assets/plugin-run.svg" alt="protoc-gen-service gets kiln's API graph and facts with the request when kiln runs it, and by running kiln itself when protoc or buf does." width="900">
</p>

The figure shows the three callers of the plugin and where kiln's graph and facts come from in each.

**kiln 0.4.2 or newer must be installed in all three cases**, on `PATH` or named
by the `KILN` environment variable. Under kiln the API graph and the facts come
with the request; under protoc and buf the plugin runs kiln to get them. Without
kiln it stops with:

```text
--service_out: this plugin reads the API graph and facts from kiln, which is not installed: install it ("brew install --cask the-protobuf-project/tap/kiln", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path
```

The plugin checks the version of the kiln it uses, under kiln and under protoc
and buf alike, and stops with:

```text
service: this plugin needs kiln 0.4.2 or later, and found kiln 0.4.0; upgrade kiln
```

A source build of kiln (`0.0.0-dev`) and a pre-release of 0.4.2 are refused; a
pre-release of a later version passes.

## Install

Install the plugin any one way, and put it on your `PATH`:

```sh
# Homebrew (macOS / Linux): a cask that depends on the kiln cask
brew install --cask the-protobuf-project/tap/protoc-gen-service

# Or a prebuilt binary (linux / darwin / windows, amd64 / arm64) from
# https://github.com/the-protobuf-project/service/releases, unpacked onto your PATH

# Or build it with Go 1.27
go install github.com/the-protobuf-project/service/protoc-gen-service@latest
# the old path still works, and builds the same program
go install github.com/the-protobuf-project/service/plugin/cmd/protoc-gen-service@latest
```

Check it: `protoc-gen-service --version`. In CI, pin a release (this one is v0.9.0): the version is
written into the header of every generated file.

Install kiln the way its README says
([releases](https://github.com/the-protobuf-project/kiln/releases)), for example
`brew install --cask the-protobuf-project/tap/kiln`, and check `kiln --version`.
The Homebrew cask of the plugin installs the kiln cask with it; the cask follows
the latest kiln release, while the plugin is tested with one version (the one in
[`.github/actions/setup-kiln`](.github/actions/setup-kiln/action.yaml)).

Go also uses the stock gRPC and MCP plugins beside it:

```sh
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
go install github.com/the-protobuf-project/mcp/plugin/cmd/protoc-gen-mcp@v1.7.5
```

## Use

The parameters are the same in every tool; [docs/parameters.md](docs/parameters.md)
lists them. `go_module` is required for Go.

```sh
# kiln: one -C service.KEY=VALUE for each parameter
kiln -I proto -I third_party --emit=service=gen -C service.go_module=example.com/gen/service proto

# protoc: one comma-separated string
protoc -I proto --service_out=gen --service_opt=go_module=example.com/gen/service proto/acme/directory/v1/directory.proto
```

`buf generate` runs it as a local plugin of `buf.gen.yaml`
([`buf.gen.example.yaml`](buf.gen.example.yaml) is a complete one; it generates
the repository's examples):

```yaml
plugins:
  - local: protoc-gen-service
    out: gen/service
    strategy: all                         # one run sees every service
    opt:
      - go_module=example.com/gen/service
```

`strict=VALUE` is refused: the schema rules of `strict=` are not available in the
kiln port yet (`service: strict=V: the schema rules of strict= are not available
in the kiln port yet; remove the strict parameter`). An absent or empty `strict=`
is as before. With `module=PREFIX`, a generated file outside the prefix is
refused, as protoc-gen-go refuses it.

[docs/getting-started.md](docs/getting-started.md) goes from nothing to a
running service in Go or Rust.

## Languages

Both languages generate the same model from the same protos: the same checks,
hooks, error reasons and refusals, so a Go and a Rust service built from one API
behave alike.

| | Go | Rust (`lang=rust`) |
| --- | --- | --- |
| Servers | grpc-go servers; `RegisterAll` serves them on gRPC, REST (grpc-gateway) and MCP through [runtime-go](https://github.com/the-protobuf-project/runtime-go)'s `HybridServer` | tonic services (`into_service()`); with `app=`, served on gRPC, REST and MCP through [runtime-rs](https://github.com/the-protobuf-project/runtime-rs)'s hybrid server |
| Handler model (default) | `<S>Handlers` struct of funcs | `<S>Handlers` builder |
| `store=true` | over protoc-gen-store's Go repositories (`repox`) | over protoc-gen-store's Rust repositories (`tpp-database`) |
| `cache=true` | protoc-gen-cache's list caches over the repositories | protoc-gen-cache's record and list caches over the repositories |
| Error reasons | `errors.svc.go` + a Markdown reference | `errors.rs` |
| Change feeds, record adapters | `feeds.svc.go`, `adapters.svc.go` over runtime-go `events` and `grpc/idempotency` | `feeds.rs`, `adapters.rs`, standalone |
| App shell (`app=<name>`) | config, telemetry, database, server, `cmd/<name>`; needs `store=true` | config, handlers, assembly, hybrid server, `run`; with or without `store=true` |

Where one language has something the other doesn't yet, its page ([Go](docs/go.md), [Rust](docs/rust.md)) says so.


## Editions

The plugin accepts proto2, proto3 and editions 2023 and 2024. Features
(field presence, enum type, repeated encoding, UTF-8 validation, message
encoding) are resolved per element from kiln, never from the syntax line. The
old plugin refused edition files, so the editions have cases of their own in
`protoc-gen-service/testdata` ([developing](docs/developing.md#the-baseline)).

## Two models: handlers (default) and `store=true`

By default a generated server is a **handler model**: every RPC is answered
by a handler the application registers (`<S>Handlers`, the request in and
the response out: a query of your database, a call to another service), and
the server runs each standard method's checks and hooks around it. Nothing
about persistence is generated, and no other plugin's output is needed. Every
language generates the same model.

`store=true` generates **repository-backed** servers instead: each standard
method persists through [protoc-gen-store]'s generated repositories (Go:
`<S>Repositories` over `repox`; Rust: runtime-rs's
`database::repository::Repository`). This is the output the examples use,
with the change feeds, store adapters and application shell built over those
repositories. `cache=true` (with `store=true`) also wires
[protoc-gen-cache]'s caches from `cache.v1` annotations; see
[Caching](docs/caching.md).

| | handler model (default) | `store=true` |
|---|---|---|
| Server | every RPC answered by a registered handler; a server with an RPC left unanswered is refused (`MissingHandlers`) | standard methods answered from the repositories; custom methods yours (Go: `WithLogic`; Rust: handlers) |
| Needs | Go: `go_module`; Rust: nothing more | protoc-gen-store's repository output; Go: `repository_module`; Rust: `rust_repository_module` |
| Feeds, store adapters | not generated (a warning names them) | generated |
| Go `app=` | refused: the Go shell builds over the repositories | generated |

<p align="center">
  <img src="docs/assets/two-models.svg" alt="A standard method runs the generated checks and your hooks, and is answered by a handler you register by default, or by protoc-gen-store's repositories with store=true." width="900">
</p>

The figure shows where the two models differ: what answers a standard method after the generated checks and hooks. A custom method skips both and goes straight to your code.


## The standard methods

Around every standard method's handler, in every language, the server runs:

| Method | Generated around the handler |
|---|---|
| Get, Purge | the name's shape |
| List | the parent's shape (AIP-159 `-` allowed), `ParentCheck`, `page_size` |
| Create | the id (AIP-122) and parent; the resource named, OUTPUT_ONLY cleared, REQUIRED checked; `ParentCheck`, `Validate`, `BeforeCreate`; `validate_only`; `AfterCreate` |
| Update | the name and `update_mask`; with the stored record (read through the service's own Get handler) its etag, the merge, IMMUTABLE and REQUIRED fields; `allow_missing`; `Validate`, `BeforeUpdate`; `validate_only`; `AfterUpdate`. The handler receives the record to write and the canonical mask, carrying the request's etag |
| Delete, Undelete | the name; with the stored record its etag and deleted state; `allow_missing`, `force`, `validate_only`; the before/after hooks |
| Custom (unary or streaming) | nothing: straight to its handler |

<p align="center">
  <img src="docs/assets/create-path.svg" alt="A Create call passes the generated checks and your hooks in a fixed order before its handler writes, and AfterCreate after it." width="900">
</p>

The figure shows the order of one row of the table, Create; a step applies when the request has its field or the resource has a parent.

An Update handler receives the merged record carrying the caller's etag and
the canonical mask; handlers that write enforce the etag in the write. The
standard outcomes are returned as errors (Go: `servicex.ErrNotFound`,
`ErrAlreadyExists`, `ErrConflict`, `ErrInvalidArgument`; Rust: a
`tonic::Status`), rendered with AIP-193 reasons.

With `store=true`, the repositories answer each method:

| Method | Generated behaviour |
|---|---|
| Get (131) | name shape (`MALFORMED_NAME`), repository Get, `NOT_FOUND` naming the resource. |
| List (132) | parent shape (AIP-159 `-` allowed), `ParentCheck` hook, `page_size`, `page_token`, `filter`, `order_by`, `show_deleted`, `read_mask` onto `repox.ListInput`. |
| Create (133) | `<resource>_id` (AIP-122, `INVALID_ID`; empty mints one), parent shape and `ParentCheck`, OUTPUT_ONLY fields cleared, REQUIRED fields checked together (`REQUIRED_FIELD`), `Validate`, `BeforeCreate`, `validate_only`, `ALREADY_EXISTS`, `AfterCreate`. |
| Update (134) | `update_mask` (`*`, absent = populated fields, JSON names; `UNKNOWN_MASK_PATH`, `NOTHING_TO_UPDATE`), IMMUTABLE fields (`IMMUTABLE_FIELD`), etag (`ABORTED`/`CONCURRENT_MODIFICATION`), `allow_missing` (creates), `validate_only` (previews), hooks. |
| Delete (135) | etag, `allow_missing`, `validate_only`, `force` passed to `BeforeDelete`; soft delete when the resource has an OUTPUT_ONLY `delete_time`; returns Empty or the soft-deleted resource. |
| Undelete (164) | etag, `validate_only`, `BeforeUndelete`; `ALREADY_EXISTS` when not deleted. |
| Purge | single-resource `Purge<R>(name)` returning Empty. AIP-165's Purge is a bulk LRO, so this is an extension; leave it out of AIP-linted APIs. |

protovalidate is not repeated here: the runtime runs it in front of every
surface (Go: runtime-go's `WithValidation`; Rust: the hybrid server's
buf.validate over the descriptors).


## The store

With `store=true` the servers persist through
[protoc-gen-store]'s repositories, so the names of databases, schemas, tables and
packages must be the store's. The plugin derives them from kiln's API graph; they
agree with protoc-gen-store v1.10.1 by construction and by test
([`agreement_test.go`](protoc-gen-service/internal/layout/agreement_test.go),
[`scripts/compile-with-store.sh`](scripts/compile-with-store.sh)); the Go
directory of a database is the store's too (`shop_db` is `repository/shopdb/...`).
Only `entity.v1` options are read. [docs/layout.md](docs/layout.md)
has the details and the config file.

## Bazel

The Bazel module `tpp_service` ([`MODULE.bazel`](MODULE.bazel)) gives the
plugin, the `service.v1` protos and the rule `service_compile`
([`defs.bzl`](protoc-gen-service/bazel/defs.bzl)), on Bazel 8.x and 9.x.
[`e2e/`](e2e) is the worked example. [docs/bazel.md](docs/bazel.md) says how to use it,
including the Go 1.27 SDK note (a consumer needs only the `bazel_dep`). The release is v0.9.0: the release candidate tag comes first,
and the Bazel registry entry of `tpp_service` 0.9.0 later.

## Differences from v0.8.0

What v0.9.0 does differently from v0.8.0, the release before the move to kiln.
The generated code below the file header is the same, except where an item says
otherwise.

1. **`strict=VALUE` is refused.** v0.8.0 applied the schema rules of `strict=` and
   failed a run that broke them (`protokit: strict: N schema problem(s):`). v0.9.0
   has no schema rules yet, and refuses the parameter rather than silently
   skipping them: `service: strict=V: the schema rules of strict= are not available in the kiln
   port yet; remove the strict parameter`, under kiln and under protoc. An absent
   or empty `strict=` is as before.
2. **kiln 0.4.2 or later is required, and checked**, under kiln and under protoc
   and buf. v0.8.0 needed no kiln and checked none. Now `service: this plugin
   needs kiln 0.4.2 or later, and found kiln X; upgrade kiln`. A source build
   (`0.0.0-dev`) and a pre-release of 0.4.2 are refused; a later pre-release
   passes. Without kiln the plugin stops with the text under [What it is](#what-it-is).
3. **`module=PREFIX` behaves as protoc-gen-go's.** A generated file outside the
   prefix is refused (`NAME: generated file does not match prefix "PREFIX"`),
   and the prefix is trimmed from the file names.
4. **The Go directory of a database follows protoc-gen-store**: the database name
   lowercased with underscores dropped, so `shop_db` is imported as
   `repository/shopdb/...`. v0.8.0 imported `repository/shop_db/...`, which did
   not compile with store's output; this is a bug fix. See
   [docs/layout.md](docs/layout.md).
5. **`plugin.yaml` declares `go >=1.27`** (it was `>=1.26`): the kiln ABI decodes
   with `encoding/json/v2`.
6. **`annotate_code=true` is accepted and validated but writes no `.go.meta`
   files.** v0.8.0 wrote them. Known difference; it is not restored yet.
7. **The file header changed.** The line `kiln` replaces `protoc vX`; the
   `annotations:` and `engine:` lines are gone; the TOML header reads
   `https://` where it read `https:#`. Nothing below the header changed.
8. **The texts for `paths=`, a bad `annotate_code` value and bad API levels**
   are v0.8.0's (same output, checked against the v0.8.0 binary).
9. **protokit's warnings on stderr are gone.** The plugin's own
   `protoc-gen-service: warning: ...` lines remain.
10. **The text for an unknown key of a layout config differs** in the Go type
    it names. For `config=PATH` with a file that has the key `bogus_key`,
    v0.9.0 writes `service: parse config PATH: yaml: unmarshal errors:` and, on
    the next line, `  line 1: field bogus_key not found in type config.Config`
    (v0.8.0 said `generator.Config`; for a key under `datasources` it now says
    `layout.DatasourceRule`, it said `entity.DatasourceRule`).
11. **The purge fallback looks in the plugin's own package only.** The old
    plugin also looked in the other packages of the request
    (`internal/spec/shape.go`).
12. **The committed examples and golden files changed in their headers only**
    (commits 662772c and 94f5a41): the header is the kiln plugin's; nothing
    below it changed. The one change below a header is the `shop_db` import
    of item 4 (`entity_options_store`).

## Documentation

| | |
|---|---|
| [Getting started](docs/getting-started.md) | dependencies, an AIP service, generating and serving it in Go and Rust, `store=true`, troubleshooting |
| [Parameters](docs/parameters.md) | every parameter of the plugin |
| [Annotations](docs/annotations.md) | the `service.v1` options and adapter roles |
| [Go](docs/go.md), [Rust](docs/rust.md) | what is generated, hooks, custom methods, the application shell, change feeds |
| [Caching](docs/caching.md) | `cache=true` |
| [The store's layout](docs/layout.md) | names that agree with protoc-gen-store, the config file, `bindings` |
| [Bazel](docs/bazel.md) | the module, `service_compile`, `e2e/` |
| [Developing](docs/developing.md) | the Justfile, the scripts, the baseline, adding a language, before releasing |

## License

Apache-2.0.

[protoc-gen-store]: https://github.com/the-protobuf-project/store
[protoc-gen-cache]: https://github.com/the-protobuf-project/cache
