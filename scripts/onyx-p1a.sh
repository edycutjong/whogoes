#!/usr/bin/env bash
# Onyx half of the clone pipeline, one command once wgt-deployer is funded:
#   1. forward wgt-owner its share (it signs every clone): 1.5 x the measured local
#      cost of the five clones (~3.5 GNOT) = 6 GNOT, unless it already holds that
#   2. scripts/deploy.sh --lane onyx      (p/whogoes + five originals, polled until live)
#   3. scripts/clone-samples.sh --lane onyx (each clone typechecked on the local lane first)
# Needs the local lane up with the originals deployed (scripts/local-reset.sh).
set -uo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
export PATH=$HOME/go/bin:$PATH
RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1
OWN=g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug
bal() { gnokey query "bank/balances/$1" -remote "$RPC" 2>&1 | sed -n 's/^data: "\(.*\)ugnot"$/\1/p'; }
curl -s -o /dev/null http://127.0.0.1:36657/status || { echo "local lane is down: run scripts/local-reset.sh" >&2; exit 2; }
NEED=6000000
have=$(bal $OWN); have=${have:-0}
if [ "$have" -lt "$NEED" ]; then
  OUT=$ROOT/evidence/deploy/onyx-fund-$(date -u +%Y%m%dT%H%M%SZ); mkdir -p "$OUT"
  gnokey maketx send -to "$OWN" -send "$((NEED-have))ugnot" -gas-fee 10000ugnot -gas-wanted 10000000 \
    -chainid "$CHAIN" -remote "$RPC" -broadcast -insecure-password-stdin -home "$GNOHOME" wgt-deployer \
    < "$GNOHOME/.password" 2>&1 | sed "s#$HOME#~#g" > "$OUT/send-owner.txt"
  grep -q '^OK!' "$OUT/send-owner.txt" || { echo "funding wgt-owner failed: $OUT/send-owner.txt" >&2; exit 3; }
fi
"$ROOT/scripts/deploy.sh" --lane onyx || exit $?
"$ROOT/scripts/clone-samples.sh" --lane onyx
