#!/usr/bin/env bash
# run.sh STORE_BIN OUTDIR [CASE...]
#
# Runs protoc-gen-store (STORE_BIN) under protoc on each test case of
# protoc-gen-service/testdata that has store=true in its params, the way
# scripts/diff-baseline.sh runs the old plugin (the same dereferenced copy of
# proto/, the same -I for imports/ and PROTO_INCLUDE, every .proto of proto/ in
# one invocation), and writes OUTDIR/CASE/gorm and OUTDIR/CASE/repository: the
# two targets of buf.gen.example.yaml, with its options. What comes from the
# case: config= and the M mappings of its params, and repository_module (the
# repository go_module; gorm_module is the same path with the last element
# "gorm"). A rust case has no repository_module: example.com/gen/repository.
# With no CASE, every case with store=true in params runs. It never overwrites:
# an OUTDIR/CASE that is not empty is refused (exit 2). PROTO_INCLUDE is as for
# diff-baseline.sh. The commands are in testdata/_baseline/PROVENANCE.
set -u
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
		case "$n" in _*) continue ;; esac
		[ -f "$d/params" ] && head -n 1 "$d/params" | grep -q 'store=true' && cases+=("$n")
	done
fi
work=$(mktemp -d "${WORK:-${TMPDIR:-/tmp}}/storerun.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0
cd "$testdata/.."
for n in "${cases[@]}"; do
	c="$testdata/$n"
	if [ -n "$(find "$outdir/$n" -type f -print -quit 2>/dev/null)" ]; then
		echo "REFUSED $n: $outdir/$n exists"
		status=2
		continue
	fi
	stage="$work/$n"
	mkdir -p "$stage"
	cp -RL "$c/proto" "$stage/proto"
	inc=()
	[ -d "$c/imports" ] && inc+=(-I "$c/imports")
	IFS=: read -r -a pi <<<"$PROTO_INCLUDE"
	for f in "${pi[@]}"; do inc+=(-I "$f"); done
	repo=example.com/gen/repository
	cfg=""
	maps=""
	IFS=, read -r -a kv <<<"$(head -n 1 "$c/params")"
	for p in "${kv[@]}"; do
		case "$p" in
		repository_module=*) repo=${p#*=} ;;
		config=*) cfg=",$p" ;;
		M*=*) maps="$maps,$p" ;;
		esac
	done
	gorm="${repo%/*}/gorm"
	protos=()
	while IFS= read -r f; do protos+=("$f"); done < <(cd "$stage/proto" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	mkdir -p "$outdir/$n/gorm" "$outdir/$n/repository"
	if ! protoc -I "$stage/proto" "${inc[@]}" --plugin="protoc-gen-store=$bin" \
		"--store_opt=target=gorm,stores=true,converters=true,filters=true,go_module=$gorm$cfg$maps" \
		"--store_out=$outdir/$n/gorm" "${protos[@]}" 2>"$work/err"; then
		echo "FAIL $n (gorm):"
		sed 's/^/    /' "$work/err"
		status=1
		continue
	fi
	if ! protoc -I "$stage/proto" "${inc[@]}" --plugin="protoc-gen-store=$bin" \
		"--store_opt=target=repository,go_module=$repo,gorm_module=$gorm$cfg$maps" \
		"--store_out=$outdir/$n/repository" "${protos[@]}" 2>"$work/err"; then
		echo "FAIL $n (repository):"
		sed 's/^/    /' "$work/err"
		status=1
		continue
	fi
	echo "ok $n ($(find "$outdir/$n" -type f | wc -l | tr -d ' ') files)"
done
exit $status
