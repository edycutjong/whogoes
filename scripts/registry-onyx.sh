#!/usr/bin/env bash
# The Onyx half of the registry story, in the same order as registry-local.sh
# (which rehearses it end to end on gnodev):
#   scripts/registry-onyx.sh --plan evidence/runs/local-<id>
# (registry-local.sh writes the plan pair: local-<id>/ for the samples and
# local-<id>-a14/ for the cleared third-party realm(s))
# deploy (p/whogoes, samples, registry) → audit the samples on onyx-1 with the
# local run as the cell plan → file them → A14 third-party audit(s) of the
# cleared list, cloned and probed on onyx-1 under our own namespace (the
# originals are only read) → coverage → free-pint demo → screenshots.
# Every stage stops the chain on failure; balance gates live in each script
# (exit 3 = top up the named key, then re-run from that stage).
set -uo pipefail
PLAN=""
while [ $# -gt 0 ]; do case "$1" in --plan) PLAN=$2; shift 2;; *) echo "usage: $0 --plan <local run dir>" >&2; exit 2;; esac; done
[ -n "$PLAN" ] && [ -d "$PLAN" ] || { echo "--plan <finished local run dir> required" >&2; exit 2; }
ROOT=$(cd "$(dirname "$0")/.." && pwd)
export PATH=$HOME/go/bin:$PATH
BIN=${TMPDIR:-/tmp}/wgtbin
# onyx-p1a.sh usually deployed everything already (deploy.sh includes the
# registry); deploy.sh skips live packages, and is skipped whole once the
# registry is live (its 16 GNOT gate is for a first deploy)
if gnokey query vm/qpkgmeta_json -data "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes" \
     -remote https://rpc.onyx.testnets.gno.land:443 2>&1 | grep -q '"status":"live"'; then
  echo "registry already live on onyx-1: deploy step skipped"
else
  "$ROOT/scripts/deploy.sh" --lane onyx || exit $?
fi
before=$(ls -d "$ROOT"/evidence/runs/onyx-* 2>/dev/null | sort)
"$ROOT/scripts/onyx-audit.sh" --plan "$PLAN" || exit $?
RUN=$(comm -13 <(echo "$before") <(ls -d "$ROOT"/evidence/runs/onyx-* | sort) | grep -v '\.txt$' | grep -v -- '-a14$' | tail -1)
[ -n "$RUN" ] || { echo "no new onyx run dir" >&2; exit 1; }
echo "run: $RUN"
"$ROOT/scripts/file-samples.sh" "$RUN" --lane onyx || exit $?
# A14: rule 5 BEFORE any Onyx tx — each cleared realm's local run (its plan)
# must pass the publish gate; then fund the personas from that plan, audit on
# onyx-1 (wgt audit re-checks the plan's source sha against the live source
# and refuses a public clone whose plan is not all-clear), and file.
A14PLAN="$PLAN-a14"
while read -r P; do
  [ -n "$P" ] || continue
  (cd "$ROOT" && "$BIN/wgt" file "$A14PLAN/$(basename "$P")" --lane local --check) || exit 1
done < "$ROOT/evidence/a14-cleared.txt"
"$ROOT/scripts/onyx-audit.sh" --plan "$A14PLAN" --fund-only || exit $?
while read -r P; do
  [ -n "$P" ] || continue
  D="$RUN-a14/$(basename "$P")"
  (cd "$ROOT" && "$BIN/wgt" audit "$P" --lane onyx --public --plan "$A14PLAN/$(basename "$P")" \
    --run "$(basename "$RUN" | cut -d- -f2)a" --out "$D") || exit 1
  (cd "$ROOT" && "$BIN/wgt" file "$D" --lane onyx) || exit 1
done < "$ROOT/evidence/a14-cleared.txt"
"$ROOT/scripts/record-coverage.sh" "$RUN-coverage" --lane onyx || exit $?
"$ROOT/scripts/demo-pint.sh" --lane onyx || exit $?
python3 "$ROOT/scripts/shoot-registry.py" --web https://onyx.testnets.gno.land \
  --out "$ROOT/evidence/screens/onyx-$(date -u +%Y%m%dT%H%M%SZ)" || exit $?
