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

# Regenerate the Go examples.
examples:
    buf generate --template buf.gen.example.yaml

rust-examples:
    cargo test --locked --manifest-path examples/rust/Cargo.toml
    cargo test --locked --manifest-path examples/rust-store/Cargo.toml

# Bazel tests in the root module and in e2e.
bazel-test:
    bazel test //...
    cd e2e && bazel test //...

# BUILD files are what gazelle writes.
gazelle-check:
    bazel run //:gazelle -- -mode=diff

goreleaser-check:
    goreleaser check -f .github/release/goreleaser.yaml

actionlint:
    actionlint

# The fast checks.
check: fmt-check vet lines kiln-check against buf-lint plugin-test test
