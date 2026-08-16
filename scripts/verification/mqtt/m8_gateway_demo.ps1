# m8_gateway_demo.ps1 — TASK-057 M8 Deployable Vehicle-Cloud Connectivity Runtime E2E.
# Full closed loop: HTTP (demo-api) -> outbox -> mqtt-publisher -> broker ->
# gateway-v3 (MQTT channel) -> decision chain + executor -> result ->
# mqtt-ingress -> inbox -> cloud state. Real Mosquitto + real MySQL.
# Usage: pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m8_gateway_demo.ps1

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$workers = Join-Path $repo 'apps\cloud-workers-go'
$deploy  = Join-Path $repo 'deploy\runtime-v1'
$secrets = Join-Path $deploy 'secrets\mqtt'
$brokerPort = 18883
$broker = 'aegisdrive-m8-mosquitto-test'
$mysql = 'aegisdrive-m8-mysql-test'
$demoApiPort = 8300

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

Write-Host '=== M8 Deployable Vehicle-Cloud Connectivity Runtime E2E ==='

# ---- 1. static + unit (all three modules) ----
Push-Location $workers
try {
  go build ./... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build-workers' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet-workers' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./internal/messaging/... ./internal/authority/... -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-workers' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
} finally { Pop-Location }
Push-Location (Join-Path $repo 'apps\trusted-gateway-v3')
try {
  go build ./... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-build-gateway' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go vet ./... 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-vet-gateway' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
  go test ./... -count=1 2>&1 | ForEach-Object { Write-Host $_ }
  Assert-Check 'go-test-gateway' ($LASTEXITCODE -eq 0) ('exit=' + $LASTEXITCODE)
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

# ---- 3. real broker (test-enhanced ACL: cloud-operator + gateway vehicle) ----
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
# gateway vehicle cert (CN=gateway-{id}) for the gateway MQTT client
$gwKey = Join-Path $secrets 'gateway.key'
$gwCert = Join-Path $secrets 'gateway.pem'
if (-not (Test-Path $gwCert)) {
  openssl req -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -keyout $gwKey -out (Join-Path $env:TEMP 'gw.csr') -nodes -subj '/CN=gateway-01' 2>&1 | Out-Null
  Set-Content -Path (Join-Path $env:TEMP 'gw.ext') -Value 'subjectAltName=DNS:gateway-01'
  openssl x509 -req -in (Join-Path $env:TEMP 'gw.csr') -CA (Join-Path $secrets 'ca.pem') -CAkey (Join-Path $secrets 'ca.key') -CAcreateserial -out $gwCert -days 3650 -extfile (Join-Path $env:TEMP 'gw.ext') 2>&1 | Out-Null
  Remove-Item (Join-Path $env:TEMP 'gw.csr'),(Join-Path $env:TEMP 'gw.ext') -ErrorAction SilentlyContinue
}
$testAcl = Join-Path $repo '_m8_test_acl.txt'
$aclLines = @(
  'user cloud-operator',
  'topic write aegisdrive/v1/vehicles/VEH-001/commands/request',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/notify',
  'topic write aegisdrive/v1/vehicles/VEH-001/policy/update',
  'topic write aegisdrive/v1/vehicles/VEH-001/credentials/revoke',
  'topic write aegisdrive/v1/vehicles/VEH-001/digital-key/notify',
  'topic read aegisdrive/v1/vehicles/VEH-001/commands/result',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/progress',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/result',
  'topic read aegisdrive/v1/vehicles/VEH-001/telemetry',
  'topic read aegisdrive/v1/vehicles/VEH-001/presence',
  'topic read aegisdrive/v1/vehicles/VEH-001/events/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/v2x/#',
  '',
  'user gateway-01',
  'topic write aegisdrive/v1/vehicles/VEH-001/commands/result',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/progress',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/result',
  'topic write aegisdrive/v1/vehicles/VEH-001/telemetry',
  'topic write aegisdrive/v1/vehicles/VEH-001/presence',
  'topic read aegisdrive/v1/vehicles/VEH-001/commands/request',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/notify',
  'topic read aegisdrive/v1/vehicles/VEH-001/policy/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/credentials/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/digital-key/#',
  '',
  'user vehicle_VEH-001',
  'topic read aegisdrive/v1/vehicles/VEH-001/commands/result',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/progress',
  'topic read aegisdrive/v1/vehicles/VEH-001/ota/result',
  'topic read aegisdrive/v1/vehicles/VEH-001/telemetry',
  'topic read aegisdrive/v1/vehicles/VEH-001/presence',
  'topic read aegisdrive/v1/vehicles/VEH-001/events/#',
  'topic read aegisdrive/v1/vehicles/VEH-001/v2x/#',
  'topic write aegisdrive/v1/vehicles/VEH-001/commands/request',
  'topic write aegisdrive/v1/vehicles/VEH-001/ota/notify',
  'topic write aegisdrive/v1/vehicles/VEH-001/policy/update',
  'topic write aegisdrive/v1/vehicles/VEH-001/credentials/revoke',
  'topic write aegisdrive/v1/vehicles/VEH-001/digital-key/notify'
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

# ---- 4. env for all processes ----
$env:MQTT_BROKER_URL = 'tls://127.0.0.1:' + $brokerPort
$env:MQTT_CA_FILE = Join-Path $secrets 'ca.pem'
$env:MYSQL_DSN = 'aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true'
$env:MQTT_CLOUD_CERT = Join-Path $secrets 'cloud-operator.pem'
$env:MQTT_CLOUD_KEY = Join-Path $secrets 'cloud-operator.key'
$env:MQTT_VEHICLE_CERT = Join-Path $secrets 'vehicle-veh001.pem'
$env:MQTT_VEHICLE_KEY = Join-Path $secrets 'vehicle-veh001.key'

# ---- 5. start processes (demo-api, publisher, ingress, gateway) ----
$procLogs = Join-Path $repo 'm8_runtime_logs'
New-Item -ItemType Directory -Force -Path $procLogs | Out-Null

# demo-api (cloud HTTP entry -> outbox)
$env:LISTEN_ADDR = '127.0.0.1:' + $demoApiPort
$env:VEHICLE_ID = 'VEH-001'
$env:MQTT_SIGNER_KEY = Join-Path $repo 'm8_demo_signer.key'
Push-Location $workers
try {
  $demoApi = Start-Process -FilePath (Join-Path (Get-Location) 'cmd\m8-demo-api\m8-demo-api.exe') -ArgumentList '' -WorkingDirectory (Join-Path $workers 'cmd\m8-demo-api') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $procLogs 'demo-api.log') -RedirectStandardError (Join-Path $procLogs 'demo-api.err.log')
} finally { Pop-Location }
Start-Sleep -Seconds 4
Assert-Check 'demo-api-running' (-not $demoApi.HasExited) 'pid=' + $demoApi.Id

# publisher (outbox -> MQTT)
Push-Location $workers
try {
  $env:MQTT_CLOUD_CERT = Join-Path $secrets 'cloud-operator.pem'
  $env:MQTT_CLOUD_KEY = Join-Path $secrets 'cloud-operator.key'
  $env:WORKER_ID = 'mqtt-publisher'
  $publisher = Start-Process -FilePath (Join-Path (Get-Location) 'cmd\mqtt-publisher\mqtt-publisher.exe') -WorkingDirectory (Join-Path $workers 'cmd\mqtt-publisher') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $procLogs 'publisher.log') -RedirectStandardError (Join-Path $procLogs 'publisher.err.log')
} finally { Pop-Location }
Start-Sleep -Seconds 4
Assert-Check 'publisher-running' (-not $publisher.HasExited) 'pid=' + $publisher.Id

# ingress (MQTT -> inbox -> business)
Push-Location $workers
try {
  $env:MQTT_VEHICLE_CERT = Join-Path $secrets 'vehicle-veh001.pem'
  $env:MQTT_VEHICLE_KEY = Join-Path $secrets 'vehicle-veh001.key'
  $env:AEGIS_SIGNER_KEY = Join-Path $repo 'm8_demo_signer.key'
  $env:WORKER_ID = 'mqtt-ingress'
  $ingress = Start-Process -FilePath (Join-Path (Get-Location) 'cmd\mqtt-ingress\mqtt-ingress.exe') -WorkingDirectory (Join-Path $workers 'cmd\mqtt-ingress') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $procLogs 'ingress.log') -RedirectStandardError (Join-Path $procLogs 'ingress.err.log')
} finally { Pop-Location }
Start-Sleep -Seconds 4
Assert-Check 'ingress-running' (-not $ingress.HasExited) 'pid=' + $ingress.Id

# gateway v3 (MQTT vehicle channel + web console)
$env:AEGIS_DEMO_TRUTH = '1'
$env:AEGIS_TRUST_ANCHOR_PEM = 'demo-anchor' # demo mode: not cryptographically enforced
$env:AEGIS_LISTEN_ADDR = '127.0.0.1:8090'
$env:AEGIS_GATEWAY_ID = 'gw-01'
$env:AEGIS_VEHICLE_ID = 'VEH-001'
$env:AEGIS_VEHICLE_BACKEND = 'simulator'
$env:AEGIS_MQTT_BROKER_URL = $env:MQTT_BROKER_URL
$env:AEGIS_MQTT_CA_FILE = $env:MQTT_CA_FILE
$env:AEGIS_MQTT_CERT_FILE = Join-Path $secrets 'gateway.pem'
$env:AEGIS_MQTT_KEY_FILE = Join-Path $secrets 'gateway.key'
$env:AEGIS_MQTT_CLIENT_ID = 'gateway-01'
$env:AEGIS_MQTT_SIGNER_KEY = Join-Path $repo 'm8_demo_signer.key'
Push-Location (Join-Path $repo 'apps\trusted-gateway-v3')
try {
  $gateway = Start-Process -FilePath (Join-Path (Get-Location) 'gateway.exe') -WorkingDirectory (Join-Path $repo 'apps\trusted-gateway-v3') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $procLogs 'gateway.log') -RedirectStandardError (Join-Path $procLogs 'gateway.err.log')
} finally { Pop-Location }
Start-Sleep -Seconds 6
Assert-Check 'gateway-running' (-not $gateway.HasExited) 'pid=' + $gateway.Id

# ---- 6. E2E: Remote Command ----
$cmdBody = @{ type = 'door.unlock'; payload = @{ action = 'door.unlock' } } | ConvertTo-Json -Depth 3
$cmdResp = Invoke-RestMethod -Method Post -Uri ('http://127.0.0.1:' + $demoApiPort + '/commands') -ContentType 'application/json' -Body $cmdBody
Write-Host ('COMMAND_CREATED ' + $cmdResp.command_id + ' status=' + $cmdResp.status)
Assert-Check 'command-created' ($cmdResp.status -eq 'QUEUED')
Start-Sleep -Seconds 8
# gateway should have received, decided, executed, and reported result;
# ingress should have ingested it into message_inbox + cloud_commands ACKED
$cmdState = & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e ('SELECT status FROM cloud_commands WHERE command_id = ' + "'" + $cmdResp.command_id + "'") 2>$null | Out-String
Write-Host ('COMMAND_DB: ' + $cmdState)
$gatewayLog = Get-Content (Join-Path $procLogs 'gateway.log') -Raw -ErrorAction SilentlyContinue
$gatewayErr = Get-Content (Join-Path $procLogs 'gateway.err.log') -Raw -ErrorAction SilentlyContinue
Write-Host '--- gateway log (command) ---'
Write-Host ($gatewayLog + $gatewayErr)
$ingressLog = Get-Content (Join-Path $procLogs 'ingress.log') -Raw -ErrorAction SilentlyContinue
Write-Host '--- ingress log ---'
Write-Host $ingressLog
Assert-Check 'gateway-decided' (($gatewayLog + $gatewayErr) -match 'command: decision=')
Assert-Check 'gateway-reported-result' (($gatewayLog + $gatewayErr) -match 'result: published')
Assert-Check 'ingress-ingested' (($ingressLog -match 'ingress: command.result decision='))

# DB-level closed loop: cloud_commands must reach ACKED (the result was
# ingested and the command terminal state persisted), and the result envelope
# must be in message_inbox.
$acked = $false
$finalStatus = ''
for ($i = 0; $i -lt 15; $i++) {
  $finalStatus = (& docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -N -e ('SELECT status FROM cloud_commands WHERE command_id = ' + "'" + $cmdResp.command_id + "'") 2>$null | Out-String).Trim()
  if ($finalStatus -eq 'ACKED') { $acked = $true; break }
  Start-Sleep -Seconds 1
}
Write-Host ('COMMAND_FINAL_STATUS: ' + $finalStatus)
Assert-Check 'command-acked-db' $acked
$inboxCnt = (& docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -N -e "SELECT COUNT(*) FROM message_inbox WHERE topic = 'aegisdrive/v1/vehicles/VEH-001/commands/result' AND message_type = 'command.result'" 2>$null | Out-String).Trim()
Write-Host ('INBOX_RESULT_ROWS: ' + $inboxCnt)
Assert-Check 'inbox-has-result' ([int]$inboxCnt -ge 1)

# ---- 7. E2E: OTA ----
$otaBody = @{ release_id = 'REL-M8'; name = 'M8 Demo'; manifest_url = 'http://127.0.0.1:8301/manifest.json'; manifest_digest = 'deadbeef'; vehicle_id = 'VEH-001' } | ConvertTo-Json -Depth 3
$otaResp = Invoke-RestMethod -Method Post -Uri ('http://127.0.0.1:' + $demoApiPort + '/ota/campaigns') -ContentType 'application/json' -Body $otaBody
Write-Host ('CAMPAIGN_CREATED ' + $otaResp.campaign_id + ' status=' + $otaResp.status)
Assert-Check 'ota-created' ($otaResp.status -eq 'CREATED')
Start-Sleep -Seconds 8
$gatewayLog2 = Get-Content (Join-Path $procLogs 'gateway.log') -Raw -ErrorAction SilentlyContinue
$gatewayErr2 = Get-Content (Join-Path $procLogs 'gateway.err.log') -Raw -ErrorAction SilentlyContinue
Write-Host '--- gateway log (ota) ---'
Write-Host ($gatewayLog2 + $gatewayErr2)
Assert-Check 'gateway-ota-notify' (($gatewayLog2 + $gatewayErr2) -match 'ota: notify')
Assert-Check 'gateway-ota-result' (($gatewayLog2 + $gatewayErr2) -match 'ota: result SUCCESS')
# DB-level closed loop: the campaign must complete (result ingested).
$otaState = (& docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -N -e ('SELECT CONCAT(status, ":", completed_count) FROM ota_campaigns WHERE campaign_id = ' + "'" + $otaResp.campaign_id + "'") 2>$null | Out-String).Trim()
Write-Host ('OTA_CAMPAIGN_DB: ' + $otaState)
Assert-Check 'ota-completed-db' ($otaState -match '^COMPLETED:[1-9]')

# ---- 8. web console regression ----
$cons = Invoke-RestMethod -Method Get -Uri 'http://127.0.0.1:8090/' 2>$null
Assert-Check 'console-up' ($null -ne $cons)
$decide = Invoke-RestMethod -Method Post -Uri 'http://127.0.0.1:8090/api/decide' -ContentType 'application/json' -Body (@{ scenario_id='normal-ota'; request=@{ gateway_id='gw-01'; vehicle_id='VEH-001'; actor_identity_id='operator'; domain='ota'; action='install'; resource_id='vehicle:VEH-001' } } | ConvertTo-Json -Depth 5) 2>$null
Write-Host ('CONSOLE_DECIDE decision=' + $decide.decision)
Assert-Check 'console-decide' ($decide.decision -eq 'ALLOW')

# ---- 8.5 DB snapshots (acceptance evidence, captured before teardown) ----
$snapDir = Join-Path $repo 'evidence/current/TASK-057-MQTT-M8-GATEWAY-DEMO'
New-Item -ItemType Directory -Force -Path $snapDir | Out-Null
$snapTables = 'cloud_commands','message_inbox','ota_campaigns','message_outbox'
foreach ($t in $snapTables) {
  & docker exec $mysql mysql -uaegis_rm2_test -prm2_test_pw_2026 aegisdrive_rm2_test -e ('SELECT * FROM ' + $t) 2>$null | Out-File -Encoding utf8 (Join-Path $snapDir ($t + '_snapshot.txt'))
  Write-Host ('DB_SNAPSHOT ' + $t)
}
Copy-Item -Force (Join-Path $repo 'm8_acceptance_run.log') (Join-Path $snapDir 'acceptance_run.log') -ErrorAction SilentlyContinue

# ---- 9. cleanup ----
Stop-Process -Id $gateway.Id,$ingress.Id,$publisher.Id,$demoApi.Id -Force -ErrorAction SilentlyContinue
docker rm -f $broker,$mysql 2>$null | Out-Null
Remove-Item -Force $testAcl -ErrorAction SilentlyContinue

Write-Host ''
Write-Host '=== M8 ACCEPTANCE SUMMARY ==='
$results | ForEach-Object { Write-Host $_ }
$fails = $results | Where-Object { $_ -match '=FAIL' }
if ($fails.Count -gt 0) { throw 'M8 acceptance FAILED' }
Write-Host 'M8_CONNECTIVITY_RUNTIME_ACCEPTANCE_PASS'