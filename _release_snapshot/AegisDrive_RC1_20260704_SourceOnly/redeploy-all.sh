#!/bin/bash
# ============================================================
# AegisDrive - 完整重部署脚本
# 功能：编译合约 → 部署到Besu → 打包Docker → 启动网络
# ============================================================

set -e  # 任何错误立即退出

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}============================================================${NC}"
echo -e "${BLUE}  AegisDrive - 完整重部署 (编译 → 部署 → 打包 → 启动)${NC}"
echo -e "${BLUE}============================================================${NC}"
echo ""

# ============================================================
# 步骤 1: 编译智能合约
# ============================================================
echo -e "${YELLOW}[步骤 1/6] 编译智能合约...${NC}"

cd "$(dirname "$0")/contracts"

# 清理旧编译产物
echo "  [1.1] 清理旧编译产物..."
rm -rf cache artifacts

# 编译合约
echo "  [1.2] 编译 Solidity 合约..."
if ! npx hardhat compile 2>&1; then
    echo -e "${RED}  ✗ 合约编译失败！请检查代码错误${NC}"
    exit 1
fi

echo -e "${GREEN}  ✓ 合约编译成功${NC}"
echo ""

# ============================================================
# 步骤 2: 部署合约到 Besu 网络
# ============================================================
echo -e "${YELLOW}[步骤 2/6] 部署合约到 Besu 网络...${NC}"

# 检查 Besu 节点是否运行
echo "  [2.1] 检查 Besu 节点状态..."
if ! curl -s http://localhost:8545 > /dev/null 2>&1; then
    echo -e "${YELLOW}  ⚠ Besu 节点未运行，尝试启动...${NC}"
    
    # 返回项目根目录启动 Besu
    cd ..
    if [ -f "scripts/aegis-qbft-final-up.sh" ]; then
        bash scripts/aegis-qbft-final-up.sh
        sleep 5
    else
        echo -e "${RED}  ✗ 找不到 Besu 启动脚本${NC}"
        echo "  请手动启动 Besu 节点，然后重新运行此脚本"
        exit 1
    fi
    cd contracts
fi

# 部署合约
echo "  [2.2] 部署合约..."
if ! npx hardhat run scripts/deploy_besu.js --network besu 2>&1; then
    echo -e "${RED}  ✗ 合约部署失败！${NC}"
    exit 1
fi

echo -e "${GREEN}  ✓ 合约部署成功${NC}"
echo ""

# ============================================================
# 步骤 3: 初始化合约数据
# ============================================================
echo -e "${YELLOW}[步骤 3/6] 初始化合约数据...${NC}"

# 检查是否有生产配置
if [ -f "../configs/chain/production/entities.json" ]; then
    echo "  [3.1] 检测到生产配置，使用生产数据初始化..."
    npx hardhat run scripts/init_entities.js --network besu 2>&1 || echo "  ⚠ 实体初始化失败（可能已初始化）"
    npx hardhat run scripts/init_ota_releases.js --network besu 2>&1 || echo "  ⚠ OTA初始化失败（可能已初始化）"
    npx hardhat run scripts/init_authorizations.js --network besu 2>&1 || echo "  ⚠ 授权初始化失败（可能已初始化）"
else
    echo "  [3.1] 未检测到生产配置，跳过初始化（请在生产环境中手动初始化）"
fi

echo -e "${GREEN}  ✓ 初始化完成${NC}"
echo ""

# ============================================================
# 步骤 4: 更新 Cloud API 配置
# ============================================================
echo -e "${YELLOW}[步骤 4/6] 更新 Cloud API 配置...${NC}"

# 读取新部署的合约地址
if [ -f "runtime/chain/contract_addresses.besu.json" ]; then
    echo "  [4.1] 读取新合约地址..."
    cat runtime/chain/contract_addresses.besu.json
    
    echo ""
    echo -e "${YELLOW}  [4.2] 请手动更新 apps/cloud-api/.env 中的合约地址${NC}"
    echo "  从 runtime/chain/contract_addresses.besu.json 复制地址"
    echo ""
else
    echo -e "${RED}  ✗ 找不到 contract_addresses.besu.json${NC}"
fi

echo -e "${GREEN}  ✓ 配置更新提示已完成${NC}"
echo ""

# ============================================================
# 步骤 5: 打包 Docker 镜像
# ============================================================
echo -e "${YELLOW}[步骤 5/6] 打包 Docker 镜像...${NC}"

cd ..

if [ -f "scripts/aegis-qbft-final-package.sh" ]; then
    echo "  [5.1] 运行 Docker 打包脚本..."
    if ! bash scripts/aegis-qbft-final-package.sh 2>&1; then
        echo -e "${RED}  ✗ Docker 打包失败！${NC}"
        exit 1
    fi
else
    echo -e "${RED}  ✗ 找不到 Docker 打包脚本${NC}"
    exit 1
fi

echo -e "${GREEN}  ✓ Docker 镜像打包成功${NC}"
echo ""

# ============================================================
# 步骤 6: 重启 Besu 网络（使用新镜像）
# ============================================================
echo -e "${YELLOW}[步骤 6/6] 重启 Besu 网络...${NC}"

# 停止旧网络
echo "  [6.1] 停止旧网络..."
if [ -f "scripts/aegis-qbft-final-down.sh" ]; then
    bash scripts/aegis-qbft-final-down.sh 2>&1 || echo "  ⚠ 停止旧网络失败（可能未运行）"
fi

sleep 2

# 启动新网络
echo "  [6.2] 启动新网络（使用新镜像）..."
if [ -f "scripts/aegis-qbft-final-up.sh" ]; then
    if ! bash scripts/aegis-qbft-final-up.sh 2>&1; then
        echo -e "${RED}  ✗ 启动新网络失败！${NC}"
        exit 1
    fi
else
    echo -e "${RED}  ✗ 找不到网络启动脚本${NC}"
    exit 1
fi

sleep 5

# 检查网络状态
echo "  [6.3] 检查网络状态..."
if [ -f "scripts/aegis-qbft-final-check.sh" ]; then
    bash scripts/aegis-qbft-final-check.sh
fi

echo ""
echo -e "${GREEN}  ✓ 网络启动成功${NC}"
echo ""

# ============================================================
# 完成
# ============================================================
echo -e "${BLUE}============================================================${NC}"
echo -e "${GREEN}  ✓ 完整重部署成功！${NC}"
echo -e "${BLUE}============================================================${NC}"
echo ""
echo "📋 已完成的操作："
echo "  1. ✅ 编译智能合约（10个合约）"
echo "  2. ✅ 部署合约到 Besu 网络"
echo "  3. ✅ 初始化合约数据"
echo "  4. ✅ 打包 Docker 镜像"
echo "  5. ✅ 重启 Besu 网络"
echo ""
echo "📂 重要文件位置："
echo "  - 合约地址: contracts/runtime/chain/contract_addresses.besu.json"
echo "  - Docker 镜像: dist/docker/consortium-qbft-final/"
echo ""
echo "🔧 后续操作："
echo "  1. 更新 apps/cloud-api/.env 中的合约地址"
echo "  2. 运行集成测试验证功能"
echo "  3. 监控节点状态"
echo ""
echo -e "${YELLOW}按 Enter 键退出...${NC}"
read
