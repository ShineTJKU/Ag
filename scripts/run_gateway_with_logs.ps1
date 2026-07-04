param(
    [int]$Port = 8200,
    [string]$CloudBaseUrl = "http://127.0.0.1:8000",
    [string]$SimulatorUrl = "http://127.0.0.1:8400"
)

$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$gatewayExe = Join-Path $root "apps\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe"
$profilePath = Join-Path $root "configs\deployment\cloud_profile.json"
$logDir = Join-Path $root "logs"

# Ensure log directory exists
if (-not (Test-Path $logDir)) {
    New-Item -ItemType Directory -Path $logDir -Force | Out-Null
}

$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$logFile = Join-Path $logDir "gateway_${timestamp}.log"

function Write-Log {
    param([string]$Message)
    $line = "[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] $Message"
    Write-Host $line
    Add-Content -Path $logFile -Value $line
}

Write-Log "=== AegisDrive Gateway Startup ==="
Write-Log "Start Time : $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"

# Step 1: Kill old gateway processes
Write-Log "Stopping existing aegisdrive_gateway processes..."
$oldProcs = Get-Process -Name "aegisdrive_gateway" -ErrorAction SilentlyContinue
if ($oldProcs) {
    $oldProcs | ForEach-Object {
        Write-Log "Killing process $($_.Id) ($($_.ProcessName))"
        Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
    }
    Start-Sleep -Seconds 1
}
Write-Log "Old gateway processes cleared."

# Step 2: Ensure port 8200 is free
Write-Log "Checking port $Port ..."
$portOccupant = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($portOccupant) {
    $pidOnPort = $portOccupant.OwningProcess
    Write-Log "Port $Port is occupied by PID $pidOnPort. Attempting to free..."
    Stop-Process -Id $pidOnPort -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 2
    $retryCheck = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
    if ($retryCheck) {
        $msg = "ERROR: Port $Port is still occupied after kill attempt. Aborting."
        Write-Log $msg
        Write-Host $msg -ForegroundColor Red
        exit 1
    }
    Write-Log "Port $Port freed."
} else {
    Write-Log "Port $Port is free."
}

# Step 3: Build environment argument string for cmd.exe (avoids PowerShell Start-Process Path/PATH bug)
$envArgs = @(
    "AEGIS_GATEWAY_RUNTIME_PROFILE_PATH=$profilePath",
    "AEGIS_GATEWAY_BINDING_MODE=CLOUD_API",
    "AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL=$SimulatorUrl",
    "AEGIS_CLOUD_BASE_URL=$CloudBaseUrl"
) -join " "

# Step 4: Verify gateway executable exists
if (-not (Test-Path $gatewayExe)) {
    $msg = "ERROR: Gateway executable not found at: $gatewayExe"
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}
Write-Log "Gateway executable: $gatewayExe"

# Step 5: Start gateway process via Python subprocess (avoids Start-Process Path/PATH bug)
Write-Log "Starting gateway process via Python subprocess..."
$stdoutLog = Join-Path $logDir "gateway_stdout_${timestamp}.log"
$stderrLog = Join-Path $logDir "gateway_stderr_${timestamp}.log"

$pythonExe = "C:\Users\29170\.workbuddy\binaries\python\versions\3.13.12\python.exe"
$starterPy = Join-Path $PSScriptRoot "start_gateway.py"
if (-not (Test-Path $pythonExe)) {
    $pythonExe = "python"
}

$pyEnv = @{
    AEGIS_CLOUD_BASE_URL = $CloudBaseUrl
    AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL = $SimulatorUrl
}
$envBlock = ""
foreach ($key in $pyEnv.Keys) {
    $envBlock += "`$env:$key = '$($pyEnv[$key])'; "
}

# Use direct process start with explicit environment
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $pythonExe
$psi.Arguments = "`"$starterPy`""
$psi.UseShellExecute = $false
$psi.WorkingDirectory = $root
$psi.EnvironmentVariables["AEGIS_CLOUD_BASE_URL"] = $CloudBaseUrl
$psi.EnvironmentVariables["AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL"] = $SimulatorUrl
$psi.CreateNoWindow = $true

$proc = [System.Diagnostics.Process]::Start($psi)
$gatewayPid = $proc.Id
Write-Log "CMD: $pythonExe $starterPy"
Write-Log "Gateway PID  : $gatewayPid"
Write-Log "Gateway Port : $Port"
Write-Log "Log File     : $logFile"

Start-Sleep -Seconds 2

# Verify process is still running
if ($proc.HasExited) {
    $msg = "ERROR: Gateway process exited immediately with code $($proc.ExitCode)."
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}

# Step 6: Health check polling
$healthUrl = "http://127.0.0.1:${Port}/gateway/health"
Write-Log "Polling health endpoint: $healthUrl"

$maxRetries = 10
$healthy = $false
for ($i = 1; $i -le $maxRetries; $i++) {
    try {
        $resp = Invoke-WebRequest -Uri $healthUrl -UseBasicParsing -TimeoutSec 3
        if ($resp.StatusCode -eq 200) {
            $healthy = $true
            Write-Log "Health check OK (attempt $i/$maxRetries, status=$($resp.StatusCode))"
            break
        }
        Write-Log "Health check returned status $($resp.StatusCode) (attempt $i/$maxRetries)"
    } catch {
        Write-Log "Health check failed (attempt $i/$maxRetries): $($_.Exception.Message)"
    }
    if ($i -lt $maxRetries) {
        Start-Sleep -Seconds 1
    }
}

# Step 7: Profile source check
$profileSource = "UNKNOWN"
if ($healthy) {
    try {
        $profileResp = Invoke-RestMethod -Uri "http://127.0.0.1:${Port}/gateway/profile" -Method Post -Body "{}" -ContentType "application/json" -TimeoutSec 5
        $profileSource = $profileResp.profile_source
        Write-Log "Profile Source: $profileSource"
    } catch {
        Write-Log "Could not query profile source: $($_.Exception.Message)"
    }
}

# Step 8: Final result
if ($healthy) {
    $msg = @"
=== Gateway STARTED SUCCESSFULLY ===
  PID            : $gatewayPid
  Port           : $Port
  Profile Source : $profileSource
  Log File       : $logFile
===================================
"@
    Write-Host $msg -ForegroundColor Green
    Write-Log $msg
} else {
    $msg = @"
=== Gateway FAILED TO START ===
  PID       : $gatewayPid
  Port      : $Port
  Log File  : $logFile
  Health URL: $healthUrl
  All $maxRetries health checks failed.
===============================
"@
    Write-Host $msg -ForegroundColor Red
    Write-Log $msg
    exit 1
}
