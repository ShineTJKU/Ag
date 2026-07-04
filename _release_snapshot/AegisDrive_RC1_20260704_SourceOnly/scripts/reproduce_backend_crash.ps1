<#
.SYNOPSIS
  AegisDrive Backend Crash Reproduction Script (Task 8)
.DESCRIPTION
  Runs a long-running smoke/stress loop against all backend services.
  Records every HTTP request to CSV. If any service becomes unreachable
  (crash), captures diagnostics and exits with code 1.
.PARAMETER DurationMinutes
  Total test duration in minutes (default 20).
.PARAMETER IntervalSeconds
  Seconds between rounds (default 5).
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\reproduce_backend_crash.ps1
  powershell -ExecutionPolicy Bypass -File scripts\reproduce_backend_crash.ps1 -DurationMinutes 30 -IntervalSeconds 10
#>

param(
    [int]$DurationMinutes = 20,
    [int]$IntervalSeconds = 5
)

$ErrorActionPreference = "Continue"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Resolve-Path "$ScriptDir\.."
$LogDir = Join-Path $ProjectRoot "logs"

# Ensure log directory exists
if (-not (Test-Path $LogDir)) {
    New-Item -ItemType Directory -Path $LogDir -Force | Out-Null
}

$Timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$CsvPath = Join-Path $LogDir "backend_crash_repro_${Timestamp}.csv"
$SummaryPath = Join-Path $LogDir "backend_crash_repro_${Timestamp}_summary.md"

# ---------------------------------------------------------------------------
# Service / port / container mapping
# ---------------------------------------------------------------------------
$Services = @{
    "cloud-api"            = @{ Port = 8000; Container = "aegisdrive-cloud-api" }
    "gateway-cpp"          = @{ Port = 8200; Container = "aegisdrive-gateway-cpp" }
    "vehicle-simulator"    = @{ Port = 8400; Container = "aegisdrive-vehicle-digital-twin" }
    "signal-hub"           = @{ Port = 8300; Container = "aegisdrive-signal-hub" }
    "besu-chain"           = @{ Port = 8545; Container = "aegisdrive-besu-chain" }
}

# Real SHA256 hashes for OTA Full Install (from test_grant_id_contract_flow.ps1)
$REAL_PACKAGE_HASH  = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
$REAL_MANIFEST_HASH = "408e97fa670621f65d9737a30caa242a393b8f8dae0f1da5a3bd4cd5199ad4b3"
$REAL_MERKLE_ROOT   = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
$REAL_PACKAGE_SIZE  = 37

# ---------------------------------------------------------------------------
# DoRequest – makes an HTTP call using WebClient (PS 5.1 compatible)
# Returns a PSCustomObject with: Timestamp, Service, Method, Url,
#   StatusCode, Error, LatencyMs, BodySizeBytes, Crashed
# ---------------------------------------------------------------------------
function DoRequest {
    param(
        [string]$Service,
        [string]$Method,
        [string]$Uri,
        [string]$Body,
        [hashtable]$Headers = @{}
    )

    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $raw = $null
    $statusCode = 0
    $errorMsg = ""
    $crashed = $false

    try {
        $wc = New-Object System.Net.WebClient
        $wc.Headers["Content-Type"] = "application/json"
        foreach ($hkey in $Headers.Keys) {
            $wc.Headers[$hkey] = $Headers[$hkey]
        }
        if ($Method -eq "GET") {
            $raw = $wc.DownloadString($Uri)
        } else {
            $raw = $wc.UploadString($Uri, $Method, $Body)
        }
        $sw.Stop()
        $statusCode = 200
        $wc.Dispose()
    } catch [System.Net.WebException] {
        $sw.Stop()
        $resp = $_.Exception.Response
        if ($resp) {
            $statusCode = [int]$resp.StatusCode
            try {
                $stream = $resp.GetResponseStream()
                $reader = New-Object System.IO.StreamReader($stream)
                $raw = $reader.ReadToEnd()
                $reader.Close()
                $resp.Close()
            } catch {
                $errorMsg = "Failed to read error response body: $_"
            }
        } else {
            # Connection-level failure – service unreachable
            $statusCode = 0
            $errorMsg = $_.Exception.Message
            $crashed = $true
        }
    } catch {
        $sw.Stop()
        $statusCode = 0
        $errorMsg = $_.Exception.Message
        $crashed = $true
    }

    $bodySize = if ($raw) { $raw.Length } else { 0 }
    $latency = [Math]::Round($sw.Elapsed.TotalMilliseconds, 1)

    return [PSCustomObject]@{
        Timestamp     = (Get-Date -Format "yyyy-MM-dd HH:mm:ss.fff")
        Round         = $script:CurrentRound
        Service       = $Service
        Method        = $Method
        Url           = $Uri
        StatusCode    = $statusCode
        Error         = $errorMsg
        LatencyMs     = $latency
        BodySizeBytes = $bodySize
        BodySizeKB    = [Math]::Round($bodySize / 1024, 1)
        Crashed       = $crashed
    }
}

# ---------------------------------------------------------------------------
# CollectDiagnostics – captures crash forensics
# ---------------------------------------------------------------------------
function CollectDiagnostics {
    param(
        [string]$CrashedService,
        [string]$CrashedPort,
        [string]$CrashedContainer
    )

    Write-Host "`n================================================" -ForegroundColor Red
    Write-Host "  CRASH DETECTED: $CrashedService (port $CrashedPort)" -ForegroundColor Red
    Write-Host "================================================" -ForegroundColor Red
    Write-Host ""

    $diag = @()
    $diag += "`n--- Crash Diagnostics ---"
    $diag += "Crashed Service: $CrashedService"
    $diag += "Crashed Port: $CrashedPort"
    $diag += "Crashed Container: $CrashedContainer"
    $diag += "Crash Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
    $diag += "Current Round: $script:CurrentRound"
    $diag += ""
    $diag += "--- Port Status (netstat) ---"

    Write-Host "  Collecting port status..." -ForegroundColor Yellow
    try {
        $netstat = netstat -ano | Select-String ":$CrashedPort"
        if ($netstat) {
            $netstatStr = ($netstat | Out-String).Trim()
            $diag += $netstatStr
            Write-Host $netstatStr
        } else {
            $diag += "(no listener on port $CrashedPort)"
            Write-Host "  (no listener on port $CrashedPort)" -ForegroundColor Red
        }
    } catch {
        $diag += "netstat error: $_"
        Write-Host "  netstat error: $_" -ForegroundColor Red
    }

    Write-Host "  Collecting process status..." -ForegroundColor Yellow
    $diag += ""
    $diag += "--- Process Status (tasklist) ---"

    try {
        # Try docker ps first
        $dockerPs = docker ps --filter "name=aegisdrive" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>$null
        if ($dockerPs) {
            $diag += "Docker containers:"
            $diag += ($dockerPs | Out-String).Trim()
            Write-Host ($dockerPs | Out-String).Trim()
        } else {
            # Fall back to tasklist for native processes
            $tasklist = tasklist 2>$null
            if ($tasklist) {
                $diag += ($tasklist | Out-String).Trim()
            }
        }
    } catch {
        $diag += "tasklist/docker ps error: $_"
    }

    Write-Host "  Collecting Docker logs..." -ForegroundColor Yellow
    $diag += ""
    $diag += "--- Docker Logs Tail ($CrashedContainer) ---"

    try {
        $dockerLogs = docker logs --tail 100 $CrashedContainer 2>&1
        if ($dockerLogs) {
            $logStr = ($dockerLogs | Out-String).Trim()
            if ($logStr.Length -gt 20000) {
                $logStr = $logStr.Substring($logStr.Length - 20000)
            }
            $diag += $logStr
            Write-Host "  Last 20 lines of Docker logs:" -ForegroundColor DarkGray
            $dockerLogs | Select-Object -Last 20 | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
        } else {
            $diag += "(no Docker logs returned for $CrashedContainer)"
        }
    } catch {
        $diag += "docker logs error: $_"
    }

    # Collect logs from other containers too (for context)
    foreach ($svcName in $Services.Keys) {
        $svc = $Services[$svcName]
        if ($svc.Container -eq $CrashedContainer) { continue }
        Write-Host "  Collecting Docker logs for $($svc.Container)..." -ForegroundColor Yellow
        $diag += ""
        $diag += "--- Docker Logs Tail ($($svc.Container)) ---"
        try {
            $dockerLogs = docker logs --tail 50 $svc.Container 2>&1
            if ($dockerLogs) {
                $logStr = ($dockerLogs | Out-String).Trim()
                if ($logStr.Length -gt 10000) {
                    $logStr = $logStr.Substring($logStr.Length - 10000)
                }
                $diag += $logStr
            } else {
                $diag += "(no Docker logs returned)"
            }
        } catch {
            $diag += "docker logs error: $_"
        }
    }

    return $diag -join "`n"
}

# ---------------------------------------------------------------------------
# WriteSummary – generates the markdown summary report
# ---------------------------------------------------------------------------
function WriteSummary {
    param(
        [bool]$Crashed,
        [string]$CrashDiagnostics,
        [string]$CrashedService,
        [array]$AllResults
    )

    $endTime = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $totalRequests = $AllResults.Count
    $successRequests = ($AllResults | Where-Object { $_.StatusCode -ge 200 -and $_.StatusCode -lt 300 }).Count
    $successRate = if ($totalRequests -gt 0) { [Math]::Round($successRequests * 100.0 / $totalRequests, 1) } else { 0 }

    $summary = @()
    $summary += "# AegisDrive Backend Crash Reproduction Summary"
    $summary += ""
    $summary += "**Run ID:** $Timestamp"
    $summary += "**Duration:** ${DurationMinutes} min (target)"
    $summary += "**Interval:** ${IntervalSeconds}s per round"
    $summary += "**Start Time:** $script:StartTime"
    $summary += "**End Time:** $endTime"
    $summary += "**Total Rounds:** $script:CurrentRound"
    $summary += "**Total Requests:** $totalRequests"
    $summary += "**Success Rate:** ${successRate}% (${successRequests}/${totalRequests})"
    $summary += ""

    if ($Crashed) {
        $summary += "## CRASH DETECTED — EXIT CODE 1"
        $summary += ""
        $summary += "**Crashed Service:** $CrashedService"
        $summary += "**Crash Round:** $script:CurrentRound"
        $summary += "**Crash Time:** $endTime"
        $summary += ""

        # Per-service stats before crash
        $summary += "### Per-Service Stats (Before Crash)"
        $summary += ""
        $summary += "| Service | Requests | 2xx | Avg Latency (ms) | Max Latency (ms) |"
        $summary += "|---------|----------|-----|------------------|------------------|"
        foreach ($svcName in ($AllResults | Select-Object -ExpandProperty Service -Unique | Sort-Object)) {
            $svcResults = $AllResults | Where-Object { $_.Service -eq $svcName }
            $svc2xx = ($svcResults | Where-Object { $_.StatusCode -ge 200 -and $_.StatusCode -lt 300 }).Count
            $svcAvg = if ($svcResults.Count -gt 0) { [Math]::Round(($svcResults | Measure-Object -Property LatencyMs -Average).Average, 1) } else { 0 }
            $svcMax = if ($svcResults.Count -gt 0) { [Math]::Round(($svcResults | Measure-Object -Property LatencyMs -Maximum).Maximum, 1) } else { 0 }
            $summary += "| $svcName | $($svcResults.Count) | $svc2xx | $svcAvg | $svcMax |"
        }
        $summary += ""

        # Last 20 requests
        $summary += "### Last 20 Requests Before Crash"
        $summary += ""
        $last20 = $AllResults | Select-Object -Last 20
        $summary += "| # | Timestamp | Service | Method | URL | StatusCode | Error | LatencyMs |"
        $summary += "|---|-----------|---------|--------|-----|------------|-------|-----------|"
        $idx = [Math]::Max(0, $AllResults.Count - 20) + 1
        foreach ($r in $last20) {
            $shortUrl = $r.Url -replace 'http://127\.0\.0\.1:\d+', ''
            $shortErr = if ($r.Error) { $r.Error.Substring(0, [Math]::Min(50, $r.Error.Length)) } else { "" }
            $summary += "| $idx | $($r.Timestamp) | $($r.Service) | $($r.Method) | $shortUrl | $($r.StatusCode) | $shortErr | $($r.LatencyMs) |"
            $idx++
        }
        $summary += ""

        $summary += $CrashDiagnostics
    } else {
        # Determine result label
        $resultLabel = if ($DurationMinutes -ge 20) { "LONGRUN_SMOKE_PASS" } else { "LONGRUN_SMOKE_ONLY" }
        $summary += "## RESULT: **${resultLabel}**"
        $summary += ""

        # Per-service stats
        $summary += "### Per-Service Statistics"
        $summary += ""
        $summary += "| Service | Requests | 2xx | Non-2xx | Avg Latency (ms) | Max Latency (ms) | Min Latency (ms) |"
        $summary += "|---------|----------|-----|---------|------------------|------------------|------------------|"
        foreach ($svcName in ($AllResults | Select-Object -ExpandProperty Service -Unique | Sort-Object)) {
            $svcResults = $AllResults | Where-Object { $_.Service -eq $svcName }
            $svc2xx = ($svcResults | Where-Object { $_.StatusCode -ge 200 -and $_.StatusCode -lt 300 }).Count
            $svcNon2xx = ($svcResults | Where-Object { $_.StatusCode -lt 200 -or $_.StatusCode -ge 300 }).Count
            $svcAvg = if ($svcResults.Count -gt 0) { [Math]::Round(($svcResults | Measure-Object -Property LatencyMs -Average).Average, 1) } else { 0 }
            $svcMax = if ($svcResults.Count -gt 0) { [Math]::Round(($svcResults | Measure-Object -Property LatencyMs -Maximum).Maximum, 1) } else { 0 }
            $svcMin = if ($svcResults.Count -gt 0) { [Math]::Round(($svcResults | Measure-Object -Property LatencyMs -Minimum).Minimum, 1) } else { 0 }
            $summary += "| $svcName | $($svcResults.Count) | $svc2xx | $svcNon2xx | $svcAvg | $svcMax | $svcMin |"
        }
        $summary += ""

        # Per-endpoint stats
        $summary += "### Per-Endpoint Statistics"
        $summary += ""
        $summary += "| Endpoint | Requests | p50(ms) | p95(ms) | Max(ms) | Body Min(KB) | Body Max(KB) |"
        $summary += "|----------|----------|---------|---------|---------|--------------|--------------|"
        foreach ($endpointUrl in ($AllResults | Select-Object -ExpandProperty Url -Unique | Sort-Object)) {
            $epResults = $AllResults | Where-Object { $_.Url -eq $endpointUrl }
            $epCount = $epResults.Count
            $sortedLatencies = $epResults | Select-Object -ExpandProperty LatencyMs | Sort-Object
            $p50 = if ($epCount -gt 0) { [Math]::Round($sortedLatencies[[Math]::Floor($epCount * 0.5)], 1) } else { 0 }
            $p95 = if ($epCount -gt 0) { [Math]::Round($sortedLatencies[[Math]::Floor($epCount * 0.95)], 1) } else { 0 }
            $epMax = if ($epCount -gt 0) { [Math]::Round(($epResults | Measure-Object -Property LatencyMs -Maximum).Maximum, 1) } else { 0 }
            $bodyMinKB = if ($epCount -gt 0) { [Math]::Round(($epResults | Measure-Object -Property BodySizeKB -Minimum).Minimum, 1) } else { 0 }
            $bodyMaxKB = if ($epCount -gt 0) { [Math]::Round(($epResults | Measure-Object -Property BodySizeKB -Maximum).Maximum, 1) } else { 0 }
            $shortUrl = $endpointUrl -replace 'http://127\.0\.0\.1:\d+', ''
            $summary += "| $shortUrl | $epCount | $p50 | $p95 | $epMax | $bodyMinKB | $bodyMaxKB |"
        }
        $summary += ""

        # Slowest requests
        $summary += "### Slowest 10 Requests"
        $summary += ""
        $slowest = $AllResults | Sort-Object -Property LatencyMs -Descending | Select-Object -First 10
        $summary += "| Timestamp | Service | Method | URL | StatusCode | LatencyMs |"
        $summary += "|-----------|---------|--------|-----|------------|-----------|"
        foreach ($r in $slowest) {
            $shortUrl = $r.Url -replace 'http://127\.0\.0\.1:\d+', ''
            $summary += "| $($r.Timestamp) | $($r.Service) | $($r.Method) | $shortUrl | $($r.StatusCode) | $($r.LatencyMs) |"
        }
        $summary += ""

        # Warnings
        $warnings = @()
        $non2xxReqs = $AllResults | Where-Object { $_.StatusCode -gt 0 -and ($_.StatusCode -lt 200 -or $_.StatusCode -ge 300) }
        if ($non2xxReqs.Count -gt 0) {
            $warnings += "- **Non-2xx responses:** $($non2xxReqs.Count) requests returned non-2xx status codes"
        }
        $highLatencyReqs = $AllResults | Where-Object { $_.LatencyMs -gt 1000 }
        if ($highLatencyReqs.Count -gt 0) {
            $warnings += "- **High latency (>1s):** $($highLatencyReqs.Count) requests exceeded 1000ms"
        }
        if ($successRate -lt 95) {
            $warnings += "- **Low success rate:** ${successRate}% below 95% threshold"
        }

        if ($warnings.Count -gt 0) {
            $summary += "### Warnings"
            $summary += ""
            foreach ($w in $warnings) {
                $summary += $w
            }
            $summary += ""
        } else {
            $summary += "### Warnings"
            $summary += ""
            $summary += "*No warnings — all requests healthy.*"
            $summary += ""
        }
    }

    $summary += "---"
    $summary += "*Generated by reproduce_backend_crash.ps1 (Task 8)*"

    return $summary -join "`n"
}

# ---------------------------------------------------------------------------
# AUTH – Login to get Bearer token for /api/v1/runtime/matrix
# ---------------------------------------------------------------------------
$script:AuthToken = $null
$LoginUrl = "http://127.0.0.1:8000/api/v1/auth/login"
$LoginBody = '{"username":"admin","password":"aegisdrive_admin_2025"}'

Write-Host "  Authenticating at $LoginUrl ..." -ForegroundColor DarkGray

try {
    $loginWc = New-Object System.Net.WebClient
    $loginWc.Headers["Content-Type"] = "application/json"
    $loginResponse = $loginWc.UploadString($LoginUrl, "POST", $LoginBody)
    $loginWc.Dispose()
    $loginJson = $loginResponse | ConvertFrom-Json
    $script:AuthToken = $loginJson.data.access_token
    if ($script:AuthToken) {
        Write-Host "  Token obtained successfully ($($script:AuthToken.Substring(0, [Math]::Min(20, $script:AuthToken.Length)))...)" -ForegroundColor Green
    } else {
        Write-Host "  WARNING: Token not found in login response — runtime/matrix calls will get 401" -ForegroundColor Yellow
    }
} catch {
    Write-Host "  WARNING: Login failed — $($_.Exception.Message)" -ForegroundColor Yellow
    Write-Host "  Continuing without auth (runtime/matrix calls will get 401)" -ForegroundColor Yellow
}

Write-Host ""

# ===========================================================================
# MAIN
# ===========================================================================

$StartTime = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host " AegisDrive Backend Crash Reproduction" -ForegroundColor Cyan
Write-Host " Duration: ${DurationMinutes} min" -ForegroundColor Cyan
Write-Host " Interval: ${IntervalSeconds}s per round" -ForegroundColor Cyan
Write-Host " CSV: $CsvPath" -ForegroundColor Cyan
Write-Host " Summary: $SummaryPath" -ForegroundColor Cyan
Write-Host " Start Time: $StartTime" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""

# Initialize CSV header
"timestamp,round,service,method,url,status_code,error,latency_ms,body_size_bytes,body_size_kb" | Out-File -FilePath $CsvPath -Encoding UTF8

$script:CurrentRound = 0
$AllResults = @()
$EndTime = (Get-Date).AddMinutes($DurationMinutes)

while ((Get-Date) -lt $EndTime) {
    $script:CurrentRound++
    $roundStart = Get-Date
    $roundLabel = "Round $script:CurrentRound"
    $pctComplete = if ($DurationMinutes -gt 0) { [Math]::Min(100, [Math]::Round((Get-Date).Subtract((Get-Date).AddMinutes(-$DurationMinutes)).TotalMinutes / $DurationMinutes * 100, 0)) } else { 0 }
    Write-Host "--- $roundLabel ($pctComplete% complete) ---" -ForegroundColor Cyan

    # -----------------------------------------------------------------------
    # 1. Health Checks (GET)
    # -----------------------------------------------------------------------
    $matrixHeaders = if ($script:AuthToken) { @{ "Authorization" = "Bearer $script:AuthToken" } } else { @{} }

    $healthChecks = @(
        @{ Service = "cloud-api";          Url = "http://127.0.0.1:8000/health" }
        @{ Service = "cloud-api";          Url = "http://127.0.0.1:8000/health/governance" }
        @{ Service = "cloud-api";          Url = "http://127.0.0.1:8000/api/v1/runtime/matrix"; Headers = $matrixHeaders }
        @{ Service = "gateway-cpp";        Url = "http://127.0.0.1:8200/gateway/health" }
        @{ Service = "gateway-cpp";        Url = "http://127.0.0.1:8200/gateway/profile" }
        @{ Service = "vehicle-simulator";  Url = "http://127.0.0.1:8400/simulator/health" }
        @{ Service = "vehicle-simulator";  Url = "http://127.0.0.1:8400/simulator/cockpit/state" }
        @{ Service = "vehicle-simulator";  Url = "http://127.0.0.1:8400/simulator/events?limit=50" }
    )

    foreach ($hc in $healthChecks) {
        $hcHeaders = if ($hc.Headers) { $hc.Headers } else { @{} }
        $result = DoRequest -Service $hc.Service -Method "GET" -Uri $hc.Url -Headers $hcHeaders
        $AllResults += $result
        # Append to CSV
        $csvLine = "`"$($result.Timestamp)`",$($result.Round),`"$($result.Service)`",`"$($result.Method)`",`"$($result.Url)`",$($result.StatusCode),`"$($result.Error)`",$($result.LatencyMs),$($result.BodySizeBytes),$($result.BodySizeKB)"
        $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append

        Write-Host "  $($result.Method) $($hc.Url) -> $($result.StatusCode) ${$($result.LatencyMs)}ms" -ForegroundColor $(if ($result.StatusCode -ge 200 -and $result.StatusCode -lt 300) { "Green" } elseif ($result.StatusCode -eq 0) { "Red" } else { "Yellow" })

        # Crash detection: service unreachable
        if ($result.Crashed) {
            Write-Host "  !! Crashed !! $($result.Error)" -ForegroundColor Red
            $diag = CollectDiagnostics -CrashedService $result.Service -CrashedPort $Services[$result.Service].Port -CrashedContainer $Services[$result.Service].Container

            # Write last 20 requests to summary
            $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $result.Service -AllResults $AllResults
            $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
            Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
            Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
            exit 1
        }
    }

    # -----------------------------------------------------------------------
    # 1b. Besu Chain Probe (POST JSON-RPC eth_blockNumber)
    # -----------------------------------------------------------------------
    $besuBody = '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
    $besuResult = DoRequest -Service "besu-chain" -Method "POST" -Uri "http://127.0.0.1:8545" -Body $besuBody
    $AllResults += $besuResult
    $csvLine = "`"$($besuResult.Timestamp)`",$($besuResult.Round),`"$($besuResult.Service)`",`"$($besuResult.Method)`",`"$($besuResult.Url)`",$($besuResult.StatusCode),`"$($besuResult.Error)`",$($besuResult.LatencyMs),$($besuResult.BodySizeBytes),$($besuResult.BodySizeKB)"
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
    Write-Host "  POST http://127.0.0.1:8545 (eth_blockNumber) -> $($besuResult.StatusCode) $($besuResult.LatencyMs)ms" -ForegroundColor $(if ($besuResult.StatusCode -ge 200 -and $besuResult.StatusCode -lt 300) { "Green" } elseif ($besuResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
    if ($besuResult.Crashed) {
        Write-Host "  !! Crashed !! $($besuResult.Error)" -ForegroundColor Red
        $diag = CollectDiagnostics -CrashedService $besuResult.Service -CrashedPort $Services[$besuResult.Service].Port -CrashedContainer $Services[$besuResult.Service].Container
        $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $besuResult.Service -AllResults $AllResults
        $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
        Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
        Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
        exit 1
    }

    # -----------------------------------------------------------------------
    # 2. Lightweight Operations (POST)
    # -----------------------------------------------------------------------

    # 2a. DK ACTIVE
    $dkNonce = "dk-crashrepro-${script:CurrentRound}-$(Get-Date -Format 'HHmmssfff')"
    $dkBody = @{
        action    = "UNLOCK"
        key_id    = "GRANT-DK-KEY-001-cloud"
        nonce     = $dkNonce
        timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    } | ConvertTo-Json -Depth 6
    $dkResult = DoRequest -Service "vehicle-simulator" -Method "POST" -Uri "http://127.0.0.1:8400/simulator/digital-key/request" -Body $dkBody
    $AllResults += $dkResult
    $csvLine = "`"$($dkResult.Timestamp)`",$($dkResult.Round),`"$($dkResult.Service)`",`"$($dkResult.Method)`",`"$($dkResult.Url)`",$($dkResult.StatusCode),`"$($dkResult.Error)`",$($dkResult.LatencyMs),$($dkResult.BodySizeBytes),$($dkResult.BodySizeKB)"
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
    Write-Host "  POST /simulator/digital-key/request (DK ACTIVE) -> $($dkResult.StatusCode) $($dkResult.LatencyMs)ms" -ForegroundColor $(if ($dkResult.StatusCode -ge 200 -and $dkResult.StatusCode -lt 300) { "Green" } elseif ($dkResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
    if ($dkResult.Crashed) {
        Write-Host "  !! Crashed !! $($dkResult.Error)" -ForegroundColor Red
        $diag = CollectDiagnostics -CrashedService $dkResult.Service -CrashedPort $Services[$dkResult.Service].Port -CrashedContainer $Services[$dkResult.Service].Container
        $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $dkResult.Service -AllResults $AllResults
        $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
        Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
        Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
        exit 1
    }

    # 2b. V2X Normal (support_count=1)
    $v2xNormalNonce = "v2x-crashrepro-${script:CurrentRound}-$(Get-Date -Format 'HHmmssfff')"
    $v2xNormalBody = @{
        sender_id     = "GRANT-V2X-RSU-001-cloud"
        message_type  = "BSM"
        nonce         = $v2xNormalNonce
        support_count = 1
        threshold     = 2
    } | ConvertTo-Json -Depth 6
    $v2xNormalResult = DoRequest -Service "vehicle-simulator" -Method "POST" -Uri "http://127.0.0.1:8400/simulator/v2x/message" -Body $v2xNormalBody
    $AllResults += $v2xNormalResult
    $csvLine = "`"$($v2xNormalResult.Timestamp)`",$($v2xNormalResult.Round),`"$($v2xNormalResult.Service)`",`"$($v2xNormalResult.Method)`",`"$($v2xNormalResult.Url)`",$($v2xNormalResult.StatusCode),`"$($v2xNormalResult.Error)`",$($v2xNormalResult.LatencyMs),$($v2xNormalResult.BodySizeBytes),$($v2xNormalResult.BodySizeKB)"
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
    Write-Host "  POST /simulator/v2x/message (V2X Normal) -> $($v2xNormalResult.StatusCode) $($v2xNormalResult.LatencyMs)ms" -ForegroundColor $(if ($v2xNormalResult.StatusCode -ge 200 -and $v2xNormalResult.StatusCode -lt 300) { "Green" } elseif ($v2xNormalResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
    if ($v2xNormalResult.Crashed) {
        Write-Host "  !! Crashed !! $($v2xNormalResult.Error)" -ForegroundColor Red
        $diag = CollectDiagnostics -CrashedService $v2xNormalResult.Service -CrashedPort $Services[$v2xNormalResult.Service].Port -CrashedContainer $Services[$v2xNormalResult.Service].Container
        $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $v2xNormalResult.Service -AllResults $AllResults
        $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
        Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
        Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
        exit 1
    }

    # 2c. V2X High Support (support_count=3)
    $v2xHighNonce = "v2x-high-crashrepro-${script:CurrentRound}-$(Get-Date -Format 'HHmmssfff')"
    $v2xHighBody = @{
        sender_id     = "GRANT-V2X-RSU-001-cloud"
        message_type  = "BSM"
        nonce         = $v2xHighNonce
        support_count = 3
        threshold     = 2
    } | ConvertTo-Json -Depth 6
    $v2xHighResult = DoRequest -Service "vehicle-simulator" -Method "POST" -Uri "http://127.0.0.1:8400/simulator/v2x/message" -Body $v2xHighBody
    $AllResults += $v2xHighResult
    $csvLine = "`"$($v2xHighResult.Timestamp)`",$($v2xHighResult.Round),`"$($v2xHighResult.Service)`",`"$($v2xHighResult.Method)`",`"$($v2xHighResult.Url)`",$($v2xHighResult.StatusCode),`"$($v2xHighResult.Error)`",$($v2xHighResult.LatencyMs),$($v2xHighResult.BodySizeBytes),$($v2xHighResult.BodySizeKB)"
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
    Write-Host "  POST /simulator/v2x/message (V2X High) -> $($v2xHighResult.StatusCode) $($v2xHighResult.LatencyMs)ms" -ForegroundColor $(if ($v2xHighResult.StatusCode -ge 200 -and $v2xHighResult.StatusCode -lt 300) { "Green" } elseif ($v2xHighResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
    if ($v2xHighResult.Crashed) {
        Write-Host "  !! Crashed !! $($v2xHighResult.Error)" -ForegroundColor Red
        $diag = CollectDiagnostics -CrashedService $v2xHighResult.Service -CrashedPort $Services[$v2xHighResult.Service].Port -CrashedContainer $Services[$v2xHighResult.Service].Container
        $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $v2xHighResult.Service -AllResults $AllResults
        $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
        Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
        Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
        exit 1
    }

    # 2d. OTA Missing package_hash
    $otaMissingBody = @{
        install_id      = "OTA-CRASHREPRO-MISSING-$script:CurrentRound"
        release_id      = "FW-OTA-001"
        target_version  = "1.1.0"
        grant_id        = "GRANT-OTA-INSTALL-cloud"
        vehicle_id      = "VH-FLEET-001"
        gateway_id      = "GW-FLEET-001"
        manifest_hash   = $REAL_MANIFEST_HASH
        package_hash    = ""
        merkle_root     = $REAL_MERKLE_ROOT
        chunk_hashes    = @($REAL_PACKAGE_HASH)
        package_size    = $REAL_PACKAGE_SIZE
        publisher_id    = "PUB-AEGISDRIVE"
    } | ConvertTo-Json -Depth 6
    $otaMissingResult = DoRequest -Service "gateway-cpp" -Method "POST" -Uri "http://127.0.0.1:8200/gateway/ota/install" -Body $otaMissingBody
    $AllResults += $otaMissingResult
    $csvLine = "`"$($otaMissingResult.Timestamp)`",$($otaMissingResult.Round),`"$($otaMissingResult.Service)`",`"$($otaMissingResult.Method)`",`"$($otaMissingResult.Url)`",$($otaMissingResult.StatusCode),`"$($otaMissingResult.Error)`",$($otaMissingResult.LatencyMs),$($otaMissingResult.BodySizeBytes),$($otaMissingResult.BodySizeKB)"
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
    Write-Host "  POST /gateway/ota/install (OTA Missing) -> $($otaMissingResult.StatusCode) $($otaMissingResult.LatencyMs)ms" -ForegroundColor $(if ($otaMissingResult.StatusCode -ge 200 -and $otaMissingResult.StatusCode -lt 300) { "Green" } elseif ($otaMissingResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
    if ($otaMissingResult.Crashed) {
        Write-Host "  !! Crashed !! $($otaMissingResult.Error)" -ForegroundColor Red
        $diag = CollectDiagnostics -CrashedService $otaMissingResult.Service -CrashedPort $Services[$otaMissingResult.Service].Port -CrashedContainer $Services[$otaMissingResult.Service].Container
        $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $otaMissingResult.Service -AllResults $AllResults
        $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
        Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
        Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
        exit 1
    }

    # -----------------------------------------------------------------------
    # 3. Every 10 rounds: OTA Full Install via Gateway
    # -----------------------------------------------------------------------
    if ($script:CurrentRound % 10 -eq 0) {
        Write-Host "  >>> 10th Round — OTA Full Install <<<" -ForegroundColor Magenta

        # Step 3a: Apply OTA_READY scenario
        $scenarioBody = @{ scenario = "OTA_READY" } | ConvertTo-Json -Depth 3
        $scenarioResult = DoRequest -Service "vehicle-simulator" -Method "POST" -Uri "http://127.0.0.1:8400/simulator/scenarios/apply" -Body $scenarioBody
        $AllResults += $scenarioResult
        $csvLine = "`"$($scenarioResult.Timestamp)`",$($scenarioResult.Round),`"$($scenarioResult.Service)`",`"$($scenarioResult.Method)`",`"$($scenarioResult.Url)`",$($scenarioResult.StatusCode),`"$($scenarioResult.Error)`",$($scenarioResult.LatencyMs),$($scenarioResult.BodySizeBytes),$($scenarioResult.BodySizeKB)"
        $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
        Write-Host "  POST /simulator/scenarios/apply (OTA_READY) -> $($scenarioResult.StatusCode) $($scenarioResult.LatencyMs)ms" -ForegroundColor $(if ($scenarioResult.StatusCode -ge 200 -and $scenarioResult.StatusCode -lt 300) { "Green" } elseif ($scenarioResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
        if ($scenarioResult.Crashed) {
            Write-Host "  !! Crashed !! $($scenarioResult.Error)" -ForegroundColor Red
            $diag = CollectDiagnostics -CrashedService $scenarioResult.Service -CrashedPort $Services[$scenarioResult.Service].Port -CrashedContainer $Services[$scenarioResult.Service].Container
            $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $scenarioResult.Service -AllResults $AllResults
            $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
            Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
            Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
            exit 1
        }

        Start-Sleep -Milliseconds 300

        # Step 3b: OTA Full Install with complete hashes
        $otaFullBody = @{
            install_id      = "OTA-CRASHREPRO-FULL-$script:CurrentRound"
            release_id      = "FW-OTA-001"
            target_version  = "1.1.0"
            grant_id        = "GRANT-OTA-INSTALL-cloud"
            vehicle_id      = "VH-FLEET-001"
            gateway_id      = "GW-FLEET-001"
            manifest_hash   = $REAL_MANIFEST_HASH
            package_hash    = $REAL_PACKAGE_HASH
            merkle_root     = $REAL_MERKLE_ROOT
            chunk_hash      = $REAL_PACKAGE_HASH
            chunk_hashes    = @($REAL_PACKAGE_HASH)
            package_size    = $REAL_PACKAGE_SIZE
            publisher_id    = "PUB-AEGISDRIVE"
        } | ConvertTo-Json -Depth 6
        $otaFullResult = DoRequest -Service "gateway-cpp" -Method "POST" -Uri "http://127.0.0.1:8200/gateway/ota/install" -Body $otaFullBody
        $AllResults += $otaFullResult
        $csvLine = "`"$($otaFullResult.Timestamp)`",$($otaFullResult.Round),`"$($otaFullResult.Service)`",`"$($otaFullResult.Method)`",`"$($otaFullResult.Url)`",$($otaFullResult.StatusCode),`"$($otaFullResult.Error)`",$($otaFullResult.LatencyMs),$($otaFullResult.BodySizeBytes),$($otaFullResult.BodySizeKB)"
        $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append
        Write-Host "  POST /gateway/ota/install (OTA Full) -> $($otaFullResult.StatusCode) $($otaFullResult.LatencyMs)ms" -ForegroundColor $(if ($otaFullResult.StatusCode -ge 200 -and $otaFullResult.StatusCode -lt 300) { "Green" } elseif ($otaFullResult.StatusCode -eq 0) { "Red" } else { "Yellow" })
        if ($otaFullResult.Crashed) {
            Write-Host "  !! Crashed !! $($otaFullResult.Error)" -ForegroundColor Red
            $diag = CollectDiagnostics -CrashedService $otaFullResult.Service -CrashedPort $Services[$otaFullResult.Service].Port -CrashedContainer $Services[$otaFullResult.Service].Container
            $summaryContent = WriteSummary -Crashed $true -CrashDiagnostics $diag -CrashedService $otaFullResult.Service -AllResults $AllResults
            $summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8
            Write-Host "`nSummary written to: $SummaryPath" -ForegroundColor Red
            Write-Host "CSV written to: $CsvPath" -ForegroundColor Red
            exit 1
        }
    }

    # -----------------------------------------------------------------------
    # Wait until next round
    # -----------------------------------------------------------------------
    $roundElapsed = (Get-Date) - $roundStart
    $sleepMs = ($IntervalSeconds * 1000) - $roundElapsed.TotalMilliseconds
    if ($sleepMs -gt 0) {
        Start-Sleep -Milliseconds $sleepMs
    }

    # Check if we're near the end time
    if ((Get-Date) -ge $EndTime) {
        break
    }
}

# ===========================================================================
# COMPLETED WITHOUT CRASH — write success summary
# ===========================================================================

$endTimeStr = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
Write-Host ""
Write-Host "=========================================" -ForegroundColor Green
Write-Host "  TEST COMPLETED — NO CRASH DETECTED" -ForegroundColor Green
Write-Host "  Total Rounds: $script:CurrentRound" -ForegroundColor Green
Write-Host "  Total Requests: $($AllResults.Count)" -ForegroundColor Green
Write-Host "  End Time: $endTimeStr" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green
Write-Host ""

$summaryContent = WriteSummary -Crashed $false -CrashDiagnostics "" -CrashedService "" -AllResults $AllResults
$summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8

Write-Host "CSV written to: $CsvPath" -ForegroundColor Green
Write-Host "Summary written to: $SummaryPath" -ForegroundColor Green

# Quick stats to stdout
$totalRequests = $AllResults.Count
$successRequests = ($AllResults | Where-Object { $_.StatusCode -ge 200 -and $_.StatusCode -lt 300 }).Count
$successRate = if ($totalRequests -gt 0) { [Math]::Round($successRequests * 100.0 / $totalRequests, 1) } else { 0 }
Write-Host "Success Rate: ${successRate}% ($successRequests/$totalRequests)" -ForegroundColor $(if ($successRate -ge 95) { "Green" } else { "Yellow" })

exit 0
