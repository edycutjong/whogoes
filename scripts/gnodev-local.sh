#!/usr/bin/env bash
# Local lane: gnodev built from the Onyx commit (296f29ac3), fresh state, the six
# Who Goes There testnet keys premined. RPC 127.0.0.1:36657, gnoweb 127.0.0.1:8898
# (RPC_PORT=46657 WEB_PORT=8899 = the "mirror" lane, a stand-in for Onyx in tests).
# GNOROOT must point at a gno checkout of the Onyx commit. p/nt/avl/v0 (the registry's import)
# (+ ufmt, mux: what the A12 realms import) are preloaded: a lazy load mid-run makes gnodev reload and replay the chain (heights renumbered).
set -euo pipefail
: "${GNOROOT:=$HOME/src/gno-onyx}"
GNODEV=${GNODEV:-$(command -v gnodev || echo "$HOME/go/bin/gnodev")}
want=296f29ac3a70e2110bdc84c0975aa43625b31132
have=$(git -C "$GNOROOT" rev-parse HEAD 2>/dev/null || echo unknown)
[ "$have" = "$want" ] || echo "warning: GNOROOT is at $have, the Onyx lane pins $want" >&2
ACC=()
for a in g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94 g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug \
         g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv \
         g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40 g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys; do
  ACC+=(-add-account "$a=1000000000000ugnot")
done
export GNOROOT
# Start from an empty directory: gnodev lazy-loads any gno workspace in its cwd,
# which would put packages on chain without a signed addpkg.
EMPTY=$(mktemp -d); cd "$EMPTY"
exec "$GNODEV" local -node-rpc-listener 127.0.0.1:${RPC_PORT:-36657} -web-listener 127.0.0.1:${WEB_PORT:-8898} -no-watch -paths ${WGT_PRELOAD:-gno.land/p/nt/avl/v0,gno.land/p/nt/ufmt/v0,gno.land/p/nt/mux/v0} "${ACC[@]}"
