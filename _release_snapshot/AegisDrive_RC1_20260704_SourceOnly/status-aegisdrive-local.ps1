$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $repoRoot 'infra\docker\docker-compose.platform-cloudchain.yml'
$backendHealthUrl = 'http://127.0.0.1:8000/health'
$frontendUrl = 'http://127.0.0.1:5173'

function Test-DockerDaemon() {
  cmd /c "docker info >nul 2>nul"
  return ($LASTEXITCODE -eq 0)
}

Write-Host '=== Docker Services ===' -ForegroundColor Green
$dockerReady = Test-DockerDaemon
if (-not $dockerReady) {
  Write-Host 'Docker Desktop is not running.' -ForegroundColor Yellow
}

if ($dockerReady) {
  docker compose -f $composeFile ps | Out-Host
}

Write-Host ''
Write-Host '=== HTTP Checks ===' -ForegroundColor Green
foreach ($item in @(
  @{ Name = 'Frontend'; Url = $frontendUrl },
  @{ Name = 'Backend'; Url = $backendHealthUrl }
)) {
  try {
    $resp = Invoke-WebRequest -Uri $item.Url -UseBasicParsing -TimeoutSec 5
    Write-Host ("{0,-8} OK  {1}" -f $item.Name, $item.Url) -ForegroundColor Cyan
  } catch {
    Write-Host ("{0,-8} FAIL {1}" -f $item.Name, $item.Url) -ForegroundColor Yellow
  }
}

Write-Host ''
Write-Host '=== Admin Login ===' -ForegroundColor Green
Write-Host 'admin / AegisDrive@123456'
