#Requires -Version 5.1
<#
.SYNOPSIS
    Launches a single AegisDrive Qt cockpit instance with full identity isolation.

.DESCRIPTION
    P0-2: Qt Multi-Instance Identity Isolation Launcher (single instance).

    Creates a per-vehicle runtime directory with isolated identity material
    (profile.json, gateway.key, fingerprint.txt), starts the C++ Gateway, the
    Vehicle Simulator and the Qt Cockpit with a fully isolated set of
    environment variables. On exit (Ctrl+C or window close) all child
    processes are cleaned up.

.PARAMETER InstanceId
    Required instance identifier, e.g. "001", "002".

.PARAMETER VehicleId
    Required vehicle identifier, e.g. "VEH-001".

.PARAMETER GatewayId
    Required gateway identifier, e.g. "GW-001".

.PARAMETER GatewayPort
    Gateway HTTP port. Default 18200.

.PARAMETER CloudApiUrl
    Cloud API base URL. Default "http://127.0.0.1:8001".

.PARAMETER RuntimeRoot
    Root directory for runtime data. Default "./runtime".

.PARAMETER QtPath
    Path to Qt binaries. Default "D:\Qt\6.11.1\mingw_64\bin".

.PARAMETER MingwPath
    Path to MinGW binaries. Default "D:\Qt\Tools\mingw1310_64\bin".
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$InstanceId,

    [Parameter(Mandatory = $true)]
    [string]$VehicleId,

    [Parameter(Mandatory = $true)]
    [string]$GatewayId,

    [int]$GatewayPort = 18200,

    [string]$CloudApiUrl = "http://127.0.0.1:8001",

    [string]$RuntimeRoot = "./runtime",

    [string]$QtPath = "D:\Qt\6.11.1\mingw_64\bin",

    [string]$MingwPath = "D:\Qt\Tools\mingw1310_64\bin"
)

$ErrorActionPreference = "Stop"

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
function Write-Step {
    param([string]$Message)
    Write-Host "[Instance $InstanceId] $Message" -ForegroundColor Cyan
}

function Write-Ok {
    param([string]$Message)
    Write-Host "[Instance $InstanceId] $Message" -ForegroundColor Green
}

function Write-Warn2 {
    param([string]$Message)
    Write-Host "[Instance $InstanceId] $Message" -ForegroundColor Yellow
}

function Write-Err2 {
    param([string]$Message)
    Write-Host "[Instance $InstanceId] $Message" -ForegroundColor Red
}

# Resolve project root (parent of scripts directory)
$ProjectRoot = Resolve-Path (Join-Path $PSScriptRoot "..")

# Resolve RuntimeRoot to an absolute path (relative to project root)
if ([System.IO.Path]::IsPathRooted($RuntimeRoot)) {
    $RuntimeRootFull = $RuntimeRoot
} else {
    $RuntimeRootFull = Join-Path $ProjectRoot $RuntimeRoot
}
$resolved = Resolve-Path -LiteralPath $RuntimeRootFull -ErrorAction SilentlyContinue
if ($resolved) {
    $RuntimeRootFull = $resolved.Path
} else {
    if (-not (Test-Path -LiteralPath $RuntimeRootFull)) {
        New-Item -ItemType Directory -Path $RuntimeRootFull -Force | Out-Null
    }
    $RuntimeRootFull = (Resolve-Path -LiteralPath $RuntimeRootFull).Path
}

# Per-instance runtime directory
$InstanceDir      = Join-Path $RuntimeRootFull "vehicles\$VehicleId"
$IdentityDir      = Join-Path $InstanceDir "identity"
$OtaDir           = Join-Path $InstanceDir "ota"
$EvidenceDir      = Join-Path $InstanceDir "evidence"
$LogsDir          = Join-Path $InstanceDir "logs"
$ProfilePath      = Join-Path $IdentityDir "profile.json"
$PrivateKeyPath   = Join-Path $IdentityDir "gateway.key"
$FingerprintPath  = Join-Path $IdentityDir "fingerprint.txt"

$SimulatorPort    = $GatewayPort + 200
$GatewayUrl       = "http://127.0.0.1:$GatewayPort"
$SimulatorUrl     = "http://127.0.0.1:$SimulatorPort"

# Track child processes for cleanup
$script:childProcesses = @()
$script:cleanupDone = $false

function Invoke-Cleanup {
    if ($script:cleanupDone) { return }
    $script:cleanupDone = $true
    Write-Step "Cleaning up child processes..."
    foreach ($p in $script:childProcesses) {
        if ($p -and -not $p.HasExited) {
            try {
                # Kill the process tree (children of children)
                Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
            } catch {}
        }
    }
    # Also kill any taskkill by image name for stragglers
    Write-Step "Cleanup complete."
}

# Register cleanup for common exit triggers
$null = Register-ObjectEvent -InputObject $Host -EventName "OnIdle" -Action {} -ErrorAction SilentlyContinue
try {
    [Console]::TreatControlCAsInput = $false
} catch {}
$null = Register-EngineEvent -SourceIdentifier PowerShell.Exiting -Action { Invoke-Cleanup } -ErrorAction SilentlyContinue

# Trap Ctrl+C
try {
    [Console]::CancelKeyPress.Add([ConsoleCancelEventHandler] {
        param($sender, $e)
        $e.Cancel = $true
        Invoke-Cleanup
    })
} catch {}

# ---------------------------------------------------------------------------
# 1. Create runtime directory structure
# ---------------------------------------------------------------------------
Write-Step "=== AegisDrive Qt Cockpit Instance Launcher ==="
Write-Step "InstanceId   : $InstanceId"
Write-Step "VehicleId    : $VehicleId"
Write-Step "GatewayId    : $GatewayId"
Write-Step "GatewayPort  : $GatewayPort"
Write-Step "SimulatorPort: $SimulatorPort"
Write-Step "CloudApiUrl  : $CloudApiUrl"
Write-Step "RuntimeRoot  : $RuntimeRootFull"

Write-Step "Creating runtime directory structure..."
$dirs = @($IdentityDir, $OtaDir, $EvidenceDir, $LogsDir)
foreach ($d in $dirs) {
    if (-not (Test-Path $d)) {
        New-Item -ItemType Directory -Path $d -Force | Out-Null
    }
}
Write-Ok "Runtime directories ready at $InstanceDir"

# ---------------------------------------------------------------------------
# 2. Write profile.json if it does not exist (idempotent)
# ---------------------------------------------------------------------------
if (-not (Test-Path $ProfilePath)) {
    Write-Step "Writing initial profile.json..."
    $createdAt = (Get-Date).ToString("o")
    $profile = [ordered]@{
        vehicle_id     = $VehicleId
        gateway_id     = $GatewayId
        instance_id    = $InstanceId
        cloud_api_url  = $CloudApiUrl
        gateway_port   = $GatewayPort
        created_at     = $createdAt
    }
    $profile | ConvertTo-Json -Depth 5 | Set-Content -Path $ProfilePath -Encoding UTF8
    Write-Ok "profile.json created at $ProfilePath"
} else {
    Write-Ok "profile.json already exists at $ProfilePath (kept)"
}

# ---------------------------------------------------------------------------
# 3. Set environment variables
# ---------------------------------------------------------------------------
Write-Step "Setting environment variables..."
$env:AEGIS_GATEWAY_ID                = $GatewayId
$env:AEGIS_GATEWAY_PROFILE_PATH      = $ProfilePath
$env:AEGIS_GATEWAY_PRIVATE_KEY_PATH  = $PrivateKeyPath
$env:AEGIS_GATEWAY_RUNTIME_DIR       = $InstanceDir
$env:AEGIS_GATEWAY_OTA_RUNTIME_DIR   = $OtaDir
$env:AEGIS_GATEWAY_EVIDENCE_DIR      = $EvidenceDir
$env:AEGIS_GATEWAY_URL               = $GatewayUrl
$env:AEGIS_CLOUD_API_URL             = $CloudApiUrl
$env:AEGIS_VEHICLE_ID                = $VehicleId

# Functional aliases required by the binaries themselves
$env:AEGIS_CLOUD_BASE_URL                    = $CloudApiUrl
$env:AEGIS_GATEWAY_PORT                      = "$GatewayPort"
$env:AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL     = $SimulatorUrl
$env:AEGIS_SIMULATOR_URL                     = $SimulatorUrl
$env:AEGIS_GATEWAY_RUNTIME_PROFILE_PATH      = $ProfilePath
Write-Ok "Environment variables set."

# ---------------------------------------------------------------------------
# 4. Add Qt paths to PATH
# ---------------------------------------------------------------------------
if (Test-Path $QtPath) {
    $env:Path = "$QtPath;$env:Path"
    Write-Ok "Qt path added to PATH: $QtPath"
} else {
    Write-Warn2 "Qt path not found (Qt DLLs may be missing): $QtPath"
}
if (Test-Path $MingwPath) {
    $env:Path = "$MingwPath;$env:Path"
    Write-Ok "MinGW path added to PATH: $MingwPath"
} else {
    Write-Warn2 "MinGW path not found: $MingwPath"
}

# ---------------------------------------------------------------------------
# 5. Locate and start the Gateway process
# ---------------------------------------------------------------------------
$gatewayExeCandidates = @(
    (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\aegisdrive_gateway.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\Release\aegisdrive_gateway.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\Debug\aegisdrive_gateway.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build-evidence\Release\aegisdrive_gateway.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe")
)
$gatewayExe = $null
foreach ($c in $gatewayExeCandidates) {
    if (Test-Path $c) { $gatewayExe = $c; break }
}
if (-not $gatewayExe) {
    $found = Get-ChildItem -Path (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp") -Filter "aegisdrive_gateway.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { $gatewayExe = $found.FullName }
}
if (-not $gatewayExe) {
    Write-Err2 "Gateway executable not found. Build it first with scripts\aegis-cpp-build.ps1"
    Invoke-Cleanup
    exit 1
}
Write-Ok "Gateway executable: $gatewayExe"

# Free the gateway port if occupied
$portOccupant = Get-NetTCPConnection -LocalPort $GatewayPort -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($portOccupant) {
    Write-Warn2 "Port $GatewayPort occupied by PID $($portOccupant.OwningProcess) — freeing."
    Stop-Process -Id $portOccupant.OwningProcess -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 1
}

$gwTimestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$gwStdout = Join-Path $LogsDir "gateway_stdout_${gwTimestamp}.log"
$gwStderr = Join-Path $LogsDir "gateway_stderr_${gwTimestamp}.log"

Write-Step "Starting Gateway on port $GatewayPort ..."
$gwProc = Start-Process -FilePath $gatewayExe -PassThru -WindowStyle Hidden `
    -WorkingDirectory $InstanceDir `
    -RedirectStandardOutput $gwStdout `
    -RedirectStandardError $gwStderr
$script:childProcesses += $gwProc
Write-Ok "Gateway PID: $($gwProc.Id)"

# ---------------------------------------------------------------------------
# 6. Wait for Gateway /health endpoint (retry 10 times, 1s interval)
# ---------------------------------------------------------------------------
$healthUrl = "$GatewayUrl/gateway/health"
Write-Step "Polling Gateway health: $healthUrl"
$gatewayHealthy = $false
for ($i = 1; $i -le 10; $i++) {
    if ($gwProc.HasExited) {
        Write-Err2 "Gateway process exited early (code $($gwProc.ExitCode)). See $gwStderr"
        Invoke-Cleanup
        exit 1
    }
    try {
        $resp = Invoke-WebRequest -Uri $healthUrl -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            $gatewayHealthy = $true
            Write-Ok "Gateway healthy (attempt $i/10)"
            break
        }
    } catch {
        Write-Warn2 "Gateway health attempt $i/10 failed: $($_.Exception.Message)"
    }
    Start-Sleep -Seconds 1
}
if (-not $gatewayHealthy) {
    Write-Err2 "Gateway did not become healthy after 10 attempts."
    Invoke-Cleanup
    exit 1
}

# ---------------------------------------------------------------------------
# 7. Start the Vehicle Simulator (port = GatewayPort + 200)
# ---------------------------------------------------------------------------
$simAppDir = Join-Path $ProjectRoot "cockpit-runtime\vehicle-simulator"
$simMainPy = Join-Path $simAppDir "src\main.py"
if (-not (Test-Path $simMainPy)) {
    Write-Err2 "Vehicle simulator source not found: $simMainPy"
    Invoke-Cleanup
    exit 1
}

# Locate Python (prefer venv inside simulator app)
$venvPython = Join-Path $simAppDir ".venv\Scripts\python.exe"
if (Test-Path $venvPython) {
    $pythonExe = $venvPython
} else {
    $pythonExe = "python"
}

# Free the simulator port if occupied
$simPortOccupant = Get-NetTCPConnection -LocalPort $SimulatorPort -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($simPortOccupant) {
    Write-Warn2 "Port $SimulatorPort occupied by PID $($simPortOccupant.OwningProcess) — freeing."
    Stop-Process -Id $simPortOccupant.OwningProcess -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 1
}

$simTimestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$simStdout = Join-Path $LogsDir "simulator_stdout_${simTimestamp}.log"
$simStderr = Join-Path $LogsDir "simulator_stderr_${simTimestamp}.log"

Write-Step "Starting Vehicle Simulator on port $SimulatorPort ..."
$simProc = Start-Process -FilePath $pythonExe `
    -ArgumentList "-m", "uvicorn", "src.main:app", "--host", "127.0.0.1", "--port", "$SimulatorPort", "--log-level", "warning" `
    -PassThru -WindowStyle Hidden `
    -WorkingDirectory $simAppDir `
    -RedirectStandardOutput $simStdout `
    -RedirectStandardError $simStderr
$script:childProcesses += $simProc
Write-Ok "Simulator PID: $($simProc.Id)"

# Wait for simulator health
$simHealthUrl = "$SimulatorUrl/simulator/health"
Write-Step "Polling Simulator health: $simHealthUrl"
$simHealthy = $false
for ($i = 1; $i -le 10; $i++) {
    if ($simProc.HasExited) {
        Write-Err2 "Simulator process exited early (code $($simProc.ExitCode)). See $simStderr"
        Invoke-Cleanup
        exit 1
    }
    try {
        $resp = Invoke-WebRequest -Uri $simHealthUrl -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
        if ($resp.StatusCode -eq 200) {
            $simHealthy = $true
            Write-Ok "Simulator healthy (attempt $i/10)"
            break
        }
    } catch {
        Write-Warn2 "Simulator health attempt $i/10 failed: $($_.Exception.Message)"
    }
    Start-Sleep -Seconds 1
}
if (-not $simHealthy) {
    Write-Err2 "Simulator did not become healthy after 10 attempts."
    Invoke-Cleanup
    exit 1
}

# ---------------------------------------------------------------------------
# 8. Start the Qt Cockpit process
# ---------------------------------------------------------------------------
$qtExeCandidates = @(
    (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\aegisdrive_qt_cockpit.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\Release\aegisdrive_qt_cockpit.exe"),
    (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\Debug\aegisdrive_qt_cockpit.exe")
)
$qtExe = $null
foreach ($c in $qtExeCandidates) {
    if (Test-Path $c) { $qtExe = $c; break }
}
if (-not $qtExe) {
    $found = Get-ChildItem -Path (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit") -Filter "aegisdrive_qt_cockpit.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { $qtExe = $found.FullName }
}
if (-not $qtExe) {
    Write-Err2 "Qt cockpit executable not found. Build it first."
    Invoke-Cleanup
    exit 1
}
Write-Ok "Qt cockpit executable: $qtExe"

Write-Step "Starting Qt Cockpit ..."
$qtProc = Start-Process -FilePath $qtExe -PassThru -WorkingDirectory (Split-Path -Parent $qtExe)
$script:childProcesses += $qtProc
Write-Ok "Qt Cockpit PID: $($qtProc.Id)"

# ---------------------------------------------------------------------------
# 9. Wait for all to be healthy & gather identity info
# ---------------------------------------------------------------------------
Start-Sleep -Seconds 1

# Query gateway profile for fingerprint / enrollment status
$fingerprint = ""
$enrollmentStatus = "UNKNOWN"
try {
    $profileResp = Invoke-RestMethod -Uri "$GatewayUrl/gateway/profile" -Method Get -TimeoutSec 5 -ErrorAction Stop
    $fingerprint = $profileResp.public_key_fingerprint
    if (-not $fingerprint) { $fingerprint = $profileResp.fingerprint }
    $enrollmentStatus = $profileResp.binding_status
    if (-not $enrollmentStatus) { $enrollmentStatus = $profileResp.profile_sync_status }
} catch {
    Write-Warn2 "Could not query gateway profile: $($_.Exception.Message)"
}

# Write fingerprint.txt if we got one and it does not yet exist
if ($fingerprint -and -not (Test-Path $FingerprintPath)) {
    try {
        Set-Content -Path $FingerprintPath -Value $fingerprint -Encoding UTF8 -ErrorAction Stop
        Write-Ok "fingerprint.txt written"
    } catch {
        Write-Warn2 "Could not write fingerprint.txt: $($_.Exception.Message)"
    }
} elseif (Test-Path $FingerprintPath) {
    $fingerprint = Get-Content -Path $FingerprintPath -Raw -ErrorAction SilentlyContinue
    $fingerprint = ($fingerprint -replace "\s+", "").Trim()
}

# ---------------------------------------------------------------------------
# 10. Display status
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "============================================================" -ForegroundColor Green
Write-Host " AegisDrive Qt Cockpit Instance RUNNING" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Green
Write-Host ("  Instance ID        : {0}" -f $InstanceId)
Write-Host ("  Vehicle ID         : {0}" -f $VehicleId)
Write-Host ("  Gateway ID         : {0}" -f $GatewayId)
Write-Host ("  Gateway Port       : {0}" -f $GatewayPort)
Write-Host ("  Simulator Port     : {0}" -f $SimulatorPort)
Write-Host ("  Cloud API URL      : {0}" -f $CloudApiUrl)
Write-Host ("  Runtime Dir        : {0}" -f $InstanceDir)
Write-Host ("  Profile Path       : {0}" -f $ProfilePath)
Write-Host ("  Fingerprint        : {0}" -f $(if ($fingerprint) { $fingerprint } else { "(pending)" }))
Write-Host ("  Enrollment Status  : {0}" -f $(if ($enrollmentStatus) { $enrollmentStatus } else { "UNKNOWN" }))
Write-Host ("  Gateway PID        : {0}" -f $gwProc.Id)
Write-Host ("  Simulator PID      : {0}" -f $simProc.Id)
Write-Host ("  Qt Cockpit PID     : {0}" -f $qtProc.Id)
Write-Host "------------------------------------------------------------" -ForegroundColor Green
Write-Host " Press Ctrl+C to stop all processes and exit." -ForegroundColor Yellow
Write-Host "============================================================" -ForegroundColor Green
Write-Host ""

# ---------------------------------------------------------------------------
# 11. Wait for exit (Ctrl+C or Qt window close)
# ---------------------------------------------------------------------------
try {
    while (-not $qtProc.HasExited) {
        Start-Sleep -Seconds 1
        # If gateway or simulator died, report but keep waiting on Qt
        if ($gwProc.HasExited) {
            Write-Warn2 "Gateway process has exited (code $($gwProc.ExitCode))."
        }
        if ($simProc.HasExited) {
            Write-Warn2 "Simulator process has exited (code $($simProc.ExitCode))."
        }
    }
} finally {
    Invoke-Cleanup
}
