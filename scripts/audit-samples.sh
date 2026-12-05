#!/usr/bin/env bash
# Audit the five seeded sample originals as five personas and compare every
# matrix with the A6 oracle (samples/expected.tsv): 0 false red, 0 false green.
#   scripts/audit-samples.sh --lane local|onyx [--run ID] [--out DIR] [--plan LOCAL-RUN-DIR]
# --plan runs the cell planner from a finished local run (required on Onyx): cells
# the local lane saw refused share one clone; gas-wanted = local gas × 1.5.
# Needs the originals deployed on that lane (scripts/deploy.sh, or local-reset.sh).
set -uo pipefail
LANE=local; RUNID=""; OUT=""; PLAN=""
while [ $# -gt 0 ]; do case "$1" in
  --lane) LANE=$2; shift 2;; --run) RUNID=$2; shift 2;; --out) OUT=$2; shift 2;; --plan) PLAN=$2; shift 2;;
  *) echo "usage: $0 --lane local [--run ID] [--out DIR]" >&2; exit 2;; esac; done
ROOT=$(cd "$(dirname "$0")/.." && pwd)
export PATH=$HOME/go/bin:$PATH
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
[ -n "$RUNID" ] || RUNID=$(python3 -c "
import time;n=int(time.time());d='0123456789abcdefghijklmnopqrstuvwxyz';s=''
while n: s=d[n%36]+s; n//=36
print(s)")
[ "$LANE" = local ] || [ -n "$PLAN" ] || { echo "--lane $LANE needs --plan <finished local run dir>" >&2; exit 2; }
[ -n "$OUT" ] || OUT=$ROOT/evidence/runs/$LANE-$RUNID
BIN=${TMPDIR:-/tmp}/wgtbin; mkdir -p "$BIN"
(cd "$ROOT" && go build -o "$BIN/wgt" ./cmd/wgt) || exit 1
fail=0
for s in tabtoken strongbox noticeboard taproom ledgerbridge; do
  (cd "$ROOT" && "$BIN/wgt" audit "gno.land/r/$DEP/wgt/$s" --lane "$LANE" --run "$RUNID" --out "$OUT/$s" ${PLAN:+--plan "$PLAN/$s"}) || fail=$((fail+1))
done
{ echo "# audit-samples · $LANE · run $RUNID${PLAN:+ · planned from $(basename "$PLAN")} · $(date -u +%FT%TZ) · gno commit $(git -C "${GNOROOT:-$HOME/src/gno-onyx}" rev-parse --short HEAD 2>/dev/null)"
  echo "# wgt built from $(git -C "$ROOT" rev-parse --short HEAD)$(git -C "$ROOT" diff --quiet || echo '+dirty')"; } > "$OUT/run.txt"
"$BIN/wgt" expect "$OUT" --lane "$LANE" || fail=$((fail+1))
[ $fail -eq 0 ]
