# Developing

protoc-gen-service is a kiln plugin written in Go 1.27 on
`github.com/the-protobuf-project/kiln/abi/go`. The program is
[`protoc-gen-service/servicecmd`](../protoc-gen-service/servicecmd); both
`protoc-gen-service/` and `plugin/cmd/protoc-gen-service/` hold a small `main`
that calls it, so `go install` works at either path. The tests need kiln, at
the version of [`.github/actions/setup-kiln`](../.github/actions/setup-kiln)
(the same version as `abi/go` in `go.mod` and `tpp_kiln.abi` in `MODULE.bazel`).
The plugin refuses an older kiln, and `plugin.yaml` declares `go >=1.27`.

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
| `examples-check` | regenerate the Go examples with `buf` and the Rust ones with `scripts/rust-examples.sh`, then `git diff` must be empty: it catches a stale header the golden tests ignore |
| `rust-generate` | regenerate `examples/rust` and `examples/rust-store` `src/generated` with `scripts/rust-examples.sh` |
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

`diff-baseline.sh` run with the OLD (v0.8.0) binary is expected to report as not
ok the 8 editions cases (`editions2023_*`, `editions2024_*`; the old plugin
cannot run them) and `entity_options_store` (the `shopdb` fix, see
[layout.md](layout.md)).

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

<p align="center">
  <img src="assets/acme-tables.svg" alt="The ten tables protoc-gen-store generates for the acme examples, in five schemas, with an arrow from each foreign key to the table it references." width="900">
</p>

The figure shows the database of the Go examples; protoc-gen-store writes the same relations, with their columns, into [`examples/generated/gorm/acme/README.md`](../examples/generated/gorm/acme/README.md).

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

- **The wording of the header of generated files.** It is decided: the header
  is written by `abi/go/header` (`header.SetTool`, `header.SetProject` in
  `servicecmd/main.go`), and the golden headers were updated to the kiln
  plugin's header (header lines only, commit 94f5a41). `kiln plugin test`, which
  compares whole files with the header, passes on all 60 cases.
- **The version.** The release is v0.9.0 (Bazel module `tpp_service` 0.9.0). A
  release candidate tag comes first; the Bazel registry entry comes later.
  [`scripts/set-version.sh`](../scripts/set-version.sh) stamps the release
  version into `MODULE.bazel` before the tag. Users now need kiln 0.4.2 or later
  (the plugin checks it, `servicecmd/kilnversion.go`).
- **The version in the header.** A build made in a VCS checkout is a
  development build and says `dev`, on a release tag too: Go would stamp the
  tag (or a pseudo-version, or `+dirty`), and the golden files, which say
  `dev`, would then differ with the checkout. Only a release names a version:
  goreleaser's `-ldflags "-X main.version=..."`, or a module version without
  VCS settings (`go install MODULE/protoc-gen-service@vX.Y.Z`). The rule is
  `releaseVersion` in `servicecmd/version.go`.
- **The differences.** [the known differences](../README.md#differences-from-v080)
  lists what the release does differently; keep it current.
- **kiln.** `setup-kiln`, `go.mod` and `MODULE.bazel` pin one kiln version
  (0.4.4 today); move them together.
