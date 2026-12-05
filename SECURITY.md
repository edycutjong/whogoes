# Security policy

## Scope

Who Goes There (`wgt`) clones a Gno realm into a sandbox namespace and sends transactions at the clone only. It never sends a probe transaction to someone else's live realm path. A report is in scope if:

- `wgt` sends a transaction to a realm it does not own (a sandbox-escape), or
- a red cell can be produced without a succeeded hijack transaction (a false red), or
- a key, mnemonic or token is committed to this repository.

## Reporting a vulnerability

Please open a private security advisory on this repository (Security → Report a vulnerability). Do not open a public issue for a sandbox-escape or a leaked secret. Expect a first reply within a few days; this is a hackathon project maintained by one person, so there is no formal SLA.

## Responsible disclosure of findings about third-party realms

Audits of other people's realms are run on local clones. A red on a real third-party realm stays private until its author has been told; only seeded sample realms and consented audits are published.

## Keys

All keys used by the scripts are testnet-only and live outside the repository (`~/.config/`). The repository ships no private keys.
