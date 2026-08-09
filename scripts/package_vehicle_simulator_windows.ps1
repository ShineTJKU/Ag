#Requires -Version 5.1
<#
.SYNOPSIS
    P0-3: Packages the AegisDrive Vehicle Simulator into a one-click
    distributable Windows zip archive.

.DESCRIPTION
    Builds (if needed) and assembles a self-contained AegisDriveVehicleSimulator/
    directory containing the Gateway, Vehicle Simulator, Qt Cockpit launcher,
    default configs, Qt runtime DLLs, runtime directory skeleton and a
    Chinese README. The directory is then zipped to
    AegisDriveVehicleSimulator-Windows-x64.zip.

.PARAMETER OutputDir
    Directory where the cockpit runtime package is produced. Default
    "./cockpit-runtime/dist".

.PARAMETER QtPath
    Path to Qt binaries (for copying Qt DLLs). Default
    "D:\Qt\6.11.1\mingw_64\bin".

.PARAMETER MingwPath
    Path to MinGW binaries. Default "D:\Qt\Tools\mingw1310_64\bin".

.PARAMETER IncludeSymbols
    Switch. If set, also copies symbol/PDB files where available.
#>
[CmdletBinding()]
param(
    [string]$OutputDir = "./cockpit-runtime/dist",

    [string]$QtPath = "D:\Qt\6.11.1\mingw_64\bin",

    [string]$MingwPath = "D:\Qt\Tools\mingw1310_64\bin",

    [switch]$IncludeSymbols
)

$ErrorActionPreference = "Stop"

Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
function Write-Step {
    param([string]$Message)
    Write-Host "[Package] $Message" -ForegroundColor Cyan
}
function Write-Ok {
    param([string]$Message)
    Write-Host "[Package] $Message" -ForegroundColor Green
}
function Write-Warn2 {
    param([string]$Message)
    Write-Host "[Package] $Message" -ForegroundColor Yellow
}
function Write-Err2 {
    param([string]$Message)
    Write-Host "[Package] $Message" -ForegroundColor Red
}

$ProjectRoot = Resolve-Path (Join-Path $PSScriptRoot "..")

# Resolve OutputDir to absolute
if ([System.IO.Path]::IsPathRooted($OutputDir)) {
    $OutputDirFull = $OutputDir
} else {
    $OutputDirFull = Join-Path $ProjectRoot $OutputDir
}
if (-not (Test-Path $OutputDirFull)) {
    New-Item -ItemType Directory -Path $OutputDirFull -Force | Out-Null
}
$OutputDirFull = (Resolve-Path -LiteralPath $OutputDirFull).Path

$PackageRootName = "AegisDriveVehicleSimulator"
$PackageRoot     = Join-Path $OutputDirFull $PackageRootName
$ZipPath         = Join-Path $OutputDirFull "AegisDriveVehicleSimulator-Windows-x64.zip"

Write-Step "=== AegisDrive Vehicle Simulator Packaging (Windows x64) ==="
Write-Step "ProjectRoot : $ProjectRoot"
Write-Step "OutputDir   : $OutputDirFull"
Write-Step "PackageRoot : $PackageRoot"
Write-Step "ZipPath     : $ZipPath"
Write-Step "IncludeSymbols: $IncludeSymbols"
Write-Host ""

# ---------------------------------------------------------------------------
# 1. Build the C++ Gateway if not already built
# ---------------------------------------------------------------------------
function Find-GatewayExe {
    $candidates = @(
        (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\aegisdrive_gateway.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\Release\aegisdrive_gateway.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build\Debug\aegisdrive_gateway.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build-evidence\Release\aegisdrive_gateway.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe")
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    $found = Get-ChildItem -Path (Join-Path $ProjectRoot "cockpit-runtime\gateway-cpp") -Filter "aegisdrive_gateway.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { return $found.FullName }
    return $null
}

$gatewayExe = Find-GatewayExe
if (-not $gatewayExe) {
    Write-Warn2 "Gateway executable not found. Attempting to build it..."
    $buildScript = Join-Path $PSScriptRoot "aegis-cpp-build.ps1"
    if (Test-Path $buildScript) {
        & $buildScript -Configuration Release
        if ($LASTEXITCODE -ne 0) {
            Write-Err2 "Gateway build failed (exit code $LASTEXITCODE)."
            exit 1
        }
    } else {
        Write-Err2 "Build script not found: $buildScript"
        exit 1
    }
    $gatewayExe = Find-GatewayExe
    if (-not $gatewayExe) {
        Write-Err2 "Gateway executable still not found after build."
        exit 1
    }
}
Write-Ok "Gateway executable: $gatewayExe"

# ---------------------------------------------------------------------------
# 2. Build the Qt Cockpit if not already built
# ---------------------------------------------------------------------------
function Find-QtExe {
    $candidates = @(
        (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\aegisdrive_qt_cockpit.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\Release\aegisdrive_qt_cockpit.exe"),
        (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit\build\Debug\aegisdrive_qt_cockpit.exe")
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    $found = Get-ChildItem -Path (Join-Path $ProjectRoot "cockpit-runtime\qt-cockpit") -Filter "aegisdrive_qt_cockpit.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { return $found.FullName }
    return $null
}

$qtExe = Find-QtExe
if (-not $qtExe) {
    Write-Warn2 "Qt cockpit executable not found."
    Write-Warn2 "Please build it manually first (e.g. via cmake in cockpit-runtime\qt-cockpit\)."
    Write-Warn2 "Continuing packaging but the cockpit launcher will need a built exe at runtime."
} else {
    Write-Ok "Qt cockpit executable: $qtExe"
}

# ---------------------------------------------------------------------------
# 3. Create the target directory structure
# ---------------------------------------------------------------------------
Write-Step "Creating package directory structure at $PackageRoot ..."
if (Test-Path $PackageRoot) {
    Write-Warn2 "Existing package directory found — removing for a clean build."
    Remove-Item -Recurse -Force $PackageRoot
}
New-Item -ItemType Directory -Path $PackageRoot -Force | Out-Null

$binDir       = Join-Path $PackageRoot "bin"
$configDir    = Join-Path $PackageRoot "config"
$runtimeDir   = Join-Path $PackageRoot "runtime"
$qtOutDir     = Join-Path $PackageRoot "qt"
$gatewayOut   = Join-Path $PackageRoot "gateway"
$protocolOut  = Join-Path $PackageRoot "protocol"

$runtimeIdentity    = Join-Path $runtimeDir "identity"
$runtimeOtaCache    = Join-Path $runtimeDir "ota_cache"
$runtimeEvidence    = Join-Path $runtimeDir "evidence"
$runtimeVehicleState= Join-Path $runtimeDir "vehicle_state"
$runtimeLogs        = Join-Path $runtimeDir "logs"

foreach ($d in @($binDir, $configDir, $runtimeDir, $qtOutDir, $gatewayOut, $protocolOut,
                 $runtimeIdentity, $runtimeOtaCache, $runtimeEvidence, $runtimeVehicleState, $runtimeLogs)) {
    New-Item -ItemType Directory -Path $d -Force | Out-Null
}
Write-Ok "Directory skeleton created."

# ---------------------------------------------------------------------------
# 4. Copy binaries into bin/
# ---------------------------------------------------------------------------
Write-Step "Copying Gateway binary -> bin\aegisdrive-gateway.exe"
Copy-Item -Path $gatewayExe -Destination (Join-Path $binDir "aegisdrive-gateway.exe") -Force
Write-Ok "Gateway binary copied."

if ($qtExe) {
    Write-Step "Copying Qt cockpit binary -> bin\aegisdrive-qt-cockpit.exe"
    Copy-Item -Path $qtExe -Destination (Join-Path $binDir "aegisdrive-qt-cockpit.exe") -Force
    Write-Ok "Qt cockpit binary copied."
}

# Protocol simulator wrapper: a small PowerShell wrapper that runs the bundled
# python vehicle-simulator source if present, otherwise prints guidance.
$protocolSimWrapper = Join-Path $binDir "aegisdrive-protocol-sim.ps1"
$protocolSimBat = Join-Path $binDir "aegisdrive-protocol-sim.cmd"

# Copy the vehicle-simulator app source if available (so the wrapper can run it)
$simSrcDir = Join-Path $ProjectRoot "cockpit-runtime\vehicle-simulator"
$simSrcOut = Join-Path $PackageRoot "simulator-src"
if (Test-Path $simSrcDir) {
    Write-Step "Copying vehicle-simulator source -> simulator-src\"
    New-Item -ItemType Directory -Path $simSrcOut -Force | Out-Null
    Copy-Item -Path (Join-Path $simSrcDir "*") -Destination $simSrcOut -Recurse -Force -ErrorAction SilentlyContinue
    # Drop venv/__pycache__ to keep the package lean
    Get-ChildItem -Path $simSrcOut -Recurse -Directory -ErrorAction SilentlyContinue |
        Where-Object { $_.Name -in @("__pycache__", ".venv", ".pytest_cache") } |
        ForEach-Object { Remove-Item -Recurse -Force $_.FullName -ErrorAction SilentlyContinue }
    Write-Ok "Vehicle simulator source copied."
} else {
    Write-Warn2 "Vehicle simulator source not found at $simSrcDir (wrapper will be stub-only)."
}

# Wrapper script (.ps1) that launches the protocol/vehicle simulator
$wrapperPs1 = @'
#Requires -Version 5.1
<#
    aegisdrive-protocol-sim.ps1 — launches the bundled AegisDrive vehicle
    simulator (FastAPI/uvicorn) on the requested port.
#>
[CmdletBinding()]
param(
    [int]$Port = 8400,
    [string]$GatewayUrl = "http://127.0.0.1:18200"
)
$ErrorActionPreference = "Stop"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$pkgRoot = Split-Path -Parent $here
$simSrc = Join-Path $pkgRoot "simulator-src"
$mainPy = Join-Path $simSrc "src\main.py"

if (-not (Test-Path $mainPy)) {
    Write-Host "ERROR: simulator source not found at $mainPy" -ForegroundColor Red
    exit 1
}

$env:AEGIS_GATEWAY_URL = $GatewayUrl
$python = "python"
$venvPy = Join-Path $simSrc ".venv\Scripts\python.exe"
if (Test-Path $venvPy) { $python = $venvPy }

Write-Host "[protocol-sim] starting on port $Port (gateway=$GatewayUrl)" -ForegroundColor Cyan
& $python -m uvicorn src.main:app --host 127.0.0.1 --port $Port --log-level warning
'@
Set-Content -Path $protocolSimWrapper -Value $wrapperPs1 -Encoding UTF8

# .cmd shim that calls the .ps1 (so it can be invoked as aegisdrive-protocol-sim.cmd)
$wrapperCmd = @'
@echo off
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0aegisdrive-protocol-sim.ps1" %*
'@
Set-Content -Path $protocolSimBat -Value $wrapperCmd -Encoding ASCII
Write-Ok "Protocol simulator wrapper created (aegisdrive-protocol-sim.ps1 / .cmd)."

# ---------------------------------------------------------------------------
# 5. Create config files
# ---------------------------------------------------------------------------
Write-Step "Writing default config files..."

$vehicleLocal = [ordered]@{
    vehicle_id     = "VEH-001"
    gateway_id     = "GW-001"
    gateway_port   = 18200
    cloud_api_url  = "http://127.0.0.1:8001"
}
$vehicleLocal | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $configDir "vehicle.local.json") -Encoding UTF8

$gatewayLocal = [ordered]@{
    log_level            = "info"
    profile_ttl_seconds  = 300
}
$gatewayLocal | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $configDir "gateway.local.json") -Encoding UTF8

$cloudLocal = [ordered]@{
    api_url          = "http://127.0.0.1:8001"
    timeout_seconds  = 30
}
$cloudLocal | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $configDir "cloud.local.json") -Encoding UTF8

Write-Ok "Config files written (vehicle.local.json, gateway.local.json, cloud.local.json)."

# Copy any deployment configs into gateway/ and protocol/ for convenience
$edgeGatewayConfig = Join-Path $ProjectRoot "configs\deployment\edge-gateway.json"
if (Test-Path $edgeGatewayConfig) {
    Copy-Item -Path $edgeGatewayConfig -Destination $gatewayOut -Force -ErrorAction SilentlyContinue
}
$localConfig = Join-Path $ProjectRoot "configs\deployment\local.json"
if (Test-Path $localConfig) {
    Copy-Item -Path $localConfig -Destination $gatewayOut -Force -ErrorAction SilentlyContinue
}

# ---------------------------------------------------------------------------
# 6. Copy Qt runtime DLLs from QtPath to qt/
# ---------------------------------------------------------------------------
Write-Step "Copying Qt runtime DLLs -> qt\"
if (Test-Path $QtPath) {
    $qtDlls = Get-ChildItem -Path $QtPath -Filter "*.dll" -ErrorAction SilentlyContinue
    $copied = 0
    foreach ($dll in $qtDlls) {
        # Skip debug Qt DLLs unless IncludeSymbols is set
        $isDebug = $dll.Name -match "d\.dll$"
        if ($isDebug -and -not $IncludeSymbols) { continue }
        Copy-Item -Path $dll.FullName -Destination $qtOutDir -Force -ErrorAction SilentlyContinue
        $copied++
    }
    # Also copy Qt plugins (platforms, imageformats, styles) if present
    $qtPluginRoot = Split-Path -Parent $QtPath
    $pluginsDir = Join-Path $qtPluginRoot "plugins"
    if (-not (Test-Path $pluginsDir)) {
        # Try sibling plugins dir (Qt prefix usually is ..\..\ from bin)
        $pluginsDir = Join-Path (Split-Path -Parent (Split-Path -Parent $QtPath)) "plugins"
    }
    if (Test-Path $pluginsDir) {
        foreach ($sub in @("platforms", "imageformats", "styles", "qmltooling", "networkinformation")) {
            $src = Join-Path $pluginsDir $sub
            if (Test-Path $src) {
                $dst = Join-Path $qtOutDir $sub
                New-Item -ItemType Directory -Path $dst -Force | Out-Null
                Copy-Item -Path (Join-Path $src "*.dll") -Destination $dst -Force -ErrorAction SilentlyContinue
            }
        }
    }
    # Copy QML import trees needed by Qt Quick Controls 2
    $qmlDir = Join-Path (Split-Path -Parent (Split-Path -Parent $QtPath)) "qml"
    if (Test-Path $qmlDir) {
        $dstQml = Join-Path $qtOutDir "qml"
        New-Item -ItemType Directory -Path $dstQml -Force | Out-Null
        foreach ($sub in @("Qt", "QtQuick", "QtQml", "Qt5Compat")) {
            $src = Join-Path $qmlDir $sub
            if (Test-Path $src) {
                Copy-Item -Path $src -Destination $dstQml -Recurse -Force -ErrorAction SilentlyContinue
            }
        }
    }
    Write-Ok "Copied $copied Qt DLL(s) to qt\."
} else {
    Write-Warn2 "Qt path not found ($QtPath). Qt DLLs NOT copied — the package will need Qt installed on the target machine."
}

# Also copy MinGW runtime DLLs (libgcc, libstdc++, libwinpthread) into bin\
if (Test-Path $MingwPath) {
    foreach ($dllName in @("libgcc_s_seh-1.dll", "libstdc++-6.dll", "libwinpthread-1.dll", "libgcc_s_dw2-1.dll")) {
        $src = Join-Path $MingwPath $dllName
        if (Test-Path $src) {
            Copy-Item -Path $src -Destination $binDir -Force -ErrorAction SilentlyContinue
        }
    }
    Write-Ok "MinGW runtime DLLs copied to bin\."
}

# ---------------------------------------------------------------------------
# 7. Copy the instance launcher and create the main launcher (.ps1 + .bat)
# ---------------------------------------------------------------------------
$instanceLauncherSrc = Join-Path $PSScriptRoot "run_qt_cockpit_instance.ps1"
if (Test-Path $instanceLauncherSrc) {
    Copy-Item -Path $instanceLauncherSrc -Destination $PackageRoot -Force
    Write-Ok "run_qt_cockpit_instance.ps1 copied into package."
} else {
    Write-Warn2 "run_qt_cockpit_instance.ps1 not found — package launcher may not work."
}

# Main launcher: reads config/vehicle.local.json and starts everything.
$launcherPs1Path = Join-Path $PackageRoot "AegisDriveVehicleSimulator.ps1"
$launcherPs1 = @'
#Requires -Version 5.1
<#
.SYNOPSIS
    AegisDriveVehicleSimulator one-click launcher (packaged edition).

.DESCRIPTION
    Reads config/vehicle.local.json, then starts the Gateway, the protocol
    simulator and the Qt cockpit with isolated identity material under
    runtime\identity\. Checks Gateway /health and Cloud API connectivity,
    prints vehicle_id / gateway_id / fingerprint / enrollment_status, and
    cleans up all child processes on exit.
#>
[CmdletBinding()]
param(
    [string]$ConfigPath = ""
)
$ErrorActionPreference = "Stop"

$pkgRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
if (-not $ConfigPath) { $ConfigPath = Join-Path $pkgRoot "config\vehicle.local.json" }

function Write-Step { param([string]$m) Write-Host "[AegisDrive] $m" -ForegroundColor Cyan }
function Write-Ok    { param([string]$m) Write-Host "[AegisDrive] $m" -ForegroundColor Green }
function Write-Warn2 { param([string]$m) Write-Host "[AegisDrive] $m" -ForegroundColor Yellow }
function Write-Err2  { param([string]$m) Write-Host "[AegisDrive] $m" -ForegroundColor Red }

Write-Step "=== AegisDrive Vehicle Simulator (One-Click) ==="
Write-Step "Package root: $pkgRoot"

# --- Load config ---
if (-not (Test-Path $ConfigPath)) {
    Write-Err2 "Config not found: $ConfigPath"
    exit 1
}
$cfg = Get-Content -Path $ConfigPath -Raw | ConvertFrom-Json
$vehicleId    = $cfg.vehicle_id
$gatewayId    = $cfg.gateway_id
$gatewayPort  = [int]$cfg.gateway_port
$cloudApiUrl  = $cfg.cloud_api_url
if (-not $vehicleId)   { $vehicleId = "VEH-001" }
if (-not $gatewayId)   { $gatewayId = "GW-001" }
if (-not $gatewayPort) { $gatewayPort = 18200 }
if (-not $cloudApiUrl) { $cloudApiUrl = "http://127.0.0.1:8001" }
$simulatorPort = $gatewayPort + 200

Write-Step "vehicle_id=$vehicleId  gateway_id=$gatewayId  gateway_port=$gatewayPort  simulator_port=$simulatorPort"
Write-Step "cloud_api_url=$cloudApiUrl"

# --- Runtime directories ---
$runtimeRoot    = Join-Path $pkgRoot "runtime"
$identityDir    = Join-Path $runtimeRoot "identity"
$otaDir         = Join-Path $runtimeRoot "ota_cache"
$evidenceDir    = Join-Path $runtimeRoot "evidence"
$vehicleStateDir= Join-Path $runtimeRoot "vehicle_state"
$logsDir        = Join-Path $runtimeRoot "logs"
foreach ($d in @($identityDir, $otaDir, $evidenceDir, $vehicleStateDir, $logsDir)) {
    if (-not (Test-Path $d)) { New-Item -ItemType Directory -Path $d -Force | Out-Null }
}

$profilePath     = Join-Path $identityDir "profile.json"
$privateKeyPath  = Join-Path $identityDir "gateway.key"
$fingerprintPath = Join-Path $identityDir "fingerprint.txt"

if (-not (Test-Path $profilePath)) {
    $profile = [ordered]@{
        vehicle_id    = $vehicleId
        gateway_id    = $gatewayId
        instance_id   = "001"
        cloud_api_url = $cloudApiUrl
        gateway_port  = $gatewayPort
        created_at    = (Get-Date).ToString("o")
    }
    $profile | ConvertTo-Json -Depth 5 | Set-Content -Path $profilePath -Encoding UTF8
}

# --- Environment ---
$env:AEGIS_GATEWAY_ID               = $gatewayId
$env:AEGIS_GATEWAY_PROFILE_PATH     = $profilePath
$env:AEGIS_GATEWAY_PRIVATE_KEY_PATH = $privateKeyPath
$env:AEGIS_GATEWAY_RUNTIME_DIR      = $runtimeRoot
$env:AEGIS_GATEWAY_OTA_RUNTIME_DIR  = $otaDir
$env:AEGIS_GATEWAY_EVIDENCE_DIR     = $evidenceDir
$env:AEGIS_GATEWAY_URL              = "http://127.0.0.1:$gatewayPort"
$env:AEGIS_CLOUD_API_URL            = $cloudApiUrl
$env:AEGIS_VEHICLE_ID               = $vehicleId
$env:AEGIS_CLOUD_BASE_URL           = $cloudApiUrl
$env:AEGIS_GATEWAY_PORT             = "$gatewayPort"
$env:AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL = "http://127.0.0.1:$simulatorPort"
$env:AEGIS_SIMULATOR_URL            = "http://127.0.0.1:$simulatorPort"

# Add bundled qt\ and bin\ to PATH (so Qt DLLs & exes resolve)
$env:Path = "$(Join-Path $pkgRoot 'qt');$(Join-Path $pkgRoot 'bin');$env:Path"

# --- Track child processes ---
$script:childProcesses = @()
$script:cleanupDone = $false
function Invoke-Cleanup {
    if ($script:cleanupDone) { return }
    $script:cleanupDone = $true
    Write-Step "Cleaning up child processes..."
    foreach ($p in $script:childProcesses) {
        if ($p -and -not $p.HasExited) {
            try { Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue } catch {}
        }
    }
    Write-Step "Cleanup complete."
}
$null = Register-EngineEvent -SourceIdentifier PowerShell.Exiting -Action { Invoke-Cleanup } -ErrorAction SilentlyContinue

# --- Start Gateway ---
$gatewayExe = Join-Path $pkgRoot "bin\aegisdrive-gateway.exe"
if (-not (Test-Path $gatewayExe)) {
    Write-Err2 "Gateway executable not found: $gatewayExe"
    exit 1
}
# Free the gateway port if occupied
$occ = Get-NetTCPConnection -LocalPort $gatewayPort -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($occ) { Stop-Process -Id $occ.OwningProcess -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 1 }

$ts = Get-Date -Format "yyyyMMdd_HHmmss"
$gwOut = Join-Path $logsDir "gateway_stdout_${ts}.log"
$gwErr = Join-Path $logsDir "gateway_stderr_${ts}.log"
Write-Step "Starting Gateway on port $gatewayPort ..."
$gwProc = Start-Process -FilePath $gatewayExe -PassThru -WindowStyle Hidden -WorkingDirectory $runtimeRoot -RedirectStandardOutput $gwOut -RedirectStandardError $gwErr
$script:childProcesses += $gwProc
Write-Ok "Gateway PID: $($gwProc.Id)"

# Wait for Gateway /health
$gwHealthy = $false
for ($i = 1; $i -le 10; $i++) {
    if ($gwProc.HasExited) { Write-Err2 "Gateway exited early (code $($gwProc.ExitCode)). See $gwErr"; Invoke-Cleanup; exit 1 }
    try {
        $r = Invoke-WebRequest -Uri "http://127.0.0.1:$gatewayPort/gateway/health" -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
        if ($r.StatusCode -eq 200) { $gwHealthy = $true; Write-Ok "Gateway healthy (attempt $i/10)"; break }
    } catch { Write-Warn2 "Gateway health $i/10 failed: $($_.Exception.Message)" }
    Start-Sleep -Seconds 1
}
if (-not $gwHealthy) { Write-Err2 "Gateway did not become healthy."; Invoke-Cleanup; exit 1 }

# --- Check Cloud API connectivity ---
try {
    $cloudResp = Invoke-WebRequest -Uri "$cloudApiUrl/health" -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
    Write-Ok "Cloud API reachable (status $($cloudResp.StatusCode))."
} catch {
    Write-Warn2 "Cloud API not reachable at $cloudApiUrl (gateway will run in degraded/local mode)."
}

# --- Start Protocol Simulator ---
$protoScript = Join-Path $pkgRoot "bin\aegisdrive-protocol-sim.ps1"
if (Test-Path $protoScript) {
    $simOcc = Get-NetTCPConnection -LocalPort $simulatorPort -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
    if ($simOcc) { Stop-Process -Id $simOcc.OwningProcess -Force -ErrorAction SilentlyContinue; Start-Sleep -Seconds 1 }
    $simOut = Join-Path $logsDir "simulator_stdout_${ts}.log"
    $simErr = Join-Path $logsDir "simulator_stderr_${ts}.log"
    Write-Step "Starting Protocol Simulator on port $simulatorPort ..."
    $simProc = Start-Process -FilePath "powershell.exe" -ArgumentList @("-NoProfile","-ExecutionPolicy","Bypass","-File","`"$protoScript`"","-Port","$simulatorPort","-GatewayUrl","http://127.0.0.1:$gatewayPort") -PassThru -WindowStyle Hidden -RedirectStandardOutput $simOut -RedirectStandardError $simErr
    $script:childProcesses += $simProc
    Write-Ok "Protocol Simulator PID: $($simProc.Id)"
    # Brief health poll
    for ($i = 1; $i -le 10; $i++) {
        try {
            $r = Invoke-WebRequest -Uri "http://127.0.0.1:$simulatorPort/simulator/health" -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
            if ($r.StatusCode -eq 200) { Write-Ok "Simulator healthy (attempt $i/10)"; break }
        } catch { Start-Sleep -Seconds 1 }
    }
} else {
    Write-Warn2 "Protocol simulator script not found at $protoScript — skipping simulator."
}

# --- Start Qt Cockpit ---
$qtExe = Join-Path $pkgRoot "bin\aegisdrive-qt-cockpit.exe"
if (Test-Path $qtExe) {
    Write-Step "Starting Qt Cockpit ..."
    $qtProc = Start-Process -FilePath $qtExe -PassThru -WorkingDirectory (Join-Path $pkgRoot "bin")
    $script:childProcesses += $qtProc
    Write-Ok "Qt Cockpit PID: $($qtProc.Id)"
} else {
    Write-Warn2 "Qt cockpit executable not found at $qtExe — skipping cockpit UI."
    $qtProc = $null
}

# --- Gather identity info ---
$fingerprint = ""
$enrollmentStatus = "UNKNOWN"
try {
    $pr = Invoke-RestMethod -Uri "http://127.0.0.1:$gatewayPort/gateway/profile" -Method Get -TimeoutSec 5 -ErrorAction Stop
    $fingerprint = $pr.public_key_fingerprint
    if (-not $fingerprint) { $fingerprint = $pr.fingerprint }
    $enrollmentStatus = $pr.binding_status
    if (-not $enrollmentStatus) { $enrollmentStatus = $pr.profile_sync_status }
} catch {}
if ($fingerprint -and -not (Test-Path $fingerprintPath)) {
    Set-Content -Path $fingerprintPath -Value $fingerprint -Encoding UTF8 -ErrorAction SilentlyContinue
}

Write-Host ""
Write-Host "============================================================" -ForegroundColor Green
Write-Host " AegisDrive Vehicle Simulator RUNNING" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Green
Write-Host ("  Vehicle ID        : {0}" -f $vehicleId)
Write-Host ("  Gateway ID        : {0}" -f $gatewayId)
Write-Host ("  Gateway Port      : {0}" -f $gatewayPort)
Write-Host ("  Simulator Port    : {0}" -f $simulatorPort)
Write-Host ("  Cloud API URL     : {0}" -f $cloudApiUrl)
Write-Host ("  Profile Path      : {0}" -f $profilePath)
Write-Host ("  Fingerprint       : {0}" -f $(if ($fingerprint) { $fingerprint } else { "(pending)" }))
Write-Host ("  Enrollment Status : {0}" -f $(if ($enrollmentStatus) { $enrollmentStatus } else { "UNKNOWN" }))
Write-Host "------------------------------------------------------------" -ForegroundColor Green
Write-Host " OTA cache dir  : runtime\ota_cache\" -ForegroundColor Gray
Write-Host " Evidence dir   : runtime\evidence\ (look for *.jsonl)" -ForegroundColor Gray
Write-Host " Logs dir       : runtime\logs\" -ForegroundColor Gray
Write-Host " Press Ctrl+C to stop all processes and exit." -ForegroundColor Yellow
Write-Host "============================================================" -ForegroundColor Green
Write-Host ""

# --- Wait for exit ---
try {
    if ($qtProc) {
        while (-not $qtProc.HasExited) { Start-Sleep -Seconds 1 }
    } else {
        # No UI to keep us alive; wait on gateway instead
        while (-not $gwProc.HasExited) { Start-Sleep -Seconds 1 }
    }
} finally {
    Invoke-Cleanup
}
'@
Set-Content -Path $launcherPs1Path -Value $launcherPs1 -Encoding UTF8
Write-Ok "Main launcher created: AegisDriveVehicleSimulator.ps1"

# .bat shim that double-clicks into the launcher
$launcherBatPath = Join-Path $PackageRoot "AegisDriveVehicleSimulator.bat"
$launcherBat = @'
@echo off
REM AegisDrive Vehicle Simulator one-click launcher (Windows)
setlocal
cd /d "%~dp0"
powershell.exe -NoProfile -ExecutionPolicy Bypass -NoExit -File "%~dp0AegisDriveVehicleSimulator.ps1" %*
endlocal
'@
Set-Content -Path $launcherBatPath -Value $launcherBat -Encoding ASCII
Write-Ok "Launcher batch shim created: AegisDriveVehicleSimulator.bat"

# A tiny EXE-named marker is not a real executable; we ship the .bat as the
# double-click entry point (this is safer than a renamed PowerShell script
# and avoids Windows SmartScreen flags on a renamed .exe). We still create a
# short pointer file documenting this.
$exeNotePath = Join-Path $PackageRoot "AegisDriveVehicleSimulator.exe.txt"
Set-Content -Path $exeNotePath -Value "Double-click AegisDriveVehicleSimulator.bat to launch." -Encoding ASCII

# ---------------------------------------------------------------------------
# 8. Create README_运行说明.txt (Chinese)
# ---------------------------------------------------------------------------
$readmePath = Join-Path $PackageRoot "README_运行说明.txt"
$readme = @'
================================================================
  AegisDrive Vehicle Simulator  一键运行包 (Windows x64)
================================================================

【一、系统要求】
  - Windows 10/11 (x64)
  - Python 3.9+ （需安装 fastapi、uvicorn；命令：pip install fastapi uvicorn）
  - Qt 6.x 运行时（已内置在 qt\ 目录；如缺失请安装 Qt 6.11.1 mingw_64）
  - MinGW 运行库（已内置在 bin\ 目录；libgcc_s_seh-1.dll / libstdc++-6.dll / libwinpthread-1.dll）
  - 可选：AegisDrive Cloud API 服务（默认地址 http://127.0.0.1:8080，
    若未启动，Gateway 将以本地/降级模式运行）

【二、目录结构】
  AegisDriveVehicleSimulator\
    AegisDriveVehicleSimulator.bat   <- 双击启动入口
    AegisDriveVehicleSimulator.ps1   <- 启动器主脚本
    bin\
        aegisdrive-gateway.exe       <- C++ 网关
        aegisdrive-qt-cockpit.exe    <- Qt 座舱 UI（如已构建）
        aegisdrive-protocol-sim.ps1  <- 车辆/协议模拟器脚本
        aegisdrive-protocol-sim.cmd  <- 模拟器命令行入口
        libgcc_s_seh-1.dll ...       <- MinGW 运行库
    config\
        vehicle.local.json           <- 车辆默认配置（vehicle_id / gateway_id / 端口）
        gateway.local.json           <- 网关默认配置（日志级别 / profile TTL）
        cloud.local.json             <- 云端 API 默认配置
    runtime\
        identity\                    <- 首次运行时生成 profile.json / gateway.key / fingerprint.txt
        ota_cache\                   <- OTA 下载与缓存（安装后在此验证）
        evidence\                    <- 证据事件（.jsonl 文件）
        vehicle_state\               <- 车辆状态持久化
        logs\                        <- 运行日志
    qt\                              <- Qt 运行时 DLL 及插件
    gateway\                         <- 网关部署配置
    protocol\                        <- 协议模拟器配置
    simulator-src\                   <- 车辆模拟器源码（Python）
    run_qt_cockpit_instance.ps1      <- 单实例启动器（高级用法）

【三、如何运行】
  方式 A（推荐，双击）：
     直接双击 AegisDriveVehicleSimulator.bat
  方式 B（命令行）：
     在 PowerShell 中执行：
       cd <解压目录>
       .\AegisDriveVehicleSimulator.ps1
  方式 C（自定义配置）：
     先编辑 config\vehicle.local.json 修改 vehicle_id / gateway_id / 端口，
     再运行启动器。

  启动成功后，控制台会显示：
    - Vehicle ID / Gateway ID
    - Gateway Port / Simulator Port
    - Fingerprint（指纹，每次首启自动生成）
    - Enrollment Status（注册状态）
  并自动打开 Qt 座舱窗口。

【四、验证 OTA 缓存】
  1. 通过座舱 UI 或 API 触发一次 OTA 安装：
       POST http://127.0.0.1:8200/gateway/ota/install
  2. 安装完成后，检查 runtime\ota_cache\ 目录：
       - 应出现下载的固件包 / 分片文件
       - 应出现 latest_install.json（包含 manifest_hash / package_hash / merkle_root）
  3. 如需回滚：POST http://127.0.0.1:8200/gateway/ota/rollback

【五、验证 Evidence（证据）】
  1. 触发任意决策（数字钥匙 / V2X / OTA），网关会自动写入证据。
  2. 检查 runtime\evidence\ 目录：
       - 应出现 *.jsonl 文件（按事件追加写入）
       - 每行一个 JSON 证据对象，包含 event_type / decision / hash_chain 等
  3. 也可通过 API 拉取：
       GET http://127.0.0.1:8200/gateway/evidence  （如已实现）

【六、运行多个实例（身份隔离）】
  本包附带 run_qt_cockpit_instance.ps1，可单独启动一个隔离实例：
    .\run_qt_cockpit_instance.ps1 `
        -InstanceId 002 `
        -VehicleId VEH-002 `
        -GatewayId GW-002 `
        -GatewayPort 8300 `
        -RuntimeRoot .\runtime
  每个实例拥有独立的：
    - runtime\vehicles\<VehicleId>\identity\profile.json
    - runtime\vehicles\<VehicleId>\identity\gateway.key
    - runtime\vehicles\<VehicleId>\identity\fingerprint.txt
  不同实例的 fingerprint 应互不相同（即“身份隔离”）。
  如需同时启动多实例，可在项目根目录运行：
    scripts\run_multi_qt_cockpits.ps1 `
        -Instances "VEH-001:GW-001:8200,VEH-002:GW-002:8300"

【七、停止服务】
  - 在启动器窗口中按 Ctrl+C，或直接关闭窗口，
    启动器会自动清理 Gateway / 模拟器 / Qt 进程。

【八、常见问题】
  - Qt 座舱打不开：检查 qt\ 目录是否存在 DLL；或安装 Qt 6.11.1 mingw_64。
  - Gateway 端口被占用：修改 config\vehicle.local.json 的 gateway_port。
  - Cloud API 不可达：启动器会以“降级模式”继续运行，证据仍写入本地。
  - 指纹未生成：首次启动后稍等几秒，再次查询 /gateway/profile 即可。

================================================================
  AegisDrive Project
================================================================
'@
Set-Content -Path $readmePath -Value $readme -Encoding UTF8
Write-Ok "README_运行说明.txt created."

# ---------------------------------------------------------------------------
# 9. Write a top-level package manifest
# ---------------------------------------------------------------------------
$manifest = [ordered]@{
    package        = "AegisDriveVehicleSimulator"
    version        = "1.0.0"
    platform       = "windows-x64"
    generated_at   = (Get-Date).ToString("o")
    components     = @("gateway-cpp", "vehicle-simulator", "qt-cockpit")
    entrypoint     = "AegisDriveVehicleSimulator.bat"
    config_dir     = "config"
    runtime_dir    = "runtime"
    include_symbols= $IncludeSymbols.IsPresent
}
$manifest | ConvertTo-Json -Depth 5 | Set-Content -Path (Join-Path $PackageRoot "package.json") -Encoding UTF8

# ---------------------------------------------------------------------------
# 10. Zip the entire package directory
# ---------------------------------------------------------------------------
Write-Step "Creating zip archive: $ZipPath"
if (Test-Path $ZipPath) {
    Remove-Item -Path $ZipPath -Force
}

$zip = [System.IO.Compression.ZipFile]::Open($ZipPath, [System.IO.Compression.ZipArchiveMode]::Create)
try {
    $files = Get-ChildItem -Path $PackageRoot -Recurse -File
    $pkgParent = Split-Path -Parent $PackageRoot
    foreach ($f in $files) {
        # Relative path inside the zip preserves the AegisDriveVehicleSimulator\ root
        $relative = $f.FullName.Substring($pkgParent.Length + 1) -replace '\\', '/'
        [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $f.FullName, $relative) | Out-Null
    }
} finally {
    $zip.Dispose()
}
$zipItem = Get-Item -Path $ZipPath
Write-Ok "Zip created: $($zipItem.FullName) ($([math]::Round($zipItem.Length / 1MB, 2)) MB)"

# ---------------------------------------------------------------------------
# 11. Final report
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "============================================================" -ForegroundColor Green
Write-Host " Packaging complete" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Green
Write-Host ("  Package dir : {0}" -f $PackageRoot)
Write-Host ("  Zip archive : {0}" -f $ZipPath)
Write-Host ("  Zip size    : {0} MB" -f [math]::Round($zipItem.Length / 1MB, 2))
Write-Host "------------------------------------------------------------" -ForegroundColor Green
Write-Host " Contents:"
Write-Host "   - AegisDriveVehicleSimulator.bat  (double-click entry)"
Write-Host "   - AegisDriveVehicleSimulator.ps1  (launcher)"
Write-Host "   - bin\aegisdrive-gateway.exe"
if ($qtExe) { Write-Host "   - bin\aegisdrive-qt-cockpit.exe" }
Write-Host "   - bin\aegisdrive-protocol-sim.ps1 / .cmd"
Write-Host "   - config\*.local.json"
Write-Host "   - runtime\ (identity / ota_cache / evidence / vehicle_state / logs)"
Write-Host "   - qt\ (Qt runtime DLLs)"
Write-Host "   - simulator-src\ (Python vehicle simulator source)"
Write-Host "   - README_运行说明.txt"
Write-Host "============================================================" -ForegroundColor Green
