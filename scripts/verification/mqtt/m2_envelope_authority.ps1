# m2_envelope_authority.ps1 — TASK-051 M2 Envelope + Authority acceptance.
# Real Mosquitto broker + real TLS + real SignedEnvelopeV1 codec; decision
# codes from the Authority Engine (provider inputs are in-memory doubles).
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m2_envelope_authority.ps1

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$container = 'aegisdrive-m2-mosquitto-test'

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

Write-Host '=== M2 Envelope + Authority acceptance ==='

# ---- 1. static + unit ----
Push-Location $workers
try {
  go build ./internal/messaging/... ./internal/authority/ 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./internal/messaging/... ./internal/authority/ 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./internal/messaging/... ./internal/authority/ -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-unit' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 2. PKI (reuse M1 generator if absent) ----
if (-not (Test-Path (Join-Path $secrets 'broker.pem'))) {
  & powershell -ExecutionPolicy Bypass -File (Join-Path $deploy 'scripts\generate-mqtt-certs.ps1') -Force
  if ($LASTEXITCODE -ne 0) { throw 'PKI generation failed' }
}
Assert-Check 'pki-generated' (Test-Path (Join-Path $secrets 'ca.pem'))

# ---- 3. real broker ----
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

# ---- 4. env for integration test ----
$env:M1_CA   = Join-Path $secrets 'ca.pem'
$env:M1_CERT = Join-Path $secrets 'vehicle-veh001.pem'
$env:M1_KEY  = Join-Path $secrets 'vehicle-veh001.key'

# ---- 5. decision matrix over REAL broker ----
Push-Location $workers
try {
  $out = go test -tags m2integration -run 'TestM2DecisionMatrix|TestM2RealBrokerEnvelopeTransport' -count=1 -v ./internal/messaging/mqtt/ 2>&1
  $out | ForEach-Object { Write-Host $_ }
  $text = ($out | Out-String)
  Assert-Check 'decision-matrix' (($LASTEXITCODE -eq 0) -and ($text -match 'PASS: TestM2DecisionMatrix') -and ($text -match 'PASS: TestM2RealBrokerEnvelopeTransport')) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 6. cleanup ----
docker rm -f $container 2>$null | Out-Null

Write-Host ''
Write-Host '=== M2 ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M2 acceptance FAILED' }
Write-Host 'M2_ENVELOPE_AUTHORITY_ACCEPTANCE_PASS'