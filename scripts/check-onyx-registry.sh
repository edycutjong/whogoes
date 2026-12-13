#!/usr/bin/env bash
# Check which code the registry on onyx-1 runs: no keys, no transaction, no wgt.
#
# Reads every file of the deployed registry back from onyx-1 (vm/qfile, a
# read-only query) and compares it byte for byte with the same file at a git
# tag of this repo. At deploy, onyx-1 appends an [addpkg] block (creator,
# height, deposit) to gnomod.toml; the script prints that block and compares
# the rest. Test files (*_test.gno, filetests/) are not deployed, so they are
# listed but not compared.
#
#   scripts/check-onyx-registry.sh               # tag v1.0.3; needs git, curl, xxd, python3
#   TAG=v1.0.4 scripts/check-onyx-registry.sh    # expect home.gno to differ: its Version line
#   RPC=https://… scripts/check-onyx-registry.sh
set -euo pipefail

RPC="${RPC:-https://rpc.onyx.testnets.gno.land:443}"
TAG="${TAG:-v1.0.3}"
PKG=gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes
SRC=gno/r/whogoes
cd "$(dirname "$0")/.."
git rev-parse -q --verify "refs/tags/$TAG" >/dev/null || { echo "no tag $TAG in this clone (git fetch --tags)"; exit 2; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

qfile() { # $1 = path to read, $2 = output file; returns 1 if onyx-1 did not answer after 3 tries
	local hex
	hex=$(printf '%s' "$1" | xxd -p | tr -d '\n')
	for _ in 1 2 3; do
		if curl -fsS --max-time 60 "$RPC/abci_query?path=%22vm/qfile%22&data=0x$hex" 2>/dev/null |
			python3 -c 'import base64, json, sys
b = json.load(sys.stdin)["result"]["response"]["ResponseBase"]
if b.get("Error") or not b.get("Data"):
    sys.exit(1)
open(sys.argv[1], "wb").write(base64.b64decode(b["Data"]))' "$2" 2>/dev/null; then
			return 0
		fi
		sleep 5
	done
	return 1
}

printf 'onyx-1 · %s · %s vs tag %s (%s) · %s\n' "$RPC" "$PKG" "$TAG" "$(git rev-parse --short "$TAG^{commit}")" "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
qfile "$PKG" "$tmp/_list" || { echo "onyx-1 did not answer (3 tries); run it again later"; exit 2; }

fail=0 # 1 = a deployed file differs from the tag; 2 = onyx-1 did not answer for some file
chain_files=()
while IFS= read -r f || [[ -n $f ]]; do
	[[ -n $f ]] || continue
	chain_files+=("$f")
	if ! qfile "$PKG/$f" "$tmp/chain"; then
		printf 'n/a   %-12s onyx-1 did not answer (3 tries)\n' "$f"
		[[ $fail == 1 ]] || fail=2
		continue
	fi
	if ! git show "$TAG:$SRC/$f" >"$tmp/tag" 2>/dev/null; then
		printf 'DIFF  %-12s on onyx-1, not in %s\n' "$f" "$TAG"
		fail=1
		continue
	fi
	sum=$(shasum -a 256 "$tmp/tag" | cut -c1-16)
	if cmp -s "$tmp/tag" "$tmp/chain"; then
		printf 'same  %-12s sha256 %s…  %s bytes\n' "$f" "$sum" "$(wc -c <"$tmp/tag" | tr -d ' ')"
	elif [[ $f == gnomod.toml ]] && python3 -c 'import sys
tag, chain = (open(p, "rb").read() for p in sys.argv[1:])
rest = chain[len(tag):]
sys.exit(0 if chain.startswith(tag) and rest.lstrip(b"\n").startswith(b"[addpkg]\n") else 1)' "$tmp/tag" "$tmp/chain"; then
		printf 'same  %-12s sha256 %s…  + the [addpkg] block onyx-1 appended:\n' "$f" "$sum"
		sed -n '/^\[addpkg\]/,$p' "$tmp/chain" | sed 's/^/        /'
	else
		printf 'DIFF  %-12s\n' "$f"
		diff "$tmp/tag" "$tmp/chain" | sed "s/^/        /; s/^        </        $TAG </; s/^        >/        onyx-1 >/" || true
		fail=1
	fi
done <"$tmp/_list"

not_deployed=()
while IFS= read -r f; do
	f=${f#"$SRC/"}
	if [[ " ${chain_files[*]} " != *" $f "* ]]; then
		case $f in
		*_test.gno | filetests/*) not_deployed+=("$f") ;;
		*) printf 'DIFF  %-12s in %s, not on onyx-1\n' "$f" "$TAG"; fail=1 ;;
		esac
	fi
done < <(git ls-tree -r --name-only "$TAG" "$SRC/")
printf 'not deployed (tests): %s files\n' "${#not_deployed[@]}"

case $fail in
0) echo "all ${#chain_files[@]} deployed files match tag $TAG" ;;
1) echo "a deployed file differs from tag $TAG" ;;
*) echo "inconclusive: onyx-1 did not answer for every file; run it again later" ;;
esac
exit "$fail"
