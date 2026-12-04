#!/usr/bin/env bash
# Onyx half of P0a, human-gated only by the hCaptcha faucet.
# Precondition: ONE faucet drip (100 GNOT) to wgt-deployer g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94.
# Spreads 5 GNOT to each persona key, then runs precheck.sh against onyx-1.
# Budget (from gnodev receipts at the Onyx commit, same gas params): addpkg <= 1 GNOT incl. storage
# fee, call/run <= 0.03 GNOT fee each -> whole run < 30 GNOT including the 25 GNOT spread.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd); RPC=https://rpc.onyx.testnets.gno.land:443; CHAIN=onyx-1
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
T=gno.land/r/$DEP/wgtpre/target
bal=$(gnokey query bank/balances/$DEP -remote $RPC | sed -n 's/^data: "\([0-9]*\)ugnot"/\1/p')
[ "${bal:-0}" -ge 40000000 ] || { echo "wgt-deployer has ${bal:-0}ugnot; needs >= 40 GNOT (faucet drip, HUMAN-TODO)"; exit 2; }
gnokey query vm/qpkgmeta_json -data "$T" -remote $RPC | grep -q '"status":"absent"' || { echo "$T already exists on onyx-1; bump the wgtpre path"; exit 3; }
OUT="$HERE/onyx"; mkdir -p "$OUT/raw"
for a in g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40 g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys; do
  gnokey maketx send -to "$a" -send 5000000ugnot -gas-fee 10000ugnot -gas-wanted 10000000 -chainid $CHAIN -remote $RPC \
    -broadcast -insecure-password-stdin -home "$GNOHOME" wgt-deployer < "$GNOHOME/.password" > "$OUT/raw/00-fund-$a.txt" 2>&1
done
EXPECT_RUN=fail "$HERE/precheck.sh" onyx-1 "$RPC" "$CHAIN" "$OUT"
