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
# bal retries until the RPC answers: a dropped read must not look like an empty account
bal() { local o t; for t in 1 2 3 4 5 6; do o=$(gnokey query "bank/balances/$1" -remote "$RPC" 2>&1)
  grep -q '^data: ' <<<"$o" && { sed -n 's/^data: "\(.*\)ugnot"$/\1/p' <<<"$o"; return 0; }; sleep $((t*5)); done
  echo "balance of $1: RPC unreachable" >&2; return 1; }
curl -s -o /dev/null http://127.0.0.1:36657/status || { echo "local lane is down: run scripts/local-reset.sh" >&2; exit 2; }
NEED=6000000
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
# preflight before any GNOT moves: lint + tests, and the deployer can cover both
# the owner's share and its own deploy (>= 16 GNOT incl. the registry, checked again by deploy.sh)
(cd "$ROOT" && GNOROOT=${GNOROOT:-$HOME/src/gno-onyx} gno lint ./gno/p/... ./samples/... \
  && GNOROOT=${GNOROOT:-$HOME/src/gno-onyx} gno test ./gno/p/whogoes/ >/dev/null && go test ./... >/dev/null) \
  || { echo "lint/tests failed: nothing sent" >&2; exit 1; }
have=$(bal $OWN) || exit 3; have=${have:-0}
dep=$(bal $DEP) || exit 3; dep=${dep:-0}
short=$(( have < NEED ? NEED - have : 0 ))
[ "$dep" -ge $(( short + 16000000 )) ] || { echo "wgt-deployer holds ${dep}ugnot; needs $(( short + 16000000 ))ugnot (testnet faucet)" >&2; exit 3; }
if [ "$short" -gt 0 ]; then
  OUT=$ROOT/evidence/deploy/onyx-fund-$(date -u +%Y%m%dT%H%M%SZ); mkdir -p "$OUT"
  gnokey maketx send -to "$OWN" -send "${short}ugnot" -gas-fee 10000ugnot -gas-wanted 10000000 \
    -chainid "$CHAIN" -remote "$RPC" -broadcast -insecure-password-stdin -home "$GNOHOME" wgt-deployer \
    < "$GNOHOME/.password" 2>&1 | sed "s#$HOME#~#g" > "$OUT/send-owner.txt"
  grep -q '^OK!' "$OUT/send-owner.txt" || { echo "funding wgt-owner failed: $OUT/send-owner.txt" >&2; exit 3; }
fi
"$ROOT/scripts/deploy.sh" --lane onyx || exit $?
"$ROOT/scripts/clone-samples.sh" --lane onyx
