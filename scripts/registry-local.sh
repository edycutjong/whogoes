#!/usr/bin/env bash
# The whole local-lane registry story from a clean chain, in order:
# clean gnodev + deploy (p/whogoes, 5 samples, registry) → audit the 5 samples
# → file them (curator) → A14 third-party audit(s) → self-audit → coverage →
# the free-pint demo + RecordDemo (H1 < H2) → a 32-row stress filing.
#   scripts/registry-local.sh
set -uo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
"$ROOT/scripts/local-reset.sh" || exit 1
before=$(ls -d "$ROOT"/evidence/runs/local-* 2>/dev/null | sort)
"$ROOT/scripts/audit-samples.sh" --lane local || exit 1
RUN=$(comm -13 <(echo "$before") <(ls -d "$ROOT"/evidence/runs/local-* | sort) | grep -v '\.txt$' | tail -1)
echo "run: $RUN"
"$ROOT/scripts/file-samples.sh" "$RUN" --lane local || exit 1
# A14: third-party realms cleared by rule (evidence/a14-cleared.txt) — source read
# from onyx-1 (vm/qfile only), cloned and probed on the local lane, filed as third-party
BIN=${TMPDIR:-/tmp}/wgtbin
while read -r P; do
  [ -n "$P" ] || continue
  D="$RUN-a14/$(basename "$P")"   # beside the samples run, so `wgt expect $RUN` sees only the samples
  (cd "$ROOT" && "$BIN/wgt" audit "$P" --lane local --source onyx --public --run "$(basename "$RUN" | cut -d- -f2)a" --out "$D")
  (cd "$ROOT" && "$BIN/wgt" file "$D" --lane local) || exit 1
done < "$ROOT/evidence/a14-cleared.txt"
# Self-audit: the registry audits itself on the local lane (evidence only, not
# filed). Each registry clone is ≈ 84M gas / ≈ 8 GNOT on onyx-1, so it is not
# part of the Onyx chain (see evidence/README.md, P1c).
(cd "$ROOT" && "$BIN/wgt" audit "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes" --lane local \
  --run "$(basename "$RUN" | cut -d- -f2)s" --out "$RUN-self/whogoes") || exit 1
# A15 coverage counts (counts only; computed in the kitchen from the local scans)
"$ROOT/scripts/record-coverage.sh" "$RUN/coverage" --lane local || exit 1
"$ROOT/scripts/demo-pint.sh" --lane local || exit 1
"$ROOT/scripts/stress-registry.sh" "$RUN"
