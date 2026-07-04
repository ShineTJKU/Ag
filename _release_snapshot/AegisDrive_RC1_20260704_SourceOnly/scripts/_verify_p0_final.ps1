# Final verification: syntax check all 3 scripts + test multi-instance parsing logic
$paths = @(
    'c:\Users\29170\Desktop\AegisDrive\scripts\run_qt_cockpit_instance.ps1',
    'c:\Users\29170\Desktop\AegisDrive\scripts\run_multi_qt_cockpits.ps1',
    'c:\Users\29170\Desktop\AegisDrive\scripts\package_vehicle_simulator_windows.ps1'
)
$allOk = $true
foreach ($p in $paths) {
    $tokens = $null
    $errors = $null
    $null = [System.Management.Automation.Language.Parser]::ParseFile($p, [ref]$tokens, [ref]$errors)
    if ($errors -and $errors.Count -gt 0) {
        Write-Host ('FAIL: ' + $p) -ForegroundColor Red
        $errors | ForEach-Object { Write-Host ('  Line ' + $_.Extent.StartLineNumber + ': ' + $_.Message) }
        $allOk = $false
    } else {
        Write-Host ('OK:   ' + (Split-Path -Leaf $p)) -ForegroundColor Green
    }
}

# Test the multi-instance parsing logic in isolation
Write-Host ''
Write-Host 'Testing multi-instance parsing logic...' -ForegroundColor Cyan
$Instances = "VEH-001:GW-001:8200,VEH-002:GW-002:8300"
$entries = $Instances -split "," | ForEach-Object { $_.Trim() } | Where-Object { $_ }
$parsedInstances = @()
$idx = 0
foreach ($entry in $entries) {
    $idx++
    $parts = $entry -split ":" | ForEach-Object { $_.Trim() }
    if ($parts.Count -lt 3) { Write-Host 'FAIL: bad spec' -ForegroundColor Red; $allOk = $false; continue }
    $vehicleId = $parts[0]
    $gatewayId = $parts[1]
    $port = 0
    if (-not [int]::TryParse($parts[2], [ref]$port)) { Write-Host 'FAIL: bad port' -ForegroundColor Red; $allOk = $false; continue }
    $instanceId = "{0:D3}" -f $idx
    $parsedInstances += [pscustomobject]@{ InstanceId = $instanceId; VehicleId = $vehicleId; GatewayId = $gatewayId; Port = $port }
}
$parsedInstances | Format-Table InstanceId, VehicleId, GatewayId, Port -AutoSize
Write-Host ("Parsed {0} instance(s) OK" -f $parsedInstances.Count) -ForegroundColor Green

if ($allOk) { Write-Host 'ALL CHECKS PASSED' -ForegroundColor Green; exit 0 } else { exit 1 }
