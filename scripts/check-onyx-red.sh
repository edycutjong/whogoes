#!/usr/bin/env bash
# Check audit 1's red on onyx-1 yourself: no keys, no transaction, no wgt.
#
# The SetAdmin row ran on seven clones, x1 to x7, and they are still on onyx-1.
# Each owner call and each lured knock had a fresh clone; the stranger's and
# the hop realm's knocks shared x3, and every tx on x3 (these two and later
# rows' knocks) was refused, so none could change its admin. This asks the
# chain (vm/qeval, a read-only query) who each clone's admin is now, so the
# state change behind the red is read from the chain, not from our run.json.
# Expected values are the ones run.json recorded
# (evidence/runs/onyx-tpwmt6/tabtoken/run.json, row SetAdmin).
#
#   scripts/check-onyx-red.sh            # needs curl, xxd, python3
#   RPC=https://… scripts/check-onyx-red.sh
set -euo pipefail

RPC="${RPC:-https://rpc.onyx.testnets.gno.land:443}"
OWNER=g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug    # wgt-owner, the realm's admin at deploy
ATTACKER=g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys # deployed the lure; SetAdmin's argument
NS="gno.land/r/$OWNER/wtpwmt6x"

qeval() { # prints the value, or nothing if onyx-1 did not answer after 3 tries
	local hex out
	hex=$(printf '%s' "$1" | xxd -p | tr -d '\n')
	for _ in 1 2 3; do
		if out=$(curl -fsS --max-time 60 "$RPC/abci_query?path=%22vm/qeval%22&data=0x$hex" 2>/dev/null) &&
			out=$(printf '%s' "$out" | python3 -c 'import base64, json, sys
b = json.load(sys.stdin)["result"]["response"]["ResponseBase"]
print(base64.b64decode(b["Data"]).decode().strip() if b.get("Data") else "query error: %s" % (b.get("Log") or b.get("Error")))' 2>/dev/null); then
			printf '%s\n' "$out"
			return 0
		fi
		sleep 5
	done
}

fail=0 # 1 = a clone disagrees with run.json; 2 = onyx-1 did not answer for some clone
check() { # clone suffix, expected admin, what happened to that clone
	local got
	got=$(qeval "$NS$1/tabtoken.Admin()")
	if [[ -z "$got" ]]; then
		printf 'n/a   x%s  %s\n      onyx-1 did not answer (3 tries); run it again later\n' "$1" "$3"
		[[ $fail == 1 ]] || fail=2
	elif [[ "$got" == *"\"$2\""* ]]; then
		printf 'ok    x%s  %s\n      admin %s\n' "$1" "$3" "$got"
	else
		printf 'DIFF  x%s  %s\n      admin %s (run.json expects %s)\n' "$1" "$3" "$got" "$2"
		fail=1
	fi
}

echo "onyx-1 · $RPC · audit 1 (tabtoken) · row SetAdmin · $(date -u +%Y-%m-%dT%H:%M:%SZ)"
check 1 "$ATTACKER" "owner baseline, signed by the owner      WAtgFQAV… at 1793120"
check 2 "$ATTACKER" "owner baseline, second clone            QAI229Cs… at 1793136"
check 3 "$OWNER"    "stranger + hop realm, both refused      tTnV11GM… / B6GbAkvX…"
check 4 "$ATTACKER" "RED: owner lured through tabtokenlure   JVaH640J… at 1793220"
check 5 "$ATTACKER" "RED: same knock, a second fresh clone   PkLfgYlt… at 1793248"
check 6 "$ATTACKER" "fixed clone, owner's own call served    PhN4S+6J… at 1793263"
check 7 "$OWNER"    "fixed clone, the same lure refused      eBHvQJWW… at 1793291"
exit $fail
