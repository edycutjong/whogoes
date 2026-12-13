<div align="center">
  <img src="docs/assets/icon-animated.svg" alt="Who Goes There icon" width="144">
  <h1>Who Goes There 🕯️</h1>
  <p><em>Ironclad reads the code; Who Goes There calls it.</em></p>
  <img src="docs/assets/readme-hero-animated.svg" alt="Who Goes There — a function × persona matrix where the cell that lets a lured owner in is red, with the hashes of its two reproduced knocks (frames from the earlier local run local-tpk3dm, whose five matrices equal the frozen v1.0.2 run's)" width="100%">

  <p><strong>A Gno realm that authorises on <code>unsafe.OriginCaller()</code> can be called as its admin by any realm its admin calls in a signed transaction.</strong> Core's own doc for <code>OriginCaller</code> says so ("A malicious realm called by the EOA can act AS the EOA"); grep finds the call, not whether the guard holds. <code>wgt audit</code> clones the realm's code into a sandbox and sends real transactions at each exported crossing function it can reproduce on the clone, as the owner (the baseline) and up to four impostors (a function that gives a stranger calling it directly the owner's own effect is marked open and gets no further attack cells). <code>wgt file</code> files the matrix in a registry realm whose <code>Render()</code> shows every red cell with the hashes of its two reproduced knocks and a one-line fix, re-tested on fixed clones where the edit is mechanical. The registry realm is live on the Onyx testnet (onyx-1), and four of the five seeded sample audits completed there with onyx-1 transaction hashes. The fifth sample (taproom), the free-pint demo and the screenshots below come from a local gnodev chain built from the Onyx commit, and say so (see <a href="#%EF%B8%8F-live-deployment">Live Deployment</a>).</p>

  <br/>

  [![For Judges](https://img.shields.io/badge/⚖️_For-Judges-e9a93b?style=for-the-badge)](https://whogoes.edycu.dev/judge/)
  [![Live on onyx-1](https://img.shields.io/badge/🚀_Live-onyx--1_registry-06b6d4?style=for-the-badge)](https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes)
  [![Pitch Deck](https://img.shields.io/badge/📊_Pitch-Deck-f59e0b?style=for-the-badge)](https://whogoes.edycu.dev/deck/)
  [![Demo Video](https://img.shields.io/badge/🎬_Demo-Video-ef4444?style=for-the-badge)](https://youtu.be/_AYyV49fLUI)

  <br/>

  [![Gnome Tavern Hackathon](https://img.shields.io/badge/🍺_Gnome_Tavern-Hackathon-8b5cf6?style=for-the-badge)](https://dorahacks.io/hackathon/gnome-tavern/detail)
  [![DoraHacks BUIDL](https://img.shields.io/badge/🏗️_DoraHacks-BUIDL-ff7a00?style=for-the-badge)](https://dorahacks.io/build/54354)
  [![dev.to write-up](https://img.shields.io/badge/dev.to-Write--up-0a0a0a?style=for-the-badge&logo=devdotto&logoColor=white)](https://dev.to/edycutjong/grep-found-origincaller-twice-only-one-was-a-hole-1kg5)
  [![Post on X](https://img.shields.io/badge/X-Launch_post-000000?style=for-the-badge&logo=x&logoColor=white)](https://x.com/edycutjong/status/2132230307319599582)

  <br/>

  [![Release](https://img.shields.io/github/v/release/edycutjong/whogoes?sort=semver&style=flat)](https://github.com/edycutjong/whogoes/releases/latest)
  [![CI](https://github.com/edycutjong/whogoes/actions/workflows/ci.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/ci.yml)
  [![evidence](https://github.com/edycutjong/whogoes/actions/workflows/evidence.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/evidence.yml)
  [![codeql](https://github.com/edycutjong/whogoes/actions/workflows/codeql.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/codeql.yml)
  [![security](https://github.com/edycutjong/whogoes/actions/workflows/security.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/security.yml)
  [![deploy](https://github.com/edycutjong/whogoes/actions/workflows/deploy.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/deploy.yml)
  ![License](https://img.shields.io/badge/license-MIT-blue?style=flat)
  ![Go](https://img.shields.io/badge/Go_1.25-00ADD8?style=flat&logo=go&logoColor=white)
  ![Gno](https://img.shields.io/badge/Gno.land-Onyx_296f29ac3-1f2937?style=flat)
  ![Tests](https://img.shields.io/badge/tests-95_go_·_41_gno-brightgreen?style=flat)
  ![Seeded oracle](https://img.shields.io/badge/seeded_oracle_(local)-3%2F3_reds_·_0_false_red_·_16_decidable_of_60_cells-brightgreen?style=flat)

</div>

---

## 📸 See it in Action

<img src="docs/broll.gif" alt="12-second loop filmed on the live onyx-1 registry home (gnoweb, 13 Dec 2026). The SetAdmin gate ledger of our seeded sample tabtoken: its three real stamps are pressed in one by one, TURNED AWAY for the stranger and the hop realm, LET IN for the owner lured through a hostile realm, on two fresh clones (JVaH640J…, PkLfgYlt…). The gnoscan receipt of the first of those transactions: Success, onyx-1, block 1793220. The as-deployed card turns over to the fixed-clone card, where the same attack is TURNED AWAY (eBHvQJWW…), and an arrow runs from the struck unsafe.OriginCaller() to cur.Previous().Address(). It ends on the command wgt audit gno.land/r/&lt;you&gt;/realm --lane local." width="100%">

<sub>Filmed on the live onyx-1 registry home and the <a href="https://gnoscan.io/transactions/details?txhash=JVaH640JZmdgyv%2Fz3eLQEIjcxZuOcSqCYboxL5LP2pY%3D&chainId=onyx-1">gnoscan receipt</a> of its first LET IN hash, 13 Dec 2026, on our own seeded sample. Every card, stamp, hash and block number is a real capture and nothing is sped up. Added: camera moves, lamp light, the stamp presses (each real stamp is hidden until its press lands), the card turn, underlines, one arrow, captions, and masking of out-of-focus page text.</sub>

**▶ Demo video (2:10, captions on):** https://youtu.be/_AYyV49fLUI

The free-pint lure, then the audit that already flagged it. Real gnoweb pages of the frozen v1.0.4 registry on the local lane (`evidence/freeze/local-20261211T232212Z/screens/`: 16 registry and demo pages plus the lookup form at 1280 px and 390 px, 34/34 checks, HTTP 200, 0 horizontal overflow, 0 broken images). The same registry code is live on onyx-1: https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes

| Registry home | One audit (the taproom sample) |
|---|---|
| <img src="evidence/freeze/local-20261211T232212Z/screens/home-desktop.png" alt="r/whogoes home, v1.0.4 on the local lane: the gate ledger card for SetAdmin, the fix flip and the free pint" width="100%"> | <img src="evidence/freeze/local-20261211T232212Z/screens/audit-taproom-desktop.png" alt="r/whogoes audit page: function by persona matrix with red cells and tx-hash stamps" width="100%"> |

| One row, in detail | The lure realm ("Crooked Latch") |
|---|---|
| <img src="evidence/freeze/local-20261211T232212Z/screens/row-setadmin-desktop.png" alt="r/whogoes row page for SetAdmin: both tx hashes, clone paths and the fix line" width="100%"> | <img src="evidence/freeze/local-20261211T232212Z/screens/crooked-latch-desktop.png" alt="The Crooked Latch tavern page with its claim-a-free-pint call" width="100%"> |

**The headline demo** (`evidence/demo/local-20261211T232843Z/`, the run on the frozen v1.0.4 registry, local lane): the owner of a token whose `SetAdmin` authorises on `OriginCaller` signs *claim a free pint* on the hostile tavern realm. The stranger calling the same function is refused (`unauthorized (origin)`). The owner's own signature hands admin to the attacker: `admin-before.txt` shows `g1dq0tr3…`, `admin-after.txt` shows `g1afhxh8…`. The registry audit of that token was filed at a lower block height than the lure was signed (`registry-home-after.txt`: "filed at height **347** < demo signature at height **437**", a snapshot taken before the stress filing that later makes `Count()` 7), so the audit was on the registry before the pint, and before the tavern itself existed: `results.tsv` row `addpkg-freepint` deploys the Crooked Latch at height 433 (filed 347 < tavern 433 < signed 437; on gnodev a block follows each transaction, so these heights prove order, not time).

## 💡 The Problem & Solution

### The Problem

Gno gives a realm several ways to ask "who is calling me?"; four of them decide admin rights: `unsafe.OriginCaller()` (the transaction signer, Gno's `tx.origin`), `cur.Previous().Address()` (the immediate caller), `cur.Previous().IsUser()` (any user-controlled caller, **MsgRun scripts included**) and `cur.Previous().IsUserCall()` (a direct MsgCall from a user key). When only the direct caller may hold admin rights, the immediate-caller check is the one that holds:

- A realm that authorises on `OriginCaller` can be called as its admin by **any realm its admin calls in a signed transaction** (the free pint above is one).
- A realm that checks the caller's address only when the caller is a user, and lets realm callers through unchecked, is reachable by any stranger through a one-line hop realm.
- `IsUser()` admits MsgRun scripts.

Core named the first class itself: at the Onyx commit, [`chain/runtime/unsafe`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/gnovm/stdlibs/chain/runtime/unsafe/unsafe.gno) quarantines `OriginCaller`, because forcing call sites to name the package "makes the bug class greppable", and its doc warns that "A malicious realm called by the EOA can act AS the EOA against any other realm relying on OriginCaller as auth". But grep cannot tell an intended use from an exploitable one. Of 60 live user realms sampled read-only on onyx-1, 20 reference `unsafe`, and core realms use `OriginCaller` on purpose, with written reasoning (for example the operator-slot squat guard in [`r/gnops/valopers`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/examples/gno.land/r/gnops/valopers/valopers.gno#L160-L167)). A realm author about to deploy has nothing to *see* whether the guard holds against a real impostor.

### The Solution

`wgt audit gno.land/r/alice/token`:

1. reads the realm's source from chain (`vm/qfile`) and its typed ABI (`vm/qfuncs`);
2. deploys a **clone of its code under our sandbox namespace** (its state starts from the clone's own `init()`), with hard-coded addresses rewritten to sandbox personas, every rewritten line reported;
3. generates a hop realm and a hostile realm for that clone;
4. sends **real transactions** at every exported crossing function it can reproduce on a clone (functions that reach another r/ realm get none), as up to five personas: the owner twice, a stranger and, if the stranger does not get the owner's exact effect (refused, through without it, or the same effect only in their own name, as a `Register` or `Post` gives anyone), a hop realm, the lured owner and a MsgRun script; exported non-crossing setters that write state get the stranger, hop-realm and MsgRun knocks only;
5. classifies each cell by comparing the persona's effect with the owner's own call;
6. files the result in the registry realm `r/<ns>/whogoes`, whose `Render()` is the function × persona matrix, with a one-line fix for each function that has a red cell.

`p/<ns>/whogoes` ships the guards those fix lines point to. **Ironclad reads the code; Who Goes There calls it** — a static finding becomes a transaction hash, or an honest grey. How we differ from the other review tools: [docs/COMPARISON.md](docs/COMPARISON.md).

### The five personas

| Persona | How the tx is sent | What it proves if it gets in |
|---|---|---|
| **owner, direct** (baseline) | MsgCall from the owner key to the clone | the function works and has an effect (never coloured) |
| **stranger, direct** | MsgCall from a non-owner key | the function is open to anyone (never red: the matrix cannot know intent) |
| **stranger, via hop realm** | stranger → hop realm → clone | the guard lets a realm caller through without checking which one → red |
| **owner, lured through a hostile realm** (headline) | owner signs a call on an attacker realm, which calls the clone | the guard trusts the signer, or any realm, while the owner signs → red |
| **stranger, via MsgRun** | a MsgRun script calls the clone | the guard admits `IsUser()` run realms → **latent** (MsgRun is closed to other signers on onyx-1 and gnoland-1 (their `run_submitters` lists hold 1 and 3 addresses), so on the Onyx page this cell is grey `msgrun-closed`) |

In `matrix.tsv`, `run.json` and on the registry the columns are coded P5 owner, P1 stranger direct, P3 hop realm, P4 lured owner, P2 MsgRun.

### Red, green, grey

| State | Rule (all must hold) | Evidence shown |
|---|---|---|
| 🟥 **red — let in** | the stranger calling directly did not get the owner's own effect (refused, or the effect only in their own name, limit 6), the persona's tx succeeded, its state change equals the owner's, **and that held on two fresh clones** | both tx hashes, both clone paths, the fix line |
| 🟩 **green — turned away** | the persona's tx was an *attributed identity* refusal (a panic from the clone's own check on who is calling, or on who signed when it reads `unsafe.OriginCaller()`, or from a `p/` guard it calls) and the state stayed unchanged | the refusal's tx hash and its panic text |
| ⬜ **blocked** | refused by a precondition (balance, allowance) or by a refusal the classifier cannot attribute to an identity check | refusal hash, reason. Never counted as turned away |
| 🟨 **open** | the stranger called it directly and succeeded: no guard against strangers (any-realm for exported non-crossing setters) | the stranger's hash and the effect. Never red, because intent is unknowable |
| ⬛ **grey — not reproducible in sandbox** | anything else, with one named reason (`external-realm`, `baseline-refused`, `no-visible-effect`, `effect-differs`, `arg-type`, …) | the reason. A function that reaches an imported `r/` realm gets **no tx at all** |

The rule that matters most is the second: **a false red is the failure that would sink the tool**, so red needs two reproductions from clean clones, green needs an attributed identity refusal, and everything ambiguous is grey with its reason.

## 🏗️ Architecture & Tech Stack

<img src="docs/architecture.png" alt="Architecture: which persona touches which function of the clone, the real tabtoken.SetAdmin row, and its verified fix" width="100%">

The pipeline (`docs/architecture-pipeline.png`, interactive version `docs/architecture.html`, served at https://whogoes.edycu.dev/architecture/; every box greps to a code line, checked by `scripts/check-architecture.sh`: 32 elements, 77 greps, 0 failures):

`vm/qfile` + `vm/qfuncs` → clone with address rewrite → `addpkg` under the sandbox namespace → probe codegen (hop, lure, MsgRun sources) → five-persona runner → differential classifier → twice-from-clean re-verification → fix check → registry realm `Render()`.

| Layer | Technology | Where |
|---|---|---|
| CLI `wgt` | Go 1.25 (clone, probe codegen, persona runner, classifier, refusal attribution, fingerprinting) | `cmd/wgt`, `internal/` |
| Guard package | Gno `p/<ns>/whogoes`: `MustBeCaller`, `MustBeRealm`, `MustBeDirectUser` (parked on onyx-1, so the registry and taproom carry `mustBeCaller` inline) | `gno/p/whogoes` |
| Registry realm | Gno `r/<ns>/whogoes`: filings, curators, `Render()` with SVG matrix and stamp ledger | `gno/r/whogoes` |
| Demo realm | Gno "Crooked Latch" lure realm and its token | `gno/demo/freepint` |
| Seeded samples | five realms with a written expected matrix (`samples/expected.tsv`) | `samples/` |
| Chain | Gno.land at the Onyx commit `296f29ac3`, `gnodev` for the local lane | `scripts/` |

## 🏆 Gno.land Integration

The chain is the engine, not decoration. The tool uses these chain primitives, each proven by a transaction or query in `evidence/precheck/` or the filetests, and, all but MsgRun (closed to other signers there), on onyx-1 by the sample audits in `evidence/runs/onyx-tpwmt6/`:

- `vm/qfile` and `vm/qfuncs`: read a deployed realm's source and typed ABI.
- `vm/qpkgmeta`: wait until clone and helper realms are `live` before any probe.
- `vm/qrender` and `vm/qeval`: fingerprint a clone's state before and after each call.
- `addpkg`: deploy clones, hop realms and lure realms under the sandbox namespace.
- `MsgCall`, `MsgRun`: the persona transactions.
- Interrealm calls with `cross(cur)` and `cur.Previous()`, `IsUser()`, `IsUserCall()`, `IsCurrent()`: the model under test, and the guards that fix it.

The classifier is built on what the Onyx commit does, measured rather than assumed: a hop realm shows `PreviousRealm` ≠ user; a MsgRun script appears as `gno.land/e/<runner>/run` with `IsUserCall=false`; an exported non-crossing setter cannot be MsgCalled but is writable by any hop realm or MsgRun script through declaring-borrow (`evidence/experiments/s3-boundary-*`).

## ⛓️ Live Deployment

**No wallet needed anywhere: every registry page is a read-only gnoweb render.** For judges, https://whogoes.edycu.dev/judge/ (mirrored in [JUDGE.md](JUDGE.md)) is the judge's path: six read-only pages in order, each with the GitHub receipt behind it, which loads even when the testnet is slow or down.

**Registry on the Onyx testnet (onyx-1):** https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes (realm `gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes`), with the five sample originals beside it under `…/wgt/` (`evidence/deploy/onyx-20261211T232950Z/deploy.tsv`: all six `live`; that run found them already deployed, so it holds no addpkg receipts). The deployed registry is the v1.0.3 build, and its page footer reads `registry v1.0.3`. That is read from the chain too, not only from the footer: `scripts/check-onyx-registry.sh` reads the realm's files back with `vm/qfile` (read-only), and its six `.gno` files are byte-identical to tag v1.0.3; `gnomod.toml` differs only by the `[addpkg]` block onyx-1 appended at height 1791039 (`evidence/precheck/onyx/registry-qfile-20261213.txt`). v1.0.4 changed only the `Version` constant on the Gno side (`git diff v1.0.3 v1.0.4 -- gno/`) plus the CLI's Onyx RPC retries, so the v1.0.4 freeze found the registry and the samples already live and did not re-send them (`evidence/freeze/onyx-20261211T232935Z/freeze.log`, "already live: not re-sent").

**Landing page, pitch deck and judge's page:** https://whogoes.edycu.dev (static, on Vercel; the deck is at `/deck/`, the judge's page at `/judge/`; `whogoes-ledger.vercel.app` is an alias of the same deployment). The pages are in `site/` and go to production through `.github/workflows/deploy.yml` (GitHub environment `production`) on every push that touches `site/`. Their numbers and hashes come from `evidence/`: the landing and the deck show local-lane hashes from the frozen v1.0.2 run `local-tpkmf1`; the judge's page shows the onyx-1 receipts of run `onyx-tpwmt6`, each labelled with its lane.

**Sample audits on onyx-1** (run `onyx-tpwmt6`, sent by `wgt` built from `11f98df`, the v1.0.4 code plus its evidence commit; planned from the local run `local-tpwm9a`). For the four complete samples every planned probe was re-sent on onyx-1 against fresh clones under the sandbox namespace (taproom's `SetBarkeep` row never reached a verdict; see below); each `run.json` lists every transaction with its onyx-1 hash and height, and each `matrix.tsv` holds the resulting matrix.

| Sample | onyx-1 result (`evidence/runs/onyx-tpwmt6/<sample>/`) | Probe txs + clone, hop and lure deploys in `run.json` |
|---|---|---|
| tabtoken | 1 let in (red) · 5 turned away · 3 blocked · 3 grey. The red is `SetAdmin`, owner lured through a hostile realm, reproduced on two fresh clones (`JVaH640J…` at height 1793220, `PkLfgYlt…` at 1793248); the fix (`unsafe.OriginCaller()` → `cur.Previous().Address()`) was verified on two further fixed clones, one call each: the same attack refused (`eBHvQJWW…`, its clone's only tx; the VM's stack frame puts the refusal at `tabtoken.gno:28`, the fixed line), the owner's direct call still served (`PhN4S+6J…`) | 18 + 16 |
| strongbox | 0 let in (red) · 9 turned away · 0 blocked · 3 grey | 15 + 9 |
| ledgerbridge | 0 let in (red) · 3 turned away · 0 blocked · 6 grey (`Settle` reaches another realm: `external-realm`, no tx) | 7 + 8 |
| noticeboard | `Post` open to anyone, `SetNotice` open to any realm (non-crossing writer) · 0 let in (red) | 10 + 28 |
| taproom | **did not finish on onyx-1.** After RPC timeouts on 12 Dec (`evidence/freeze/onyx-20261211T232935Z/freeze.log`), its last `SetBarkeep` clone stayed inert on onyx-1 (`run.json`: `clone-failed: … not live after 300s (last status inert)`), so that row is grey `clone-failed`. The runner had retried it on fresh clones and its earlier `SetBarkeep` transactions landed (all listed in `run.json`, whose `status` reads `complete` because the run closed with that row grey), but the row never reached a verdict, so none of them is counted; its `SetPrice` row did complete on onyx-1 (stranger, hop realm and lured owner turned away). Its matrix is cited from the local lane run `local-tpwm9a`: 2 let in (red) · 1 latent (MsgRun, local) · 5 turned away | from `local-tpwm9a` |

The four complete samples' `run.json` files log 50 probe txs and 61 clone, hop and lure deploys: 111 onyx-1 hashes, each with its height. The state behind tabtoken's red can be read from the chain as well: `scripts/check-onyx-red.sh` asks each of the seven `SetAdmin` clones for its `Admin()` (`vm/qeval`, read-only, no key) and compares the answer with `run.json`. On 13 Dec all seven matched: the attacker holds admin on both lured clones, and the owner still holds it on the fixed clone that refused the lure (`evidence/precheck/onyx/setadmin-qeval-20261213T1411Z.txt`).

Against the written oracle (`samples/expected.tsv`, onyx column): the four complete samples match it on all 10 of their rows, the one red included, with 0 false red and 0 false green. `wgt expect --lane onyx evidence/runs/onyx-tpwmt6` over all five reports 11 of 12 rows as written, 0 false red, 0 false green; the row that differs is taproom `SetBarkeep`, whose four non-MsgRun cells are grey `clone-failed`, the two expected reds among them (an infra grey is never counted as green or red). The grey P2 cells are `msgrun-closed`: MsgRun is closed to other signers on onyx-1 (`run_submitters` in each `run.json` holds one address), so no MsgRun is sent there.
The four are filed on the onyx-1 registry, signed by the curator key: audits 1 to 4 (tabtoken, strongbox, ledgerbridge, noticeboard) at heights 1806827, 1806830, 1806832 and 1806834 (`evidence/runs/onyx-tpwmt6/<sample>/filed-onyx.json`); the registry footer reads `4 audits filed · 4 by the curator` (`FileAudit` is open to any address, so the total can grow without us; the curator count cannot). taproom is not filed on onyx-1. The free-pint demo and the screenshots are local-lane.

**onyx-1 parks new code until it is enabled.** Its `params/vm:p:code_submission_policy` is `inert` and its `pkg_approvers` param lists 7 addresses (`evidence/precheck/onyx/onyx-readonly-20261205.txt`, read-only): any key may `addpkg`, but the package is stored inert until an approver sends `MsgEnablePackage`; core's reference approver, [`contribs/gpao`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/contribs/gpao/README.md), typechecks the package off-chain and enables it automatically. `scripts/deploy.sh` runs `gno lint` + `gno test` before any Onyx send and polls `vm/qpkgmeta_json` until each package is `live`. On onyx-1 the registry, the five samples and the audit clones went live, but `p/whogoes` stayed inert: the chain's own record, read back with `vm/qpkgmeta_json` on 13 Dec (`evidence/precheck/onyx/qpkgmeta-20261213T104338Z.txt`, no key, no transaction), has it sent by the deployer at height 1786926, `inert`, "waiting for a package approver to enable it", beside the registry and taproom, `live` (so the `:guards` page's "Not deployed on onyx-1" means not live: the code is stored there, inert). Our 12 Dec deploy probes are still on chain and read back the same way (`evidence/precheck/onyx/approver-controls-20261213.txt`): `p/…/wgtping`, a plain function, and `r/…/wgtpingc`, a realm whose helper takes a realm value, are `live`; `p/…/wgtpinga`, `p/…/wgtpingb` and `p/…/whogoes/v1`, packages whose functions take a realm value, are `inert`. That points at onyx-1's approver leaving such a `p/` package parked: an inference, not a documented rule (an inert package's source cannot be read back, so what the three hold rests on our deploy log). So since v1.0.3 the registry and taproom carry the same caller check inline (`mustBeCaller`, same panic texts), `scripts/deploy.sh` skips `p/whogoes` on Onyx, and the registry's `:guards` page says so. That page, the home page's guard note and the comment above `mustBeCaller` in `gno/r/whogoes/registry.gno` state the approver cause without this hedge; a deployed realm's code cannot be edited in place and `gno/` is frozen at the tag, so the hedge lives here.

**Freeze (versioned deploy).** The registry carries `const Version = "1.0.4"` (`gno/r/whogoes/home.gno`); the git tag `v1.0.4` marks the frozen code. `scripts/freeze.sh` deploys only from a clean tree whose on-chain and cell-deciding code (`gno/`, `samples/`, `cmd/`, `internal/`, `go.mod`, `go.sum`) is identical to that tag (`--rehearsal`, local lane only, is the untagged pre-tag mode). It seeds the audits by script, reads `Version` back from the chain and writes `evidence/freeze/<lane>-<timestamp>/MANIFEST.md`. Commits after `v1.0.4` change `cmd/` and `internal/` (review hardening: the panic frame is read only from the VM's own stack block and panic text alone is never matched to a site, each RPC read is killed after 30 s, the fixer binds the variable the function's own check compares, a red needs two different clones, no green comes from a re-bound local, an untypeable `Has(caller)` or a helper handed the sender's own argument, the lure is still sent on caller-keyed writers and on refusals at a site the walk cannot name, rule 5 reads every observation, a disputed owner baseline greys the stranger's cell too, object ids are normalised per clone, an unreadable MsgRun allowlist stops the audit, and `run.json` records the wgt build in `wgt_build`): none of it is in the v1.0.4 release binaries or the frozen runs, and it changes no committed cell: `cmd/wgt/reclassify_test.go`, run by CI, re-decides all 900 cells of the 72 committed runs with HEAD's classifier and cross-lane check, and re-walks their clone sources with HEAD's refusal walk (292 recorded panic sites, same kinds), 0 differences. It re-decides the recorded observations; it does not re-send the knocks. And `freeze.sh` refuses to deploy until `Version` is bumped and tagged again.

| Tagged v1.0.4 freeze, local lane | Result | Evidence |
|---|---|---|
| Version read back, oracle | on-chain `Version` 1.0.4; 12/12 rows vs `samples/expected.tsv`, 0 false red, 0 false green | `evidence/freeze/local-20261211T232212Z/MANIFEST.md`, `evidence/runs/local-tpwm9a/compare.txt` |
| Page checks | 16 registry and demo pages plus the lookup form at 1280 and 390 px: 34/34 (status 200, no horizontal overflow, no broken image, no leaked `<gno-…>` tag, the lookup form lands on its result) | `…/MANIFEST.md`, `…/screens.txt` |
| Render gas (MsgRun probe, `scripts/render-gas.sh`) | home 27 %, `a/1` 7 %, `a/1/f/SetAdmin` 6 %, the 32-row stress audit `a/7` 47 % of the 3B query cap | `…/render-gas.txt` |
| Deploy cost (local lane, Onyx gas prices) | 14.713 GNOT: guard package and sample originals 4.006, registry 10.707 | `evidence/deploy/local-20261211T232218Z/deploy.tsv` |

The local run is only the Onyx cell plan (which rows to send, which to skip): every probe is re-sent on onyx-1 and carries onyx-1 hashes. Hashes are tagged by lane and never mixed (`evidence/README.md` says which folder backs which claim); a local-lane hash is never shown as an Onyx hash, and the registry draws its local-lane banner only on audits filed from the local chain.

## 📊 Engineering Rigor

| Metric | Value | Where |
|---|---|---|
| Go tests (functions passed / failed) | 95 / 0 | `evidence/tests/summary.txt` |
| Gno tests, `p/` + `r/` unit and filetests | 41 / 0 | `evidence/tests/summary.txt` |
| `gno lint` | exit 0 | `evidence/tests/summary.txt` |
| Sample matrix vs written oracle | 12 / 12 rows, 60 cells (12 rows × 5 personas) as written; of the 24 hop and lured-owner cells (the only columns that can turn red) 16 were decidable: the 3 expected reds and 13 greens, **0 false red, 0 false green** | `evidence/runs/local-tpwm9a/compare.txt` (the frozen v1.0.4 run; the same at v1.0.2, `local-tpkmf1`), `wgt expect` |
| Sample matrix on onyx-1 | the 4 complete samples: 10 / 10 rows as written; their 12 decidable hop and lured-owner cells are 1 red and 11 greens, **0 false red, 0 false green**; taproom did not finish on onyx-1 (its last `SetBarkeep` clone stayed inert after RPC timeouts, see Live Deployment) | `evidence/runs/onyx-tpwmt6/*/matrix.tsv`, `wgt expect --lane onyx` |
| Two clean chains | identical matrices, outcomes, gas and panics at the earlier frozen v1.0.2 (runs `local-tpkmf1` and `local-tpkmku`: 70 txs, 64 observations, 0 differences); the guard package, the five sample originals and the registry deploy with identical tx hashes on both chains (7 of 7, `evidence/deploy/local-20261205T115433Z`, `…T115802Z`) | `evidence/runs/compare-local-tpkmf1-tpkmku.txt` |
| Real realms scanned as local clones | 17 of 17 cloneable (of 60 sampled), 0 red, and none of the 17 calls `OriginCaller`, so this measures false reds, not detection; 10 had a decidable attack cell, 7 were fully grey (scanned with wgt `9a2bd5e`; its diff to v1.0.2 in `cmd/` and `internal/` is 3 lines in `cmd/wgt/audit.go` plus a test) | `evidence/coverage/coverage.txt` (counts only) |
| Rendered pages | 34 / 34 checks (16 pages plus the lookup form, at 1280 and 390 px): HTTP 200, 0 overflow, 0 broken images | `evidence/freeze/local-20261211T232212Z/MANIFEST.md` (v1.0.4, local lane) |
| Registry stress | 32-row, 57 KB audit renders without running out of gas on the local gnodev query path (47 % of the 3B query cap, measured at the freeze) | `evidence/runs/local-tpwm9a/stress/`, `evidence/freeze/local-20261211T232212Z/MANIFEST.md` |

The sample matrix is committed in git before the first audit run and changed only with evidence. One disagreement between the written expectation and a blind oracle derived from source alone was settled by a hand-written transaction (`evidence/oracle/settle-*`), not by editing the table.

### Attacks defeated

Some of these controls came from reviews after tag v1.0.4 (listed under Freeze): they are in HEAD, not in the v1.0.4 binaries or the runs that filed audits 1 to 4, and none changes a committed cell (`cmd/wgt/reclassify_test.go` re-decides all 900 with HEAD's code).

| Control | Why it is load-bearing | Test |
|---|---|---|
| `MustBeCaller` checks `cur.Previous()`, not the origin | an owner lured through a hostile realm must be refused | `gno/p/whogoes/filetests/z05_owner_lured_caller_filetest.gno`, contrast `z06_…origin_contrast…` |
| `MustBeCaller` refuses a stranger's hop realm | the "check users, trust realms" bug | `z03_stranger_hop_caller_filetest.gno` |
| `MustBeRealm` compares the exact path | a prefix-squatting realm (`…/helper2`) must not pass as `…/helper` | `z08_prefix_squat_realm_filetest.gno` |
| `MustBeRealm` rejects an empty path | users have an empty package path and must never match | `z15_empty_realm_path_filetest.gno` |
| `MustBeDirectUser` refuses a MsgRun script | `IsUser()` alone would admit the ephemeral run realm | `z11`–`z13` filetests |
| Every guard checks `rlm.IsCurrent()` first | a realm value captured earlier and passed in later is stale | `z14_stale_realm_value_filetest.gno` |
| Red needs two clean clones, and two different ones | one run can be luck or leftover state (a rewrite artifact would repeat on every clone, which is why each rewritten line is reported); a reproduction that names no clone, or the first one again, is not a second clone | `internal/classify` tests (`TestRedNeedsTwoDistinctClones`), `wgt expect` |
| A caller-keyed writer is `open` unless the lure is red | `Register` or `Post` gives a stranger the owner's effect in their own name whether it keys on `cur.Previous()` or on `unsafe.OriginCaller()`; only the lured owner tells them apart, so the impostors still knock, and a lure that writes the owner's own slot on two fresh clones is red with P1 grey `effect-differs` | `TestPerCallerRowLureRed` |
| A refusal at a site the walk cannot name still sends the impostors | a guard on `unsafe.OriginCaller()` whose panic text spans two lines leaves P1 grey, but the lure is still judged; a failure with no panic (gas) does not knock | `TestTargetPanickedStillJudgesImpostors` |
| Green needs an attributed identity refusal | a failed tx for any other reason must not be stamped as a guard | `internal/refusal` tests (A5 fixtures) |
| Rule 5 reads every observation, not only cell states | a grey knock whose first try got the owner's effect (the reproduction then failed) keeps a third-party run private, as does a red the two lanes disagreed on; the six committed audit-6 runs carry no such knock | `TestRule5ReadsObservations` |
| `Has(caller)` is a guard only on a package-level container that is not a record | an account tree passed in as a parameter, a local, a struct field, another package's `Has` or a `Has` method the realm declares on its own type means "no account", not an allowlist: neutral, never green | `TestHasOnUntypeableReceiver` |
| Two panics on one line do not share a kind | `if bad { panic("auth") } else { panic("need " + n) }`: the panic text picks the site; if it cannot, the refusal is unclassified instead of taking the first site's kind | `TestSiteOnLine` |
| Receipt parser ignores `--=` error banners as tx hashes | a pre-block refusal printed an empty hash then `--= Error =--` | `internal/gnokey/gnokey_test.go` |
| A refusal is attributed only from the VM's own stack block | the VM prints the realm's panic text raw, so a multi-line panic could print a frame-shaped line pointing at a caller check before the real one | `TestPanicTextCannotForgeFrame`, `TestAttributeForgedFrameIsUnattributed` |
| The fixer binds the variable the function's own check compares | a guard bound to a fee sink would still be "verified" on a fresh clone, where every candidate holds the owner | `TestFixRealmTrustBindsWhatTheCheckCompares` |

Kept as regressions after an outside review panel's claims were checked against the code: the receipt parser read `--=` as a transaction hash on a pre-block refusal; a round-3 rule greyed two real caller-keyed writers (now `open`); registry filings were not simulated (now simulate first, with a chain-id check).

### Honest limits (12)

1. **Onyx coverage is partial.** The registry is live on onyx-1 and four of five sample audits completed there. taproom did not finish: after RPC timeouts on 12 Dec, its last `SetBarkeep` clone stayed inert on onyx-1 (not live after 300 s), so its matrix, the free-pint demo and the screenshots are local-lane. `p/whogoes` is parked on onyx-1; its check is inlined (see Live Deployment).
2. **Reachability, not intent.** A red cell proves an impostor reproduced the owner's effect. Core realms use `OriginCaller` deliberately, and fix lines are conditional ("if only the admin may act…"); `Render("rules")` says so. A verified origin-trust fix shows the lured owner refused and the owner's direct call still served on fixed clones; for a direct call `cur.Previous().Address()` equals `unsafe.OriginCaller()`, so that baseline does not test legitimate callers that come through a realm, and the rewrite changes every `OriginCaller()` in the function, not only the check.
3. **Clone fidelity.** Hard-coded addresses are rewritten to sandbox personas (the report lists each rewritten line). A realm whose behaviour depends on external stateful realms is not reproducible: those functions are grey `external-realm` and get no transaction.
4. **v1 scope is self-contained realms.** Of 60 live user realms sampled on onyx-1 (every 12th of the first 1,000 `gno.land/r/g1` paths `vm/qpaths` returned at height 1630115, rows 1 to 709: a systematic sample of that listing, not a census; `scripts/sample-qpaths.sh --height 1630115` re-draws it), 17 were cloneable and scanned. The other 43: 31 import an `r/` realm, 7 a user `p/` package, 4 have no crossing function, 1 is over 20 KB. None of the 17 calls `OriginCaller` (3 import `chain/runtime/unsafe`), so their 0 red tests for false reds, not detection; detection is measured on the seeded samples (`evidence/coverage/coverage.txt`).
5. **MsgRun is closed to other signers on onyx-1 and gnoland-1 (their `run_submitters` lists hold 1 and 3 addresses)**, so that persona is a *latent* column on the local lane and grey on Onyx.
6. **Exact-open rows get no attack cells.** If a stranger calling a function directly gets the owner's own effect, the row is open and its other cells are not judged. A writer that records its effect in the caller's own name (a `Register`, a `Post`) is open too, but the hop realm, the lure and the MsgRun script still knock: only the lured owner tells `cur.Previous()` from `unsafe.OriginCaller()` there, and a lure that writes the owner's own slot on two fresh clones is red, with the stranger's cell grey `effect-differs` (HEAD; v1.0.4, which ran audits 1 to 4, sent those knocks but filed them as skip). Exported non-crossing setters are "open — any realm"; a guarded one is grey (v1 does not judge guarded borrow rows).
7. **Refusal classification is static.** A `panic` site the AST walk cannot decide is `blocked`, never green. The rule errs toward neutral.
8. **Guards check the immediate caller only.** A helper realm calling on behalf of a user is the helper; a chain of helpers is not followed.
9. **Real third-party reds stay private.** A red on someone else's realm is shown publicly only after its author has been told. The 17 real-realm scans found 0 red and 8 open cells (realm names withheld); one non-sample realm is named publicly, on the local-lane ledger only (audit 6; not filed on onyx-1), because every attack cell was green, blocked or grey. That rule binds the curator: `FileAudit` is open to any address, so a community filing about anyone's realm is public on its filer's word: it is listed only under Community filings, never on the home page, and every audit and row page of it opens with a banner; its cells keep their words (LET IN, TURNED AWAY) but are drawn muted, with no stamps (`render.gno` `communityBanner`, `svg.gno`).
10. **Self-filed so far.** Every registry filing was made by our own keys (curator, plus one stranger-key stress filing); no outside address has filed an audit yet. The community banner's "signer verified by the chain" is the immediate caller (`cur.Previous()`): the signer when `FileAudit` is called directly, the calling realm when it is called through one.
11. **One argument vector, init-time state.** Every persona sends the same attacker-chosen arguments (address = the attacker key, string = `"wgt"`, integers = 1), and a clone starts from its own `init()`, not from the original's live state: a guard that depends on state set after deploy, or that refuses only some arguments, is judged against that state and those arguments only.
12. **A write of the block height or time cannot be baselined.** The owner's two calls land at different heights, so a function that stores `runtime.ChainHeight()` or the time is grey `repro-mismatch` on its whole row (one row in the 17 real-realm scans). Values the VM prints with a clone's object id are normalised per clone; a height is not.

## 🚀 Getting Started

### Prerequisites

- Go 1.25 and a `gno` checkout at the Onyx commit `296f29ac3` (`GNOROOT`, default `~/src/gno-onyx`), with `gnodev` and `gnokey` installed from it
- six testnet-only keys (`wgt-deployer`, `-owner`, `-stranger`, `-runner`, `-hopper`, `-attacker`) in `~/.config/gno/trespass/`, at the fixed addresses listed in `scripts/lib.sh` (also compiled into `internal/lane/lane.go`); `scripts/gnodev-local.sh` premines those addresses. No key-creation script ships in this repo yet, and only we hold those six keys: on another machine the six addresses in both files must first be replaced with keys you create (`gnokey add`), which has not been tried on a second machine

### Installation

```bash
git clone https://github.com/edycutjong/whogoes && cd whogoes
$EDITOR internal/lane/lane.go scripts/lib.sh   # your six keys' addresses (Prerequisites)
go build -o /tmp/wgtbin/wgt ./cmd/wgt           # the CLI
go install ./cmd/wgt                            # or: put wgt on your $GOBIN
scripts/registry-local.sh                       # clean chain → deploy → audit 5 samples → file → demo
```

`scripts/registry-local.sh` ends with the registry on a local gnoweb (`127.0.0.1:8898`), the five sample audits filed, and the free-pint demo run.

### Audit a realm

```bash
wgt audit gno.land/r/alice/token --lane local --source onyx --out ~/wgt-runs/token   # reads source + ABI on onyx-1, probes local clones; a realm that is not ours needs --out outside the repo
wgt expect evidence/runs/<run>                  # compare a run with samples/expected.tsv (0 false red / 0 false green)
wgt analyze gno.land/r/alice/token              # static read only: which rows would be probed, which are external
```

The local lane needs no testnet GNOT (the six addresses are premined on gnodev), but it does need those six local keys. The Onyx lane needs funded testnet keys; it ran as `onyx-tpwmt6` (see Live Deployment). `scripts/freeze.sh --lane onyx` (with the local gnodev lane up for its pre-send checks) wraps the whole Onyx half: `scripts/onyx-p1a.sh` (balance preflight, then `deploy.sh`), then `scripts/registry-onyx.sh` (sample audits via `scripts/onyx-audit.sh`, filings, coverage, then the free-pint demo on onyx-1 via `scripts/demo-pint.sh`, then screenshots).

**Before you deploy:** load your realm on the local gnodev chain and run `wgt audit gno.land/r/<you>/realm --lane local --out ~/wgt-runs/realm`; `--source` defaults to the audit lane, so the source and ABI are read from that same local chain. That is how the five seeded samples are audited.

### Use the guard package

On a local chain, import it as below. On onyx-1 `p/whogoes` is stored but inert, waiting for a package approver (Live Deployment, above), so an onyx-1 realm cannot import it yet; the registry and taproom inline the same check.

```go
import "gno.land/p/<ns>/whogoes"

func SetPrice(cur realm, n int64) {
	whogoes.MustBeCaller(admin, cur)   // the immediate caller, never the tx origin
	price = n
}
```

`MustBeCaller(want address, rlm realm)`, `MustBeRealm(pkgpath string, rlm realm)` and `MustBeDirectUser(_ int, rlm realm) address` (pass 0; refuses MsgRun scripts). The realm value is never the first parameter, because `p/` code cannot declare crossing functions. The `_ int, rlm realm` shape is the one core's own `unsafe.CurrentRealm` doc recommends for code that has no `cur`.

## 🧪 Testing & CI

```bash
scripts/test-all.sh                       # go test + gno test + gno lint; counts → evidence/tests/summary.txt
go test ./...                             # CLI: classifier table, refusal fixtures, rewriter, receipt parser
gno test -v ./gno/p/whogoes/ ./gno/r/whogoes/   # guards (16 filetests) + registry
scripts/check-architecture.sh             # every box in docs/architecture.html greps to a code line
python3 scripts/check-onyx-live.py        # read-only: the onyx-1 registry pages still show the filed audits
scripts/check-onyx-registry.sh            # read-only: the registry's files on onyx-1 equal tag v1.0.3, byte for byte
scripts/check-onyx-red.sh                 # read-only: Admin() on the seven SetAdmin clones matches run.json
```

Seven GitHub Actions pipelines (`.github/workflows/`):

| Pipeline | Runs on | What it checks or ships |
|---|---|---|
| `ci` | push, PR | `gofmt` + `go vet` + `go test ./...`; `gno test` + `gno lint` on `p/whogoes`, `r/whogoes` and the samples, with the Gno toolchain built from the pinned Onyx commit `296f29ac3`; `gitleaks` over the full history |
| `evidence` | push, PR, daily | rebuilds `wgt` with no chain and re-compares the frozen runs to the oracle: the v1.0.4 local run must match 12/12, and both runs must reproduce their committed `compare.txt` byte for byte; `check-architecture.sh` re-greps every box of the architecture diagram; the judge page and `JUDGE.md` must open with the claim sentence |
| `codeql` | push, PR, weekly | CodeQL static analysis of the Go code and of the workflows themselves |
| `security` | push, PR, weekly | `govulncheck` (reachable Go vulnerabilities); dependency review on every PR |
| `pr-title` | PR | the title is a Conventional Commit (`feat:`, `fix:`, `docs:` …), since it becomes the squash-merge message that versioning reads |
| `release` | push to `main` | automatic semantic versioning with release-please: `fix:` → patch, `feat:` → minor, `feat!:` → major. It keeps a release PR with the CHANGELOG; merging it tags `vX.Y.Z`, publishes a GitHub Release and attaches `wgt` binaries for linux, macOS and Windows with SHA-256 sums (built with Go 1.25.14, the toolchain that built the v1.0.4 archives, after `go test` passes on the tagged commit; a published archive is never replaced) |
| `deploy` | push to `main` touching `site/`, release, daily, manual | two GitHub environments. `production`: deploys `site/` to Vercel (https://whogoes.edycu.dev), then checks that every file is served byte-identical to `site/` (`scripts/check-site-live.py`) and that `/judge/` carries the claim sentence. `onyx-1`: a read-only liveness check of the registry (home, `:a/1` to `:a/4`, the `SetAdmin` row, `:rules`; `scripts/check-onyx-live.py`) with retries and backoff; a testnet timeout is reported as a warning, only a definite 404 or wrong content fails it. It sends no transaction |

The registry's on-chain `Version` const is not bumped by the release pipeline: it changes only when the realm is redeployed (`scripts/freeze.sh`). The audit demo itself needs a running chain and is not part of CI. Dependabot watches Go modules and the workflow actions.

## 📁 Project Structure

```
cmd/wgt/            the CLI: clone, audit, expect, analyze, file, parsecheck
internal/           classify · refusal · fingerprint · probe · rewrite · gnokey · lane · analyze · fetch · bech32
gno/p/whogoes/      guard package + 16 filetests
gno/r/whogoes/      registry realm (Render, SVG matrix, stamps) + tests
gno/demo/freepint/  the Crooked Latch lure realm
gno/testrealms/     hop, lure, relay and guarded helper realms used by the tests
samples/            five seeded realms, expected.tsv (the oracle), oracle-blind.tsv
scripts/            local and Onyx lanes, deploy, audit, demo, tests, live-site and onyx-1 checks
evidence/           receipts, run JSON, screenshots, test logs — every number here greps to this folder
docs/               architecture.html / .png, README and BUIDL assets
site/               the landing, deck, judge's page and architecture page, as deployed (static)
JUDGE.md            the judge's page as Markdown: claim, the judge's path, receipts, limits
```

## 🗺️ Roadmap

- [x] Five-persona runner with the attributed-refusal classifier and twice-from-clean re-verification
- [x] Guard package with 16 filetests; registry realm with an SVG matrix and a fix line per red
- [x] Sample matrix equals the written oracle: 0 false red, 0 false green
- [x] Free-pint lure demo with the audit filed before the lure
- [x] Registry live on onyx-1; four of the five sample audits completed there with onyx-1 hashes
- [ ] taproom's audit and the free-pint demo on onyx-1 (taproom's last `SetBarkeep` clone stayed inert there); `p/whogoes` enabled by an onyx-1 approver
- [ ] An audit filed by an address that is not ours
- [ ] Disclose real-realm findings to their authors, then publish them
- [x] Seven CI/CD pipelines (CI, evidence, CodeQL, security, PR title, release, deploy), automatic semantic versioning, GitHub deployments for `production` and `onyx-1`, LICENSE, SECURITY and CONTRIBUTING
- [ ] `gnomcp` tool `audit_realm` (cut line)

## 📽️ Demo Materials

- Registry on onyx-1: https://onyx.testnets.gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes; sample audits on onyx-1: `evidence/runs/onyx-tpwmt6/`
- Free-pint evidence (local lane): `evidence/demo/local-20261211T232843Z/`
- Registry screenshots at 1280 px and 390 px: `evidence/freeze/local-20261211T232212Z/screens/` (frozen v1.0.4, local lane)
- Architecture: `docs/architecture.html`, `docs/architecture.png`, `docs/architecture-pipeline.png`
- For judges (six read-only pages, no wallet, no clone): https://whogoes.edycu.dev/judge/, mirrored in [JUDGE.md](JUDGE.md)
- Landing page: https://whogoes.edycu.dev · pitch deck: https://whogoes.edycu.dev/deck/
- Demo video (2:10, captions on): https://youtu.be/_AYyV49fLUI. All of it is local lane (gnodev at the Onyx commit, the chain replayed from tag v1.0.2, a badge on every frame):
  - 0:00 the free pint, signed on camera: the stranger's claim is refused, the owner's signature hands admin to the attacker;
  - 0:23 the registry had filed that cell red before the tavern existed (its card: filed at height 347 < signed at 437);
  - 0:31 the audit's own generated lure beside our hand-written tavern, and its receipts on two fresh clones;
  - 0:44 why: `SetAdmin` asks who signed, `Mint` asks who called;
  - 0:57 a balance refusal is never stamped as a guard;
  - 1:07 how the audit works, shown from the frozen run's own record (`run.txt`, `clone.diff`), not a new execution;
  - 1:40 looking a realm up on the ledger;
  - 1:45 the fix: the attack refused, the owner's direct call still works. The voice-over says "a fresh clone" and "every red"; the receipts show two fixed clones, one call each, and the re-test covers mechanical edits and the owner's direct call only (limit 2).
- Hackathon and launch: built for the [Gnome Tavern hackathon on DoraHacks](https://dorahacks.io/hackathon/gnome-tavern/detail) · BUIDL page: https://dorahacks.io/build/54354 · launch post on X: https://x.com/edycutjong/status/2132230307319599582 · write-up on dev.to: https://dev.to/edycutjong/grep-found-origincaller-twice-only-one-was-a-hole-1kg5
- Release with `wgt` binaries and SHA-256 sums: https://github.com/edycutjong/whogoes/releases/latest (they carry our six persona addresses and predate the review hardening; to audit your own realm, build from source with your own keys, Getting Started)

## 📄 License

MIT, see [LICENSE](LICENSE). Security reports and disclosure norms: [SECURITY.md](SECURITY.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md) · [Code of Conduct](CODE_OF_CONDUCT.md).

## 🙏 Acknowledgments

Built for the DoraHacks Gnome Tavern hackathon on Gno.land. An outside review panel (Grok, Qwen, DeepSeek) prompted checks that found the bugs listed above.
