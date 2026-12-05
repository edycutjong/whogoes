#!/usr/bin/env bash
# Stress the registry at its limits on the local lane: a 32-row synthetic audit
# (the tabtoken SetAdmin row copied as F0…F31, real local hashes) filed by
# wgt-stranger (so it lands on community/, never the home page), then every
# page that re-reads it must render under the 3B query gas cap.
#   scripts/stress-registry.sh <run-dir>  → <run-dir>/stress/
set -uo pipefail
RDIR=${1:?usage: $0 <run-dir>}   # not RUN: lib.sh defines RUN (the wgt-runner address)
ROOT=$(cd "$(dirname "$0")/.." && pwd)
RPC=http://127.0.0.1:36657; CHAIN=dev; OUT=$RDIR/stress
source "$ROOT/scripts/lib.sh"; tsv_init
python3 - "$RDIR/tabtoken/payload.wgt1" "$OUT/synthetic32.wgt1" <<'PY'
import sys
t = open(sys.argv[1]).read().splitlines()
head = [l for l in t if l[0] in "wCW"]
row, inrow = [], False
for l in t:
    if l.startswith("R|"): inrow = l.startswith("R|SetAdmin|")
    if inrow and l[0] in "RXEFB": row.append(l)
out = "\n".join(head) + "\n" + "".join("\n".join(row).replace("R|SetAdmin|", f"R|F{i}|", 1) + "\n" for i in range(32))
open(sys.argv[2], "w").write(out)
PY
P=$(cat "$OUT/synthetic32.wgt1"); G=$(( ${#P} * 40000 + 20000000 ))
tx file-synthetic32 wgt-stranger call -pkgpath "gno.land/r/$DEP/whogoes" -func FileAudit -args "$P" -gas-fee $(( (G+999)/1000 ))ugnot -gas-wanted $G
ID=$(grep -o '([0-9]* uint64)' "$OUT"/raw/*file-synthetic32.txt | grep -o '[0-9]*' | head -1)
{ echo "# registry stress · local lane · $(date -u +%FT%TZ) · payload ${#P} bytes, 32 rows, filed as audit $ID by wgt-stranger"
  awk -F'\t' '$1=="file-synthetic32"{print "filing: " $4 " · gas used " $6 " · height " $5 " · " $7}' "$LOG"
  for p in "a/$ID" "a/$ID/f/F31" "community" ""; do
    o=$(q vm/qrender "gno.land/r/$DEP/whogoes:$p")
    if grep -q 'out of gas' <<<"$o" || [ ${#o} -lt 200 ]; then echo "render [$p]: FAIL (${#o} bytes) $(head -c 120 <<<"$o")"; else echo "render [$p]: ok (${#o} bytes)"; fi
  done; } | tee "$OUT/stress.txt"
! grep -q FAIL "$OUT/stress.txt"
