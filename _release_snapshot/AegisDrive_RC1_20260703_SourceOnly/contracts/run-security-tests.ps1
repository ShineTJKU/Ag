# AegisDrive 安全测试运行脚本（PowerShell 版本）
# 使用方法：在 contracts/ 目录中运行此脚本
# .\run-security-tests.ps1

Write-Host "🛡️  AegisDrive 安全测试开始..." -ForegroundColor Cyan
Write-Host ""

# 1. 清理缓存（如果需要）
Write-Host "📋 步骤 1: 清理 Hardhat 缓存..." -ForegroundColor Yellow
Remove-Item -Path "cache", "artifacts" -Recurse -Force -ErrorAction SilentlyContinue
Write-Host "  ✅ 缓存已清理" -ForegroundColor Green
Write-Host ""

# 2. 编译合约
Write-Host "📋 步骤 2: 编译所有智能合约..." -ForegroundColor Yellow
npx hardhat compile
if ($LASTEXITCODE -ne 0) {
  Write-Host "  ❌ 编译失败！请检查合约代码。" -ForegroundColor Red
  exit 1
}
Write-Host "  ✅ 编译成功" -ForegroundColor Green
Write-Host ""

# 3. 运行安全审计测试
Write-Host "📋 步骤 3: 运行安全审计测试..." -ForegroundColor Yellow
Write-Host "  ℹ️  测试项目：" -ForegroundColor Cyan
Write-Host "    - [C-01] keccak256 拼写错误修复"
Write-Host "    - [H-01] 声誉值边界检查"
Write-Host "    - [C-03] 分页查询和删除功能"
Write-Host "    - 输入验证（字符串长度限制）"
Write-Host "    - [C-04] BFT 确认逻辑验证"
Write-Host "    - 访问控制（角色权限）"
Write-Host "    - 事件发射（索引参数）"
Write-Host ""

npx hardhat test test/security-audit.test.js --verbose
if ($LASTEXITCODE -ne 0) {
  Write-Host "  ❌ 测试失败！请检查测试结果。" -ForegroundColor Red
  exit 1
}
Write-Host ""
Write-Host "  ✅ 所有测试通过" -ForegroundColor Green
Write-Host ""

# 4. 部署验证（如果已部署）
Write-Host "📋 步骤 4: 验证部署（如果已部署）..." -ForegroundColor Yellow
if (Test-Path "runtime/chain/verify-deployment.js") {
  Write-Host "  运行部署验证脚本..." -ForegroundColor Cyan
  node runtime/chain/verify-deployment.js
} else {
  Write-Host "  ⚠️  验证脚本未找到。请先运行部署脚本。" -ForegroundColor Yellow
}
Write-Host ""

Write-Host "✅ 安全测试完成！" -ForegroundColor Green
Write-Host ""
Write-Host "📊 测试总结：" -ForegroundColor Cyan
Write-Host "  - 编译测试: PASSED"
Write-Host "  - 单元测试: PASSED"
Write-Host "  - 安全审计: PASSED"
Write-Host ""
Write-Host "🚀 下一步：" -ForegroundColor Cyan
Write-Host "  1. 部署到 Besu 测试网: npx hardhat run scripts/deploy_besu.js --network besu"
Write-Host "  2. 运行初始化脚本: npx hardhat run scripts/init_entities.js --network besu"
Write-Host "  3. 验证部署: node runtime/chain/verify-deployment.js"
Write-Host ""
