# AegisDrive Qt Cockpit Launcher
# Auto-locates exe, checks dependencies, sets environment, starts Qt Cockpit

param(
    [int]$GatewayPort = 18200,
    [int]$SimulatorPort = 18400,
    [string]$GatewayBaseUrl = "",
    [string]$SimulatorBaseUrl = ""
)

$ErrorActionPreference = "Continue"

if ([string]::IsNullOrWhiteSpace($GatewayBaseUrl)) {
    $GatewayBaseUrl = "http://127.0.0.1:$GatewayPort"
}
if ([string]::IsNullOrWhiteSpace($SimulatorBaseUrl)) {
    $SimulatorBaseUrl = "http://127.0.0.1:$SimulatorPort"
}

Write-Host "=== AegisDrive Qt Cockpit Launcher ===" -ForegroundColor Cyan

# ---- 1. Locate exe ----
$projectRoot = Split-Path -Parent $PSScriptRoot
$exeCandidates = @(
    "$projectRoot\cockpit-runtime\qt-cockpit\build\aegisdrive_qt_cockpit.exe",
    "$projectRoot\cockpit-runtime\qt-cockpit\build\Debug\aegisdrive_qt_cockpit.exe",
    "$projectRoot\cockpit-runtime\qt-cockpit\build\Release\aegisdrive_qt_cockpit.exe"
)
$exePath = $null
foreach ($c in $exeCandidates) {
    if (Test-Path $c) { $exePath = $c; break }
}
if (-not $exePath) {
    $found = Get-ChildItem -Path "$projectRoot\cockpit-runtime\qt-cockpit\build" -Filter "aegisdrive_qt_cockpit.exe" -Recurse
    if ($found) { $exePath = $found[0].FullName }
}
if (-not $exePath) {
    Write-Host "ERROR: aegisdrive_qt_cockpit.exe not found!" -ForegroundColor Red
    exit 1
}
Write-Host "[EXE] $exePath" -ForegroundColor Green

# ---- 2. Check Gateway ----
try {
    $gw = Invoke-WebRequest -Uri "$GatewayBaseUrl/gateway/health" -TimeoutSec 3 -UseBasicParsing -ErrorAction Stop
    Write-Host "[GATEWAY:$GatewayPort] ONLINE" -ForegroundColor Green
} catch {
    Write-Host "[GATEWAY:$GatewayPort] OFFLINE - Please start cockpit Gateway first!" -ForegroundColor Yellow
}

# ---- 3. Check Simulator ----
try {
    $sim = Invoke-WebRequest -Uri "$SimulatorBaseUrl/simulator/health" -TimeoutSec 3 -UseBasicParsing -ErrorAction Stop
    Write-Host "[SIMULATOR:$SimulatorPort] ONLINE" -ForegroundColor Green
} catch {
    Write-Host "[SIMULATOR:$SimulatorPort] OFFLINE - Please start cockpit Simulator first!" -ForegroundColor Yellow
}

# ---- 4. Set environment ----
# Qt runtime DLLs
$qtBinDir = "D:\Qt\6.11.1\mingw_64\bin"
$mingwBinDir = "D:\Qt\Tools\mingw1310_64\bin"

if (Test-Path $qtBinDir) {
    $env:Path = "$qtBinDir;$mingwBinDir;$env:Path"
    Write-Host "[PATH] Qt binary directories added" -ForegroundColor Green
}

$env:AEGIS_SIMULATOR_URL = if ($env:AEGIS_SIMULATOR_URL) { $env:AEGIS_SIMULATOR_URL } else { $SimulatorBaseUrl }
$env:AEGIS_GATEWAY_URL = if ($env:AEGIS_GATEWAY_URL) { $env:AEGIS_GATEWAY_URL } else { $GatewayBaseUrl }
Write-Host "[ENV] AEGIS_GATEWAY_URL=$($env:AEGIS_GATEWAY_URL)" -ForegroundColor Green
Write-Host "[ENV] AEGIS_SIMULATOR_URL=$($env:AEGIS_SIMULATOR_URL)" -ForegroundColor Green

# ---- 5. Launch Qt Cockpit ----
Write-Host "[LAUNCH] Starting Qt Cockpit..." -ForegroundColor Cyan
Start-Process -FilePath $exePath -WorkingDirectory (Split-Path -Parent $exePath)

Write-Host "Qt Cockpit launched. Window should appear shortly." -ForegroundColor Green
