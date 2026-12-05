#!/usr/bin/env bash
# What a registry page costs to render, measured on the local lane: a MsgRun
# script calls whogoes.Render(<path>) inside a real tx, and the receipt's
# GAS USED is the page's cost against the store as filed (plus the small
# MsgRun overhead). vm/qrender runs under a 3B query gas cap.
#   scripts/render-gas.sh [path ...]      # default: "" (the home page)
# Local lane only: onyx-1 does not accept MsgRun from strangers.
set -uo pipefail
export PATH=$HOME/go/bin:$PATH
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94
[ $# -gt 0 ] || set -- ""
for P in "$@"; do
  D=$(mktemp -d)
  cat > "$D/main.gno" <<EOF
package main

import "gno.land/r/$DEP/whogoes"

func main() {
	println(len(whogoes.Render("$P")))
}
EOF
  o=$(cd "$D" && gnokey maketx run -gas-fee 3000000ugnot -gas-wanted 3000000000 -chainid dev \
      -remote http://127.0.0.1:36657 -broadcast -insecure-password-stdin -home "$GNOHOME" \
      wgt-stranger main.gno < "$GNOHOME/.password" 2>&1)
  rm -rf "$D"
  bytes=$(grep -m1 -E '^[0-9]+$' <<<"$o")
  gas=$(awk '/^GAS USED:/{print $3}' <<<"$o")
  if grep -q '^OK!' <<<"$o" && [ -n "$gas" ]; then
    echo "render [$P]: ${bytes:-?} bytes · gas used $gas of the 3000000000 query cap ($(( gas * 100 / 3000000000 ))%)"
  else
    echo "render [$P]: FAIL $(head -c 200 <<<"$o")"; exit 1
  fi
done
