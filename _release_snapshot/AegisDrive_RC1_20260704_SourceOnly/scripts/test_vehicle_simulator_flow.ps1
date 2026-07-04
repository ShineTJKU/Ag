param([string]$SimulatorUrl = "http://127.0.0.1:8400")

$ErrorActionPreference = "Stop"

function Assert-True($Condition, $Message) {
  if (-not $Condition) { throw $Message }
  Write-Host "PASS $Message"
}

$health = Invoke-RestMethod "$SimulatorUrl/simulator/health"
Assert-True ($health.success -eq $true) "Simulator health"

$state = Invoke-RestMethod "$SimulatorUrl/simulator/state"
Assert-True ($state.vehicle_id -eq "VH-FLEET-001") "GET simulator state"
Assert-True ($null -ne $state.signals."Vehicle.Speed") "VSS signal readable"

$write = Invoke-RestMethod -Method Post "$SimulatorUrl/simulator/signals" -ContentType "application/json" -Body (@{ signals = @{ "Vehicle.Speed" = 35; "Vehicle.Powertrain.Transmission.CurrentGear" = "D" } } | ConvertTo-Json -Depth 6)
Assert-True ($write.success -eq $true) "VSS signal writable"

$state2 = Invoke-RestMethod "$SimulatorUrl/simulator/state"
Assert-True ($state2.signals."Vehicle.Speed" -eq 35) "Signal write is local simulator state"

$events = Invoke-RestMethod "$SimulatorUrl/simulator/events"
Assert-True ($events.events.Count -gt 0) "Runtime events recorded"
