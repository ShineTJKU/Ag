#!/usr/bin/env pwsh
<#
.SYNOPSIS
  restore_chain_state.ps1 - restore the 4-validator Besu QBFT chain state from
  a timestamped backup directory (created by backup_chain_state.ps1) into the
  canonical named volumes.

  The backup directory holds one <volume>.tar.gz per data volume plus a
  chain-identity.json capturing the pre-backup genesis hash and manifest
  identity. After restore, the chain identity is re-checked against the
  manifest (genesis_hash + chain_id) and the deploy compose is started.

.EXAMPLE
  ./tools/chain-state/restore_chain_state.ps1 -RestoreFrom runtime/chain-state/backup/20260809-123456
#>
param(
  [Parameter(Mandatory=$true)][string]$RestoreFrom
)
$ErrorActionPreference = "Stop"
if (-not (Test-Path $RestoreFrom)) { throw "backup dir not found: $RestoreFrom" }
$composeFile = "deploy/besu/docker-compose.yml"

# Stop any running compose stack first.
if ($(docker compose -f $composeFile ps --format json 2>$null)) {
  Write-Host "Stopping deploy compose stack..."
  docker compose -f $composeFile down 2>&1 | Out-Host
}

$volumes = @(
  "besu-validator-1-data",
  "besu-validator-2-data",
  "besu-validator-3-data",
  "besu-validator-4-data",
  "besu-rpc-data"
)

foreach ($v in $volumes) {
  $tgz = Join-Path $RestoreFrom "$v.tar.gz"
  if (-not (Test-Path $tgz)) { Write-Host "'$tgz' not present; skipping volume '$v'"; continue }
  $schema = ($v -split '\-')[0]
  docker volume create $v 2>$null | Out-Null
  Write-Host "restoring volume '$v' <- $tgz"
  docker run --rm -v "$v":/to -v "${RestoreFrom}":/from:ro alpine:3.20 sh -c "rm -rf /to/* && tar xzf /from/$v.tar.gz -C /to" 2>&1 | Out-Host
}

# Identity re-check: chain come back with the manifest's genesis_hash + chain_id.
Write-Host "Starting chain to verify restored identity..."
docker compose -f $composeFile up -d 2>&1 | Out-Host
Start-Sleep -Seconds 8
$rpc = "http://127.0.0.1:8555"
$block0 = (Invoke-RestMethod -Uri $rpc -Method Post -ContentType "application/json" -Body '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["0x0",false],"id":1}' -TimeoutSec 15).result
$chainId = (Invoke-RestMethod -Uri $rpc -Method Post -ContentType "application/json" -Body '{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1}' -TimeoutSec 15).result
$manifest = Get-Content "deploy/contracts/deployment-manifest.json" -Raw | ConvertFrom-Json
$genHashOk  = ($block0.hash -ieq $manifest.genesis_hash)
$chainIdOk  = ([Convert]::ToInt64($chainId, 16) -eq $manifest.chain_id)
if (-not ($genHashOk -and $chainIdOk)) {
  Write-Host "FAIL-CLOSED: restored chain identity does NOT match manifest."
  Write-Host ("  genesis_hash expected={0} actual={1}" -f $manifest.genesis_hash, $block0.hash)
  Write-Host ("  chain_id expected={0} actual={1} ({2})" -f $manifest.chain_id, $chainId, [Convert]::ToInt64($chainId, 16))
  exit 1
}
Write-Host "RESTORE OK: genesis_hash and chain_id match manifest (chain_id=$($manifest.chain_id))."
