#!/usr/bin/env bash
# compile-with-store.sh PLUGIN [CASE...]
#
# Proves that the output of protoc-gen-service (PLUGIN, the old binary or the
# kiln port) compiles together with the frozen output of protoc-gen-store
# v1.10.1: for each Go case of protoc-gen-service/testdata whose params have
# store=true (lang=rust cases are skipped) it
#   1. runs PLUGIN under protoc on the case, as scripts/diff-baseline.sh does;
#   2. generates the Go code the service output imports, with the case's M
#      mappings: protoc-gen-go, -go-grpc, -grpc-gateway and -mcp (lang=go) for
#      every proto of proto/ and imports/, and, with cache=true, protoc-gen-cache;
#   3. lays out one Go module per tree under WORK/CASE: messages, the cache.v1
#      vocabulary (generated: its Go home is the cache module), the gorm and
#      repository output of testdata/_baseline/store/CASE (copied), the service
#      and cache output. service.v1 (plugin/pb/servicepbv1 here) and entity.v1
#      (the store module) are required, not generated. Each go.mod requires what
#      go.mod and examples/go.mod require (the higher version of each; store is
#      pinned) and replaces sibling trees, runtime-go and this repository;
#   4. runs go build ./... and go vet ./... in the service module.
# It prints "ok CASE", "FAIL CASE: ..." with the first errors, or "skip CASE:
# reason". Exit status 1 on any FAIL or missing tool; 2 for a wrong call.
# Only WORK is written. CASE is a directory name below
# protoc-gen-service/testdata; with none, every case not named "_*".
# Environment:
#   WORK           scratch directory, required
#   PROTO_INCLUDE  colon-separated directories with google/api and buf/validate
#   RUNTIME_GO     a runtime-go checkout (default: beside this repository)
# It sets GOFLAGS=-mod=mod and GOWORK=off; with GOPROXY=off also GOSUMDB=off
# (the module cache was verified when filled; go.sum is seeded from the
# repository's). Tools: go, protoc, protoc-gen-{go,go-grpc,grpc-gateway,mcp},
# and protoc-gen-cache for the cases with cache=true.
set -u
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/.." && pwd)
plugin_dir="$repo/protoc-gen-service"
testdata="$plugin_dir/testdata"
baseline="$testdata/_baseline/store"

if [ $# -lt 1 ]; then echo "usage: WORK=DIR PROTO_INCLUDE=DIRS $0 PLUGIN [CASE...]" >&2; exit 2; fi
[ -n "${WORK:-}" ] && [ -n "${PROTO_INCLUDE:-}" ] || { echo "$0: WORK and PROTO_INCLUDE are required" >&2; exit 2; }
plugin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
shift
[ -x "$plugin" ] || { echo "$0: $plugin is not an executable file" >&2; exit 2; }
missing=0
for t in go protoc protoc-gen-go protoc-gen-go-grpc protoc-gen-grpc-gateway protoc-gen-mcp; do
	command -v "$t" >/dev/null || { echo "MISSING tool: $t" >&2; missing=1; }
done
[ "$missing" = 0 ] || exit 1
mkdir -p "$WORK/ext" && WORK=$(cd "$WORK" && pwd)

runtime_go=""
for r in "${RUNTIME_GO:-}" "$repo/../runtime-go" "$repo/../../runtime/runtime-go"; do
	if [ -n "$r" ] && [ -d "$r/grpc" ]; then runtime_go=$(cd "$r" && pwd); break; fi
done
[ -n "$runtime_go" ] || { echo "$0: no runtime-go checkout found; set RUNTIME_GO" >&2; exit 1; }
export GOFLAGS=-mod=mod GOWORK=off
[ "${GOPROXY:-}" = off ] && export GOSUMDB=off
incs=()
IFS=: read -r -a pi <<<"$PROTO_INCLUDE"
for f in "${pi[@]}"; do incs+=(-I "$f"); done
# Requirements: those of go.mod and examples/go.mod, the higher version of each.
# store is pinned here, as go.mod no longer requires it: v1.10.1 is the version
# of testdata/_baseline/store.
req_lines() {
	awk '/^require \(/ { r = 1; next } r && /^\)/ { r = 0 } r { sub(/\/\/.*/, ""); if (NF >= 2) print $1, $2 }' "$1"
}
{ { req_lines "$repo/go.mod"; req_lines "$repo/examples/go.mod"; } | grep -v '^github.com/the-protobuf-project/store '
  echo "github.com/the-protobuf-project/store v1.10.1"; } | LC_ALL=C sort -k1,1 -k2,2V |
	awk '{ v[$1] = $2 } END { for (k in v) print k, v[k] }' | LC_ALL=C sort >"$WORK/ext/req"
cat "$repo/go.sum" "$repo/examples/go.sum" "$runtime_go"/*/go.sum | LC_ALL=C sort -u >"$WORK/ext/go.sum"
# runtime-go: every module of the checkout, by its directory; and this repository.
{ for m in "$runtime_go"/*/go.mod; do
	rel=${m#"$runtime_go"/}; rel=${rel%/go.mod}
	echo "github.com/the-protobuf-project/runtime-go/$rel => $runtime_go/$rel"
done
echo "github.com/the-protobuf-project/service => $repo"; } >"$WORK/ext/replace"
status=0
fail() { status=1; echo "FAIL $1: $2"; [ -z "${3:-}" ] || while IFS= read -r l; do echo "    $l"; done <<<"$3"; }

gopkg() { sed -n 's/^[[:space:]]*option go_package[[:space:]]*=[[:space:]]*"\([^";]*\).*/\1/p' "$1" | head -n 1; }

# gomod DIR PATH [SIBLING=DIR...] writes DIR/go.mod of the module PATH.
gomod() {
	local dir=$1 path=$2 s
	shift 2
	{ echo "module $path"; echo; echo "go 1.27.0"; echo; echo "require ("
	  grep -v '^github.com/the-protobuf-project/service ' "$WORK/ext/req" | sed 's/^/\t/'
	  echo "	github.com/the-protobuf-project/service v0.0.0"
	  for s in "$@"; do echo "	${s%%=*} v0.0.0"; done
	  echo ")"; echo
	  sed 's/^/replace /' "$WORK/ext/replace"
	  for s in "$@"; do echo "replace ${s%%=*} => ${s#*=}"; done; } >"$dir/go.mod"
}

# commondir DIR... prints the longest directory that holds all of them.
commondir() {
	local c=$1 d
	shift
	for d in "$@"; do
		while [ "$d" != "$c" ] && [ "${d#"$c"/}" = "$d" ]; do c=$(dirname "$c"); done
	done
	echo "$c"
}
run_case() {
	local dir=$1 name w stage params f p protos=() all=() gen=() vocab=() maps=() inc=() kv=() cfg="" repo_mod="" go_mod="" cache_mod="" cache=0
	name=${dir#"$testdata"/}
	params=""
	[ -f "$dir/params" ] && params=$(head -n 1 "$dir/params")
	case ",$params," in *,lang=rust,*) echo "skip $name: lang=rust"; return ;; *,store=true,*) ;; *) echo "skip $name: store is not true"; return ;; esac
	[ -d "$baseline/$name/repository" ] || { echo "skip $name: protoc-gen-store writes no files for it"; return; }
	w="$WORK/$name"; stage="$w/stage"
	rm -rf "$w"; mkdir -p "$w/svc" "$stage"
	cp -RL "$dir/proto" "$stage/proto" || { fail "$name" "cannot copy proto/"; return; }
	[ -d "$dir/imports" ] && inc+=(-I "$dir/imports")
	IFS=, read -r -a kv <<<"$params"
	for p in "${kv[@]}"; do
		case "$p" in
		repository_module=*) repo_mod=${p#*=} ;;
		go_module=*) go_mod=${p#*=} ;;
		cache_module=*) cache_mod=${p#*=} ;;
		config=*) cfg=$p ;;
		cache=true) cache=1 ;;
		M*=*) maps+=("$p") ;;
		esac
	done
	while IFS= read -r f; do protos+=("$f"); done < <(cd "$stage/proto" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	# 1. the service output
	if ! (cd "$plugin_dir" && protoc -I "$stage/proto" "${inc[@]}" "${incs[@]}" --plugin="protoc-gen-service=$plugin" \
		"--service_opt=$params" "--service_out=$w/svc" "${protos[@]}") 2>"$w/err"; then
		fail "$name" "protoc-gen-service failed:" "$(head -n 8 "$w/err")"; return
	fi
	# 2. messages and stubs: every proto of proto/ and imports/, but service.v1
	# and entity.v1 (their Go homes are required) and the cache vocabulary.
	all=("${protos[@]}")
	if [ -d "$dir/imports" ]; then
		while IFS= read -r f; do [ -f "$stage/proto/$f" ] || all+=("$f"); done < <(cd "$dir/imports" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	fi
	for f in "${all[@]}"; do
		if [ -f "$stage/proto/$f" ]; then p=$(gopkg "$stage/proto/$f"); else p=$(gopkg "$dir/imports/$f"); fi
		case "$p" in
		github.com/the-protobuf-project/service/plugin/pb/* | github.com/the-protobuf-project/store/plugin/*) ;;
		github.com/the-protobuf-project/cache/*) vocab+=("$f") ;;
		*) gen+=("$f") ;;
		esac
	done
	local opts=() mod dirs=() mroot sib=() s others
	for p in "${maps[@]}"; do opts+=("--go_opt=$p" "--go-grpc_opt=$p" "--grpc-gateway_opt=$p" "--mcp_opt=$p"); done
	for mod in msgs vocab; do
		if [ "$mod" = msgs ]; then protos=("${gen[@]}"); else protos=("${vocab[@]}"); fi
		[ "${#protos[@]}" -gt 0 ] || continue
		mkdir -p "$w/raw-$mod"
		if ! protoc -I "$stage/proto" "${inc[@]}" "${incs[@]}" "--go_out=$w/raw-$mod" "--go-grpc_out=$w/raw-$mod" \
			"--grpc-gateway_out=$w/raw-$mod" "--mcp_out=$w/raw-$mod" --mcp_opt=lang=go "${opts[@]}" "${protos[@]}" 2>"$w/err"; then
			fail "$name" "protoc-gen-go failed:" "$(head -n 8 "$w/err")"; return
		fi
	done
	while IFS= read -r f; do dirs+=("$f"); done < <(cd "$w/raw-msgs" && find . -name '*.go' | sed 's|^\./||; s|/[^/]*$||' | LC_ALL=C sort -u)
	[ "${#dirs[@]}" -gt 0 ] || { fail "$name" "protoc-gen-go wrote no Go file"; return; }
	mroot=$(commondir "${dirs[@]}")
	# a module path may not end in /v1: the module is then the parent directory
	[[ "$(basename "$mroot")" =~ ^v[0-9]+$ ]] && mroot=$(dirname "$mroot")
	sib+=("$mroot=$w/raw-msgs/$mroot")
	[ -d "$w/raw-vocab" ] && sib+=("github.com/the-protobuf-project/cache=$w/raw-vocab/github.com/the-protobuf-project/cache")
	# 3. the store trees (copied), the cache output and the go.mod files
	local gorm_mod=${repo_mod%/*}/gorm
	cp -R "$baseline/$name/gorm" "$w/gorm"; cp -R "$baseline/$name/repository" "$w/repository"
	sib+=("$gorm_mod=$w/gorm" "$repo_mod=$w/repository")
	if [ "$cache" = 1 ] && [ -n "$cache_mod" ]; then
		command -v protoc-gen-cache >/dev/null || { echo "MISSING tool: protoc-gen-cache" >&2; fail "$name" "protoc-gen-cache is not on PATH"; return; }
		local copts=("--cache_opt=store_module=$gorm_mod,repository_module=$repo_mod" "${maps[@]/#/--cache_opt=}")
		[ -n "$cfg" ] && copts+=("--cache_opt=$cfg")
		mkdir -p "$w/cache"
		if ! (cd "$plugin_dir" && protoc -I "$stage/proto" "${inc[@]}" "${incs[@]}" "${copts[@]}" "--cache_out=$w/cache" "${gen[@]}") 2>"$w/err"; then
			fail "$name" "protoc-gen-cache failed:" "$(head -n 8 "$w/err")"; return
		fi
		sib+=("$cache_mod=$w/cache")
	fi
	sib+=("$go_mod=$w/svc")
	for s in "${sib[@]}"; do
		others=()
		for p in "${sib[@]}"; do [ "$p" = "$s" ] || others+=("$p"); done
		gomod "${s#*=}" "${s%%=*}" "${others[@]}"
	done
	cp "$WORK/ext/go.sum" "$w/svc/go.sum"
	# 4. build and vet the service module
	for p in build vet; do
		(cd "$w/svc" && go "$p" ./...) >"$w/$p" 2>&1 || { fail "$name" "go $p:" "$(head -n 8 "$w/$p")"; return; }
	done
	echo "ok $name"
}

cases=("$@")
if [ "${#cases[@]}" -eq 0 ]; then
	for d in "$testdata"/*/; do b=$(basename "$d"); [ -d "$d/proto" ] && [[ $b != _* ]] && cases+=("$b"); done
fi
for c in "${cases[@]}"; do
	if [ -d "$testdata/$c" ]; then d="$testdata/$c"; else fail "$c" "no such case"; continue; fi
	run_case "$d"
done
exit $status
