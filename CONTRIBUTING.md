# Contributing

Thanks for looking. The rules that keep the matrix honest:

1. **Zero false reds.** A cell is red only when the hijack transaction succeeded on chain and reproduced twice from a clean clone, with both tx hashes linked. Anything ambiguous is grey with the reason.
2. **Clones only.** Never point a probe at a live third-party realm path.
3. **Numbers grep.** Any count or hash in the README or docs must appear in `evidence/`.

## Setup

- Go 1.25+ for the CLI.
- A Gno checkout at the Onyx commit `296f29ac3a70e2110bdc84c0975aa43625b31132` (`export GNOROOT=...`, `go install ./gnovm/cmd/gno ./contribs/gnodev` from it) for realm tests and the local lane.

## Before you open a PR

```bash
gofmt -l .                                   # must print nothing
go vet ./... && go test -count=1 ./...
gno test ./gno/p/whogoes/ ./gno/r/whogoes/
gno lint ./gno/... ./samples/...
gitleaks detect --no-banner
```

`scripts/test-all.sh` runs the first four and writes counts to `evidence/tests/summary.txt`. Keep commits small. By contributing you agree your work is licensed under the MIT license in `LICENSE`.
