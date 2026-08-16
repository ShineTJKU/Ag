# generate-secrets.ps1 — creates runtime-v1 secret files (deployment V1).
# Usage:  powershell -ExecutionPolicy Bypass -File deploy/runtime-v1/scripts/generate-secrets.ps1
# Creates deploy/runtime-v1/secrets/* (git-ignored). Existing files are kept
# unless -Force is passed (idempotent restarts must NOT rotate secrets).
param([switch]$Force)

$ErrorActionPreference = 'Stop'
$dir = Join-Path (Join-Path $PSScriptRoot '..') 'secrets'
New-Item -ItemType Directory -Force -Path $dir | Out-Null

function New-SecretFile {
  param($name, $len)
  $path = Join-Path $dir $name
  if ((Test-Path $path) -and -not $Force) { Write-Host ("keep " + $name + " (exists)"); return }
  $bytes = New-Object byte[] $len
  $rng = New-Object System.Security.Cryptography.RNGCryptoServiceProvider; $rng.GetBytes($bytes)
  $hex = [System.BitConverter]::ToString($bytes).Replace('-','').ToLower()
  Set-Content -Path $path -Value $hex -NoNewline -Encoding ASCII
  Write-Host ("generated " + $name)
}

# 64 hex chars = 32 random bytes
New-SecretFile -name 'mysql_root_password' -len 32
New-SecretFile -name 'mysql_password' -len 32
New-SecretFile -name 'jwt_secret' -len 64
New-SecretFile -name 'minio_access_key' -len 16
New-SecretFile -name 'minio_secret_key' -len 32
New-SecretFile -name 'ota_key_wrap_secret' -len 32
New-SecretFile -name 'bootstrap_admin_password' -len 24

# Anchor signer: a FRESH secp256k1 key for this deployment instance.
# The derived address becomes EXPECTED_SIGNER_ADDRESS (and must be granted
# the required roles during the explicit deploy-contracts phase).
$signer = Join-Path $dir 'anchor_signer_private_key'
if (-not (Test-Path $signer) -or $Force) {
  $bytes = New-Object byte[] 32
  $rng = New-Object System.Security.Cryptography.RNGCryptoServiceProvider; $rng.GetBytes($bytes)
  $hex = [System.BitConverter]::ToString($bytes).Replace('-','').ToLower()
  Set-Content -Path $signer -Value $hex -NoNewline -Encoding ASCII
  Write-Host 'generated anchor_signer_private_key'
} else {
  Write-Host 'keep anchor_signer_private_key (exists)'
}

Write-Host ''
Write-Host 'Secrets ready. Derive EXPECTED_SIGNER_ADDRESS from anchor_signer_private_key'
Write-Host 'and set it (plus V1_GATEWAY_EVIDENCE_ANCHOR_REGISTRY) when invoking compose.'