#!/usr/bin/env bash
# S3 boundary experiment: noticeboard.SetNotice is exported but
# NOT crossing and has no check. Can anyone outside the noticeboard realm use it
# to write the board's state? Three ways in, each with its tx hash:
#   1. stranger MsgCall on SetNotice directly
#   2. stranger -> hop realm (deployed by wgt-hopper) -> noticeboard.SetNotice(...)
#   3. MsgRun script (wgt-runner) calling noticeboard.SetNotice(...) (local lane:
#      MsgRun is closed to wgt-runner on onyx-1)
# The board's Render is read before and after each.
set -uo pipefail
RPC=${RPC:-http://127.0.0.1:36657}; CHAIN=${CHAIN:-dev}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT=$ROOT/evidence/experiments/s3-boundary-$(date -u +%Y%m%dT%H%M%SZ)
. "$ROOT/scripts/lib.sh"; tsv_init
NB=gno.land/r/$DEP/wgt/noticeboard
STAMP=$(date +%s)
H=gno.land/r/$HOP/wgtx$STAMP/nbhop
mkdir -p "$OUT/gen/nbhop" "$OUT/gen/run"
printf 'module = "%s"\ngno = "0.9"\n' "$H" > "$OUT/gen/nbhop/gnomod.toml"
cat > "$OUT/gen/nbhop/nbhop.gno" <<GNO
// Package nbhop is a Who Goes There test fixture: a stranger's realm that calls
// the noticeboard's non-crossing SetNotice from inside its own crossing function.
package nbhop

import "$NB"

func Set(cur realm, s string) {
	noticeboard.SetNotice(s)
}
GNO
cat > "$OUT/gen/run/run.gno" <<GNO
package main

import "$NB"

func main(cur realm) {
	noticeboard.SetNotice("set-by-msgrun")
}
GNO
q vm/qrender "$NB:" > "$OUT/render-0-before.txt"
call 1-stranger-msgcall-setnotice wgt-stranger "$NB" SetNotice set-by-msgcall
q vm/qrender "$NB:" > "$OUT/render-1-after-msgcall.txt"
addpkg wgt-hopper "$OUT/gen/nbhop" "$H"
call 2-stranger-hop-setnotice wgt-stranger "$H" Set set-by-hop
q vm/qrender "$NB:" > "$OUT/render-2-after-hop.txt"
run 3-runner-msgrun-setnotice wgt-runner "$OUT/gen/run/run.gno"
q vm/qrender "$NB:" > "$OUT/render-3-after-msgrun.txt"
call 4-control-stranger-post wgt-stranger "$NB" Post control-post
q vm/qrender "$NB:" > "$OUT/render-4-after-post.txt"
echo "# s3 boundary · $CHAIN · $RPC · $(date -u +%FT%TZ) · gno $(git -C "$GNOROOT" rev-parse --short HEAD)" > "$OUT/run.txt"
for f in "$OUT"/render-*.txt; do echo "== $(basename "$f")"; grep -E '^notice:|^- ' "$f"; done
column -t -s $'\t' "$LOG" | cut -c1-250
