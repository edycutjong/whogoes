#!/usr/bin/env python3
"""Twice-from-clean check: two `wgt audit` runs of the same targets on two
clean chains must agree on every matrix, every tx (outcome, gas, panic), every
observed effect and refusal attribution, and every A10 fix verdict.
    scripts/compare-runs.py <run-dir-A> <run-dir-B>   (exit 1 on any difference)"""
import json, os, sys

a_dir, b_dir = sys.argv[1], sys.argv[2]
targets = sorted(d for d in os.listdir(a_dir) if os.path.isfile(os.path.join(a_dir, d, "run.json")))
n = dict(matrices=0, txs=0, observations=0, fixes_verified=0, reds=0)
diffs = []
for s in targets:
    a = json.load(open(os.path.join(a_dir, s, "run.json")))
    b = json.load(open(os.path.join(b_dir, s, "run.json")))
    body = lambda d: [l for l in open(os.path.join(d, s, "matrix.tsv")) if not l.startswith("#")]  # header names the run id
    if body(a_dir) != body(b_dir):
        diffs.append(f"{s}: matrix")
    n["matrices"] += 1
    key = lambda t: (t["func"], t["persona"], t["attempt"], t["ok"], t.get("gas_used"), t.get("panic"))
    ta, tb = [key(t) for t in a["txs"]], [key(t) for t in b["txs"]]
    if ta != tb:
        diffs.append(f"{s}: txs differ")
    n["txs"] += len(ta)
    for ra, rb in zip(a["rows"], b["rows"]):
        for p, oa in ra["observed"]["obs"].items():
            for x, y in zip(oa, rb["observed"]["obs"].get(p, [])):
                n["observations"] += 1
                ax = (x.get("attr") or {}).get("kind"), (x.get("attr") or {}).get("func")
                ay = (y.get("attr") or {}).get("kind"), (y.get("attr") or {}).get("func")
                if x.get("effect") != y.get("effect") or ax != ay or x["ok"] != y["ok"]:
                    diffs.append(f"{s} {ra['result']['func']} {p}: effect/attribution")
        n["reds"] += sum(1 for c in ra["result"]["cells"].values() if c["state"] == "red")
    fa = [(f["func"], f["verified"]) for f in a.get("fix") or []]
    fb = [(f["func"], f["verified"]) for f in b.get("fix") or []]
    if fa != fb:
        diffs.append(f"{s}: fix verdicts")
    n["fixes_verified"] += sum(1 for f in fa if f[1])
print(f"{os.path.basename(a_dir.rstrip('/'))} vs {os.path.basename(b_dir.rstrip('/'))}: " +
      " · ".join(f"{v} {k}" for k, v in n.items()) + f" · {len(diffs)} differences")
for d in diffs:
    print("DIFF", d)
sys.exit(1 if diffs else 0)
