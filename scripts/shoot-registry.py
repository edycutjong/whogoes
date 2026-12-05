#!/usr/bin/env python3
"""Screenshot the registry pages on gnoweb, desktop (1280) and phone (390),
full page, and record each page's horizontal overflow and image count.

  python3 scripts/shoot-registry.py --web http://127.0.0.1:8898 --out evidence/screens/local-<ts>
"""
import argparse, json, pathlib
from playwright.sync_api import sync_playwright

DEP = "g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94"
ATK = "g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"
PAGES = [
    ("home", f"/r/{DEP}/whogoes"),
    ("audit-tabtoken", f"/r/{DEP}/whogoes:a/1"),
    ("row-setadmin", f"/r/{DEP}/whogoes:a/1/f/SetAdmin"),
    ("audit-noticeboard", f"/r/{DEP}/whogoes:a/3"),
    ("audit-taproom", f"/r/{DEP}/whogoes:a/4"),
    ("audit-ledgerbridge", f"/r/{DEP}/whogoes:a/5"),
    ("audit-a14", f"/r/{DEP}/whogoes:a/6"),
    ("community", f"/r/{DEP}/whogoes:community"),
    ("rules", f"/r/{DEP}/whogoes:rules"),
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
                h1: (document.querySelector('h1')||{}).innerText || ''})""")
            f = out / f"{name}-{tag}.png"
            pg.screenshot(path=str(f), full_page=True)
            report.append({"page": name, "path": path, "viewport": tag, "status": r.status if r else None,
                           "h_overflow_px": m["sw"] - m["iw"], "svg_images": m["imgs"], "broken_images": m["broken"], "h1": m["h1"], "png": f.name})
        ctx.close()
    b.close()
(out / "report.json").write_text(json.dumps(report, indent=1))
for r in report:
    print(f'{r["viewport"]:8} {r["status"]} overflow={r["h_overflow_px"]:4} svg={r["svg_images"]} broken={r["broken_images"]} {r["page"]}')
