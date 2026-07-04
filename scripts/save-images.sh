#!/usr/bin/env bash
set -euo pipefail
VERSION=${AEGISDRIVE_VERSION:-0.1.0}
mkdir -p dist
docker save aegisdrive/cloud-api-go:$VERSION aegisdrive/gateway-cpp:$VERSION aegisdrive/signal-hub:$VERSION aegisdrive/vehicle-digital-twin:$VERSION aegisdrive/console-web:$VERSION -o dist/aegisdrive-images-$VERSION.tar
