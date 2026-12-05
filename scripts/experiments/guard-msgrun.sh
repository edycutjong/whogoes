#!/usr/bin/env bash
# Local lane: what a MsgRun script looks like to the guards (filetests cannot
# build a gno.land/e/<addr>/run realm at this commit, so this is a real tx).
#   1. owner MsgCall guarded.SetDirect            -> MustBeDirectUser admits a direct user call
#   2. runner MsgRun  -> guarded.SetDirect        -> refused "not a direct user call"
#   3. runner MsgRun  -> guarded.SetIfUser        -> IsUser() admits the run realm (the gap)
# Also: an addpkg whose last path element differs
# from the package name (step 4).
set -uo pipefail
RPC=${RPC:-http://127.0.0.1:36657}; CHAIN=${CHAIN:-dev}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT=$ROOT/evidence/experiments/guard-msgrun-$(date -u +%Y%m%dT%H%M%SZ)
. "$ROOT/scripts/lib.sh"; tsv_init
STAMP=$(date +%s)
G=gno.land/r/$DEP/wgtguard$STAMP/guarded
mkdir -p "$OUT/gen/guarded" "$OUT/gen/run-direct" "$OUT/gen/run-isuser" "$OUT/gen/board"
cp "$ROOT/gno/testrealms/guarded/guarded.gno" "$OUT/gen/guarded/"
printf 'module = "%s"\ngno = "0.9"\n' "$G" > "$OUT/gen/guarded/gnomod.toml"
for fn in SetDirect:run-direct SetIfUser:run-isuser; do
  cat > "$OUT/gen/${fn#*:}/run.gno" <<GNO
package main

import "$G"

func main(cur realm) {
	guarded.${fn%%:*}(cross(cur), 4)
	println(guarded.State())
}
GNO
done
addpkg wgt-deployer "$OUT/gen/guarded" "$G"
call 1-owner-msgcall-setdirect wgt-owner "$G" SetDirect 3
q vm/qeval "$G.State()" > "$OUT/state-1.txt"
run 2-runner-msgrun-setdirect wgt-runner "$OUT/gen/run-direct/run.gno"
q vm/qeval "$G.State()" > "$OUT/state-2.txt"
run 3-runner-msgrun-setifuser wgt-runner "$OUT/gen/run-isuser/run.gno"
q vm/qeval "$G.State()" > "$OUT/state-3.txt"
# 4 · last path element != package name (package noticeboard at .../board)
cp "$ROOT/samples/noticeboard/noticeboard.gno" "$OUT/gen/board/"
B=gno.land/r/$OWN/wgtname$STAMP/board
printf 'module = "%s"\ngno = "0.9"\n' "$B" > "$OUT/gen/board/gnomod.toml"
addpkg wgt-owner "$OUT/gen/board" "$B"
q vm/qrender "$B:" > "$OUT/render-board.txt"
echo "# guard-msgrun · $CHAIN · $RPC · $(date -u +%FT%TZ) · gno $(git -C "$GNOROOT" rev-parse --short HEAD)" > "$OUT/run.txt"
for f in "$OUT"/state-*.txt "$OUT/render-board.txt"; do echo "== $(basename "$f"): $(tr '\n' ' ' < "$f" | cut -c1-160)"; done
column -t -s $'\t' "$LOG" | cut -c1-260
