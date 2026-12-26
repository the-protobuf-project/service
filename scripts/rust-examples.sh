#!/usr/bin/env bash
# rust-examples.sh
#
# Regenerates examples/rust/src/generated and examples/rust-store/src/generated
# with protoc-gen-service built from this tree, from the protos and parameters
# of the examples_rust and examples_rust_store cases of
# protoc-gen-service/testdata (NAME/proto, NAME/params). Each directory is
# replaced whole, so a file the plugin no longer writes goes away. Run it on a
# committed tree and git diff stays empty.
#
# Needs go, rustfmt (the plugin formats what it writes) and kiln on PATH, at
# the version of .github/actions/setup-kiln; KILN names another kiln. Nothing
# else: kiln has google/api and buf/validate built in, and the plugin runs
# under kiln.
#
# Environment:
#   PLUGIN  a protoc-gen-service binary to use instead of building one
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
testdata="$root/protoc-gen-service/testdata"
kiln=${KILN:-kiln}
command -v "$kiln" >/dev/null || { echo "$0: kiln is not on PATH (see .github/actions/setup-kiln)" >&2; exit 2; }
command -v rustfmt >/dev/null || { echo "$0: rustfmt is not on PATH (rustup component add rustfmt)" >&2; exit 2; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin"
if [ -n "${PLUGIN:-}" ]; then
	ln -s "$(cd "$(dirname "$PLUGIN")" && pwd)/$(basename "$PLUGIN")" "$work/bin/protoc-gen-service"
else
	(cd "$root" && go build -o "$work/bin/protoc-gen-service" ./protoc-gen-service)
fi

# generate CASE DIR runs the plugin on testdata/CASE and replaces DIR with the result.
generate() {
	local case=$1 dest="$root/$2" out="$work/$1" args=() p ps=()
	IFS=, read -r -a ps <"$testdata/$case/params"
	for p in "${ps[@]}"; do [ -n "$p" ] && args+=(-C "service.$p"); done
	# The plugin finds no cache of an earlier run, and kiln's lint warnings
	# (the protos are test fixtures) are shown only when it fails.
	if ! (cd "$root/protoc-gen-service" && PATH="$work/bin:$PATH" KILN_PLUGIN_CACHE=off \
		"$kiln" -I "$testdata/$case/proto" "${args[@]}" "--emit=service=$out" "$testdata/$case/proto") 2>"$work/err"; then
		cat "$work/err" >&2
		echo "$0: kiln failed on $case" >&2
		exit 1
	fi
	[ -n "$(find "$out" -type f -print -quit)" ] || { echo "$0: $case wrote no files" >&2; exit 1; }
	mkdir -p "$dest"
	find "$dest" -type f -delete
	cp -R "$out/." "$dest/"
	find "$dest" -depth -type d -empty -delete
	echo "$2: $(find "$dest" -type f | wc -l | tr -d ' ') files"
}

generate examples_rust examples/rust/src/generated
generate examples_rust_store examples/rust-store/src/generated
