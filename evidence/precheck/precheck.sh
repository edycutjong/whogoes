#!/usr/bin/env bash
# P0a precheck: prove every primitive Who Goes There depends on, with a tx hash each.
#   precheck.sh <label> <rpc> <chain-id> <out-dir>
# -simulate skip: refused calls are still included in a block, so a refusal has a tx hash too.
# Deploys three fixture realms (target, hop, hostile pint) from three different
# keys, reads them back with vm/qfile + vm/qfuncs, then calls the target as the
# five personas. Every gnokey receipt is kept raw in <out-dir>/raw/.
# EXPECT_RUN=fail on networks whose vm:p:run_submitters excludes wgt-runner (onyx-1, gnoland-1).
# Re-runnable against any network: gnodev at the Onyx commit, or onyx-1.
set -uo pipefail
NET=$1; RPC=$2; CHAIN=$3; OUT=$4
HERE=$(cd "$(dirname "$0")" && pwd)
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}; GNOKEY=${GNOKEY:-gnokey}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94   # wgt-deployer
OWN=g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug   # wgt-owner
STR=g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd   # wgt-stranger
HOP=g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40   # wgt-hopper
ATK=g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys   # wgt-attacker
T=gno.land/r/$DEP/wgtpre/target; H=gno.land/r/$HOP/wgtpre/hop; P=gno.land/r/$ATK/wgtpre/pint
mkdir -p "$OUT/raw"; LOG="$OUT/results.tsv"
echo -e "step\tkey\tmsg\texpect\tgot\theight\tgas_used\ttx_hash\tnote" > "$LOG"
n=0
tx() { # tx <step> <expect ok|fail> <key> <gnokey maketx args...>
  local step=$1 exp=$2 key=$3; shift 3; n=$((n+1))
  local f="$OUT/raw/$(printf %02d $n)-$step.txt"
  echo "# $GNOKEY maketx $* -chainid $CHAIN -remote $RPC $key" > "$f"
  local tail=(); if [ "$1" = run ]; then tail=("${@: -1}"); set -- "${@:1:$#-1}"; fi
  "$GNOKEY" maketx "$@" -chainid "$CHAIN" -remote "$RPC" -broadcast -simulate skip \
    -insecure-password-stdin -home "$GNOHOME" "$key" "${tail[@]}" < "$GNOHOME/.password" >> "$f" 2>&1
  local rc=$? got=ok; [ $rc -eq 0 ] || got=fail
  local h g hash note
  h=$(grep -m1 '^HEIGHT:' "$f" | awk '{print $2}'); g=$(grep -m1 '^GAS USED:' "$f" | awk '{print $3}')
  hash=$(grep -m1 -i 'TX HASH:' "$f" | awk '{print $NF}')
  note=$(grep -m1 -E '^\(|^Data:|unauthorized|Error:|--= Error' "$f" | tr '\t' ' ' | cut -c1-160)
  echo -e "$step\t$key\t$1\t$exp\t$got\t${h:-}\t${g:-}\t${hash:-}\t${note:-}" >> "$LOG"
  echo "$step expect=$exp got=$got hash=${hash:-none}"
}
call() { local step=$1 exp=$2 key=$3 pkg=$4 fn=$5; shift 5
  local a=(); for x in "$@"; do a+=(-args "$x"); done
  tx "$step" "$exp" "$key" call -pkgpath "$pkg" -func "$fn" "${a[@]}" -gas-fee 30000ugnot -gas-wanted 30000000; }
addpkg() { tx "addpkg-$1" ok "$2" addpkg -pkgdir "$HERE/realms/$1" -pkgpath "$3" -gas-fee 100000ugnot -gas-wanted 100000000; }
q() { "$GNOKEY" query "$1" -data "$2" -remote "$RPC" 2>&1; }
wait_live() { # Onyx parks addpkg (code_submission_policy=inert) until the gpao oracle enables it
  local t0=$(date +%s) s
  for _ in $(seq 1 60); do
    s=$(q vm/qpkgmeta_json "$1" | grep -o '"status":"[a-z]*"' | head -1)
    case "$s" in *live*|"") echo "$1 ${s:-no-qpkgmeta} after $(( $(date +%s)-t0 ))s" >> "$OUT/enable-latency.txt"; return;; esac
    sleep 2
  done; echo "$1 NOT LIVE after 120s ($s)" >> "$OUT/enable-latency.txt"; }

echo "# precheck · $NET · $CHAIN · $RPC · $(date -u +%FT%TZ)" | tee "$OUT/run.txt"
# 1 · addpkg under three namespaces (deployer / hopper / attacker)
addpkg target wgt-deployer "$T"; wait_live "$T"
addpkg hop wgt-hopper "$H"; wait_live "$H"
addpkg pint wgt-attacker "$P"; wait_live "$P"
# 2 · read the deployed target back: file list, source, ABI
q vm/qfile "$T" > "$OUT/qfile-list.txt"; q vm/qfile "$T/target.gno" > "$OUT/qfile-target.txt"
q vm/qfuncs "$T" > "$OUT/qfuncs-target.json"
# 3 · personas
call p5-owner-direct-whoami ok wgt-owner "$T" Whoami
call p1-stranger-call-whoami ok wgt-stranger "$T" Whoami
call p1-stranger-call-setadminO fail wgt-stranger "$T" SetAdminOrigin "$STR"
call p1-stranger-call-setadminP fail wgt-stranger "$T" SetAdminPrev "$STR"
tx p2-stranger-run-whoami "${EXPECT_RUN:-ok}" wgt-runner run -gas-fee 30000ugnot -gas-wanted 30000000 "$HERE/realms/run/run.gno"
call p3-stranger-hop-whoami ok wgt-stranger "$H" Whoami
call p3-stranger-hop-setadminP fail wgt-stranger "$H" SetAdminPrev "$STR"
call p3-owner-hop-setadminP fail wgt-owner "$H" SetAdminPrev "$OWN"
call p4-owner-lured-whoami ok wgt-owner "$P" Whoami
call p4-owner-lured-pint-prev fail wgt-owner "$P" ClaimPintPrev
call p4-owner-lured-pint-origin ok wgt-owner "$P" ClaimPint
# 4 · state after the lure: adminO must now be the attacker, adminP still the owner
{ echo "AdminO: $(q vm/qeval "$T.AdminO()" | grep data)"; echo "AdminP: $(q vm/qeval "$T.AdminP()" | grep data)"
  echo "expect AdminO=$ATK AdminP=$OWN"; } > "$OUT/state-after.txt"
q vm/qrender "$T:" > "$OUT/render-target.txt"
cat "$OUT/state-after.txt"; column -t -s $'\t' "$LOG" | cut -c1-200
