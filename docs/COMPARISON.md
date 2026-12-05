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

## What we do not do

- We are not a replacement for a static analyzer. Rules that read source (Ironclad's) can flag patterns we never execute.
- A green cell is "the call was turned away by an identity check in our sandbox, with state unchanged" (an attributed refusal), not a proof of safety. Limits (clone fidelity, realms
  with external state, the MsgRun path being closed to other signers on onyx-1 and gnoland-1) are in the README.
- The registry shows results for our own five seeded sample realms and one third-party realm whose every attack cell was
  green, blocked or grey; the other 17 real-realm scans are counts only, with realm names withheld until their authors are
  told (README, limit 9).
