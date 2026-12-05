# Evidence

## Start here (canonical evidence, one line each)
- **The matrix:** `runs/local-tpk3dm/` — five sample audits, 12/12 rows vs `samples/expected.tsv`, 60 cells, 0 false red, 0 false green (`wgt expect`). Re-derivable from a clean chain with `scripts/registry-local.sh` (≈ 2.5 min).
- **The headline demo:** `demo/local-20261205T050546Z/` (free pint) and `screens/local-20261205T050551Z/` (22 gnoweb screenshots).
- **Tests:** `tests/summary.txt` (go 62, gno 33, lint 0).
- Every other `runs/` and `deploy/` folder below is an earlier step of the same pipeline (clone fidelity, two-clean-chain comparison, the cell planner, the mirror lane); the table says which claim each one backs.
- **Lane honesty:** every transaction here is on a local gnodev chain at the Onyx commit, or its mirror. None is on onyx-1 yet.

Every number Who Goes There states comes from a file here. Hashes are tagged by lane and never mixed:
**local** = gnodev built from the Onyx commit `296f29ac3` (fresh chain per run, the six testnet keys premined);
**mirror** = a second local gnodev at the same commit (port 46657) standing in for Onyx in tests; **onyx** = the `onyx-1`
testnet. As of 2026-12-05 every transaction below is **local** or **mirror**: the Onyx keys are not funded yet, so nothing
here claims an Onyx deploy. `scripts/onyx-p1a.sh` then `scripts/onyx-audit.sh` run the same steps on Onyx once they are.

| Folder | What it proves |
|---|---|
| `precheck/` | the chain primitives (addpkg, qfile, qfuncs, MsgRun, hop realm, hostile lure) — see its README |
| `deploy/local-20261205T003029Z`, `deploy/local-20261205T003048Z` | `p/whogoes` + the five sample originals deployed by wgt-deployer, each polled until `live`; two clean chains, identical heights, gas and storage |
| `runs/local-tpjqr1`, `runs/local-tpjqrk` | `wgt clone` of each sample: source read back with `vm/qfile`, address literals rewritten to the sandbox owner (`clone.diff`), addpkg by wgt-owner, live, read back byte-identical (`clone.json`); the two runs are a deterministic replay on two clean chains |
| `runs/local-tpjurk`, `runs/local-tpjuuv` | `wgt audit` of all five samples as five personas (`scripts/audit-samples.sh --lane local`), each run on a freshly reset chain, built from commit 1a99f4b: one fresh clone per cell, generated hop/lure/MsgRun sources under `<sample>/gen/`, one raw receipt per tx under `<sample>/raw/`, `run.json` (observations, effects, refusal attributions, `repro[]`, A10 `fix[]`), `matrix.tsv` (first line names the lane). `compare.txt` = `wgt expect` vs `samples/expected.tsv`: 12/12 rows, 60 cells, 0 false red, 0 false green. `runs/compare-local-tpjurk-tpjuuv.txt` = `scripts/compare-runs.py`: the two clean-chain runs agree on 70 txs (outcome + gas), 64 observations, 3 reds, 2 verified fixes |
| `runs/local-tpjuxw` | the Onyx **cell planner** on the local lane, planned from `local-tpjuuv` (`audit-samples.sh --plan`): cells the local lane saw refused share one clone per sample, every expected success gets a fresh clone, gas-wanted = local gas × 1.5 — 12/12, 0 divergences, 0 lane disagreements; 62 addpkgs vs 95 and ≈ 35.7 vs ≈ 58.9 GNOT of storage at 100 ugnot/byte (both with the MsgRun cells the local lane runs). `local-tpjuuv/onyx-dry-run.txt` = `scripts/onyx-audit.sh --dry-run`: per-key top-ups for the Onyx run (P2 excluded, 1.5× margin, 10 GNOT reserve), read against live onyx-1 balances (all 0) |
| `runs/mirror-tpjv0n`, `deploy/mirror-*` | the remote-lane path end to end on a **second clean gnodev** (lane `mirror`, port 46657, a stand-in for Onyx — **not Onyx**, chain id `dev`): originals deployed there, then `wgt audit --lane mirror --plan local-tpjuuv` typechecked each of its 62 packages on the local lane before the remote addpkg (`raw/*typecheck-local*`), re-checked live before every tx, ran the planner and the lane check — 12/12, 0 false red, 0 false green, 0 divergences, 0 lane disagreements, 2 fixes verified . What the mirror cannot exercise: Onyx's MsgRun allowlist (there P2 is grey `msgrun-closed` and sends nothing; on the mirror, as on local, P2 runs and can be latent), the up-to-5-minute inert → live wait, and real Onyx gas/storage prices |
| `experiments/s3-boundary-*` | an exported **non-crossing** setter: MsgCall fails ("internal error"), but a stranger's hop realm and a MsgRun script both write the realm's state (declaring-borrow) — the measurement behind the "open — any realm" row |
| `experiments/guard-msgrun-*` | `MustBeDirectUser` refuses a MsgRun script (panic frame in `p/…/whogoes/whogoes.gno`), while an `IsUser()` check admits it; a clone path whose last element is not the package name is rejected |
| `experiments/parsecheck-onyx.txt` | go/parser reads every file of 12 live onyx-1 realms (counts only) |
| `oracle/settle-*` | the one disagreement between the written expectation and the blind oracle, settled by a hand-written tx |
| `tests/` | `go test` + `gno test` logs and counts (`scripts/test-all.sh`) |

## P1c — registry, the free pint, real realms (local lane, 2026-12-05)
Everything below was produced by one command from a clean gnodev chain at the Onyx commit:
`scripts/registry-local.sh` (clean chain → deploy p/whogoes + 5 samples + the registry → audit → file → A14 audit → self-audit → coverage → demo → stress).
**Local-lane hashes, not Onyx.** The Onyx registry runs the same order with `scripts/registry-onyx.sh` once the deploy keys are funded.
- `runs/local-tpk3dm/` — the five sample audits (12/12 vs expected.tsv, 0 false red, 0 false green) and, per target, `payload.wgt1` (what was filed) + `filed-local.json`/`.txt` (the FileAudit receipt and the audit id).
- `runs/local-tpk3dm-a14/oracle/` — the one non-sample realm audited publicly (A14: its local matrix has only turned-away and not-reproducible cells; listed in `a14-cleared.txt`, and `wgt file` re-checks the run's cells before filing). Source read from onyx-1 with vm/qfile only; every tx went to the local clone.
- `runs/local-tpk3dm-self/whogoes/` — the registry audited by its own tool on the local lane (not filed): 4 rows: `AddCurator` is decided — the owner's call adds the curator (seen through the `IsCurator` getter) and every impostor is turned away (green ×4, refused by `p/…/whogoes` `MustBeCaller`); `FileAudit`, `RecordDemo` and `RecordCoverage` stay grey `baseline-refused` (the generated probe argument is not a valid payload, so even the owner's call is refused — the tool says so instead of guessing). Each registry clone used ≈ 84M gas, so this run is local only.
- `runs/local-tpk3dm/coverage/` — the RecordCoverage tx; `coverage/coverage.txt` — A15 counts over 60 sampled live onyx-1 user realms (counts only, no realm path). Real-realm matrices: the 17 cloneable live onyx-1 realms were re-scanned as local-lane clones with the classifier of commit 9a2bd5e (the `classifier:` line in `coverage.txt` and the cov1 text on the registry home name it): 17/17 complete, 0 red; one (the oracle above) is public here, the other 16 stay in the private scan log until their authors are told. The five seeded samples are fixtures, not real realms.
- `runs/local-tpk3dm/stress/` — a 32-row, 57 KB synthetic audit filed by a non-curator key (lands on community/ only) and every page that re-reads it rendering under the 3B query gas cap.
- `demo/local-20261205T050546Z/` — the free pint: admin before/after, the stranger's ClaimPint refused by the token ("unauthorized (origin)"), the owner's ClaimPint hijack, RecordDemo, and `h1-lt-h2.txt` (the audit was filed before the lure was signed).
- `screens/local-20261205T050551Z/` — gnoweb screenshots of 11 pages at 1280 px and 390 px (@2x) + `report.json` (HTTP status, horizontal overflow, inline SVG count per page): 22/22 HTTP 200, 0 horizontal overflow, 0 broken images.
