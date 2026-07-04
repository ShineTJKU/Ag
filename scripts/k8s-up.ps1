param([switch]$DryRun)
$mode = if ($DryRun) { '--dry-run=server' } else { '' }
kubectl apply -k infra/k8s $mode
