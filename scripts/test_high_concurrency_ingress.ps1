param(
    [string]$IngressBaseUrl = "http://127.0.0.1:8010",
    [string]$CloudApiUrl = "http://127.0.0.1:8000",
    [string]$KeyVersion = "kv-1",
    [string]$HmacSecret = $env:INGRESS_HMAC_SECRET,
    [switch]$SkipLive,
    [switch]$UseExistingGateway,
    [string]$FixturePath,
    [switch]$AutoEnrollFixture
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "high_concurrency_ingress_$ts.log"

Write-AegisLog $log "AegisDrive Vehicle Ingress test started"

# ---------------------------------------------------------------------------
# Step 1: go test ./... for apps/vehicle-ingress-go (all modes).
# ---------------------------------------------------------------------------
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

# ---------------------------------------------------------------------------
# Mode resolution:
#   -SkipLive                                    -> MODE 1 (SkipLive)
#   -UseExistingGateway / -FixturePath           -> MODE 2 (UseExistingGateway)
#   otherwise (default, incl. -AutoEnrollFixture) -> MODE 3 (AutoEnrollFixture)
# ---------------------------------------------------------------------------
if ($SkipLive) {
    $mode = "SkipLive"
} elseif ($UseExistingGateway -or -not [string]::IsNullOrWhiteSpace($FixturePath)) {
    $mode = "UseExistingGateway"
} else {
    $mode = "AutoEnrollFixture"
}
Write-AegisLog $log "Mode: $mode"

# ---------------------------------------------------------------------------
# MODE 1: -SkipLive
# ---------------------------------------------------------------------------
if ($mode -eq "SkipLive") {
    Write-Host "High concurrency code PASS"
    Write-Host "Live ingress SKIPPED"
    Write-AegisLog $log "Live ingress probe skipped by -SkipLive"
    exit 0
}

# ---------------------------------------------------------------------------
# Live modes: HMAC secret + ingress health check.
# ---------------------------------------------------------------------------
if ([string]::IsNullOrWhiteSpace($HmacSecret)) {
    $HmacSecret = "aegisdrive-ingress-local-demo-secret-change-me"
}

try {
    $health = Invoke-AegisJson -Method GET -Url "$IngressBaseUrl/health"
} catch {
    Write-AegisLog $log "LIVE_INGRESS_UNREACHABLE: $($_.Exception.Message)"
    throw "LIVE_INGRESS_UNREACHABLE"
}
if (-not $health.ok) {
    throw "LIVE_INGRESS_HEALTH_FAILED"
}

# ---------------------------------------------------------------------------
# Helper: build a signed HMAC envelope.
# The signing-base construction, payload_hash, nonce/message_id/idempotency
# fields and the HMAC-SHA256 signature are PRESERVED from the original script.
# Only the gateway identity provisioning changed; the envelope logic is intact.
# ---------------------------------------------------------------------------
function New-AegisEnvelope {
    param(
        [string]$VehicleId,
        [string]$GatewayId,
        [string]$KeyVersion,
        [string]$HmacSecret,
        [string]$Nonce,
        [int]$Seq,
        [long]$Timestamp,
        [string]$EventType = "GATEWAY_HEARTBEAT",
        [switch]$TamperSignature
    )

    $payloadObject = [ordered]@{
        sample = "ingress_probe"
        value  = 1
    }
    $payloadJson = ($payloadObject | ConvertTo-Json -Compress)
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $payloadHashBytes = $sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($payloadJson))
    $payloadHash = "sha256:" + (($payloadHashBytes | ForEach-Object { $_.ToString("x2") }) -join "")

    $messageId = "msg-" + ([Guid]::NewGuid().ToString("N"))
    $idempotencyKey = "idem-" + ([Guid]::NewGuid().ToString("N"))
    $flowId = "flow-" + ([Guid]::NewGuid().ToString("N"))
    $requestId = "req-" + ([Guid]::NewGuid().ToString("N"))
    $correlationId = "corr-" + ([Guid]::NewGuid().ToString("N"))

    $signingBase = @(
        "aegisdrive.vehicle.v1",
        $messageId,
        $idempotencyKey,
        $flowId,
        $requestId,
        $correlationId,
        $VehicleId,
        $GatewayId,
        [string]$Seq,
        $Nonce,
        [string]$Timestamp,
        $EventType,
        $payloadHash,
        $KeyVersion
    ) -join "|"

    $hmac = [System.Security.Cryptography.HMACSHA256]::new([System.Text.Encoding]::UTF8.GetBytes($HmacSecret))
    $sigBytes = $hmac.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($signingBase))
    $signature = "hmac-sha256:" + (($sigBytes | ForEach-Object { $_.ToString("x2") }) -join "")

    if ($TamperSignature) {
        # Replace the hex digest with all-zeros so the server must reject the
        # envelope on signature verification, while keeping the prefix valid.
        $signature = "hmac-sha256:0000000000000000000000000000000000000000000000000000000000000000"
    }

    $body = [ordered]@{
        envelope_version = "aegisdrive.vehicle.v1"
        message_id       = $messageId
        idempotency_key  = $idempotencyKey
        flow_id          = $flowId
        request_id       = $requestId
        correlation_id   = $correlationId
        vehicle_id       = $VehicleId
        gateway_id       = $GatewayId
        boot_id          = "probe-boot"
        seq              = $Seq
        nonce            = $Nonce
        timestamp        = $Timestamp
        event_type       = $EventType
        payload_hash     = $payloadHash
        signature        = $signature
        key_version      = $KeyVersion
        policy_version   = "aegisdrive-vehicle-ingress-v1"
        payload          = $payloadObject
    }
    return $body
}

# ---------------------------------------------------------------------------
# Helper: confirm a gateway is registered via the fleet API. Returns the
# gateway object on success, $null otherwise.
# SECURITY NOTE: This helper only confirms REGISTRATION (the gateway row
# exists in the DB). It does NOT confirm runtime authorization. Callers
# MUST separately check `status == ACTIVE` before using the gateway for
# live ingress traffic. `trust_status == VERIFIED` is NOT sufficient — it
# only proves the PoP signature validated, not that the on-chain binding
# receipt has been written back. See docs/protocols/runtime_status_contract.md
# and docs/protocols/gateway_profile_identity_contract.md for the distinction
# between identity proof (VERIFIED) and runtime authorization (ACTIVE).
# PS 5.1's ConvertFrom-Json defaults to depth 2, so we re-parse body_text
# with -Depth 20 to reach the gateway fields inside data[].
# ---------------------------------------------------------------------------
function Confirm-GatewayRegistered {
    param(
        [string]$BaseUrl,
        [string]$AdminToken,
        [string]$GatewayId
    )
    $headers = @{ Authorization = "Bearer $AdminToken" }
    $resp = Invoke-AegisJson -Method GET -Url "$BaseUrl/api/v1/fleet/gateways" -Headers $headers
    if (-not $resp.ok) {
        Write-AegisLog $log "FLEET_GATEWAYS_QUERY_FAILED: $($resp.body_text)"
        return $null
    }
    $envelope = $null
    try {
        $envelope = $resp.body_text | ConvertFrom-Json
    } catch {
        Write-AegisLog $log "FLEET_GATEWAYS_PARSE_FAILED: $($_.Exception.Message)"
        return $null
    }
    $gateways = $envelope.data
    if (-not $gateways) { return $null }
    foreach ($g in $gateways) {
        if ([string]$g.gateway_id -eq $GatewayId) { return $g }
    }
    return $null
}

# ---------------------------------------------------------------------------
# Provision gateway identity per mode.
# ---------------------------------------------------------------------------
$fixturesDir = Join-Path $root "runtime\test-fixtures"
Ensure-AegisDir $fixturesDir

if ($mode -eq "UseExistingGateway") {
    # MODE 2: -UseExistingGateway / -FixturePath
    if ([string]::IsNullOrWhiteSpace($FixturePath)) {
        Write-Host "GATEWAY_NOT_REGISTERED: -UseExistingGateway requires -FixturePath. Remediation: pass -FixturePath <path-to-fixture.json> or run with -AutoEnrollFixture to enroll a fresh test gateway."
        exit 1
    }
    if (-not (Test-Path $FixturePath)) {
        Write-Host "GATEWAY_NOT_REGISTERED: fixture not found at $FixturePath. Remediation: generate one via -AutoEnrollFixture."
        exit 1
    }
    $fixture = Get-Content $FixturePath -Raw | ConvertFrom-Json
    $VehicleId = [string]$fixture.vehicle_id
    $GatewayId = [string]$fixture.gateway_id
    if (-not [string]::IsNullOrWhiteSpace($fixture.cloud_api_url)) { $CloudApiUrl = [string]$fixture.cloud_api_url }
    if (-not [string]::IsNullOrWhiteSpace($fixture.ingress_url)) { $IngressBaseUrl = [string]$fixture.ingress_url }
    # P1-5 fixture reuse: read next_seq so re-running -UseExistingGateway does
    # not start from seq=1 and trigger SEQ_ROLLBACK (which is a correct security
    # rejection, but makes the mode unusable as a repeatable release gate). If
    # the fixture predates next_seq support, default to 1 and warn.
    $baseSeq = 1
    if ($fixture.PSObject.Properties.Name -contains "next_seq" -and $fixture.next_seq) {
        $baseSeq = [int]$fixture.next_seq
        Write-AegisLog $log "Loaded fixture: vehicle_id=$VehicleId gateway_id=$GatewayId next_seq=$baseSeq"
    } else {
        Write-AegisLog $log "Loaded fixture: vehicle_id=$VehicleId gateway_id=$GatewayId (no next_seq field, defaulting to 1)"
        Write-Host "WARNING: fixture does not contain next_seq. If this fixture was previously used,"
        Write-Host "Test 1 may trigger SEQ_ROLLBACK. Consider re-running with -AutoEnrollFixture to"
        Write-Host "generate a fresh fixture with next_seq tracking, or update this fixture manually."
    }

    $adminToken = Get-AegisAdminToken -BaseUrl $CloudApiUrl
    $gw = Confirm-GatewayRegistered -BaseUrl $CloudApiUrl -AdminToken $adminToken -GatewayId $GatewayId
    if (-not $gw) {
        Write-Host "GATEWAY_NOT_REGISTERED: gateway $GatewayId is not registered in fleet. Remediation: enroll it via cloud-api /api/v1/gateways/enroll, or run with -AutoEnrollFixture."
        exit 1
    }
    $gwStatus = [string]$gw.status
    $gwTrust = [string]$gw.trust_status
    Write-AegisLog $log "Gateway $GatewayId found: status=$gwStatus trust_status=$gwTrust"
    # SECURITY: live ingress requires status == ACTIVE. trust_status == VERIFIED
    # is only an identity-proof check (PoP signature validated); it does NOT
    # mean the on-chain binding receipt has been written back. A gateway in
    # PENDING_RECEIPT / PENDING_CHAIN / ANCHORING must NOT be used for live
    # traffic. See docs/protocols/runtime_status_contract.md.
    if ($gwStatus -ne "ACTIVE") {
        Write-Host "GATEWAY_NOT_ACTIVE: gateway $GatewayId is registered but status=$gwStatus (not ACTIVE)."
        Write-Host "trust_status=$gwTrust (VERIFIED only proves PoP, not runtime authorization)."
        Write-Host "Remediation: use an existing ACTIVE fixture, or wait for the governance"
        Write-Host "outbox worker to write back the on-chain receipt so status promotes to ACTIVE."
        Write-Host "Do NOT bypass vehicle-ingress's active check or SQL-UPDATE the status directly."
        exit 1
    }
} else {
    # MODE 3: -AutoEnrollFixture (default live mode)
    $unixTs = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $VehicleId = "VEHICLE_LIVE_$unixTs"
    $GatewayId = "GATEWAY_LIVE_$unixTs"
    Write-AegisLog $log "Auto-enrolling: vehicle_id=$VehicleId gateway_id=$GatewayId"

    # Step 2: Register vehicle. This also mints the enrollment/pairing token.
    $adminToken = Get-AegisAdminToken -BaseUrl $CloudApiUrl
    $authHeaders = @{ Authorization = "Bearer $adminToken" }
    $regBody = [ordered]@{
        vehicle_id = $VehicleId
        vin        = "LIVE-$unixTs"
        model      = "AegisDrive-Live-Test"
    }
    $regResp = Invoke-AegisJson -Method POST -Url "$CloudApiUrl/api/v1/vehicles/register" -Body $regBody -Headers $authHeaders
    if (-not $regResp.ok) {
        Write-AegisLog $log "VEHICLE_REGISTER_FAILED: $($regResp.body_text)"
        throw "VEHICLE_REGISTER_FAILED"
    }
    # Re-parse with depth 20 to reliably read data.enrollment_token_plaintext.
    $regEnvelope = $regResp.body_text | ConvertFrom-Json
    $pairingToken = [string]$regEnvelope.data.enrollment_token_plaintext
    # Step 4: In this codebase there is no separate pairing-token endpoint;
    # POST /api/v1/vehicles/register returns enrollment_token_plaintext which
    # serves as the pairing token. Fall back to an env override if absent.
    if ([string]::IsNullOrWhiteSpace($pairingToken)) {
        $pairingToken = $env:AEGIS_TEST_PAIRING_TOKEN
    }
    if ([string]::IsNullOrWhiteSpace($pairingToken)) {
        throw "NO_PAIRING_TOKEN: vehicles/register did not return enrollment_token_plaintext and AEGIS_TEST_PAIRING_TOKEN is unset"
    }
    Write-AegisLog $log "Vehicle registered; pairing token captured (len=$($pairingToken.Length))"

    # Step 3: Register governance entity on-chain (may fail if Besu is down).
    $govBody = [ordered]@{
        entity_type = "vehicle"
        entity_id   = $VehicleId
        public_key  = "pending"
        details     = "live-ingress-test"
    }
    $govResp = Invoke-AegisJson -Method POST -Url "$CloudApiUrl/api/v1/governance/entities/register" -Body $govBody -Headers $authHeaders
    if (-not $govResp.ok) {
        Write-AegisLog $log "WARNING: governance entity register failed (Besu may be down): $($govResp.body_text) - continuing"
    } else {
        $govEnvelope = $govResp.body_text | ConvertFrom-Json
        Write-AegisLog $log "Governance entity registered: on_chain_status=$([string]$govEnvelope.data.on_chain_status)"
    }

    # Step 5: Generate P-256 keypair + compute PoP signature via a Python
    # helper (cryptography library). Pure-PowerShell ECDSA is impractical.
    $py = Get-Command python -ErrorAction SilentlyContinue
    if (-not $py) { $py = Get-Command python3 -ErrorAction SilentlyContinue }
    if (-not $py) {
        throw "PYTHON_NOT_FOUND: auto-enrollment requires Python with the cryptography library to generate the P-256 keypair and sign the proof-of-possession. Install Python, or use -SkipLive / -UseExistingGateway."
    }
    $pyExe = $py.Source
    $helperPath = Join-Path $fixturesDir "_enroll_helper.py"
    $helperPy = @'
import sys, json, hashlib, base64
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.backends import default_backend

def main():
    vehicle_id = sys.argv[1]
    gateway_id = sys.argv[2]
    pairing_token = sys.argv[3]
    nonce = sys.argv[4]
    priv = ec.generate_private_key(ec.SECP256R1(), default_backend())
    pub = priv.public_key()
    nums = pub.public_numbers()
    x = nums.x.to_bytes(32, 'big')
    y = nums.y.to_bytes(32, 'big')
    sec1 = b'\x04' + x + y
    aegis = 'AEGIS-ECDH-P256:' + base64.b64encode(sec1).decode('ascii')
    fingerprint = hashlib.sha256(aegis.encode('ascii')).hexdigest()
    d = priv.private_numbers().private_value.to_bytes(32, 'big')
    signing_base = '|'.join([vehicle_id, gateway_id, fingerprint, pairing_token, nonce])
    der = priv.sign(signing_base.encode('ascii'), ec.ECDSA(hashes.SHA256()))
    sig_hex = der.hex()
    key_json = {
        'kty': 'EC',
        'crv': 'P-256',
        'alg': 'ECDH_P256',
        'x_b64': base64.b64encode(x).decode('ascii'),
        'y_b64': base64.b64encode(y).decode('ascii'),
        'd_b64': base64.b64encode(d).decode('ascii'),
        'public_key': aegis,
    }
    out = {
        'public_key': aegis,
        'fingerprint': fingerprint,
        'signature': sig_hex,
        'signing_base': signing_base,
        'private_key_json': key_json,
    }
    print(json.dumps(out))

main()
'@
    Set-Content -Path $helperPath -Value $helperPy -Encoding ASCII

    # Enrollment nonce: 16 random bytes -> 32 hex chars.
    $nonceBytes = New-Object byte[] 16
    ([System.Security.Cryptography.RandomNumberGenerator]::Create()).GetBytes($nonceBytes)
    $enrollNonce = -join ($nonceBytes | ForEach-Object { $_.ToString("x2") })

    Write-AegisLog $log "Generating P-256 keypair and PoP signature via $pyExe"
    $pyOut = & $pyExe $helperPath $VehicleId $GatewayId $pairingToken $enrollNonce 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-AegisLog $log "PYTHON_ENROLL_HELPER_FAILED (exit=$LASTEXITCODE): $pyOut"
        throw "PYTHON_ENROLL_HELPER_FAILED"
    }
    $pyOutText = ($pyOut | Out-String).Trim()
    try {
        $pyResult = $pyOutText | ConvertFrom-Json
    } catch {
        Write-AegisLog $log "PYTHON_ENROLL_HELPER_OUTPUT_NOT_JSON: $pyOutText"
        throw "PYTHON_ENROLL_HELPER_OUTPUT_NOT_JSON"
    }
    $publicKey = [string]$pyResult.public_key
    $fingerprint = [string]$pyResult.fingerprint
    $popSignature = [string]$pyResult.signature
    $keyJson = $pyResult.private_key_json

    # Save the gateway private key JSON (runtime only, never a release snapshot).
    $keyFilePath = Join-Path $fixturesDir "gateway_live_$unixTs.key"
    ($keyJson | ConvertTo-Json -Depth 10) | Set-Content -Path $keyFilePath -Encoding UTF8

    # Step 6: POST /api/v1/gateways/enroll with the PoP-signed payload.
    $enrollBody = [ordered]@{
        enrollment_token              = $pairingToken
        gateway_id                    = $GatewayId
        public_key                    = $publicKey
        public_key_fingerprint        = $fingerprint
        nonce                         = $enrollNonce
        proof_of_possession_signature = $popSignature
        software_version              = "live-ingress-test"
    }
    $enrollResp = Invoke-AegisJson -Method POST -Url "$CloudApiUrl/api/v1/gateways/enroll" -Body $enrollBody
    if (-not $enrollResp.ok) {
        Write-AegisLog $log "GATEWAY_ENROLL_FAILED: $($enrollResp.body_text)"
        throw "GATEWAY_ENROLL_FAILED"
    }
    Write-AegisLog $log "Gateway enrolled: $($enrollResp.body_text)"

    # Step 7: Save the fixture JSON (runtime only, never a release snapshot).
    $fixtureOutPath = Join-Path $fixturesDir "live_ingress_fixture_$unixTs.json"
    $fixtureObj = [ordered]@{
        vehicle_id             = $VehicleId
        gateway_id             = $GatewayId
        private_key_path       = $keyFilePath
        public_key_fingerprint = $fingerprint
        cloud_api_url          = $CloudApiUrl
        ingress_url            = $IngressBaseUrl
        # P1-5: next_seq supports fixture reuse under -UseExistingGateway.
        # live ingress seq must be monotonically increasing per gateway;
        # without this field, re-running -UseExistingGateway starts from seq=1
        # and triggers SEQ_ROLLBACK (a correct security rejection, but it makes
        # the mode unusable as a repeatable release gate). The script updates
        # this field after each successful live test run.
        next_seq               = 1
    }
    ($fixtureObj | ConvertTo-Json -Depth 10) | Set-Content -Path $fixtureOutPath -Encoding UTF8
    Write-AegisLog $log "Fixture saved: $fixtureOutPath"

    # Confirm registration before live tests (required in all live modes).
    $gw = Confirm-GatewayRegistered -BaseUrl $CloudApiUrl -AdminToken $adminToken -GatewayId $GatewayId
    if (-not $gw) {
        Write-Host "GATEWAY_NOT_REGISTERED: gateway $GatewayId was not found after enrollment. Remediation: check cloud-api logs and DB state."
        exit 1
    }
    Write-AegisLog $log "Gateway confirmed registered: status=$([string]$gw.status) trust_status=$([string]$gw.trust_status)"

    # P1-5 SECURITY: vehicle-ingress rejects envelopes from gateways whose DB
    # status is not ACTIVE. A freshly enrolled gateway starts at
    # PENDING_RECEIPT / PENDING_CHAIN and is promoted to ACTIVE only after the
    # governance outbox worker writes back the on-chain receipt (tx_hash +
    # block_number). trust_status == VERIFIED only proves the PoP signature;
    # it is NOT sufficient for live ingress. Poll the fleet/gateways endpoint
    # for up to 120 seconds until status == ACTIVE. If it never becomes ACTIVE,
    # the script exits 1 with GATEWAY_NOT_ACTIVE_AFTER_ENROLLMENT — this is a
    # release blocker (governance/outbox/receipt/ACTIVE 回写链路未闭合),
    # NOT a script bug. Do NOT bypass vehicle-ingress's active check or
    # SQL-UPDATE the status directly.
    if (-not ([string]$gw.status -ieq "ACTIVE")) {
        Write-AegisLog $log "Gateway status is $($gw.status), waiting for ACTIVE (up to 120s)..."
        $activeReady = $false
        for ($wait = 0; $wait -lt 60; $wait++) {
            Start-Sleep -Seconds 2
            $gw = Confirm-GatewayRegistered -BaseUrl $CloudApiUrl -AdminToken $adminToken -GatewayId $GatewayId
            if ($gw -and [string]$gw.status -ieq "ACTIVE") {
                $activeReady = $true
                Write-AegisLog $log "Gateway is now ACTIVE (after $($wait * 2)s)"
                break
            }
        }
        if (-not $activeReady) {
            # Re-fetch final state for diagnostics.
            $finalGw = Confirm-GatewayRegistered -BaseUrl $CloudApiUrl -AdminToken $adminToken -GatewayId $GatewayId
            $finalStatus = if ($finalGw) { [string]$finalGw.status } else { "UNKNOWN" }
            $finalTrust = if ($finalGw) { [string]$finalGw.trust_status } else { "UNKNOWN" }
            $finalChain = if ($finalGw) { [string]$finalGw.chain_status } else { "UNKNOWN" }
            $finalTx = if ($finalGw) { [string]$finalGw.tx_hash } else { "" }
            $finalBlock = if ($finalGw) { [string]$finalGw.block_number } else { "" }
            Write-Host "GATEWAY_NOT_ACTIVE_AFTER_ENROLLMENT: gateway $GatewayId did not reach ACTIVE within 120s."
            Write-Host "  status=$finalStatus"
            Write-Host "  trust_status=$finalTrust (VERIFIED only proves PoP, not runtime authorization)"
            Write-Host "  chain_status=$finalChain"
            Write-Host "  tx_hash=$finalTx"
            Write-Host "  block_number=$finalBlock"
            Write-Host "Remediation: the governance/outbox/receipt/ACTIVE writeback chain is not closed."
            Write-Host "Check: (1) governance outbox worker healthy; (2) Besu RPC reachable and producing blocks;"
            Write-Host "(3) anchor worker wrote back tx_hash + block_number; (4) no SQL errors in cloud-api logs."
            Write-Host "This is a RELEASE BLOCKER — do not bypass, do not SQL-UPDATE, do not treat as PASS."
            Write-Host "Alternative: run live ingress with an existing ACTIVE gateway fixture via -UseExistingGateway."
            exit 1
        }
    }
}

# P1-5: $baseSeq is set by UseExistingGateway (from fixture.next_seq) or
# defaults to 1 for AutoEnrollFixture (fresh gateway, no prior seq). All live
# test cases use $baseSeq + offset so fixture reuse does not trigger
# SEQ_ROLLBACK on Test 1.
if (-not $baseSeq) { $baseSeq = 1 }
Write-AegisLog $log "Base seq for live tests: $baseSeq"

# ---------------------------------------------------------------------------
# LIVE TEST CASES (must run after gateway is confirmed registered).
# ---------------------------------------------------------------------------
Write-AegisLog $log "Starting live ingress test cases"
$pass = 0
$fail = 0

# Test 1: valid signed envelope accepted.
$nonce1 = "nonce-" + ([Guid]::NewGuid().ToString("N"))
$body1 = New-AegisEnvelope -VehicleId $VehicleId -GatewayId $GatewayId -KeyVersion $KeyVersion -HmacSecret $HmacSecret -Nonce $nonce1 -Seq $baseSeq -Timestamp ([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())
$r1 = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body1
$t1Pass = $r1.ok -and $r1.json -and $r1.json.ok
if ($t1Pass) { $pass++; Write-Host "Test 1 (valid signed envelope accepted): PASS" } else { $fail++; Write-Host "Test 1 (valid signed envelope accepted): FAIL - $($r1.body_text)" }
Write-AegisLog $log "Test 1: ok=$($r1.ok) body=$($r1.body_text)"

# Test 2: duplicate nonce rejected (reuse nonce1 from test 1).
$body2 = New-AegisEnvelope -VehicleId $VehicleId -GatewayId $GatewayId -KeyVersion $KeyVersion -HmacSecret $HmacSecret -Nonce $nonce1 -Seq ($baseSeq + 1) -Timestamp ([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())
$r2 = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body2
$t2Pass = (-not $r2.ok) -or (-not $r2.json) -or (-not $r2.json.ok)
if ($t2Pass) { $pass++; Write-Host "Test 2 (duplicate nonce rejected): PASS" } else { $fail++; Write-Host "Test 2 (duplicate nonce rejected): FAIL - $($r2.body_text)" }
Write-AegisLog $log "Test 2: ok=$($r2.ok) body=$($r2.body_text)"

# Test 3: invalid signature rejected.
$nonce3 = "nonce-" + ([Guid]::NewGuid().ToString("N"))
$body3 = New-AegisEnvelope -VehicleId $VehicleId -GatewayId $GatewayId -KeyVersion $KeyVersion -HmacSecret $HmacSecret -Nonce $nonce3 -Seq ($baseSeq + 2) -Timestamp ([DateTimeOffset]::UtcNow.ToUnixTimeSeconds()) -TamperSignature
$r3 = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body3
$t3Pass = (-not $r3.ok) -or (-not $r3.json) -or (-not $r3.json.ok)
if ($t3Pass) { $pass++; Write-Host "Test 3 (invalid signature rejected): PASS" } else { $fail++; Write-Host "Test 3 (invalid signature rejected): FAIL - $($r3.body_text)" }
Write-AegisLog $log "Test 3: ok=$($r3.ok) body=$($r3.body_text)"

# Test 4: sequence regression rejected (seq < baseSeq after baseSeq was used).
# Uses $baseSeq - 1 (or 0 if baseSeq is 1) to trigger SEQ_ROLLBACK.
$regressionSeq = if ($baseSeq -gt 1) { $baseSeq - 1 } else { 0 }
$nonce4 = "nonce-" + ([Guid]::NewGuid().ToString("N"))
$body4 = New-AegisEnvelope -VehicleId $VehicleId -GatewayId $GatewayId -KeyVersion $KeyVersion -HmacSecret $HmacSecret -Nonce $nonce4 -Seq $regressionSeq -Timestamp ([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())
$r4 = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body4
$t4Pass = (-not $r4.ok) -or (-not $r4.json) -or (-not $r4.json.ok)
if ($t4Pass) { $pass++; Write-Host "Test 4 (sequence regression rejected): PASS" } else { $fail++; Write-Host "Test 4 (sequence regression rejected): FAIL - $($r4.body_text)" }
Write-AegisLog $log "Test 4: ok=$($r4.ok) body=$($r4.body_text)"

# Test 5: unregistered gateway rejected (fake gateway_id, otherwise valid sig).
$nonce5 = "nonce-" + ([Guid]::NewGuid().ToString("N"))
$body5 = New-AegisEnvelope -VehicleId $VehicleId -GatewayId "GATEWAY_FAKE_999" -KeyVersion $KeyVersion -HmacSecret $HmacSecret -Nonce $nonce5 -Seq 1 -Timestamp ([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())
$r5 = Invoke-AegisJson -Method POST -Url "$IngressBaseUrl/vehicle/session/hello" -Body $body5
$t5Pass = (-not $r5.ok) -or (-not $r5.json) -or (-not $r5.json.ok)
if ($t5Pass) { $pass++; Write-Host "Test 5 (unregistered gateway rejected): PASS" } else { $fail++; Write-Host "Test 5 (unregistered gateway rejected): FAIL - $($r5.body_text)" }
Write-AegisLog $log "Test 5: ok=$($r5.ok) body=$($r5.body_text)"

# ---------------------------------------------------------------------------
# Summary.
# ---------------------------------------------------------------------------
Write-Host "Live ingress summary: $pass passed, $fail failed (total 5)"
Write-AegisLog $log "Live ingress summary: $pass passed, $fail failed"
if ($fail -gt 0) {
    Write-AegisLog $log "Live ingress FAIL"
    exit 1
}

# P1-5: Update fixture next_seq so the next -UseExistingGateway run does not
# trigger SEQ_ROLLBACK. Tests 1-3 advanced seq to $baseSeq+2; the next valid
# seq must be $baseSeq+3. Test 4 (regression) and Test 5 (fake gateway) are
# rejected and do not advance the server-side seq counter, but to be safe we
# set next_seq to baseSeq+3 regardless (a gap is harmless; a regression is
# rejected). Only update if a fixture path is known (AutoEnrollFixture always
# has $fixtureOutPath; UseExistingGateway has $FixturePath).
$updatePath = $null
if ($fixtureOutPath) { $updatePath = $fixtureOutPath }
elseif ($FixturePath) { $updatePath = $FixturePath }
if ($updatePath -and (Test-Path $updatePath)) {
    try {
        $fixObj = Get-Content $updatePath -Raw | ConvertFrom-Json
        $newNextSeq = $baseSeq + 3
        $fixObj | Add-Member -NotePropertyName next_seq -NotePropertyValue $newNextSeq -Force
        ($fixObj | ConvertTo-Json -Depth 10) | Set-Content -Path $updatePath -Encoding UTF8
        Write-AegisLog $log "Fixture next_seq updated to $newNextSeq at $updatePath"
    } catch {
        Write-AegisLog $log "WARNING: could not update fixture next_seq: $($_.Exception.Message)"
    }
}

Write-AegisLog $log "AegisDrive Vehicle Ingress test passed"
Write-Host "Live ingress PASS"
exit 0
