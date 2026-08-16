# m3_inbox_outbox.ps1 — TASK-052 M3 Inbox/Outbox acceptance.
# Real MySQL (mysql:8.4, port 33308) + real Mosquitto (TLS 8883).
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m3_inbox_outbox.ps1

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$broker = 'aegisdrive-m3-mosquitto-test'
$mysql = 'aegisdrive-m3-mysql-test'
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

Write-Host '=== M3 Inbox + Outbox acceptance ==='

# ---- 1. static + unit (no external deps) ----
Push-Location $workers
try {
  go build ./internal/messaging/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./internal/messaging/... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./internal/messaging/outbox/... ./internal/messaging/inbox/... -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-unit' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 2. real MySQL (isolated test instance) ----
docker rm -f $mysql 2>$null | Out-Null
docker run -d --name $mysql -p 127.0.0.1:${mysqlPort}:3306 -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=aegisdrive_rm2_test -e MYSQL_USER=aegis_rm2_test -e MYSQL_PASSWORD=rm2_test_pw_2026 mysql:8.4 2>&1 | ForEach-Object { Write-Host $_ }
# wait for mysql readiness (container running + TCP accepting)
Start-Sleep -Seconds 15
$mysqlUp = docker inspect -f '{{.State.Running}}' $mysql 2>$null
Assert-Check 'mysql-running' ($mysqlUp -eq 'true')
$mysqlReady = $false
for ($i = 0; $i -lt 30; $i++) {
  $test = docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 -e 'SELECT 1' aegisdrive_rm2_test 2>$null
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

# ---- 4. real-DB integration tests (inbox dedup + outbox flow + broker-down retry) ----
Push-Location $workers
try {
  $out = go test -tags=integration -run 'TestM3' -count=1 -v ./internal/messaging/inbox/ ./internal/messaging/outbox/ 2>&1
  $out | ForEach-Object { Write-Host $_ }
  $text = ($out | Out-String)
  $ok = ($LASTEXITCODE -eq 0) -and ($text -match 'PASS: TestM3InboxDedup') -and ($text -match 'PASS: TestM3OutboxPublishFlow') -and ($text -match 'PASS: TestM3OutboxBrokerDownRetry')
  Assert-Check 'real-db-inbox-outbox' $ok ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }

# ---- 5. DB snapshots for evidence ----
$env:MYSQL_PWD='rm2_test_pw_2026'
$snap1 = & docker exec $mysql mysql -h127.0.0.1 -uaegis_rm2_test aegisdrive_rm2_test -e 'SELECT message_id,status,attempt_count,worker_id FROM message_outbox ORDER BY id' 2>&1 | Out-String
$snap2 = & docker exec $mysql mysql -h127.0.0.1 -uaegis_rm2_test aegisdrive_rm2_test -e 'SELECT message_id,status,decision_code FROM message_inbox ORDER BY message_id' 2>&1 | Out-String
Write-Host '--- message_outbox ---'
Write-Host $snap1
Write-Host '--- message_inbox ---'
Write-Host $snap2
$env:OUTBOX_SNAPSHOT = $snap1
$env:INBOX_SNAPSHOT = $snap2

# ---- 6. cleanup ----
docker rm -f $broker,$mysql 2>$null | Out-Null

Write-Host ''
Write-Host '=== M3 ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M3 acceptance FAILED' }
Write-Host 'M3_INBOX_OUTBOX_ACCEPTANCE_PASS'