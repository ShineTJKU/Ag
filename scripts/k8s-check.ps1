param([switch]$DryRun)
if ($DryRun) { kubectl apply -k infra/k8s --dry-run=client; exit $LASTEXITCODE }
kubectl get namespace aegisdrive
kubectl -n aegisdrive get pods,svc,ingress
kubectl -n aegisdrive exec deploy/besu-rpc -- wget -qO- http://127.0.0.1:8545/liveness
