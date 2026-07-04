<#
.SYNOPSIS
  AegisDrive Runtime Matrix Probe Script
.DESCRIPTION
  Continuously probes /api/v1/runtime/matrix 100 times with 2-second intervals,
  records latency/status for each request, and outputs percentile statistics.
.PARAMETER Count
  Number of probe requests (default 100).
.PARAMETER IntervalSeconds
  Seconds between requests (default 2).
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\probe_runtime_matrix.ps1
  powershell -ExecutionPolicy Bypass -File scripts\probe_runtime_matrix.ps1 -Count 50 -IntervalSeconds 5
#>

param(
    [int]$Count = 100,
    [int]$IntervalSeconds = 2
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
$CsvPath = Join-Path $LogDir "probe_matrix_${Timestamp}.csv"

$Url = "http://127.0.0.1:8000/api/v1/runtime/matrix"

# ---------------------------------------------------------------------------
# DoRequest – makes an HTTP GET call using WebClient (PS 5.1 compatible)
# Returns raw response body as string (or $null on failure)
# ---------------------------------------------------------------------------
function DoRequest {
    param(
        [string]$Uri,
        [hashtable]$Headers = @{}
    )

    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $raw = $null
    $statusCode = 0
    $errorMsg = ""
    $latencyMs = 0

    try {
        $wc = New-Object System.Net.WebClient
        $wc.Headers["Content-Type"] = "application/json"
        foreach ($hkey in $Headers.Keys) {
            $wc.Headers[$hkey] = $Headers[$hkey]
        }
        $raw = $wc.DownloadString($Uri)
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
            $statusCode = 0
            $errorMsg = $_.Exception.Message
        }
    } catch {
        $sw.Stop()
        $statusCode = 0
        $errorMsg = $_.Exception.Message
    }

    $latencyMs = [Math]::Round($sw.Elapsed.TotalMilliseconds, 1)

    return [PSCustomObject]@{
        Raw        = $raw
        StatusCode = $statusCode
        Error      = $errorMsg
        LatencyMs  = $latencyMs
    }
}

# ---------------------------------------------------------------------------
# ParseJsonResponse – extracts core_status, runtime_status, slow_subcheck
# from the JSON response body
# ---------------------------------------------------------------------------
function ParseJsonResponse {
    param(
        [string]$RawBody
    )

    $coreStatus = ""
    $runtimeStatus = ""
    $slowSubcheck = ""

    if (-not $RawBody) { return $coreStatus, $runtimeStatus, $slowSubcheck }

    try {
        $json = $RawBody | ConvertFrom-Json

        # Extract core_status from top-level "status" field
        if ($json.status) {
            $coreStatus = $json.status.ToString()
        } elseif ($json.Status) {
            $coreStatus = $json.Status.ToString()
        }

        # Derive runtime_status from services
        $services = $null
        if ($json.services) {
            $services = $json.services
        } elseif ($json.Services) {
            $services = $json.Services
        }

        if ($services) {
            $allHealthy = $true
            $slowServices = @()

            foreach ($svcName in $services.PSObject.Properties.Name) {
                $svc = $services.$svcName
                $svcStatus = if ($svc.status) { $svc.status.ToString() } elseif ($svc.Status) { $svc.Status.ToString() } else { "" }
                $svcLatency = 0
                if ($svc.latency_ms) {
                    $svcLatency = [double]$svc.latency_ms
                } elseif ($svc.latency) {
                    $svcLatency = [double]$svc.latency
                } elseif ($svc.LatencyMs) {
                    $svcLatency = [double]$svc.LatencyMs
                } elseif ($svc.Latency) {
                    $svcLatency = [double]$svc.Latency
                }

                if ($svcStatus -ne "healthy" -and $svcStatus -ne "ok" -and $svcStatus -ne "up" -and $svcStatus -ne "") {
                    $allHealthy = $false
                }
                if ($svcLatency -gt 1000) {
                    $slowServices += "${svcName}:${svcLatency}ms"
                }
            }

            $runtimeStatus = if ($allHealthy) { "healthy" } else { "degraded" }
            $slowSubcheck = if ($slowServices.Count -gt 0) { ($slowServices -join "; ") } else { "" }
        } else {
            $runtimeStatus = ""
        }
    } catch {
        # JSON parse failure – leave fields empty
    }

    return $coreStatus, $runtimeStatus, $slowSubcheck
}

# ===========================================================================
# MAIN
# ===========================================================================

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host " AegisDrive Runtime Matrix Probe" -ForegroundColor Cyan
Write-Host " URL: $Url" -ForegroundColor Cyan
Write-Host " Count: $Count" -ForegroundColor Cyan
Write-Host " Interval: ${IntervalSeconds}s" -ForegroundColor Cyan
Write-Host " CSV: $CsvPath" -ForegroundColor Cyan
Write-Host " Start Time: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# AUTH – Login to get Bearer token
# ---------------------------------------------------------------------------
$LoginUrl = "http://127.0.0.1:8000/api/v1/auth/login"
$LoginBody = '{"username":"admin","password":"aegisdrive_admin_2025"}'

Write-Host "  Authenticating at $LoginUrl ..." -ForegroundColor DarkGray

try {
    $loginWc = New-Object System.Net.WebClient
    $loginWc.Headers["Content-Type"] = "application/json"
    $loginResponse = $loginWc.UploadString($LoginUrl, "POST", $LoginBody)
    $loginWc.Dispose()
    $loginJson = $loginResponse | ConvertFrom-Json
    $token = $loginJson.data.access_token
    if (-not $token) {
        Write-Host "ERROR: Login response did not contain data.access_token" -ForegroundColor Red
        Write-Host "Response: $loginResponse" -ForegroundColor Red
        exit 1
    }
    Write-Host "  Token obtained successfully (${$token.Substring(0, [Math]::Min(20, $token.Length))}...)" -ForegroundColor Green
} catch [System.Net.WebException] {
    $loginErrResp = $_.Exception.Response
    if ($loginErrResp) {
        $loginReader = New-Object System.IO.StreamReader($loginErrResp.GetResponseStream())
        $loginErrBody = $loginReader.ReadToEnd()
        $loginReader.Close()
        $loginErrResp.Close()
        Write-Host "ERROR: Login failed with status $([int]$loginErrResp.StatusCode): $loginErrBody" -ForegroundColor Red
    } else {
        Write-Host "ERROR: Login failed — $($_.Exception.Message)" -ForegroundColor Red
    }
    exit 1
} catch {
    Write-Host "ERROR: Login failed — $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host ""

# Initialize CSV header
"timestamp,status_code,latency_ms,body_size_kb,core_status,runtime_status,slow_subcheck,error" | Out-File -FilePath $CsvPath -Encoding UTF8

$Records = [System.Collections.ArrayList]::new()

$AuthHeaders = @{ "Authorization" = "Bearer $token" }

$i = 0
while ($i -lt $Count) {
    $i++
    $requestStart = Get-Date
    $ts = Get-Date -Format "yyyy-MM-dd HH:mm:ss.fff"

    $result = DoRequest -Uri $Url -Headers $AuthHeaders

    $bodySizeKb = if ($result.Raw) { [Math]::Round($result.Raw.Length / 1024.0, 2) } else { 0 }

    $coreStatus = ""
    $runtimeStatus = ""
    $slowSubcheck = ""

    if ($result.StatusCode -eq 200 -and $result.Raw) {
        $coreStatus, $runtimeStatus, $slowSubcheck = ParseJsonResponse -RawBody $result.Raw
    }

    $record = [PSCustomObject]@{
        Timestamp     = $ts
        StatusCode    = $result.StatusCode
        LatencyMs     = $result.LatencyMs
        BodySizeKb    = $bodySizeKb
        CoreStatus    = $coreStatus
        RuntimeStatus = $runtimeStatus
        SlowSubcheck  = $slowSubcheck
        Error         = $result.Error
    }
    [void]$Records.Add($record)

    # Append to CSV
    $csvLine = "`"$ts`",$($result.StatusCode),$($result.LatencyMs),$bodySizeKb,`"$coreStatus`",`"$runtimeStatus`",`"$slowSubcheck`",`"$($result.Error)`""
    $csvLine | Out-File -FilePath $CsvPath -Encoding UTF8 -Append

    # Progress output
    if ($i % 10 -eq 0) {
        Write-Host "  [$i/$Count] status=$($result.StatusCode) latency=$($result.LatencyMs)ms core=$coreStatus runtime=$runtimeStatus" -ForegroundColor $(if ($result.StatusCode -eq 200) { "Green" } else { "Yellow" })
    } else {
        Write-Host "  [$i/$Count] status=$($result.StatusCode) latency=$($result.LatencyMs)ms" -ForegroundColor $(if ($result.StatusCode -eq 200) { "DarkGray" } else { "Yellow" })
    }

    # Wait until next probe
    $elapsed = (Get-Date) - $requestStart
    $sleepMs = ($IntervalSeconds * 1000) - $elapsed.TotalMilliseconds
    if ($sleepMs -gt 0) {
        Start-Sleep -Milliseconds $sleepMs
    }
}

# ===========================================================================
# STATISTICS
# ===========================================================================

$successResults = $Records | Where-Object { $_.StatusCode -eq 200 }
$allLatencies = $Records | ForEach-Object { $_.LatencyMs } | Sort-Object
$successLatencies = $successResults | ForEach-Object { $_.LatencyMs } | Sort-Object

# Percentile helper
function Get-Percentile {
    param([array]$SortedValues, [double]$Percentile)
    if ($SortedValues.Count -eq 0) { return 0 }
    $idx = [Math]::Ceiling($SortedValues.Count * $Percentile / 100) - 1
    if ($idx -lt 0) { $idx = 0 }
    if ($idx -ge $SortedValues.Count) { $idx = $SortedValues.Count - 1 }
    return $SortedValues[$idx]
}

$p50 = Get-Percentile -SortedValues $allLatencies -Percentile 50
$p95 = Get-Percentile -SortedValues $allLatencies -Percentile 95
$maxLatency = if ($allLatencies.Count -gt 0) { $allLatencies[-1] } else { 0 }

$slowCount = ($Records | Where-Object { $_.LatencyMs -gt 3000 }).Count
$timeoutCount = ($Records | Where-Object { $_.LatencyMs -gt 8000 }).Count
$failCount = ($Records | Where-Object { $_.StatusCode -ne 200 }).Count

$bodySizesKb = $Records | ForEach-Object { $_.BodySizeKb } | Sort-Object
$bodySizeMin = if ($bodySizesKb.Count -gt 0) { $bodySizesKb[0] } else { 0 }
$bodySizeMax = if ($bodySizesKb.Count -gt 0) { $bodySizesKb[-1] } else { 0 }
$bodySizeAvg = if ($bodySizesKb.Count -gt 0) { [Math]::Round(($bodySizesKb | Measure-Object -Average).Average, 2) } else { 0 }

Write-Host ""
Write-Host "=========================================" -ForegroundColor Green
Write-Host "  PROBE COMPLETED" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green
Write-Host ""
Write-Host "  --- Summary Statistics ---" -ForegroundColor Cyan
Write-Host ("  Total Requests   : {0}" -f $Records.Count)
Write-Host ("  Success (200)    : {0}" -f $successResults.Count)
Write-Host ("  Fail (non-200)   : {0}" -f $failCount)
Write-Host ("  Slow (>3s)       : {0}" -f $slowCount)
Write-Host ("  Timeout (>8s)    : {0}" -f $timeoutCount)
Write-Host ("  p50 Latency      : {0} ms" -f $p50)
Write-Host ("  p95 Latency      : {0} ms" -f $p95)
Write-Host ("  Max Latency      : {0} ms" -f $maxLatency)
Write-Host ("  Body Size (min)  : {0} KB" -f $bodySizeMin)
Write-Host ("  Body Size (max)  : {0} KB" -f $bodySizeMax)
Write-Host ("  Body Size (avg)  : {0} KB" -f $bodySizeAvg)
Write-Host ""
Write-Host "  CSV written to: $CsvPath" -ForegroundColor Green
Write-Host ""

exit 0
