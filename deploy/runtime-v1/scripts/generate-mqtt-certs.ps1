# generate-mqtt-certs.ps1 — M1 test PKI for the MQTT broker (TLS 8883).
# Usage:  powershell -ExecutionPolicy Bypass -File deploy/runtime-v1/scripts/generate-mqtt-certs.ps1
#
# Creates deploy/runtime-v1/secrets/mqtt/ (git-ignored):
#   ca.pem            test CA certificate        (public)
#   ca.key            test CA private key        (NEVER commit)
#   broker.pem        broker certificate         (public)
#   broker.key        broker private key         (NEVER commit)
#   vehicle-veh001.pem  vehicle client cert      (public)
#   vehicle-veh001.key  vehicle client key       (NEVER commit)
#   wrong-vehicle.pem   UNSIGNED cert (wrong CA) (public — for DENY test)
#   wrong-vehicle.key                               (NEVER commit)
#
# This PKI is for the M1 transport acceptance ONLY. Production identity
# requires the real OEM/operator PKI (see ADR-016 §5 identity layers).
param([switch]$Force)

$ErrorActionPreference = 'Stop'
$dir = Join-Path (Join-Path $PSScriptRoot '..') 'secrets\mqtt'
New-Item -ItemType Directory -Force -Path $dir | Out-Null

function Invoke-OpenSSL {
  param([string[]]$OpenSSLArgs)
  $p = Get-Command openssl -ErrorAction SilentlyContinue
  if (-not $p) { throw 'openssl not found on PATH — required to generate MQTT test PKI' }
  & openssl @OpenSSLArgs
  if ($LASTEXITCODE -ne 0) { throw ("openssl failed: " + ($OpenSSLArgs -join ' ')) }
}

if (-not $Force -and (Test-Path (Join-Path $dir 'broker.pem'))) {
  Write-Host 'mqtt PKI exists (use -Force to regenerate)'
  exit 0
}

# --- CA ---
Invoke-OpenSSL -OpenSSLArgs @('req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1',
  '-keyout',(Join-Path $dir 'ca.key'),'-out',(Join-Path $dir 'ca.pem'),
  '-days','3650','-nodes','-subj','/CN=AegisDrive-M1-Test-CA')

# --- Broker cert ---
Invoke-OpenSSL -OpenSSLArgs @('req','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1',
  '-keyout',(Join-Path $dir 'broker.key'),'-out',(Join-Path $dir 'broker.csr'),
  '-nodes','-subj','/CN=localhost')
# SAN: localhost + 127.0.0.1 so the TLS client validates the broker hostname.
$san = (Join-Path $dir 'broker.ext')
Set-Content -Path $san -Value "subjectAltName=DNS:localhost,IP:127.0.0.1"
Invoke-OpenSSL -OpenSSLArgs @('x509','-req','-in',(Join-Path $dir 'broker.csr'),
  '-CA',(Join-Path $dir 'ca.pem'),'-CAkey',(Join-Path $dir 'ca.key'),
  '-CAcreateserial','-out',(Join-Path $dir 'broker.pem'),'-days','3650','-extfile',$san)

# --- Vehicle cert (signed by CA) ---
Invoke-OpenSSL -OpenSSLArgs @('req','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1',
  '-keyout',(Join-Path $dir 'vehicle-veh001.key'),'-out',(Join-Path $dir 'vehicle-veh001.csr'),
  '-nodes','-subj','/CN=vehicle_VEH-001')
$vsan = (Join-Path $dir 'vehicle.ext')
Set-Content -Path $vsan -Value "subjectAltName=DNS:vehicle_VEH-001"
Invoke-OpenSSL -OpenSSLArgs @('x509','-req','-in',(Join-Path $dir 'vehicle-veh001.csr'),
  '-CA',(Join-Path $dir 'ca.pem'),'-CAkey',(Join-Path $dir 'ca.key'),
  '-CAcreateserial','-out',(Join-Path $dir 'vehicle-veh001.pem'),'-days','3650','-extfile',$vsan)

# --- Wrong vehicle cert (self-signed, NOT by the CA) → TLS DENY test ---
Invoke-OpenSSL -OpenSSLArgs @('req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:prime256v1',
  '-keyout',(Join-Path $dir 'wrong-vehicle.key'),'-out',(Join-Path $dir 'wrong-vehicle.pem'),
  '-days','3650','-nodes','-subj','/CN=vehicle_VEH-002')

# Cleanup CSRs (no private key material left in place beyond the key files)
Remove-Item (Join-Path $dir 'broker.csr'),(Join-Path $dir 'vehicle-veh001.csr'),$san,$vsan -ErrorAction SilentlyContinue

# Fingerprints (public) for evidence
Write-Host '--- certificate fingerprints (public) ---'
foreach ($f in 'ca.pem','broker.pem','vehicle-veh001.pem','wrong-vehicle.pem') {
  $fp = & openssl x509 -in (Join-Path $dir $f) -noout -fingerprint -sha256 2>$null
  Write-Host ($f + ': ' + $fp)
}
Write-Host 'MQTT_PKI_GENERATED'