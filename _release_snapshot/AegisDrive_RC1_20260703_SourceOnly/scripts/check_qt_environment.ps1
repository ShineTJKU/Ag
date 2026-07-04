# AegisDrive Qt Environment Checker
# Auto-detects Qt SDK, CMake, Ninja, MinGW from D:\Qt and C:\Qt

$ErrorActionPreference = "Stop"

Write-Host "=== AegisDrive Qt Environment Checker ===" -ForegroundColor Cyan

# Search paths
$searchRoots = @("D:\Qt", "C:\Qt")
$found = @{
    qmake    = $null
    qtpaths  = $null
    cmake    = $null
    ninja    = $null
    gpp      = $null
    qt6Config = $null
}

# 1. Search qmake.exe
foreach ($root in $searchRoots) {
    if (-not (Test-Path $root)) { continue }
    $candidates = Get-ChildItem -Path $root -Recurse -ErrorAction SilentlyContinue -Filter "qmake.exe" |
                  Where-Object { $_.FullName -notmatch "android|wasm|msvc" } |
                  Select-Object -First 1
    if ($candidates) { $found.qmake = $candidates.FullName; break }
}

# 2. Search qtpaths.exe
foreach ($root in $searchRoots) {
    if (-not (Test-Path $root)) { continue }
    $candidates = Get-ChildItem -Path $root -Recurse -ErrorAction SilentlyContinue -Filter "qtpaths.exe" |
                  Select-Object -First 1
    if ($candidates) { $found.qtpaths = $candidates.FullName; break }
}

# 3. Search cmake.exe (system PATH first, then Qt Tools)
$sysCmake = Get-Command cmake -ErrorAction SilentlyContinue
if ($sysCmake) {
    $found.cmake = $sysCmake.Source
} else {
    foreach ($root in $searchRoots) {
        if (-not (Test-Path $root)) { continue }
        $candidates = Get-ChildItem -Path (Join-Path $root "Tools") -Recurse -ErrorAction SilentlyContinue -Filter "cmake.exe" |
                      Select-Object -First 1
        if ($candidates) { $found.cmake = $candidates.FullName; break }
    }
}

# 4. Search ninja.exe
foreach ($root in $searchRoots) {
    if (-not (Test-Path $root)) { continue }
    $candidates = Get-ChildItem -Path (Join-Path $root "Tools") -Recurse -ErrorAction SilentlyContinue -Filter "ninja.exe" |
                  Select-Object -First 1
    if ($candidates) { $found.ninja = $candidates.FullName; break }
}

# 5. Search g++.exe (MinGW)
foreach ($root in $searchRoots) {
    if (-not (Test-Path $root)) { continue }
    $candidates = Get-ChildItem -Path (Join-Path $root "Tools") -Recurse -ErrorAction SilentlyContinue -Filter "g++.exe" |
                  Where-Object { $_.FullName -notmatch "android|wasm" } |
                  Select-Object -First 1
    if ($candidates) { $found.gpp = $candidates.FullName; break }
}

# 6. Search Qt6Config.cmake
foreach ($root in $searchRoots) {
    if (-not (Test-Path $root)) { continue }
    $candidates = Get-ChildItem -Path $root -Recurse -ErrorAction SilentlyContinue -Filter "Qt6Config.cmake" |
                  Select-Object -First 1
    if ($candidates) { $found.qt6Config = $candidates.FullName; break }
}

# --- Report ---
Write-Host ""
Write-Host "Results:" -ForegroundColor Green
function Show-FoundValue {
    param([object]$Value)
    if ($null -eq $Value -or [string]::IsNullOrWhiteSpace([string]$Value)) {
        return "NOT FOUND"
    }
    return [string]$Value
}
Write-Host ("  qmake        : {0}" -f (Show-FoundValue $found.qmake))
Write-Host ("  qtpaths      : {0}" -f (Show-FoundValue $found.qtpaths))
Write-Host ("  cmake        : {0}" -f (Show-FoundValue $found.cmake))
Write-Host ("  ninja        : {0}" -f (Show-FoundValue $found.ninja))
Write-Host ("  g++          : {0}" -f (Show-FoundValue $found.gpp))
Write-Host ("  Qt6Config    : {0}" -f (Show-FoundValue $found.qt6Config))

# Derive Qt prefix from qmake path (e.g. D:\Qt\6.11.1\mingw_64)
$qtPrefix = ""
if ($found.qmake) {
    $qtPrefix = Split-Path -Parent (Split-Path -Parent $found.qmake)
    Write-Host ("  Qt Prefix    : {0}" -f $qtPrefix)
}

# --- Version checks ---
Write-Host ""
Write-Host "Versions:" -ForegroundColor Green
if ($found.qmake) {
    $ver = & $found.qmake --version 2>&1 | Select-Object -Last 1
    Write-Host "  $ver"
}
if ($found.cmake) {
    $ver = & $found.cmake --version 2>&1 | Select-Object -First 1
    Write-Host "  $ver"
}
if ($found.ninja) {
    $ver = & $found.ninja --version 2>&1
    Write-Host "  ninja $ver"
}
if ($found.gpp) {
    $ver = & $found.gpp --version 2>&1 | Select-Object -First 1
    Write-Host "  $ver"
}

# --- Build PATH ---
$buildPath = @()
if ($found.qmake)    { $buildPath += Split-Path -Parent $found.qmake }
if ($found.cmake)    { $buildPath += Split-Path -Parent $found.cmake }
if ($found.ninja)    { $buildPath += Split-Path -Parent $found.ninja }
if ($found.gpp)      { $buildPath += Split-Path -Parent $found.gpp }
$buildPathStr = ($buildPath | Sort-Object -Unique) -join ";"

Write-Host ""
Write-Host "Build PATH:" -ForegroundColor Green
Write-Host "  $buildPathStr"

# --- Output for sourcing ---
Write-Host ""
$missing = @()
if (-not $found.qmake)    { $missing += "qmake" }
if (-not $found.cmake)    { $missing += "cmake" }
if (-not $found.ninja)    { $missing += "ninja" }
if (-not $found.gpp)      { $missing += "g++" }
if (-not $found.qt6Config) { $missing += "Qt6Config.cmake" }

if ($missing.Count -gt 0) {
    Write-Host "MISSING: $($missing -join ', ')" -ForegroundColor Red
    exit 1
}

Write-Host "ALL TOOLS FOUND" -ForegroundColor Green
Write-Host "Set environment with:" -ForegroundColor Cyan
Write-Host "  `$env:Path = `"$buildPathStr;`$env:Path`""
Write-Host "  `$env:Qt6_DIR = `"$(Split-Path -Parent $found.qt6Config)`""
exit 0
