#!/usr/bin/env bash
# Run every test and keep the logs as evidence: go test (CLI) and gno test
# (p/whogoes + r/whogoes unit and filetests). Counts are written to evidence/tests/summary.txt.
set -uo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd); cd "$ROOT"
export PATH=$HOME/go/bin:$PATH GNOROOT=${GNOROOT:-$HOME/src/gno-onyx}
OUT=$ROOT/evidence/tests; mkdir -p "$OUT"
go test -v -count=1 ./... 2>&1 | sed "s#$HOME#~#g" > "$OUT/go-test.txt"; g=$?
gno test -v ./gno/p/whogoes/ ./gno/r/whogoes/ 2>&1 | sed "s#$HOME#~#g" | sed -E 's/\(elapsed: [0-9.]+s, /(/' > "$OUT/gno-test.txt"
gno lint ./gno/... ./samples/... > "$OUT/gno-lint.txt" 2>&1; l=$?
{
  echo "# tests · $(date -u +%FT%TZ) · go $(go env GOVERSION) · gno $(git -C "$GNOROOT" rev-parse --short HEAD)"
  echo "go test functions passed: $(grep -c '^--- PASS' "$OUT/go-test.txt")  failed: $(grep -c '^--- FAIL' "$OUT/go-test.txt")"
  echo "gno tests (p/ + r/ whogoes, unit + filetests) passed: $(grep -c '^--- PASS' "$OUT/gno-test.txt")  failed: $(grep -c '^--- FAIL' "$OUT/gno-test.txt")"
  echo "gno lint exit: $l"
} > "$OUT/summary.txt"
cat "$OUT/summary.txt"
! grep -q '^--- FAIL' "$OUT/go-test.txt" "$OUT/gno-test.txt" && [ $l -eq 0 ]
