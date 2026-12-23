#!/usr/bin/env bash
# same-output.sh PLUGIN [CASE...]
#
# Runs the protoc plugin binary PLUGIN on each test case of
# protoc-gen-service/testdata under kiln (kiln --emit=service=DIR), under
# protoc and under buf generate, and compares the three output trees byte for
# byte, whole files, the header comment block included. A case whose params
# have store=true is skipped. Exit status 1 on any difference or any missing
# tool (kiln, protoc, buf); 2 for a wrong call.
#
# CASE is a directory name below protoc-gen-service/testdata or a path to a
# case directory; with none, every case that is not named with a leading "_".
# A case is NAME/proto, NAME/params (one line), optionally NAME/imports, as
# for scripts/diff-baseline.sh. Each tool runs in protoc-gen-service/, so a
# "config=testdata/..." parameter is relative to it.
#
# Environment:
#   WORK           scratch directory, required; the output is WORK/{kiln,protoc,buf}/NAME
#   PROTO_INCLUDE  colon-separated directories with google/api and buf/validate
#   KILN           the kiln program (default: kiln on PATH); the plugin finds it too
set -u
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
plugin_dir="$here/../protoc-gen-service"
testdata="$plugin_dir/testdata"

if [ $# -lt 1 ]; then echo "usage: WORK=DIR PROTO_INCLUDE=DIRS $0 PLUGIN [CASE...]" >&2; exit 2; fi
[ -n "${WORK:-}" ] || { echo "$0: WORK is required" >&2; exit 2; }
[ -n "${PROTO_INCLUDE:-}" ] || { echo "$0: PROTO_INCLUDE is required" >&2; exit 2; }
plugin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
shift
[ -x "$plugin" ] || { echo "$0: $plugin is not an executable file" >&2; exit 2; }

kiln=${KILN:-kiln}
missing=0
for t in "$kiln" protoc buf; do
	command -v "$t" >/dev/null || { echo "MISSING tool: $t" >&2; missing=1; }
done
[ "$missing" = 0 ] || exit 1
mkdir -p "$WORK" && WORK=$(cd "$WORK" && pwd)
export KILN="$kiln" KILN_PLUGIN_CACHE=off
# kiln finds the plugin by the name protoc-gen-service on PATH.
mkdir -p "$WORK/bin" && ln -sf "$plugin" "$WORK/bin/protoc-gen-service"
kiln_path="$WORK/bin:$PATH"

incs=()
old_ifs=$IFS; IFS=:
for f in $PROTO_INCLUDE; do incs+=("$f"); done
IFS=$old_ifs

status=0
fail() { status=1; echo "$1"; }

# run_TOOL NAME STAGE PARAMS OUT runs one tool; run_case calls them as "run_$tool".
# shellcheck disable=SC2329
run_kiln() { # NAME STAGE PARAMS OUT
	local args=() p ps=()
	[ -d "$2/imports" ] && args+=(-I "$2/imports")
	for f in "${incs[@]}"; do args+=(-I "$f"); done
	IFS=, read -r -a ps <<<"$3"
	for p in "${ps[@]}"; do [ -n "$p" ] && args+=(-C "service.$p"); done
	(cd "$plugin_dir" && PATH="$kiln_path" "$kiln" -I "$2/proto" "${args[@]}" "--emit=service=$4" "$2/proto") 2>"$WORK/err.kiln"
}
# shellcheck disable=SC2329
run_protoc() {
	local args=() protos=() f
	[ -d "$2/imports" ] && args+=(-I "$2/imports")
	for f in "${incs[@]}"; do args+=(-I "$f"); done
	while IFS= read -r f; do protos+=("$f"); done < <(cd "$2/proto" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	(cd "$plugin_dir" && protoc -I "$2/proto" "${args[@]}" --plugin="protoc-gen-service=$plugin" \
		"--service_opt=$3" "--service_out=$4" "${protos[@]}") 2>"$WORK/err.protoc"
}
# shellcheck disable=SC2329
run_buf() { # one workspace holding the case and every include directory, one run for all files
	local ws="$2/ws" n=0 f
	rm -rf "$ws"; mkdir -p "$ws"
	cp -RL "$2/proto" "$ws/proto"
	[ -d "$2/imports" ] && cp -RL "$2/imports" "$ws/imports"
	{ echo "version: v2"; echo "modules:"; echo "  - path: proto"
	  [ -d "$ws/imports" ] && echo "  - path: imports"
	  for f in "${incs[@]}"; do n=$((n + 1)); cp -RL "$f" "$ws/inc$n"; echo "  - path: inc$n"; done; } >"$ws/buf.yaml"
	{ echo "version: v2"; echo "clean: false"; echo "plugins:"
	  echo "  - local: $plugin"; echo "    out: $4"; echo "    strategy: all"
	  echo "    opt: \"$3\""; } >"$ws/buf.gen.yaml"
	(cd "$plugin_dir" && PATH="$kiln_path" buf generate "$ws/proto" --template "$ws/buf.gen.yaml") 2>"$WORK/err.buf"
}

run_case() {
	local dir=$1 name stage params tool
	name=${dir#"$testdata"/}
	params=""
	[ -f "$dir/params" ] && params=$(head -n 1 "$dir/params")
	case ",$params," in *,store=true,*) echo "skip    $name: store=true"; return ;; esac
	stage="$WORK/stage/$name"
	rm -rf "$stage" "$WORK/kiln/$name" "$WORK/protoc/$name" "$WORK/buf/$name"
	mkdir -p "$stage" "$WORK/kiln/$name" "$WORK/protoc/$name" "$WORK/buf/$name"
	cp -RL "$dir/proto" "$stage/proto" || { fail "FAIL $name: cannot copy proto/"; return; }
	[ -d "$dir/imports" ] && cp -RL "$dir/imports" "$stage/imports"
	for tool in kiln protoc buf; do
		if ! "run_$tool" "$name" "$stage" "$params" "$WORK/$tool/$name"; then
			fail "FAIL $name: $tool failed:"; sed 's/^/    /' "$WORK/err.$tool"; return
		fi
	done
	local bad=""
	diff -r "$WORK/kiln/$name" "$WORK/protoc/$name" >"$WORK/diff.protoc" 2>&1 || bad="$bad protoc"
	diff -r "$WORK/kiln/$name" "$WORK/buf/$name" >"$WORK/diff.buf" 2>&1 || bad="$bad buf"
	if [ -z "$bad" ]; then echo "ok      $name"; return; fi
	fail "DIFF    $name: kiln differs from:$bad"
	for tool in ${bad}; do echo "  kiln vs $tool:"; head -n 20 "$WORK/diff.$tool" | sed 's/^/    /'; done
}

cases=("$@")
if [ ${#cases[@]} -eq 0 ]; then
	for d in "$testdata"/*/; do
		d=${d%/}
		[ -d "$d/proto" ] || continue
		case "$(basename "$d")" in _*) continue ;; esac
		cases+=("$(basename "$d")")
	done
fi
for c in "${cases[@]}"; do
	if [ -d "$testdata/$c" ]; then d="$testdata/$c"; elif [ -d "$c" ]; then d=$(cd "$c" && pwd); else
		fail "FAIL $c: no such case"; continue
	fi
	run_case "$d"
done
exit $status
