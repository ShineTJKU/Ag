#!/usr/bin/env bash
set -euo pipefail
VERSION=${AEGISDRIVE_VERSION:-0.1.0}
docker build -t aegisdrive/cloud-api-go:$VERSION -f apps/cloud-api-go/Dockerfile apps/cloud-api-go
docker build -t aegisdrive/gateway-cpp:$VERSION -f cockpit-runtime/gateway-cpp/Dockerfile cockpit-runtime/gateway-cpp
docker build -t aegisdrive/signal-hub:$VERSION -f apps/signal-hub/Dockerfile apps/signal-hub
docker build -t aegisdrive/vehicle-digital-twin:$VERSION -f apps/vehicle-digital-twin/Dockerfile apps/vehicle-digital-twin
docker build -t aegisdrive/console-web:$VERSION -f infra/docker/Dockerfile.console-web .
