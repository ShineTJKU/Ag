#!/usr/bin/env bash
set -euo pipefail
if [[ "${1:-}" == "--dry-run" ]]; then kubectl apply -k infra/k8s --dry-run=client; exit $?; fi
kubectl get namespace aegisdrive
kubectl -n aegisdrive get pods,svc,ingress
