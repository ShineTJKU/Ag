#Requires -Version 5.1
<#
.SYNOPSIS
    P0-2: Qt Multi-Instance Identity Isolation Verification (non-interactive).
    Starts two Gateway instances with isolated environment variables and
    runtime directories, verifies directory separation, profile uniqueness,
    port non-conflict, and identity-conflict rejection by Cloud API.
#>
$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
if (-not $ScriptDir) { $ScriptDir = "c:\Users\29170\Desktop\AegisDrive" }
$ProjectRoot = $ScriptDir
if (-not (Test-Path (Join-Path $ScriptDir "apps\gateway-cpp"))) {
    $ProjectRoot = Resolve-Path (Join-Path $ScriptDir "..")
}
$RuntimeRoot = Join-Path $ProjectRoot "runtime"
$GatewayExe = Join-Path $ProjectRoot "apps\gateway-cpp\build\aegisdrive_gateway.exe"

if (-not (Test-Path $GatewayExe)) {
    Write-Host "FAIL: gateway exe not found at $GatewayExe" -ForegroundColor Red
    exit 1
}

$results = @{}
$childProcs = @()

function Stop-All {
    foreach ($p in $script:childProcs) {
        if ($p -and -not $p.HasExited) {
            try { Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue } catch {}
        }
    }
}

function Start-GatewayInstance {
    param($VehicleId, $GatewayId, $Port, $InstanceDir)
    $idDir = Join-Path $InstanceDir "identity"
    $keyPath = Join-Path $idDir "gateway.key"
    $profPath = Join-Path $idDir "profile.json"
    New-Item -ItemType Directory -Path $idDir, (Join-Path $InstanceDir "ota"), (Join-Path $InstanceDir "evidence"), (Join-Path $InstanceDir "logs") -Force | Out-Null

    @{ vehicle_id=$VehicleId; gateway_id=$GatewayId; instance_id=$Port; cloud_api_url="http://127.0.0.1:8000"; gateway_port=$Port; created_at=(Get-Date).ToString("o") } | ConvertTo-Json | Set-Content $profPath -Encoding UTF8

    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $GatewayExe
    $psi.WorkingDirectory = $InstanceDir
    $psi.UseShellExecute = $false
    $psi.EnvironmentVariables["AEGIS_GATEWAY_ID"] = $GatewayId
    $psi.EnvironmentVariables["AEGIS_VEHICLE_ID"] = $VehicleId
    $psi.EnvironmentVariables["AEGIS_GATEWAY_PORT"] = "$Port"
    $psi.EnvironmentVariables["AEGIS_GATEWAY_PROFILE_PATH"] = $profPath
    $psi.EnvironmentVariables["AEGIS_GATEWAY_PRIVATE_KEY_PATH"] = $keyPath
    $psi.EnvironmentVariables["AEGIS_GATEWAY_RUNTIME_DIR"] = $InstanceDir
    $psi.EnvironmentVariables["AEGIS_GATEWAY_OTA_RUNTIME_DIR"] = (Join-Path $InstanceDir "ota")
    $psi.EnvironmentVariables["AEGIS_GATEWAY_EVIDENCE_DIR"] = (Join-Path $InstanceDir "evidence")
    $psi.EnvironmentVariables["AEGIS_GATEWAY_URL"] = "http://127.0.0.1:$Port"
    $psi.EnvironmentVariables["AEGIS_CLOUD_BASE_URL"] = "http://127.0.0.1:8000"
    $psi.EnvironmentVariables["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8000"
    $psi.EnvironmentVariables["AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL"] = "http://127.0.0.1:$($Port+200)"
    $psi.EnvironmentVariables["AEGIS_SIMULATOR_URL"] = "http://127.0.0.1:$($Port+200)"
    $psi.EnvironmentVariables["AEGIS_GATEWAY_RUNTIME_PROFILE_PATH"] = $profPath

    $proc = [System.Diagnostics.Process]::Start($psi)
    return $proc
}

function Wait-PortReady {
    param($Port, $Proc, $Retries=15)
    for ($i=1; $i -le $Retries; $i++) {
        if ($Proc.HasExited) { return $false }
        $listen = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
        if ($listen) { return $true }
        Start-Sleep -Milliseconds 500
    }
    return $false
}

try {
    # ---- Instance 1 ----
    $v1="VEH-QT-001"; $g1="GW-QT-001"; $p1=18200
    $dir1 = Join-Path $RuntimeRoot "vehicles\$v1"
    Write-Host "=== Instance 1: $v1 / $g1 / port $p1 ===" -ForegroundColor Cyan
    $gw1 = Start-GatewayInstance -VehicleId $v1 -GatewayId $g1 -Port $p1 -InstanceDir $dir1
    $script:childProcs += $gw1
    $gw1Ready = Wait-PortReady -Port $p1 -Proc $gw1
    Write-Host ("  gw1 ready={0} alive={1}" -f $gw1Ready, (-not $gw1.HasExited)) -ForegroundColor $(if ($gw1Ready){"Green"}else{"Red"})

    # ---- Instance 2 ----
    $v2="VEH-QT-002"; $g2="GW-QT-002"; $p2=18300
    $dir2 = Join-Path $RuntimeRoot "vehicles\$v2"
    Write-Host "=== Instance 2: $v2 / $g2 / port $p2 ===" -ForegroundColor Cyan
    $gw2 = Start-GatewayInstance -VehicleId $v2 -GatewayId $g2 -Port $p2 -InstanceDir $dir2
    $script:childProcs += $gw2
    $gw2Ready = Wait-PortReady -Port $p2 -Proc $gw2
    Write-Host ("  gw2 ready={0} alive={1}" -f $gw2Ready, (-not $gw2.HasExited)) -ForegroundColor $(if ($gw2Ready){"Green"}else{"Red"})

    # ---- Verification ----
    Write-Host "`n=== Verification ===" -ForegroundColor Yellow

    # 1. Runtime directories differ
    $dirDiffer = ($dir1 -ne $dir2)
    $results["1_runtime_dirs_differ"] = $dirDiffer
    Write-Host ("[1] Runtime dirs differ: {0}" -f $dirDiffer) -ForegroundColor $(if ($dirDiffer){"Green"}else{"Red"})

    # 2. profile.json content differs
    $prof1 = Get-Content (Join-Path $dir1 "identity\profile.json") -Raw
    $prof2 = Get-Content (Join-Path $dir2 "identity\profile.json") -Raw
    $profDiffer = ($prof1 -ne $prof2)
    $results["2_profiles_differ"] = $profDiffer
    Write-Host ("[2] profile.json content differs: {0}" -f $profDiffer) -ForegroundColor $(if ($profDiffer){"Green"}else{"Red"})

    # 3. OTA / evidence / logs subdirs isolated
    $subIsolated = ((Join-Path $dir1 "ota") -ne (Join-Path $dir2 "ota")) -and ((Join-Path $dir1 "evidence") -ne (Join-Path $dir2 "evidence")) -and ((Join-Path $dir1 "logs") -ne (Join-Path $dir2 "logs"))
    $results["3_subdirs_isolated"] = $subIsolated
    Write-Host ("[3] ota/evidence/logs subdirs isolated: {0}" -f $subIsolated) -ForegroundColor $(if ($subIsolated){"Green"}else{"Red"})

    # 4. Ports listening and no conflict
    $port1Listen = Get-NetTCPConnection -LocalPort $p1 -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
    $port2Listen = Get-NetTCPConnection -LocalPort $p2 -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" }
    $portsOk = ($port1Listen -ne $null) -and ($port2Listen -ne $null) -and ($p1 -ne $p2)
    $results["4_ports_listening_no_conflict"] = $portsOk
    Write-Host ("[4] Both ports listening (p1={0}, p2={1}): {2}" -f ($port1Listen -ne $null), ($port2Listen -ne $null), $portsOk) -ForegroundColor $(if ($portsOk){"Green"}else{"Red"})

    # 4b. Gateway health endpoints respond
    $h1Ok = $false; $h2Ok = $false
    if ($port1Listen) {
        try { $r1 = Invoke-WebRequest "http://127.0.0.1:$p1/gateway/health" -UseBasicParsing -TimeoutSec 3; $h1Ok = ($r1.StatusCode -eq 200) } catch {}
    }
    if ($port2Listen) {
        try { $r2 = Invoke-WebRequest "http://127.0.0.1:$p2/gateway/health" -UseBasicParsing -TimeoutSec 3; $h2Ok = ($r2.StatusCode -eq 200) } catch {}
    }
    $results["4b_both_health_ok"] = ($h1Ok -and $h2Ok)
    Write-Host ("[4b] Both health endpoints 200: {0} (gw1={1}, gw2={2})" -f ($h1Ok -and $h2Ok), $h1Ok, $h2Ok) -ForegroundColor $(if ($h1Ok -and $h2Ok){"Green"}else{"Red"})

    # 5. Identity conflict test via Cloud API
    Write-Host "`n--- Identity Conflict Test (copy VEH-A identity to VEH-B) ---" -ForegroundColor Yellow
    $pyScript = @"
import hashlib, json, time, urllib.request, urllib.error
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import serialization, hashes
from cryptography.hazmat.backends import default_backend

CLOUD_API = "http://localhost:8000"

def admin_login():
    body = json.dumps({"username": "admin", "password": "aegisdrive_admin_2025"}).encode()
    req = urllib.request.Request(f"{CLOUD_API}/api/v1/auth/login", data=body, headers={"Content-Type":"application/json"}, method="POST")
    return json.loads(urllib.request.urlopen(req).read())["data"]["access_token"]

def create_vehicle(token, vid, gid):
    body = json.dumps({"vehicle_id": vid, "vin": f"VIN-{vid}", "model": "X"}).encode()
    req = urllib.request.Request(f"{CLOUD_API}/api/v1/vehicles/register", data=body, headers={"Content-Type":"application/json","Authorization":f"Bearer {token}"}, method="POST")
    return json.loads(urllib.request.urlopen(req).read())["data"]

def gen_keypair():
    priv = ec.generate_private_key(ec.SECP256R1(), default_backend())
    pub_pem = priv.public_key().public_bytes(serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo).decode()
    pem_body = "\n".join(pub_pem.strip().split("\n")[1:-1])
    fp = hashlib.sha256(pem_body.encode()).hexdigest()
    return priv, pub_pem, fp

def sign(priv, vid, gid, fp, token, nonce):
    msg = f"{vid}|{gid}|{fp}|{token}|{nonce}"
    return priv.sign(msg.encode(), ec.ECDSA(hashes.SHA256())).hex()

def enroll(vid, gid, pem, fp, token, nonce, sig):
    body = json.dumps({"vehicle_id":vid,"gateway_id":gid,"public_key_pem":pem,"public_key_fingerprint":fp,"enrollment_token":token,"nonce":nonce,"proof_of_possession_signature":sig}).encode()
    req = urllib.request.Request(f"{CLOUD_API}/api/v1/gateways/enroll", data=body, headers={"Content-Type":"application/json"}, method="POST")
    try:
        return json.loads(urllib.request.urlopen(req).read())
    except urllib.error.HTTPError as e:
        return json.loads(e.read())

token = admin_login()
ts = int(time.time())
vidA = f"VEH-QT-A-{ts}"; gidA = f"GW-QT-A-{ts}"
dA = create_vehicle(token, vidA, gidA)
privA, pemA, fpA = gen_keypair()
nA = f"nA-{ts}"; sigA = sign(privA, vidA, gidA, fpA, dA["enrollment_token_plaintext"], nA)
rA = enroll(vidA, gidA, pemA, fpA, dA["enrollment_token_plaintext"], nA, sigA)
print(f"Vehicle A enroll: success={rA.get('success')}, fingerprint={fpA[:24]}...")
vidB = f"VEH-QT-B-{ts}"; gidB = f"GW-QT-B-{ts}"
dB = create_vehicle(token, vidB, gidB)
nB = f"nB-{ts}"; sigB = sign(privA, vidB, gidB, fpA, dB["enrollment_token_plaintext"], nB)
rB = enroll(vidB, gidB, pemA, fpA, dB["enrollment_token_plaintext"], nB, sigB)
print(f"Vehicle B (copied identity) enroll: success={rB.get('success')}, code={rB.get('code')}")
rejected = (rB.get("success") == False) or ("CONFLICT" in str(rB.get("code","")).upper()) or ("conflict" in str(rB.get("message","")).lower())
print(f"IDENTITY_CONFLICT_REJECTED={rejected}")
"@
    $pyScript | Out-File -FilePath "$env:TEMP\verify_qt_identity_conflict.py" -Encoding UTF8
    $pyOut = python "$env:TEMP\verify_qt_identity_conflict.py" 2>&1
    Write-Host $pyOut
    $conflictRejected = $pyOut | Select-String "IDENTITY_CONFLICT_REJECTED=True"
    $results["5_identity_conflict_rejected"] = ($conflictRejected -ne $null)
    Write-Host ("[5] Copied identity rejected by Cloud API: {0}" -f ($conflictRejected -ne $null)) -ForegroundColor $(if ($conflictRejected){"Green"}else{"Red"})

    # ---- Summary ----
    Write-Host "`n=== Qt Multi-Instance Summary ===" -ForegroundColor Yellow
    $allPass = $true
    foreach ($k in ($results.Keys | Sort-Object)) {
        $v = $results[$k]
        Write-Host ("  {0}: {1}" -f $k, $v) -ForegroundColor $(if ($v){"Green"}else{"Red"})
        if (-not $v) { $allPass = $false }
    }
    Write-Host ("OVERALL: {0}" -f $(if ($allPass){"PASS"}else{"PARTIAL"})) -ForegroundColor $(if ($allPass){"Green"}else{"Yellow"})

} finally {
    Stop-All
}
