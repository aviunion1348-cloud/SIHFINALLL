#!/bin/sh
# SANJAYA — one-command runner (Linux + macOS, amd64 + arm64)
# Usage: ./run.sh            → serves site + live engine on http://localhost:8080
#        ./run.sh 9000       → use port 9000
set -e
cd "$(dirname "$0")"
PORT="${1:-8080}"
OS="$(uname -s)"; ARCH="$(uname -m)"
case "$OS-$ARCH" in
  Linux-x86_64|Linux-amd64)      BIN="backend/bin/sanjaya" ;;
  Darwin-arm64)                  BIN="backend/bin/sanjaya-macos-arm64" ;;
  Darwin-x86_64)                 BIN="backend/bin/sanjaya-macos-amd64" ;;
  *)
    echo "No prebuilt binary for $OS/$ARCH — building from source (needs Go 1.21+)..."
    (cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/sanjaya .)
    BIN="backend/bin/sanjaya" ;;
esac
[ -x "$BIN" ] || { echo "binary missing: $BIN"; exit 1; }
echo "SANJAYA v10.1 — live engine + site on http://localhost:$PORT"
echo "  engine identity + 142 nodes appear at /api/status"
echo "  stop with Ctrl-C"
exec "$BIN" -addr ":$PORT" -site site -seed data/seed.hex
