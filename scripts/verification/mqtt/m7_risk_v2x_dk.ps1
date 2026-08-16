# m7_risk_v2x_dk.ps1 — TASK-056 M7 Risk/V2X/DigitalKey acceptance.
# Real MySQL (33308) + real Mosquitto (TLS 8883). Revocation notify +
# risk/security/v2x event ingestion + HTTPS blob data plane.
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m7_risk_v2x_dk.ps1

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$broker = 'aegisdrive-m7-mosquitto-test'
$mysql = 'aegisdrive-m7-mysql-test'

$env:HTTPS_PROXY = 'http://127.0.0.1:7890'
$env:HTTP_PROXY  = 'http://127.0.0.1:7890'
$env:GOPROXY     = 'https://proxy.golang.org,direct'

$results = [System.Collections.Generic.List[string]]::new()
function Assert-Check {
  param([string]$name, [bool]$ok, [string]$detail = '')
  $r = if ($ok) { 'PASS' } else { 'FAIL' }
  $results.Add($name + '=' + $r + ' ' + $detail)
  Write-Host ('[' + $r + '] ' + $name + ' ' + $detail)
  if (-not $ok) { throw 'acceptance failed: ' + $name }
}

Write-Host '=== M7 Risk/V2X/DigitalKey acceptance ==='

# ---- 1. static + unit (incl. existing dk/v2x regression) ----
Push-Location $workers
try {
  go build ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/... -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-unit' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 2. real MySQL ----
docker rm -f $mysql 2>$null | Out-Null
docker run -d --name $mysql -p 127.0.0.1:33308:3306 -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=aegisdrive_rm2_test -e MYSQL_USER=aegis_rm2_test -e MYSQL_PASSWORD=rm2_test_pw_2026 mysql:8.4 2>&1 | ForEach-Object { Write-Host $_ }
Start-Sleep -Seconds 15
$mysqlUp = docker inspect -f '{{.State.Running}}' $mysql 2>$null
Assert-Check 'mysql-running' ($mysqlUp -eq 'true')
$mysqlReady = $false
for ($i = 0; $i -lt 30; $i++) {
  $t = docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 -e 'SELECT 1' aegisdrive_rm2_test 2>$null
  if ($LASTEXITCODE -eq 0) { $mysqlReady = $true; Write-Host 'mysql-ready'; break }
  Start-Sleep -Seconds 2
}
Assert-Check 'mysql-accepting' $mysqlReady

# ---- 3. real broker (test-enhanced ACL) ----
if (-not (Test-Path (Join-Path $secrets 'broker.pem'))) {
  & powershell -ExecutionPolicy Bypass -File (Join-Path $deploy 'scripts\generate-mqtt-certs.ps1') -Force
  if ($LASTEXITCODE -ne 0) { throw 'PKI generation failed' }
}
$cloudKey = Join-Path $secrets 'cloud-operator.key'
$cloudCert = Join-Path $secrets 'cloud-operator.pem'
if (-not (Test-Path $cloudCert)) {
  openssl req -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -keyout $cloudKey -out (Join-Path $env:TEMP 'cloud.csr') -nodes -subj '/CN=cloud-operator' 2>&1 | Out-Null
  Set-Content -Path (Join-Path $env:TEMP 'cloud.ext') -Value 'subjectAltName=DNS:cloud-operator'
  openssl x509 -req -in (Join-Path $env:TEMP 'cloud.csr') -CA (Join-Path $secrets 'ca.pem') -CAkey (Join-Path $secrets 'ca.key') -CAcreateserial -out $cloudCert -days 3650 -extfile (Join-Path $env:TEMP 'cloud.ext') 2>&1 | Out-Null
  Remove-Item (Join-Path $env:TEMP 'cloud.csr'),(Join-Path $env:TEMP 'cloud.ext') -ErrorAction SilentlyContinue
}
$testAcl = Join-Path $repo '_m7_test_acl.txt'
$aclLines = @(
  'user vehicle_VEH-001',
  'topic write aegisdrive/v1/vehicles/VEH-001/telemetry',
  'topic write aegisdrive/v1/vehicles/VEH-001/presence',
  'topic write aegisdrive/v1/vehicles/VEH-001/events/#',
  'topic write aegisdrive/v1/vehicles/VEH-001/v2x/#',
  'topic write aegisdrive/v1/vehicles/VEH-001/commands/result',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/commands/request',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/notify',
  'topic read aegisdrive/v1/vehicles/VEH-001/policy/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/credentials/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/digital-key/#',
  '',
  'user cloud-operator',
  'topic write aegisdrive/v1/vehicles/VEH-001/commands/request',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/notify',
  'topic write aegisdrive/v1/vehicles/VEH-001/policy/update',
  'topic write aegisdrive/v1/vehicles/VEH-001/credentials/revoke',
  'topic write aegisdrive/v1/vehicles/VEH-001/digital-key/notify',
  'topic read aegisdrive/v1/vehicles/VEH-001/events/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/v2x/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/commands/result',
  'topic read aegisdrive/v1/vehicles/VEH-001/telemetry',
  'topic read aegisdrive/v1/vehicles/VEH-001/presence'
)
Set-Content -Path $testAcl -Value $aclLines
docker rm -f $broker 2>$null | Out-Null
$hostPort = '127.0.0.1:' + $brokerPort + ':8883'
$volArgs = @(
  '-v', ((Join-Path $deploy 'mosquitto\mosquitto.conf') + ':/mosquitto/config/mosquitto.conf:ro'),
  '-v', ($testAcl + ':/mosquitto/config/mosquitto.acl:ro'),
  '-v', ((Join-Path $secrets 'ca.pem') + ':/mosquitto/config/ca.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.pem') + ':/mosquitto/config/broker.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.key') + ':/mosquitto/config/broker.key:ro')
)
docker run -d --name $broker -p $hostPort @volArgs eclipse-mosquitto:2.0 2>&1 | ForEach-Object { Write-Host $_ }
Start-Sleep -Seconds 3
$brokerUp = docker inspect -f '{{.State.Running}}' $broker 2>$null
Assert-Check 'broker-running' ($brokerUp -eq 'true')

# ---- 4. env ----
$env:M1_CA   = Join-Path $secrets 'ca.pem'
$env:M1_CERT = Join-Path $secrets 'vehicle-veh001.pem'
$env:M1_KEY  = Join-Path $secrets 'vehicle-veh001.key'
$env:M1_BROKER = 'tls://127.0.0.1:' + $brokerPort
$env:M1_CLIENT = 'vehicle_VEH-001'
$env:M5_CLOUD_CERT = Join-Path $secrets 'cloud-operator.pem'
$env:M5_CLOUD_KEY  = Join-Path $secrets 'cloud-operator.key'

# ---- 5. full integration tests ----
Push-Location $workers
try {
  $out = go test -tags=m7integration -run 'TestM7' -count=1 -v ./internal/messaging/mqtt/ 2>&1
  $out | ForEach-Object { Write-Host $_ }
  $text = ($out | Out-String)
  $ok = ($LASTEXITCODE -eq 0) -and ($text -match 'PASS: TestM7RevokeDeliveredToVehicle') -and ($text -match 'PASS: TestM7EventIngest')
  Assert-Check 'revoke-and-events-loop' $ok ('exit=' + $LASTEXITCODE)
  Assert-Check 'vehicle-received-revoke' ($text -match 'VEHICLE_RECEIVED_REVOKE')
  Assert-Check 'risk-event' ($text -match 'RISK_EVENT_OK')
  Assert-Check 'security-event' ($text -match 'SECURITY_EVENT_OK')
  Assert-Check 'v2x-evidence' ($text -match 'V2X_EVIDENCE_OK')
  Assert-Check 'forged-denied' ($text -match 'EVENT_FORGED_DENIED')
} finally { Pop-Location }

# ---- 6. DB snapshots ----
$snapDK = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT key_id,vehicle_id,status FROM digital_key_authorizations' 2>$null | Out-String
$snapRisk = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT vehicle_id,event_id,event_type,severity FROM risk_events' 2>$null | Out-String
$snapSec = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT vehicle_id,event_id,event_type FROM security_events' 2>$null | Out-String
$snapV2X = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT vehicle_id,evidence_id FROM v2x_evidence_metadata' 2>$null | Out-String
Write-Host '--- digital_key_authorizations ---'
Write-Host $snapDK
Write-Host '--- risk_events ---'
Write-Host $snapRisk
Write-Host '--- security_events ---'
Write-Host $snapSec
Write-Host '--- v2x_evidence_metadata ---'
Write-Host $snapV2X

# ---- 7. cleanup ----
docker rm -f $broker,$mysql 2>$null | Out-Null
Remove-Item -Force $testAcl -ErrorAction SilentlyContinue

Write-Host ''
Write-Host '=== M7 ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M7 acceptance FAILED' }
Write-Host 'M7_RISK_V2X_DK_ACCEPTANCE_PASS'