# Getting started

From nothing to a running service in Go or Rust, in the default handler model.
Install the plugin and kiln first ([README](../README.md#install)); the steps
below assume `protoc-gen-service --version` and `kiln --version` both answer.

**You need:** [buf](https://buf.build/docs/installation) (or `protoc`), kiln
0.4.2 or newer, and your language's toolchain. Go is **not** required unless
you generate Go; for Rust, `rustfmt` must be on the generator's `PATH`
(`rustup component add rustfmt`), since generation formats and parses every
Rust file it writes. Under `buf generate` and `protoc` the plugin runs kiln
itself, so kiln must be reachable from the process that runs the plugin. The
plugin checks the version in both cases and refuses a kiln older than 0.4.2.
Parameters the kiln port does not support are refused: `strict=VALUE` (remove
it); see [the known differences](../README.md#differences-from-v080).

## 1. Add the dependencies

```yaml
# buf.yaml
version: v2
modules:
  - path: proto
deps:
  - buf.build/googleapis/googleapis          # google.api.resource, http, field_behavior
  - buf.build/bufbuild/protovalidate         # buf.validate, if your protos use it
  - buf.build/the-protobuf-project/service   # service.v1: only for the optional options
```

```sh
buf dep update
```

## 2. Write an AIP service

Any AIP-conforming service works as it is; no annotation is required. A
resource and its standard methods:

```proto
// proto/acme/directory/v1/directory.proto
syntax = "proto3";
package acme.directory.v1;

import "google/api/annotations.proto";
import "google/api/client.proto";
import "google/api/field_behavior.proto";
import "google/api/resource.proto";
import "google/protobuf/empty.proto";
import "google/protobuf/field_mask.proto";
import "google/protobuf/timestamp.proto";

service Organizations {
  option (google.api.default_host) = "directory.acme.example";

  rpc GetOrganization(GetOrganizationRequest) returns (Organization) {
    option (google.api.http) = {get: "/v1/{name=organizations/*}"};
  }
  rpc ListOrganizations(ListOrganizationsRequest) returns (ListOrganizationsResponse) {
    option (google.api.http) = {get: "/v1/organizations"};
  }
  rpc CreateOrganization(CreateOrganizationRequest) returns (Organization) {
    option (google.api.http) = {post: "/v1/organizations" body: "organization"};
  }
  rpc UpdateOrganization(UpdateOrganizationRequest) returns (Organization) {
    option (google.api.http) = {patch: "/v1/{organization.name=organizations/*}" body: "organization"};
  }
  rpc DeleteOrganization(DeleteOrganizationRequest) returns (google.protobuf.Empty) {
    option (google.api.http) = {delete: "/v1/{name=organizations/*}"};
  }
}

message Organization {
  option (google.api.resource) = {
    type: "directory.acme.example/Organization"
    pattern: "organizations/{organization}"
    singular: "organization"
    plural: "organizations"
  };
  string name = 1 [(google.api.field_behavior) = IDENTIFIER];
  string display_name = 2 [(google.api.field_behavior) = REQUIRED];
  string registration = 3 [(google.api.field_behavior) = IMMUTABLE];
  google.protobuf.Timestamp create_time = 4 [(google.api.field_behavior) = OUTPUT_ONLY];
  google.protobuf.Timestamp update_time = 5 [(google.api.field_behavior) = OUTPUT_ONLY];
  string etag = 6 [(google.api.field_behavior) = OUTPUT_ONLY];
}

message GetOrganizationRequest {
  string name = 1 [
    (google.api.field_behavior) = REQUIRED,
    (google.api.resource_reference).type = "directory.acme.example/Organization"
  ];
}

message ListOrganizationsRequest {
  int32 page_size = 1 [(google.api.field_behavior) = OPTIONAL];
  string page_token = 2 [(google.api.field_behavior) = OPTIONAL];
  string filter = 3 [(google.api.field_behavior) = OPTIONAL];
  string order_by = 4 [(google.api.field_behavior) = OPTIONAL];
}

message ListOrganizationsResponse {
  repeated Organization organizations = 1;
  string next_page_token = 2;
}

message CreateOrganizationRequest {
  Organization organization = 1 [(google.api.field_behavior) = REQUIRED];
  string organization_id = 2 [(google.api.field_behavior) = OPTIONAL]; // empty mints one
  bool validate_only = 3 [(google.api.field_behavior) = OPTIONAL];
}

message UpdateOrganizationRequest {
  Organization organization = 1 [(google.api.field_behavior) = REQUIRED];
  google.protobuf.FieldMask update_mask = 2 [(google.api.field_behavior) = OPTIONAL];
  bool allow_missing = 3 [(google.api.field_behavior) = OPTIONAL];
  bool validate_only = 4 [(google.api.field_behavior) = OPTIONAL];
}

message DeleteOrganizationRequest {
  string name = 1 [
    (google.api.field_behavior) = REQUIRED,
    (google.api.resource_reference).type = "directory.acme.example/Organization"
  ];
  string etag = 2 [(google.api.field_behavior) = OPTIONAL];
  bool allow_missing = 3 [(google.api.field_behavior) = OPTIONAL];
  bool validate_only = 4 [(google.api.field_behavior) = OPTIONAL];
}
```

[`examples/proto/acme/directory/v1/directory.proto`](../examples/proto/acme/directory/v1/directory.proto)
is this service with Undelete, soft delete, validation and a nested resource.

## 3. Generate and serve it

> [!NOTE]
> protoc asks every plugin for a Go import path, even when nothing it writes is
> Go. The templates below supply one with buf's
> [managed mode](https://buf.build/docs/generate/managed-mode/)
> (`go_package_prefix`), so your protos need no `option go_package`; for Rust
> the value is never used.

<a id="go-setup"></a>
### Go

The messages, gRPC stubs, REST gateway and MCP bindings come from their own
plugins; protoc-gen-service writes the servers over them.

```yaml
# buf.gen.yaml
version: v2
managed:
  enabled: true
  override:
    - file_option: go_package_prefix
      value: example.com/app/gen/go
  disable:
    - module: buf.build/googleapis/googleapis
    - module: buf.build/bufbuild/protovalidate
inputs:
  - directory: proto
plugins:
  - remote: buf.build/protocolbuffers/go:v1.36.11
    out: gen/go
    opt: module=example.com/app/gen/go
  - local: protoc-gen-go-grpc
    out: gen/go
    opt: module=example.com/app/gen/go
  - remote: buf.build/grpc-ecosystem/gateway:v2.27.4
    out: gen/go
    opt: module=example.com/app/gen/go
  - local: protoc-gen-mcp
    out: gen/go
    opt: [lang=go, module=example.com/app/gen/go]
  - local: protoc-gen-service
    out: gen/service
    strategy: all                         # one run sees every service
    opt:
      - go_module=example.com/app/gen/service
```

```sh
buf generate
# runtime-go is consumed at main. Require the grpc module's siblings at main
# too: grpc's go.mod pins older ones that only its own workspace replaces.
go get github.com/the-protobuf-project/runtime-go/grpc@main \
  github.com/the-protobuf-project/runtime-go/observability@main \
  github.com/the-protobuf-project/runtime-go/telemetry@main \
  github.com/the-protobuf-project/runtime-go/agents@main
go mod tidy
```

Register a handler per RPC and serve:

```go
import (
    directoryv1 "example.com/app/gen/go/acme/directory/v1"
    "example.com/app/gen/service/acme/directory/v1/directoryv1svc"
    "github.com/the-protobuf-project/runtime-go/grpc"
    "github.com/the-protobuf-project/runtime-go/grpc/options"
    "github.com/the-protobuf-project/runtime-go/grpc/servicex"
)

srv, err := directoryv1svc.NewOrganizationsServer(directoryv1svc.OrganizationsHandlers{
    GetOrganization: func(ctx context.Context, req *directoryv1.GetOrganizationRequest) (*directoryv1.Organization, error) {
        return db.Get(ctx, req.GetName()) // servicex.ErrNotFound when there is none
    },
    // ... one per RPC; a missing one is refused, naming it
}, directoryv1svc.NopOrganizationsHooks{})
if err != nil {
    log.Fatal(err)
}

hs := grpc.NewHybridServer(options.Options{
    ServiceName: "directory",
    GRPC:        options.GRPCOptions{Port: 9090},
    HTTP:        options.HTTPOptions{Port: 8080},
    EnableHTTP:  true,
    EnableMCP:   true,
}, append(directoryv1svc.RegisterAll(directoryv1svc.Servers{Organizations: srv}),
    grpc.WithValidation())...) // protovalidate in front of gRPC, REST and MCP
log.Fatal(hs.Start())
```

Next: [Go](go.md) covers hooks, custom methods and the application shell.

<a id="rust-setup"></a>
### Rust

protoc-gen-service writes the tonic service implementations over runtime-rs's
`grpc::servicex`; the prost messages and tonic bindings come from
`tonic-prost-build` in your `build.rs`.

```yaml
# buf.gen.yaml
version: v2
managed:
  enabled: true
  override:
    - file_option: go_package_prefix
      value: example.com/unused             # see the note above
  disable:
    - module: buf.build/googleapis/googleapis
    - module: buf.build/bufbuild/protovalidate
inputs:
  - directory: proto
plugins:
  - local: protoc-gen-service
    out: src/service
    strategy: all
    opt:
      - lang=rust
```

```sh
buf generate
buf build proto --exclude-source-info -o descriptor.binpb
```

```toml
[dependencies]
# The servicex runtime the generated services build on, without the hybrid
# server (default-features = false). Add features = ["servicex-store"] for
# store=true, or drop default-features = false to serve REST and MCP too.
grpc = { package = "tpp-grpc", git = "https://github.com/the-protobuf-project/runtime-rs", branch = "main", default-features = false }
tonic = "0.14"
tonic-prost = "0.14"
prost = "0.14"
prost-types = "0.14"
prost-reflect = { version = "0.16", features = ["serde"] }
tokio = { version = "1", features = ["macros", "rt-multi-thread"] }

[build-dependencies]
prost = "0.14"
prost-types = "0.14"
tonic-prost-build = "0.14"
```

```rust
// build.rs
use prost::Message;

fn main() {
    println!("cargo:rerun-if-changed=descriptor.binpb");
    let set = prost_types::FileDescriptorSet::decode(std::fs::read("descriptor.binpb").unwrap().as_slice()).unwrap();
    tonic_prost_build::configure()
        // buf.validate's rules are read from the descriptors at run time.
        .extern_path(".buf.validate", "::protovalidate_rules_unused")
        .include_file("proto.rs") // one module tree, nested by proto package
        .compile_fds(set)
        .unwrap();
}
```

```rust
// src/lib.rs: the messages at crate::pb, the services at crate::service
pub mod pb {
    include!(concat!(env!("OUT_DIR"), "/proto.rs"));
}

#[path = "service/mod.rs"]
pub mod service;

pub static DESCRIPTORS: &[u8] = include_bytes!("../descriptor.binpb");
```

Register a handler per RPC and serve:

```rust
use my_app::pb::acme::directory::v1 as pb;
use my_app::service::{acme::directory::v1 as ds, servicex};

let pool = prost_reflect::DescriptorPool::decode(my_app::DESCRIPTORS)?;
let handlers = ds::OrganizationsHandlers::default()
    .get_organization(|_ctx, req: pb::GetOrganizationRequest| async move { db.get(&req.name).await })
    // ... one per RPC; a Delete handler returns Ok(())
    ;
let server = ds::OrganizationsServer::new(servicex::Options::new(pool), handlers)?; // refuses a missing handler
tonic::transport::Server::builder()
    .add_service(server.into_service())
    .serve("127.0.0.1:9090".parse()?)
    .await?;
```

For REST and MCP beside gRPC, generate the application shell (`app=<name>`):
see [Rust](rust.md). Next: [Rust](rust.md) covers the layout, hooks and the shell.

## 4. Persist through protoc-gen-store (`store=true`)

`store=true` answers every standard method from
[protoc-gen-store]'s generated repositories instead of your handlers; custom
methods stay yours. Run protoc-gen-store beside this plugin (and
[protoc-gen-cache] for `cache=true`), with the repositories of your language:

| | Go | Rust |
| --- | --- | --- |
| protoc-gen-store | `target=gorm` + `target=repository` ([setup](https://github.com/the-protobuf-project/store#go-setup)) | `lang=rust target=repository` into `src/repository` ([setup](https://github.com/the-protobuf-project/store#rust-setup)) |
| protoc-gen-service | `store=true`, `repository_module=<store's repository go_module>` | `lang=rust`, `store=true` (`rust_repository_module`, default `crate::repository`) |
| Complete example | [`buf.gen.example.yaml`](../buf.gen.example.yaml), [`examples/`](../examples) | [`examples/rust-store`](../examples/rust-store) |

Both examples are built and tested in CI.

<p align="center">
  <img src="assets/examples-plugins.svg" alt="One buf generate over examples/proto runs the Go, MCP, store and service plugins; the service output imports the repositories, which import the GORM models." width="900">
</p>

The figure shows the Go example's run, [`buf.gen.example.yaml`](../buf.gen.example.yaml): which plugin writes which directory.

## Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `protoc-gen-service: program not found or is not executable` | The binary isn't on `PATH`. Check `protoc-gen-service --version`. |
| `acme/x.proto has no Go import path: give the file a go_package option, or the plugin the parameter Macme/x.proto=IMPORT_PATH` | Add the `managed:` block from the templates above, set `option go_package`, or pass the `M` parameter. |
| `this plugin reads the API graph and facts from kiln, which is not installed: install it ("brew install --cask the-protobuf-project/tap/kiln", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path` | kiln is not on `PATH` for the process that runs the plugin. Install kiln ([README](../README.md#install)) or set `KILN`. |
| `this plugin needs kiln 0.4.2 or later, and found kiln X; upgrade kiln` | The kiln the plugin found is older than 0.4.2, or is a source build (`0.0.0-dev`) or a pre-release of 0.4.2. Upgrade kiln, or point `KILN` at a release. |
| `strict=V: the schema rules of strict= are not available in the kiln port yet; remove the strict parameter` | Remove `strict` from the parameters. |
| `NAME: generated file does not match prefix "PREFIX"` | `module=` names a prefix a generated file does not start with. Fix `module=`, as with protoc-gen-go. |
| Go: `New<S>Server` returns `servicex.MissingHandlers` / Rust: `new` returns `MissingHandlers` | An RPC has no handler. The error lists them; register each (a server never starts with an RPC nothing answers). |
| Go: `c.Tracer undefined (type *observability.Client …)` building runtime-go/grpc | runtime-go's siblings resolved to old versions. Require them at `main` (step 3, Go). |
| Go: `undefined: directoryv1.RegisterOrganizationsHandlerFromEndpoint` or `ServeOrganizationsMCP` | The gateway or MCP plugin didn't run. Add it, or turn the surface off with `gateway=false` / `mcp=false`. |
| Rust: generation fails with `rustfmt failed (install with rustup component add rustfmt)` | Install it on the generator's `PATH`: `rustup component add rustfmt`. |
| Rust: `unresolved import crate::pb::…` | The prost messages aren't at `crate::pb`, nested by package. Use `include_file("proto.rs")` as above, or set `rust_proto_module`. |
| A method you expected to be standard stays custom | It doesn't match AIP-131..135/164 by name and shape (request fields, response type, `google.api.resource`). The generated server leaves it to your code. |
| `app=` refused (Go) | The Go shell builds over the repositories: add `store=true`. |
| Generation fails naming a `datasources:` schema or binding template | Two imports would declare one name; set the named setting to separate them (imports are never aliased). |

[protoc-gen-store]: https://github.com/the-protobuf-project/store
[protoc-gen-cache]: https://github.com/the-protobuf-project/cache
