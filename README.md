<div align="center">
  <img src="docs/assets/icon.svg" alt="Who Goes There icon" width="144">
  <h1>Who Goes There 🕯️</h1>
  <p><em>Ironclad reads the code; Who Goes There calls it.</em></p>
  <img src="docs/assets/readme-hero.png" alt="Who Goes There — a function × persona matrix where the cell that lets a lured owner in is red, with the transaction hashes that prove it (frames from the earlier run local-tpk3dm, the same matrix as the frozen run)" width="100%">

  <p><strong>A Gno realm that authorises on <code>unsafe.OriginCaller()</code> can be called as its admin by any realm its admin calls in a signed transaction.</strong> Core's own doc for <code>OriginCaller</code> says so ("A malicious realm called by the EOA can act AS the EOA"); grep finds the call, not whether the guard holds. <code>wgt audit</code> clones the realm's code into a sandbox and sends real transactions at each exported crossing function it can reproduce on the clone, as the owner (the baseline) and up to four impostors (a function a stranger can already call directly is marked open and gets no further attack cells). <code>wgt file</code> files the matrix in a registry realm whose <code>Render()</code> shows every red cell with the two transaction hashes that prove it and a one-line fix, re-tested on a fixed clone. Every transaction below ran on a local gnodev chain built from the Onyx commit (onyx-1 was only read); nothing is deployed on the Onyx testnet yet (see <a href="#%EF%B8%8F-live-deployment">Live Deployment</a>).</p>

  <br/>

  [![Built for Gnome Tavern](https://img.shields.io/badge/DoraHacks-Gnome_Tavern-8b5cf6?style=for-the-badge)](https://dorahacks.io/hackathon/gnome-tavern/detail)

  <br/>

  [![CI](https://github.com/edycutjong/whogoes/actions/workflows/ci.yml/badge.svg)](https://github.com/edycutjong/whogoes/actions/workflows/ci.yml)
  ![License](https://img.shields.io/badge/license-MIT-blue?style=flat)
  ![Go](https://img.shields.io/badge/Go_1.25-00ADD8?style=flat&logo=go&logoColor=white)
  ![Gno](https://img.shields.io/badge/Gno.land-Onyx_296f29ac3-1f2937?style=flat)
  ![Tests](https://img.shields.io/badge/tests-62_go_·_41_gno-brightgreen?style=flat)
  ![Seeded oracle](https://img.shields.io/badge/seeded_oracle-3%2F3_reds_·_0_false_red_·_16_decidable_of_60_cells-brightgreen?style=flat)

</div>

---

## 📸 See it in Action

The free-pint lure, then the audit that already flagged it. Real gnoweb pages of the frozen v1.0.2 registry on the local lane (`evidence/freeze/local-20261205T115427Z/screens/`: 16 registry and demo pages plus the lookup form at 1280 px and 390 px, 34/34 checks, HTTP 200, 0 horizontal overflow, 0 broken images).

| Registry home | One audit (the taproom sample) |
|---|---|
| <img src="evidence/freeze/local-20261205T115427Z/screens/home-desktop.png" alt="r/whogoes home, v1.0.2: the gate ledger card for SetAdmin, the fix flip and the free pint" width="100%"> | <img src="evidence/freeze/local-20261205T115427Z/screens/audit-taproom-desktop.png" alt="r/whogoes audit page: function by persona matrix with red cells and tx-hash stamps" width="100%"> |

| One row, in detail | The lure realm ("Crooked Latch") |
|---|---|
| <img src="evidence/freeze/local-20261205T115427Z/screens/row-setadmin-desktop.png" alt="r/whogoes row page for SetAdmin: both tx hashes, clone paths and the fix line" width="100%"> | <img src="evidence/freeze/local-20261205T115427Z/screens/crooked-latch-desktop.png" alt="The Crooked Latch tavern page with its claim-a-free-pint call" width="100%"> |

**The headline demo** (`evidence/demo/local-20261205T115652Z/`, the run on the frozen registry): the owner of a token whose `SetAdmin` authorises on `OriginCaller` signs *claim a free pint* on the hostile tavern realm. The stranger calling the same function is refused (`unauthorized (origin)`). The owner's own signature hands admin to the attacker: `admin-before.txt` shows `g1dq0tr3…`, `admin-after.txt` shows `g1afhxh8…`. The registry audit of that token was filed at a lower block height than the lure was signed (`registry-home-after.txt`: "filed at height **347** < demo signature at height **437**", a snapshot taken before the stress filing that later makes `Count()` 7), so the audit was on the registry before the pint, and before the tavern itself existed: `results.tsv` row `addpkg-freepint` deploys the Crooked Latch at height 433 (filed 347 < tavern 433 < signed 437; on gnodev a block follows each transaction, so these heights prove order, not time).

## 💡 The Problem & Solution

### The Problem

Gno gives a realm several ways to ask "who is calling me?"; four of them decide admin rights: `unsafe.OriginCaller()` (the transaction signer, Gno's `tx.origin`), `cur.Previous().Address()` (the immediate caller), `cur.Previous().IsUser()` (any user-controlled caller, **MsgRun scripts included**) and `cur.Previous().IsUserCall()` (a direct MsgCall from a user key). When only the direct caller may hold admin rights, the immediate-caller check is the one that holds:

- A realm that authorises on `OriginCaller` can be called as its admin by **any realm its admin calls in a signed transaction** (the free pint above is one).
- A realm that only checks "is it a user?" and waves realm callers through is reachable by any stranger through a one-line hop realm.
- `IsUser()` admits MsgRun scripts.

Core named the first class itself: at the Onyx commit, [`chain/runtime/unsafe`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/gnovm/stdlibs/chain/runtime/unsafe/unsafe.gno) quarantines `OriginCaller`, because forcing call sites to name the package "makes the bug class greppable", and its doc warns that "A malicious realm called by the EOA can act AS the EOA against any other realm relying on OriginCaller as auth". But grep cannot tell an intended use from an exploitable one. Of 60 live user realms sampled read-only on onyx-1, 20 reference `unsafe`, and core realms use `OriginCaller` on purpose, with written reasoning (for example the operator-slot squat guard in [`r/gnops/valopers`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/examples/gno.land/r/gnops/valopers/valopers.gno#L160-L167)). A realm author about to deploy has nothing to *see* whether the guard holds against a real impostor.

### The Solution

`wgt audit gno.land/r/alice/token`:

1. reads the realm's source from chain (`vm/qfile`) and its typed ABI (`vm/qfuncs`);
2. deploys a **clone of its code under our sandbox namespace** (its state starts from the clone's own `init()`), with hard-coded addresses rewritten to sandbox personas, every rewritten line reported;
3. generates a hop realm and a hostile realm for that clone;
4. sends **real transactions** at every exported crossing function it can reproduce on a clone (functions that reach another r/ realm get none), as up to five personas: the owner twice, a stranger and, if the stranger is refused, a hop realm, the lured owner and a MsgRun script; exported non-crossing setters that write state get the stranger, hop-realm and MsgRun knocks only;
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

### Red, green, grey

| State | Rule (all must hold) | Evidence shown |
|---|---|---|
| 🟥 **red — let in** | the row is owner-only, the persona's tx succeeded, its state change equals the owner's, **and that held on two fresh clones** | both tx hashes, both clone paths, the fix line |
| 🟩 **green — turned away** | the persona's tx was an *attributed identity* refusal (a panic from the clone's own caller check, or from a `p/` guard it calls) and the state stayed unchanged | the refusal's tx hash and its panic text |
| ⬜ **blocked** | refused by a precondition (balance, allowance) or by a refusal the classifier cannot attribute to a caller check | refusal hash, reason. Never counted as turned away |
| 🟨 **open** | the stranger called it directly and succeeded: no guard against strangers (any-realm for exported non-crossing setters) | the stranger's hash and the effect. Never red, because intent is unknowable |
| ⬛ **grey — not reproducible in sandbox** | anything else, with one named reason (`external-realm`, `baseline-refused`, `no-visible-effect`, `effect-differs`, `arg-type`, …) | the reason. A function that reaches an imported `r/` realm gets **no tx at all** |

The rule that matters most is the second: **a false red is the failure that would sink the tool**, so red needs two reproductions from clean clones, green needs an attributed identity refusal, and everything ambiguous is grey with its reason.

## 🏗️ Architecture & Tech Stack

<img src="docs/architecture.png" alt="Architecture: which persona touches which function of the clone, the real tabtoken.SetAdmin row, and its verified fix" width="100%">

The pipeline (`docs/architecture-pipeline.png`, interactive version `docs/architecture.html`, served at https://whogoes-ledger.vercel.app/architecture/; every box greps to a code line, checked by `scripts/check-architecture.sh`: 32 elements, 76 greps, 0 failures):

`vm/qfile` + `vm/qfuncs` → clone with address rewrite → `addpkg` under the sandbox namespace → probe codegen (hop, lure, MsgRun sources) → five-persona runner → differential classifier → twice-from-clean re-verification → fix check → registry realm `Render()`.

| Layer | Technology | Where |
|---|---|---|
| CLI `wgt` | Go 1.25 (clone, probe codegen, persona runner, classifier, refusal attribution, fingerprinting) | `cmd/wgt`, `internal/` |
| Guard package | Gno `p/<ns>/whogoes`: `MustBeCaller`, `MustBeRealm`, `MustBeDirectUser` | `gno/p/whogoes` |
| Registry realm | Gno `r/<ns>/whogoes`: filings, curators, `Render()` with SVG matrix and stamp ledger | `gno/r/whogoes` |
| Demo realm | Gno "Crooked Latch" lure realm and its token | `gno/demo/freepint` |
| Seeded samples | five realms with a written expected matrix (`samples/expected.tsv`) | `samples/` |
| Chain | Gno.land at the Onyx commit `296f29ac3`, `gnodev` for the local lane | `scripts/` |

## 🏆 Gno.land Integration

The chain is the engine, not decoration. The tool uses these chain primitives, each proven by a transaction or query in `evidence/precheck/` or the filetests:

- `vm/qfile` and `vm/qfuncs`: read a deployed realm's source and typed ABI.
- `vm/qpkgmeta`: wait until clone and helper realms are `live` before any probe.
- `vm/qrender` and `vm/qeval`: fingerprint a clone's state before and after each call.
- `addpkg`: deploy clones, hop realms and lure realms under the sandbox namespace.
- `MsgCall`, `MsgRun`: the persona transactions.
- Interrealm calls with `cross(cur)` and `cur.Previous()`, `IsUser()`, `IsUserCall()`, `IsCurrent()`: the model under test, and the guards that fix it.

The classifier is built on what the Onyx commit does, measured rather than assumed: a hop realm shows `PreviousRealm` ≠ user; a MsgRun script appears as `gno.land/e/<runner>/run` with `IsUserCall=false`; an exported non-crossing setter cannot be MsgCalled but is writable by any hop realm or MsgRun script through declaring-borrow (`evidence/experiments/s3-boundary-*`).

## ⛓️ Live Deployment

**Landing page + pitch deck:** https://whogoes-ledger.vercel.app (static, on Vercel; the deck is at `/deck/`). The pages are in `site/`; their numbers and hashes come from `evidence/` and are local-lane hashes, like the rest of this repo.

**Not on the Onyx testnet yet.** As of 2026-12-05 the Onyx faucet drip, a manual step, has not been done and the deploy key is unfunded, so every transaction hash in this repo is from a **local gnodev chain built from the Onyx commit `296f29ac3`** (lane `local`) or its mirror on a second port (lane `mirror`, not Onyx). Hashes are tagged by lane and never mixed; `evidence/README.md` says which folder backs which claim. A local-lane hash is never shown as an Onyx hash.

What does touch onyx-1 today is read-only: `vm/qfile`, `vm/qfuncs`, `vm/qpkgmeta` and `/status` queries (source and ABI of real realms, block cadence ≈ 3.3 s, `evidence/precheck/onyx-block-time.txt`). The Onyx half is scripted and refuses to send anything before a balance preflight: `scripts/freeze.sh --lane onyx --plan evidence/runs/local-tpkmf1` (it runs `scripts/onyx-p1a.sh`, then `scripts/registry-onyx.sh`).

**onyx-1 parks new code until it is enabled.** Its `params/vm:p:code_submission_policy` is `inert` and its `pkg_approvers` param lists 7 addresses (`evidence/precheck/onyx/onyx-readonly-20261205.txt`, read-only): any key may `addpkg`, but the package is stored inert until an approver sends `MsgEnablePackage`; core's reference approver, [`contribs/gpao`](https://github.com/gnolang/gno/blob/296f29ac3a70e2110bdc84c0975aa43625b31132/contribs/gpao/README.md), typechecks the package off-chain and enables it automatically. A package that fails that typecheck stays parked, so `scripts/deploy.sh` runs `gno lint` + `gno test` before any Onyx send and polls `vm/qpkgmeta_json` until each package is `live` before deploying the next one that imports it.

**Freeze (versioned deploy).** The registry carries `const Version = "1.0.2"` (`gno/r/whogoes/home.gno`); the git tag `v1.0.2` marks the frozen code. `scripts/freeze.sh` deploys only from a clean tree whose on-chain and cell-deciding code (`gno/`, `samples/`, `cmd/`, `internal/`, `go.mod`, `go.sum`) is identical to that tag (`--rehearsal`, local lane only, is the untagged pre-tag mode). It seeds the audits by script, reads `Version` back from the chain and writes `evidence/freeze/<lane>-<timestamp>/MANIFEST.md`.

| Tagged v1.0.2 freeze, local lane | Result | Evidence |
|---|---|---|
| Version read back, oracle | on-chain `Version` 1.0.2; 12/12 rows vs `samples/expected.tsv`, 0 false red, 0 false green | `evidence/freeze/local-20261205T115427Z/MANIFEST.md`, `evidence/runs/local-tpkmf1/compare.txt` |
| Page checks | 16 registry and demo pages plus the lookup form at 1280 and 390 px: 34/34 (status 200, no horizontal overflow, no broken image, no leaked `<gno-…>` tag, the lookup form lands on its result) | `…/MANIFEST.md`, `…/manifest.json` |
| Render gas (MsgRun probe, `scripts/render-gas.sh`) | home 27 %, `a/1` 7 %, `a/1/f/SetAdmin` 6 %, the 32-row stress audit `a/7` 47 % of the 3B query cap | `…/render-gas.txt` |
| Deploy cost | 14.592 GNOT: guard package and sample originals 3.945, registry 10.647 | `evidence/deploy/local-20261205T115433Z/deploy.tsv` |

On Onyx it is the same script once the keys are funded: `scripts/freeze.sh --lane onyx --plan evidence/runs/local-tpkmf1`. The local run is only the cell plan (which rows to send, which to skip): every probe is re-sent on onyx-1 and filed with onyx-1 hashes, and the registry draws its local-lane banner only on audits filed from the local chain.

## 📊 Engineering Rigor

| Metric | Value | Where |
|---|---|---|
| Go tests (functions passed / failed) | 62 / 0 | `evidence/tests/summary.txt` |
| Gno tests, `p/` + `r/` unit and filetests | 41 / 0 | `evidence/tests/summary.txt` |
| `gno lint` | exit 0 | `evidence/tests/summary.txt` |
| Sample matrix vs written oracle | 12 / 12 rows, 60 cells (12 rows × 5 personas) as written; of the 24 hop and lured-owner cells (the only columns that can turn red) 16 were decidable: the 3 expected reds and 13 greens, **0 false red, 0 false green** | `evidence/runs/local-tpkmf1/compare.txt` (the frozen v1.0.2 run), `wgt expect` |
| Two clean chains | identical matrices, outcomes, gas and panics at the frozen v1.0.2 (runs `local-tpkmf1` and `local-tpkmku`: 70 txs, 64 observations, 0 differences); the guard package, the five sample originals and the registry deploy with identical tx hashes on both chains (7 of 7, `evidence/deploy/local-20261205T115433Z`, `…T115802Z`) | `evidence/runs/compare-local-tpkmf1-tpkmku.txt` |
| Real realms scanned as local clones | 17 of 17 cloneable (of 60 sampled), 0 red; 10 had a decidable attack cell, 7 were fully grey (scanned with wgt `9a2bd5e`; its diff to v1.0.2 in `cmd/` and `internal/` is 3 lines in `cmd/wgt/audit.go` plus a test) | `evidence/coverage/coverage.txt` (counts only) |
| Rendered pages | 34 / 34 checks (16 pages plus the lookup form, at 1280 and 390 px): HTTP 200, 0 overflow, 0 broken images | `evidence/freeze/local-20261205T115427Z/MANIFEST.md` |
| Registry stress | 32-row, 57 KB audit renders without running out of gas on the local gnodev query path (47 % of the 3B query cap, measured at the freeze) | `evidence/runs/local-tpkmf1/stress/`, `evidence/freeze/local-20261205T115427Z/MANIFEST.md` |

The sample matrix is committed in git before the first audit run and changed only with evidence. One disagreement between the written expectation and a blind oracle derived from source alone was settled by a hand-written transaction (`evidence/oracle/settle-*`), not by editing the table.

### Attacks defeated

| Control | Why it is load-bearing | Test |
|---|---|---|
| `MustBeCaller` checks `cur.Previous()`, not the origin | an owner lured through a hostile realm must be refused | `gno/p/whogoes/filetests/z05_owner_lured_caller_filetest.gno`, contrast `z06_…origin_contrast…` |
| `MustBeCaller` refuses a stranger's hop realm | the "users only, realms waved through" bug | `z03_stranger_hop_caller_filetest.gno` |
| `MustBeRealm` compares the exact path | a prefix-squatting realm (`…/helper2`) must not pass as `…/helper` | `z08_prefix_squat_realm_filetest.gno` |
| `MustBeRealm` rejects an empty path | users have an empty package path and must never match | `z15_empty_realm_path_filetest.gno` |
| `MustBeDirectUser` refuses a MsgRun script | `IsUser()` alone would admit the ephemeral run realm | `z11`–`z13` filetests |
| Every guard checks `rlm.IsCurrent()` first | a realm value captured earlier and passed in later is stale | `z14_stale_realm_value_filetest.gno` |
| Red needs two clean clones | one run can be luck or leftover state (a rewrite artifact would repeat on every clone, which is why each rewritten line is reported) | `internal/classify` tests, `wgt expect` |
| Green needs an attributed identity refusal | a failed tx for any other reason must not be stamped as a guard | `internal/refusal` tests (A5 fixtures) |
| Receipt parser ignores `--=` error banners as tx hashes | a pre-block refusal printed an empty hash then `--= Error =--` | `internal/gnokey/gnokey_test.go` |

Kept as regressions after an outside review panel's claims were checked against the code: the receipt parser read `--=` as a transaction hash on a pre-block refusal; a round-3 rule greyed two real caller-keyed writers (now `open`); registry filings were not simulated (now simulate first, with a chain-id check).

### Honest limits (11)

1. **No Onyx deployment yet.** All evidence is local-lane (gnodev at the Onyx commit) or mirror; the Onyx half waits on faucet funding. Then each package must be enabled by an onyx-1 approver before it goes live (see Live Deployment).
2. **Reachability, not intent.** A red cell proves an impostor reproduced the owner's effect. Core realms use `OriginCaller` deliberately, and fix lines are conditional ("if only the admin may act…"); `Render("rules")` says so.
3. **Clone fidelity.** Hard-coded addresses are rewritten to sandbox personas (the report lists each rewritten line). A realm whose behaviour depends on external stateful realms is not reproducible: those functions are grey `external-realm` and get no transaction.
4. **v1 scope is self-contained realms.** Of 60 live user realms sampled on onyx-1 (every 12th of the first 1,000 `gno.land/r/g1` paths `vm/qpaths` returned at height 1630115, rows 1 to 709: a systematic sample of that listing, not a census; `scripts/sample-qpaths.sh --height 1630115` re-draws it), 17 were cloneable and scanned.
5. **MsgRun is closed to other signers on onyx-1 and gnoland-1 (their `run_submitters` lists hold 1 and 3 addresses)**, so that persona is a *latent* column on the local lane and grey on Onyx.
6. **Open rows get no attack cells.** If a stranger can call a function directly, its other cells are not judged. Exported non-crossing setters are "open — any realm"; a guarded one is grey (v1 does not judge guarded borrow rows).
7. **Refusal classification is static.** A `panic` site the AST walk cannot decide is `blocked`, never green. The rule errs toward neutral.
8. **Guards check the immediate caller only.** A helper realm calling on behalf of a user is the helper; a chain of helpers is not followed.
9. **Real third-party reds stay private.** A red on someone else's realm is shown publicly only after its author has been told. The 17 real-realm scans found 0 red and 8 open cells (realm names withheld); one non-sample realm is public because every attack cell was green, blocked or grey.
10. **Self-filed so far.** Every registry filing was made by our own keys (curator, plus one stranger-key stress filing); no outside address has filed an audit yet.
11. **One argument vector, init-time state.** Every persona sends the same attacker-chosen arguments (address = the attacker key, string = `"wgt"`, integers = 1), and a clone starts from its own `init()`, not from the original's live state: a guard that depends on state set after deploy, or that refuses only some arguments, is judged against that state and those arguments only.

## 🚀 Getting Started

### Prerequisites

- Go 1.25 and a `gno` checkout at the Onyx commit `296f29ac3` (`GNOROOT`, default `~/src/gno-onyx`), with `gnodev` and `gnokey` installed from it
- six testnet-only keys (`wgt-deployer`, `-owner`, `-stranger`, `-runner`, `-hopper`, `-attacker`) in `~/.config/gno/trespass/`, at the fixed addresses listed in `scripts/lib.sh`; `scripts/gnodev-local.sh` premines those addresses. No key-creation script ships in this repo yet

### Installation

```bash
git clone https://github.com/edycutjong/whogoes && cd whogoes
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

The local lane needs no testnet GNOT (the six addresses are premined on gnodev), but it does need those six local keys. The Onyx lane needs funded testnet keys and is scripted, not yet run: the planner dry-run measured the cost in `evidence/`. `scripts/freeze.sh --lane onyx` (with the local gnodev lane up for its pre-send checks) wraps the whole Onyx half: `scripts/onyx-p1a.sh` (balance preflight, then `deploy.sh`), then `scripts/registry-onyx.sh` (sample audits via `scripts/onyx-audit.sh`, filings, coverage, then the free-pint demo on onyx-1 via `scripts/demo-pint.sh`, then screenshots).

**Before you deploy:** load your realm on the local gnodev chain and run `wgt audit gno.land/r/<you>/realm --lane local --out ~/wgt-runs/realm`; `--source` defaults to the audit lane, so the source and ABI are read from that same local chain. That is how the five seeded samples are audited.

### Use the guard package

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
```

CI (`.github/workflows/ci.yml`) runs three jobs on every push and pull request: `go vet` + `gofmt` + `go test ./...`; `gno test` + `gno lint` on `p/whogoes`, `r/whogoes` and the samples with the Gno toolchain built from the pinned Onyx commit `296f29ac3`; and `gitleaks` over the full history. The audit demo itself needs a running chain and is not part of CI. Dependabot watches Go modules and the workflow actions.

## 📁 Project Structure

```
cmd/wgt/            the CLI: clone, audit, expect, analyze, file, parsecheck
internal/           classify · refusal · fingerprint · probe · rewrite · gnokey · lane · analyze · fetch · bech32
gno/p/whogoes/      guard package + 16 filetests
gno/r/whogoes/      registry realm (Render, SVG matrix, stamps) + tests
gno/demo/freepint/  the Crooked Latch lure realm
gno/testrealms/     hop, lure, relay and guarded helper realms used by the tests
samples/            five seeded realms, expected.tsv (the oracle), oracle-blind.tsv
scripts/            local and Onyx lanes, deploy, audit, demo, tests
evidence/           receipts, run JSON, screenshots, test logs — every number here greps to this folder
docs/               architecture.html / .png, README and BUIDL assets
```

## 🗺️ Roadmap

- [x] Five-persona runner with the attributed-refusal classifier and twice-from-clean re-verification
- [x] Guard package with 16 filetests; registry realm with an SVG matrix and a fix line per red
- [x] Sample matrix equals the written oracle: 0 false red, 0 false green
- [x] Free-pint lure demo with the audit filed before the lure
- [ ] Onyx deployment of the registry and the sample audits (waiting on faucet funding)
- [ ] An audit filed by an address that is not ours
- [ ] Disclose real-realm findings to their authors, then publish them
- [x] CI workflow, LICENSE, SECURITY and CONTRIBUTING
- [ ] `gnomcp` tool `audit_realm` (cut line)

## 📽️ Demo Materials

- Free-pint evidence: `evidence/demo/local-20261205T115652Z/`
- Registry screenshots at 1280 px and 390 px: `evidence/freeze/local-20261205T115427Z/screens/` (frozen v1.0.2)
- Architecture: `docs/architecture.html`, `docs/architecture.png`, `docs/architecture-pipeline.png`
- Demo video and live links: not published yet

## 📄 License

MIT, see [LICENSE](LICENSE). Security reports and disclosure norms: [SECURITY.md](SECURITY.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md) · [Code of Conduct](CODE_OF_CONDUCT.md).

## 🙏 Acknowledgments

Built for the DoraHacks Gnome Tavern hackathon on Gno.land. An outside review panel (Grok, Qwen, DeepSeek) prompted checks that found the bugs listed above.
