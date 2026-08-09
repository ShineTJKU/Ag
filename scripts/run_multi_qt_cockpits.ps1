#Requires -Version 5.1
<#
.SYNOPSIS
    Launches multiple AegisDrive Qt cockpit instances, each in its own
    PowerShell window with full identity isolation.

.DESCRIPTION
    P0-2: Qt Multi-Instance Identity Isolation Launcher (multi-instance).

    Parses a comma-separated list of "VehicleId:GatewayId:GatewayPort"
    triples and spawns one run_qt_cockpit_instance.ps1 process per entry in
    a new PowerShell window. After startup it prints a summary table and
    verifies that fingerprints differ across instances (identity isolation
    check).

.PARAMETER Instances
    Comma-separated list of "VehicleId:GatewayId:GatewayPort" entries.
    Default: "VEH-001:GW-001:18200,VEH-002:GW-002:18300"

.PARAMETER CloudApiUrl
    Cloud API base URL. Default "http://127.0.0.1:8001".

.PARAMETER RuntimeRoot
    Root directory for runtime data. Default "./runtime".

.PARAMETER QtPath
    Optional path to Qt binaries.

.PARAMETER MingwPath
    Optional path to MinGW binaries.

.PARAMETER StartupWaitSeconds
    Seconds to wait for all instances to come up before printing the summary.
    Default 25.
#>
[CmdletBinding()]
param(
    [string]$Instances = "VEH-001:GW-001:18200,VEH-002:GW-002:18300",

    [string]$CloudApiUrl = "http://127.0.0.1:8001",

    [string]$RuntimeRoot = "./runtime",

    [string]$QtPath = "D:\Qt\6.11.1\mingw_64\bin",

    [string]$MingwPath = "D:\Qt\Tools\mingw1310_64\bin",

    [int]$StartupWaitSeconds = 25
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$instanceScript = Join-Path $PSScriptRoot "run_qt_cockpit_instance.ps1"

if (-not (Test-Path $instanceScript)) {
    Write-Host "ERROR: run_qt_cockpit_instance.ps1 not found at $instanceScript" -ForegroundColor Red
    exit 1
}

Write-Host "=== AegisDrive Multi-Instance Qt Cockpit Launcher ===" -ForegroundColor Cyan
Write-Host "Instances    : $Instances" -ForegroundColor Cyan
Write-Host "CloudApiUrl  : $CloudApiUrl" -ForegroundColor Cyan
Write-Host "RuntimeRoot  : $RuntimeRoot" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# 1. Parse the Instances parameter
# ---------------------------------------------------------------------------
$entries = $Instances -split "," | ForEach-Object { $_.Trim() } | Where-Object { $_ }
if ($entries.Count -eq 0) {
    Write-Host "ERROR: No instances specified." -ForegroundColor Red
    exit 1
}

$parsedInstances = @()
$idx = 0
foreach ($entry in $entries) {
    $idx++
    $parts = $entry -split ":" | ForEach-Object { $_.Trim() }
    if ($parts.Count -lt 3) {
        Write-Host "ERROR: Invalid instance spec '$entry'. Expected VehicleId:GatewayId:GatewayPort" -ForegroundColor Red
        exit 1
    }
    $vehicleId = $parts[0]
    $gatewayId = $parts[1]
    $port = 0
    if (-not [int]::TryParse($parts[2], [ref]$port)) {
        Write-Host "ERROR: Invalid port '$($parts[2])' in spec '$entry'." -ForegroundColor Red
        exit 1
    }
    $instanceId = "{0:D3}" -f $idx
    $parsedInstances += [pscustomobject]@{
        InstanceId = $instanceId
        VehicleId  = $vehicleId
        GatewayId  = $gatewayId
        Port       = $port
    }
}

Write-Host ("Parsed {0} instance(s):" -f $parsedInstances.Count) -ForegroundColor Green
$parsedInstances | Format-Table InstanceId, VehicleId, GatewayId, Port -AutoSize
Write-Host ""

# ---------------------------------------------------------------------------
# 2. Launch each instance in a new PowerShell window
# ---------------------------------------------------------------------------
$launched = @()
foreach ($inst in $parsedInstances) {
    $title = "AegisDrive-$($inst.VehicleId)-$($inst.GatewayId)"
    Write-Host ("Launching instance {0} ({1}:{2} port {3}) ..." -f $inst.InstanceId, $inst.VehicleId, $inst.GatewayId, $inst.Port) -ForegroundColor Cyan

    # Build a -Command string so we can set the console window title before
    # invoking the instance launcher. (powershell.exe has no -Title flag.)
    $innerCmd = "`$Host.UI.RawUI.WindowTitle = '$title'; & `"$instanceScript`" " +
        "-InstanceId '$($inst.InstanceId)' " +
        "-VehicleId '$($inst.VehicleId)' " +
        "-GatewayId '$($inst.GatewayId)' " +
        "-GatewayPort $($inst.Port) " +
        "-CloudApiUrl '$CloudApiUrl' " +
        "-RuntimeRoot '$RuntimeRoot' " +
        "-QtPath `"$QtPath`" " +
        "-MingwPath `"$MingwPath`""

    $procArgs = @(
        "-NoExit",
        "-NoProfile",
        "-Command", $innerCmd
    )

    $proc = Start-Process -FilePath "powershell.exe" -ArgumentList $procArgs -PassThru
    $launched += [pscustomobject]@{
        InstanceId  = $inst.InstanceId
        VehicleId   = $inst.VehicleId
        GatewayId   = $inst.GatewayId
        Port        = $inst.Port
        Pid         = $proc.Id
        WindowTitle = $title
    }
    Write-Host ("  -> PID {0}, window '{1}'" -f $proc.Id, $title) -ForegroundColor Green
}

Write-Host ""
Write-Host ("Launched {0} instance window(s)." -f $launched.Count) -ForegroundColor Green

# ---------------------------------------------------------------------------
# 3. Wait for all instances to start
# ---------------------------------------------------------------------------
Write-Host "Waiting $StartupWaitSeconds seconds for instances to initialize..." -ForegroundColor Yellow
Start-Sleep -Seconds $StartupWaitSeconds

# ---------------------------------------------------------------------------
# 4. Probe each instance for health + fingerprint
# ---------------------------------------------------------------------------
if ([System.IO.Path]::IsPathRooted($RuntimeRoot)) {
    $RuntimeRootFull = $RuntimeRoot
} else {
    $RuntimeRootFull = Join-Path $ProjectRoot $RuntimeRoot
}

$results = @()
foreach ($inst in $parsedInstances) {
    $gatewayUrl = "http://127.0.0.1:$($inst.Port)"
    $fingerprint = ""
    $enrollmentStatus = "UNKNOWN"
    $status = "OFFLINE"

    # Try gateway health
    try {
        $resp = Invoke-WebRequest -Uri "$gatewayUrl/gateway/health" -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            $status = "HEALTHY"
        }
    } catch {
        $status = "OFFLINE"
    }

    # Try gateway profile for fingerprint
    if ($status -eq "HEALTHY") {
        try {
            $profile = Invoke-RestMethod -Uri "$gatewayUrl/gateway/profile" -Method Get -TimeoutSec 3 -ErrorAction Stop
            $fingerprint = $profile.public_key_fingerprint
            if (-not $fingerprint) { $fingerprint = $profile.fingerprint }
            $enrollmentStatus = $profile.binding_status
            if (-not $enrollmentStatus) { $enrollmentStatus = $profile.profile_sync_status }
        } catch {}
    }

    # Fallback: read fingerprint.txt from runtime dir
    if (-not $fingerprint) {
        $fpFile = Join-Path $RuntimeRootFull "vehicles\$($inst.VehicleId)\identity\fingerprint.txt"
        if (Test-Path $fpFile) {
            $fp = (Get-Content -Path $fpFile -Raw -ErrorAction SilentlyContinue) -replace "\s+", ""
            if ($fp) { $fingerprint = $fp.Trim() }
        }
    }

    $results += [pscustomobject]@{
        InstanceId        = $inst.InstanceId
        VehicleId         = $inst.VehicleId
        GatewayId         = $inst.GatewayId
        Port              = $inst.Port
        Fingerprint       = if ($fingerprint) { $fingerprint } else { "(pending)" }
        EnrollmentStatus  = $enrollmentStatus
        Status            = $status
    }
}

# ---------------------------------------------------------------------------
# 5. Display summary table
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "=== Multi-Instance Summary ===" -ForegroundColor Green
$results | Format-Table InstanceId, VehicleId, GatewayId, Port, Fingerprint, EnrollmentStatus, Status -AutoSize -Wrap

# ---------------------------------------------------------------------------
# 6. Verify fingerprints are different across instances (identity isolation)
# ---------------------------------------------------------------------------
$knownFingerprints = $results | Where-Object { $_.Fingerprint -and $_.Fingerprint -ne "(pending)" } | Select-Object -ExpandProperty Fingerprint
$uniqueFingerprints = $knownFingerprints | Sort-Object -Unique
$duplicateFound = ($knownFingerprints.Count -gt 0) -and ($uniqueFingerprints.Count -lt $knownFingerprints.Count)

Write-Host ""
Write-Host "=== Identity Isolation Check ===" -ForegroundColor Cyan
Write-Host ("  Instances with fingerprint : {0}" -f $knownFingerprints.Count)
Write-Host ("  Unique fingerprints        : {0}" -f $uniqueFingerprints.Count)

if ($knownFingerprints.Count -lt $results.Count) {
    Write-Host "  WARNING: Some instances have not yet produced a fingerprint." -ForegroundColor Yellow
    Write-Host "           Re-run this verification after the gateways finish initializing." -ForegroundColor Yellow
}

if ($duplicateFound) {
    Write-Host "  FAIL: Duplicate fingerprints detected — identity isolation violated!" -ForegroundColor Red
    $dupes = $knownFingerprints | Group-Object | Where-Object { $_.Count -gt 1 } | Select-Object -ExpandProperty Name
    foreach ($d in $dupes) {
        Write-Host ("    Duplicate fingerprint: {0}" -f $d) -ForegroundColor Red
        $results | Where-Object { $_.Fingerprint -eq $d } | ForEach-Object {
            Write-Host ("      -> {0} ({1})" -f $_.VehicleId, $_.InstanceId) -ForegroundColor Red
        }
    }
} elseif ($uniqueFingerprints.Count -ge 2) {
    Write-Host "  PASS: All fingerprints are unique — identity isolation verified." -ForegroundColor Green
} else {
    Write-Host "  (Insufficient fingerprints to compare — single instance or pending.)" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Each instance runs in its own PowerShell window. Close a window (or press Ctrl+C" -ForegroundColor Cyan
Write-Host "inside it) to stop that instance and clean up its child processes." -ForegroundColor Cyan
Write-Host ""
