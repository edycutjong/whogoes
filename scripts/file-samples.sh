#!/usr/bin/env bash
# File each sample audit of one run on the registry of the same lane, signed by
# wgt-deployer (the curator). Writes payload.wgt1 + filed-<lane>.json/.txt next
# to each target's run.json.
#   scripts/file-samples.sh <run-dir> [--lane local|onyx|mirror]
set -uo pipefail
RUN=${1:?usage: $0 <run-dir> [--lane local]}; shift
LANE=local
while [ $# -gt 0 ]; do case "$1" in --lane) LANE=$2; shift 2;; *) echo "usage: $0 <run-dir> [--lane L]" >&2; exit 2;; esac; done
ROOT=$(cd "$(dirname "$0")/.." && pwd)
export PATH=$HOME/go/bin:$PATH
BIN=${TMPDIR:-/tmp}/wgtbin; mkdir -p "$BIN"
(cd "$ROOT" && go build -o "$BIN/wgt" ./cmd/wgt) || exit 1
fail=0
for s in tabtoken strongbox noticeboard taproom ledgerbridge; do
  [ -f "$RUN/$s/run.json" ] || { echo "no $RUN/$s/run.json" >&2; fail=$((fail+1)); continue; }
  (cd "$ROOT" && "$BIN/wgt" file "$RUN/$s" --lane "$LANE") || fail=$((fail+1))
done
[ $fail -eq 0 ]
