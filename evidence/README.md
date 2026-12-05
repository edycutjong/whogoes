# Evidence

Every number Who Goes There states comes from a file here. Hashes are tagged by lane and never mixed:
**local** = gnodev built from the Onyx commit `296f29ac3` (fresh chain per run, the six testnet keys premined);
**onyx** = the `onyx-1` testnet. As of 2026-12-05 every transaction below is **local**: the Onyx keys are not funded yet,
so nothing here claims an Onyx deploy. `scripts/onyx-p1a.sh` runs the same steps on Onyx once they are.

| Folder | What it proves |
|---|---|
| `precheck/` | the chain primitives (addpkg, qfile, qfuncs, MsgRun, hop realm, hostile lure) — see its README |
| `deploy/local-20261205T003029Z`, `deploy/local-20261205T003048Z` | `p/whogoes` + the five sample originals deployed by wgt-deployer, each polled until `live`; two clean chains, identical heights, gas and storage |
| `runs/local-tpjqr1`, `runs/local-tpjqrk` | `wgt clone` of each sample: source read back with `vm/qfile`, address literals rewritten to the sandbox owner (`clone.diff`), addpkg by wgt-owner, live, read back byte-identical (`clone.json`); the two runs are a deterministic replay on two clean chains |
| `experiments/s3-boundary-*` | an exported **non-crossing** setter: MsgCall fails ("internal error"), but a stranger's hop realm and a MsgRun script both write the realm's state (declaring-borrow) — the measurement behind the "open — any realm" row |
| `experiments/guard-msgrun-*` | `MustBeDirectUser` refuses a MsgRun script (panic frame in `p/…/whogoes/whogoes.gno`), while an `IsUser()` check admits it; a clone path whose last element is not the package name is rejected |
| `experiments/parsecheck-onyx.txt` | go/parser reads every file of 12 live onyx-1 realms (counts only) |
| `oracle/settle-*` | the one disagreement between the written expectation and the blind oracle, settled by a hand-written tx |
| `tests/` | `go test` + `gno test` logs and counts (`scripts/test-all.sh`) |
