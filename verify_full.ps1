$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

# ---------------------------------------------------------------------------
# verify_full.ps1 -- Release gate.
# Exits 0 only if ALL verification steps pass; otherwise exits 1.
# Designed for Windows PowerShell 5.1.
# ---------------------------------------------------------------------------

# Safely walk a nested PSCustomObject path (e.g. data.access_token).
# Returns $null if any segment is missing or not an object.
function Get-JsonPath {
    param(
        [Parameter(Mandatory = $false)]
        $obj,
        [Parameter(Mandatory = $true)]
        [string[]]$path
    )
    $current = $obj
    foreach ($p in $path) {
        if ($null -eq $current) { return $null }
        if (-not ($current -is [System.Management.Automation.PSCustomObject])) { return $null }
        if ($current.PSObject.Properties.Name -notcontains $p) { return $null }
        $current = $current.$p
    }
    return $current
}

# Returns $true only if $json is an object with a `success` property equal to $true.
function Test-JsonSuccess {
    param($json)
    $s = Get-JsonPath $json @('success')
    return ($s -eq $true)
}

# Central checked request helper. Throws on any HTTP error, non-2xx status, or
# network exception -- never swallows. On success returns a hashtable with
# ok, status_code, json (if JSON), and body_text.
function Invoke-CheckedRequest {
    param(
        [Parameter(Mandatory = $true)]
        [ValidateSet('GET', 'POST')]
        [string]$Method,

        [Parameter(Mandatory = $true)]
        [string]$Url,

        [Parameter(Mandatory = $false)]
        [string]$Body,

        [Parameter(Mandatory = $false)]
        [hashtable]$Headers,

        [Parameter(Mandatory = $true)]
        [string]$StepName,

        [Parameter(Mandatory = $false)]
        [int]$TimeoutSec = 10
    )

    try {
        $requestParams = @{
            Uri             = $Url
            Method          = $Method
            UseBasicParsing = $true
            TimeoutSec      = $TimeoutSec
            ErrorAction     = 'Stop'
        }
        if ($Body) {
            $requestParams.Body = $Body
            $requestParams.ContentType = 'application/json'
        }
        if ($Headers) {
            $requestParams.Headers = $Headers
        }

        $r = Invoke-WebRequest @requestParams

        $status = [int]$r.StatusCode
        if ($status -lt 200 -or $status -ge 300) {
            throw "HTTP $status returned for step '$StepName' at $Url. Body: $($r.Content)"
        }

        $result = @{
            ok          = $true
            status_code = $status
            json        = $null
            body_text   = "$($r.Content)"
        }

        $contentType = ''
        if ($r.Headers -and $r.Headers['Content-Type']) {
            $contentType = "$($r.Headers['Content-Type'])"
        }
        if ($contentType -match 'application/json') {
            $result.json = ConvertFrom-Json $r.Content
        }

        return $result
    }
    catch {
        $statusStr = ''
        $bodyStr = ''
        if ($_.Exception.Response) {
            try { $statusStr = "$([int]$_.Exception.Response.StatusCode)" } catch { }
            try {
                $stream = $_.Exception.Response.GetResponseStream()
                $reader = New-Object System.IO.StreamReader($stream)
                $bodyStr = $reader.ReadToEnd()
                $reader.Close()
            } catch { }
        }
        $msg = "Step '$StepName' failed at $Url"
        if ($statusStr) { $msg += " (HTTP $statusStr)" }
        if ($bodyStr)   { $msg += ". Response body: $bodyStr" }
        $msg += ". Error: $($_.Exception.Message)"
        throw $msg
    }
}

# ---------------------------------------------------------------------------
# Counters
# ---------------------------------------------------------------------------
$passCount  = 0
$failCount  = 0
$failures   = @()
$adminToken = ''

# ---------------------------------------------------------------------------
# Step 1: Cloud API health
# ---------------------------------------------------------------------------
Write-Output "=== Step 1: Cloud API health ==="
try {
    $resp = Invoke-CheckedRequest -Method GET -Url 'http://127.0.0.1:8000/health' -StepName 'Cloud API health' -TimeoutSec 5
    if ($resp.status_code -ne 200) {
        throw "Expected status 200, got $($resp.status_code)"
    }
    if (-not (Test-JsonSuccess $resp.json)) {
        throw "json.success is not true. Body: $($resp.body_text)"
    }
    $passCount++
    Write-Output "PASS: status=$($resp.status_code), success=$($resp.json.success)"
} catch {
    $failCount++
    $failures += 'Cloud API health'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Step 2: Console Web login (proxy)
# ---------------------------------------------------------------------------
Write-Output "=== Step 2: Console Web login (proxy) ==="
try {
    $body = @{ username = 'admin'; password = 'aegisdrive_admin_2025' } | ConvertTo-Json -Compress -Depth 20
    $resp = Invoke-CheckedRequest -Method POST -Url 'http://127.0.0.1:5173/api/v1/auth/login' -Body $body -StepName 'Console Web login' -TimeoutSec 10
    if ($resp.status_code -ne 200) {
        throw "Expected status 200, got $($resp.status_code)"
    }
    if (-not (Test-JsonSuccess $resp.json)) {
        throw "json.success is not true. Body: $($resp.body_text)"
    }
    $token = Get-JsonPath $resp.json @('data', 'access_token')
    if (-not $token) {
        throw "access_token missing or empty. Body: $($resp.body_text)"
    }
    $adminToken = "$token"
    $passCount++
    Write-Output "PASS: status=$($resp.status_code), token_len=$($adminToken.Length)"
} catch {
    $failCount++
    $failures += 'Console Web login'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Step 3: Gateway health
# ---------------------------------------------------------------------------
Write-Output "=== Step 3: Gateway health ==="
try {
    $resp = Invoke-CheckedRequest -Method GET -Url 'http://127.0.0.1:8200/health' -StepName 'Gateway health' -TimeoutSec 5
    if ($resp.status_code -ne 200) {
        throw "Expected status 200, got $($resp.status_code)"
    }
    $passCount++
    Write-Output "PASS: status=$($resp.status_code)"
} catch {
    $failCount++
    $failures += 'Gateway health'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Step 4: Besu blockNumber
# ---------------------------------------------------------------------------
Write-Output "=== Step 4: Besu blockNumber ==="
try {
    $body = @{ jsonrpc = '2.0'; method = 'eth_blockNumber'; params = @(); id = 1 } | ConvertTo-Json -Compress -Depth 20
    $resp = Invoke-CheckedRequest -Method POST -Url 'http://127.0.0.1:8545' -Body $body -StepName 'Besu blockNumber' -TimeoutSec 10
    if ($resp.status_code -ne 200) {
        throw "Expected status 200, got $($resp.status_code)"
    }
    $blockResult = Get-JsonPath $resp.json @('result')
    if (-not $blockResult) {
        throw "result missing or empty. Body: $($resp.body_text)"
    }
    if ("$blockResult" -eq '0x0') {
        throw "result is 0x0 (no blocks mined). Body: $($resp.body_text)"
    }
    $passCount++
    Write-Output "PASS: status=$($resp.status_code), blockNumber=$($blockResult)"
} catch {
    $failCount++
    $failures += 'Besu blockNumber'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Step 5: Evidence Anchor status (requires admin token from step 2)
# ---------------------------------------------------------------------------
Write-Output "=== Step 5: Evidence Anchor status ==="
try {
    if (-not $adminToken) {
        throw "No admin token available from step 2 (cascading failure)"
    }
    $headers = @{ Authorization = "Bearer $adminToken" }
    $resp = Invoke-CheckedRequest -Method GET -Url 'http://127.0.0.1:8000/api/v1/evidence/status' -Headers $headers -StepName 'Evidence Anchor status' -TimeoutSec 10
    if ($resp.status_code -ne 200) {
        throw "Expected status 200, got $($resp.status_code)"
    }
    if (-not (Test-JsonSuccess $resp.json)) {
        throw "json.success is not true. Body: $($resp.body_text)"
    }
    $passCount++
    Write-Output "PASS: status=$($resp.status_code), success=$($resp.json.success)"
} catch {
    $failCount++
    $failures += 'Evidence Anchor status'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Step 6: OTA E2E
# ---------------------------------------------------------------------------
Write-Output "=== Step 6: OTA E2E ==="
try {
    $proc = Start-Process -FilePath 'python' -ArgumentList 'verify_ota_e2e.py' -NoNewWindow -PassThru -Wait
    if ($null -eq $proc) {
        throw "Start-Process returned null for verify_ota_e2e.py"
    }
    if ($proc.ExitCode -ne 0) {
        throw "verify_ota_e2e.py exited with code $($proc.ExitCode)"
    }
    $passCount++
    Write-Output "PASS: verify_ota_e2e.py exit code 0"
} catch {
    $failCount++
    $failures += 'OTA E2E'
    Write-Output "FAIL: $($_.Exception.Message)"
}
Write-Output ""

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
Write-Output "=== SUMMARY ==="
Write-Output "PASS: $passCount"
Write-Output "FAIL: $failCount"
if ($failures.Count -gt 0) {
    Write-Output "Failed steps:"
    foreach ($f in $failures) {
        Write-Output "  - $f"
    }
}
Write-Output ""

if ($failCount -eq 0) {
    Write-Output "FULL VERIFICATION PASS"
    exit 0
} else {
    Write-Output "FULL VERIFICATION FAIL"
    exit 1
}
