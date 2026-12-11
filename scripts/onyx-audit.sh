#!/usr/bin/env bash
# Audit the five seeded samples on Onyx with the cell planner, after
# scripts/onyx-p1a.sh deployed the originals there.
#   scripts/onyx-audit.sh --plan evidence/runs/local-<id> [--lane onyx|mirror] [--dry-run]
# 1. Reads the per-key projection measured from the local plan run (storage at
#    100 ugnot/byte + gas fees; P2 excluded when MsgRun is closed).
# 2. Tops each persona key up from wgt-deployer to 1.5x its share, keeping a
#    10 GNOT reserve on wgt-deployer; refuses (exit 3) if the deployer cannot.
# 3. Runs scripts/audit-samples.sh --lane onyx --plan <dir>.
# --fund-only: steps 1-2 for every target dir under --plan (the A14 run beside
#   the samples run), then stop: registry-onyx.sh funds the A14 audit this way.
set -uo pipefail
LANE=onyx; PLAN=""; DRY=0; FUND=0
while [ $# -gt 0 ]; do case "$1" in
  --plan) PLAN=$2; shift 2;; --lane) LANE=$2; shift 2;; --dry-run) DRY=1; shift;; --fund-only) FUND=1; shift;;
  *) echo "usage: $0 --plan <local run dir> [--lane onyx|mirror] [--dry-run] [--fund-only]" >&2; exit 2;; esac; done
[ -n "$PLAN" ] && [ -d "$PLAN" ] || { echo "--plan <finished local run dir> required" >&2; exit 2; }
ROOT=$(cd "$(dirname "$0")/.." && pwd)
case "$LANE" in
  onyx) RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1;;
  mirror) RPC=http://127.0.0.1:46657; CHAIN=dev;;
  *) echo "lane must be onyx or mirror" >&2; exit 2;;
esac
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
export PATH=$HOME/go/bin:$PATH
# bal retries until the RPC answers: a dropped read must not look like an empty account
bal() { local o t; for t in 1 2 3 4 5 6; do o=$(gnokey query "bank/balances/$1" -remote "$RPC" 2>&1)
  grep -q '^data: ' <<<"$o" && { sed -n 's/^data: "\([0-9]*\)ugnot"$/\1/p' <<<"$o"; return 0; }; sleep $((t*5)); done
  echo "balance of $1: RPC unreachable" >&2; return 1; }
# the plan must be complete local runs of every sample before any GNOT moves
python3 - "$PLAN" "$FUND" <<'PY' || exit 2
import json, os, sys
bad = []
names = ("tabtoken", "strongbox", "noticeboard", "taproom", "ledgerbridge")
if sys.argv[2] == "1":  # --fund-only: every target dir under the plan (e.g. <run>-a14/)
    names = [d for d in sorted(os.listdir(sys.argv[1])) if os.path.isfile(os.path.join(sys.argv[1], d, "run.json"))] or ["(none)"]
for s in names:
    f = os.path.join(sys.argv[1], s, "run.json")
    r = json.load(open(f)) if os.path.isfile(f) else {}
    if r.get("lane") != "local" or r.get("status") != "complete" or not r.get("target_gno_sha256"):
        bad.append(s)
if bad:
    sys.exit("--plan is not a complete local run for: " + ", ".join(bad))
PY
closed=1
gnokey query params/vm:p:run_submitters -remote "$RPC" 2>&1 | grep -q '^data: null' && closed=0
# per-key need in ugnot, measured from the plan run
NEED=$(python3 - "$PLAN" "$closed" <<'PY'
import json, os, sys
plan, closed = sys.argv[1], sys.argv[2] == "1"
need = {}
for s in sorted(os.listdir(plan)):
    f = os.path.join(plan, s, "run.json")
    if not os.path.isfile(f):
        continue
    r = json.load(open(f))
    state = {(x["result"]["func"], p): c["state"] for x in r["rows"] for p, c in x["result"]["cells"].items()}
    cost = lambda i: i.get("storage_delta_bytes", 0) * 100 + 50_000
    big = {}
    for i in r["inventory"]:
        if cost(i) > cost(big.get(i["role"], {})):
            big[i["role"]] = i
        w = i["for"].removeprefix("fix ").split()
        if closed and len(w) > 1 and w[1] == "P2":
            continue
        # the planner runs a cell the local lane saw refused on the shared clone
        if not i["for"].startswith("fix ") and len(w) == 3 and w[2] == "#1" and (
                state.get((w[0], w[1])) in ("green", "blocked") or (w[1] == "P1" and state.get((w[0], w[1])) == "n/a")):
            continue
        need[i["signer"]] = need.get(i["signer"], 0) + cost(i)
    for role, i in big.items():  # shared clone + helpers forwarding every row (x2), plus one spare set
        need[i["signer"]] = need.get(i["signer"], 0) + (2 if role == "clone" else 4) * cost(i)
    for t in r["txs"]:
        if closed and t["persona"] == "P2":
            continue
        need[t["key"]] = need.get(t["key"], 0) + (t.get("gas_used", 0) * 3 // 2 + 999) // 1000 + 1
for k, v in sorted(need.items()):
    print(k, v)
PY
)
declare -A ADDR=([wgt-owner]=g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug [wgt-stranger]=g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd
  [wgt-runner]=g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv [wgt-hopper]=g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40
  [wgt-attacker]=g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys)
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
RESERVE=10000000
total=0; plan_sends=()
while read -r key need; do
  [ -n "${ADDR[$key]:-}" ] || continue
  want=$(( need * 3 / 2 )); have=$(bal "${ADDR[$key]}") || exit 3; have=${have:-0}
  top=$(( want > have ? want - have : 0 ))
  printf '%-13s need %10d  want(1.5x) %10d  has %10d  top-up %10d ugnot\n' "$key" "$need" "$want" "$have" "$top"
  [ $top -gt 0 ] && { plan_sends+=("$key:$top"); total=$(( total + top )); }
done <<< "$NEED"
dep=$(bal $DEP) || exit 3; dep=${dep:-0}
echo "total need $(echo "$NEED" | awk '$1 ~ /^wgt-(owner|stranger|runner|hopper|attacker)$/ {t+=$2} END {print t+0}') ugnot (before the 1.5x margin)"
echo "wgt-deployer has $dep ugnot; top-ups $total + reserve $RESERVE"
[ $(( total + RESERVE )) -le "$dep" ] || { echo "not enough on wgt-deployer: another faucet drip needed to $DEP" >&2; exit 3; }
[ $DRY -eq 1 ] && { echo "dry run: nothing sent"; exit 0; }
OUT=$ROOT/evidence/deploy/fund-$LANE-$(date -u +%Y%m%dT%H%M%SZ); mkdir -p "$OUT"
for s in "${plan_sends[@]}"; do
  key=${s%%:*}; amt=${s##*:}
  gnokey maketx send -send "${amt}ugnot" -to "${ADDR[$key]}" -gas-fee 2000ugnot -gas-wanted 2000000 \
    -chainid "$CHAIN" -remote "$RPC" -broadcast -insecure-password-stdin -home "$GNOHOME" wgt-deployer \
    < "$GNOHOME/.password" 2>&1 | sed "s#$HOME#~#g" > "$OUT/send-$key.txt"
  grep -q '^OK!' "$OUT/send-$key.txt" || { echo "send to $key failed, see $OUT/send-$key.txt" >&2; exit 1; }
  echo "sent $amt ugnot to $key"
done
[ $FUND -eq 1 ] && { echo "funded for $PLAN: no audit run (--fund-only)"; exit 0; }
exec "$ROOT/scripts/audit-samples.sh" --lane "$LANE" --plan "$PLAN"
