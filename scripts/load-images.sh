#!/usr/bin/env bash
set -euo pipefail
VERSION=${AEGISDRIVE_VERSION:-0.1.0}
docker load -i dist/aegisdrive-images-$VERSION.tar
