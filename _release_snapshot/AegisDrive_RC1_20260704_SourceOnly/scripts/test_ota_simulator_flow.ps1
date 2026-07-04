param(
  [string]$SimulatorUrl = "http://127.0.0.1:8400",
  [string]$GatewayUrl = "http://127.0.0.1:8200"
)

$ErrorActionPreference = "Stop"

function Assert-True($Condition, $Message) {
  if (-not $Condition) { throw $Message }
  Write-Host "PASS $Message"
}

$basePayload = @{
  release_id = "FW-1.1.0"
  target_version = "1.1.0"
  manifest_hash = "sha256:manifest"
  package_hash = "sha256:package"
  merkle_root = "sha256:merkle"
  chunk_hash = "sha256:chunk"
}

try {
  $denyPayload = $basePayload.Clone()
  $denyPayload.gateway_decision = "DENY"
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/ota/install" -ContentType "application/json" -Body ($denyPayload | ConvertTo-Json -Depth 6) | Out-Null
  throw "OTA simulator accepted a non-Gateway ALLOW install"
} catch {
  Assert-True ($_.Exception.Message -match "403|409|Response status code") "OTA unauthorized not installed"
}

Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/signals" -ContentType "application/json" -Body (@{ signals = @{ "Vehicle.Speed" = 0; "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current" = 82 } } | ConvertTo-Json -Depth 6) | Out-Null
$install = Invoke-RestMethod -Method Post "$GatewayUrl/gateway/ota/install" -ContentType "application/json" -Body ($basePayload | ConvertTo-Json -Depth 6)
Assert-True ($install.status -eq "INSTALL_SUCCESS") "OTA authorized install switches A/B partition"

Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/signals" -ContentType "application/json" -Body (@{ signals = @{ "Vehicle.Speed" = 12 } } | ConvertTo-Json -Depth 6) | Out-Null
try {
  Invoke-RestMethod -Method Post "$GatewayUrl/gateway/ota/install" -ContentType "application/json" -Body ($basePayload | ConvertTo-Json -Depth 6) | Out-Null
  throw "OTA install succeeded while moving"
} catch {
  Assert-True ($_.Exception.Message -match "409|Response status code") "OTA speed>0 not installed"
}

Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/signals" -ContentType "application/json" -Body (@{ signals = @{ "Vehicle.Speed" = 0; "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current" = 20 } } | ConvertTo-Json -Depth 6) | Out-Null
try {
  Invoke-RestMethod -Method Post "$GatewayUrl/gateway/ota/install" -ContentType "application/json" -Body ($basePayload | ConvertTo-Json -Depth 6) | Out-Null
  throw "OTA install succeeded with low battery"
} catch {
  Assert-True ($_.Exception.Message -match "409|Response status code") "OTA battery<30 not installed"
}
