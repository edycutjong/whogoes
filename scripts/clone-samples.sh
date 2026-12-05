#!/usr/bin/env bash
# Clone the five seeded sample originals under wgt-owner's namespace, one run id.
#   scripts/clone-samples.sh --lane local|onyx [--run ID]
# Needs the originals deployed on that lane (scripts/deploy.sh). On Onyx each clone
# is first typechecked by an addpkg on the local lane (wgt clone does this).
set -uo pipefail
LANE=local; RUNID=""
while [ $# -gt 0 ]; do case "$1" in
  --lane) LANE=$2; shift 2;; --run) RUNID=$2; shift 2;;
  *) echo "usage: $0 --lane local|onyx [--run ID]" >&2; exit 2;; esac; done
ROOT=$(cd "$(dirname "$0")/.." && pwd)
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
[ -n "$RUNID" ] || RUNID=$(python3 -c "
import time;n=int(time.time());d='0123456789abcdefghijklmnopqrstuvwxyz';s=''
while n: s=d[n%36]+s; n//=36
print(s)")
(cd "$ROOT" && go build -o "${TMPDIR:-/tmp}/wgt" ./cmd/wgt) || exit 1
fail=0
for s in tabtoken strongbox noticeboard taproom ledgerbridge; do
  (cd "$ROOT" && "${TMPDIR:-/tmp}/wgt" clone "gno.land/r/$DEP/wgt/$s" --lane "$LANE" --run "$RUNID") || fail=$((fail+1))
done
echo "run $LANE-$RUNID: $((5-fail))/5 clones live"
[ $fail -eq 0 ]
