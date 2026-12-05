#!/usr/bin/env bash
# sample-qpaths.sh [--height H] [--rpc URL]
# The systematic sample behind the real-realm scan: the vm/qpaths listing for
# the user-namespace prefix gno.land/r/g1 (onyx-1 answers with its first 1000
# paths, sorted), every 12th row from row 1, the first 60 (rows 1, 13, … 709).
# Read-only: one ABCI query, no transaction. Prints the listing size, the rows
# taken and the sha256 of the 60-path selection (one path per line). Realm
# names are not printed: they stay withheld until their authors are told.
# The listing is alphabetical and grows as realms are deployed, so the latest
# height gives a shifted sample; pass the height the sample was drawn at
# (README limit 4) to get the same 60 paths back.
set -uo pipefail
RPC=https://rpc.onyx.testnets.gno.land:443 HEIGHT=0
while [ $# -gt 0 ]; do case "$1" in
  --height) HEIGHT=$2; shift 2;;
  --rpc) RPC=$2; shift 2;;
  *) echo "usage: $0 [--height H] [--rpc URL]" >&2; exit 2;;
esac; done
export PATH=$HOME/go/bin:$PATH
list=$(gnokey query vm/qpaths -data "gno.land/r/g1" -height "$HEIGHT" -remote "$RPC" 2>&1 \
  | sed -n '/^data:/,$p' | sed 's/^data: //' | grep '^gno.land/r/g1')
n=$(printf '%s\n' "$list" | grep -c .)
[ "$n" -gt 0 ] || { echo "no paths returned by $RPC (height $HEIGHT)" >&2; exit 1; }
sel=$(printf '%s\n' "$list" | awk 'NR%12==1' | head -60)
rows=$(printf '%s\n' "$list" | awk 'NR%12==1{print NR}' | head -60)
echo "rpc $RPC · height ${HEIGHT/#0/latest} · listing rows $n"
echo "rows taken: $(printf '%s\n' "$rows" | grep -c .) ($(printf '%s\n' "$rows" | head -3 | paste -sd, -), … $(printf '%s\n' "$rows" | tail -1))"
echo "selection sha256: $(printf '%s\n' "$sel" | shasum -a 256 | cut -d' ' -f1)"
