#requires -Version 5.1
<#
.SYNOPSIS
  AegisDrive doctor — read-only environment checks (AUD-14).
.DESCRIPTION
  Performs read-only health checks against the final delivery stack
  (docker-compose.aegisdrive-final.yml). Does NOT modify any files,
  containers, or volumes. Reports PASS/FAIL/WARN for each check.

  Checks:
    1. Gateway runtime volume existence (runtime/vehicles/)
    2. Besu nodekey existence (runtime/besu/nodekey.hex)
    3. Cloud profile fingerprint config (env file + deployment config + key vars)
    4. Redis connectivity (TCP + redis-cli PING)
    5. MySQL connectivity (TCP 127.0.0.1:3307)
    6. Besu RPC connectivity (JSON-RPC web3_clientVersion on 8545)
    7. Worker health (cloud-*-worker container state)
#>
param(
  [string]$EnvFile
)
$ErrorActionPreference = 'Continue'
$scriptDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot   = Split-Path -Parent (Split-Path -Parent $scriptDir)

if (-not $EnvFile) { $EnvFile = Join-Path $repoRoot 'configs\env\platform.local.env' }

$script:results = @()
function Add-Result($Name, $Status, $Detail) {
  $color = switch ($Status) { 'PASS' { 'Green' } 'FAIL' { 'Red' } 'WARN' { 'Yellow' } }
  Write-Host ("[{0,-5}] {1}" -f $Status, $Name) -ForegroundColor $color
  Write-Host ("        {0}" -f $Detail) -ForegroundColor Gray
  $script:results += [pscustomobject]@{ Name = $Name; Status = $Status; Detail = $Detail }
}

function Test-Tcp($HostName, $Port, $TimeoutMs = 2000) {
  try {
    $client = New-Object System.Net.Sockets.TcpClient
    $iar = $client.BeginConnect($HostName, $Port, $null, $null)
    $ok = $iar.AsyncWaitHandle.WaitOne($TimeoutMs, $false)
    if ($ok) { $client.EndConnect($iar); $client.Close(); return $true }
    $client.Close(); return $false
  } catch { return $false }
}

Write-Host "=== AegisDrive doctor (AUD-14) ===" -ForegroundColor Cyan
Write-Host "Repo root: $repoRoot"
Write-Host ""

# --- Check 1: Gateway runtime volume (runtime/vehicles/) ---
$vehiclesDir     = Join-Path $repoRoot 'runtime\vehicles'
$gatewayRuntime  = Join-Path $repoRoot 'runtime\gateway-cpp'
if ((Test-Path $vehiclesDir) -and ((Get-ChildItem $vehiclesDir -Directory -ErrorAction SilentlyContinue).Count -gt 0)) {
  $count = (Get-ChildItem $vehiclesDir -Directory).Count
  Add-Result '1. Gateway runtime volume (runtime/vehicles)' 'PASS' "found $count vehicle profile dir(s) under runtime\vehicles"
} elseif (Test-Path $gatewayRuntime) {
  Add-Result '1. Gateway runtime volume (runtime/vehicles)' 'WARN' "runtime\vehicles empty/missing but runtime\gateway-cpp exists — gateway may not have enrolled yet"
} else {
  Add-Result '1. Gateway runtime volume (runtime/vehicles)' 'FAIL' "runtime\vehicles and runtime\gateway-cpp missing — gateway runtime volume not initialized"
}

# --- Check 2: Besu nodekey existence ---
$nodekey = Join-Path $repoRoot 'runtime\besu\nodekey.hex'
if (Test-Path $nodekey) {
  $len = (Get-Item $nodekey).Length
  if ($len -gt 0) {
    Add-Result '2. Besu nodekey' 'PASS' "runtime\besu\nodekey.hex present ($len bytes)"
  } else {
    Add-Result '2. Besu nodekey' 'FAIL' "runtime\besu\nodekey.hex exists but is empty — Besu will fail to start"
  }
} else {
  Add-Result '2. Besu nodekey' 'FAIL' "runtime\besu\nodekey.hex missing — Besu will fail to start (mount /config/nodekey.hex)"
}

# --- Check 3: Cloud profile fingerprint config ---
$envExists     = Test-Path $EnvFile
$deployCfg     = Join-Path $repoRoot 'configs\deployment\local.json'
$deployExists  = Test-Path $deployCfg
$keyVars = @()
if ($envExists) {
  $envContent = Get-Content $EnvFile -Raw
  if ($envContent -match 'CHAIN_RPC_URL') { $keyVars += 'CHAIN_RPC_URL' }
  if ($envContent -match 'AEGIS_GATEWAY_ENROLLMENT_TOKEN') { $keyVars += 'AEGIS_GATEWAY_ENROLLMENT_TOKEN' }
  if ($envContent -match 'ANCHOR_PROVIDER') { $keyVars += 'ANCHOR_PROVIDER' }
}
if ($envExists -and $deployExists -and $keyVars.Count -ge 1) {
  Add-Result '3. Cloud profile fingerprint config' 'PASS' "env file + deployment/local.json present; key vars: $($keyVars -join ', ')"
} elseif ($envExists -and $keyVars.Count -ge 1) {
  Add-Result '3. Cloud profile fingerprint config' 'WARN' "env file present ($($keyVars -join ', ')) but configs\deployment\local.json missing"
} else {
  Add-Result '3. Cloud profile fingerprint config' 'FAIL' "env file missing or lacks fingerprint/chain vars: $EnvFile"
}

# --- Check 4: Redis connectivity ---
if (Test-Tcp '127.0.0.1' 6379) {
  $pong = $null
  try { $pong = & docker exec aegisdrive-redis redis-cli ping 2>$null } catch { }
  if ($pong -match 'PONG') {
    Add-Result '4. Redis connectivity' 'PASS' '127.0.0.1:6379 reachable, PING -> PONG'
  } else {
    Add-Result '4. Redis connectivity' 'PASS' '127.0.0.1:6379 TCP reachable (PONG not verified via exec)'
  }
} else {
  Add-Result '4. Redis connectivity' 'FAIL' '127.0.0.1:6379 not reachable — redis container not running?'
}

# --- Check 5: MySQL connectivity ---
if (Test-Tcp '127.0.0.1' 3307) {
  Add-Result '5. MySQL connectivity' 'PASS' '127.0.0.1:3307 reachable'
} else {
  Add-Result '5. MySQL connectivity' 'FAIL' '127.0.0.1:3307 not reachable — mysql container not running?'
}

# --- Check 6: Besu RPC connectivity ---
$besuOk = $false
$besuVer = $null
try {
  $resp = Invoke-RestMethod -Uri 'http://127.0.0.1:8545' -Method Post -ContentType 'application/json' `
    -Body '{"jsonrpc":"2.0","method":"web3_clientVersion","params":[],"id":1}' -TimeoutSec 3
  if ($resp.result) { $besuOk = $true; $besuVer = $resp.result }
} catch { }
if ($besuOk) {
  Add-Result '6. Besu RPC connectivity' 'PASS' "8545 reachable: $besuVer"
} else {
  Add-Result '6. Besu RPC connectivity' 'FAIL' '127.0.0.1:8545 JSON-RPC not reachable — besu container not running?'
}

# --- Check 7: Worker health ---
$workers = @(
  'aegisdrive-cloud-ota-worker', 'aegisdrive-cloud-evidence-worker', 'aegisdrive-cloud-anchor-worker',
  'aegisdrive-cloud-evidence-ingest-worker', 'aegisdrive-cloud-v2x-worker',
  'aegisdrive-cloud-digital-key-worker', 'aegisdrive-cloud-telemetry-worker', 'aegisdrive-cloud-command-worker'
)
$running = @(); $notRunning = @()
foreach ($w in $workers) {
  $state = & docker inspect -f '{{.State.Status}}' $w 2>$null
  if ($state -eq 'running') { $running += $w } else { $notRunning += $w }
}
if ($notRunning.Count -eq 0 -and $running.Count -eq $workers.Count) {
  Add-Result '7. Worker health' 'PASS' "all $($running.Count) worker container(s) running"
} elseif ($running.Count -gt 0) {
  Add-Result '7. Worker health' 'WARN' "$($running.Count)/$($workers.Count) running; not running: $($notRunning -join ', ')"
} else {
  Add-Result '7. Worker health' 'FAIL' 'no worker containers running — stack not started?'
}

# --- Summary ---
Write-Host ""
Write-Host "=== Doctor summary ===" -ForegroundColor Cyan
$pass = ($script:results | Where-Object Status -eq 'PASS').Count
$warn = ($script:results | Where-Object Status -eq 'WARN').Count
$fail = ($script:results | Where-Object Status -eq 'FAIL').Count
$summaryColor = if ($fail -gt 0) { 'Red' } elseif ($warn -gt 0) { 'Yellow' } else { 'Green' }
Write-Host "PASS=$pass  WARN=$warn  FAIL=$fail  (total=$($script:results.Count))" -ForegroundColor $summaryColor
if ($fail -gt 0) { exit 1 }
