#!/usr/bin/env bash
# The free-pint demo on our own sample token only (A11): deploy the Crooked
# Latch (signed by wgt-attacker), read Admin(), let a stranger try the lure
# (refused by the token), let the owner sign ClaimPint (admin → attacker), read
# Admin() again, then record the snapshot on the registry (RecordDemo, curator).
#   scripts/demo-pint.sh --lane local|onyx
set -uo pipefail
LANE=local
while [ $# -gt 0 ]; do case "$1" in --lane) LANE=$2; shift 2;; *) echo "usage: $0 --lane local|onyx" >&2; exit 2;; esac; done
case "$LANE" in
  local) RPC=http://127.0.0.1:36657; CHAIN=dev;;
  onyx)  RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1;;
  *) echo "lane must be local or onyx" >&2; exit 2;;
esac
ROOT=$(cd "$(dirname "$0")/.." && pwd)
OUT=$ROOT/evidence/demo/$LANE-$(date -u +%Y%m%dT%H%M%SZ)
source "$ROOT/scripts/lib.sh"
TOKEN=gno.land/r/$DEP/wgt/tabtoken
LURE=gno.land/r/$ATK/freepint
REG=gno.land/r/$DEP/whogoes
tsv_init
if [ "$LANE" = onyx ]; then
  bal=$(gnokey query "bank/balances/$ATK" -remote "$RPC" 2>&1 | sed -n 's/^data: "\(.*\)ugnot"$/\1/p')
  [ "${bal:-0}" -ge 3000000 ] || { echo "wgt-attacker needs >= 3 GNOT on onyx-1" >&2; exit 3; }
  for k in "$OWN:wgt-owner" "$STR:wgt-stranger" "$DEP:wgt-deployer"; do
    b=$(gnokey query "bank/balances/${k%%:*}" -remote "$RPC" 2>&1 | sed -n 's/^data: "\(.*\)ugnot"$/\1/p')
    [ "${b:-0}" -ge 1000000 ] || { echo "${k#*:} needs >= 1 GNOT on onyx-1 (ClaimPint / RecordDemo fees)" >&2; exit 3; }
  done
fi
status=$(gnokey query vm/qpkgmeta_json -data "$LURE" -remote "$RPC" 2>&1 | grep -o '"status":"[a-z_]*"' | head -1 | cut -d'"' -f4)
if [ "$status" != live ]; then
  addpkg wgt-attacker "$ROOT/gno/demo/freepint" "$LURE"
  for _ in $(seq 1 150); do   # up to 300 s: Onyx parks a new package until it is live
    s=$(gnokey query vm/qpkgmeta_json -data "$LURE" -remote "$RPC" 2>&1 | grep -o '"status":"[a-z_]*"' | head -1 | cut -d'"' -f4)
    [ "$s" = live ] && break; sleep 2; done
  [ "$s" = live ] || { echo "$LURE not live after 300 s (status: ${s:-none}): stopping before any claim" >&2; exit 3; }
fi
admin() { q vm/qeval "$TOKEN.Admin()"; }
before=$(admin); echo "$before" > "$OUT/admin-before.txt"
q vm/qrender "$TOKEN:" > "$OUT/token-render-before.txt"
q vm/qrender "$LURE:" > "$OUT/lure-render.txt"
call stranger-claims wgt-stranger "$LURE" ClaimPint      # refused by the token's origin check
call owner-claims    wgt-owner    "$LURE" ClaimPint      # the hijack
after=$(admin); echo "$after" > "$OUT/admin-after.txt"
q vm/qrender "$TOKEN:" > "$OUT/token-render-after.txt"
h2=$(awk -F'\t' '$1=="owner-claims"{print $5}' "$LOG"); x2=$(awk -F'\t' '$1=="owner-claims"{print $7}' "$LOG")
ok=$(awk -F'\t' '$1=="owner-claims"{print $4}' "$LOG")
bad=$(awk -F'\t' '$1=="stranger-claims"{print $4}' "$LOG")
addr() { grep -o 'g1[0-9a-z]\{38\}' <<<"$1" | head -1; }
b=$(addr "$before"); a=$(addr "$after")
echo "admin before: $b · after: $a · owner ClaimPint $ok at $h2 ($x2) · stranger ClaimPint $bad"
[ "$ok" = ok ] && [ "$bad" = fail ] && [ "$b" = "$OWN" ] && [ "$a" = "$ATK" ] || { echo "demo did not behave as expected" >&2; exit 1; }
call record-demo wgt-deployer "$REG" RecordDemo "demo2|$CHAIN|$TOKEN|$LURE|$h2|$x2|$b|$a"
q vm/qrender "$REG:" > "$OUT/registry-home-after.txt"
grep -q 'the matrix was red before anyone signed the lure' "$OUT/registry-home-after.txt" \
  && echo "registry: filed height H1 < demo height H2 ($h2)" | tee "$OUT/h1-lt-h2.txt" \
  || { echo "registry home does not show H1 < H2 (was the tabtoken audit filed first?)" >&2; exit 1; }
echo "# demo-pint · $LANE · $CHAIN · $(date -u +%FT%TZ) · gno commit $(git -C "$GNOROOT" rev-parse --short HEAD)" > "$OUT/run.txt"
