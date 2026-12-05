#!/usr/bin/env bash
# Record the A15 coverage counts on the registry (curator, wgt-deployer). The
# counts come from evidence/coverage/coverage.txt (counts only, no pkgpath).
#   scripts/record-coverage.sh <out-dir> [--lane local|onyx]
set -uo pipefail   # lib.sh helpers expect no -e
OUT=${1:?usage: $0 <out-dir> [--lane L]}; shift
LANE=local
while [ $# -gt 0 ]; do case "$1" in --lane) LANE=$2; shift 2;; *) exit 2;; esac; done
case "$LANE" in
  local) RPC=http://127.0.0.1:36657; CHAIN=dev;;
  onyx)  RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1;;
  *) echo "lane must be local or onyx" >&2; exit 2;;
esac
ROOT=$(cd "$(dirname "$0")/.." && pwd)
COV=$(grep '^cov1|' "$ROOT/evidence/coverage/coverage.txt") || { echo "no cov1 line" >&2; exit 1; }
source "$ROOT/scripts/lib.sh"
tsv_init
call record-coverage wgt-deployer "gno.land/r/$DEP/whogoes" RecordCoverage "$COV"
grep -q $'\tok\t' "$LOG"
