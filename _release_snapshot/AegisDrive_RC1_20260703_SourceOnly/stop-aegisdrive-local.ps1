$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $repoRoot 'infra\docker\docker-compose.platform-cloudchain.yml'
$frontendWindowTitle = 'AegisDrive Console Web Dev Server'

function Test-DockerDaemon() {
  cmd /c "docker info >nul 2>nul"
  return ($LASTEXITCODE -eq 0)
}

Write-Host '[backend] Stopping Docker services...' -ForegroundColor Cyan
if (Test-DockerDaemon) {
  docker compose -f $composeFile stop cloud-api besu minio mysql | Out-Host
} else {
  Write-Host '[backend] Docker Desktop is not running, skipping docker stop.' -ForegroundColor Yellow
}

Write-Host '[frontend] Stopping Vite dev server processes...' -ForegroundColor Cyan
$frontendProcesses = Get-CimInstance Win32_Process -ErrorAction SilentlyContinue |
  Where-Object {
    $_.CommandLine -like '*npm run dev -- --host 127.0.0.1 --port 5173*' -or
    $_.CommandLine -like '*vite*--host 127.0.0.1 --port 5173*' -or
    $_.CommandLine -like ('*' + $frontendWindowTitle + '*')
  }

foreach ($proc in $frontendProcesses) {
  try {
    Stop-Process -Id $proc.ProcessId -Force -ErrorAction Stop
  } catch {
    Write-Warning "Failed to stop PID $($proc.ProcessId): $($_.Exception.Message)"
  }
}

Write-Host 'AegisDrive local demo services stopped.' -ForegroundColor Green
