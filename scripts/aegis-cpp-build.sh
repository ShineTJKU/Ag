#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE_DIR="$ROOT/cockpit-runtime/gateway-cpp"
BUILD_DIR="$SOURCE_DIR/build"
if [[ -f "$BUILD_DIR/CMakeCache.txt" ]] && grep -q "apps/gateway-cpp" "$BUILD_DIR/CMakeCache.txt"; then
  rm -rf "$BUILD_DIR"
fi
cmake -S "$SOURCE_DIR" -B "$BUILD_DIR"
cmake --build "$BUILD_DIR" --config Release
