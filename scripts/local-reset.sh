#!/usr/bin/env bash
# Restart the local lane from a clean chain and redeploy the originals.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
pkill -f 'gnodev local -node-rpc-listener 127.0.0.1:36657' 2>/dev/null || true
sleep 2
LOGDIR=${TMPDIR:-/tmp}/wgt-gnodev; mkdir -p "$LOGDIR"
nohup "$ROOT/scripts/gnodev-local.sh" > "$LOGDIR/gnodev.log" 2>&1 &
for _ in $(seq 1 60); do
  curl -s -o /dev/null http://127.0.0.1:36657/status && break; sleep 1
done
sleep 2
"$ROOT/scripts/deploy.sh" --lane local
