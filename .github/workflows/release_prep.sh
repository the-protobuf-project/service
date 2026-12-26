#!/usr/bin/env bash
# Run by bazel-contrib's release_ruleset workflow (release.yaml) at the
# release tag, from the repository root, after the Bazel tests pass.
# release_ruleset runs this exact path, so it stays a shell script.
#
# Writes the source archive of the Bazel module tpp_service,
# tpp_service-<version>.tar.gz, which that workflow attests
# (tpp_service-<version>.tar.gz.intoto.jsonl) and attaches to the release, and
# prints the release notes on stdout.
#
# Usage: .github/workflows/release_prep.sh v0.9.0

set -euo pipefail

TAG="$1"
VERSION="${TAG#v}"
if [[ "$TAG" != v* || ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "release tag must look like v1.2.3, got '$TAG'" >&2
  exit 1
fi
REPO="${GITHUB_REPOSITORY:-the-protobuf-project/service}"
# A pre-release (v1.2.3-rc.1) is on GitHub and the BSR only: the cask and the
# Bazel Central Registry entry come with the release (release.yaml).
PRERELEASE=false
if [[ "$VERSION" == *-* ]]; then PRERELEASE=true; fi
PREFIX="tpp_service-$VERSION"
ARCHIVE="$PREFIX.tar.gz"

# The BCR rejects an archive whose MODULE.bazel names another version.
# (The verify job runs scripts/set-version.sh --check too.)
if ! grep -q "^    version = \"$VERSION\",$" MODULE.bazel; then
  echo "MODULE.bazel does not name version $VERSION; run scripts/set-version.sh first" >&2
  exit 1
fi

# What the module needs, as it is at the tag, and nothing else: go.mod and
# go.sum (go_deps reads them), the protos, the plugin with the templates it
# embeds (internal/gotemplates), e2e, and plugin.yaml with plugin_test.go (the
# root BUILD.bazel's service_test names both, so without them `bazel build //...`
# in the archive fails). Not the old plugin (plugin/), not the examples. git
# archive leaves out what is not committed.
git archive --format=tar --prefix="$PREFIX/" HEAD -- \
  MODULE.bazel REPO.bazel BUILD.bazel .bazelignore .bazelrc .bazelversion \
  go.mod go.sum doc.go plugin.yaml plugin_test.go LICENSE NOTICE protobuf/service internal/gotemplates \
  protoc-gen-service e2e \
  | gzip -n > "$ARCHIVE"
sha256sum "$ARCHIVE" > "$ARCHIVE.sha256"

cat <<EOF
## service $TAG

\`protoc-gen-service\` is a kiln plugin that generates the AIP
standard-method service layer (AIP-131..135, AIP-164) over
[protoc-gen-store]'s repositories: a gRPC server per service with a hooks
interface for business logic, the registration of every server, gateway and
MCP binding with runtime-go's HybridServer, change feeds and store adapters
for runtime-go's events and idempotency packages, error reasons declared in
proto (AIP-193), and the same in Rust. It reads kiln's API graph; under
protoc and buf it runs kiln, so kiln must be installed or \`KILN\` must name
it.

### Install

EOF
if ! $PRERELEASE; then
  cat <<'EOF'
Homebrew (installs kiln as well):

```sh
brew install the-protobuf-project/tap/protoc-gen-service
```

EOF
fi
cat <<EOF
Go:

\`\`\`sh
go install github.com/the-protobuf-project/service/protoc-gen-service@$TAG
\`\`\`

Or download a binary for your platform below.

### Use

It runs after protoc-gen-store's repository target, with
\`strategy: all\`; \`repository_module\` is that target's \`go_module\`:

\`\`\`yaml
plugins:
  - local: protoc-gen-service
    out: gen/service
    strategy: all
    opt:
      - go_module=github.com/me/gen/service
      - repository_module=github.com/me/gen/repository
      - config=store.yaml
\`\`\`

### Proto options

The service.v1 options are on the Buf Schema Registry as
\`buf.build/the-protobuf-project/service:$TAG\`.

### Bazel

EOF
if $PRERELEASE; then
  cat <<'EOF'
This is a pre-release: `tpp_service` is not on the Bazel Central Registry
yet. The source archive attached below is the module; use it with an
`archive_override`.
EOF
else
  cat <<EOF
\`tpp_service\` on the Bazel Central Registry:

\`\`\`starlark
bazel_dep(name = "tpp_service", version = "$VERSION")
\`\`\`
EOF
fi
cat <<EOF

| Target | What it is |
| - | - |
| \`@tpp_service//protoc-gen-service\` | the plugin |
| \`@tpp_service//protoc-gen-service/bazel:kiln\` | the kiln the plugin runs |
| \`@tpp_service//protoc-gen-service/bazel:defs.bzl\` | \`service_compile\` |
| \`@tpp_service//protobuf/service/v1:servicepbv1_proto\` | the service.v1 options |
| \`@tpp_service//protobuf/service/v1:servicepbv1_go_proto\` | their Go code |

The archive carries SLSA build provenance (\`$ARCHIVE.intoto.jsonl\`):

\`\`\`sh
gh attestation verify $ARCHIVE --repo $REPO --signer-repo bazel-contrib/.github
\`\`\`

[protoc-gen-store]: https://github.com/the-protobuf-project/store
EOF
