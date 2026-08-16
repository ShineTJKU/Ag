# deploy-contracts.ps1 — EXPLICIT contract deployment phase for Runtime V1.
# This is the ONLY path that deploys/regenerates contracts. It is NEVER run
# automatically (no compose up / no service startup triggers it).
#
# Usage:
#   powershell -ExecutionPolicy Bypass -File deploy/runtime-v1/scripts/deploy-contracts.ps1
#
# Prereqs:
#   - V1 chain RPC up (besu-v1-rpc, host port 9555) producing blocks
#   - secrets generated (anchor_signer_private_key present)
#   - contracts/artifacts/contracts built (hardhat compile)
#
# Outputs (deploy/runtime-v1/generated):
#   - generated/configs/chain/contract_addresses.besu.json (from deploy_all_15)
#   - generated/chain/contract_addresses.besu.json            (mount target)
#   - generated/contracts/deployment-manifest.json            (mount target)
#
param(
  [string]$Rpc = 'http://127.0.0.1:9555',
  [string]$ChainId = '20261209'
)

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$outDir = Join-Path $root 'deploy\runtime-v1\generated'
$signer = (Get-Content (Join-Path $root 'deploy\runtime-v1\secrets\anchor_signer_private_key') -Raw).Trim()
if (-not $signer) { throw 'anchor_signer_private_key missing - run generate-secrets.ps1 first' }

Write-Host '== deploy-contracts: explicit contract phase (RUNTIME-CONFIG-01 s21) =='
Write-Host ('RPC: ' + $Rpc + '  chainId: ' + $ChainId)

Push-Location (Join-Path $root 'apps\cloud-workers-go')
try {
  $artifacts = Join-Path $root 'contracts\artifacts\contracts'
  go run -mod=vendor ./cmd/deploy_all_15 -besu $Rpc -chain-id $ChainId -signer-key $signer -artifacts-dir $artifacts -output-dir $outDir
  if ($LASTEXITCODE -ne 0) { throw ('deploy_all_15 failed (exit ' + $LASTEXITCODE + ')') }
} finally { Pop-Location }

$addrFile = Join-Path $outDir 'configs\chain\contract_addresses.besu.json'
if (-not (Test-Path $addrFile)) { throw ('deploy output missing: ' + $addrFile) }
New-Item -ItemType Directory -Force -Path (Join-Path $outDir 'chain') | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $outDir 'contracts') | Out-Null
Copy-Item $addrFile (Join-Path $outDir 'chain\contract_addresses.besu.json') -Force

# Generate the deployment manifest (chain identity = frozen 20261209/0xd39b74dc).
# Reads the V1 generated addresses + the repo artifact ABIs (cwd = repo root).
node (Join-Path $root 'tools\environment\regenerate_deployment_manifest_v1.js')
if ($LASTEXITCODE -ne 0) { throw 'manifest regeneration failed' }
$manifest = Join-Path $outDir 'contracts\deployment-manifest.json'
if (-not (Test-Path $manifest)) { throw ('manifest missing: ' + $manifest) }

$j = Get-Content (Join-Path $outDir 'chain\contract_addresses.besu.json') -Raw | ConvertFrom-Json
Write-Host ''
Write-Host 'deploy-contracts COMPLETE'
Write-Host ('contracts deployed: ' + $j.contracts.PSObject.Properties.Count + '/15')
Write-Host ('anchor registry:    ' + $j.contracts.GatewayEvidenceAnchorRegistry)
Write-Host ''
Write-Host 'Set V1_GATEWAY_EVIDENCE_ANCHOR_REGISTRY to the anchor registry address above'
Write-Host 'when starting cloud-api / anchor-worker / projection-worker.'