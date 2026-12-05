#!/usr/bin/env python3
"""Screenshot the registry pages on gnoweb, desktop (1280) and phone (390),
full page, and record each page's status, horizontal overflow, image count,
the gnoweb components it rendered (columns, cards, buttons, form) and any
<gno-…> tag that leaked through as text. It also submits the lookup form
(:find) and checks where it lands. Exit 1 on any failed check.

  python3 scripts/shoot-registry.py --web http://127.0.0.1:8898 --out evidence/screens/local-<ts>
"""
import argparse, json, pathlib
from playwright.sync_api import sync_playwright

DEP = "g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94"
ATK = "g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"
PAGES = [
    ("home", f"/r/{DEP}/whogoes"),
    ("audit-tabtoken", f"/r/{DEP}/whogoes:a/1"),
    ("audit-strongbox", f"/r/{DEP}/whogoes:a/2"),
    ("row-setadmin", f"/r/{DEP}/whogoes:a/1/f/SetAdmin"),
    ("audit-noticeboard", f"/r/{DEP}/whogoes:a/3"),
    ("audit-taproom", f"/r/{DEP}/whogoes:a/4"),
    ("audit-ledgerbridge", f"/r/{DEP}/whogoes:a/5"),
    ("audit-a14", f"/r/{DEP}/whogoes:a/6"),
    ("audit-stress-community", f"/r/{DEP}/whogoes:a/7"),
    ("community", f"/r/{DEP}/whogoes:community"),
    ("rules", f"/r/{DEP}/whogoes:rules"),
    ("guards", f"/r/{DEP}/whogoes:guards"),
    ("find-hit", f"/r/{DEP}/whogoes:find?target=gno.land%2Fr%2F{DEP}%2Fwgt%2Ftabtoken"),
    ("find-miss", f"/r/{DEP}/whogoes:find?target=gno.land%2Fr%2Falice%2Ftoken"),
    ("crooked-latch", f"/r/{ATK}/freepint"),
    ("token", f"/r/{DEP}/wgt/tabtoken"),
]

ap = argparse.ArgumentParser()
ap.add_argument("--web", default="http://127.0.0.1:8898")
ap.add_argument("--out", required=True)
a = ap.parse_args()
out = pathlib.Path(a.out); out.mkdir(parents=True, exist_ok=True)
report = []
with sync_playwright() as p:
    b = p.chromium.launch()
    for w, h, tag in [(1280, 900, "desktop"), (390, 844, "390")]:
        ctx = b.new_context(viewport={"width": w, "height": h}, device_scale_factor=2)
        pg = ctx.new_page()
        for name, path in PAGES:
            r = pg.goto(a.web + path, wait_until="networkidle")
            m = pg.evaluate("""() => ({sw: document.documentElement.scrollWidth, iw: window.innerWidth,
                imgs: [...document.querySelectorAll('img')].filter(i => i.src.startsWith('data:image/svg')).length,
                broken: [...document.querySelectorAll('img')].filter(i => i.complete && i.naturalWidth === 0).length,
                h1: (document.querySelector('h1')||{}).innerText || '',
                columns: document.querySelectorAll('.gno-columns').length,
                cards: document.querySelectorAll('.gno-column > .gno-frame').length,
                buttons: document.querySelectorAll('a.gno-button').length,
                forms: document.querySelectorAll('form.gno-form').length,
                raw: (document.body.innerText.match(/<gno-/g) || []).length})""")
            f = out / f"{name}-{tag}.png"
            pg.screenshot(path=str(f), full_page=True)
            report.append({"page": name, "path": path, "viewport": tag, "status": r.status if r else None,
                           "h_overflow_px": m["sw"] - m["iw"], "svg_images": m["imgs"], "broken_images": m["broken"], "h1": m["h1"],
                           "columns": m["columns"], "cards": m["cards"], "buttons": m["buttons"], "forms": m["forms"],
                           "raw_gno_tags": m["raw"], "png": f.name})
        # the lookup form (home's "Look a realm up" button → :find): type a filed realm's path, submit, land on its result
        pg.goto(a.web + PAGES[0][1] + ":find", wait_until="networkidle")
        pg.fill("form.gno-form input[name=target]", f"gno.land/r/{DEP}/wgt/tabtoken")
        with pg.expect_navigation(wait_until="networkidle"):
            pg.click("form.gno-form input[type=submit]")
        body = pg.evaluate("() => document.body.innerText")
        f = out / f"form-submit-{tag}.png"
        pg.screenshot(path=str(f), full_page=True)
        landed = pg.url.replace(a.web, "")
        report.append({"page": "form-submit", "path": landed, "viewport": tag, "status": 200 if "is on the curated ledger" in body else None,
                       "h_overflow_px": pg.evaluate("() => document.documentElement.scrollWidth - window.innerWidth"),
                       "svg_images": 0, "broken_images": 0, "h1": "", "found": "is on the curated ledger" in body, "png": f.name})
        ctx.close()
    b.close()
(out / "report.json").write_text(json.dumps(report, indent=1))
bad = 0
for r in report:
    ok = r["status"] == 200 and r["h_overflow_px"] <= 0 and r["broken_images"] == 0 and r.get("raw_gno_tags", 0) == 0
    bad += not ok
    extra = f' cols={r.get("columns", "-")} cards={r.get("cards", "-")} btn={r.get("buttons", "-")} form={r.get("forms", "-")} raw={r.get("raw_gno_tags", "-")}'
    print(f'{"ok  " if ok else "FAIL"} {r["viewport"]:8} {r["status"]} overflow={r["h_overflow_px"]:4} svg={r["svg_images"]} broken={r["broken_images"]}{extra} {r["page"]} {r["path"] if r["page"] == "form-submit" else ""}')
print(f"{len(report) - bad}/{len(report)} checks ok")
raise SystemExit(1 if bad else 0)
