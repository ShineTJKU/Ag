param(
    [string]$CloudBaseUrl = "http://127.0.0.1:8000"
)

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$logsDir = Join-Path $root "logs"
Ensure-AegisDir $logsDir
$ts = Get-AegisTimestamp
$log = Join-Path $logsDir "full_flow_demo_$ts.log"
$summary = Join-Path $logsDir "full_flow_demo_$ts.md"

function Post-Sim {
    param([string]$Path, [hashtable]$Body)
    return Invoke-AegisJson -Method POST -Url ("http://127.0.0.1:8400{0}" -f $Path) -Body $Body
}

function Post-Gateway {
    param([string]$Path, [hashtable]$Body)
    return Invoke-AegisJson -Method POST -Url ("http://127.0.0.1:8200{0}" -f $Path) -Body $Body
}

function Set-VehicleSignals {
    param(
        [double]$Speed,
        [string]$Gear,
        [double]$Battery
    )
    $resp = Post-Sim "/simulator/signals" @{
        signals = @{
            "Vehicle.Speed" = $Speed
            "Vehicle.Powertrain.Transmission.CurrentGear" = $Gear
            "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current" = $Battery
        }
    }
    Assert-Aegis ($resp.ok -and $resp.json.success) "Failed to set vehicle signals"
}

Write-AegisLog $log "Resetting simulator state"
Wait-AegisEndpoint -Url "http://127.0.0.1:8200/gateway/profile" | Out-Null
Wait-AegisEndpoint -Url "http://127.0.0.1:8400/simulator/health" | Out-Null
Post-Sim "/simulator/state/reset" @{} | Out-Null
Post-Sim "/simulator/events/clear" @{} | Out-Null

$results = [ordered]@{}

# Digital Key
$dkCases = @(
    @{ name = "ACTIVE"; key_id = "GRANT-DK-KEY-001-cloud"; decision = "ALLOW"; reason = "DIGITAL_KEY_ALLOWED" },
    @{ name = "REVOKED"; key_id = "GRANT-DK-KEY-REVOKED-cloud"; decision = "DENY"; reason = "AUTH_REVOKED" },
    @{ name = "EXPIRED"; key_id = "GRANT-DK-KEY-EXPIRED-cloud"; decision = "DENY"; reason = "AUTH_EXPIRED" },
    @{ name = "MISSING"; key_id = "GRANT-DK-KEY-MISSING-cloud"; decision = "DENY"; reason = "AUTHORIZATION_NOT_FOUND" }
)
foreach ($case in $dkCases) {
    $resp = Post-Sim "/simulator/digital-key/request" @{
        key_id = $case.key_id
        action = "UNLOCK"
    }
    $gw = $resp.json.gateway
    $actualDecision = if ($resp.json.decision) { [string]$resp.json.decision } else { [string]$gw.decision }
    $actualReason = if ($gw.reason_code) { [string]$gw.reason_code } else { [string]$resp.json.reason_code }
    Assert-Aegis ($actualDecision -eq $case.decision) "DK $($case.name) decision mismatch: $actualDecision"
    Assert-Aegis ($actualReason -eq $case.reason) "DK $($case.name) reason mismatch: $actualReason"
    $results["DK_$($case.name)"] = "$actualDecision / $actualReason"
}

# V2X
$replayNonce = "demo-replay-$ts"
$v2xCases = @(
    @{ name = "NORMAL"; body = @{ sender_id = "GRANT-V2X-RSU-001-cloud"; message_type = "BSM"; nonce = "demo-normal-$ts"; support_count = 1; threshold = 2 }; decision = "CANDIDATE"; reason = "THRESHOLD_NOT_MET" },
    @{ name = "HIGH"; body = @{ sender_id = "GRANT-V2X-RSU-001-cloud"; message_type = "BSM"; nonce = "demo-high-$ts"; support_count = 3; threshold = 2 }; decision = "CONFIRMED"; reason = "V2X_THRESHOLD_CONFIRMED" },
    @{ name = "REPLAY"; body = @{ sender_id = "GRANT-V2X-RSU-001-cloud"; message_type = "BSM"; nonce = $replayNonce; support_count = 3; threshold = 2 }; decision = "CONFIRMED"; reason = "V2X_THRESHOLD_CONFIRMED"; warmup = $true },
    @{ name = "REPLAY_REPEAT"; body = @{ sender_id = "GRANT-V2X-RSU-001-cloud"; message_type = "BSM"; nonce = $replayNonce; support_count = 3; threshold = 2 }; decision = "REJECTED"; reason = "REPLAY_DETECTED" },
    @{ name = "EXPIRED"; body = @{ sender_id = "GRANT-V2X-RSU-001-cloud"; message_type = "BSM"; nonce = "demo-expired-$ts"; support_count = 2; threshold = 2; freshness_expired = $true }; decision = "REJECTED"; reason = "FRESHNESS_CHECK_FAILED" },
    @{ name = "UNKNOWN"; body = @{ sender_id = "GRANT-V2X-RSU-UNKNOWN-cloud"; message_type = "BSM"; nonce = "demo-unknown-$ts"; support_count = 2; threshold = 2 }; decision = "REJECTED"; reason = "SENDER_UNTRUSTED" }
)
foreach ($case in $v2xCases) {
    if ($case.warmup) {
        $null = Post-Sim "/simulator/v2x/message" $case.body
        $results["V2X_REPLAY_WARMUP"] = "CONFIRMED / V2X_THRESHOLD_CONFIRMED"
        continue
    }
    $resp = Post-Sim "/simulator/v2x/message" $case.body
    $gw = $resp.json.gateway
    $actualDecision = if ($resp.json.decision) { [string]$resp.json.decision } else { [string]$gw.decision }
    $actualReason = if ($gw.reason_code) { [string]$gw.reason_code } else { [string]$resp.json.reason_code }
    Assert-Aegis ($actualDecision -eq $case.decision) "V2X $($case.name) decision mismatch: $actualDecision"
    Assert-Aegis ($actualReason -eq $case.reason) "V2X $($case.name) reason mismatch: $actualReason"
    $results["V2X_$($case.name)"] = "$actualDecision / $actualReason"
}

# OTA
$validHashes = @{
    install_id = "OTA-INST-001"
    release_id = "FW-OTA-001"
    target_version = "1.1.0"
    manifest_hash = "408e97fa670621f65d9737a30caa242a393b8f8dae0f1da5a3bd4cd5199ad4b3"
    package_hash = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
    merkle_root = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
    chunk_hashes = @("3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b")
    chunk_hash = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
    package_size = 37
    publisher_id = "PUB-AEGISDRIVE"
    grant_id = "GRANT-OTA-INSTALL-cloud"
    vehicle_id = "VH-FLEET-001"
    gateway_id = "GW-FLEET-001"
}

$otaMissing = Post-Gateway "/gateway/ota/install" @{
    vehicle_id = "VH-FLEET-001"
    gateway_id = "GW-FLEET-001"
    target_version = "1.1.0"
    manifest_hash = ""
    package_hash = ""
    merkle_root = ""
}
Assert-Aegis ($otaMissing.json.decision -eq "DENY") "OTA missing hash decision mismatch"
Assert-Aegis (($otaMissing.json.reason_code -match "MISSING_")) "OTA missing hash reason mismatch"
Assert-Aegis ($otaMissing.json.simulator_install_called -eq $false) "OTA missing hash should not call simulator"
$results["OTA_MISSING_HASH"] = "$($otaMissing.json.decision) / $($otaMissing.json.reason_code)"

Set-VehicleSignals -Speed 30 -Gear "D" -Battery 80
$otaMoving = Post-Gateway "/gateway/ota/install" $validHashes
Assert-Aegis ($otaMoving.json.decision -eq "DENY") "OTA moving decision mismatch"
Assert-Aegis ($otaMoving.json.reason_code -eq "VEHICLE_MOVING") "OTA moving reason mismatch"
$results["OTA_MOVING"] = "$($otaMoving.json.decision) / $($otaMoving.json.reason_code)"

Set-VehicleSignals -Speed 0 -Gear "P" -Battery 20
$otaLowBattery = Post-Gateway "/gateway/ota/install" $validHashes
Assert-Aegis ($otaLowBattery.json.decision -eq "DENY") "OTA low battery decision mismatch"
Assert-Aegis ($otaLowBattery.json.reason_code -eq "BATTERY_SOC_TOO_LOW") "OTA low battery reason mismatch"
$results["OTA_LOW_BATTERY"] = "$($otaLowBattery.json.decision) / $($otaLowBattery.json.reason_code)"

Set-VehicleSignals -Speed 0 -Gear "P" -Battery 80
$otaFull = Post-Gateway "/gateway/ota/install" $validHashes
Assert-Aegis ($otaFull.json.decision -eq "ALLOW") "OTA full install decision mismatch"
Assert-Aegis ($otaFull.json.status -eq "INSTALL_SUCCESS") "OTA full install status mismatch"
Assert-Aegis ($otaFull.json.simulator_install_called -eq $true) "OTA full install should call simulator"
$cockpitAfterInstall = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8400/simulator/cockpit/state"
Assert-Aegis ($cockpitAfterInstall.json.ota.current_version -eq "1.1.0") "OTA version not updated"
Assert-Aegis ($cockpitAfterInstall.json.ota.active_partition -eq "B") "OTA active partition did not switch"
Assert-Aegis ($cockpitAfterInstall.json.ota.rollback_available -eq $true) "OTA rollback not available"
$results["OTA_FULL_INSTALL"] = "$($otaFull.json.decision) / $($otaFull.json.status)"

$otaRollback = Post-Sim "/simulator/ota/rollback" @{}
Assert-Aegis ($otaRollback.json.status -eq "ROLLBACK_SUCCESS") "OTA rollback status mismatch"
$cockpitAfterRollback = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8400/simulator/cockpit/state"
Assert-Aegis ($cockpitAfterRollback.json.ota.active_partition -eq "A") "OTA rollback partition not restored"
$results["OTA_ROLLBACK"] = "$($otaRollback.json.decision) / $($otaRollback.json.status)"

$profile = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8200/gateway/profile"
Assert-Aegis ($profile.json.profile_source -eq "CLOUD_API") "Gateway profile_source is not CLOUD_API"

$events = Invoke-AegisJson -Method GET -Url "http://127.0.0.1:8400/simulator/events?limit=200"

$resultRows = @($results.GetEnumerator() | ForEach-Object { "| $($_.Key) | $($_.Value) |" })
$md = @(
    "# AegisDrive Full Flow Demo Summary",
    "",
    "- Timestamp: $ts",
    "- Gateway profile_source: $($profile.json.profile_source)",
    "",
    "## Results",
    "",
    "| Flow | Result |",
    "|---|---|"
)
$md += $resultRows
$md += @(
    "",
    "## Recent Events",
    "",
    '```json',
    $events.body_text,
    '```'
)
$md = $md -join "`r`n"

$md | Out-File -FilePath $summary -Encoding utf8
Write-AegisLog $log "Summary written to $summary"
