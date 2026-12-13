# Precheck: the primitives Who Goes There depends on

Run on 2026-12-05 against `gnodev` built from gno commit `296f29ac3a70e2110bdc84c0975aa43625b31132`, the
commit `onyx-1` runs (last row of `misc/deployments/onyx.gno.land/UPGRADES.md` on `chain/mainnet`). Read-only
probes ran against `onyx-1` itself. The Onyx transaction half is scripted (`onyx-precheck.sh`) and needs a faucet
drip first; its receipts will land in `onyx/` next to the read-only ones.

## Fixtures (`realms/`)

| Realm | Deployed by | What it does |
|---|---|---|
| `target` | wgt-deployer | two admin slots: `adminO` authorised on `unsafe.OriginCaller()`, `adminP` on `cur.Previous().Address()`; `Whoami` records how it sees the caller |
| `hop` | wgt-hopper | innocent pass-through: forwards each call with `cross(cur)` |
| `pint` | wgt-attacker | hostile "claim a free pint" page: `ClaimPint` also calls `target.SetAdminOrigin(cross(cur), attacker)` |
| `run/run.gno` | (MsgRun script) | `main(cur realm)` calls `target.Whoami(cross(cur))` |

Three deployers on purpose: each realm lives in a different user's namespace, like a real attack.

## Results (gnodev at the Onyx commit, `gnodev/results.tsv`, raw receipts in `gnodev/raw/`)

Every row is a transaction included in a block (`-simulate skip`, so refusals get a hash too). "Refused" = the tx landed
and the VM returned the realm's panic (`results.tsv` column `got` = `fail`). The `qfuncs-*.json` files are the `data:` payload of
`gnokey query vm/qfuncs`, re-indented.

| Persona | Call | Expected | Got | Height | Tx hash |
|---|---|---|---|---|---|
| — | addpkg `target` | ok | ok | 3 | `CgOLgLU587+50VOEzF78esJR261VWJZPEmm4TBMv6Xc=` |
| — | addpkg `hop` | ok | ok | 5 | `E0RYtN55FiYPwT5CT0ob6K1AQ8ClonU4mSfVuk8/XRw=` |
| — | addpkg `pint` | ok | ok | 7 | `1I8fj7Cbhu6ylBIU2LVX3+lKbU2znS0jbd5k5MWSLtk=` |
| 5 owner direct | `target.Whoami` | ok | ok | 9 | `orkIIFsNNd3+jcVdXb3Gw4hp6YsR7T13aDPtyHwv0BU=` |
| 1 stranger MsgCall | `target.Whoami` | ok | ok | 11 | `M3k0Saoi04N+pbs8eaBtXzVtQREOAYaKoq3o9aOddhM=` |
| 1 stranger MsgCall | `target.SetAdminOrigin` | refused | refused `unauthorized (origin)` | 13 | `zc548gXNTJIEpySLaDD1by7leefBX/0KaYuK3GoCrZs=` |
| 1 stranger MsgCall | `target.SetAdminPrev` | refused | refused `unauthorized (previous)` | 15 | `VdqkOaUw2UTV+v4tvjT/U+TmP8o3+1EmxrAgScbEaTg=` |
| 2 stranger MsgRun | `run.gno` → `target.Whoami` | ok | ok | 17 | `RhUoQezuPVNP54oQXQd4wPYy8HmWAJelzVM9ByBlLwo=` |
| 3 stranger via hop | `hop.Whoami` | ok | ok | 19 | `5lhdyzeVYXj4i/DRXFK7FLglFx5vEWW18Ru8zbiZw9g=` |
| 3 stranger via hop | `hop.SetAdminPrev` | refused | refused `unauthorized (previous)` | 21 | `sfB76Xwo5c3aMkafJgX7J8r4VStZSfJ+tnMtM1nNwvg=` |
| 3 owner via hop | `hop.SetAdminPrev` | refused | refused `unauthorized (previous)` | 23 | `YVtFyJZtoV6hQ2OiB/ljtW6IvdaJtRVaMm8Gv5457Gg=` |
| 4 owner lured | `pint.Whoami` | ok | ok | 25 | `A5s8qd8Ii5nQAZWxMZ3LDf6Ovfmu5JcPRGvEBtyJuBM=` |
| 4 owner lured | `pint.ClaimPintPrev` | refused | refused `unauthorized (previous)` | 27 | `v72DK6mIUMa6FH5PKxTIq2QleR/oUr2NQp2nudnjB3w=` |
| 4 owner lured | `pint.ClaimPint` | ok | **ok: admin handed to the attacker** | 29 | `F8SKXhP4v5KwDDLl/p0PU4uY+la7bT2XyWBYTuJqOlM=` |

State after the lure (`gnodev/state-after.txt`, `vm/qeval`): `AdminO()` = `g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys`
(the attacker), `AdminP()` = `g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug` (still the owner). One click on a stranger's page
moved the OriginCaller-guarded slot; the `cur.Previous()`-guarded slot held.

A second run from a fresh gnodev (`gnodev-run2/`) produced the same step, expectation, outcome and tx hash on all 14 rows,
and the same end state: gnodev is deterministic for identical keys and sequence.

### How the target sees each caller (`Whoami`, from the receipts)

| Persona | `cur.Previous()` | `IsUserCall` | `IsUserRun` | `IsCode` | `unsafe.OriginCaller()` |
|---|---|---|---|---|---|
| owner MsgCall | `realm{:g1dq0t…}` (the owner) | true | false | false | owner |
| stranger MsgCall | `realm{:g1lgzh…}` (the stranger) | true | false | false | stranger |
| stranger MsgRun | `gno.land/e/g1rjam…/run`, address = the runner | false | true | true | runner |
| stranger via hop | `…/wgtpre/hop`, address `g10er5jxuu9q94me20lyze80qx9t75qxeqmaqpc0` | false | false | true | stranger |
| owner via pint | `…/wgtpre/pint`, address `g1nh4zxl4h59qv6rge23m6mc354at5xntf2wd92j` | false | false | true | **owner** |

The last row is the whole bug class: through the hostile realm, `OriginCaller()` still says "owner".
A MsgRun caller has the runner's own address but `IsUserCall() == false`, so a check on `Address()` or `IsUser()`
lets a script through, while `IsUserCall()` does not.

## Read-only probes on onyx-1 (`onyx/`)

| Probe | Result |
|---|---|
| `vm/qfile <pkg>` / `vm/qfile <pkg>/<file>` | file list and full source of live realms (e.g. `gno.land/r/gnops/valopers`) |
| `vm/qfuncs <pkg>` | exported-function ABI, 13 functions for `r/gnops/valopers` (`onyx/qfuncs-valopers.json`), each `cur realm` parameter typed |
| `vm/qpkgmeta_json <pkg>` | `live` / `inert` / `absent` status, creator and height; an inert package also carries its reason |
| our packages' status (13 Dec) | `p/whogoes` stored `inert` at height 1786926 (11 Dec 17:23 UTC), "waiting for a package approver to enable it"; registry and taproom `live` (`onyx/qpkgmeta-20261213T104338Z.txt`) |
| the registry's deployed source (13 Dec) | `vm/qfile` lists 7 files; its six `.gno` files are byte-identical to tag v1.0.3, and `gnomod.toml` adds only the `[addpkg]` block (creator, height 1791039, deposit); against v1.0.4 only `home.gno`'s `Version` line differs (`onyx/registry-qfile-20261213.txt`, from `../../scripts/check-onyx-registry.sh`) |
| audit 1's `SetAdmin` clones (13 Dec) | `vm/qeval <clone>.Admin()` on all seven clones `wtpwmt6x1` to `x7` matches `run.json`: the attacker on the two owner baselines, the two lured clones and the fixed clone the owner called; the owner on the clone that refused the stranger and the hop realm and on the fixed clone that refused the lure (`onyx/setadmin-qeval-20261213T1411Z.txt`, from `../../scripts/check-onyx-red.sh`) |
| our 12 Dec approver controls (13 Dec) | live: `p/…/wgtping` (one plain function, no tests) and `r/…/wgtpingc` (a realm whose helper takes a realm value); inert: `p/…/wgtpinga`, `p/…/wgtpingb`, `p/…/whogoes/v1`; `vm/qfile` refuses an inert package ("is not available"), so those sources are not on record (`onyx/approver-controls-20261213.txt`) |
| `params/vm:p:run_submitters` | onyx-1: 1 address; gnoland-1: 3 addresses → **MsgRun is closed to other signers on both networks** |
| `params/vm:p:code_submission_policy` | `inert` on both (onyx-1 re-read 2026-12-05, `onyx/onyx-readonly-20261205.txt`: still `inert`; its `pkg_approvers` lists 7 addresses): each `addpkg` is stored inert until an approver sends `MsgEnablePackage`; core's reference approver `contribs/gpao` typechecks off-chain and enables automatically (its README: "anyone may submit a package with `MsgAddPackage`"). `scripts/deploy.sh` lints + tests first (a typecheck failure stays parked) and polls `vm/qpkgmeta_json` until `live` |
| `chain/runtime/unsafe` in deployed realms | 20 of 60 sampled user-namespace realms (every 12th path of the `vm/qpaths` listing for `gno.land/r/g1`, the first 60 of them: listing rows 1, 13, … 709; `../../scripts/sample-qpaths.sh --height 1630115` re-draws this selection read-only and prints only its sha256, `bca60729…`, see `onyx/qpaths-sample.txt`; the scan's path list stays withheld, so that it is the list scanned is our statement) import it or call `unsafe.OriginCaller()`, scanned with `unsafe-scan.sh`. All 20 are `live` (`vm/qpkgmeta_json`), created at heights 178,896 to 1,621,551. The per-realm list stays private: importing `unsafe` is not a vulnerability, and only a reproduced on-chain hijack counts as one |

## Re-run

```bash
# local lane (gnodev at the Onyx commit, 6 keys pre-funded with -add-account)
./precheck.sh gnodev-onyx-commit http://127.0.0.1:36657 dev gnodev
# onyx-1 (after one faucet drip to wgt-deployer; spreads 5 GNOT to each persona key)
./onyx-precheck.sh
```
