# How Who Goes There differs from the other Gnome Tavern security and testing tools

One boundary line per tool. Every statement about another project comes from that project's own public BUIDL
description on DoraHacks as listed on 5 Dec 2026 (209 approved BUIDLs that day; under-review entries are not visible, so
this is a floor). We did not run their code, so nothing below is a claim about quality: it is only about what each project
says it does.

| Project (BUIDL) | What its page says it is | Boundary with Who Goes There |
|---|---|---|
| **Ironclad** (51995) | Static security analyzer: 15 AST rules, SARIF, MCP, GitHub Action, plus an on-chain attestation registry. | Ironclad reads the code; Who Goes There calls it. We clone the realm into our own namespace and send real transactions as the owner and up to four impostors, then report which call a stranger or a lured owner got through. |
| **RealmProof** (52166) | Testing workbench: scenarios, expected vs observed, JSON evidence with SHA-256 fingerprints, and a digest realm. | RealmProof runs scenarios and compares expected with observed behaviour; Who Goes There generates the probes from the realm's exported functions and fixes the personas (stranger, hop realm, owner lured through a hostile realm, MsgRun script), so nobody has to think of the attack. |
| **OnyxSage** (51682) | An AI agent that scores realms and posts versioned verdicts on-chain. | OnyxSage publishes a score; every red cell here is two transaction hashes from clean clones that you can replay (on a local chain built from the Onyx commit), and anything we cannot reproduce is grey with the reason. |
| **GasScope** (52095) | Static gas and allocation profiler with a flamegraph and an on-chain leaderboard. | GasScope answers what a call costs; Who Goes There answers who is allowed to make it. No overlap in the question. |

Not tabulated: other security- or testing-flavoured entries we found (gno-sentinel 52334, Realmguard 52880, VeriRealm 52819,
Assayer 52664, RealmCheck 52751, soup 52118, RealmFlow 52067, BugTavern 52337). Their BUIDL texts describe scanners or
analyzers, on-chain audit or attestation registries, a testing IDE, or a bounty platform (Realmguard also a remediation engine,
VeriRealm also a bounty vault and an AI auditor skill). None describes sending impostor transactions in its BUIDL text; we did
not open their code.

## Added 13 Dec 2026: four more security entries

Same method: each line comes from that project's own BUIDL description as listed on 13 Dec 2026 (603 approved BUIDLs
that day). We did not run their code.

| Project (BUIDL) | What its page says it is | Boundary with Who Goes There |
|---|---|---|
| **Bouncer** (54013) | Deterministic scanner with nine rules from the Gno security and review guides. For three classes (B01 leaked pointers, B03 untrusted callbacks, B05 bypassable payment guards) it writes an attacker realm and runs it against the exact source: PROVEN, or it stays a warning. Realms call `Check()` on chain to refuse failing packages; it reports 21 findings and 0 false alarms over the 328 packages of Gno's `examples/`, and a 55-realm mainnet census. | Bouncer executes attacks too, so "reads vs calls" does not separate us from it. What it covers that we do not: those three bug classes, a measured precision over 328 packages, and an on-chain policy other realms enforce. What we test that its page does not name among the classes it proves: caller identity. Every crossing function we can reproduce gets the same call as a stranger, a hop realm, the owner lured through a hostile realm and a MsgRun script, judged against the owner's own effect on two fresh clones, with the tx hashes. |
| **WardScan** (53562) | Static AST engine with 12 rules (WS-001 to WS-012), among them cross-realm identity bugs and bypassing origin checks through `chain/runtime/unsafe`; fetches live source from gnoland-1 or onyx-1; a guard library; an audit registry on gnoland-1 mainnet. | WardScan flags the `OriginCaller` pattern by reading the source, and it is on mainnet, which we are not. We send the impostor calls and stamp whether one got the owner's effect. A flag says the pattern is present; a red says an impostor got in on a clone. |
| **CrossCheck** (53937) | Static analyzer with 8 rules, among them CC-002 (`OriginCaller` auth phishing); SARIF, an MCP server, storage-deposit estimates, and an attestation registry on onyx-1. | Same boundary as WardScan: CC-002 reads for the pattern; we execute the lure against it. |
| **Crucible** (53241) | Stateful property fuzzer that shrinks counterexamples into Gno tests, a 10-rule static auditor (origin/previous-realm confusion among them), and an on-chain invariant arena. | Crucible's fuzzer executes too, against invariants that someone writes. Who Goes There needs no written invariant: the owner's own effect is the oracle, and the four impostors are fixed. |

## What we do not do

- We are not a replacement for a static analyzer. Rules that read source (Ironclad's, WardScan's, CrossCheck's) can flag
  patterns we never execute, and Bouncer proves three bug classes we do not test.
- A green cell is "the call was turned away by an identity check in our sandbox, with state unchanged" (an attributed refusal), not a proof of safety. Limits (clone fidelity, realms
  with external state, the MsgRun path being closed to other signers on onyx-1 and gnoland-1) are in the README.
- The registry shows results for our own five seeded sample realms and one third-party realm whose every attack cell was
  green, blocked or grey; the other 17 real-realm scans are counts only, with realm names withheld until their authors are
  told (README, limit 9).
