#Requires -Version 5.1
<#
.SYNOPSIS
    Canonical Qt cockpit runtime entrypoint.

.DESCRIPTION
    Keeps cockpit startup and packaging commands in one place. Older scripts are
    still kept for compatibility, but day-to-day cockpit work should start here.

.EXAMPLE
    scripts\cockpit.ps1 start

.EXAMPLE
    scripts\cockpit.ps1 dev

.EXAMPLE
    scripts\cockpit.ps1 package-exe -RebuildBundle
#>
[CmdletBinding()]
param(
    [Parameter(Position = 0)]
    [ValidateSet("start", "dev", "status", "package-zip", "package-exe", "clean-cache")]
    [string]$Command = "start",

    [switch]$RebuildBundle,

    [string]$BundleZip = "",

    [int]$CockpitGatewayPort = 18200,

    [int]$CockpitSimulatorPort = 18400
)

$ErrorActionPreference = "Stop"

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot

function Write-CockpitStep {
    param([string]$Message)
    Write-Host "[cockpit] $Message" -ForegroundColor Cyan
}

function Invoke-ChildScript {
    param(
        [string]$Path,
        [string[]]$Arguments = @()
    )
    if (-not (Test-Path $Path)) {
        throw "Script not found: $Path"
    }
    & powershell -ExecutionPolicy Bypass -NoProfile -File $Path @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Command failed with exit code $LASTEXITCODE`: $Path"
    }
}

function Show-CockpitStatus {
    $qtExe = Get-ChildItem -Path (Join-Path $root "cockpit-runtime\qt-cockpit\build") -Filter "aegisdrive_qt_cockpit.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    $zip = Join-Path $root "cockpit-runtime\dist\AegisDriveVehicleSimulator-Windows-x64.zip"
    $singleExe = Join-Path $root "cockpit-runtime\dist\AegisDriveCockpit.exe"
    $cacheRoot = Join-Path $env:LOCALAPPDATA "AegisDrive\single-exe"
    $gatewayUrl = "http://127.0.0.1:$CockpitGatewayPort"
    $simulatorUrl = "http://127.0.0.1:$CockpitSimulatorPort"

    Write-Host ""
    Write-Host "AegisDrive Qt Cockpit status" -ForegroundColor Green
    Write-Host "----------------------------------------"
    Write-Host ("Qt exe      : {0}" -f $(if ($qtExe) { $qtExe.FullName } else { "(not built)" }))
    Write-Host ("Runtime zip : {0}" -f $(if (Test-Path $zip) { $zip } else { "(missing)" }))
    Write-Host ("Single exe  : {0}" -f $(if (Test-Path $singleExe) { $singleExe } else { "(missing)" }))
    Write-Host ("Cache root  : {0}" -f $(if (Test-Path $cacheRoot) { $cacheRoot } else { "(not extracted)" }))
    Write-Host ""

    foreach ($check in @(
        @{ Name = "Gateway"; Url = "$gatewayUrl/gateway/health" },
        @{ Name = "Simulator"; Url = "$simulatorUrl/simulator/health" }
    )) {
        try {
            $resp = Invoke-WebRequest -Uri $check.Url -UseBasicParsing -TimeoutSec 2 -ErrorAction Stop
            Write-Host ("{0,-10}: ONLINE ({1})" -f $check.Name, $resp.StatusCode) -ForegroundColor Green
        } catch {
            Write-Host ("{0,-10}: offline" -f $check.Name) -ForegroundColor Yellow
        }
    }

    $qtProc = Get-Process -Name "aegisdrive_qt_cockpit" -ErrorAction SilentlyContinue | Select-Object -First 1
    Write-Host ("Qt process : {0}" -f $(if ($qtProc) { "running PID $($qtProc.Id)" } else { "not running" }))
}

switch ($Command) {
    "start" {
        $singleExe = Join-Path $root "cockpit-runtime\dist\AegisDriveCockpit.exe"
        if (-not (Test-Path $singleExe)) {
            Write-CockpitStep "Single exe is missing; building it first."
            Invoke-ChildScript -Path (Join-Path $root "scripts\package_aegisdrive_single_exe.ps1")
        }
        Write-CockpitStep "Starting single-exe cockpit: $singleExe"
        Start-Process -FilePath $singleExe -WorkingDirectory (Split-Path -Parent $singleExe)
    }
    "dev" {
        Write-CockpitStep "Starting source-tree Qt cockpit for development. Gateway and simulator should already be running."
        Invoke-ChildScript -Path (Join-Path $root "scripts\run_qt_cockpit.ps1") -Arguments @(
            "-GatewayPort", "$CockpitGatewayPort",
            "-SimulatorPort", "$CockpitSimulatorPort"
        )
    }
    "status" {
        Show-CockpitStatus
    }
    "package-zip" {
        Write-CockpitStep "Building portable Windows runtime zip."
        Invoke-ChildScript -Path (Join-Path $root "scripts\package_vehicle_simulator_windows.ps1")
    }
    "package-exe" {
        Write-CockpitStep "Building single self-extracting cockpit exe."
        $args = @()
        if ($RebuildBundle) {
            $args += "-RebuildBundle"
        }
        if (-not [string]::IsNullOrWhiteSpace($BundleZip)) {
            $args += @("-BundleZip", $BundleZip)
        }
        Invoke-ChildScript -Path (Join-Path $root "scripts\package_aegisdrive_single_exe.ps1") -Arguments $args
    }
    "clean-cache" {
        $cacheRoot = Join-Path $env:LOCALAPPDATA "AegisDrive\single-exe"
        if (Test-Path $cacheRoot) {
            Write-CockpitStep "Removing single-exe runtime cache: $cacheRoot"
            Remove-Item -LiteralPath $cacheRoot -Recurse -Force
        } else {
            Write-CockpitStep "Single-exe runtime cache is already clean."
        }
    }
}
    $gatewayUrl = "http://127.0.0.1:$CockpitGatewayPort"
    $simulatorUrl = "http://127.0.0.1:$CockpitSimulatorPort"
