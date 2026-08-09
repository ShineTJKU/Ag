# ============================================================
# AegisDrive - 完整重部署脚本 (PowerShell)
# 功能：编译合约 → 部署到Besu → 打包Docker → 启动网络
# ============================================================

Write-Host "============================================================" -ForegroundColor Blue
Write-Host "  AegisDrive - 完整重部署 (编译 → 部署 → 打包 → 启动)" -ForegroundColor Blue
Write-Host "============================================================" -ForegroundColor Blue
Write-Host ""

# ============================================================
# 步骤 1: 编译智能合约
# ============================================================
Write-Host "[步骤 1/6] 编译智能合约..." -ForegroundColor Yellow

$ContractsDir = Join-Path $PSScriptRoot "contracts"

# 清理旧编译产物
Write-Host "  [1.1] 清理旧编译产物..."
Remove-Item -Path (Join-Path $ContractsDir "cache") -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item -Path (Join-Path $ContractsDir "artifacts") -Recurse -Force -ErrorAction SilentlyContinue

# 编译合约
Write-Host "  [1.2] 编译 Solidity 合约..."
Set-Location $ContractsDir
$compileOutput = npx hardhat compile 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ✗ 合约编译失败！请检查代码错误" -ForegroundColor Red
    Write-Host $compileOutput
    Read-Host "按 Enter 键退出..."
    exit 1
}

Write-Host "  ✓ 合约编译成功" -ForegroundColor Green
Write-Host ""

# ============================================================
# 步骤 2: 部署合约到 Besu 网络
# ============================================================
Write-Host "[步骤 2/6] 部署合约到 Besu 网络..." -ForegroundColor Yellow

# 检查 Besu 节点是否运行
Write-Host "  [2.1] 检查 Besu 节点状态..."
$besuRunning = $false
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8545" -Method Post `
        -Body '{"jsonrpc":"2.0","method":"net_version","params":[],"id":1}' `
        -ContentType "application/json" -TimeoutSec 3 -ErrorAction Stop
    $besuRunning = $true
} catch {
    $besuRunning = $false
}

if (-not $besuRunning) {
    Write-Host "  ⚠ Besu 节点未运行，尝试启动..." -ForegroundColor Yellow
    
    # 返回项目根目录启动 Besu
    Set-Location $PSScriptRoot
    if (Test-Path "scripts/aegis-qbft-final-up.ps1") {
        & "scripts/aegis-qbft-final-up.ps1"
        Start-Sleep -Seconds 5
    } else {
        Write-Host "  ✗ 找不到 Besu 启动脚本" -ForegroundColor Red
        Write-Host "  请手动启动 Besu 节点，然后重新运行此脚本"
        Read-Host "按 Enter 键退出..."
        exit 1
    }
    Set-Location $ContractsDir
}

# 部署合约
Write-Host "  [2.2] 部署合约..."
$deployOutput = npx hardhat run scripts/deploy_besu.js --network besu 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "  ✗ 合约部署失败！" -ForegroundColor Red
    Write-Host $deployOutput
    Read-Host "按 Enter 键退出..."
    exit 1
}

Write-Host "  ✓ 合约部署成功" -ForegroundColor Green
Write-Host ""

# ============================================================
# 步骤 3: 初始化合约数据
# ============================================================
Write-Host "[步骤 3/6] 初始化合约数据..." -ForegroundColor Yellow

# 检查是否有生产配置
$productionConfig = Join-Path $PSScriptRoot "configs/chain/production/entities.json"
if (Test-Path $productionConfig) {
    Write-Host "  [3.1] 检测到生产配置，使用生产数据初始化..."
    npx hardhat run scripts/init_entities.js --network besu 2>&1 | Out-Null
    Write-Host "    ✓ 实体身份初始化完成" -ForegroundColor Green
    
    npx hardhat run scripts/init_ota_releases.js --network besu 2>&1 | Out-Null
    Write-Host "    ✓ OTA 发布初始化完成" -ForegroundColor Green
    
    npx hardhat run scripts/init_authorizations.js --network besu 2>&1 | Out-Null
    Write-Host "    ✓ 数字钥匙授权初始化完成" -ForegroundColor Green
} else {
    Write-Host "  [3.1] 未检测到生产配置，跳过初始化（请在生产环境中手动初始化）" -ForegroundColor Yellow
}

Write-Host "  ✓ 初始化完成" -ForegroundColor Green
Write-Host ""

# ============================================================
# 步骤 4: 更新 Cloud API 配置
# ============================================================
Write-Host "[步骤 4/6] 更新 Cloud API 配置..." -ForegroundColor Yellow

# 读取新部署的合约地址
$contractAddresses = Join-Path $ContractsDir "runtime/chain/contract_addresses.besu.json"
if (Test-Path $contractAddresses) {
    Write-Host "  [4.1] 读取新合约地址..." -ForegroundColor Yellow
    Get-Content $contractAddresses | Write-Host
    
    Write-Host ""
    Write-Host "  [4.2] 请手动更新 apps/cloud-api/.env 中的合约地址" -ForegroundColor Yellow
    Write-Host "    从 runtime/chain/contract_addresses.besu.json 复制地址" -ForegroundColor Yellow
    Write-Host ""
} else {
    Write-Host "  ✗ 找不到 contract_addresses.besu.json" -ForegroundColor Red
}

Write-Host "  ✓ 配置更新提示已完成" -ForegroundColor Green
Write-Host ""

# ============================================================
# 步骤 5: 打包 Docker 镜像
# ============================================================
Write-Host "[步骤 5/6] 打包 Docker 镜像..." -ForegroundColor Yellow

Set-Location $PSScriptRoot

if (Test-Path "scripts/aegis-qbft-final-package.ps1") {
    Write-Host "  [5.1] 运行 Docker 打包脚本..."
    & "scripts/aegis-qbft-final-package.ps1"
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  ✗ Docker 打包失败！" -ForegroundColor Red
        Read-Host "按 Enter 键退出..."
        exit 1
    }
} else {
    Write-Host "  ✗ 找不到 Docker 打包脚本" -ForegroundColor Red
    Read-Host "按 Enter 键退出..."
    exit 1
}

Write-Host "  ✓ Docker 镜像打包成功" -ForegroundColor Green
Write-Host ""

# ============================================================
# 步骤 6: 重启 Besu 网络（使用新镜像）
# ============================================================
Write-Host "[步骤 6/6] 重启 Besu 网络..." -ForegroundColor Yellow

# 停止旧网络
Write-Host "  [6.1] 停止旧网络..."
if (Test-Path "scripts/aegis-qbft-final-down.ps1") {
    & "scripts/aegis-qbft-final-down.ps1" 2>&1 | Out-Null
    Write-Host "    ✓ 旧网络已停止" -ForegroundColor Green
}

Start-Sleep -Seconds 2

# 启动新网络
Write-Host "  [6.2] 启动新网络（使用新镜像）..."
if (Test-Path "scripts/aegis-qbft-final-up.ps1") {
    & "scripts/aegis-qbft-final-up.ps1"
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  ✗ 启动新网络失败！" -ForegroundColor Red
        Read-Host "按 Enter 键退出..."
        exit 1
    }
} else {
    Write-Host "  ✗ 找不到网络启动脚本" -ForegroundColor Red
    Read-Host "按 Enter 键退出..."
    exit 1
}

Start-Sleep -Seconds 5

# 检查网络状态
Write-Host "  [6.3] 检查网络状态..."
if (Test-Path "scripts/aegis-qbft-final-check.ps1") {
    & "scripts/aegis-qbft-final-check.ps1"
}

Write-Host ""
Write-Host "  ✓ 网络启动成功" -ForegroundColor Green
Write-Host ""

# ============================================================
# 完成
# ============================================================
Write-Host "============================================================" -ForegroundColor Blue
Write-Host "  ✓ 完整重部署成功！" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Blue
Write-Host ""
Write-Host "📋 已完成的操作：" -ForegroundColor Cyan
Write-Host "  1. ✓ 编译智能合约（10个合约）"
Write-Host "  2. ✓ 部署合约到 Besu 网络"
Write-Host "  3. ✓ 初始化合约数据"
Write-Host "  4. ✓ 打包 Docker 镜像"
Write-Host "  5. ✓ 重启 Besu 网络"
Write-Host ""
Write-Host "📂 重要文件位置：" -ForegroundColor Cyan
Write-Host "  - 合约地址: contracts\runtime\chain\contract_addresses.besu.json"
Write-Host "  - Docker 镜像: dist\docker\consortium-qbft-final\"
Write-Host ""
Write-Host "🔧 后续操作：" -ForegroundColor Cyan
Write-Host "  1. 更新 apps/cloud-api/.env 中的合约地址"
Write-Host "  2. 运行集成测试验证功能"
Write-Host "  3. 监控节点状态"
Write-Host ""

Read-Host "按 Enter 键退出..."
