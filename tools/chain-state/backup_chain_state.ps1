#!/usr/bin/env pwsh
<#
.SYNOPSIS
  backup_chain_state.ps1 - snapshot the 4-validator Besu QBFT chain state from
  the canonical named volumes (besu-validator-1..4-data, besu-rpc-data) into a
  timestamped host directory. Volumes must be stopped to produce a consistent
  snapshot (best-effort: uses docker run --volumes-from pause to quiesce).

  Authority assets (genesis/keys/manifest) are NOT backed up here -- they are
  committed in the repo and are the source of truth for chain identity. This
  script only preserves the on-chain DATA (accounts, contract state, blocks)
  so a restored chain is byte-identical without re-running deployments.

.EXAMPLE
  ./tools/chain-state/backup_chain_state.ps1
  ./tools/chain-state/backup_chain_state.ps1 -BackupDir runtime/chain-state/backup
#>
param(
  [string]$BackupDir = "runtime/chain-state/backup"
)
$ErrorActionPreference = "Stop"
$composeFile = "deploy/besu/docker-compose.yml"
if (-not (Test-Path $composeFile)) { throw "compose file not found: $composeFile" }

$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$target = Join-Path $BackupDir $stamp
New-Item -ItemType Directory -Force -Path $target | Out-Null

$volumes = @(
  "besu-validator-1-data",
  "besu-validator-2-data",
  "besu-validator-3-data",
  "besu-validator-4-data",
  "besu-rpc-data"
)

# Quiesce container-runtime writers best-effort via compose pause if the
# deploy stack is running; production p07 stack uses different container names
# so this is a no-op unless the deploy compose stack itself is up.
$running = docker compose -f $composeFile ps --format json 2>$null | ConvertFrom-Json -ErrorAction SilentlyContinue
if ($running) {
  Write-Host "Pausing deploy compose services for consistent snapshot..."
  docker compose -f $composeFile pause 2>&1 | Out-Host
}

foreach ($v in $volumes) {
  $exists = docker volume inspect $v 2>$null
  if (-not $exists) { Write-Host "volume '$v' not present; skipping"; continue }
  $tgz = Join-Path $target "$v.tar.gz"
  Write-Host "backing up volume '$v' -> $tgz"
  docker run --rm -v "${v}":/from:ro -v "${target}":/to alpine:3.20 tar czf "/to/${v}.tar.gz" -C /from . 2>&1 |
    Out-Host
}

# Always capture the authority identity (genesis hash + manifest digest) for
# the restore-time identity check.
$identity = Join-Path $target "chain-identity.json"
$manifest = "deploy/contracts/deployment-manifest.json"
$genesisHash = (Invoke-RestMethod -Uri "http://127.0.0.1:8555" -Method Post -ContentType "application/json" -Body '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["0x0",false],"id":1}' -TimeoutSec 10).result.hash
@{
  genesis_hash_from_chain = $genesisHash
  manifest_chain_id       = (Get-Content $manifest -Raw | ConvertFrom-Json).chain_id
  manifest_genesis_hash   = (Get-Content $manifest -Raw | ConvertFrom-Json).genesis_hash
  BackupDir               = $target
} | ConvertTo-Json -Depth 4 | Set-Content -Path $identity
Write-Host "chain-state backup complete -> $target"

