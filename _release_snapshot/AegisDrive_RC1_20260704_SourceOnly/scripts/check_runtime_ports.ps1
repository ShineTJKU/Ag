$ErrorActionPreference = "Continue"
$ProgressPreference = "SilentlyContinue"

$root = if ($PSScriptRoot) { Resolve-Path (Join-Path $PSScriptRoot "..") } else { Get-Location }

Write-Host ""
Write-Host "==============================================" -ForegroundColor Cyan
Write-Host "  AegisDrive Runtime Port & Service Check"
Write-Host "  Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
Write-Host "==============================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Docker Containers
# ---------------------------------------------------------------------------
Write-Host "--- Docker Containers ---" -ForegroundColor Yellow

$dockerAvailable = $false
try {
    $null = docker ps -a 2>$null
    if ($LASTEXITCODE -eq 0) {
        $dockerAvailable = $true
        Write-Host ""
        docker ps -a --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>$null | Write-Host
    } else {
        Write-Host "  Docker not available (exit code: $LASTEXITCODE)" -ForegroundColor DarkGray
    }
} catch {
    Write-Host "  Docker not available" -ForegroundColor DarkGray
}

Write-Host ""

# ---------------------------------------------------------------------------
# Service definitions
# ---------------------------------------------------------------------------
$services = @(
    @{
        Name        = "Cloud Backend"
        Port        = 8000
        ProcNames   = @("python", "uvicorn", "cloud-api")
        HealthPath  = "/health"
        Description = "AegisDrive Cloud API (Go/Python)"
    },
    @{
        Name        = "Gateway"
        Port        = 8200
        ProcNames   = @("aegisdrive_gateway")
        HealthPath  = "/gateway/health"
        Description = "AegisDrive Edge Gateway (C++)"
    },
    @{
        Name        = "Simulator"
        Port        = 8400
        ProcNames   = @("python", "uvicorn")
        HealthPath  = "/simulator/health"
        Description = "Vehicle Simulator"
    },
    @{
        Name        = "Besu Chain"
        Port        = 8545
        ProcNames   = @("java", "besu")
        HealthPath  = $null
        Description = "Hyperledger Besu RPC"
    }
)

# ---------------------------------------------------------------------------
# Collect data for each service
# ---------------------------------------------------------------------------
$results = @()

foreach ($svc in $services) {
    $svcName   = $svc.Name
    $svcPort   = $svc.Port
    $healthPath = $svc.HealthPath
    $procNames  = $svc.ProcNames

    # --- Port check ---
    $portStatus = "CLOSED"
    $portPid    = $null
    try {
        $conns = Get-NetTCPConnection -LocalPort $svcPort -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
        if ($conns) {
            $portStatus = "LISTEN"
            $portPid = ($conns | Select-Object -First 1).OwningProcess
        }
    } catch {
        $portStatus = "ERROR"
    }

    # --- Process check ---
    $procInfo = "-"
    if ($portPid) {
        try {
            $procObj = Get-Process -Id $portPid -ErrorAction SilentlyContinue
            if ($procObj) {
                $procInfo = "$($procObj.ProcessName) (PID $portPid)"
            } else {
                $procInfo = "PID $portPid (terminated)"
            }
        } catch {
            $procInfo = "PID $portPid (access denied)"
        }
    } else {
        # Try to find matching process even if port is not listening
        foreach ($pname in $procNames) {
            try {
                $found = Get-Process -Name $pname -ErrorAction SilentlyContinue | Select-Object -First 1
                if ($found) {
                    $procInfo = "$($found.ProcessName) (PID $($found.Id))"
                    break
                }
            } catch { }
        }
    }

    # --- HTTP Health check ---
    $httpStatus = "-"
    $latencyMs  = "-"
    if ($healthPath -and $portStatus -eq "LISTEN") {
        $healthUrl = "http://127.0.0.1:${svcPort}${healthPath}"
        try {
            $sw = [System.Diagnostics.Stopwatch]::StartNew()
            $resp = Invoke-WebRequest -Uri $healthUrl -UseBasicParsing -TimeoutSec 5
            $sw.Stop()
            $latencyMs = "$($sw.ElapsedMilliseconds)ms"
            $httpStatus = if ($resp.StatusCode -eq 200) { "200 OK" } else { $resp.StatusCode.ToString() }
        } catch {
            $httpStatus = "FAIL ($($_.Exception.Response.StatusCode.value__))"
            if (-not $httpStatus -match "\d+") { $httpStatus = "UNREACHABLE" }
        }
    } elseif (-not $healthPath) {
        # Besu - use JSON-RPC check
        if ($portStatus -eq "LISTEN") {
            try {
                $sw = [System.Diagnostics.Stopwatch]::StartNew()
                $body = '{"jsonrpc":"2.0","method":"net_version","params":[],"id":1}'
                $resp = Invoke-RestMethod -Uri "http://127.0.0.1:${svcPort}" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5
                $sw.Stop()
                $latencyMs = "$($sw.ElapsedMilliseconds)ms"
                $httpStatus = "200 OK"
            } catch {
                $httpStatus = "FAIL"
            }
        }
    }

    # --- Overall status ---
    if ($httpStatus -eq "200 OK") {
        $overall = "HEALTHY"
    } elseif ($portStatus -eq "LISTEN") {
        $overall = "DEGRADED"
    } elseif ($procInfo -ne "-") {
        $overall = "NO_PORT"
    } else {
        $overall = "DOWN"
    }

    $results += [PSCustomObject]@{
        Service  = $svcName
        Port     = $svcPort
        Process  = $procInfo
        HTTP     = $httpStatus
        Latency  = $latencyMs
        Status   = $overall
    }
}

# ---------------------------------------------------------------------------
# Gateway profile_source check (G5 precondition)
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "--- Gateway Profile Source (G5 Precondition) ---" -ForegroundColor Yellow

$gwProfileSource = "UNKNOWN"
$gwProfileOk = $false
try {
    $gwProfileResp = Invoke-RestMethod -Uri "http://127.0.0.1:8200/gateway/profile" `
        -Method Get -TimeoutSec 5 -ErrorAction Stop
    $gwProfileSource = if ($gwProfileResp.profile_source) { $gwProfileResp.profile_source } else { "UNKNOWN" }
    $gwProfileOk = $gwProfileSource -eq "CLOUD_API"
    $gwBinding = if ($gwProfileResp.binding_status) { $gwProfileResp.binding_status } else { "?" }
    $gwGrantCount = if ($gwProfileResp.active_grants) { (@($gwProfileResp.active_grants)).Count } else { 0 }

    Write-Host "  profile_source   : $gwProfileSource" `
        -ForegroundColor $(if ($gwProfileOk) { "Green" } else { "Red" })
    Write-Host "  binding_status   : $gwBinding"
    Write-Host "  active_grants    : $gwGrantCount"
    if (-not $gwProfileOk) {
        Write-Host "  WARNING: Gateway profile_source is NOT CLOUD_API." -ForegroundColor Red
        Write-Host "  G5 compliance requires profile_source = CLOUD_API." -ForegroundColor Red
        Write-Host "  Restart gateway with: AEGIS_CLOUD_BASE_URL=http://127.0.0.1:8000" -ForegroundColor Yellow
    }
} catch {
    Write-Host "  Could not query /gateway/profile : $($_.Exception.Message)" -ForegroundColor DarkGray
}

Write-Host ""

# ---------------------------------------------------------------------------
# Output table
# ---------------------------------------------------------------------------
Write-Host "--- Runtime Status Table ---" -ForegroundColor Yellow
Write-Host ""

# Format and print the table
$results | Format-Table -AutoSize -Property Service, Port, Process, HTTP, Latency, Status

# Health summary
$healthyCount = ($results | Where-Object { $_.Status -eq "HEALTHY" }).Count
$degradedCount = ($results | Where-Object { $_.Status -eq "DEGRADED" }).Count
$downCount = ($results | Where-Object { $_.Status -eq "DOWN" }).Count
$totalCount = $results.Count

Write-Host ""
Write-Host "--- Summary ---" -ForegroundColor Yellow
Write-Host "  HEALTHY  : $healthyCount / $totalCount" -ForegroundColor Green
if ($degradedCount -gt 0) { Write-Host "  DEGRADED : $degradedCount / $totalCount" -ForegroundColor Yellow }
if ($downCount -gt 0) { Write-Host "  DOWN     : $downCount / $totalCount" -ForegroundColor Red }

Write-Host ""

# ---------------------------------------------------------------------------
# Additional diagnostics
# ---------------------------------------------------------------------------
Write-Host "--- Raw netstat (ports 8000, 8200, 8400, 8545) ---" -ForegroundColor Yellow
netstat -ano | Select-String -Pattern ":(8000|8200|8400|8545)\s" | ForEach-Object { Write-Host "  $_" }

Write-Host ""

Write-Host "--- Raw tasklist (aegisdrive_gateway, python, uvicorn) ---" -ForegroundColor Yellow
try {
    $tasklistOutput = tasklist /FI "IMAGENAME eq aegisdrive_gateway.exe" 2>$null
    if ($tasklistOutput -match "aegisdrive_gateway") { Write-Host "  $tasklistOutput" } else { Write-Host "  No aegisdrive_gateway process found." -ForegroundColor DarkGray }
    $tasklistOutput = tasklist /FI "IMAGENAME eq python.exe" 2>$null
    if ($tasklistOutput -match "python") { Write-Host "  $tasklistOutput" } else { Write-Host "  No python process found." -ForegroundColor DarkGray }
} catch { }
