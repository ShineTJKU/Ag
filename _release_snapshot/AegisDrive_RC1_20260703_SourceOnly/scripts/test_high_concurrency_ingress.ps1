param(
    [string]$IngressBaseUrl = "http://127.0.0.1:8010",
    [string]$GatewayId = "GATEWAY_001",
    [string]$VehicleId = "VEHICLE_001",
    [string]$KeyVersion = "kv-1",
    [string]$HmacSecret = $env:INGRESS_HMAC_SECRET,
    [switch]$SkipLive
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "high_concurrency_ingress_$ts.log"

Write-AegisLog $log "AegisDrive Vehicle Ingress test started"

$go = Get-Command go -ErrorAction SilentlyContinue
if ($go) {
    Write-AegisLog $log "Running go test for apps/vehicle-ingress-go"
    Push-Location (Join-Path $root "apps\vehicle-ingress-go")
    try {
        & go test ./... 2>&1 | Tee-Object -FilePath $log -Append | Out-Host
        if ($LASTEXITCODE -ne 0) {
            throw "VEHICLE_INGRESS_GO_TEST_FAILED"
        }
    } finally {
        Pop-Location
    }
} elseif (Get-Command docker -ErrorAction SilentlyContinue) {
    Write-AegisLog $log "GO_TOOLCHAIN_NOT_FOUND: running go test through docker golang:1.24-alpine"
    $dockerTestCmd = "docker run --rm -v `"$root/apps/vehicle-ingress-go:/app`" -w /app golang:1.24-alpine go test ./... 2>&1"
    cmd.exe /d /s /c $dockerTestCmd | Tee-Object -FilePath $log -Append | Out-Host
    if ($LASTEXITCODE -ne 0) {
        throw "VEHICLE_INGRESS_DOCKER_GO_TEST_FAILED"
    }
} else {
    Write-AegisLog $log "GO_TOOLCHAIN_AND_DOCKER_NOT_FOUND: skipping go test ./..."
}

if ($SkipLive) {
    Write-AegisLog $log "Live ingress probe skipped by -SkipLive"
    return
}

if ([string]::IsNullOrWhiteSpace($HmacSecret)) {
    $HmacSecret = "aegisdrive-ingress-local-demo-secret-change-me"
}

try {
    $health = Invoke-AegisJson -Method GET -Url "$IngressBaseUrl/health"
} catch {
    Write-AegisLog $log "LIVE_INGRESS_UNREACHABLE: $($_.Exception.Message)"
    if (-not $go) {
        throw "NO_GO_TOOLCHAIN_AND_LIVE_INGRESS_UNREACHABLE"
    }
    return
}

if (-not $health.ok) {
    throw "LIVE_INGRESS_HEALTH_FAILED"
}

$payloadObject = [ordered]@{
    sample = "ingress_probe"
    value = 1
}
$payloadJson = ($payloadObject | ConvertTo-Json -Compress)
$sha = [System.Security.Cryptography.SHA256]::Create()
$payloadHashBytes = $sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($payloadJson))
$payloadHash = "sha256:" + (($payloadHashBytes | ForEach-Object { $_.ToString("x2") }) -join "")

$nonce = "nonce-" + ([Guid]::NewGuid().ToString("N"))
$messageId = "msg-" + ([Guid]::NewGuid().ToString("N"))
$idempotencyKey = "idem-" + ([Guid]::NewGuid().ToString("N"))
$flowId = "flow-" + ([Guid]::NewGuid().ToString("N"))
$requestId = "req-" + ([Guid]::NewGuid().ToString("N"))
$correlationId = "corr-" + ([Guid]::NewGuid().ToString("N"))
$timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()

$signingBase = @(
    "aegisdrive.vehicle.v1",
    $messageId,
    $idempotencyKey,
    $flowId,
    $requestId,
    $correlationId,
    $VehicleId,
    $GatewayId,
    "1",
    $nonce,
    [string]$timestamp,
    "GATEWAY_HEARTBEAT",
    $payloadHash,
    $KeyVersion
) -join "|"

$hmac = [System.Security.Cryptography.HMACSHA256]::new([System.Text.Encoding]::UTF8.GetBytes($HmacSecret))
$sigBytes = $hmac.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($signingBase))
$signature = "hmac-sha256:" + (($sigBytes | ForEach-Object { $_.ToString("x2") }) -join "")

$body = [ordered]@{
    envelope_version = "aegisdrive.vehicle.v1"
    message_id = $messageId
    idempotency_key = $idempotencyKey
    flow_id = $flowId
    request_id = $requestId
    correlation_id = $correlationId
    vehicle_id = $VehicleId
    gateway_id = $GatewayId
    boot_id = "probe-boot"
    seq = 1
    nonce = $nonce
    timestamp = $timestamp
    event_type = "GATEWAY_HEARTBEAT"
    payload_hash = $payloadHash
    signature = $signature
    key_version = $KeyVersion
    policy_version = "aegisdrive-vehicle-ingress-v1"
    payload = $payloadObject
}

$result = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body
Write-AegisLog $log "Live ingress response: $($result.body_text)"
if (-not $result.ok -or -not $result.json.ok) {
    throw "LIVE_INGRESS_SIGNED_ENVELOPE_FAILED"
}

Write-AegisLog $log "AegisDrive Vehicle Ingress test passed"
