# Bazel

protoc-gen-service is a Bazel module, `tpp_service` ([`MODULE.bazel`](../MODULE.bazel)),
for Bazel 8.x and 9.x (`.bazelversion` pins 9; CI runs both). It gives you:

| Target | |
|---|---|
| `@tpp_service//protoc-gen-service` | the plugin (`go_binary`) |
| `@tpp_service//protoc-gen-service/bazel:kiln` | the kiln release binary the plugin runs, pinned by sha256 |
| `@tpp_service//protoc-gen-service/bazel:defs.bzl` | the rule `service_compile` |
| `@tpp_service//protobuf/service/v1:servicepbv1_proto` | the `service.v1` options as a `proto_library` |
| `@tpp_service//protobuf/service/v1:servicepbv1_go_proto` | their Go code, package `github.com/the-protobuf-project/service/plugin/pb/servicepbv1` |

kiln is not in the Bazel Central Registry, so the module pins its release
binaries (`KILN_VERSION` and `KILN_SHA256` in `MODULE.bazel`, taken from the
release's `SHA256SUMS`). The plugin helpers come from the registry module
`tpp_kiln.abi`.

## service_compile

`service_compile` runs protoc with the plugin on the direct sources of a
`proto_library` as a build action, and declares the files the plugin writes.

| Attribute | |
|---|---|
| `proto` | the `proto_library` (required) |
| `params` | the parameter string, as protoc takes it, e.g. `"go_module=example.com/gen,store=true"` |
| `outs` | every file the plugin writes, relative to the package of the target (required); the action fails when one is missing |
| `plugin`, `protoc`, `kiln` | default to the plugin, `@protobuf//:protoc` and the pinned kiln |

The action sets `KILN` to the pinned kiln and `KILN_PLUGIN_CACHE=off`: an
action may not write outside its outputs.

## Worked example

[`e2e/`](../e2e) is a module that depends on `tpp_service` as a user would.
Its [`BUILD.bazel`](../e2e/BUILD.bazel) has a `proto_library` that imports a
`service.v1` option, a `go_test` that reads the option from Go, a
`service_compile` that runs the plugin, and a golden test of what it wrote:

```starlark
load("@tpp_service//protoc-gen-service/bazel:defs.bzl", "service_compile")

service_compile(
    name = "shop_service",
    outs = [
        "shop/v1/shopv1svc/register.svc.go",
        "shop/v1/shopv1svc/shop_service.svc.go",
    ],
    params = "go_module=example.com/shop/service",
    proto = ":shop_proto",
)
```

(Quoted from `e2e/BUILD.bazel`.) The BCR presubmit
([`.bcr/presubmit.yml`](../.bcr/presubmit.yml)) builds the plugin and the
protos and runs `e2e` on debian13, ubuntu2204, macos and macos_arm64, with
Bazel 8.x and 9.x.

## Using it from your module

```starlark
bazel_dep(name = "tpp_service", version = "0.9.0")  # once the registry entry is published

# Also needed, see below: the temporary tpp_kiln.abi override, and the Go SDK rule.
```

Two things the module needs today:

- **A TEMPORARY `archive_override` of `tpp_kiln.abi` 0.4.2.** That module is not
  in the registry yet (bazelbuild/bazel-central-registry#12593 is open). An
  override applies only in the root module, so the module that depends on
  `tpp_service` needs the same one until the pull request merges: copy it from
  [`e2e/MODULE.bazel`](../e2e/MODULE.bazel). The same holds for the BCR
  presubmit of `tpp_service` itself, which cannot pass before then.
- **The Go SDK: nothing, unless you declare one.** The plugin needs Go 1.27, and
  `tpp_kiln.abi` 0.4.2 declares a Go 1.27 SDK of its own
  (the-protobuf-project/kiln#79), but rules_go's default (1.26) is registered
  before it whenever rules_go comes earlier in the module order, so that SDK
  alone does not help a module that depends on `tpp_service` or lists
  `rules_go` itself (measured on Bazel 8.x and 9.x: `encoding/json/v2` not
  found). `tpp_service` registers 1.27.5 itself (not as
  a dev dependency), so a module whose `MODULE.bazel` has only the
  `bazel_dep` above, and declares no Go SDK, builds on Bazel 8.x and 9.x. A
  module that declares its own SDK must make it 1.27 or newer: it is
  registered first and wins.

A machine with the Android SDK activates
`android_sdk_repository_extension`, which breaks toolchain resolution on
Bazel 8 and 9: the Justfile and CI pass `--repo_env=ANDROID_HOME=`.

## Running the tests

```sh
just bazel-test        # bazel test //... in the root and in e2e
just gazelle-check     # BUILD files are what gazelle writes
USE_BAZEL_VERSION=8.x just bazel-test
```
