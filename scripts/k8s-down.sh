#!/usr/bin/env bash
set -euo pipefail
kubectl delete -k infra/k8s --ignore-not-found
