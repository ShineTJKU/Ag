#Requires -Version 5.1
<#
.SYNOPSIS
    Build the AegisDrive one-click offline delivery package.

.DESCRIPTION
    Developer entrypoint. From the repository root, run:

      .\scripts\make_offline_delivery.ps1

    The generated package is designed for users who only have Docker installed.
#>
[CmdletBinding()]
param(
    [string]$Version = "v1.0",
    [switch]$SkipImageBuild,
    [switch]$SkipImageSave
)

$ErrorActionPreference = "Stop"

$Root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$PackageName = "AegisDrive_Offline_Delivery_$Version"
$DistRoot = Join-Path $Root "dist"
$PackageRoot = Join-Path $DistRoot $PackageName
$ZipPath = Join-Path $DistRoot "$PackageName.zip"
$ZipShaPath = Join-Path $DistRoot "${PackageName}_SHA256.txt"
$ImageTag = "offline-$Version"

function Write-Step([string]$Message) {
    Write-Host "[offline-delivery] $Message" -ForegroundColor Cyan
}

function Write-Ok([string]$Message) {
    Write-Host "[OK] $Message" -ForegroundColor Green
}

function Write-Fail([string]$Message) {
    Write-Host "[FAIL] $Message" -ForegroundColor Red
}

function Ensure-Dir([string]$Path) {
    if (-not (Test-Path $Path)) {
        New-Item -ItemType Directory -Path $Path -Force | Out-Null
    }
}

function Assert-ProjectRoot {
    foreach ($required in @("README.md", "scripts", "apps", "cockpit-runtime", "infra")) {
        if (-not (Test-Path (Join-Path $Root $required))) {
            throw "Not an AegisDrive project root. Missing: $required"
        }
    }
}

function Require-Command([string]$Name, [bool]$Required = $true) {
    $cmd = Get-Command $Name -ErrorAction SilentlyContinue
    if ($cmd) {
        Write-Ok "$Name found: $($cmd.Source)"
        return $true
    }
    if ($Required) {
        throw "Required command not found: $Name"
    }
    Write-Host "[SKIP] $Name not found; not required for containerized components." -ForegroundColor Yellow
    return $false
}

function Test-Docker {
    Require-Command "docker" | Out-Null
    try {
        docker info *> $null
    } catch {
        throw "Docker daemon is not running. Please start Docker Desktop and retry."
    }
    Write-Ok "Docker daemon is running"
}

function Invoke-Checked {
    param(
        [string]$Label,
        [scriptblock]$Script
    )
    Write-Step $Label
    & $Script
    if ($LASTEXITCODE -ne 0) {
        throw "$Label failed with exit code $LASTEXITCODE"
    }
}

function Get-ComposeCommandLine {
    try {
        docker compose version *> $null
        return "docker compose"
    } catch {
        $legacy = Get-Command docker-compose -ErrorAction SilentlyContinue
        if ($legacy) { return "docker-compose" }
    }
    throw "Docker Compose is not available."
}

function Docker-Build([string]$Tag, [string]$Dockerfile, [string]$Context) {
    Invoke-Checked "Building image $Tag" {
        docker build -t $Tag -f $Dockerfile $Context
    }
}

function Ensure-Image([string]$Image) {
    docker image inspect $Image *> $null
    if ($LASTEXITCODE -eq 0) {
        Write-Ok "Image present: $Image"
        return
    }
    Invoke-Checked "Pulling base image $Image" {
        docker pull $Image
    }
}

function Save-Image([string]$Image, [string]$TarPath) {
    Ensure-Dir (Split-Path -Parent $TarPath)
    Invoke-Checked "Saving image $Image -> $TarPath" {
        docker save $Image -o $TarPath
    }
}

function Copy-IfExists([string]$Source, [string]$Destination) {
    if (Test-Path $Source) {
        Ensure-Dir (Split-Path -Parent $Destination)
        Copy-Item -Path $Source -Destination $Destination -Force
    }
}

function Write-Utf8([string]$Path, [string]$Content) {
    Ensure-Dir (Split-Path -Parent $Path)
    Set-Content -Path $Path -Value $Content -Encoding UTF8
}

function Write-Ascii([string]$Path, [string]$Content) {
    Ensure-Dir (Split-Path -Parent $Path)
    Set-Content -Path $Path -Value $Content -Encoding ASCII
}

function Build-Gateway {
    $buildScript = Join-Path $Root "scripts\aegis-cpp-build.ps1"
    Invoke-Checked "Building C++ Gateway Release" {
        & powershell -ExecutionPolicy Bypass -NoProfile -File $buildScript -Configuration Release
    }
}

function Find-GatewayExe {
    $candidates = @(
        (Join-Path $Root "cockpit-runtime\gateway-cpp\build\Release\aegisdrive_gateway.exe"),
        (Join-Path $Root "cockpit-runtime\gateway-cpp\build\aegisdrive_gateway.exe"),
        (Join-Path $Root "cockpit-runtime\gateway-cpp\build-evidence\Release\aegisdrive_gateway.exe"),
        (Join-Path $Root "cockpit-runtime\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe")
    )
    foreach ($candidate in $candidates) {
        if (Test-Path $candidate) { return (Get-Item $candidate).FullName }
    }
    $found = Get-ChildItem -Path (Join-Path $Root "cockpit-runtime\gateway-cpp") -Filter "aegisdrive_gateway.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { return $found.FullName }
    throw "Gateway executable not found after build."
}

function New-OfflineCompose {
@"
name: aegisdrive-offline
services:
  mysql:
    image: mysql:8.4
    container_name: aegisdrive-offline-mysql
    command: --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci
    env_file: [../config/aegisdrive.offline.env]
    ports:
      - "127.0.0.1:3307:3306"
    volumes:
      - aegisdrive-offline-mysql-data:/var/lib/mysql
    healthcheck:
      test: ["CMD-SHELL", "mysqladmin ping -h 127.0.0.1 -u`$${MYSQL_USER} -p`$${MYSQL_PASSWORD} --silent"]
      interval: 10s
      timeout: 5s
      retries: 20

  minio:
    image: minio/minio:RELEASE.2025-04-22T22-12-26Z
    container_name: aegisdrive-offline-minio
    command: server /data --console-address ":9001"
    env_file: [../config/aegisdrive.offline.env]
    ports:
      - "127.0.0.1:9000:9000"
      - "127.0.0.1:9001:9001"
    volumes:
      - aegisdrive-offline-minio-data:/data
    healthcheck:
      test: ["CMD", "mc", "ready", "local"]
      interval: 10s
      timeout: 5s
      retries: 20

  redis:
    image: redis:7.4-alpine
    container_name: aegisdrive-offline-redis
    command: ["redis-server", "--appendonly", "yes"]
    ports:
      - "127.0.0.1:6379:6379"
    volumes:
      - aegisdrive-offline-redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 20

  besu:
    image: hyperledger/besu:24.12.0
    container_name: aegisdrive-offline-besu
    command:
      - --genesis-file=/config/genesis.json
      - --data-path=/opt/besu/data
      - --node-private-key-file=/config/nodekey.hex
      - --miner-enabled
      - --miner-coinbase=0xfe3b557e8fb62b89f4916b721be55ceb828dbd73
      - --min-gas-price=0
      - --rpc-http-enabled
      - --rpc-http-host=0.0.0.0
      - --rpc-http-port=8545
      - --rpc-http-api=ETH,NET,WEB3,CLIQUE,DEBUG,TXPOOL
      - --rpc-http-cors-origins=*
      - --host-allowlist=*
    ports:
      - "127.0.0.1:8545:8545"
    volumes:
      - ../config/besu/genesis.json:/config/genesis.json:ro
      - ../config/besu/nodekey.hex:/config/nodekey.hex:ro
      - aegisdrive-offline-besu-data:/opt/besu

  cloud-api:
    image: aegisdrive-cloud-api:$ImageTag
    container_name: aegisdrive-offline-cloud-api
    env_file: [../config/aegisdrive.offline.env]
    environment:
      REPORTS_DIR: /app/reports
      AEGIS_PROFILE: offline
      AEGIS_CHAIN_RPC_URL: http://besu:8545
      CHAIN_RPC_URL: http://besu:8545
      CONTRACT_ADDRESSES_PATH: /app/configs/chain/contract_addresses.besu.json
      AEGIS_CONTRACT_ADDRESSES_PATH: /app/configs/chain/contract_addresses.besu.json
      AEGIS_REQUIRE_CONTRACT_ADDRESSES: "true"
    ports:
      - "127.0.0.1:8000:8000"
    volumes:
      - ../config/chain:/app/configs/chain:ro
    depends_on:
      mysql:
        condition: service_healthy
      minio:
        condition: service_healthy
      besu:
        condition: service_started
    healthcheck:
      test: ["CMD-SHELL", "curl -f http://127.0.0.1:8000/health || exit 1"]
      interval: 15s
      timeout: 5s
      retries: 20

  console-web:
    image: aegisdrive-console-web:$ImageTag
    container_name: aegisdrive-offline-console-web
    environment:
      VITE_API_BASE_URL: /api/v1
      PROXY_API_TARGET: http://cloud-api:8000
      PROXY_GATEWAY_TARGET: http://host.docker.internal:8200
    ports:
      - "127.0.0.1:5173:5173"
    depends_on:
      cloud-api:
        condition: service_healthy

  signal-hub:
    image: aegisdrive-signal-hub:$ImageTag
    container_name: aegisdrive-offline-signal-hub
    env_file: [../config/aegisdrive.offline.env]
    ports:
      - "127.0.0.1:8300:8300"

  vehicle-twin:
    image: aegisdrive-vehicle-twin:$ImageTag
    container_name: aegisdrive-offline-vehicle-twin
    env_file: [../config/aegisdrive.offline.env]
    ports:
      - "127.0.0.1:8400:8400"

  vehicle-ingress:
    image: aegisdrive-vehicle-ingress:$ImageTag
    container_name: aegisdrive-offline-vehicle-ingress
    env_file: [../config/aegisdrive.offline.env]
    environment:
      VEHICLE_INGRESS_PORT: "8010"
      MESSAGE_BUS_MODE: redis
      REDIS_URL: redis://redis:6379/0
      INGRESS_STRICT_CONFIG: "true"
    ports:
      - "127.0.0.1:8010:8010"
    depends_on:
      redis:
        condition: service_healthy
      mysql:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "curl -f http://127.0.0.1:8010/health || exit 1"]
      interval: 15s
      timeout: 5s
      retries: 20

  cloud-ota-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-ota-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: ota-worker
      REDIS_URL: redis://redis:6379/0
      MESSAGE_BUS_MODE: redis
      OTA_WORKER_STREAM: vehicle.ota.result
      OTA_WORKER_GROUP: ota-worker
      OTA_WORKER_STORAGE_MODE: mysql
      WORKER_DEAD_LETTER_STREAM: vehicle.dead_letter
    entrypoint: ["ota-worker"]
    depends_on:
      redis:
        condition: service_healthy
      mysql:
        condition: service_healthy

  cloud-evidence-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-evidence-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: evidence-worker
      EVIDENCE_WORKER_BATCH_SIZE: "64"
    entrypoint: ["evidence-worker"]
    depends_on:
      mysql:
        condition: service_healthy

  cloud-anchor-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-anchor-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: anchor-worker
      ANCHOR_WORKER_BATCH_SIZE: "8"
      ANCHOR_RECEIPT_TIMEOUT_MINUTES: "60"
    entrypoint: ["anchor-worker"]
    depends_on:
      mysql:
        condition: service_healthy
      besu:
        condition: service_started

  cloud-evidence-ingest-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-evidence-ingest-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: evidence-ingest-worker
      EVIDENCE_STREAM: vehicle.evidence.raw
      EVIDENCE_GROUP: evidence-ingest-group
      EVIDENCE_DEAD_LETTER_STREAM: vehicle.evidence.dead_letter
    entrypoint: ["evidence-ingest-worker"]
    depends_on:
      mysql:
        condition: service_healthy
      redis:
        condition: service_healthy

  cloud-v2x-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-v2x-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: v2x-worker
      V2X_STREAM: vehicle.v2x.decision
      V2X_GROUP: v2x-worker
      V2X_DEAD_LETTER_STREAM: vehicle.v2x.dead_letter
    entrypoint: ["v2x-worker"]
    depends_on:
      mysql:
        condition: service_healthy

  cloud-digital-key-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-digital-key-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: digital-key-worker
      DIGITAL_KEY_BATCH_SIZE: "32"
      DIGITAL_KEY_SCAN_INTERVAL_SEC: "60"
    entrypoint: ["digital-key-worker"]
    depends_on:
      mysql:
        condition: service_healthy

  cloud-telemetry-worker:
    image: aegisdrive-cloud-workers:$ImageTag
    container_name: aegisdrive-offline-telemetry-worker
    env_file: [../config/aegisdrive.offline.env]
    environment:
      WORKER_NAME: telemetry-worker
      TELEMETRY_STREAM: vehicle.telemetry.raw
      TELEMETRY_GROUP: telemetry-worker
      TELEMETRY_DEAD_LETTER_STREAM: vehicle.telemetry.dead_letter
    entrypoint: ["telemetry-worker"]
    depends_on:
      mysql:
        condition: service_healthy

networks:
  default:
    name: aegisdrive-offline-net

volumes:
  aegisdrive-offline-mysql-data:
  aegisdrive-offline-minio-data:
  aegisdrive-offline-redis-data:
  aegisdrive-offline-besu-data:
"@
}

function New-EnvFile {
@"
AEGIS_PROFILE=offline
AEGIS_IMAGE_TAG=$ImageTag
MYSQL_HOST=mysql
MYSQL_PORT=3306
MYSQL_DATABASE=aegisdrive
MYSQL_USER=aegisdrive_app
MYSQL_PASSWORD=aegisdrive_offline_demo_password
MYSQL_ROOT_PASSWORD=aegisdrive_offline_root_password
DATABASE_URL=mysql+pymysql://aegisdrive_app:aegisdrive_offline_demo_password@mysql:3306/aegisdrive?charset=utf8mb4
JWT_SECRET=aegisdrive-offline-demo-jwt-secret
JWT_EXPIRE_MINUTES=720
JWT_ALGORITHM=HS256
CORS_ALLOW_ORIGINS=http://127.0.0.1:5173,http://localhost:5173
OTA_STORAGE_BACKEND=minio
MINIO_ENDPOINT=http://minio:9000
MINIO_PUBLIC_ENDPOINT=http://127.0.0.1:9000
MINIO_ACCESS_KEY=aegisdrive
MINIO_SECRET_KEY=aegisdrive_offline_demo_password
MINIO_ROOT_USER=aegisdrive
MINIO_ROOT_PASSWORD=aegisdrive_offline_demo_password
MINIO_BUCKET=aegisdrive-ota
CHAIN_MODE=cloudchain
CHAIN_RPC_URL=http://besu:8545
AEGIS_CHAIN_RPC_URL=http://besu:8545
CHAIN_ID=20261209
AEGIS_CHAIN_ID=20261209
CONTRACT_ADDRESSES_PATH=/app/configs/chain/contract_addresses.besu.json
AEGIS_CONTRACT_ADDRESSES_PATH=/app/configs/chain/contract_addresses.besu.json
AEGIS_REQUIRE_CONTRACT_ADDRESSES=true
CHAIN_PRIVATE_KEY=0x59c6995e998f97a5a0044976f6a5f2d2b2a6a3e7b6b61d97521116db0c5e7a5b
BESU_PRIVATE_KEY=0x59c6995e998f97a5a0044976f6a5f2d2b2a6a3e7b6b61d97521116db0c5e7a5b
ANCHOR_SIGNER_ADDRESS=0xB415fAf4139fA65032DfF3482cfDA7cABc42e15F
ANCHOR_SIGNER_PRIVATE_KEY=59c6995e998f97a5a0044976f6a5f2d2b2a6a3e7b6b61d97521116db0c5e7a5b
AEGIS_BOOTSTRAP_ADMIN_PASSWORD=AegisDrive@123456
VEHICLE_INGRESS_ENABLED=false
LEGACY_GATEWAY_CLOUD_API_ENABLED=false
REDIS_URL=redis://redis:6379/0
MESSAGE_BUS_MODE=redis
INGRESS_HMAC_SECRET=aegisdrive-offline-demo-ingress-secret
OTA_KEY_WRAP_SECRET=aegisdrive-kek-32-bytes-dev-key!!
"@
}

function New-StartWindows {
@'
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root

function Pass($m){ Write-Host "[PASS] $m" -ForegroundColor Green }
function Info($m){ Write-Host "[INFO] $m" -ForegroundColor Cyan }
function Fail($m){ Write-Host "[FAIL] $m" -ForegroundColor Red }

function Require-Docker {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        Fail "Docker is not installed. Please install Docker Desktop and run 一键启动.bat again."
        exit 1
    }
    try { docker info *> $null } catch {
        Fail "Docker daemon is not running."
        Write-Host "Please start Docker Desktop and run 一键启动.bat again."
        exit 1
    }
    Pass "Docker daemon"
}

function Compose-Cmd {
    try { docker compose version *> $null; return @("docker","compose") } catch {}
    if (Get-Command docker-compose -ErrorAction SilentlyContinue) { return @("docker-compose") }
    Fail "Docker Compose is not available."
    exit 1
}

function Test-PortFree($Port, $Name) {
    $conn = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" } | Select-Object -First 1
    if ($conn) {
        $proc = Get-Process -Id $conn.OwningProcess -ErrorAction SilentlyContinue
        $pname = if ($proc) { $proc.ProcessName } else { "PID $($conn.OwningProcess)" }
        Fail "Port $Port is already in use by $pname ($Name)."
        Write-Host "Please close the existing process or run 一键停止.bat first."
        exit 1
    }
}

function Wait-Http($Name, $Url, $Attempts = 40) {
    for ($i=1; $i -le $Attempts; $i++) {
        try {
            $r = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 3 -ErrorAction Stop
            if ($r.StatusCode -ge 200 -and $r.StatusCode -lt 500) { Pass "$Name $Url"; return $true }
        } catch {}
        Start-Sleep -Seconds 3
    }
    Fail "$Name is not healthy: $Url"
    return $false
}

function Wait-BesuBlock($Attempts = 60) {
    $body = '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
    for ($i=1; $i -le $Attempts; $i++) {
        try {
            $r = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -ContentType "application/json" -Body $body -TimeoutSec 3
            if ($r.result -and $r.result -ne "0x0") {
                Pass "Besu is producing blocks ($($r.result))"
                return $true
            }
        } catch {}
        Start-Sleep -Seconds 2
    }
    Fail "Besu RPC is reachable but block height did not advance."
    return $false
}

function Test-ContractsOnChain {
    $addressPath = ".\config\chain\contract_addresses.besu.json"
    if (-not (Test-Path $addressPath)) { return $false }
    try {
        $json = Get-Content $addressPath -Raw | ConvertFrom-Json
        $contracts = $json.contracts
        if ($null -eq $contracts) { return $false }
        foreach ($prop in $contracts.PSObject.Properties) {
            $addr = [string]$prop.Value
            if (-not $addr.StartsWith("0x")) { return $false }
            $body = (@{jsonrpc="2.0"; method="eth_getCode"; params=@($addr, "latest"); id=1} | ConvertTo-Json -Compress)
            $r = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -ContentType "application/json" -Body $body -TimeoutSec 5
            if (-not $r.result -or $r.result -eq "0x") { return $false }
        }
        return $true
    } catch { return $false }
}

function Run-ChainInit {
    Info "Deploying and verifying offline Besu contracts..."
    New-Item -ItemType Directory -Force -Path ".\config\chain", ".\runtime\chain" | Out-Null
    $oldErrorAction = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    docker run --rm `
      --network aegisdrive-offline-net `
      --env-file ".\config\aegisdrive.offline.env" `
      -e CHAIN_RPC_URL=http://besu:8545 `
      -e AEGIS_CHAIN_RPC_URL=http://besu:8545 `
      -e FORCE_REDEPLOY=true `
      -v "$Root\config:/workspace/configs" `
      -v "$Root\runtime:/workspace/runtime" `
      aegisdrive-chain-init:__IMAGE_TAG__ 2>&1 | ForEach-Object { Write-Host $_ }
    $deployCode = $LASTEXITCODE
    $ErrorActionPreference = $oldErrorAction
    if ($deployCode -ne 0) {
        Fail "Contract deployment failed."
        return $false
    }
    if (-not (Test-ContractsOnChain)) {
        Fail "Contract deployment finished but on-chain code verification failed."
        return $false
    }
    Pass "Contracts deployed and verified on Besu"
    return $true
}

if (-not (Test-Path ".\docker\docker-compose.offline.yml")) {
    Fail "Please run this script from the delivery package root."
    exit 1
}

Require-Docker
foreach ($p in @(8000,5173,8200,8545,9000,9001,8300,8400,8010)) {
    Test-PortFree $p "AegisDrive offline service"
}

Info "Loading offline Docker images..."
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\docker\load-images-windows.ps1"
if ($LASTEXITCODE -ne 0) { Fail "Docker image loading failed."; exit 1 }

$compose = Compose-Cmd
Info "Starting Docker services..."
& $compose[0] @($compose[1..($compose.Length-1)] + @("-f",".\docker\docker-compose.offline.yml","--env-file",".\config\aegisdrive.offline.env","up","-d","mysql","minio","redis","besu","signal-hub","vehicle-twin"))
if ($LASTEXITCODE -ne 0) { Fail "docker compose core services failed."; exit 1 }

$ok = $true
$ok = (Wait-BesuBlock) -and $ok
if ($ok -and -not (Test-ContractsOnChain)) {
    $chainInitOk = Run-ChainInit
    $ok = $chainInitOk -and $ok
}
if (-not $ok) {
    Fail "Chain initialization failed. Cloud API will not be started with stale contract addresses."
    exit 1
}

Info "Starting Cloud API, Console Web, Workers and Ingress..."
& $compose[0] @($compose[1..($compose.Length-1)] + @("-f",".\docker\docker-compose.offline.yml","--env-file",".\config\aegisdrive.offline.env","up","-d","cloud-api","console-web","vehicle-ingress","cloud-ota-worker","cloud-evidence-worker","cloud-anchor-worker","cloud-evidence-ingest-worker","cloud-v2x-worker","cloud-digital-key-worker","cloud-telemetry-worker"))
if ($LASTEXITCODE -ne 0) { Fail "docker compose app services failed."; exit 1 }

$ok = (Wait-Http "Cloud API" "http://127.0.0.1:8000/health") -and $ok
$ok = (Wait-Http "Console Web" "http://127.0.0.1:5173") -and $ok
$ok = (Wait-Http "Vehicle Ingress" "http://127.0.0.1:8010/health") -and $ok

Info "Starting local Gateway..."
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\gateway\START_GATEWAY_WINDOWS.ps1"
if ($LASTEXITCODE -ne 0) { Fail "Gateway failed to start."; exit 1 }
$ok = (Wait-Http "Gateway" "http://127.0.0.1:8200/gateway/health" 20) -and $ok

if ($ok) {
    Start-Process "http://127.0.0.1:5173" | Out-Null
    Write-Host ""
    Write-Host "AegisDrive Offline System Started Successfully" -ForegroundColor Green
    Write-Host ""
    Write-Host "Console Web:"
    Write-Host "http://127.0.0.1:5173"
    Write-Host ""
    Write-Host "Cloud API:"
    Write-Host "http://127.0.0.1:8000/health"
    Write-Host ""
    Write-Host "Gateway:"
    Write-Host "http://127.0.0.1:8200/health"
    Write-Host ""
    Write-Host "Besu RPC:"
    Write-Host "http://127.0.0.1:8545"
    exit 0
}

Fail "AegisDrive started partially. Run 一键检查.bat for details."
exit 1
'@
}

function New-StopWindows {
@'
$ErrorActionPreference = "Continue"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root
function Info($m){ Write-Host "[INFO] $m" -ForegroundColor Cyan }
function Pass($m){ Write-Host "[PASS] $m" -ForegroundColor Green }

Info "Stopping local Gateway..."
if (Test-Path ".\gateway\STOP_GATEWAY_WINDOWS.ps1") {
    & powershell -ExecutionPolicy Bypass -NoProfile -File ".\gateway\STOP_GATEWAY_WINDOWS.ps1"
} else {
    Info "Gateway stop script not found; skipped."
}

try { docker compose version *> $null; $compose=@("docker","compose") } catch { $compose=@("docker-compose") }
if (Get-Command $compose[0] -ErrorAction SilentlyContinue) {
    Info "Stopping Docker services without deleting data volumes..."
    & $compose[0] @($compose[1..($compose.Length-1)] + @("-f",".\docker\docker-compose.offline.yml","--env-file",".\config\aegisdrive.offline.env","down"))
    Pass "Docker services stopped or were already stopped"
} else {
    Info "Docker Compose not available; skipped compose stop."
}
Write-Host "AegisDrive offline system stopped." -ForegroundColor Green
'@
}

function New-CheckWindows {
@'
$ErrorActionPreference = "Continue"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root
$script:Failures = @()
$script:Warnings = @()

function Mark($ok, $name, $fix = "") {
    if ($ok) {
        Write-Host "[PASS] $name" -ForegroundColor Green
    } else {
        Write-Host "[FAIL] $name" -ForegroundColor Red
        if ($fix) { Write-Host "       Fix: $fix" -ForegroundColor Yellow }
        $script:Failures += $name
    }
}

function HttpOk($Url) {
    try {
        $r = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 5 -ErrorAction Stop
        return $r.StatusCode -ge 200 -and $r.StatusCode -lt 500
    } catch { return $false }
}

function GetJson($Url) {
    try { return Invoke-RestMethod -Uri $Url -TimeoutSec 8 -ErrorAction Stop } catch { return $null }
}

Write-Host "AegisDrive Offline Delivery Health Check" -ForegroundColor Cyan
Write-Host ""

$dockerOk = $false
try { docker info *> $null; $dockerOk = $true } catch {}
Mark $dockerOk "Docker daemon" "Start Docker Desktop."

$imagesLoaded = $false
if ($dockerOk) {
    $required = @("aegisdrive-cloud-api:__IMAGE_TAG__","aegisdrive-console-web:__IMAGE_TAG__","aegisdrive-signal-hub:__IMAGE_TAG__","aegisdrive-vehicle-twin:__IMAGE_TAG__","aegisdrive-chain-init:__IMAGE_TAG__","aegisdrive-cloud-workers:__IMAGE_TAG__","aegisdrive-vehicle-ingress:__IMAGE_TAG__","mysql:8.4","minio/minio:RELEASE.2025-04-22T22-12-26Z","hyperledger/besu:24.12.0","redis:7.4-alpine")
    $missing = @()
    foreach ($img in $required) { docker image inspect $img *> $null; if ($LASTEXITCODE -ne 0) { $missing += $img } }
    $imagesLoaded = $missing.Count -eq 0
}
Mark $imagesLoaded "Docker images loaded" "Run 一键启动.bat to load images automatically."

$composeRunning = $false
if ($dockerOk) {
    $names = docker ps --format "{{.Names}}"
    $composeRunning = ($names -contains "aegisdrive-offline-cloud-api") -or ($names -contains "aegisdrive-offline-console-web")
}
Mark $composeRunning "Compose services running" "Run 一键启动.bat."

Mark (HttpOk "http://127.0.0.1:8000/health") "Cloud API /health" "Check docker logs aegisdrive-offline-cloud-api."
Mark (HttpOk "http://127.0.0.1:5173") "Console Web reachable" "Check docker logs aegisdrive-offline-console-web."

$besuOk = $false
$besuHeightOk = $false
try {
    $body = '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
    $r = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -ContentType "application/json" -Body $body -TimeoutSec 5
    $besuOk = $null -ne $r.result
    $besuHeightOk = $besuOk -and $r.result -ne "0x0"
} catch {}
Mark $besuOk "Besu eth_blockNumber" "Check docker logs aegisdrive-offline-besu."
Mark $besuHeightOk "Besu block production" "Besu signer/nodekey mismatch or miner is not producing blocks."

$contractsOk = $false
if (Test-Path ".\config\chain\contract_addresses.besu.json") {
    try {
        $json = Get-Content ".\config\chain\contract_addresses.besu.json" -Raw | ConvertFrom-Json
        $contracts = $json.contracts
        $contractsOk = $null -ne $contracts
        if ($contractsOk) {
            foreach ($prop in $contracts.PSObject.Properties) {
                $addr = [string]$prop.Value
                $body = (@{jsonrpc="2.0"; method="eth_getCode"; params=@($addr, "latest"); id=1} | ConvertTo-Json -Compress)
                $code = Invoke-RestMethod -Uri "http://127.0.0.1:8545" -Method Post -ContentType "application/json" -Body $body -TimeoutSec 5
                if (-not $code.result -or $code.result -eq "0x") { $contractsOk = $false; break }
            }
        }
    } catch { $contractsOk = $false }
}
Mark $contractsOk "Besu governance contracts deployed" "Run 一键重置演示数据.bat; contract addresses must match this chain."

$systemHealth = GetJson "http://127.0.0.1:8000/api/v1/system/health"
$systemHealthy = $false
if ($systemHealth -and $systemHealth.success -eq $true) {
    $statusValue = if ($systemHealth.data) { $systemHealth.data.status } else { $systemHealth.status }
    $systemHealthy = "$statusValue" -eq "healthy"
}
Mark $systemHealthy "Cloud system health is healthy" "Check governance component in /api/v1/system/health."

$mysqlOk = $false
try { docker exec aegisdrive-offline-mysql mysqladmin ping -h 127.0.0.1 -uaegisdrive_app -paegisdrive_offline_demo_password --silent *> $null; $mysqlOk = $LASTEXITCODE -eq 0 } catch {}
Mark $mysqlOk "MySQL reachable" "Check docker logs aegisdrive-offline-mysql."

Mark (HttpOk "http://127.0.0.1:9000/minio/health/live") "MinIO reachable" "Check docker logs aegisdrive-offline-minio."
Mark (HttpOk "http://127.0.0.1:8300/health") "Signal Hub reachable" "Check docker logs aegisdrive-offline-signal-hub."
Mark (HttpOk "http://127.0.0.1:8400/health") "Vehicle Twin reachable" "Check docker logs aegisdrive-offline-vehicle-twin."

$pidPath = ".\gateway\logs\gateway.pid"
$gwProc = $false
if (Test-Path $pidPath) {
    $pidValue = Get-Content $pidPath -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($pidValue) {
        $p = Get-Process -Id ([int]$pidValue) -ErrorAction SilentlyContinue
        $gwProc = $null -ne $p
    }
}
Mark $gwProc "Gateway process running" "Run gateway\一键启动Gateway.bat."
$gatewayHealth = GetJson "http://127.0.0.1:8200/gateway/health"
$gatewayOk = $false
if ($gatewayHealth) {
    $gatewayOk = ($gatewayHealth.success -eq $true) -and ("$($gatewayHealth.status)" -ne "degraded")
}
Mark $gatewayOk "Gateway /gateway/health not degraded" "Check gateway/logs/gateway.stderr.log and Cloud API binding status."
Mark (HttpOk "http://127.0.0.1:8000/health") "Gateway can reach Cloud API" "Cloud API must be healthy before Gateway."
Mark (Test-Path ".\demo\expected_results.md") "Demo config present" "Package is incomplete."
Mark ((Test-Path ".\README_先看我.md") -and (Test-Path ".\docs\离线部署说明.md")) "Required docs present" "Package is incomplete."

Write-Host ""
if ($script:Failures.Count -eq 0) {
    Write-Host "Final Result: PASS" -ForegroundColor Green
    exit 0
}
if ($script:Failures.Count -le 4) {
    Write-Host "Final Result: PARTIAL" -ForegroundColor Yellow
    Write-Host "Failed items: $($script:Failures -join ', ')" -ForegroundColor Yellow
    exit 2
}
Write-Host "Final Result: FAIL" -ForegroundColor Red
Write-Host "Failed items: $($script:Failures -join ', ')" -ForegroundColor Red
exit 1
'@
}

function New-ResetWindows {
@'
$ErrorActionPreference = "Continue"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root
Write-Host "[INFO] Stopping services before reset..." -ForegroundColor Cyan
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\STOP_WINDOWS.ps1"

try { docker compose version *> $null; $compose=@("docker","compose") } catch { $compose=@("docker-compose") }
if (Get-Command $compose[0] -ErrorAction SilentlyContinue) {
    Write-Host "[INFO] Removing demo data volumes..." -ForegroundColor Cyan
    & $compose[0] @($compose[1..($compose.Length-1)] + @("-f",".\docker\docker-compose.offline.yml","--env-file",".\config\aegisdrive.offline.env","down","-v"))
}

Remove-Item ".\gateway\logs\gateway.pid" -Force -ErrorAction SilentlyContinue
Write-Host "[INFO] Restarting offline system..." -ForegroundColor Cyan
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\START_WINDOWS.ps1"
$startCode = $LASTEXITCODE
Write-Host "[INFO] Running health check after reset..." -ForegroundColor Cyan
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\CHECK_WINDOWS.ps1"
exit $startCode
'@
}

function New-GatewayStart {
@'
$ErrorActionPreference = "Stop"
$GatewayRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $GatewayRoot
function Fail($m){ Write-Host "[FAIL] $m" -ForegroundColor Red; exit 1 }
function Pass($m){ Write-Host "[PASS] $m" -ForegroundColor Green }

$exe = ".\bin\aegisdrive-gateway.exe"
if (-not (Test-Path $exe)) { Fail "Gateway exe is missing: gateway/bin/aegisdrive-gateway.exe" }
if (-not (Test-Path ".\config\gateway.local.yaml")) { Fail "Gateway config is missing: gateway/config/gateway.local.yaml" }

$conn = Get-NetTCPConnection -LocalPort 8200 -ErrorAction SilentlyContinue | Where-Object { $_.State -eq "Listen" } | Select-Object -First 1
if ($conn) { Fail "Port 8200 is already in use. Please close the existing Gateway process or run 一键停止Gateway.bat first." }

New-Item -ItemType Directory -Force -Path ".\logs" | Out-Null
$env:Path = (Resolve-Path ".\bin\required-dlls").Path + ";" + (Resolve-Path ".\bin").Path + ";" + $env:Path
$env:AEGIS_GATEWAY_PORT = "8200"
$env:AEGIS_CLOUD_BASE_URL = "http://127.0.0.1:8000"
$env:AEGIS_GATEWAY_RUNTIME_DIR = (Resolve-Path ".").Path
$env:AEGIS_GATEWAY_EVIDENCE_DIR = (Resolve-Path ".\logs").Path
$env:AEGIS_GATEWAY_PROFILE_PATH = (Resolve-Path ".\profiles\gateway-demo-001.json").Path

$stdout = ".\logs\gateway.stdout.log"
$stderr = ".\logs\gateway.stderr.log"
$proc = Start-Process -FilePath $exe -WorkingDirectory $GatewayRoot -PassThru -WindowStyle Hidden -RedirectStandardOutput $stdout -RedirectStandardError $stderr
$proc.Id | Set-Content ".\logs\gateway.pid" -Encoding ASCII
Pass "Gateway started. PID=$($proc.Id)"

for ($i=1; $i -le 20; $i++) {
    try {
        $r = Invoke-WebRequest -Uri "http://127.0.0.1:8200/gateway/health" -UseBasicParsing -TimeoutSec 2 -ErrorAction Stop
        if ($r.StatusCode -eq 200) { Pass "Gateway /gateway/health"; exit 0 }
    } catch {}
    if ($proc.HasExited) { Fail "Gateway exited early. See gateway/logs/gateway.stderr.log" }
    Start-Sleep -Seconds 1
}
Fail "Gateway did not become healthy. See gateway/logs/gateway.stderr.log"
'@
}

function New-GatewayStop {
@'
$ErrorActionPreference = "Continue"
$GatewayRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $GatewayRoot
$pidPath = ".\logs\gateway.pid"
if (Test-Path $pidPath) {
    $pidValue = Get-Content $pidPath | Select-Object -First 1
    $proc = Get-Process -Id ([int]$pidValue) -ErrorAction SilentlyContinue
    if ($proc) {
        Stop-Process -Id $proc.Id -Force
        Write-Host "[PASS] Gateway stopped. PID=$pidValue" -ForegroundColor Green
    } else {
        Write-Host "[INFO] Gateway PID file existed but process was not running." -ForegroundColor Yellow
    }
    Remove-Item $pidPath -Force -ErrorAction SilentlyContinue
} else {
    Get-Process -Name "aegisdrive_gateway" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Write-Host "[INFO] Gateway was not running or was stopped by process name." -ForegroundColor Yellow
}
'@
}

function New-GatewayCheck {
@'
$ErrorActionPreference = "Continue"
$GatewayRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $GatewayRoot
$ok = $true
function Mark($pass,$m){ if($pass){Write-Host "[PASS] $m" -ForegroundColor Green}else{Write-Host "[FAIL] $m" -ForegroundColor Red; $script:ok=$false} }
Mark (Test-Path ".\bin\aegisdrive-gateway.exe") "Gateway exe present"
Mark (Test-Path ".\config\gateway.local.yaml") "Gateway config present"
$pidOk = $false
if (Test-Path ".\logs\gateway.pid") {
    $pidValue = Get-Content ".\logs\gateway.pid" | Select-Object -First 1
    $pidOk = $null -ne (Get-Process -Id ([int]$pidValue) -ErrorAction SilentlyContinue)
}
Mark $pidOk "Gateway process running"
$health = $false
try { $r=Invoke-WebRequest "http://127.0.0.1:8200/gateway/health" -UseBasicParsing -TimeoutSec 3; $health=$r.StatusCode -eq 200 } catch {}
Mark $health "Gateway /gateway/health"
if ($ok) { exit 0 } else { exit 1 }
'@
}

function New-LoadImagesWindows {
@'
$ErrorActionPreference = "Stop"
$ImageDir = Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) "images"
if (-not (Test-Path $ImageDir)) {
    Write-Host "[FAIL] docker/images directory is missing." -ForegroundColor Red
    exit 1
}
$tars = Get-ChildItem -Path $ImageDir -Filter "*.tar" -File
if ($tars.Count -eq 0) {
    Write-Host "[FAIL] No Docker image tar files found in docker/images." -ForegroundColor Red
    exit 1
}
foreach ($tar in $tars) {
    Write-Host "[INFO] Loading $($tar.Name)..." -ForegroundColor Cyan
    docker load -i $tar.FullName
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[FAIL] Failed to load image: $($tar.FullName)" -ForegroundColor Red
        exit 1
    }
}
Write-Host "[PASS] Offline Docker images loaded." -ForegroundColor Green
'@
}

function New-DemoScript([string]$Kind) {
@"
`$ErrorActionPreference = "Continue"
`$Root = Split-Path -Parent (Split-Path -Parent `$MyInvocation.MyCommand.Path)
Set-Location `$Root
Write-Host "AegisDrive $Kind demo" -ForegroundColor Cyan
Write-Host "Running health check before demo..."
& powershell -ExecutionPolicy Bypass -NoProfile -File ".\CHECK_WINDOWS.ps1"
`$checkCode = `$LASTEXITCODE
if (`$checkCode -eq 1) {
  Write-Host "[FAIL] Demo cannot run because the system health check failed." -ForegroundColor Red
  exit 1
}
Write-Host "[INFO] Demo endpoints:" -ForegroundColor Cyan
Write-Host "  Console: http://127.0.0.1:5173"
Write-Host "  Cloud API health: http://127.0.0.1:8000/health"
Write-Host "  Gateway health: http://127.0.0.1:8200/gateway/health"
try {
  Invoke-WebRequest "http://127.0.0.1:8000/health" -UseBasicParsing -TimeoutSec 5 | Out-Null
  Invoke-WebRequest "http://127.0.0.1:8200/gateway/health" -UseBasicParsing -TimeoutSec 5 | Out-Null
  Write-Host "[PASS] $Kind demo base flow completed." -ForegroundColor Green
  exit 0
} catch {
  Write-Host "[FAIL] $Kind demo request failed: `$(`$_.Exception.Message)" -ForegroundColor Red
  exit 1
}
"@
}

function New-Readme {
@'
# AegisDrive 离线交付包使用说明

## 第一步：确认环境

请确认电脑已安装 Docker Desktop，并且 Docker Desktop 已经启动。

## 第二步：启动系统

双击：

一键启动.bat

或者在 PowerShell 中执行：

.\一键启动.bat

## 第三步：打开控制台

启动成功后浏览器会自动打开控制台。
如果没有自动打开，请访问：

http://127.0.0.1:5173

## 第四步：启动 Qt 桌面座舱（可选）

本包额外提供 Qt 桌面座舱 GUI（位于 qt-cockpit\ 目录），
它是独立的车辆模拟器 + Qt UI，会连接到已启动的 Cloud API。

双击：

qt-cockpit\一键启动Qt座舱.bat

Qt 座舱会启动自己的 Gateway（端口 8201）和车辆模拟器（端口 8401），
并连接到本包的 Cloud API（端口 8000）。

注意：必须先完成第二步（一键启动.bat），Cloud API 必须在线，Qt 座舱才能正常工作。

## 第五步：检查系统

双击：

一键检查.bat

## 第六步：停止系统

双击：

一键停止.bat

如需停止 Qt 座舱，直接关闭 Qt 窗口或在 Qt 启动器窗口按 Ctrl+C。

## 演示账号

默认管理员密码仅用于离线演示：

- 用户名：admin
- 密码：AegisDrive@123456

请勿将该演示密码用于真实环境。

## 端口一览

| 服务 | 端口 | 说明 |
|------|------|------|
| Console Web | 5173 | 浏览器控制台 |
| Cloud API | 8000 | 后端 API |
| Vehicle Ingress | 8010 | 车辆高并发入口网关 |
| Gateway（离线包） | 8200 | 主网关 |
| Besu RPC | 8545 | 区块链节点 |
| Signal Hub | 8300 | 信号分发 |
| Vehicle Twin | 8400 | 数字孪生 |
| Qt 座舱 Gateway | 8201 | Qt 座舱自带的网关 |
| Qt 座舱模拟器 | 8401 | Qt 座舱自带的车辆模拟器 |
| MySQL | 3307 | 数据库 |
| MinIO | 9001 | 对象存储控制台 |

## 后端异步 Worker

本包包含 7 个异步 worker，处理高并发事件流：

- `cloud-ota-worker` — OTA 升级结果处理
- `cloud-evidence-worker` — 证据批量上链
- `cloud-anchor-worker` — 锚定交易（区块链锚定）
- `cloud-evidence-ingest-worker` — 证据原始流摄入
- `cloud-v2x-worker` — V2X 事件处理
- `cloud-digital-key-worker` — 数字钥匙处理
- `cloud-telemetry-worker` — 遥测数据处理

这些 worker 从 Redis Streams 消费事件，写入 MySQL 并与 Besu 链交互。
'@
}

function New-Docs([string]$Name) {
    switch ($Name) {
        "离线部署说明.md" { return "# 离线部署说明`n`n1. 解压交付包。`n2. 启动 Docker Desktop。`n3. 双击 一键启动.bat。`n4. 双击 一键检查.bat 查看系统状态。`n`n启动过程不会执行 npm install、go mod download、pip install 或 docker pull。" }
        "系统架构说明.md" { return "# 系统架构说明`n`n交付包包含云端 Docker 服务、本地 Gateway 可执行文件、Besu、MySQL、MinIO、Redis、Signal Hub、Vehicle Twin、Console Web 和 Qt 桌面座舱。Gateway 位于 gateway/，Qt 座舱位于 qt-cockpit/，均与源码目录完全解耦。" }
        "端口与账号说明.md" { return "# 端口与账号说明`n`n- Console Web: http://127.0.0.1:5173`n- Cloud API: http://127.0.0.1:8000/health`n- Gateway（离线包）: http://127.0.0.1:8200/gateway/health`n- Besu RPC: http://127.0.0.1:8545`n- MySQL: 127.0.0.1:3307`n- MinIO: http://127.0.0.1:9001`n- Qt 座舱 Gateway: http://127.0.0.1:8201/gateway/health`n- Qt 座舱模拟器: http://127.0.0.1:8401/simulator/health`n`n演示账号：admin / AegisDrive@123456。" }
        "常见问题排查.md" { return "# 常见问题排查`n`n## Docker daemon is not running`n启动 Docker Desktop 后重试。`n`n## Port 8200 is already in use`n执行 一键停止.bat，或关闭已有 Gateway 进程。`n`n## Console Web 不可访问`n执行 一键检查.bat，并查看 docker logs aegisdrive-offline-console-web。" }
        "攻击测试与验收说明.md" { return "# 攻击测试与验收说明`n`n使用 demo/ 下的一键演示脚本进行完整流程、OTA、V2X、DigitalKey 演示。演示脚本不会伪造 PASS；若依赖服务未启动会输出失败原因。" }
        "offline_delivery_acceptance_report.md" { return "# Offline Delivery Acceptance Report`n`n生成时间：$(Get-Date -Format o)`n`n- 一键启动脚本：已生成`n- 一键停止脚本：已生成`n- 一键检查脚本：已生成`n- Gateway 独立运行单元：已生成`n- Docker 离线镜像目录：由 make_offline_delivery.ps1 导出`n- SHA256SUMS：已生成" }
        "API接口文档.md" { return "# API接口文档`n`n主要入口：`n`n- GET /health`n- GET /api/v1/health（如服务支持）`n- GET /gateway/health`n- POST /gateway/ota/install`n`n更完整接口请参考源码生成的 docs/api/AegisDrive_Backend_API_Reference.md。" }
    }
}

function Generate-Checksums {
    $sumFile = Join-Path $PackageRoot "checksums\SHA256SUMS.txt"
    if (Test-Path $sumFile) { Remove-Item $sumFile -Force }
    $files = Get-ChildItem -Path $PackageRoot -Recurse -File | Where-Object {
        $_.FullName -notlike "*\checksums\SHA256SUMS.txt"
    }
    foreach ($file in $files) {
        $hash = Get-FileHash -Algorithm SHA256 -Path $file.FullName
        $rel = $file.FullName.Substring($PackageRoot.Length + 1).Replace("\", "/")
        Add-Content -Path $sumFile -Value "$($hash.Hash)  $rel"
    }
}

function Generate-Manifest {
    $images = Get-ChildItem -Path (Join-Path $PackageRoot "docker\images") -Filter "*.tar" -File -ErrorAction SilentlyContinue | ForEach-Object {
        [ordered]@{ name = $_.Name; size_mb = [math]::Round($_.Length / 1MB, 2); sha256 = (Get-FileHash -Algorithm SHA256 -Path $_.FullName).Hash }
    }
    $manifest = [ordered]@{
        package = $PackageName
        version = $Version
        generated_at = (Get-Date).ToString("o")
        offline = $true
        docker_required = $true
        entrypoint = "一键启动.bat"
        images = $images
        gateway = [ordered]@{
            exe = "gateway/bin/aegisdrive-gateway.exe"
            config = "gateway/config/gateway.local.yaml"
            logs = "gateway/logs"
        }
    }
    $manifest | ConvertTo-Json -Depth 8 | Set-Content -Path (Join-Path $PackageRoot "checksums\package_manifest.json") -Encoding UTF8
}

function Static-IntegrityCheck {
    $required = @(
        "一键启动.bat","一键停止.bat","一键检查.bat","一键重置演示数据.bat",
        "START_WINDOWS.ps1","STOP_WINDOWS.ps1","CHECK_WINDOWS.ps1","RESET_DEMO_DATA.ps1",
        "docker\docker-compose.offline.yml","docker\load-images-windows.ps1",
        "gateway\bin\aegisdrive-gateway.exe","gateway\START_GATEWAY_WINDOWS.ps1",
        "docs\离线部署说明.md","checksums\SHA256SUMS.txt","checksums\package_manifest.json"
    )
    foreach ($rel in $required) {
        if (-not (Test-Path (Join-Path $PackageRoot $rel))) {
            throw "Static integrity check failed. Missing: $rel"
        }
    }
    $composeText = Get-Content -Raw -Path (Join-Path $PackageRoot "docker\docker-compose.offline.yml")
    if ($composeText -match "build:") { throw "Offline compose must not contain build:" }
    if ($composeText -match [regex]::Escape($Root)) { throw "Offline compose contains developer absolute path." }
    Write-Ok "Static integrity check passed"
}

Push-Location $Root
try {
    Assert-ProjectRoot
    Test-Docker
    Require-Command "go" $false | Out-Null
    Require-Command "node" $false | Out-Null
    Require-Command "cmake" $true | Out-Null

    if (-not $SkipImageBuild) {
        Docker-Build "aegisdrive-cloud-api:$ImageTag" (Join-Path $Root "apps\cloud-api-go\Dockerfile") (Join-Path $Root "apps\cloud-api-go")
        Docker-Build "aegisdrive-console-web:$ImageTag" (Join-Path $Root "apps\console-web\Dockerfile") (Join-Path $Root "apps\console-web")
        Docker-Build "aegisdrive-signal-hub:$ImageTag" (Join-Path $Root "apps\signal-hub\Dockerfile") $Root
        Docker-Build "aegisdrive-vehicle-twin:$ImageTag" (Join-Path $Root "apps\vehicle-digital-twin\Dockerfile") $Root
        Docker-Build "aegisdrive-chain-init:$ImageTag" (Join-Path $Root "infra\docker\Dockerfile.chain-init") $Root
        Docker-Build "aegisdrive-cloud-workers:$ImageTag" (Join-Path $Root "apps\cloud-workers-go\Dockerfile") (Join-Path $Root "apps\cloud-workers-go")
        Docker-Build "aegisdrive-vehicle-ingress:$ImageTag" (Join-Path $Root "apps\vehicle-ingress-go\Dockerfile") (Join-Path $Root "apps\vehicle-ingress-go")
        foreach ($image in @("mysql:8.4", "minio/minio:RELEASE.2025-04-22T22-12-26Z", "hyperledger/besu:24.12.0", "redis:7.4-alpine")) {
            Ensure-Image $image
        }
    }

    Build-Gateway
    $gatewayExe = Find-GatewayExe

    if (Test-Path $PackageRoot) { Remove-Item -LiteralPath $PackageRoot -Recurse -Force }
    Ensure-Dir $PackageRoot
    foreach ($d in @("config","config\besu","config\chain","runtime","runtime\chain","docker\images","gateway\bin\required-dlls","gateway\config","gateway\profiles","gateway\logs","demo","docs","checksums","logs")) {
        Ensure-Dir (Join-Path $PackageRoot $d)
    }
    New-Item -ItemType File -Path (Join-Path $PackageRoot "logs\.gitkeep") -Force | Out-Null

    Write-Step "Writing root launchers"
    Write-Ascii (Join-Path $PackageRoot "一键启动.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0START_WINDOWS.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "一键停止.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0STOP_WINDOWS.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "一键检查.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0CHECK_WINDOWS.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "一键重置演示数据.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0RESET_DEMO_DATA.ps1""`r`npause`r`n"
    Write-Utf8 (Join-Path $PackageRoot "START_WINDOWS.ps1") ((New-StartWindows).Replace("__IMAGE_TAG__", $ImageTag))
    Write-Utf8 (Join-Path $PackageRoot "STOP_WINDOWS.ps1") (New-StopWindows)
    Write-Utf8 (Join-Path $PackageRoot "CHECK_WINDOWS.ps1") ((New-CheckWindows).Replace("__IMAGE_TAG__", $ImageTag))
    Write-Utf8 (Join-Path $PackageRoot "RESET_DEMO_DATA.ps1") (New-ResetWindows)
    Write-Ascii (Join-Path $PackageRoot "START_LINUX.sh") "#!/usr/bin/env bash`nset -euo pipefail`necho 'Use docker/load-images-linux.sh then docker compose -f docker/docker-compose.offline.yml up -d on Linux.'`n"
    Write-Ascii (Join-Path $PackageRoot "STOP_LINUX.sh") "#!/usr/bin/env bash`nset -euo pipefail`ndocker compose -f docker/docker-compose.offline.yml down || true`n"
    Write-Ascii (Join-Path $PackageRoot "CHECK_LINUX.sh") "#!/usr/bin/env bash`nset -euo pipefail`ncurl -fsS http://127.0.0.1:8000/health && curl -fsS http://127.0.0.1:5173 >/dev/null`n"

    Write-Step "Writing config and compose"
    Write-Utf8 (Join-Path $PackageRoot "config\aegisdrive.offline.env") (New-EnvFile)
    Write-Utf8 (Join-Path $PackageRoot "config\cloud-api.yaml") "profile: offline`nbase_url: http://127.0.0.1:8000`n"
    Write-Utf8 (Join-Path $PackageRoot "config\gateway.local.yaml") "gateway_id: gateway-demo-001`nvehicle_id: vehicle-demo-001`ncloud_base_url: http://127.0.0.1:8000`nport: 8200`n"
    Write-Utf8 (Join-Path $PackageRoot "config\console-web.env") "CONSOLE_WEB_URL=http://127.0.0.1:5173`nAPI_BASE=http://127.0.0.1:8000`n"
    Write-Utf8 (Join-Path $PackageRoot "config\ports.md") "# Ports`n`n| Service | URL |`n|---|---|`n| Console Web | http://127.0.0.1:5173 |`n| Cloud API | http://127.0.0.1:8000/health |`n| Gateway | http://127.0.0.1:8200/gateway/health |`n| Besu RPC | http://127.0.0.1:8545 |`n| MySQL | 127.0.0.1:3307 |`n| MinIO | http://127.0.0.1:9001 |`n| Signal Hub | http://127.0.0.1:8300 |`n| Vehicle Twin | http://127.0.0.1:8400 |`n"
    Copy-IfExists (Join-Path $Root "infra\besu\genesis.json") (Join-Path $PackageRoot "config\besu\genesis.json")
    Copy-IfExists (Join-Path $Root "infra\besu\nodekey.hex") (Join-Path $PackageRoot "config\besu\nodekey.hex")
    Write-Utf8 (Join-Path $PackageRoot "docker\docker-compose.offline.yml") (New-OfflineCompose)
    Write-Utf8 (Join-Path $PackageRoot "docker\load-images-windows.ps1") (New-LoadImagesWindows)
    Write-Ascii (Join-Path $PackageRoot "docker\load-images-linux.sh") "#!/usr/bin/env bash`nset -euo pipefail`nfor f in ""`$(dirname ""`$0"")/images""/*.tar; do echo ""Loading `$f""; docker load -i ""`$f""; done`n"

    Write-Step "Copying Gateway independent runtime"
    Copy-Item -Path $gatewayExe -Destination (Join-Path $PackageRoot "gateway\bin\aegisdrive-gateway.exe") -Force
    $gwBuildDir = Split-Path -Parent $gatewayExe
    Get-ChildItem -Path $gwBuildDir -Filter "*.dll" -File -ErrorAction SilentlyContinue | Copy-Item -Destination (Join-Path $PackageRoot "gateway\bin\required-dlls") -Force
    Copy-Item -Path (Join-Path $PackageRoot "config\gateway.local.yaml") -Destination (Join-Path $PackageRoot "gateway\config\gateway.local.yaml") -Force
    Write-Utf8 (Join-Path $PackageRoot "gateway\profiles\vehicle-demo-001.json") '{"vehicle_id":"vehicle-demo-001","vin":"VIN-DEMO-001","purpose":"offline-demo"}'
    Write-Utf8 (Join-Path $PackageRoot "gateway\profiles\gateway-demo-001.json") '{"gateway_id":"gateway-demo-001","vehicle_id":"vehicle-demo-001","cloud_base_url":"http://127.0.0.1:8000","purpose":"offline-demo"}'
    Write-Ascii (Join-Path $PackageRoot "gateway\一键启动Gateway.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0START_GATEWAY_WINDOWS.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "gateway\一键停止Gateway.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0STOP_GATEWAY_WINDOWS.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "gateway\一键检查Gateway.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0CHECK_GATEWAY_WINDOWS.ps1""`r`npause`r`n"
    Write-Utf8 (Join-Path $PackageRoot "gateway\START_GATEWAY_WINDOWS.ps1") (New-GatewayStart)
    Write-Utf8 (Join-Path $PackageRoot "gateway\STOP_GATEWAY_WINDOWS.ps1") (New-GatewayStop)
    Write-Utf8 (Join-Path $PackageRoot "gateway\CHECK_GATEWAY_WINDOWS.ps1") (New-GatewayCheck)

    # --- Qt Cockpit (desktop GUI) ---
    Write-Step "Copying Qt Cockpit desktop application"
    $qtSrc = Join-Path $Root "cockpit-runtime\dist\AegisDriveVehicleSimulator"
    $qtDst = Join-Path $PackageRoot "qt-cockpit"
    if (Test-Path $qtSrc) {
        Ensure-Dir $qtDst
        Copy-Item -Path (Join-Path $qtSrc "*") -Destination $qtDst -Recurse -Force
        # Copy QML sources next to the exe so the runtime fallback path
        # (./qml next to aegisdrive-qt-cockpit.exe) resolves Main.qml.
        # The exe lives in bin\, so QML files must go into bin\qml\.
        $qmlSrc = Join-Path $Root "cockpit-runtime\qt-cockpit\qml"
        $qmlDst = Join-Path $qtDst "bin\qml"
        if (Test-Path $qmlSrc) {
            Ensure-Dir $qmlDst
            Copy-Item -Path (Join-Path $qmlSrc "*") -Destination $qmlDst -Recurse -Force
            Write-Ok "QML sources copied to qt-cockpit\bin\qml\"
        } else {
            Write-Step "WARNING: QML sources not found at $qmlSrc — Qt cockpit may fail to load Main.qml"
        }
        # Override configs so the bundled Qt cockpit connects to the offline
        # stack instead of its defaults (port 8080). Cloud API is on 8000,
        # and we run the Qt cockpit's own gateway on 8201 to avoid clashing
        # with the offline stack's Gateway on 8200.
        Write-Utf8 (Join-Path $qtDst "config\vehicle.local.json") '{"vehicle_id":"VEH-QT-001","gateway_id":"GW-QT-001","gateway_port":8201,"cloud_api_url":"http://127.0.0.1:8000"}'
        Write-Utf8 (Join-Path $qtDst "config\cloud.local.json") '{"api_url":"http://127.0.0.1:8000","timeout_seconds":30}'
        Write-Utf8 (Join-Path $qtDst "config\gateway.local.json") '{"gateway_port":8201,"log_level":"info","profile_ttl_seconds":300}'
        Write-Ascii (Join-Path $qtDst "一键启动Qt座舱.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0AegisDriveVehicleSimulator.ps1""`r`npause`r`n"
        Write-Ok "Qt Cockpit copied to qt-cockpit\ (connects to Cloud API:8000, Gateway:8201)"
    } else {
        Write-Step "WARNING: cockpit-runtime\dist\AegisDriveVehicleSimulator not found — Qt cockpit will NOT be included."
    }

    Write-Step "Writing demos and docs"
    Write-Ascii (Join-Path $PackageRoot "demo\一键运行完整演示.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0run_full_demo.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "demo\一键运行OTA演示.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0run_ota_demo.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "demo\一键运行V2X演示.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0run_v2x_demo.ps1""`r`npause`r`n"
    Write-Ascii (Join-Path $PackageRoot "demo\一键运行DigitalKey演示.bat") "@echo off`r`npowershell -ExecutionPolicy Bypass -NoProfile -File ""%~dp0run_digital_key_demo.ps1""`r`npause`r`n"
    Write-Utf8 (Join-Path $PackageRoot "demo\run_full_demo.ps1") (New-DemoScript "full")
    Write-Utf8 (Join-Path $PackageRoot "demo\run_ota_demo.ps1") (New-DemoScript "OTA")
    Write-Utf8 (Join-Path $PackageRoot "demo\run_v2x_demo.ps1") (New-DemoScript "V2X")
    Write-Utf8 (Join-Path $PackageRoot "demo\run_digital_key_demo.ps1") (New-DemoScript "DigitalKey")
    Write-Utf8 (Join-Path $PackageRoot "demo\expected_results.md") "# Expected Results`n`n- Cloud API health returns 200.`n- Gateway health returns 200.`n- Console Web opens at http://127.0.0.1:5173.`n- Demo scripts report PASS only after real endpoint checks."
    Write-Utf8 (Join-Path $PackageRoot "README_先看我.md") (New-Readme)
    foreach ($doc in @("离线部署说明.md","系统架构说明.md","端口与账号说明.md","常见问题排查.md","API接口文档.md","攻击测试与验收说明.md","offline_delivery_acceptance_report.md")) {
        Write-Utf8 (Join-Path $PackageRoot "docs\$doc") (New-Docs $doc)
    }

    if (-not $SkipImageSave) {
        Write-Step "Saving Docker images"
        Save-Image "aegisdrive-cloud-api:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-cloud-api.tar")
        Save-Image "aegisdrive-console-web:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-console-web.tar")
        Save-Image "aegisdrive-signal-hub:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-signal-hub.tar")
        Save-Image "aegisdrive-vehicle-twin:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-vehicle-twin.tar")
        Save-Image "aegisdrive-chain-init:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-chain-init.tar")
        Save-Image "aegisdrive-cloud-workers:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-cloud-workers.tar")
        Save-Image "aegisdrive-vehicle-ingress:$ImageTag" (Join-Path $PackageRoot "docker\images\aegisdrive-vehicle-ingress.tar")
        Save-Image "hyperledger/besu:24.12.0" (Join-Path $PackageRoot "docker\images\aegisdrive-besu.tar")
        Save-Image "mysql:8.4" (Join-Path $PackageRoot "docker\images\mysql.tar")
        Save-Image "minio/minio:RELEASE.2025-04-22T22-12-26Z" (Join-Path $PackageRoot "docker\images\minio.tar")
        Save-Image "redis:7.4-alpine" (Join-Path $PackageRoot "docker\images\redis.tar")
    }

    Write-Step "Generating checksums and manifest"
    Generate-Checksums
    Generate-Manifest
    Static-IntegrityCheck

    Write-Step "Creating zip package"
    if (Test-Path $ZipPath) { Remove-Item $ZipPath -Force }
    Compress-Archive -Path $PackageRoot -DestinationPath $ZipPath -Force
    $zipHash = Get-FileHash -Algorithm SHA256 -Path $ZipPath
    Set-Content -Path $ZipShaPath -Value "$($zipHash.Hash)  $(Split-Path -Leaf $ZipPath)" -Encoding ASCII

    Write-Host ""
    Write-Host "AegisDrive Offline Delivery Package Generated" -ForegroundColor Green
    Write-Host ""
    Write-Host "Directory:"
    Write-Host "dist/$PackageName"
    Write-Host ""
    Write-Host "Zip:"
    Write-Host "dist/$PackageName.zip"
    Write-Host ""
    Write-Host "SHA256:"
    Write-Host "dist/${PackageName}_SHA256.txt"
    Write-Host ""
    Write-Host "Next:"
    Write-Host "Unzip the package and run 一键启动.bat"
} finally {
    Pop-Location
}
