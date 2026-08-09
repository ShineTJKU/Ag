param(
  [int]$Port = 8400,
  [string]$GatewayUrl = "http://127.0.0.1:8200"
)

$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$app = Join-Path $root "cockpit-runtime\vehicle-simulator"
$env:AEGIS_GATEWAY_URL = $GatewayUrl
Push-Location $app
try {
  python -m uvicorn src.main:app --host 0.0.0.0 --port $Port
} finally {
  Pop-Location
}
