#!/usr/bin/env python3
"""Read-only liveness check of the registry on onyx-1.

    python3 scripts/check-onyx-live.py [--registry https://onyx.testnets.gno.land/r/<addr>/whogoes]

Fetches the registry's home page, audits 1-4, the SetAdmin row page of audit 1 and the
:rules page through gnoweb (plain HTTP GETs; no key, no transaction) and checks that each
still shows what the README and the judge page say it shows.

Outcomes, per page, after retries with backoff:
  ok       HTTP 200 and every expected string present
  FAIL     a definite answer that contradicts the evidence: HTTP 404, or HTTP 200
           with an expected string missing
  warning  the testnet did not answer (timeout, connection error, HTTP 5xx/429):
           reported, never failed - onyx-1 is a public testnet whose RPC has timed
           out before (evidence/freeze/onyx-20261211T232935Z/freeze.log)
Exit 1 only when a page FAILs. Writes a Markdown table to $GITHUB_STEP_SUMMARY if set.
"""
import argparse
import html
import os
import sys
import time
import urllib.error
import urllib.request

REGISTRY = "https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
UA = "whogoes-onyx-check/1.0 (+https://github.com/edycutjong/whogoes)"

# page suffix -> strings that must appear (after HTML unescaping); each is backed by a committed file
PAGES = [
    # FileAudit is open to any address, so the total in the footer can grow without us; the curator
    # count cannot (a2a r07). Check the version and the curator count, never the total.
    ("", ["registry v1.0.3 · ", " · 4 by the curator", "JVaH640J"]),          # evidence/deploy/onyx-20261211T232950Z
    (":a/1", ["Audit 1", "tabtoken", "LET IN", "height 1806827"]),             # runs/onyx-tpwmt6/tabtoken/filed-onyx.json
    (":a/1/f/SetAdmin", ["JVaH640J", "PkLfgYlt"]),                             # runs/onyx-tpwmt6/tabtoken/run.json
    (":a/2", ["Audit 2", "strongbox", "height 1806830"]),
    (":a/3", ["Audit 3", "ledgerbridge", "height 1806832"]),
    (":a/4", ["Audit 4", "noticeboard", "height 1806834"]),
    (":rules", ["How a cell is decided"]),
]
DELAYS = [0, 15, 45, 90]  # seconds before each attempt
BUDGET = 15 * 60          # whole-run budget in seconds: a dead testnet must end in warnings, not a job timeout


def probe(url, markers, timeout):
    """One GET -> ('ok'|'wrong'|'404'|'infra', detail)."""
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            body = html.unescape(r.read().decode("utf-8", "replace"))
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return "404", "HTTP 404"
        return "infra", f"HTTP {e.code}"
    except Exception as e:  # noqa: BLE001 - timeouts, resets, DNS: the testnet did not answer
        return "infra", f"{type(e).__name__}: {e}"
    missing = [m for m in markers if m not in body]
    return ("wrong", "missing " + ", ".join(repr(m) for m in missing)) if missing else ("ok", "HTTP 200, all expected text")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--registry", default=REGISTRY)
    ap.add_argument("--timeout", type=int, default=45)
    ap.add_argument("--budget", type=int, default=BUDGET)
    a = ap.parse_args()
    rows, fails, warns = [], 0, 0
    start, unanswered = time.monotonic(), 0
    for suffix, markers in PAGES:
        url = a.registry + suffix
        outcome, detail = "infra", "not tried: time budget spent on a testnet that did not answer"
        # once two pages in a row got no answer, give the rest one attempt each
        delays = DELAYS if unanswered < 2 else DELAYS[:1]
        for i, d in enumerate(delays, 1):
            if time.monotonic() - start + d + a.timeout > a.budget:
                break
            time.sleep(d)
            outcome, detail = probe(url, markers, a.timeout)
            print(f"{suffix or 'home'} attempt {i}: {outcome} ({detail})", flush=True)
            if outcome == "ok":
                break
        unanswered = unanswered + 1 if outcome == "infra" else 0
        if outcome == "ok":
            verdict = "ok"
        elif outcome == "infra":
            verdict, warns = "warning", warns + 1
            print(f"::warning title=onyx-1 did not answer::{url} - {detail}")
        else:
            verdict, fails = "FAIL", fails + 1
            print(f"::error title=onyx-1 page contradicts the evidence::{url} - {detail}")
        rows.append((suffix or "home", verdict, detail, url))
    summary = ["### onyx-1 registry, read-only liveness", "", "| page | result | detail |", "|---|---|---|"]
    summary += [f"| [`{p}`]({u}) | {v} | {d} |" for p, v, d, u in rows]
    summary += ["", f"{len(rows) - fails - warns} ok · {warns} unanswered (warning, not failed) · {fails} failed. "
                "No key and no transaction: plain GETs of gnoweb pages."]
    print("\n".join(summary))
    if os.environ.get("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as f:
            f.write("\n".join(summary) + "\n")
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
