#!/usr/bin/env bash
# Deploy the guard package, the five seeded sample originals and the registry,
# signed by wgt-deployer, and keep every raw receipt.
#   scripts/deploy.sh --lane local|onyx
# Onyx parks new code as inert until its oracle enables it, so each package is
# polled (vm/qpkgmeta_json) until live before the next one that imports it.
# On Onyx the packages must pass `gno lint` + `gno test` first (a package that
# fails typecheck on Onyx is parked forever).
set -uo pipefail
LANE=local
while [ $# -gt 0 ]; do case "$1" in --lane) LANE=$2; shift 2;; *) echo "usage: $0 --lane local|onyx" >&2; exit 2;; esac; done
case "$LANE" in
  local) RPC=http://127.0.0.1:36657; CHAIN=dev;;
  onyx)  RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1;;
  mirror) RPC=http://127.0.0.1:46657; CHAIN=dev;;
  *) echo "lane must be local, onyx or mirror" >&2; exit 2;;
esac
ROOT=$(cd "$(dirname "$0")/.." && pwd)
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
export PATH=$HOME/go/bin:$PATH GNOROOT=${GNOROOT:-$HOME/src/gno-onyx}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94

if [ "$LANE" = onyx ]; then
  (cd "$ROOT" && gno lint ./gno/p/... ./gno/r/... ./samples/... && gno test ./gno/p/whogoes/ ./gno/r/whogoes/ >/dev/null) \
    || { echo "lint/test failed: not broadcasting to Onyx" >&2; exit 1; }
  bal=$(gnokey query "bank/balances/$DEP" -remote "$RPC" 2>&1 | sed -n 's/^data: "\(.*\)ugnot"$/\1/p')
  echo "wgt-deployer balance: ${bal:-0} ugnot"
  [ "${bal:-0}" -ge 16000000 ] || { echo "wgt-deployer needs >= 16 GNOT on onyx-1 (originals ≈ 3.9 + registry ≈ 10.5 measured locally at v1.0.1 = 14.4, + margin)" >&2; exit 3; }
fi

OUT=$ROOT/evidence/deploy/$LANE-$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p "$OUT/raw"
LOG=$OUT/deploy.tsv
echo -e "pkgpath\tok\theight\tgas_used\tstorage_bytes\ttotal_cost\ttx_hash\tlive\tlive_after_s" > "$LOG"

wait_live() {
  local t0=$(date +%s) s
  for _ in $(seq 1 150); do
    s=$(gnokey query vm/qpkgmeta_json -data "$1" -remote "$RPC" 2>&1 | grep -o '"status":"[a-z_]*"' | head -1 | cut -d'"' -f4)
    [ "$s" = live ] && { echo "live $(( $(date +%s)-t0 ))"; return 0; }   # an empty status is retried, never read as live
    sleep 2
  done; echo "${s:-no-status} $(( $(date +%s)-t0 ))"; return 1; }

deploy() { # deploy <dir> <pkgpath> [gas-wanted]
  # the raw file is named for the whole path: p/…/whogoes and r/…/whogoes both
  # end in whogoes, and the registry's receipt overwrote the guard's (a2a r07)
  local dir=$1 pkg=$2 gw=${3:-50000000} rel=${2#gno.land/}
  local f="$OUT/raw/${rel//\//_}.txt" p
  p=$f   # the attempt the fields are read from
  if gnokey query vm/qpkgmeta_json -data "$pkg" -remote "$RPC" 2>&1 | grep -q '"status":"live"'; then
    echo -e "$pkg\texists\t\t\t\t\t\tlive\t0" >> "$LOG"; echo "exists $pkg (already live: not re-sent)"; return 0
  fi
  echo "# gnokey maketx addpkg -pkgdir ${dir#$ROOT/} -pkgpath $pkg -gas-fee $(( (gw+999)/1000 ))ugnot -gas-wanted $gw -chainid $CHAIN -remote $RPC wgt-deployer" > "$f"
  gnokey maketx addpkg -pkgdir "$dir" -pkgpath "$pkg" -gas-fee $(( (gw+999)/1000 ))ugnot -gas-wanted $gw \
    -chainid "$CHAIN" -remote "$RPC" -broadcast -simulate skip -insecure-password-stdin -home "$GNOHOME" \
    wgt-deployer < "$GNOHOME/.password" >> "$f" 2>&1
  if grep -q 'signature verification failed' "$f"; then   # sequence race right after the last block: retry once
    sleep 3; echo "# retry after a sequence race" >> "$f"
    gnokey maketx addpkg -pkgdir "$dir" -pkgpath "$pkg" -gas-fee $(( (gw+999)/1000 ))ugnot -gas-wanted $gw \
      -chainid "$CHAIN" -remote "$RPC" -broadcast -simulate skip -insecure-password-stdin -home "$GNOHOME" \
      wgt-deployer < "$GNOHOME/.password" > "$f.retry" 2>&1; cat "$f.retry" >> "$f"
    p=$f.retry   # both attempts stay in $f (as wgt keeps them); the fields come from the retry
  fi
  local ok=no; grep -q '^OK!' "$p" && ! grep -q -- '--= Error =--' "$p" && ok=yes
  local h g s c x live="-" after="-"
  h=$(awk '/^HEIGHT:/{print $2; exit}' "$p"); g=$(awk '/^GAS USED:/{print $3; exit}' "$p")
  s=$(awk '/^STORAGE DELTA:/{print $3; exit}' "$p"); c=$(awk '/^TOTAL TX COST:/{print $4; exit}' "$p")
  x=$(awk '/^TX HASH:/{print $3; exit}' "$p")
  [ "$p" = "$f" ] || rm -f "$p"
  if [ $ok = yes ]; then read -r live after < <(wait_live "$pkg"); [ "$live" = live ] || ok=not-live; fi
  echo -e "$pkg\t$ok\t${h:-}\t${g:-}\t${s:-}\t${c:-}\t${x:-}\t$live\t$after" >> "$LOG"
  echo "$ok $pkg ${x:-no-hash} live=$live"
  [ $ok = yes ] || { echo "deploy of $pkg failed, see $f" >&2; exit 1; }
}

# Onyx's package approver parked p/whogoes (inert after addpkg, 2026-12-12); our probes suggest it parks p/ packages
# that take a realm value (an inference, not a documented rule),
# so the guard package goes to the local lane only; the registry and taproom carry it inline.
[ "$LANE" = onyx ] || deploy "$ROOT/gno/p/whogoes" "gno.land/p/$DEP/whogoes"
for s in tabtoken strongbox noticeboard taproom ledgerbridge; do   # ledgerbridge imports tabtoken: keep last
  deploy "$ROOT/samples/$s" "gno.land/r/$DEP/wgt/$s"
done
# the registry ships without its tests (addpkg uploads every file; tests are
# ≈ 60 % of its bytes and storage is paid per byte)
STAGE=$(mktemp -d)/whogoes; mkdir -p "$STAGE"
for f in "$ROOT"/gno/r/whogoes/*.gno "$ROOT"/gno/r/whogoes/gnomod.toml; do
  case "$f" in *_test.gno) ;; *) cp "$f" "$STAGE/";; esac
done
deploy "$STAGE" "gno.land/r/$DEP/whogoes" 300000000   # ≈ 121M gas measured without tests at v1.0.1 (curator = wgt-deployer)
for s in tabtoken strongbox noticeboard taproom ledgerbridge; do
  gnokey query vm/qrender -data "gno.land/r/$DEP/wgt/$s:" -remote "$RPC" > "$OUT/render-$s.txt" 2>&1
done
echo "# deploy · $LANE · $CHAIN · $(date -u +%FT%TZ) · gno commit $(git -C "$GNOROOT" rev-parse --short HEAD)" > "$OUT/run.txt"
column -t -s $'\t' "$LOG" | cut -c1-220
