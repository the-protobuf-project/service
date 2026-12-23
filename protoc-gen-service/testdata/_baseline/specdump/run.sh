#!/usr/bin/env bash
# run.sh BIN OUTDIR [CASE...]
#
# Runs specdump (BIN, built in this directory) under protoc on each test case
# of protoc-gen-service/testdata, the way scripts/diff-baseline.sh runs the old
# plugin, and writes the dump of the old plugin's model to OUTDIR/CASE.txt.
# With no CASE, every case runs (every testdata/NAME not named with a leading
# "_"). PROTO_INCLUDE is the directory with google/api and buf/validate, as for
# diff-baseline.sh. The commands are in testdata/_baseline/PROVENANCE.
set -eu
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
testdata="$here/../.."
: "${PROTO_INCLUDE:?set PROTO_INCLUDE to a directory with google/api and buf/validate}"
bin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
mkdir -p "$2"
outdir=$(cd "$2" && pwd)
shift 2
cases=("$@")
if [ ${#cases[@]} -eq 0 ]; then
	for d in "$testdata"/*/; do
		n=$(basename "$d")
		case "$n" in _*) ;; *) cases+=("$n") ;; esac
	done
fi
work=$(mktemp -d "${WORK:-${TMPDIR:-/tmp}}/specdump.XXXXXX")
trap 'rm -rf "$work"' EXIT
cd "$testdata/.."
for n in "${cases[@]}"; do
	c="$testdata/$n"
	stage="$work/$n"
	mkdir -p "$stage/out"
	cp -RL "$c/proto" "$stage/proto"
	imports=()
	[ -d "$c/imports" ] && imports=(-I "$c/imports")
	protos=$(cd "$stage/proto" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	# shellcheck disable=SC2086
	protoc -I "$stage/proto" "${imports[@]}" -I "$PROTO_INCLUDE" \
		"--plugin=protoc-gen-specdump=$bin" "--specdump_opt=$(head -n 1 "$c/params")" \
		"--specdump_out=$stage/out" $protos
	cp "$stage/out/spec.txt" "$outdir/$n.txt"
done
