param([string]$Configuration="Release")
$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root "apps\gateway-cpp\build\$Configuration\aegisdrive_gateway.exe"
if (-not (Test-Path $exe)) {
  & (Join-Path $PSScriptRoot "aegis-cpp-build.ps1") -Configuration $Configuration
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
$proc = Start-Process -FilePath $exe -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 2
try {
  Invoke-RestMethod "http://127.0.0.1:8200/health" | ConvertTo-Json -Depth 4
} finally {
  if (!$proc.HasExited) { Stop-Process -Id $proc.Id -Force }
}
