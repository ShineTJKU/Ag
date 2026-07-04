param([string]$SimulatorUrl = "http://127.0.0.1:8400")

$ErrorActionPreference = "Stop"

function Assert-True($Condition, $Message) {
  if (-not $Condition) { throw $Message }
  Write-Host "PASS $Message"
}

$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$payload = @{
  message_id = "V2X-001"
  sender_id = "RSU-001"
  type = "COLLISION_WARNING"
  timestamp = $now
  nonce = "v2x-$now"
  support_count = 1
  threshold = 2
  payload = @{ risk_level = "HIGH" }
}

$candidate = Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/v2x/message" -ContentType "application/json" -Body ($payload | ConvertTo-Json -Depth 8)
Assert-True (($candidate.decision -eq "CANDIDATE") -or ($candidate.decision -eq "CONFIRMED")) "V2X normal message candidate or confirmed"

try {
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/v2x/message" -ContentType "application/json" -Body ($payload | ConvertTo-Json -Depth 8) | Out-Null
  throw "V2X replay accepted"
} catch {
  Assert-True ($_.Exception.Message -match "403|Response status code") "V2X replay rejected"
}

$expired = $payload.Clone()
$expired.nonce = "v2x-expired-$now"
$expired.timestamp = $now - 1000
try {
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/v2x/message" -ContentType "application/json" -Body ($expired | ConvertTo-Json -Depth 8) | Out-Null
  throw "V2X expired accepted"
} catch {
  Assert-True ($_.Exception.Message -match "403|Response status code") "V2X expired rejected"
}
