# ⚖️ Who Goes There — for judges

**Security audit for Gno realms: knocks on each crossing function it can reproduce, as up to four impostors, and stamps who got in, with the tx hashes.**

*Ironclad reads the code; Who Goes There calls it.*

## The 30-second read: three live pages

1. **[Registry on onyx-1](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes)** · onyx-1 — The gate ledger for `SetAdmin`: a stranger and a hop realm TURNED AWAY; the owner, lured through a hostile realm, LET IN on two fresh clones.
2. **[The receipt on gnoscan](https://gnoscan.io/transactions/details?txhash=JVaH640JZmdgyv%2Fz3eLQEIjcxZuOcSqCYboxL5LP2pY%3D&chainId=onyx-1)** · onyx-1 · gnoscan — `JVaH640J…`: Success at block 1793220, the owner's address calling `SetAdmin` on the lure `wgt` generated, on an explorer we do not run.
3. **[The fix, re-tested](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes:a/1)** · onyx-1 — `unsafe.OriginCaller()` → `cur.Previous().Address()` on two fixed clones: the lure refused at 1793291, the owner's direct call served at 1793263.

**Receipts**, each with its file:

- **4** audits filed on the onyx-1 registry · onyx-1 · [evidence/runs/onyx-tpwmt6/*/filed-onyx.json](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6)
- **10/10** rows of the four complete samples match the written matrix: 0 false red, 0 false green · onyx-1 · [evidence/runs/onyx-tpwmt6/compare.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/compare.txt)
- **111** onyx-1 tx hashes, each with its height · onyx-1 · [evidence/runs/onyx-tpwmt6/](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6)
- **12/12** rows on the local lane at v1.0.4, 60 cells as written · local · [evidence/runs/local-tpwm9a/compare.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/local-tpwm9a/compare.txt)

This file mirrors https://whogoes.edycu.dev/judge/ (generated from the same evidence, at `c5f3fb8`). No wallet, no clone, no key: every page on the path is read-only. Every figure names its lane: **onyx-1** is the public Onyx testnet; **local** is a gnodev chain built from the Onyx commit `296f29a`.

## The full path: six pages

Open these in order. Under each, the file in this repo that holds the same hashes.

1. **[Registry home](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes)** · onyx-1 — Its gate ledger for `SetAdmin`, the fix panels, and the footer `registry v1.0.3 · 4 audits filed · 4 by the curator`: any address may file, so the total can grow without us; the curator count cannot. Its guard note on `p/whogoes` is limit 4 below.  
   receipt: [evidence/screens/onyx-20261213T074925Z/home-dark-3x.png (this page, captured)](https://github.com/edycutjong/whogoes/blob/main/evidence/screens/onyx-20261213T074925Z/home-dark-3x.png)
2. **[Audit 1: tabtoken](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes:a/1)** · onyx-1 — Its matrix: one red cell, the owner lured through a hostile realm on `SetAdmin`; the same knock on `Mint` is turned away. Below it, the fix line, re-tested on two fixed clones, one call each: one refuses the lure, the other still serves the owner's direct call.  
   receipt: [evidence/runs/onyx-tpwmt6/tabtoken/matrix.tsv](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/tabtoken/matrix.tsv)
3. **[The SetAdmin row](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes:a/1/f/SetAdmin)** · onyx-1 — Every hash of the row, the owner's baseline included, and the two fresh clones the lure got into.  
   receipt: [evidence/runs/onyx-tpwmt6/tabtoken/run.json](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/tabtoken/run.json)
4. **[The receipt on gnoscan](https://gnoscan.io/transactions/details?txhash=JVaH640JZmdgyv%2Fz3eLQEIjcxZuOcSqCYboxL5LP2pY%3D&chainId=onyx-1)** · onyx-1 · gnoscan — `JVaH640J…` on an explorer we do not run: Success at block 1793220, the owner's address calling `SetAdmin` on a hostile realm (the lure `wgt` generated, whose `SetAdmin` calls the clone's in the same transaction). The chain shows the transaction ran and who signed it; that its state change equals the owner's is what `wgt` read back from each clone (`effect` in `run.json`).  
   receipt: [evidence/runs/onyx-tpwmt6/tabtoken/run.json](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/tabtoken/run.json)
5. **[How a cell is decided](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes:rules)** · onyx-1 — Red needs an impostor to get the owner's exact effect on two fresh clones; green needs a refusal decided by who is calling or signing (on `SetAdmin`, an `OriginCaller` check: the signer); blocked, open and grey are never counted as either.  
   receipt: [README.md · Red, green, grey](https://github.com/edycutjong/whogoes#red-green-grey)
6. **[The free pint](https://whogoes.edycu.dev/#pint)** · local lane — The story on the landing page: the audit was filed at height 347, the tavern deployed at 433, the owner signed at 437, on the v1.0.2 freeze (the v1.0.4 rerun below has the same heights). Heights prove order, not time.  
   receipt: [evidence/demo/local-20261205T115652Z/](https://github.com/edycutjong/whogoes/tree/main/evidence/demo/local-20261205T115652Z)

> **If an onyx-1 page is slow or fails:** onyx-1 is a public testnet, and its RPC timed out on us on 12 Dec ([freeze.log](https://github.com/edycutjong/whogoes/blob/main/evidence/freeze/onyx-20261211T232935Z/freeze.log)); on 13 Dec at 13:34 UTC gnoweb answered 502 for our registry and for gno.land's own `r/gnoland/home` alike ([probe](https://github.com/edycutjong/whogoes/blob/main/evidence/precheck/onyx/gnoweb-probe-20261213T1334Z.txt)). The receipt under each step holds the same hashes and heights, and GitHub serves it even when the testnet does not.

Captures of steps 1 and 4 as onyx-1 and gnoscan served them (13 Dec 2026, 07:49 UTC): [`evidence/screens/onyx-20261213T074925Z/`](https://github.com/edycutjong/whogoes/tree/main/evidence/screens/onyx-20261213T074925Z); the page bodies of steps 1, 2, 3 and 5 as gnoweb served them an hour later: [`evidence/screens/onyx-20261213T084005Z-html/`](https://github.com/edycutjong/whogoes/tree/main/evidence/screens/onyx-20261213T084005Z-html).

## The receipt block

| Lane | Receipt | File |
|---|---|---|
| onyx-1 | **4** audits filed on the onyx-1 registry by the curator key: tabtoken 1806827, strongbox 1806830, ledgerbridge 1806832, noticeboard 1806834 | [evidence/runs/onyx-tpwmt6/*/filed-onyx.json](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6) |
| onyx-1 | **10/10** rows of the four complete samples match the written matrix on onyx-1: 0 false red, 0 false green (`compare.txt` counts all five: 11/12, the miss is taproom's grey `SetBarkeep`) | [evidence/runs/onyx-tpwmt6/compare.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/compare.txt) |
| onyx-1 | **111** onyx-1 transaction hashes in those four `run.json` files, each with its height: 50 probes and 61 clone, hop and lure deploys | [evidence/runs/onyx-tpwmt6/](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6) |
| local | **12/12** rows on the local lane at v1.0.4: 60 of 60 cells as written, 0 false red, 0 false green | [evidence/runs/local-tpwm9a/compare.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/local-tpwm9a/compare.txt) |
| onyx-1 | The planted red: `tabtoken.SetAdmin`, the owner lured through a hostile realm, let in on two fresh clones: [`JVaH640J…`](https://gnoscan.io/transactions/details?txhash=JVaH640JZmdgyv%2Fz3eLQEIjcxZuOcSqCYboxL5LP2pY%3D&chainId=onyx-1) at 1793220, [`PkLfgYlt…`](https://gnoscan.io/transactions/details?txhash=PkLfgYlt86Q%2BbMpsFSRL3OOVPOTXkXDWHlDnGF6Bu2w%3D&chainId=onyx-1) at 1793248. | [evidence/runs/onyx-tpwmt6/tabtoken/run.json](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/tabtoken/run.json) |
| onyx-1 | The fix, `unsafe.OriginCaller()` → `cur.Previous().Address()`, on two further fixed clones, one call each: the attack refused, [`eBHvQJWW…`](https://gnoscan.io/transactions/details?txhash=eBHvQJWWyNvgJAp%2BpdrRzyemyy6zyNGe8VUbrW54U2w%3D&chainId=onyx-1) at 1793291 (its clone's only tx); the owner's call served, [`PhN4S+6J…`](https://gnoscan.io/transactions/details?txhash=PhN4S%2B6JTMFd%2FikfR9aN97mrcriHrBj2RD2h28vgZLo%3D&chainId=onyx-1) at 1793263. | [evidence/runs/onyx-tpwmt6/tabtoken/run.json](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/tabtoken/run.json) |
| onyx-1 | The state behind that red, read from the chain rather than from `run.json`: `Admin()` on all seven `SetAdmin` clones (`vm/qeval`, read-only) matches what `run.json` recorded. The attacker holds admin on both lured clones; the owner still holds it on the fixed clone that refused the lure. Re-check it with `scripts/check-onyx-red.sh`. | [evidence/precheck/onyx/setadmin-qeval-20261213T1411Z.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/precheck/onyx/setadmin-qeval-20261213T1411Z.txt) |
| onyx-1 | 12 decidable hop and lured-owner cells across the four complete samples: 1 red (the planted one), 11 green. | [evidence/runs/onyx-tpwmt6/](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6) |
| onyx-1 | taproom did not finish. Its `SetPrice` row completed (all three impostors turned away); its last `SetBarkeep` clone stayed inert (not live after 300 s), so that row is grey `clone-failed` and taproom was not filed. `run.json` reads `complete` because the run closed with that row grey. | [evidence/runs/onyx-tpwmt6/taproom/run.json](https://github.com/edycutjong/whogoes/blob/main/evidence/runs/onyx-tpwmt6/taproom/run.json) |
| local | The free pint on the frozen v1.0.4 registry: the stranger refused, the owner's signature gave the attacker admin; filed 347 < tavern 433 < signed 437. | [evidence/demo/local-20261211T232843Z/](https://github.com/edycutjong/whogoes/tree/main/evidence/demo/local-20261211T232843Z) |
| repo | 95 Go test functions and 41 Gno tests pass, `gno lint` exits 0; CI re-runs them on every push. | [evidence/tests/summary.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/tests/summary.txt) |
| local | 17 of 60 sampled live onyx-1 realms were cloneable and scanned as local clones: 0 red, 8 open cells, realm names withheld; one with no red or open cell is named on the local-lane ledger (audit 6). None of the 17 calls `OriginCaller`, so this measures false reds, not detection. | [evidence/coverage/coverage.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/coverage/coverage.txt) |

### Which code made which evidence

| Lane | Receipt | File |
|---|---|---|
| onyx-1 | Which code made the onyx-1 evidence: audits 1 to 4 were run by `wgt` built from `11f98df` (the v1.0.4 code plus its evidence commit). | [evidence/runs/onyx-tpwmt6/](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6) |
| onyx-1 | Which code the registry runs, read back from onyx-1 (`vm/qfile`, read-only): its six `.gno` files are byte-identical to tag v1.0.3, the version its footer shows; against v1.0.4 only the `Version` line differs. Re-check it with `scripts/check-onyx-registry.sh`. | [evidence/precheck/onyx/registry-qfile-20261213.txt](https://github.com/edycutjong/whogoes/blob/main/evidence/precheck/onyx/registry-qfile-20261213.txt) |
| local | Which code made the local evidence: the local figures on this page are the frozen v1.0.4 run `local-tpwm9a`; the landing page, the deck and the video show the earlier frozen v1.0.2 run `local-tpkmf1`; the README hero's frames are the earlier local run `local-tpk3dm`, whose five matrices equal that run's. | [evidence/runs/local-tpwm9a/](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/local-tpwm9a) |
| repo | HEAD adds the review hardening listed under Freeze in the README. It changes no committed cell: CI re-decides all 900 cells of the 72 committed runs with HEAD's classifier and re-walks their 292 panic sites (`cmd/wgt/reclassify_test.go`), 0 differences. The v1.0.4 release binaries predate it (they also carry our six persona addresses). | [cmd/wgt/reclassify_test.go](https://github.com/edycutjong/whogoes/blob/main/cmd/wgt/reclassify_test.go) |

## Reproduce

**On your own realm** (a source build with your own six keys, on your local chain):

```bash
git clone https://github.com/edycutjong/whogoes && cd whogoes
$EDITOR internal/lane/lane.go scripts/lib.sh   # your six keys' addresses
go build -o wgt ./cmd/wgt
./wgt audit gno.land/r/<you>/realm --lane local --out ~/wgt-runs/realm
```

Needs Go 1.25, `gnokey`, a gnodev built from the Onyx commit `296f29ac3` and six local keys. Their addresses are compiled into `internal/lane/lane.go` (and listed in `scripts/lib.sh`) and only we hold those keys, so the six must first be replaced with keys you create, which is why this path builds from source ([README, Getting Started](https://github.com/edycutjong/whogoes#-getting-started); no key bootstrap ships yet, and this has not been tried on a second machine). Load your realm on that gnodev first, or add `--source onyx` to read one deployed on onyx-1 (`vm/qfile` only, no transaction there). Every knock goes to clones on your own chain. The [v1.0.4 release](https://github.com/edycutjong/whogoes/releases/tag/v1.0.4) binaries (SHA-256 each) carry our addresses and predate the review hardening listed under Freeze in the README.

**The deterministic replay** (not the product, no chain; the evidence workflow runs it daily):

```bash
git clone https://github.com/edycutjong/whogoes && cd whogoes
go run ./cmd/wgt expect --lane local evidence/runs/local-tpwm9a
# → 12/12 rows match · 60 cells compared · 0 false red · 0 false green · 0 other mismatches (lane local, 5 matrices)
```

It re-compares a committed run with the written oracle and must reproduce `compare.txt` byte for byte. It proves the evidence is consistent, not that the product works.

## The video, by timestamp

[https://youtu.be/_AYyV49fLUI](https://youtu.be/_AYyV49fLUI), 2:10, captions on. All of it is local lane (gnodev at the Onyx commit, the chain replayed from tag v1.0.2, a badge on every frame):

- 0:00 the free pint, signed on camera: the stranger's claim is refused, the owner's signature hands admin to the attacker
- 0:23 the registry had filed that cell red before the tavern existed (its card: filed at height 347 < signed at 437)
- 0:31 the audit's own generated lure beside our hand-written tavern, and its receipts on two fresh clones
- 0:44 why: `SetAdmin` asks who signed, `Mint` asks who called
- 0:57 a balance refusal is never stamped as a guard
- 1:07 how the audit works, shown from the frozen run's own record (`run.txt`, `clone.diff`), not a new execution
- 1:40 looking a realm up on the ledger
- 1:45 the fix: the attack refused, the owner's direct call still works. The voice-over says "a fresh clone" and "every red"; the receipts show two fixed clones, one call each, and the re-test covers mechanical edits and the owner's direct call only (README limit 2)

## Honest limits (top 5 of 12)

1. **Two things did not run on onyx-1.** taproom: after RPC timeouts on 12 Dec its last `SetBarkeep` clone stayed inert (not live after 300 s), so its matrix here is local-lane. The free pint: heights 347 < 433 < 437 are on gnodev at the Onyx commit. *(README · limit 1)*
2. **One argument vector, init-time state.** Every persona sends the same attacker-chosen arguments (address = the attacker key, string = `"wgt"`, integers = 1), and a clone starts from its own `init()`, not from the original's live state: a green is judged against that state and those arguments only. *(README · limit 11)*
3. **The fix re-test covers the direct owner call only.** A verified fix shows the lured owner refused and the owner's direct call still served, on two fixed clones; for a direct call `cur.Previous().Address()` equals `unsafe.OriginCaller()`, so legitimate callers that come through a realm are not re-tested. *(README · limit 2)*
4. **`p/whogoes` is not live on onyx-1.** Our `addpkg` of it (height 1786926, 11 Dec 17:23 UTC) stayed inert, "waiting for a package approver to enable it" (the chain's record, read back on 13 Dec: `evidence/precheck/onyx/qpkgmeta-20261213T104338Z.txt`); the registry and taproom carry its check inline. Why: our 12 Dec controls, still on chain (a plain `p/` function and a realm whose helper takes a realm value are live; three `p/` packages taking a realm value are inert: `evidence/precheck/onyx/approver-controls-20261213.txt`), suggest the approver parks `p/` packages whose functions take a realm value, an inference, not a documented rule (the on-chain `:guards` page states it unhedged). *(README · Live Deployment)*
5. **MsgRun is closed on onyx-1.** Its `run_submitters` list holds one address, so that column is grey `msgrun-closed` there; its results are local-lane. *(README · limit 5)*

All twelve: [README, Honest limits](https://github.com/edycutjong/whogoes#honest-limits-12).

## Where each criterion is answered

| Weight | Criterion (listing wording) | Where to look |
|---|---|---|
| 40 % | **Technical quality**: correct, clear code that works as described in the deployment | [the onyx-1 run files, every tx with hash and height](https://github.com/edycutjong/whogoes/tree/main/evidence/runs/onyx-tpwmt6) · [the cell rule: red, green, grey](https://github.com/edycutjong/whogoes#red-green-grey) · [attacks defeated, each with its test](https://github.com/edycutjong/whogoes#attacks-defeated) · [architecture: every box greps to a code line](https://whogoes.edycu.dev/architecture/) · [CI: go + gno tests, oracle re-compare, gitleaks](https://github.com/edycutjong/whogoes/actions) |
| 20 % | **User appeal**: something people would want to use or share, with a clear and polished experience | [the registry, read in gnoweb with no wallet](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes) · [a source build on your own realm (your six keys; not yet tried on a second machine)](https://whogoes.edycu.dev/judge/#reproduce) · [the landing page](https://whogoes.edycu.dev/) |
| 20 % | **Creativity**: an original idea, or a fresh take on what can be built on Gno.land | [calling instead of reading: the comparison](https://github.com/edycutjong/whogoes/blob/main/docs/COMPARISON.md) · [four impostors, one a lure it writes itself](https://whogoes.edycu.dev/#knocks) · [filed before the tavern existed](https://whogoes.edycu.dev/#pint) |
| 20 % | **Docs and demo**: a clear README and a demo that clearly shows what the product does | [README](https://github.com/edycutjong/whogoes#readme) · [demo video, 2:10](https://youtu.be/_AYyV49fLUI) · [pitch deck](https://whogoes.edycu.dev/deck/) · [evidence index](https://github.com/edycutjong/whogoes/blob/main/evidence/README.md) · [this page as JUDGE.md](https://github.com/edycutjong/whogoes/blob/main/JUDGE.md) |

## Links

- Registry on onyx-1: https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes
- Source: https://github.com/edycutjong/whogoes
- Demo video (2:10): https://youtu.be/_AYyV49fLUI
- Landing: https://whogoes.edycu.dev · pitch deck: https://whogoes.edycu.dev/deck/ · judge page: https://whogoes.edycu.dev/judge/
- Release v1.0.4 (wgt binaries, SHA-256 each): https://github.com/edycutjong/whogoes/releases/tag/v1.0.4
- Architecture: https://whogoes.edycu.dev/architecture/
- Evidence index: [evidence/README.md](evidence/README.md)
