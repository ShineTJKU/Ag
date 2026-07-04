param([string]$SimulatorUrl = "http://127.0.0.1:8400")

$ErrorActionPreference = "Stop"

function Assert-True($Condition, $Message) {
  if (-not $Condition) { throw $Message }
  Write-Host "PASS $Message"
}

$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$denyBody = @{
  action = "UNLOCK"
  key_id = "KEY-REVOKED"
  nonce = "dk-deny-$now"
  timestamp = $now
} | ConvertTo-Json -Depth 6

try {
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/digital-key/request" -ContentType "application/json" -Body $denyBody | Out-Null
  throw "Digital Key unauthorized request unexpectedly allowed"
} catch {
  Assert-True ($_.Exception.Message -match "403|Response status code") "Digital Key REVOKED authorization DENY"
}

$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$expiredBody = @{
  action = "UNLOCK"
  key_id = "KEY-EXPIRED"
  nonce = "dk-expired-$now"
  timestamp = $now
} | ConvertTo-Json -Depth 6

try {
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/digital-key/request" -ContentType "application/json" -Body $expiredBody | Out-Null
  throw "Digital Key expired request unexpectedly allowed"
} catch {
  Assert-True ($_.Exception.Message -match "403|Response status code") "Digital Key EXPIRED authorization DENY"
}

$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$missingBody = @{
  action = "UNLOCK"
  key_id = "KEY-MISSING"
  nonce = "dk-missing-$now"
  timestamp = $now
} | ConvertTo-Json -Depth 6

try {
  Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/digital-key/request" -ContentType "application/json" -Body $missingBody | Out-Null
  throw "Digital Key missing request unexpectedly allowed"
} catch {
  Assert-True ($_.Exception.Message -match "403|Response status code") "Digital Key no authorization DENY"
}

$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$allowBody = @{
  action = "UNLOCK"
  key_id = "KEY-001"
  nonce = "dk-allow-$now"
  timestamp = $now
} | ConvertTo-Json -Depth 6
$allow = Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/digital-key/request" -ContentType "application/json" -Body $allowBody
Assert-True ($allow.decision -eq "ALLOW") "Digital Key ACTIVE authorization ALLOW"

$state = Invoke-RestMethod "$SimulatorUrl/simulator/state"
Assert-True ($state.signals."Vehicle.Body.Doors.FrontLeft.IsLocked" -eq $false) "ALLOW changes door lock through simulator"

$events = Invoke-RestMethod "$SimulatorUrl/simulator/events"
Assert-True (($events.events | Where-Object { $_.type -eq "DIGITAL_KEY_REQUEST" }).Count -gt 0) "Digital Key runtime event recorded"
