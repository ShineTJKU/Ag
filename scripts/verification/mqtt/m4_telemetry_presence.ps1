# m4_telemetry_presence.ps1 — TASK-053 M4 Telemetry + Presence acceptance.
# Real MySQL (mysql:8.4, 33308) + real Mosquitto (TLS 8883) + real KERI store.
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m4_telemetry_presence.ps1

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$broker = 'aegisdrive-m4-mosquitto-test'
$mysql = 'aegisdrive-m4-mysql-test'
$mysqlPort = 33308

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

Write-Host '=== M4 Telemetry + Presence acceptance ==='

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

# ---- 3. real broker ----
if (-not (Test-Path (Join-Path $secrets 'broker.pem'))) {
  & powershell -ExecutionPolicy Bypass -File (Join-Path $deploy 'scripts\generate-mqtt-certs.ps1') -Force
  if ($LASTEXITCODE -ne 0) { throw 'PKI generation failed' }
}
docker rm -f $broker 2>$null | Out-Null
$hostPort = '127.0.0.1:' + $brokerPort + ':8883'
$volArgs = @(
  '-v', ((Join-Path $deploy 'mosquitto\mosquitto.conf') + ':/mosquitto/config/mosquitto.conf:ro'),
  '-v', ((Join-Path $deploy 'mosquitto\mosquitto.acl') + ':/mosquitto/config/mosquitto.acl:ro'),
  '-v', ((Join-Path $secrets 'ca.pem') + ':/mosquitto/config/ca.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.pem') + ':/mosquitto/config/broker.pem:ro'),
  '-v', ((Join-Path $secrets 'broker.key') + ':/mosquitto/config/broker.key:ro')
)
docker run -d --name $broker -p $hostPort @volArgs eclipse-mosquitto:2.0 2>&1 | ForEach-Object { Write-Host $_ }
Start-Sleep -Seconds 3
$brokerUp = docker inspect -f '{{.State.Running}}' $broker 2>$null
Assert-Check 'broker-running' ($brokerUp -eq 'true')

# ---- 4. real-DB + real-KERI integration tests ----
Push-Location $workers
try {
  $out = go test -tags=m4integration -run 'TestM4' -count=1 -v ./internal/messaging/mqtt/ 2>&1
  $out | ForEach-Object { Write-Host $_ }
  $text = ($out | Out-String)
  $ok = ($LASTEXITCODE -eq 0) -and ($text -match 'PASS: TestM4PresenceStateFlow') -and ($text -match 'PASS: TestM4TelemetryFastPathIngest')
  Assert-Check 'real-keri-telemetry-presence' $ok ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 5. DB snapshots for evidence ----
$env:MYSQL_PWD='rm2_test_pw_2026'
$snapPresence = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT vehicle_id,state,mqtt_client_id,keri_aid FROM vehicle_presence' 2>$null | Out-String
$snapTelemetry = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT vehicle_id,summary_date,message_count FROM telemetry_summaries' 2>$null | Out-String
$snapKERI = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e 'SELECT aid,current_sn FROM kel_current_state' 2>$null | Out-String
Write-Host '--- vehicle_presence ---'
Write-Host $snapPresence
Write-Host '--- telemetry_summaries ---'
Write-Host $snapTelemetry
Write-Host '--- kel_current_state ---'
Write-Host $snapKERI

# ---- 6. cleanup ----
docker rm -f $broker,$mysql 2>$null | Out-Null

Write-Host ''
Write-Host '=== M4 ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M4 acceptance FAILED' }
Write-Host 'M4_TELEMETRY_PRESENCE_ACCEPTANCE_PASS'