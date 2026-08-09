# scripts/acceptance/acceptance.ps1
# End-to-end acceptance test for the Go Cloud API against the test stack (port 8099).
# Prerequisites:
#   - Test stack running (docker compose -f infra/docker/docker-compose.test.yml up -d)
#   - Cloud API running natively (scripts/acceptance/start.ps1)
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts/acceptance/acceptance.ps1

$ErrorActionPreference = "Stop"
$BASE = "http://127.0.0.1:8099"

# Login
$loginBody = '{"username":"admin","password":"AegisDrive@123456"}'
$loginResp = Invoke-RestMethod -Uri "$BASE/api/v1/auth/login" -Method POST -ContentType "application/json" -Body $loginBody
$token = $loginResp.data.access_token.ToString()
Write-Host "=== LOGIN: OK ==="

$headers = @{
    Authorization = "Bearer $token"
    "Content-Type" = "application/json"
}

# Step 1: Create vehicle
Write-Host ""
Write-Host "=== STEP 1: Register Vehicle ==="
$vBody = '{"vehicle_id":"VEHICLE_ACC_003","vin":"VINACC003","model":"ModelX"}'
$vResp = Invoke-RestMethod -Uri "$BASE/api/v1/vehicles/register" -Method POST -Headers $headers -Body $vBody
$vData = $vResp.data
Write-Host "vehicle_id = $($vData.vehicle.vehicle_id)"
Write-Host "status    = $($vData.vehicle.status)"
Write-Host "chain     = $($vData.chain_status)"
Write-Host "token_once= $($vData.enrollment_token_returned_once)"
$enrollToken = $vData.enrollment_token_plaintext.ToString()
Write-Host "enroll_token = $($enrollToken.Substring(0,12))..."

# Step 2: Enroll gateway
Write-Host ""
Write-Host "=== STEP 2: Enroll Gateway ==="
$gwBody = "{`"enrollment_token`":`"$enrollToken`",`"gateway_id`":`"GW_ACC_003`",`"public_key_fingerprint`":`"sha256:ACC003`",`"software_version`":`"1.0.0`"}"
$gwResp = Invoke-RestMethod -Uri "$BASE/api/v1/gateways/enroll" -Method POST -ContentType "application/json" -Body $gwBody
$gwData = $gwResp.data
Write-Host "gateway_id  = $($gwData.gateway_id)"
Write-Host "vehicle_id  = $($gwData.vehicle_id)"
Write-Host "binding_sts = $($gwData.binding_status)"
Write-Host "chain_sts   = $($gwData.chain_status)"
Write-Host "tx_hash     = $($gwData.bind_tx_hash)"

# Step 3: Check outbox
Write-Host ""
Write-Host "=== STEP 3: Outbox Records ==="
docker exec aegisdrive-test-mysql mysql -uroot -proot -e "SELECT subject_type, subject_id, status, COALESCE(tx_hash,'') as tx_hash, COALESCE(block_number,'NULL') as block, COALESCE(last_error,'') as last_error FROM aegisdrive.governance_anchor_outbox ORDER BY created_at DESC LIMIT 5"

# Step 4: Check bindings
Write-Host ""
Write-Host "=== STEP 4: Binding Status ==="
docker exec aegisdrive-test-mysql mysql -uroot -proot -e "SELECT vehicle_id, gateway_id, status, COALESCE(bind_tx_hash,'') as tx, COALESCE(bind_block_number,'NULL') as block FROM aegisdrive.vehicle_gateway_bindings WHERE gateway_id='GW_ACC_003'"

# Step 5: Gateway profile
Write-Host ""
Write-Host "=== STEP 5: Gateway Profile ==="
$profResp = Invoke-RestMethod -Uri "$BASE/api/v1/gateways/GW_ACC_003/profile" -Method GET
$profData = $profResp.data
Write-Host "gateway_id     = $($profData.gateway_id)"
Write-Host "binding_status = $($profData.binding_status)"
Write-Host "bind_block_num = $($profData.bind_block_number)"
Write-Host "auth_status    = $($profData.authorization_status)"
Write-Host "active_grants  = $($profData.active_grants.Count)"

# Step 6: Health check
Write-Host ""
Write-Host "=== STEP 6: Governance Health ==="
$healthResp = Invoke-RestMethod -Uri "$BASE/health/governance" -Method GET
$healthData = $healthResp.data
Write-Host "status       = $($healthData.status)"
Write-Host "chain_rpc    = $($healthData.chain_rpc)"
Write-Host "contracts    = $($healthData.contracts)"
Write-Host "missing      = $($healthData.missing_contracts)"
Write-Host "outbox_worker= $($healthData.outbox_worker)"

Write-Host ""
Write-Host "=== ACCEPTANCE COMPLETE ==="
