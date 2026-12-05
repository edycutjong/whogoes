#!/usr/bin/env bash
# Re-grep docs/architecture.html against the tree, so the diagram cannot drift
# from the code quietly. Every box, labelled arrow and callout carries
#   data-code="file::fixed string;;file::fixed string"   → the file exists and contains the string
# and every ledger link carries
#   data-cite="file:line::fixed string"                   → that line still contains the string
# Exits 1 on the first kind of drift it finds (all failures are listed first).
#   scripts/check-architecture.sh [docs/architecture.html]
set -uo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd); cd "$ROOT"
DOC=${1:-docs/architecture.html}
[ -f "$DOC" ] || { echo "FAIL $DOC does not exist"; exit 1; }

unescape() { local s=$1; s=${s//&#x27;/\'}; s=${s//&quot;/\"}; s=${s//&lt;/<}; s=${s//&gt;/>}; s=${s//&amp;/&}; printf '%s' "$s"; }

boxes=0 greps=0 cites=0 fail=0
while IFS= read -r attr; do
  boxes=$((boxes + 1))
  val=$(unescape "${attr#data-code=\"}"); val=${val%\"}
  while IFS= read -r entry; do
    [ -n "$entry" ] || continue
    file=${entry%%::*} pat=${entry#*::}
    greps=$((greps + 1))
    if [ ! -f "$file" ]; then echo "FAIL missing file: $file"; fail=$((fail + 1)); continue; fi
    grep -qF -- "$pat" "$file" || { echo "FAIL $file no longer contains: $pat"; fail=$((fail + 1)); }
  done <<< "${val//;;/$'\n'}"
done < <(grep -o 'data-code="[^"]*"' "$DOC")

while IFS= read -r attr; do
  val=$(unescape "${attr#data-cite=\"}"); val=${val%\"}
  loc=${val%%::*} pat=${val#*::} file=${loc%:*} line=${loc##*:}
  cites=$((cites + 1))
  if [ ! -f "$file" ]; then echo "FAIL missing file: $file"; fail=$((fail + 1)); continue; fi
  sed -n "${line}p" "$file" | grep -qF -- "$pat" || { echo "FAIL $file:$line moved (want: $pat) — regenerate the ledger"; fail=$((fail + 1)); }
done < <(grep -o 'data-cite="[^"]*"' "$DOC")

echo "$DOC: $boxes elements · $greps greps · $cites cited lines · $fail failures"
[ "$boxes" -gt 0 ] && [ "$fail" -eq 0 ]
