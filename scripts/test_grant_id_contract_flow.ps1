# AegisDrive Grant ID Contract Flow Test
# Verifies: Cloud grant ID / Qt payload / Simulator payload / Gateway matcher alignment
# V2X: real timestamps (v2x_runtime auto-sets), freshness_expired flag for expired tests
# OTA: real SHA256 hashes computed from deterministic demo payload

$ErrorActionPreference = "Continue"
$SIM = "http://127.0.0.1:8400"
$GW  = "http://127.0.0.1:8200"

$PASS = 0
$FAIL = 0

# Robust API caller — uses WebClient to properly read response body on non-2xx
function ApiCall($uri, $method = "GET", $body = $null) {
    try {
        $wc = New-Object System.Net.WebClient
        $wc.Headers["Content-Type"] = "application/json"
        if ($body) {
            $raw = $wc.UploadString($uri, $method, $body)
        } else {
            $raw = $wc.DownloadString($uri)
        }
        if ($raw) { return $raw | ConvertFrom-Json }
        return $null
    } catch [System.Net.WebException] {
        $resp = $_.Exception.Response
        if ($resp) {
            $stream = $resp.GetResponseStream()
            $reader = New-Object System.IO.StreamReader($stream)
            $raw = $reader.ReadToEnd()
            $reader.Close()
            if ($raw) { return $raw | ConvertFrom-Json }
        }
        throw
    }
}

function Step($label, $scriptBlock) {
    Write-Host "--- $label ---" -ForegroundColor Cyan
    try {
        & $scriptBlock
    } catch {
        Write-Host "  ERROR: $_" -ForegroundColor Red
        $script:FAIL++
    }
}

function Assert-Decision($resp, $expected_decision, $expected_reason_hint, $label) {
    $dec = $resp.decision
    # reason_code may be at top level or nested under .gateway or .reason_code
    $reason = if ($resp.reason_code) { $resp.reason_code }
              elseif ($resp.gateway.reason_code) { $resp.gateway.reason_code }
              else { "" }
    Write-Host "  decision=$dec reason=$reason" -NoNewline
    if ($dec -eq $expected_decision -and $reason -match $expected_reason_hint) {
        Write-Host " [PASS]" -ForegroundColor Green
        $script:PASS++
    } else {
        Write-Host " [FAIL] expected decision=$expected_decision reason~$expected_reason_hint" -ForegroundColor Red
        $script:FAIL++
    }
}

function Assert-Status($resp, $expected_status, $label) {
    Write-Host "  status=$($resp.status)" -NoNewline
    if ($resp.status -eq $expected_status) {
        Write-Host " [PASS]" -ForegroundColor Green
        $script:PASS++
    } else {
        Write-Host " [FAIL] expected $expected_status" -ForegroundColor Red
        $script:FAIL++
    }
}

# Real SHA256 hashes (computed from deterministic demo payload):
#   package_bytes = "AEGISDRIVE_OTA_DEMO_PAYLOAD_V1.1.0"
#   manifest = {"publisher":"PUB-AEGISDRIVE","timestamp":"2026-06-26T00:00:00Z","type":"full","version":"1.1.0"}
$REAL_PACKAGE_HASH  = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
$REAL_MANIFEST_HASH = "408e97fa670621f65d9737a30caa242a393b8f8dae0f1da5a3bd4cd5199ad4b3"
$REAL_MERKLE_ROOT   = "3aa76629d57da65e8e76c895297a87babea8b714128d702454de779245082d1b"
$REAL_PACKAGE_SIZE  = 37
# Unique run ID to avoid nonce collisions across test runs
$RUN_ID = "run-$(Get-Date -Format 'HHmmss')"

# ========================================================================
# 1. Gateway Profile
# ========================================================================
Step "1. Gateway Profile" {
    try {
        $p = ApiCall "$GW/gateway/profile"
        Write-Host "  profile_source=$($p.profile_source)"
        Write-Host "  binding_status=$($p.binding_status)"
        Write-Host "  identity_status=$($p.identity_status)"
        if ($p.profile_source -eq "CLOUD_API" -or $p.profile_source -eq "PROFILE_PATH") { $script:PASS++; Write-Host "  [PASS] profile_source=$($p.profile_source)" -ForegroundColor Green }
        else { $script:FAIL++; Write-Host "  [FAIL] profile_source != CLOUD_API/PROFILE_PATH: $($p.profile_source)" -ForegroundColor Red }
        if ($p.binding_status -eq "ACTIVE") { $script:PASS++ } else { $script:FAIL++; Write-Host "  [FAIL] binding not ACTIVE" -ForegroundColor Red }
        Write-Host "  active_grants:"
        foreach ($g in $p.active_grants) {
            Write-Host "    type=$($g.type) key_id=$($g.key_id) sender_id=$($g.sender_id) grant_id=$($g.grant_id) revoked=$($g.revoked)"
        }
    } catch {
        Write-Host "  Gateway OFFLINE: $_" -ForegroundColor Red
        $FAIL += 3
    }
}

# ========================================================================
# Reset to OTA_READY for clean start
# ========================================================================
try { ApiCall "$SIM/simulator/scenarios/apply" "POST" '{"scenario":"OTA_READY"}' | Out-Null } catch {}

# ========================================================================
# 2. Digital Key ACTIVE
# ========================================================================
Step "2. DK UNLOCK ACTIVE (GRANT-DK-KEY-001-cloud)" {
    try {
        $r = ApiCall "$SIM/simulator/digital-key/request" "POST" '{"action":"UNLOCK","key_id":"GRANT-DK-KEY-001-cloud","nonce":"dk-active-001"}'
        Assert-Decision $r "ALLOW" "DIGITAL_KEY_ALLOWED" "DK ACTIVE"
        Write-Host "  door_locked in response: $($r.state.'Vehicle.Body.Doors.FrontLeft.IsLocked')"
    } catch {
        Write-Host "  ERROR: $_" -ForegroundColor Red
        $script:FAIL++
    }
}

# ========================================================================
# 3. Digital Key REVOKED
# ========================================================================
Step "3. DK UNLOCK REVOKED (GRANT-DK-KEY-REVOKED-cloud)" {
    try {
        $r = ApiCall "$SIM/simulator/digital-key/request" "POST" '{"action":"UNLOCK","key_id":"GRANT-DK-KEY-REVOKED-cloud","nonce":"dk-revoked-001"}'
        $dec = $r.gateway.decision
        $reason = $r.gateway.reason_code
        Write-Host "  gateway_decision=$dec reason=$reason" -NoNewline
        if ($dec -eq "DENY" -and $reason -match "AUTH_REVOKED") { Write-Host " [PASS]" -ForegroundColor Green; $script:PASS++ }
        else { Write-Host " [FAIL]" -ForegroundColor Red; $script:FAIL++ }
    } catch {
        Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++
    }
}

# ========================================================================
# 4. Digital Key EXPIRED
# ========================================================================
Step "4. DK UNLOCK EXPIRED (GRANT-DK-KEY-EXPIRED-cloud)" {
    try {
        $r = ApiCall "$SIM/simulator/digital-key/request" "POST" '{"action":"UNLOCK","key_id":"GRANT-DK-KEY-EXPIRED-cloud","nonce":"dk-expired-001"}'
        $dec = $r.gateway.decision
        $reason = $r.gateway.reason_code
        Write-Host "  gateway_decision=$dec reason=$reason" -NoNewline
        if ($dec -eq "DENY") { Write-Host " [PASS]" -ForegroundColor Green; $script:PASS++ }
        else { Write-Host " [FAIL]" -ForegroundColor Red; $script:FAIL++ }
    } catch {
        Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++
    }
}

# ========================================================================
# 5. Digital Key MISSING
# ========================================================================
Step "5. DK UNLOCK MISSING (GRANT-DK-KEY-MISSING-cloud)" {
    try {
        $r = ApiCall "$SIM/simulator/digital-key/request" "POST" '{"action":"UNLOCK","key_id":"GRANT-DK-KEY-MISSING-cloud","nonce":"dk-missing-001"}'
        $dec = $r.gateway.decision
        $reason = $r.gateway.reason_code
        Write-Host "  gateway_decision=$dec reason=$reason" -NoNewline
        if ($dec -eq "DENY" -and $reason -match "AUTHORIZATION_NOT_FOUND") { Write-Host " [PASS]" -ForegroundColor Green; $script:PASS++ }
        else { Write-Host " [FAIL]" -ForegroundColor Red; $script:FAIL++ }
    } catch {
        Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++
    }
}

# ========================================================================
# 6. V2X Normal -> CANDIDATE / THRESHOLD_NOT_MET
#  timestamp auto-set by v2x_runtime.py to current epoch
# ========================================================================
Step "6. V2X Normal (GRANT-V2X-RSU-001-cloud, support=1)" {
    try {
        $r = ApiCall "$SIM/simulator/v2x/message" "POST" "{`"sender_id`":`"GRANT-V2X-RSU-001-cloud`",`"message_type`":`"BSM`",`"nonce`":`"v2x-normal-$RUN_ID`",`"support_count`":1,`"threshold`":2}"
        Assert-Decision $r "CANDIDATE" "THRESHOLD" "V2X Normal"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 7. V2X High Support -> CONFIRMED / V2X_THRESHOLD_CONFIRMED
# ========================================================================
Step "7. V2X High Support (GRANT-V2X-RSU-001-cloud, support=3)" {
    try {
        $r = ApiCall "$SIM/simulator/v2x/message" "POST" "{`"sender_id`":`"GRANT-V2X-RSU-001-cloud`",`"message_type`":`"BSM`",`"nonce`":`"v2x-high-$RUN_ID`",`"support_count`":3,`"threshold`":2}"
        Assert-Decision $r "CONFIRMED" "THRESHOLD" "V2X High"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 8. V2X Replay -> REJECTED / REPLAY_DETECTED
#  Reuse nonce v2x-normal-$RUN_ID from step 6
# ========================================================================
Step "8. V2X Replay (re-use nonce v2x-normal-$RUN_ID)" {
    try {
        $r = ApiCall "$SIM/simulator/v2x/message" "POST" "{`"sender_id`":`"GRANT-V2X-RSU-001-cloud`",`"message_type`":`"BSM`",`"nonce`":`"v2x-normal-$RUN_ID`",`"support_count`":1,`"threshold`":2}"
        Assert-Decision $r "REJECTED" "REPLAY" "V2X Replay"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 9. V2X Expired -> REJECTED / FRESHNESS_CHECK_FAILED
#  freshness_expired flag -> v2x_runtime.py sets timestamp = now - 60s
# ========================================================================
Step "9. V2X Expired (freshness_expired flag)" {
    try {
        $r = ApiCall "$SIM/simulator/v2x/message" "POST" "{`"sender_id`":`"GRANT-V2X-RSU-001-cloud`",`"message_type`":`"BSM`",`"nonce`":`"v2x-expired-$RUN_ID`",`"support_count`":1,`"threshold`":2,`"freshness_expired`":true}"
        Assert-Decision $r "REJECTED" "FRESHNESS" "V2X Expired"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 10. V2X Unknown Sender -> REJECTED / SENDER_UNTRUSTED
# ========================================================================
Step "10. V2X Unknown Sender (GRANT-V2X-RSU-UNKNOWN-cloud)" {
    try {
        $r = ApiCall "$SIM/simulator/v2x/message" "POST" "{`"sender_id`":`"GRANT-V2X-RSU-UNKNOWN-cloud`",`"message_type`":`"BSM`",`"nonce`":`"v2x-unknown-$RUN_ID`",`"support_count`":1,`"threshold`":2}"
        Assert-Decision $r "REJECTED" "SENDER_UNTRUSTED" "V2X Unknown"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 11. OTA Missing package_hash
# ========================================================================
Step "11. OTA Missing package_hash" {
    try {
        $r = ApiCall "$GW/gateway/ota/install" "POST" "{`"install_id`":`"OTA-INST-002`",`"release_id`":`"FW-OTA-001`",`"target_version`":`"1.1.0`",`"grant_id`":`"GRANT-OTA-INSTALL-cloud`",`"vehicle_id`":`"VH-FLEET-001`",`"gateway_id`":`"GW-FLEET-001`",`"manifest_hash`":`"$REAL_MANIFEST_HASH`",`"package_hash`":`"`",`"merkle_root`":`"$REAL_MERKLE_ROOT`",`"chunk_hashes`":[`"$REAL_PACKAGE_HASH`"],`"package_size`":$REAL_PACKAGE_SIZE,`"publisher_id`":`"PUB-AEGISDRIVE`"}"
        Assert-Decision $r "DENY" "MISSING_package_hash" "OTA Missing Hash"
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 12. OTA Moving Vehicle
# ========================================================================
Step "12. OTA Moving Vehicle" {
    try {
        ApiCall "$SIM/simulator/scenarios/apply" "POST" '{"scenario":"OTA_BLOCKED_MOVING"}' | Out-Null
        Start-Sleep -Milliseconds 300
        $r = ApiCall "$GW/gateway/ota/install" "POST" "{`"install_id`":`"OTA-INST-003`",`"release_id`":`"FW-OTA-001`",`"target_version`":`"1.1.0`",`"grant_id`":`"GRANT-OTA-INSTALL-cloud`",`"vehicle_id`":`"VH-FLEET-001`",`"gateway_id`":`"GW-FLEET-001`",`"manifest_hash`":`"$REAL_MANIFEST_HASH`",`"package_hash`":`"$REAL_PACKAGE_HASH`",`"merkle_root`":`"$REAL_MERKLE_ROOT`",`"chunk_hashes`":[`"$REAL_PACKAGE_HASH`"],`"package_size`":$REAL_PACKAGE_SIZE,`"publisher_id`":`"PUB-AEGISDRIVE`"}"
        $dec = $r.decision
        $simError = $r.simulator_result.ota.last_error
        Write-Host "  decision=$dec simulator_error=$simError" -NoNewline
        if ($dec -eq "DENY" -and $simError -eq "VEHICLE_MOVING") {
            Write-Host " [PASS]" -ForegroundColor Green; $script:PASS++
        } else {
            Write-Host " [FAIL] expected DENY/VEHICLE_MOVING" -ForegroundColor Red; $script:FAIL++
        }
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 13. OTA Low Battery
# ========================================================================
Step "13. OTA Low Battery" {
    try {
        ApiCall "$SIM/simulator/scenarios/apply" "POST" '{"scenario":"OTA_BLOCKED_LOW_BATTERY"}' | Out-Null
        Start-Sleep -Milliseconds 300
        $r = ApiCall "$GW/gateway/ota/install" "POST" "{`"install_id`":`"OTA-INST-004`",`"release_id`":`"FW-OTA-001`",`"target_version`":`"1.1.0`",`"grant_id`":`"GRANT-OTA-INSTALL-cloud`",`"vehicle_id`":`"VH-FLEET-001`",`"gateway_id`":`"GW-FLEET-001`",`"manifest_hash`":`"$REAL_MANIFEST_HASH`",`"package_hash`":`"$REAL_PACKAGE_HASH`",`"merkle_root`":`"$REAL_MERKLE_ROOT`",`"chunk_hashes`":[`"$REAL_PACKAGE_HASH`"],`"package_size`":$REAL_PACKAGE_SIZE,`"publisher_id`":`"PUB-AEGISDRIVE`"}"
        $dec = $r.decision
        $simError = $r.simulator_result.ota.last_error
        Write-Host "  decision=$dec simulator_error=$simError" -NoNewline
        if ($dec -eq "DENY" -and $simError -eq "BATTERY_SOC_TOO_LOW") {
            Write-Host " [PASS]" -ForegroundColor Green; $script:PASS++
        } else {
            Write-Host " [FAIL] expected DENY/BATTERY_SOC_TOO_LOW" -ForegroundColor Red; $script:FAIL++
        }
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 14. OTA Full Install (OTA_READY scenario, REAL SHA256 hashes)
# ========================================================================
Step "14. OTA Full Install (OTA_READY, real SHA256 hashes)" {
    try {
        ApiCall "$SIM/simulator/scenarios/apply" "POST" '{"scenario":"OTA_READY"}' | Out-Null
        Start-Sleep -Milliseconds 300
        $r = ApiCall "$GW/gateway/ota/install" "POST" "{`"install_id`":`"OTA-INST-001`",`"release_id`":`"FW-OTA-001`",`"target_version`":`"1.1.0`",`"grant_id`":`"GRANT-OTA-INSTALL-cloud`",`"vehicle_id`":`"VH-FLEET-001`",`"gateway_id`":`"GW-FLEET-001`",`"manifest_hash`":`"$REAL_MANIFEST_HASH`",`"package_hash`":`"$REAL_PACKAGE_HASH`",`"merkle_root`":`"$REAL_MERKLE_ROOT`",`"chunk_hash`":`"$REAL_PACKAGE_HASH`",`"chunk_hashes`":[`"$REAL_PACKAGE_HASH`"],`"package_size`":$REAL_PACKAGE_SIZE,`"publisher_id`":`"PUB-AEGISDRIVE`"}"
        Write-Host "  decision=$($r.decision) reason=$($r.reason_code) status=$($r.status)"
        Write-Host "  simulator_result: current_version=$($r.simulator_result.ota.current_version) install_status=$($r.simulator_result.ota.install_status) active_partition=$($r.simulator_result.ota.active_partition)"
        if ($r.decision -eq "ALLOW" -and $r.status -eq "INSTALL_SUCCESS" -and $r.simulator_result.ota.current_version -eq "1.1.0") {
            Write-Host "  [PASS]" -ForegroundColor Green; $script:PASS++
        } else {
            Write-Host "  [FAIL] expected ALLOW/INSTALL_SUCCESS/current_version=1.1.0" -ForegroundColor Red; $script:FAIL++
        }
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# 15. Cockpit State Verification
# ========================================================================
Step "15. Cockpit State" {
    try {
        $s = ApiCall "$SIM/simulator/cockpit/state"
        Write-Host "  vehicle: speed=$($s.vehicle.speed) gear=$($s.vehicle.gear) soc=$($s.vehicle.battery_soc)"
        Write-Host "  ota: version=$($s.ota.current_version) status=$($s.ota.install_status) active_partition=$($s.ota.active_partition) rollback=$($s.ota.rollback_available)"
        Write-Host "  gateway: profile_source=$($s.gateway.profile_source)"
        if ($s.ota.current_version -eq "1.1.0" -and $s.ota.install_status -eq "INSTALL_SUCCESS") {
            Write-Host "  [PASS] OTA cockpit state verified" -ForegroundColor Green; $script:PASS++
        } else {
            Write-Host "  [FAIL] OTA state not VERIFIED" -ForegroundColor Red; $script:FAIL++
        }
        $events = ApiCall "$SIM/simulator/events"
        $otaEvents = ($events.events | Where-Object { $_.type -eq "OTA_INSTALL" })
        if ($otaEvents.Count -gt 0) {
            Write-Host "  [PASS] OTA_INSTALL events found: $($otaEvents.Count)" -ForegroundColor Green; $script:PASS++
        } else {
            Write-Host "  [FAIL] no OTA_INSTALL events — event types: $($events.events.type -join ',')" -ForegroundColor Red; $script:FAIL++
        }
    } catch { Write-Host "  ERROR: $_" -ForegroundColor Red; $script:FAIL++ }
}

# ========================================================================
# FINAL
# ========================================================================
Write-Host ""
Write-Host "===========================================" -ForegroundColor Cyan
$finalColor = if ($FAIL -eq 0) { "Green" } else { "Red" }
Write-Host "  PASS: $PASS  FAIL: $FAIL" -ForegroundColor $finalColor
if ($FAIL -eq 0) {
    Write-Host "  CONCLUSION: GRANT ID CONTRACT CLOSED / V2X_AND_OTA_FULL_FLOW_VERIFIED" -ForegroundColor Green
} else {
    Write-Host "  CONCLUSION: GRANT ID CONTRACT PARTIAL / BLOCKED_BY failures=$FAIL" -ForegroundColor Yellow
}
Write-Host "===========================================" -ForegroundColor Cyan
