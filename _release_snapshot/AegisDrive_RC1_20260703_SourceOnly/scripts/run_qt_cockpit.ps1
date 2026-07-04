# AegisDrive Qt Cockpit Launcher
# Auto-locates exe, checks dependencies, sets environment, starts Qt Cockpit

$ErrorActionPreference = "Continue"

Write-Host "=== AegisDrive Qt Cockpit Launcher ===" -ForegroundColor Cyan

# ---- 1. Locate exe ----
$projectRoot = Split-Path -Parent $PSScriptRoot
$exeCandidates = @(
    "$projectRoot\apps\qt-cockpit\build\aegisdrive_qt_cockpit.exe",
    "$projectRoot\apps\qt-cockpit\build\Debug\aegisdrive_qt_cockpit.exe",
    "$projectRoot\apps\qt-cockpit\build\Release\aegisdrive_qt_cockpit.exe"
)
$exePath = $null
foreach ($c in $exeCandidates) {
    if (Test-Path $c) { $exePath = $c; break }
}
if (-not $exePath) {
    $found = Get-ChildItem -Path "$projectRoot\apps\qt-cockpit\build" -Filter "aegisdrive_qt_cockpit.exe" -Recurse
    if ($found) { $exePath = $found[0].FullName }
}
if (-not $exePath) {
    Write-Host "ERROR: aegisdrive_qt_cockpit.exe not found!" -ForegroundColor Red
    exit 1
}
Write-Host "[EXE] $exePath" -ForegroundColor Green

# ---- 2. Check Gateway 8200 ----
try {
    $gw = Invoke-WebRequest -Uri "http://127.0.0.1:8200/gateway/health" -TimeoutSec 3 -UseBasicParsing -ErrorAction Stop
    Write-Host "[GATEWAY:8200] ONLINE" -ForegroundColor Green
} catch {
    Write-Host "[GATEWAY:8200] OFFLINE — Please start Gateway first!" -ForegroundColor Yellow
}

# ---- 3. Check Simulator 8400 ----
try {
    $sim = Invoke-WebRequest -Uri "http://127.0.0.1:8400/simulator/health" -TimeoutSec 3 -UseBasicParsing -ErrorAction Stop
    Write-Host "[SIMULATOR:8400] ONLINE" -ForegroundColor Green
} catch {
    Write-Host "[SIMULATOR:8400] OFFLINE — Please start Simulator first!" -ForegroundColor Yellow
}

# ---- 4. Set environment ----
# Qt runtime DLLs
$qtBinDir = "D:\Qt\6.11.1\mingw_64\bin"
$mingwBinDir = "D:\Qt\Tools\mingw1310_64\bin"

if (Test-Path $qtBinDir) {
    $env:Path = "$qtBinDir;$mingwBinDir;$env:Path"
    Write-Host "[PATH] Qt binary directories added" -ForegroundColor Green
}

$env:AEGIS_SIMULATOR_URL = if ($env:AEGIS_SIMULATOR_URL) { $env:AEGIS_SIMULATOR_URL } else { "http://127.0.0.1:8400" }
$env:AEGIS_GATEWAY_URL = if ($env:AEGIS_GATEWAY_URL) { $env:AEGIS_GATEWAY_URL } else { "http://127.0.0.1:8200" }

# ---- 5. Launch Qt Cockpit ----
Write-Host "[LAUNCH] Starting Qt Cockpit..." -ForegroundColor Cyan
Start-Process -FilePath $exePath -WorkingDirectory (Split-Path -Parent $exePath)

Write-Host "Qt Cockpit launched. Window should appear shortly." -ForegroundColor Green
