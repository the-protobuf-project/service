#!/usr/bin/env bash
# strict.sh PLUGIN: runs PLUGIN under protoc on the three inputs beside it
# (strict/lint, strict/ref, strict/collision) with each strict= value, and
# prints one line per run: the exit status, the number of files written, the
# rules of the warnings printed, and for a failure the rules of its errors.
# It is how strict.txt was made. Needs protoc and PROTO_INCLUDE (google/api).
set -u
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
plugin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
: "${PROTO_INCLUDE:?set PROTO_INCLUDE to a directory with google/api}"
work=$(mktemp -d "${WORK:-${TMPDIR:-/tmp}}/strict.XXXXXX")
trap 'rm -rf "$work"' EXIT
base=go_module=example.com/gen/service,repository_module=example.com/gen/repository,store=true

run() { # run CASE PARAM
	local c=$1 param=$2 dir="$here/strict/$1/proto" out="$work/out" rc files
	rm -rf "$out"
	mkdir -p "$out"
	local protos
	protos=$(cd "$dir" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	# shellcheck disable=SC2086
	protoc -I "$dir" -I "$PROTO_INCLUDE" "--plugin=protoc-gen-service=$plugin" \
		"--service_opt=$param" "--service_out=$out" $protos 2>"$work/err"
	rc=$?
	files=$(find "$out" -type f | wc -l | tr -d ' ')
	local warn err
	warn=$(sed -n 's/^protokit: warning: \[\([a-z]*\)\].*/\1/p' "$work/err" | paste -sd, -)
	err=$(grep -E '^--service_out: ' "$work/err" | head -n 1 | cut -c1-110)
	if grep -q 'strict: [0-9]* schema problem' "$work/err"; then
		err="strict errors: $(sed -n 's/^  - \[\([a-z]*\)\].*/\1/p' "$work/err" | paste -sd, -)"
	fi
	printf '%-10s %-34s exit=%s files=%s warnings=[%s]%s\n' "$c" "${param#"$base"}" "$rc" "$files" "$warn" "${err:+ $err}"
}

values=("" "strict=" "strict=true" "strict=false" "strict=lint:error" "strict=ref:error"
	"strict=collision:error" "strict=index:error" "strict=*:error" "strict=default:error"
	"strict=lint:warn" "strict=lint:bogus" "strict=bogus" "strict=LINT:error"
	"strict=nosuchrule:error" "strict=true,lint:warn" "strict=ref:error,lint:error"
	"strict= ref : error ")
for c in lint ref collision; do
	for v in "${values[@]}"; do
		run "$c" "$base${v:+,$v}"
	done
done
run ref "lang=rust,store=true,strict=ref:error"
run lint "lang=rust,strict=true"
