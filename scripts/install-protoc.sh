#!/usr/bin/env bash
# Installs protoc (linux x86_64) from its release, checked against a sha256,
# and puts it on PATH of the rest of a GitHub Actions job.
#
#   scripts/install-protoc.sh            the version below
#   scripts/install-protoc.sh 37.0 SHA   another version and the sha256 of its
#                                        protoc-VERSION-linux-x86_64.zip
#
# The default is the version that wrote the headers of plugin/pb/servicepbv1
# (go generate ./plugin/pb/... shows a different protoc as a diff of one line)
# and the version of the protobuf module in MODULE.bazel. The sha256 is the one
# of the file at https://github.com/protocolbuffers/protobuf/releases/tag/v37.0.

set -euo pipefail

version="${1:-37.0}"
want="${2:-afa8f4004b4c8f446c03359258f6819d57bf061e6a92d5d52b42949a28c6ba88}"
dir="${RUNNER_TEMP:?RUNNER_TEMP is not set: this script is for GitHub Actions}"

curl -fsSL -o "$dir/protoc.zip" \
  "https://github.com/protocolbuffers/protobuf/releases/download/v$version/protoc-$version-linux-x86_64.zip"
echo "$want  $dir/protoc.zip" | sha256sum --check
mkdir -p "$dir/protoc"
unzip -q -o "$dir/protoc.zip" -d "$dir/protoc"
echo "$dir/protoc/bin" >> "${GITHUB_PATH:?GITHUB_PATH is not set}"
"$dir/protoc/bin/protoc" --version
