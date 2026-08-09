#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
EXE="$ROOT/cockpit-runtime/gateway-cpp/build/Release/aegisdrive_gateway.exe"
if [[ ! -f "$EXE" ]]; then
  "$ROOT/scripts/aegis-cpp-build.sh"
fi
"$EXE" &
PID=$!
sleep 2
curl -fsS "http://127.0.0.1:8200/health"
kill "$PID" || true
