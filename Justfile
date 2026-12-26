# Tasks for protoc-gen-service. Run "just" to list them.
# kiln must be on PATH at the version of .github/actions/setup-kiln.

plugin := "./protoc-gen-service"

default:
    @just --list

# Build the plugin into bin/ (not into the source directory).
build:
    go build -o bin/protoc-gen-service {{plugin}}

# Install the plugin into GOBIN.
install:
    go install {{plugin}}

# Format Go code.
fmt:
    gofmt -w .

# Fail when Go code is not formatted.
fmt-check:
    @test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: files above need formatting" >&2; exit 1; }

vet:
    go vet ./...

lint:
    golangci-lint run ./...

test:
    go test -race ./...

# Golden tests of the plugin, run by kiln.
plugin-test:
    kiln plugin test protoc-gen-service

# The protos compile and lint clean.
kiln-check:
    kiln -D warnings protobuf

# The protos break nothing against main.
against:
    kiln --against=origin/main protobuf

buf-lint:
    buf lint

# No hand-written file longer than 200 lines.
lines:
    scripts/check-lines.sh

# Compare the plugin's output with the recorded baseline.
baseline *ARGS: build
    scripts/diff-baseline.sh bin/protoc-gen-service {{ARGS}}

# same-output: PROTO_INCLUDE is a directory with google/api and buf/validate
# (default: bin/include, exported at the buf.lock commits when it is not there);
# WORK keeps the output (default: a temporary directory).

# The cases of protoc-gen-service/testdata write the same files under kiln, protoc and buf.
same-output *CASES: build
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -z "${PROTO_INCLUDE:-}" ]; then
        export PROTO_INCLUDE="{{justfile_directory()}}/bin/include"
        if [ ! -d "$PROTO_INCLUDE" ]; then
            buf export buf.build/googleapis/googleapis:c17df5b2beca46928cc87d5656bd5343 -o "$PROTO_INCLUDE"
            buf export buf.build/bufbuild/protovalidate:511051f7f4374c3ca873b53ae68a9288 -o "$PROTO_INCLUDE"
        fi
    fi
    export WORK="${WORK:-$(mktemp -d)}"
    scripts/same-output.sh bin/protoc-gen-service {{CASES}}

# Regenerate plugin/pb/servicepbv1 (needs protoc 37.0 on PATH).
generate:
    go generate ./plugin/pb/...

# Regenerate the Go examples (needs kiln, protoc-gen-store, protoc-gen-mcp and protoc-gen-go-grpc on PATH).
examples: build
    PATH="{{justfile_directory()}}/bin:$PATH" buf generate --template buf.gen.example.yaml

# The committed examples are what the plugins write now. The golden tests
# (plugin-test, baseline) ignore the header block, so only this catches a header
# that went stale (the Rust examples too, with rust-generate). Needs buf, kiln, protoc-gen-store (STORE_VERSION of
# .github/workflows/examples.yaml), protoc-gen-go-grpc and protoc-gen-mcp on PATH.
examples-check: examples rust-generate
    git diff --exit-code -- examples/generated/ || { echo "examples/generated is stale: run just examples, then commit" >&2; exit 1; }
    git diff --exit-code -- examples/rust/src/generated/ examples/rust-store/src/generated/ || { echo "the Rust examples are stale: run just rust-generate, then commit" >&2; exit 1; }

# Regenerate examples/rust and examples/rust-store src/generated with the plugin
# built from this tree (needs go, kiln and rustfmt on PATH).
rust-generate:
    scripts/rust-examples.sh

rust-examples:
    cargo test --locked --manifest-path examples/rust/Cargo.toml
    cargo test --locked --manifest-path examples/rust-store/Cargo.toml

# ANDROID_HOME is cleared, as in CI: a machine with the Android SDK would
# activate android_sdk_repository_extension, which breaks toolchain resolution
# on Bazel 8 and 9. USE_BAZEL_VERSION=8.x runs the tests on Bazel 8.

# Bazel tests in the root module and in e2e.
bazel-test:
    bazel test //... --repo_env=ANDROID_HOME= --test_output=errors
    cd e2e && bazel test //... --repo_env=ANDROID_HOME= --test_output=errors

# BUILD files are what gazelle writes.
gazelle-check:
    bazel run //:gazelle --repo_env=ANDROID_HOME= -- -mode=diff

# Stamp a release version into MODULE.bazel, before tagging.
set-version VERSION:
    scripts/set-version.sh {{VERSION}}

goreleaser-check:
    goreleaser check -f .github/release/goreleaser.yaml

actionlint:
    actionlint

# The fast checks.
check: fmt-check vet lines kiln-check against buf-lint plugin-test test examples-check
