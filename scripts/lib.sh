# Shared helpers for the Who Goes There scripts: one gnokey tx per call, raw
# receipt kept, one TSV row per tx. Source after setting RPC, CHAIN, OUT.
GNOHOME=${GNOHOME:-$HOME/.config/gno/trespass}
export PATH=$HOME/go/bin:$PATH GNOROOT=${GNOROOT:-$HOME/src/gno-onyx}
DEP=g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94   # wgt-deployer
OWN=g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug   # wgt-owner
STR=g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd   # wgt-stranger
RUN=g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv   # wgt-runner
HOP=g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40   # wgt-hopper
ATK=g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys   # wgt-attacker
_n=0
tsv_init() { mkdir -p "$OUT/raw"; LOG=$OUT/results.tsv
  echo -e "step\tkey\tmsg\tgot\theight\tgas_used\ttx_hash\tpanic\tpanic_frame" > "$LOG"; }
tx() { # tx <step> <key> <maketx args...>   (MsgRun: the script file is the last arg)
  local step=$1 key=$2; shift 2; _n=$((_n+1))
  local f="$OUT/raw/$(printf %02d $_n)-$step.txt"
  local tail=(); if [ "$1" = run ]; then tail=("${@: -1}"); set -- "${@:1:$#-1}"; fi
  echo "# gnokey maketx $* ${tail[*]/#$PWD\//} -chainid $CHAIN -remote $RPC $key" | sed "s#${ROOT:+$ROOT/}##g; s#$HOME#~#g" > "$f"
  gnokey maketx "$@" -chainid "$CHAIN" -remote "$RPC" -broadcast -simulate skip \
    -insecure-password-stdin -home "$GNOHOME" "$key" "${tail[@]}" < "$GNOHOME/.password" 2>&1 \
    | sed "s#${ROOT:+$ROOT/}##g; s#$HOME#~#g" >> "$f"
  local got=fail; grep -q '^OK!' "$f" && ! grep -q -- '--= Error =--' "$f" && got=ok
  local h g x p fr
  h=$(awk '/^HEIGHT:/{print $2; exit}' "$f"); g=$(awk '/^GAS USED:/{print $3; exit}' "$f")
  x=$(awk '/^TX HASH:/{print $3; exit}' "$f")
  p=$(grep -m1 '^panic: ' "$f" | cut -c8- | tr '\t' ' ')
  [ -n "$p" ] || p=$(grep -m1 '^Data: ' "$f" | cut -c7- | tr '\t' ' ' | cut -c1-200)
  fr=$(grep -m1 -E '^[A-Za-z_.()*]+ at gno\.land/' "$f")
  echo -e "$step\t$key\t$1\t$got\t${h:-}\t${g:-}\t${x:-}\t${p:-}\t${fr:-}" >> "$LOG"
  echo "$step: $got ${x:-no-hash} ${p:+— $p}"
}
call() { local step=$1 key=$2 pkg=$3 fn=$4; shift 4; local a=(); for x in "$@"; do a+=(-args "$x"); done
  tx "$step" "$key" call -pkgpath "$pkg" -func "$fn" "${a[@]}" -gas-fee 30000ugnot -gas-wanted 30000000; }
run() { tx "$1" "$2" run -gas-fee 30000ugnot -gas-wanted 30000000 "$3"; }
addpkg() { tx "addpkg-$(basename "$3")" "$1" addpkg -pkgdir "$2" -pkgpath "$3" -gas-fee 50000ugnot -gas-wanted 50000000; }
q() { gnokey query "$1" -data "$2" -remote "$RPC" 2>&1 | awk 'f{print;next} /^data: /{f=1; sub(/^data: /,""); print}'; }
