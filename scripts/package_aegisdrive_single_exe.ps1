#Requires -Version 5.1
<#
.SYNOPSIS
    Builds a single native Windows launcher executable for AegisDrive Cockpit.

.DESCRIPTION
    Embeds the existing AegisDriveVehicleSimulator-Windows-x64.zip package into
    a small native C++ launcher. On double-click, the launcher extracts the
    bundle under %LOCALAPPDATA% and starts the packaged one-click runtime.
#>
[CmdletBinding()]
param(
    [string]$BundleZip = "",
    [switch]$RebuildBundle
)

$ErrorActionPreference = "Stop"

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$launcherRoot = Join-Path $root "cockpit-runtime\qt-cockpit\native-launcher"
$outRoot = Join-Path $root "cockpit-runtime\dist"
$buildRoot = Join-Path $outRoot "build"
$generatedRoot = Join-Path $outRoot "generated"
$log = Join-Path $root ("logs\package_single_exe_{0}.log" -f (Get-AegisTimestamp))

Ensure-AegisDir $outRoot
Ensure-AegisDir $buildRoot
Ensure-AegisDir $generatedRoot
Ensure-AegisDir (Split-Path -Parent $log)

$cmakeCache = Join-Path $buildRoot "CMakeCache.txt"
if (Test-Path $cmakeCache) {
    $cacheText = Get-Content -Raw -Path $cmakeCache
    $expectedSource = ($launcherRoot.Replace("\", "/"))
    if ($cacheText -notmatch [regex]::Escape($expectedSource)) {
        Write-AegisLog $log "CMake cache points at an old launcher source directory; cleaning $buildRoot"
        Remove-Item -LiteralPath $buildRoot -Recurse -Force
        Ensure-AegisDir $buildRoot
    }
}

if ($RebuildBundle) {
    Write-AegisLog $log "Rebuilding runtime bundle first"
    & powershell -ExecutionPolicy Bypass -NoProfile -File (Join-Path $root "scripts\package_vehicle_simulator_windows.ps1")
    if ($LASTEXITCODE -ne 0) {
        throw "Runtime bundle packaging failed with exit code $LASTEXITCODE"
    }
}

if ([string]::IsNullOrWhiteSpace($BundleZip)) {
    $BundleZip = Join-Path $root "cockpit-runtime\dist\AegisDriveVehicleSimulator-Windows-x64.zip"
}

if (-not (Test-Path $BundleZip)) {
    throw "Bundle zip not found: $BundleZip. Run scripts\package_vehicle_simulator_windows.ps1 first, or pass -RebuildBundle."
}

$bundleItem = Get-Item -LiteralPath $BundleZip
Write-AegisLog $log "Embedding bundle: $($bundleItem.FullName) ($([math]::Round($bundleItem.Length / 1MB, 2)) MB)"

$escapedBundlePath = $bundleItem.FullName.Replace("\", "\\")
$resourcePath = Join-Path $generatedRoot "bundle.rc"
@"
#include <windows.h>
101 RCDATA "$escapedBundlePath"
"@ | Set-Content -Path $resourcePath -Encoding ASCII

Write-AegisLog $log "Generated resource file: $resourcePath"

$cmakeArgs = @(
    "-S", $launcherRoot,
    "-B", $buildRoot,
    "-G", "MinGW Makefiles",
    "-DAEGIS_BUNDLE_RC=$($resourcePath.Replace('\','/'))"
)
Write-AegisLog $log "Configuring native launcher"
& cmake @cmakeArgs
if ($LASTEXITCODE -ne 0) {
    throw "CMake configure failed with exit code $LASTEXITCODE"
}

Write-AegisLog $log "Building native launcher"
& cmake --build $buildRoot --config Release --target AegisDriveCockpit
if ($LASTEXITCODE -ne 0) {
    throw "Native launcher build failed with exit code $LASTEXITCODE"
}

$builtExe = Join-Path $buildRoot "AegisDriveCockpit.exe"
if (-not (Test-Path $builtExe)) {
    throw "Expected launcher exe was not produced: $builtExe"
}

$finalExe = Join-Path $outRoot "AegisDriveCockpit.exe"
Copy-Item -Path $builtExe -Destination $finalExe -Force
$finalItem = Get-Item -LiteralPath $finalExe

$manifest = [ordered]@{
    package = "AegisDriveCockpit"
    type = "single-exe-self-extracting-launcher"
    generated_at = (Get-Date).ToString("o")
    exe = $finalItem.FullName
    exe_size_mb = [math]::Round($finalItem.Length / 1MB, 2)
    embedded_bundle = $bundleItem.FullName
    embedded_bundle_size_mb = [math]::Round($bundleItem.Length / 1MB, 2)
    extraction_root = "%LOCALAPPDATA%\AegisDrive\single-exe\runtime"
}
$manifest | ConvertTo-Json -Depth 8 | Set-Content -Path (Join-Path $outRoot "manifest.json") -Encoding UTF8

Write-AegisLog $log "Single exe created: $finalExe"
Write-AegisLog $log "Size: $([math]::Round($finalItem.Length / 1MB, 2)) MB"

Write-Host ""
Write-Host "============================================================" -ForegroundColor Green
Write-Host " AegisDrive single exe package complete" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Green
Write-Host ("  EXE      : {0}" -f $finalExe)
Write-Host ("  Size     : {0} MB" -f [math]::Round($finalItem.Length / 1MB, 2))
Write-Host ("  Bundle   : {0}" -f $bundleItem.FullName)
Write-Host ("  Manifest : {0}" -f (Join-Path $outRoot "manifest.json"))
Write-Host "============================================================" -ForegroundColor Green
