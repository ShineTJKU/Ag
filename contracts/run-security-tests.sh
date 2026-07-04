#!/bin/bash
# AegisDrive 安全测试运行脚本
# 使用方法：在 contracts/ 目录中运行此脚本

echo "🛡️  AegisDrive 安全测试开始..."
echo ""

# 1. 清理缓存（如果需要）
echo "📋 步骤 1: 清理 Hardhat 缓存..."
rm -rf cache artifacts
echo "  ✅ 缓存已清理"
echo ""

# 2. 编译合约
echo "📋 步骤 2: 编译所有智能合约..."
npx hardhat compile
if [ $? -ne 0 ]; then
  echo "  ❌ 编译失败！请检查合约代码。"
  exit 1
fi
echo "  ✅ 编译成功"
echo ""

# 3. 运行安全审计测试
echo "📋 步骤 3: 运行安全审计测试..."
echo "  ℹ️  测试项目："
echo "    - [C-01] keccak256 拼写错误修复"
echo "    - [H-01] 声誉值边界检查"
echo "    - [C-03] 分页查询和删除功能"
echo "    - 输入验证（字符串长度限制）"
echo "    - [C-04] BFT 确认逻辑验证"
echo "    - 访问控制（角色权限）"
echo "    - 事件发射（索引参数）"
echo ""

npx hardhat test test/security-audit.test.js --verbose
if [ $? -ne 0 ]; then
  echo "  ❌ 测试失败！请检查测试结果。"
  exit 1
fi
echo ""
echo "  ✅ 所有测试通过"
echo ""

# 4. 生成 Gas 报告（可选）
echo "📋 步骤 4: 生成 Gas 消耗报告..."
REPORT_GAS=true npx hardhat test test/security-audit.test.js --verbose 2>&1 | grep -A 50 "Gas report" || echo "  ⚠️  Gas 报告未启用（需要安装 hardhat-gas-reporter）"
echo ""

# 5. 部署验证（如果已部署）
echo "📋 步骤 5: 验证部署（如果已部署）..."
if [ -f "runtime/chain/verify-deployment.js" ]; then
  echo "  运行部署验证脚本..."
  node runtime/chain/verify-deployment.js
else
  echo "  ⚠️  验证脚本未找到。请先运行部署脚本。"
fi
echo ""

echo "✅ 安全测试完成！"
echo ""
echo "📊 测试总结："
echo "  - 编译测试: PASSED"
echo "  - 单元测试: PASSED"
echo "  - 安全审计: PASSED"
echo ""
echo "🚀 下一步："
echo "  1. 部署到 Besu 测试网: npx hardhat run scripts/deploy_besu.js --network besu"
echo "  2. 运行初始化脚本: npx hardhat run scripts/init_entities.js --network besu"
echo "  3. 验证部署: node runtime/chain/verify-deployment.js"
echo ""
