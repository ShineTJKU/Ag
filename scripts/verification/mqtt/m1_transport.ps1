# m1_transport.ps1 — TASK-050 M1 Transport Foundation acceptance.
# Runs against a REAL Mosquitto broker with REAL TLS (ADR-014: no fake broker).
# Requires: docker (eclipse-mosquitto:2.0), openssl, Go toolchain, pwsh 7.
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m1_transport.ps1

$ErrorActionPreference = 'Stop'
# PS 7.3+ treats native stderr as terminating under 'Stop'; disable for benign stderr.
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$container = 'aegisdrive-m1-mosquitto-test'

$env:HTTPS_PROXY = 'http://127.0.0.1:7890'
$env:HTTP_PROXY  = 'http://127.0.0.1:7890'
$env:GOPROXY     = 'https://proxy.golang.org,direct'
$env:M1_BROKER   = 'tls://127.0.0.1:' + $brokerPort
$env:M1_CLIENT   = 'vehicle_VEH-001'

$results = [System.Collections.Generic.List[string]]::new()
function Assert-Check {
  param([string]$name, [bool]$ok, [string]$detail = '')
  $r = if ($ok) { 'PASS' } else { 'FAIL' }
  $results.Add($name + '=' + $r + ' ' + $detail)
  Write-Host ('[' + $r + '] ' + $name + ' ' + $detail)
  if (-not $ok) { throw 'acceptance failed: ' + $name }
}
function Invoke-GoTest {
  param([string]$name, [string]$run, [string]$envBlock = '')
  Push-Location $workers
  try {
    if ($envBlock) { Invoke-Expression $envBlock }
    $out = go test -tags m1integration -run $run -count=1 -v ./internal/messaging/mqtt/ 2>&1
    $out | ForEach-Object { Write-Host $_ }
    $text = ($out | Out-String)
    $ok = ($LASTEXITCODE -eq 0) -and ($text -match ('PASS: ' + $run))
    Assert-Check $name $ok ('exit=' + $LASTEXITCODE)
  } finally { Pop-Location }
}

Write-Host '=== M1 Transport Foundation acceptance ==='

# ---- 1. static + unit (no broker needed) ----
Push-Location $workers
try {
  go build ./internal/messaging/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./internal/messaging/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./internal/messaging/... -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-unit' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 2. PKI ----
if (-not (Test-Path (Join-Path $secrets 'broker.pem'))) {
  & powershell -ExecutionPolicy Bypass -File (Join-Path $deploy 'scripts\generate-mqtt-certs.ps1') -Force
  if ($LASTEXITCODE -ne 0) { throw 'PKI generation failed' }
}
Assert-Check 'pki-generated' ((Test-Path (Join-Path $secrets 'ca.pem')) -and (Test-Path (Join-Path $secrets 'broker.pem')) -and (Test-Path (Join-Path $secrets 'vehicle-veh001.pem')))
Assert-Check 'private-keys-not-staged' ((git -C $repo status --porcelain -- deploy/runtime-v1/secrets | Measure-Object).Count -eq 0) 'secrets dir must be git-ignored'

# ---- 3. real broker (isolated test container) ----
docker rm -f $container 2>$null | Out-Null
$hostPort = '127.0.0.1:' + $brokerPort + ':8883'
$volArgs = @(
  '-v', ((Join-Path $deploy 'mosquitto\mosquitto.conf') + ':/mosquitto/config/mosquitto.conf:ro'),
  '-v', ((Join-Path $deploy 'mosquitto\mosquitto.acl') + ':/mosquitto/config/mosquitto.acl:ro'),
  '-v', ((Join-Path $secrets 'ca.pem') + ':/mosquitto/config/ca.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.pem') + ':/mosquitto/config/broker.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.key') + ':/mosquitto/config/broker.key:ro')
)
docker run -d --name $container -p $hostPort @volArgs eclipse-mosquitto:2.0 2>&1 | ForEach-Object { Write-Host $_ }
Start-Sleep -Seconds 3
$brokerUp = docker inspect -f '{{.State.Running}}' $container 2>$null
Assert-Check 'broker-running' ($brokerUp -eq 'true')

# ---- 4. valid cert connect + QoS1 + state (REAL TLS) ----
$env:M1_CA   = Join-Path $secrets 'ca.pem'
$env:M1_CERT = Join-Path $secrets 'vehicle-veh001.pem'
$env:M1_KEY  = Join-Path $secrets 'vehicle-veh001.key'
Invoke-GoTest 'real-tls-connect-qos1' 'TestRealTLSConnectPublishSubscribe'

# ---- 5. wrong cert DENY (REAL TLS handshake) ----
$env:M1_CERT = Join-Path $secrets 'wrong-vehicle.pem'
$env:M1_KEY  = Join-Path $secrets 'wrong-vehicle.key'
Invoke-GoTest 'wrong-cert-denied' 'TestWrongCertDenied'
$env:M1_CERT = Join-Path $secrets 'vehicle-veh001.pem'
$env:M1_KEY  = Join-Path $secrets 'vehicle-veh001.key'

# ---- 6. wrong topic DENY (ACL on REAL broker) ----
# The test publishes to VEH-002; the REAL broker must log "Denied PUBLISH".
# (Mosquitto replies PUBACK rc135 without disconnecting; paho v1.4.3 cannot
# surface the reason code, so the authoritative evidence is the broker log.)
Invoke-GoTest 'wrong-topic-acl-trigger' 'TestWrongTopicACLDenied'
$aclLog = docker logs $container 2>&1 | Out-String
$aclDenied = $aclLog -match "Denied PUBLISH from vehicle_VEH-001 .*aegisdrive/v1/vehicles/VEH-002/telemetry"
Assert-Check 'wrong-topic-acl-denied' $aclDenied 'broker Denied PUBLISH (VEH-002) found in mosquitto log'

# ---- 7. reconnect PASS (REAL broker restart) ----
$reconOut = Join-Path $env:TEMP 'm1-reconnect-test.txt'
$job = Start-Job -ScriptBlock {
  param($workers, $out)
  Push-Location $workers
  $env:HTTPS_PROXY='http://127.0.0.1:7890'; $env:HTTP_PROXY='http://127.0.0.1:7890'; $env:GOPROXY='https://proxy.golang.org,direct'
  $env:M1_BROKER='tls://127.0.0.1:18883'; $env:M1_CLIENT='vehicle_VEH-001'
  $env:M1_CA = Join-Path (Split-Path $workers) '..\deploy\runtime-v1\secrets\mqtt\ca.pem'
  $env:M1_CERT = Join-Path (Split-Path $workers) '..\deploy\runtime-v1\secrets\mqtt\vehicle-veh001.pem'
  $env:M1_KEY = Join-Path (Split-Path $workers) '..\deploy\runtime-v1\secrets\mqtt\vehicle-veh001.key'
  go test -tags m1integration -run 'TestReconnectOnBrokerRestart' -count=1 -v ./internal/messaging/mqtt/ 2>&1 | Out-File -FilePath $out -Encoding UTF8
  Pop-Location
} -ArgumentList $workers, $reconOut
Start-Sleep -Seconds 6
docker restart $container 2>&1 | ForEach-Object { Write-Host $_ }
Start-Sleep -Seconds 12
Wait-Job $job -Timeout 60 | Out-Null
$reconText = if (Test-Path $reconOut) { Get-Content $reconOut -Raw } else { '' }
Write-Host $reconText
Assert-Check 'reconnect-pass' ($reconText -match 'RECONNECT_OK')

# ---- 8. cleanup ----
docker rm -f $container 2>$null | Out-Null
Remove-Item -Force $reconOut -ErrorAction SilentlyContinue

Write-Host ''
Write-Host '=== M1 TRANSPORT ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M1 acceptance FAILED' }
Write-Host 'M1_TRANSPORT_ACCEPTANCE_PASS'