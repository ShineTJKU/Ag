param(
    [int]$Port = 18400,
    [string]$GatewayBaseUrl = "http://127.0.0.1:18200"
)

$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$simAppDir = Join-Path $root "cockpit-runtime\vehicle-simulator"
$logDir = Join-Path $root "logs"

# Ensure log directory exists
if (-not (Test-Path $logDir)) {
    New-Item -ItemType Directory -Path $logDir -Force | Out-Null
}

$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$logFile = Join-Path $logDir "simulator_${timestamp}.log"

function Write-Log {
    param([string]$Message)
    $line = "[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] $Message"
    Write-Host $line
    Add-Content -Path $logFile -Value $line
}

Write-Log "=== AegisDrive Vehicle Simulator Startup ==="
Write-Log "Start Time : $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"

# Step 1: Kill old python/uvicorn processes on port 8400
Write-Log "Stopping old processes on port $Port ..."

# Kill processes by port
$portOccupants = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($portOccupants) {
    $portOccupants | ForEach-Object {
        $pidOnPort = $_.OwningProcess
        Write-Log "Killing process PID $pidOnPort on port $Port"
        Stop-Process -Id $pidOnPort -Force -ErrorAction SilentlyContinue
    }
    Start-Sleep -Seconds 2
} else {
    Write-Log "No process found listening on port $Port."
}

# Also kill any previous python processes that might be running uvicorn for the simulator
$oldPythonProcs = Get-Process -Name "python" -ErrorAction SilentlyContinue
if ($oldPythonProcs) {
    $oldPythonProcs | ForEach-Object {
        try {
            $cmdLine = (Get-WmiObject Win32_Process -Filter "ProcessId = $($_.Id)").CommandLine
            if ($cmdLine -match "uvicorn|vehicle.simulator|src\.main") {
                Write-Log "Killing Python/uvicorn process $($_.Id) (simulator)"
                Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
            }
        } catch {
            # Cannot read command line for some processes, skip
        }
    }
}

Write-Log "Old simulator processes cleared."

# Step 2: Verify port is free
Write-Log "Checking port $Port ..."
$retryPortCheck = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
if ($retryPortCheck) {
    $msg = "ERROR: Port $Port is still occupied after kill attempt. Aborting."
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}
Write-Log "Port $Port is free."

# Step 3: Set PYTHONPATH
$pythonPath = $root
[Environment]::SetEnvironmentVariable("PYTHONPATH", $pythonPath, "Process")
Write-Log "PYTHONPATH = $pythonPath"

# Step 4: Set Gateway base URL for the simulator
[Environment]::SetEnvironmentVariable("AEGIS_GATEWAY_URL", $GatewayBaseUrl, "Process")
Write-Log "AEGIS_GATEWAY_URL = $GatewayBaseUrl"

# Step 5: Find Python executable (prefer venv)
$venvPython = Join-Path $simAppDir ".venv\Scripts\python.exe"
if (Test-Path $venvPython) {
    $pythonExe = $venvPython
    Write-Log "Using venv Python: $pythonExe"
} else {
    $pythonExe = "python"
    Write-Log "WARNING: venv not found, using global python: $pythonExe"
}

# Step 6: Verify simulator source exists
$mainPy = Join-Path $simAppDir "src\main.py"
if (-not (Test-Path $mainPy)) {
    $msg = "ERROR: Simulator source not found at: $mainPy"
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}
Write-Log "Simulator source: $mainPy"

# Step 7: Verify uvicorn is available
$uvicornCheck = & $pythonExe -c "import uvicorn; print(uvicorn.__version__)" 2>&1
if ($LASTEXITCODE -ne 0) {
    $msg = "ERROR: uvicorn is not available in $pythonExe. Install it with: pip install uvicorn"
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}
Write-Log "uvicorn version: $($uvicornCheck -replace '\s+', ' ')"

# Step 8: Start simulator process
Write-Log "Starting simulator from directory: $simAppDir"
Write-Log "Command: $pythonExe -m uvicorn src.main:app --host 127.0.0.1 --port $Port --log-level warning"

$proc = Start-Process -FilePath $pythonExe -ArgumentList "-m", "uvicorn", "src.main:app", "--host", "127.0.0.1", "--port", $Port, "--log-level", "warning" -PassThru -WindowStyle Hidden -WorkingDirectory $simAppDir -RedirectStandardOutput (Join-Path $logDir "simulator_stdout_${timestamp}.log") -RedirectStandardError (Join-Path $logDir "simulator_stderr_${timestamp}.log")

$simPid = $proc.Id
Write-Log "Simulator PID : $simPid"
Write-Log "Simulator Port: $Port"
Write-Log "Log File      : $logFile"

Start-Sleep -Seconds 2

# Verify process is still running
if ($proc.HasExited) {
    $msg = "ERROR: Simulator process exited immediately with code $($proc.ExitCode)."
    Write-Log $msg
    Write-Host $msg -ForegroundColor Red
    exit 1
}

# Step 8: Health check polling
$healthUrl = "http://127.0.0.1:${Port}/simulator/health"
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

# Step 9: Final result
if ($healthy) {
    $msg = @"
=== Simulator STARTED SUCCESSFULLY ===
  PID            : $simPid
  Port           : $Port
  Gateway URL    : $GatewayBaseUrl
  Log File       : $logFile
======================================
"@
    Write-Host $msg -ForegroundColor Green
    Write-Log $msg
} else {
    $msg = @"
=== Simulator FAILED TO START ===
  PID        : $simPid
  Port       : $Port
  Log File   : $logFile
  Health URL : $healthUrl
  All $maxRetries health checks failed.
================================
"@
    Write-Host $msg -ForegroundColor Red
    Write-Log $msg
    exit 1
}
