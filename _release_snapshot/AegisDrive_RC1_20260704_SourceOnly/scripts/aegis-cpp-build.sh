#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD_DIR="$ROOT/apps/gateway-cpp/build"
cmake -S "$ROOT/apps/gateway-cpp" -B "$BUILD_DIR"
cmake --build "$BUILD_DIR" --config Release
