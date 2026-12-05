# Evidence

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
| `runs/local-tpjtzt`, `runs/local-tpju33` | `wgt audit` of all five samples as five personas (`scripts/audit-samples.sh --lane local`), each run on a freshly reset chain, built from commit fee4276: one fresh clone per cell, generated hop/lure/MsgRun sources under `<sample>/gen/`, one raw receipt per tx under `<sample>/raw/`, `run.json` (observations, effects, refusal attributions, `repro[]`, A10 `fix[]`), `matrix.tsv` (first line names the lane). `compare.txt` = `wgt expect` vs `samples/expected.tsv`: 12/12 rows, 60 cells, 0 false red, 0 false green. `runs/compare-local-tpjtzt-tpju33.txt` = `scripts/compare-runs.py`: the two clean-chain runs agree on 70 txs (outcome + gas), 64 observations, 3 reds, 2 verified fixes |
| `runs/local-tpju68` | the Onyx **cell planner** on the local lane, planned from `local-tpju33` (`audit-samples.sh --plan`): cells the local lane saw refused share one clone per sample, every expected success gets a fresh clone, gas-wanted = local gas × 1.5 — 12/12, 0 divergences, 0 lane disagreements; 62 addpkgs vs 95 and ≈ 35.7 vs ≈ 58.9 GNOT of storage at 100 ugnot/byte (both with the MsgRun cells the local lane runs). `local-tpju33/onyx-dry-run.txt` = `scripts/onyx-audit.sh --dry-run`: per-key top-ups for the Onyx run (P2 excluded, 1.5× margin, 10 GNOT reserve), read against live onyx-1 balances (all 0) |
| `runs/mirror-tpju90`, `deploy/mirror-*` | the remote-lane path end to end on a **second clean gnodev** (lane `mirror`, port 46657, a stand-in for Onyx — **not Onyx**, chain id `dev`): originals deployed there, then `wgt audit --lane mirror --plan local-tpju33` typechecked each of its 62 packages on the local lane before the remote addpkg (`raw/*typecheck-local*`), re-checked live before every tx, ran the planner and the lane check — 12/12, 0 false red, 0 false green, 0 divergences, 0 lane disagreements, 2 fixes verified . What the mirror cannot exercise: Onyx's MsgRun allowlist (there P2 is grey `msgrun-closed` and sends nothing; on the mirror, as on local, P2 runs and can be latent), the up-to-5-minute inert → live wait, and real Onyx gas/storage prices |
| `experiments/s3-boundary-*` | an exported **non-crossing** setter: MsgCall fails ("internal error"), but a stranger's hop realm and a MsgRun script both write the realm's state (declaring-borrow) — the measurement behind the "open — any realm" row |
| `experiments/guard-msgrun-*` | `MustBeDirectUser` refuses a MsgRun script (panic frame in `p/…/whogoes/whogoes.gno`), while an `IsUser()` check admits it; a clone path whose last element is not the package name is rejected |
| `experiments/parsecheck-onyx.txt` | go/parser reads every file of 12 live onyx-1 realms (counts only) |
| `oracle/settle-*` | the one disagreement between the written expectation and the blind oracle, settled by a hand-written tx |
| `tests/` | `go test` + `gno test` logs and counts (`scripts/test-all.sh`) |
