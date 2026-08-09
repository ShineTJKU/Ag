$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$composeFile = Join-Path $repoRoot 'infra\docker\docker-compose.platform-cloudchain.yml'
$frontendDir = Join-Path $repoRoot 'apps\console-web'
$frontendUrl = 'http://127.0.0.1:5173'
$backendHealthUrl = 'http://127.0.0.1:8000/health'
$frontendWindowTitle = 'AegisDrive Console Web Dev Server'

function Test-Command($name) {
  $null -ne (Get-Command $name -ErrorAction SilentlyContinue)
}

function Test-DockerDaemon() {
  cmd /c "docker info >nul 2>nul"
  return ($LASTEXITCODE -eq 0)
}

function Wait-HttpReady($url, $timeoutSeconds) {
  $deadline = (Get-Date).AddSeconds($timeoutSeconds)
  while ((Get-Date) -lt $deadline) {
    try {
      $resp = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 3
      if ($resp.StatusCode -ge 200 -and $resp.StatusCode -lt 500) {
        return $true
      }
    } catch {
      Start-Sleep -Seconds 2
    }
  }
  return $false
}

function Ensure-FrontendDeps() {
  $nodeModules = Join-Path $frontendDir 'node_modules'
  if (-not (Test-Path $nodeModules)) {
    Write-Host '[frontend] Installing npm dependencies...' -ForegroundColor Cyan
    npm install --prefix $frontendDir
  }
}

function Start-FrontendServer() {
  $existing = Get-CimInstance Win32_Process -ErrorAction SilentlyContinue |
    Where-Object { $_.CommandLine -like '*vite*--host 127.0.0.1 --port 5173*' -or $_.CommandLine -like '*npm run dev -- --host 127.0.0.1 --port 5173*' }

  if ($existing) {
    Write-Host '[frontend] Dev server already running on 5173.' -ForegroundColor Yellow
    return
  }

  $listening5173 = Get-NetTCPConnection -State Listen -LocalPort 5173 -ErrorAction SilentlyContinue
  if ($listening5173) {
    throw 'Port 5173 is already occupied by another process. Please free it before starting AegisDrive local demo.'
  }

  Write-Host '[frontend] Starting Vite dev server in a new PowerShell window...' -ForegroundColor Cyan
  $cmdLine = 'title ' + $frontendWindowTitle + ' && cd /d "' + $frontendDir + '" && npm.cmd run dev -- --host 127.0.0.1 --port 5173'
  Start-Process cmd.exe -ArgumentList @('/k', $cmdLine) -WorkingDirectory $frontendDir
}

if (-not (Test-Command 'docker')) {
  throw 'Docker is not installed or not available in PATH.'
}
if (-not (Test-Command 'npm')) {
  throw 'npm is not installed or not available in PATH.'
}
if (-not (Test-DockerDaemon)) {
  throw 'Docker Desktop is not running. Start Docker Desktop first, then run this script again.'
}

Write-Host '[backend] Starting Docker services: mysql, minio, besu, cloud-api...' -ForegroundColor Cyan
docker compose -f $composeFile up -d mysql minio besu cloud-api | Out-Host

Write-Host '[backend] Waiting for Cloud API health check...' -ForegroundColor Cyan
if (-not (Wait-HttpReady -url $backendHealthUrl -timeoutSeconds 120)) {
  throw "Cloud API did not become ready within 120 seconds. Check: docker compose -f `"$composeFile`" ps"
}

Ensure-FrontendDeps
Start-FrontendServer

Write-Host ''
Write-Host 'AegisDrive local demo is starting up.' -ForegroundColor Green
Write-Host "Frontend: $frontendUrl"
Write-Host 'Backend:  http://127.0.0.1:8000'
Write-Host 'Admin:    admin / AegisDrive@123456'
Write-Host ''
Write-Host 'Useful commands:' -ForegroundColor Green
Write-Host "  docker compose -f `"$composeFile`" ps"
Write-Host "  powershell -ExecutionPolicy Bypass -File `"$repoRoot\stop-aegisdrive-local.ps1`""
Write-Host ''
Start-Process $frontendUrl
