#!/usr/bin/env bash
# unsafe-scan.sh <rpc> <pkgpath>... : list files in live realms that import chain/runtime/unsafe / call OriginCaller
R=$1; shift
for p in "$@"; do
  for f in $(gnokey query vm/qfile -data "$p" -remote "$R" 2>&1 | sed -n '/^data:/,$p' | sed 's/^data: //' | grep '\.gno$' | grep -v -e _test -e filetest); do
    hits=$(gnokey query vm/qfile -data "$p/$f" -remote "$R" 2>&1 | grep -c -e 'unsafe.OriginCaller()' -e '"chain/runtime/unsafe"')
    [ "$hits" -gt 0 ] && echo -e "$p/$f\t$hits"
  done
done
