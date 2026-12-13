#!/usr/bin/env python3
"""Check that the live site serves exactly the committed site/ directory.

    python3 scripts/check-site-live.py [--url https://whogoes.edycu.dev] [--dir site] [--claim "..."]

Every file under site/ is fetched from the live URL and its SHA-256 compared with the
committed copy; each directory index is also fetched at its pretty URL (/, /deck/,
/judge/, /architecture/). The judge page must carry the claim sentence, and every page
must name the live URL as its canonical. A mismatch is retried with backoff (a fresh
production deployment can take a moment to reach every edge) before it fails.
Standard library only; read-only.
"""
import argparse
import hashlib
import os
import sys
import time
import urllib.parse
import urllib.request

UA = "whogoes-site-check/1.0 (+https://github.com/edycutjong/whogoes)"


def fetch(url, timeout=30):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Cache-Control": "no-cache"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.status, r.read()


def sha(b):
    return hashlib.sha256(b).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", default="https://whogoes.edycu.dev")
    ap.add_argument("--dir", default="site")
    ap.add_argument("--claim", default=os.environ.get("CLAIM", ""))
    ap.add_argument("--attempts", type=int, default=6)
    a = ap.parse_args()
    base = a.url.rstrip("/")

    want = {}  # url path -> sha256 of the committed file
    for root, _, files in os.walk(a.dir):
        for f in files:
            rel = os.path.relpath(os.path.join(root, f), a.dir).replace(os.sep, "/")
            digest = sha(open(os.path.join(root, f), "rb").read())
            want["/" + urllib.parse.quote(rel)] = digest
            if f == "index.html":
                want["/" + urllib.parse.quote(rel[: -len("index.html")])] = digest

    pending = dict(want)
    for attempt in range(1, a.attempts + 1):
        bad = {}
        for path, digest in sorted(pending.items()):
            try:
                status, body = fetch(base + path)
                got = sha(body) if status == 200 else f"HTTP {status}"
            except Exception as e:  # noqa: BLE001 - every failure is reported, then retried
                got = f"{type(e).__name__}: {getattr(e, 'code', '') or e}"
            if got != digest:
                bad[path] = got
        print(f"attempt {attempt}: {len(pending) - len(bad)}/{len(pending)} identical")
        pending = {p: want[p] for p in bad}
        if not pending:
            break
        if attempt < a.attempts:
            time.sleep(min(10 * 2 ** (attempt - 1), 120))
    for path in sorted(pending):
        print(f"MISMATCH {path}: committed {want[path][:12]}, live {bad[path][:40]}")
    if pending:
        return 1
    print(f"OK {len(want)} URLs byte-identical to {a.dir}/ ({sum(1 for p in want if not p.endswith('/'))} files + "
          f"{sum(1 for p in want if p.endswith('/'))} pretty URLs) at {base}")

    errors = []
    for page in ("/", "/deck/", "/judge/", "/architecture/"):
        body = fetch(base + page)[1].decode("utf-8")
        if f'<link rel="canonical" href="{base}{page}">' not in body:
            errors.append(f"{page}: canonical is not {base}{page}")
        if f'<meta property="og:url" content="{base}{page}">' not in body:
            errors.append(f"{page}: og:url is not {base}{page}")
    if a.claim:
        judge = fetch(base + "/judge/")[1].decode("utf-8")
        if a.claim not in judge:
            errors.append("/judge/: the claim sentence is missing")
        else:
            print("OK /judge/ carries the claim sentence")
    for e in errors:
        print("FAIL", e)
    if not errors:
        print("OK canonical + og:url name the live URL on /, /deck/, /judge/, /architecture/")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
