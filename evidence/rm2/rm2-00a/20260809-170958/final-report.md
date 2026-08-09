# RM2-00A Security Prerequisites — Evidence & Verification

## 验证时间线
- 2026-08-09 17:13 代码修改完成（config.ValidateSecrets + main 接线 + 工具 fail-closed + e2e 脚本适配 + compose manifest）
- 2026-08-09 17:14 cloud-api 重建启动（随机密钥 env + manifest 挂载）
- 2026-08-09 17:15 fail-closed 单测 + manifest 负向测试
- 2026-08-09 17:16 live 安全探针
- 2026-08-09 17:24 回归 dk 14/0 + no_vehicle 19/0

## F-01 关闭证据（默认 JWT 密钥 CRITICAL）
1. 单元测试: config_rm2_test.go — TestValidateSecrets_RejectsKnownInsecureDefaults 3/3 PASS
   （JWT_SECRET=change-me-local-demo / OTA_KEY_WRAP_SECRET=aegisdrive-kek-32-bytes-dev-key!! /
     AEGIS_BOOTSTRAP_ADMIN_PASSWORD=AegisDrive@123456 全部拒绝）
2. live 启动验证: JWT_SECRET=change-me-local-demo go run ./cmd/cloud-api → exit 1
   "configuration: JWT_SECRET is set to a known insecure default (\"change-me-local-demo\"); refuse to start (RM2-00A)"
3. live 伪造 token: 旧默认密钥 HMAC 伪造 admin token → GET /auth/users → **HTTP 401**（修复前 200）
4. live 登录: 旧密码 AegisDrive@123456 → 401；新 env 密码 → OK

## F-02 关闭证据（manifest fail-closed MAJOR）
1. compose cloud-api 增加 DEPLOYMENT_MANIFEST_PATH=/app/deploy/contracts/deployment-manifest.json
   + AEGIS_REQUIRE_CHAIN_MANIFEST=true + AEGIS_REQUIRE_CONTRACT_ADDRESSES=true + 挂载 ../../deploy/contracts:ro
2. 启动日志: "chain identity verified against deployment manifest" chain_id=20261209 genesis_hash=0xd39b74dc... contracts=10
3. 负向测试: TestManifestChainIdentityFailClosed 3/3 PASS
   (wrong genesis_hash → BLOCKED / wrong chain_id → BLOCKED / no-code contract → BLOCKED)

## F-09 关闭证据（匿名车队读）
- AEGIS_DEV_ALLOW_ANON_FLEET_READ=0（platform.local.env）

## 供应链/凭据卫生
- configs/env/platform.local.env 已 git rm --cached + .gitignore（真实随机密钥不提交）
- platform.local.example.env 去掉默认密钥，改为 REPLACE_WITH_RANDOM + 说明
- evidence-submit-tool / ota-verify-tool 硬编码默认 admin 密码 → fail-closed（无 AEGIS_ADMIN_PASSWORD 拒绝）
- e2e_dk / no_vehicle / ota / p11 脚本硬编码密码 → _env_val 读取 platform.local.env

## 回归
- e2e_dk_chain_test.py: PASS=14 FAIL=0
- e2e_no_vehicle_test.py: PASS=19 FAIL=0

## 遗留（非本卡范围）
- INGRESS_HMAC_SECRET 已换随机值（env 文件内）；ANCHOR_SIGNER_PRIVATE_KEY 为 dev 链密钥（dev 环境可接受，
  生产部署需 KMS/密钥注入——RM2-00A 范围内文档化）
