# Trusted Gateway v3 — demo smoke test
# Builds, starts the gateway in demo (SIMULATED truth) mode and asserts the
# three headline scenarios of the design book §9.

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$bin = Join-Path $env:TEMP "tgw3-smoke.exe"

Push-Location $root
$env:GOCACHE = Join-Path (Split-Path -Parent $root) ".gocache"
$env:GOPATH = Join-Path (Split-Path -Parent $root) ".gopath"
$env:GOTOOLCHAIN = "local"
go build -o $bin ./cmd/gateway
Pop-Location

$env:AEGIS_LISTEN_ADDR = "127.0.0.1:18090"
$env:AEGIS_GATEWAY_ID = "gw-01"
$env:AEGIS_VEHICLE_ID = "vehicle-01"
$env:AEGIS_TRUST_ANCHOR_PEM = "demo-anchor"
$env:AEGIS_DEMO_TRUTH = "1"
$env:AEGIS_VEHICLE_BACKEND = "simulator"

$proc = Start-Process -FilePath $bin -PassThru -WindowStyle Hidden
try {
    Start-Sleep -Seconds 2
    $base = "http://127.0.0.1:18090"

    $meta = Invoke-RestMethod -Uri "$base/api/meta" -Method Get
    if ($meta.truth_source -ne "simulated") { throw "meta truth_source expected simulated" }

    $req = @{
        scenario_id = "normal-ota"
        request = @{ gateway_id="gw-01"; vehicle_id="vehicle-01"; actor_identity_id="aid-1";
                     domain="OTA"; action="install"; resource_id="release-1" }
    } | ConvertTo-Json -Depth 5
    $r1 = Invoke-RestMethod -Uri "$base/api/decide" -Method Post -ContentType "application/json" -Body $req
    if ($r1.decision -ne "ALLOW") { throw "normal-ota expected ALLOW, got $($r1.decision): $($r1.reason)" }
    if ($r1.execution.provider -ne "simulator") { throw "expected simulator execution" }

    $req2 = @{
        scenario_id = "governance-revoked"
        request = @{ gateway_id="gw-01"; vehicle_id="vehicle-01"; actor_identity_id="aid-1";
                     domain="OTA"; action="install"; resource_id="release-1" }
    } | ConvertTo-Json -Depth 5
    $r2 = Invoke-RestMethod -Uri "$base/api/decide" -Method Post -ContentType "application/json" -Body $req2
    if ($r2.decision -ne "DENY" -or $r2.reason -ne "CHAIN_GOVERNANCE_SUSPENDED") {
        throw "governance-revoked expected DENY CHAIN_GOVERNANCE_SUSPENDED, got $($r2.decision) $($r2.reason)"
    }

    $req3 = @{
        scenario_id = "normal-ota"
        request = @{ gateway_id="gw-02"; vehicle_id="vehicle-01"; actor_identity_id="aid-1";
                     domain="OTA"; action="install"; resource_id="release-1" }
    } | ConvertTo-Json -Depth 5
    $r3 = Invoke-RestMethod -Uri "$base/api/decide" -Method Post -ContentType "application/json" -Body $req3
    if ($r3.decision -ne "DENY" -or $r3.reason -ne "GATEWAY_BINDING_MISMATCH") {
        throw "illegal-binding expected DENY GATEWAY_BINDING_MISMATCH, got $($r3.decision) $($r3.reason)"
    }

    Write-Host "SMOKE PASS: normal-ota=ALLOW / governance-revoked=DENY / illegal-binding=DENY"
} finally {
    Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
}
