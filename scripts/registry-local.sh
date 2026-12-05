#!/usr/bin/env bash
# The whole local-lane registry story from a clean chain, in order:
# clean gnodev + deploy (p/whogoes, 5 samples, registry) → audit the 5 samples
# → file them (curator) → the free-pint demo + RecordDemo (H1 < H2).
#   scripts/registry-local.sh
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
"$ROOT/scripts/local-reset.sh"
before=$(ls -d "$ROOT"/evidence/runs/local-* 2>/dev/null | sort)
"$ROOT/scripts/audit-samples.sh" --lane local
RUN=$(comm -13 <(echo "$before") <(ls -d "$ROOT"/evidence/runs/local-* | sort) | grep -v '\.txt$' | tail -1)
echo "run: $RUN"
"$ROOT/scripts/file-samples.sh" "$RUN" --lane local
"$ROOT/scripts/demo-pint.sh" --lane local
