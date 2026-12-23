# Developing

protoc-gen-service is a kiln plugin written in Go 1.27 on
`github.com/the-protobuf-project/kiln/abi/go`. The program is
[`protoc-gen-service/servicecmd`](../protoc-gen-service/servicecmd); both
`protoc-gen-service/` and `plugin/cmd/protoc-gen-service/` hold a small `main`
that calls it, so `go install` works at either path. The tests need kiln, at
the version of [`.github/actions/setup-kiln`](../.github/actions/setup-kiln)
(the same version as `abi/go` in `go.mod` and `tpp_kiln.abi` in `MODULE.bazel`).

## Justfile

Run `just` to list the recipes. The ones to know (quoted from the
[`Justfile`](../Justfile)):

| Recipe | |
|---|---|
| `build` | build the plugin into `bin/` |
| `install` | `go install` the plugin into `GOBIN` |
| `test` | `go test -race ./...` |
| `plugin-test` | `kiln plugin test protoc-gen-service`: the golden tests, run by kiln |
| `kiln-check` | `kiln -D warnings protobuf`: the `service.v1` protos compile and lint clean |
| `against` | `kiln --against=origin/main protobuf`: they break nothing |
| `buf-lint` | `buf lint` |
| `lines` | `scripts/check-lines.sh` |
| `baseline` | compare the plugin's output with the recorded baseline |
| `same-output` | the cases write the same files under kiln, protoc and buf |
| `examples` | regenerate the Go examples (needs kiln, protoc-gen-store, protoc-gen-mcp and protoc-gen-go-grpc on `PATH`) |
| `rust-examples` | `cargo test` of `examples/rust` and `examples/rust-store` |
| `bazel-test`, `gazelle-check` | see [bazel.md](bazel.md) |
| `generate` | regenerate `plugin/pb/servicepbv1` (needs protoc 37.0) |
| `check` | the fast checks: format, vet, line limit, kiln-check, against, buf-lint, plugin-test, test |

## Scripts

All are in [`scripts/`](../scripts); each starts with a comment that says what
it needs.

| Script | What it does |
|---|---|
| [`diff-baseline.sh`](../scripts/diff-baseline.sh) `PLUGIN [CASE...]` | runs the plugin under protoc on each case and compares what it writes with the case's `golden/`, ignoring only the comment block at the top of each file (the file header) |
| [`same-output.sh`](../scripts/same-output.sh) `PLUGIN [CASE...]` | runs each case under kiln, protoc and buf and compares the three trees byte for byte, header included; a case with `store=true` is skipped. Needs `WORK` and `PROTO_INCLUDE` |
| [`compile-with-store.sh`](../scripts/compile-with-store.sh) `PLUGIN [CASE...]` | compiles the output of the plugin together with the frozen output of protoc-gen-store v1.10.1, for each Go case with `store=true` ([layout.md](layout.md)) |
| [`check-lines.sh`](../scripts/check-lines.sh) | fails when a hand-written Go, Starlark, shell or workflow file passes 200 lines |

`PROTO_INCLUDE` is a directory with `google/api` and `buf/validate`; the Justfile
exports them at the commits of `buf.lock` when it is not set.

## The baseline

[`protoc-gen-service/testdata`](../protoc-gen-service/testdata) holds the
cases. A case is `NAME/proto` (every `.proto` in it is generated), `NAME/params`
(one line, the whole parameter string), `NAME/golden` (the expected tree) and
optionally `NAME/imports` (protos that can be imported but are not generated).
Names that start with `_` are not cases: `_baseline` records how the baseline
was captured ([`PROVENANCE`](../protoc-gen-service/testdata/_baseline/PROVENANCE)),
`_errors` holds the refusals, `_features` the edition protos.

The goldens are what the plugin wrote before the move to kiln (the old plugin, built on protokit, with store
v1.10.1; commit `f7f270e`), below the file header. The output must stay
byte-identical to them below the header. A golden file is never regenerated or
edited to make a test pass.

The old plugin refused edition files, so the editions cases
(`editions2023_*`, `editions2024_*`) are re-spellings of proto2 and proto3 cases,
with the goldens of those; `TestEditionsResolveAsTheirMirror` checks that every
element resolves the same way. See
[`_baseline/EDITIONS`](../protoc-gen-service/testdata/_baseline/EDITIONS).

## The examples

[`examples/`](../examples) compile everything the plugins generate and run the
servers, feeds and adapters on PostgreSQL
(`SERVICE_TEST_DSN=... go test ./integration/...` in `examples/`), against
runtime-go's `main`. The Rust examples build and test with Cargo
(`just rust-examples`). CI is in [`.github/workflows/`](../.github/workflows).

## Adding a language

A language renders the same model: which methods are standard, the checks and
hooks around each, the error reasons and the refusals are decided once, before
any language's templates run. A new language is done when:

- it generates the handler model and `store=true` with the same checks, hooks,
  reasons and refusals as the others, held by the shared golden cases;
- `store=true` binds protoc-gen-store's repositories for that language, so it
  shares a database with the others;
- it has a compiled example CI builds and tests, as `examples/rust` and
  `examples/rust-store` are for Rust;
- it has a section of its own in [getting-started.md](getting-started.md) and a
  page in this directory.

## Before releasing

- **The `archive_override` of `tpp_kiln.abi`.** `MODULE.bazel` and
  `e2e/MODULE.bazel` each hold a TEMPORARY `archive_override` for `tpp_kiln.abi`
  0.4.1, until bazelbuild/bazel-central-registry#12561 merges. Remove both
  then. Until then the BCR presubmit of `tpp_service` cannot pass
  ([`.bcr/presubmit.yml`](../.bcr/presubmit.yml) says so).
- **The wording of the header of generated files.** It is undecided. The header
  is written by `abi/go/header` (`header.SetTool`, `header.SetProject` in
  `servicecmd/main.go`); the goldens are compared below it, so changing the
  wording changes no golden. Decide it before a release stamps it into every
  user's generated code.
- **The version.** [`scripts/set-version.sh`](../scripts/set-version.sh)
  stamps the release version into `MODULE.bazel` before the tag. Users now need
  kiln, which is a reason to choose the number with care; it is not chosen here.
- **kiln.** `setup-kiln`, `go.mod` and `MODULE.bazel` pin one kiln version
  (0.4.1 today); move them together.
