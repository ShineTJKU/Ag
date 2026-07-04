$ErrorActionPreference = 'Stop'

function Assert-True($Condition, [string]$Message) {
    if (-not $Condition) {
        throw $Message
    }
}

$cloudBase = $env:AEGIS_CLOUD_BASE_URL
if ([string]::IsNullOrWhiteSpace($cloudBase)) { $cloudBase = 'http://127.0.0.1:8000' }
$gatewayBase = $env:AEGIS_GATEWAY_URL
if ([string]::IsNullOrWhiteSpace($gatewayBase)) { $gatewayBase = 'http://127.0.0.1:8200' }
$releaseId = if ($env:AEGIS_TEST_RELEASE_ID) { $env:AEGIS_TEST_RELEASE_ID } else { 'FW-OTA-001' }

$profile = Invoke-RestMethod -Uri "$gatewayBase/gateway/profile" -Method Get
$publicKey = [string]$profile.public_key
Assert-True (-not [string]::IsNullOrWhiteSpace($publicKey)) 'gateway/profile missing public_key'

$body = @{
    vehicle_id = [string]$profile.vehicle_id
    gateway_id = [string]$profile.gateway_id
    public_key = $publicKey
    previous_public_key_fingerprint = [string]$profile.previous_public_key_fingerprint
} | ConvertTo-Json

$resp = Invoke-RestMethod -Uri "$cloudBase/api/v1/ota/releases/$releaseId/key-grant" -Method Post -ContentType 'application/json' -Body $body
$data = $resp.data

Assert-True (($resp.success -eq $true) -or ($resp.ok -eq $true)) 'key-grant envelope was not successful'
Assert-True ($data.key_delivery_mode -eq 'gateway_public_key_wrapped') 'key_delivery_mode mismatch'
Assert-True ($data.gateway_key_algorithm -eq 'ECDH_P256') 'gateway_key_algorithm mismatch'
Assert-True (-not [string]::IsNullOrWhiteSpace([string]$data.wrapped_for_gateway_key_b64)) 'wrapped_for_gateway_key_b64 missing'
Assert-True (-not $data.PSObject.Properties.Name.Contains('key_material_b64')) 'raw key field key_material_b64 must be absent'

foreach ($forbidden in @('release_data_key', 'cek', 'raw_key', 'plaintext_key')) {
    Assert-True (-not $data.PSObject.Properties.Name.Contains($forbidden)) "$forbidden must be absent"
}

[pscustomobject]@{
    release_id = $releaseId
    key_delivery_mode = $data.key_delivery_mode
    gateway_key_algorithm = $data.gateway_key_algorithm
    has_wrapped_for_gateway_key = -not [string]::IsNullOrWhiteSpace([string]$data.wrapped_for_gateway_key_b64)
    key_material_present = $data.PSObject.Properties.Name.Contains('key_material_b64')
} | ConvertTo-Json -Depth 4
