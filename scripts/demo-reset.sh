#!/usr/bin/env bash
# Between takes only (never after the freeze take): the attacker, now the
# token's admin, hands admin back to the owner directly (the origin guard
# admits the current admin). The hash is logged.
#   scripts/demo-reset.sh --lane local|onyx
set -uo pipefail
LANE=local
while [ $# -gt 0 ]; do case "$1" in --lane) LANE=$2; shift 2;; *) echo "usage: $0 --lane local|onyx" >&2; exit 2;; esac; done
case "$LANE" in
  local) RPC=http://127.0.0.1:36657; CHAIN=dev;;
  onyx)  RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1;;
  *) echo "lane must be local or onyx" >&2; exit 2;;
esac
ROOT=$(cd "$(dirname "$0")/.." && pwd)
OUT=$ROOT/evidence/demo/reset-$LANE-$(date -u +%Y%m%dT%H%M%SZ)
source "$ROOT/scripts/lib.sh"
tsv_init
call reset wgt-attacker "gno.land/r/$DEP/wgt/tabtoken" SetAdmin "$OWN"
q vm/qeval "gno.land/r/$DEP/wgt/tabtoken.Admin()" | tee "$OUT/admin-after-reset.txt"
