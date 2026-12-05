#!/usr/bin/env bash
# Freeze: the final versioned deploy, by script. Runs only from a clean tree
# whose on-chain and cell-deciding code (gno/ samples/ cmd/ internal/ go.mod
# go.sum) is identical to the tag v<Version>
# (Version in gno/r/whogoes/home.gno; commits after the tag may touch only
# evidence, docs and scripts), seeds the audits by script, reads the version
# back from the chain, shoots the registry and demo pages at 1280 and 390 px and
# writes a manifest of the final paths with their HTTP status.
#   scripts/freeze.sh --lane local                                   # the tagged freeze on gnodev, no GNOT
#   scripts/freeze.sh --lane onyx --plan evidence/runs/local-<id>    # the real freeze (funded keys)
#   scripts/freeze.sh --lane local --rehearsal                       # clean tree, no tag yet (pre-tag QA)
# Exit 0 only when every page answers 200 at both widths with no horizontal
# overflow, the lookup form lands on its result, and the chain's Version
# equals the tag.
set -uo pipefail
LANE=local PLAN="" REHEARSAL=0
while [ $# -gt 0 ]; do case "$1" in
  --lane) LANE=$2; shift 2;;
  --rehearsal) REHEARSAL=1; shift;;
  --plan) PLAN=$2; shift 2;;
  *) echo "usage: $0 --lane local|onyx [--plan evidence/runs/local-<id>] [--rehearsal]" >&2; exit 2;;
esac; done
# refused before anything else is read: an Onyx deploy is always a tagged freeze
[ $REHEARSAL = 0 ] || [ "$LANE" = local ] || { echo "--rehearsal is local-lane only: an Onyx deploy is always a tagged freeze" >&2; exit 2; }
ROOT=$(cd "$(dirname "$0")/.." && pwd)
export PATH=$HOME/go/bin:$PATH GNOROOT=${GNOROOT:-$HOME/src/gno-onyx}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
REG=gno.land/r/$DEP/whogoes
case "$LANE" in
  local) RPC=http://127.0.0.1:36657; WEB=http://127.0.0.1:8898;;
  onyx)  RPC=https://rpc.onyx.testnets.gno.land:443; WEB=https://onyx.testnets.gno.land
         [ -n "$PLAN" ] && [ -d "$ROOT/$PLAN" -o -d "$PLAN" ] || { echo "--plan <finished local run dir> required on onyx" >&2; exit 2; };;
  *) echo "lane must be local or onyx" >&2; exit 2;;
esac

VER=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' "$ROOT/gno/r/whogoes/home.gno")
[ -n "$VER" ] || { echo "no Version const in gno/r/whogoes/home.gno" >&2; exit 1; }
TAG=v$VER
if [ -n "$(git -C "$ROOT" status --porcelain)" ]; then
  echo "tree not clean: a freeze deploys a tagged commit, nothing else" >&2; git -C "$ROOT" status --short | head >&2; exit 1
fi
HEAD=$(git -C "$ROOT" rev-parse HEAD)
if [ $REHEARSAL = 1 ]; then
  TAG="$TAG-rehearsal"
else
  TAGC=$(git -C "$ROOT" rev-parse -q --verify "refs/tags/$TAG^{commit}") \
    || { echo "no tag $TAG: git tag -a $TAG -m 'registry $TAG' on the commit to freeze" >&2; exit 1; }
  # evidence and docs may land after the tag; the code that goes on chain may not
  git -C "$ROOT" diff --quiet "$TAGC" HEAD -- gno samples cmd internal go.mod go.sum \
    || { echo "on-chain or cell-deciding code (gno/ samples/ cmd/ internal/ go.mod go.sum) differs from $TAG ($TAGC): bump Version and tag again" >&2; exit 1; }
fi
echo "freeze $TAG @ ${HEAD:0:7} · lane $LANE"

TS=$(date -u +%Y%m%dT%H%M%SZ)
OUT=$ROOT/evidence/freeze/$LANE-$TS
mkdir -p "$OUT"
LOG=$OUT/freeze.log
{
  echo "# freeze $TAG · commit $HEAD · lane $LANE · $(date -u +%FT%TZ) · gno commit $(git -C "$GNOROOT" rev-parse --short HEAD)"
  if [ "$LANE" = local ]; then
    # clean gnodev → deploy (p/whogoes, 5 samples, registry) → audit + file the
    # samples → A14 → self-audit → coverage → free-pint demo → 32-row stress
    "$ROOT/scripts/registry-local.sh" || exit 1
  else
    "$ROOT/scripts/onyx-p1a.sh" || exit $?
    "$ROOT/scripts/registry-onyx.sh" --plan "$PLAN" || exit $?
  fi
} 2>&1 | tee "$LOG"
st=${PIPESTATUS[0]}
[ "$st" = 0 ] || { echo "freeze run failed (exit $st), see $LOG" >&2; exit "$st"; }

# the chain's own word for the version and the filing counts
onchain=$(gnokey query vm/qeval -data "$REG.Version" -remote "$RPC" 2>&1 | sed -n 's/^data: ("\(.*\)" string)$/\1/p')
count=$(gnokey query vm/qeval -data "$REG.Count()" -remote "$RPC" 2>&1 | sed -n 's/^data: (\([0-9]*\) int)$/\1/p')
echo "on-chain Version: ${onchain:-none} · Count(): ${count:-?}" | tee -a "$LOG"
[ "$onchain" = "$VER" ] || { echo "chain says Version '${onchain}', tag says $VER" >&2; exit 1; }

if [ "$LANE" = local ]; then   # what the pages cost against the 3B query cap (MsgRun: local lane only)
  "$ROOT/scripts/render-gas.sh" "" "a/1" "a/1/f/SetAdmin" "a/7" | tee "$OUT/render-gas.txt" || exit 1
fi
python3 "$ROOT/scripts/shoot-registry.py" --web "$WEB" --out "$OUT/screens" | tee "$OUT/screens.txt"
shots=${PIPESTATUS[0]}

python3 - "$OUT" "$TAG" "${TAGC:-$HEAD}" "$LANE" "$WEB" "$REG" "$onchain" "${count:-}" <<'EOF'
import json, pathlib, sys
out, tag, head, lane, web, reg, onchain, count = sys.argv[1:9]
out = pathlib.Path(out)
rep = json.loads((out / "screens" / "report.json").read_text())
lines = [f"# Freeze manifest — {tag}", "",
         f"- commit `{head}` (tag `{tag}`), lane `{lane}`, registry `{reg}`",
         f"- on-chain `Version` = `{onchain}` · `Count()` = {count}",
         f"- web root: {web}"] + ([f"- render gas (MsgRun probe): " + "; ".join(l.strip() for l in open(out / "render-gas.txt"))] if (out / "render-gas.txt").exists() else []) + ["",
         "| page | path | 1280 | 390 | overflow (1280 / 390) |", "|---|---|---|---|---|"]
pages = {}
for r in rep:
    pages.setdefault(r["page"], {})[r["viewport"]] = r
for name, v in pages.items():
    d, m = v.get("desktop", {}), v.get("390", {})
    lines.append(f'| {name} | `{d.get("path") or m.get("path")}` | {d.get("status")} | {m.get("status")} | {d.get("h_overflow_px")} / {m.get("h_overflow_px")} |')
(out / "MANIFEST.md").write_text("\n".join(lines) + "\n")
json.dump({"tag": tag, "commit": head, "lane": lane, "registry": reg, "version_onchain": onchain, "count": count,
           "web": web, "pages": rep}, open(out / "manifest.json", "w"), indent=1)
print((out / "MANIFEST.md").read_text())
EOF
[ "$shots" = 0 ] || { echo "page checks failed: $OUT/screens.txt" >&2; exit 1; }
echo "FREEZE OK: $TAG on $LANE → ${OUT#$ROOT/}"
