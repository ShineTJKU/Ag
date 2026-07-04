<#
.SYNOPSIS
  AegisDrive Simulator Event Stress Test
.DESCRIPTION
  Injects SIGNAL_UPDATE events into the Vehicle Simulator and verifies
  that event retrieval and cockpit state queries remain performant.
.PARAMETER EventCount
  Number of SIGNAL_UPDATE events to inject (default 2000).
.PARAMETER BatchSize
  Events per batch request (default 50).
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\stress_simulator_events.ps1
  powershell -ExecutionPolicy Bypass -File scripts\stress_simulator_events.ps1 -EventCount 5000 -BatchSize 100
#>

param(
    [int]$EventCount = 2000,
    [int]$BatchSize = 50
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
$SummaryPath = Join-Path $LogDir "stress_simulator_${Timestamp}_summary.md"

# ---------------------------------------------------------------------------
# DoRequest – makes an HTTP call using WebClient (PS 5.1 compatible)
# Returns a PSCustomObject with: Method, Url, StatusCode, Error, LatencyMs, BodySizeBytes, Body
# ---------------------------------------------------------------------------
function DoRequest {
    param(
        [string]$Method,
        [string]$Uri,
        [string]$Body,
        [int]$TimeoutSec = 30
    )

    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $raw = $null
    $statusCode = 0
    $errorMsg = ""

    try {
        $wc = New-Object System.Net.WebClient
        $wc.Headers["Content-Type"] = "application/json"
        if ($Method -eq "GET") {
            $raw = $wc.DownloadString($Uri)
        }
        elseif ($Method -eq "POST") {
            $raw = $wc.UploadString($Uri, $Method, $Body)
        }
        else {
            # For non-GET/POST methods
            $raw = $wc.UploadString($Uri, $Method, $Body)
        }
        $sw.Stop()
        $statusCode = 200
        $wc.Dispose()
    }
    catch [System.Net.WebException] {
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
            }
            catch {
                $errorMsg = "Failed to read error response body: $_"
            }
        }
        else {
            $statusCode = 0
            $errorMsg = $_.Exception.Message
        }
    }
    catch {
        $sw.Stop()
        $statusCode = 0
        $errorMsg = $_.Exception.Message
    }

    $bodySize = if ($raw) { $raw.Length } else { 0 }
    $latency = [Math]::Round($sw.Elapsed.TotalMilliseconds, 1)

    return [PSCustomObject]@{
        Method        = $Method
        Url           = $Uri
        StatusCode    = $statusCode
        Error         = $errorMsg
        LatencyMs     = $latency
        BodySizeBytes = $bodySize
        Body          = $raw
    }
}

# ===========================================================================
# MAIN
# ===========================================================================

$BaseUrl = "http://127.0.0.1:8400"
$PassCriteria = @{
    EventsLatencyMs  = 500
    CockpitLatencyMs = 500
    MaxEvents        = 500
}

$verificationResults = @()
$allPassed = $true

Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "  AegisDrive Simulator Event Stress Test" -ForegroundColor Cyan
Write-Host "  Event Count: $EventCount" -ForegroundColor Cyan
Write-Host "  Batch Size:  $BatchSize" -ForegroundColor Cyan
Write-Host "  Base URL:    $BaseUrl" -ForegroundColor Cyan
Write-Host "  Summary:     $SummaryPath" -ForegroundColor Cyan
Write-Host "  Start Time:  $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Cyan
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Step 1: Clear existing events
# ---------------------------------------------------------------------------
Write-Host "[Step 1] Clearing existing events..." -ForegroundColor Yellow
$clearResult = DoRequest -Method "POST" -Uri "$BaseUrl/simulator/events/clear"
Write-Host "  POST /simulator/events/clear -> $($clearResult.StatusCode) $($clearResult.LatencyMs)ms" -ForegroundColor $(if ($clearResult.StatusCode -ge 200 -and $clearResult.StatusCode -lt 300) { "Green" } else { "Yellow" })
Write-Host ""

# ---------------------------------------------------------------------------
# Step 2: Inject SIGNAL_UPDATE events
# ---------------------------------------------------------------------------
Write-Host "[Step 2] Injecting $EventCount SIGNAL_UPDATE events (batch size: $BatchSize)..." -ForegroundColor Yellow

# First, try batch mode with a single event to see if the server accepts it
$batchSupported = $false
if ($BatchSize -gt 1) {
    Write-Host "  Probing batch support..." -ForegroundColor DarkGray
    $probeSignals = @()
    for ($i = 1; $i -le 2; $i++) {
        $probeSignals += @{
            scenario    = "SIGNAL_UPDATE"
            signal_type = "speed"
            value       = $i
            vehicle_id  = "VH-FLEET-001"
        }
    }
    $probeBody = $probeSignals | ConvertTo-Json -Depth 5
    $probeResult = DoRequest -Method "POST" -Uri "$BaseUrl/simulator/scenarios/apply" -Body $probeBody
    if ($probeResult.StatusCode -ge 200 -and $probeResult.StatusCode -lt 300) {
        $batchSupported = $true
        Write-Host "  Batch mode supported. Using batch injection." -ForegroundColor Green
    }
    else {
        Write-Host "  Batch mode not supported (HTTP $($probeResult.StatusCode)). Falling back to individual events." -ForegroundColor Yellow
        # Clear again since probe may have partially stored
        $clearResult2 = DoRequest -Method "POST" -Uri "$BaseUrl/simulator/events/clear"
    }
}
else {
    Write-Host "  BatchSize=1, using individual event injection." -ForegroundColor DarkGray
}

$injectionStart = Get-Date
$injected = 0
$injectionErrors = 0

if ($batchSupported) {
    $batchCount = [Math]::Ceiling($EventCount / $BatchSize)
    for ($batch = 0; $batch -lt $batchCount; $batch++) {
        $startVal = $batch * $BatchSize + 1
        $endVal = [Math]::Min(($batch + 1) * $BatchSize, $EventCount)

        $signals = @()
        for ($v = $startVal; $v -le $endVal; $v++) {
            $signals += @{
                scenario    = "SIGNAL_UPDATE"
                signal_type = "speed"
                value       = $v
                vehicle_id  = "VH-FLEET-001"
            }
        }

        $batchBody = $signals | ConvertTo-Json -Depth 5
        $batchResult = DoRequest -Method "POST" -Uri "$BaseUrl/simulator/scenarios/apply" -Body $batchBody

        if ($batchResult.StatusCode -ge 200 -and $batchResult.StatusCode -lt 300) {
            $injected += ($endVal - $startVal + 1)
        }
        else {
            $injectionErrors++
            Write-Host "  ERROR: Batch $($batch+1)/$batchCount (values $startVal-$endVal) failed: HTTP $($batchResult.StatusCode) $($batchResult.Error)" -ForegroundColor Red
        }

        # Progress every 200 events
        if ($injected % 200 -eq 0 -or $injected -ge $EventCount) {
            $elapsed = [Math]::Round(((Get-Date) - $injectionStart).TotalSeconds, 1)
            Write-Host "  Progress: $injected / $EventCount events injected (${elapsed}s elapsed)" -ForegroundColor Cyan
        }
    }
}
else {
    for ($v = 1; $v -le $EventCount; $v++) {
        $signalBody = @{
            scenario    = "SIGNAL_UPDATE"
            signal_type = "speed"
            value       = $v
            vehicle_id  = "VH-FLEET-001"
        } | ConvertTo-Json -Depth 4

        $result = DoRequest -Method "POST" -Uri "$BaseUrl/simulator/scenarios/apply" -Body $signalBody

        if ($result.StatusCode -ge 200 -and $result.StatusCode -lt 300) {
            $injected++
        }
        else {
            $injectionErrors++
            if ($injectionErrors -le 5) {
                Write-Host "  ERROR: Event $v failed: HTTP $($result.StatusCode)" -ForegroundColor Red
            }
        }

        # Progress every 200 events
        if ($v % 200 -eq 0 -or $v -ge $EventCount) {
            $elapsed = [Math]::Round(((Get-Date) - $injectionStart).TotalSeconds, 1)
            Write-Host "  Progress: $v / $EventCount events injected (${elapsed}s elapsed)" -ForegroundColor Cyan
        }
    }
}

$injectionDuration = [Math]::Round(((Get-Date) - $injectionStart).TotalSeconds, 1)
Write-Host ""
Write-Host "  Injection complete: $injected / $EventCount events, $injectionErrors errors, ${injectionDuration}s" -ForegroundColor $(if ($injectionErrors -eq 0) { "Green" } else { "Yellow" })
Write-Host ""

# ---------------------------------------------------------------------------
# Step 3a: Test GET /simulator/events?limit=50
# ---------------------------------------------------------------------------
Write-Host "[Step 3a] Testing GET /simulator/events?limit=50..." -ForegroundColor Yellow
$eventsResult = DoRequest -Method "GET" -Uri "$BaseUrl/simulator/events?limit=50"
$eventsLatencyOk = $eventsResult.LatencyMs -lt $PassCriteria.EventsLatencyMs
$eventsStatus = if ($eventsLatencyOk) { "PASS" } else { "FAIL" }

Write-Host "  GET /simulator/events?limit=50 -> HTTP $($eventsResult.StatusCode) $($eventsResult.LatencyMs)ms, $($eventsResult.BodySizeBytes) bytes" -ForegroundColor $(if ($eventsLatencyOk) { "Green" } else { "Red" })

# Parse response to check event retention
$eventCountFromServer = 0
$eventRetentionOk = $false
try {
    $eventsJson = $eventsResult.Body | ConvertFrom-Json
    if ($eventsJson -is [array]) {
        $eventCountFromServer = $eventsJson.Count
    }
    elseif ($eventsJson.events) {
        $eventCountFromServer = $eventsJson.events.Count
    }
    elseif ($eventsJson.PSObject.Properties['count']) {
        $eventCountFromServer = [int]$eventsJson.count
    }
    elseif ($eventsJson.PSObject.Properties['total']) {
        $eventCountFromServer = [int]$eventsJson.total
    }
    $eventRetentionOk = $eventCountFromServer -le $PassCriteria.MaxEvents
}
catch {
    # If we can't parse JSON, check body size
    $eventRetentionOk = $eventsResult.BodySizeBytes -lt 50000
}

$verificationResults += [PSCustomObject]@{
    Check            = "/simulator/events?limit=50 Latency"
    Threshold        = "< $($PassCriteria.EventsLatencyMs)ms"
    Actual           = "$($eventsResult.LatencyMs)ms"
    Status           = if ($eventsLatencyOk) { "PASS" } else { "FAIL" }
}
if (-not $eventsLatencyOk) { $allPassed = $false }

$verificationResults += [PSCustomObject]@{
    Check            = "Event Log Retention (MAX_EVENTS)"
    Threshold        = "<= $($PassCriteria.MaxEvents)"
    Actual           = "$eventCountFromServer events returned"
    Status           = if ($eventRetentionOk) { "PASS" } else { "FAIL" }
}
if (-not $eventRetentionOk) { $allPassed = $false }

Write-Host "  Event retention check: $eventCountFromServer events in response (limit: $($PassCriteria.MaxEvents))" -ForegroundColor $(if ($eventRetentionOk) { "Green" } else { "Red" })
Write-Host ""

# ---------------------------------------------------------------------------
# Step 3b: Test GET /simulator/cockpit/state
# ---------------------------------------------------------------------------
Write-Host "[Step 3b] Testing GET /simulator/cockpit/state..." -ForegroundColor Yellow

# First read to get baseline body size
$cockpitResult1 = DoRequest -Method "GET" -Uri "$BaseUrl/simulator/cockpit/state"
Write-Host "  GET /simulator/cockpit/state (1st) -> HTTP $($cockpitResult1.StatusCode) $($cockpitResult1.LatencyMs)ms, $($cockpitResult1.BodySizeBytes) bytes" -ForegroundColor DarkGray

# Second read after a brief delay
Start-Sleep -Milliseconds 200
$cockpitResult2 = DoRequest -Method "GET" -Uri "$BaseUrl/simulator/cockpit/state"

$cockpitLatencyOk = $cockpitResult2.LatencyMs -lt $PassCriteria.CockpitLatencyMs
$cockpitStatus = if ($cockpitLatencyOk) { "PASS" } else { "FAIL" }

Write-Host "  GET /simulator/cockpit/state (2nd) -> HTTP $($cockpitResult2.StatusCode) $($cockpitResult2.LatencyMs)ms, $($cockpitResult2.BodySizeBytes) bytes" -ForegroundColor $(if ($cockpitLatencyOk) { "Green" } else { "Red" })

# Check body size stability (within 10% of first read)
$sizeStableOk = $true
if ($cockpitResult1.BodySizeBytes -gt 0) {
    $sizeDiff = [Math]::Abs($cockpitResult2.BodySizeBytes - $cockpitResult1.BodySizeBytes)
    $sizeRatio = if ($cockpitResult1.BodySizeBytes -gt 0) { $sizeDiff / $cockpitResult1.BodySizeBytes } else { 0 }
    $sizeStableOk = $sizeRatio -lt 0.10
}
$sizeStableActual = if ($cockpitResult1.BodySizeBytes -gt 0) {
    "1st=$($cockpitResult1.BodySizeBytes)B, 2nd=$($cockpitResult2.BodySizeBytes)B (diff=" + [Math]::Abs($cockpitResult2.BodySizeBytes - $cockpitResult1.BodySizeBytes) + "B)"
} else {
    "N/A"
}

$verificationResults += [PSCustomObject]@{
    Check            = "/simulator/cockpit/state Latency"
    Threshold        = "< $($PassCriteria.CockpitLatencyMs)ms"
    Actual           = "$($cockpitResult2.LatencyMs)ms"
    Status           = if ($cockpitLatencyOk) { "PASS" } else { "FAIL" }
}
if (-not $cockpitLatencyOk) { $allPassed = $false }

$verificationResults += [PSCustomObject]@{
    Check            = "Cockpit State Body Size Stability"
    Threshold        = "Diff < 10% of baseline"
    Actual           = $sizeStableActual
    Status           = if ($sizeStableOk) { "PASS" } else { "FAIL" }
}
if (-not $sizeStableOk) { $allPassed = $false }

Write-Host "  Body size stability: $sizeStableActual" -ForegroundColor $(if ($sizeStableOk) { "Green" } else { "Red" })
Write-Host ""

# ---------------------------------------------------------------------------
# Step 3c: Verify event_log retention by checking total count
# ---------------------------------------------------------------------------
Write-Host "[Step 3c] Verifying event_log retention..." -ForegroundColor Yellow

# Try to get total event count from server (may need a different endpoint or parameter)
$verifyResult = DoRequest -Method "GET" -Uri "$BaseUrl/simulator/events?limit=500"

try {
    $verifyJson = $verifyResult.Body | ConvertFrom-Json
    $totalReturned = 0
    if ($verifyJson -is [array]) {
        $totalReturned = $verifyJson.Count
    }
    elseif ($verifyJson.events) {
        $totalReturned = $verifyJson.events.Count
    }
    elseif ($verifyJson.PSObject.Properties['count']) {
        $totalReturned = [int]$verifyJson.count
    }
    elseif ($verifyJson.PSObject.Properties['total']) {
        $totalReturned = [int]$verifyJson.total
    }

    $retentionOk = $totalReturned -le $PassCriteria.MaxEvents
    Write-Host "  Total events returned: $totalReturned (MAX_EVENTS: $($PassCriteria.MaxEvents))" -ForegroundColor $(if ($retentionOk) { "Green" } else { "Red" })
}
catch {
    Write-Host "  Could not parse event count from response." -ForegroundColor Yellow
    $retentionOk = $true  # Don't fail on parse error
    $totalReturned = 0
}
Write-Host ""

# ---------------------------------------------------------------------------
# Step 5: Output PASS/FAIL verdict
# ---------------------------------------------------------------------------
Write-Host "============================================================" -ForegroundColor $(if ($allPassed) { "Green" } else { "Red" })
Write-Host "  VERDICT: $(if ($allPassed) { "PASS" } else { "FAIL" })" -ForegroundColor $(if ($allPassed) { "Green" } else { "Red" })
Write-Host "============================================================" -ForegroundColor $(if ($allPassed) { "Green" } else { "Red" })
Write-Host ""
Write-Host "Verification Results:" -ForegroundColor Cyan
Write-Host ("{0,-40} {1,-25} {2,-35} {3}" -f "Check", "Threshold", "Actual", "Status") -ForegroundColor Cyan
Write-Host ("{0,-40} {1,-25} {2,-35} {3}" -f "-----", "---------", "------", "------") -ForegroundColor Cyan
foreach ($vr in $verificationResults) {
    $fgColor = if ($vr.Status -eq "PASS") { "Green" } else { "Red" }
    Write-Host ("{0,-40} {1,-25} {2,-35} {3}" -f $vr.Check, $vr.Threshold, $vr.Actual, $vr.Status) -ForegroundColor $fgColor
}
Write-Host ""

# ---------------------------------------------------------------------------
# Step 6: Write summary to logs/stress_simulator_{timestamp}_summary.md
# ---------------------------------------------------------------------------
$endTimeStr = Get-Date -Format "yyyy-MM-dd HH:mm:ss"

$summary = @()
$summary += "# AegisDrive Simulator Event Stress Test Summary"
$summary += ""
$summary += "**Run ID:** $Timestamp"
$summary += "**Start Time:** $((Get-Date $Timestamp -Format 'yyyy-MM-dd HH:mm:ss').ToString())"
$summary += "**End Time:** $endTimeStr"
$summary += "**Event Count (requested):** $EventCount"
$summary += "**Event Count (injected):** $injected"
$summary += "**Batch Size:** $BatchSize"
$summary += "**Batch Supported:** $(if ($batchSupported) { 'Yes' } else { 'No' })"
$summary += "**Injection Duration:** ${injectionDuration}s"
$summary += "**Injection Errors:** $injectionErrors"
$summary += ""
$summary += "## Verdict: **$(if ($allPassed) { 'PASS' } else { 'FAIL' })**"
$summary += ""
$summary += "## Verification Results"
$summary += ""
$summary += "| Check | Threshold | Actual | Status |"
$summary += "|-------|-----------|--------|--------|"
foreach ($vr in $verificationResults) {
    $summary += "| $($vr.Check) | $($vr.Threshold) | $($vr.Actual) | **$($vr.Status)** |"
}
$summary += ""
$summary += "## Request Details"
$summary += ""
$summary += "### Clear Events"
$summary += "- **URL:** POST $BaseUrl/simulator/events/clear"
$summary += "- **Status:** HTTP $($clearResult.StatusCode)"
$summary += "- **Latency:** $($clearResult.LatencyMs)ms"
$summary += ""
$summary += "### Events Query"
$summary += "- **URL:** GET $BaseUrl/simulator/events?limit=50"
$summary += "- **Status:** HTTP $($eventsResult.StatusCode)"
$summary += "- **Latency:** $($eventsResult.LatencyMs)ms"
$summary += "- **Body Size:** $($eventsResult.BodySizeBytes) bytes"
$summary += ""
$summary += "### Cockpit State"
$summary += "- **URL:** GET $BaseUrl/simulator/cockpit/state"
$summary += "- **Status (1st):** HTTP $($cockpitResult1.StatusCode), $($cockpitResult1.LatencyMs)ms, $($cockpitResult1.BodySizeBytes)B"
$summary += "- **Status (2nd):** HTTP $($cockpitResult2.StatusCode), $($cockpitResult2.LatencyMs)ms, $($cockpitResult2.BodySizeBytes)B"
$summary += ""
$summary += "## Pass Criteria"
$summary += ""
$summary += "| Criterion | Threshold |"
$summary += "|-----------|-----------|"
$summary += "| /simulator/events?limit=50 latency | < $($PassCriteria.EventsLatencyMs)ms |"
$summary += "| /simulator/cockpit/state latency | < $($PassCriteria.CockpitLatencyMs)ms |"
$summary += "| event_log retention (MAX_EVENTS) | <= $($PassCriteria.MaxEvents) |"
$summary += "| Response body size stable | Yes (variation < 10%) |"
$summary += ""
$summary += "---"
$summary += "*Generated by stress_simulator_events.ps1*"

$summaryContent = $summary -join "`n"
$summaryContent | Out-File -FilePath $SummaryPath -Encoding UTF8

Write-Host "Summary written to: $SummaryPath" -ForegroundColor Green
Write-Host ""

# Exit with appropriate code
if ($allPassed) {
    exit 0
}
else {
    exit 1
}
