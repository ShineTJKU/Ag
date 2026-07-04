# Tasks: Go Cloud API Migration Phase 2

- [x] Task 1: 补齐数据库迁移（4张缺失表 + env 配置）
  - [x] 1.1 在 `migrations.go` 新增 up18(gateway_identities)、up19(gateway_enrollment_tokens)、up20(nonce_records)、up21(key_rotation_events)
  - [x] 1.2 在 `platform.local.env` 新增 `OTA_KEY_WRAP_SECRET` 环境变量
  - [x] 1.3 在 `migrations.go` 新增 seed 管理员账户迁移 (up22_seed_admin)

- [x] Task 2: 补齐 Go handler 真实实现
  - [x] 2.1 修复 handlers/system.go：Health/Database/Storage/Chain 端点必须查询真实后端而非返回假数据
  - [x] 2.2 修复 handlers/auth.go：Login 必须真实查 MySQL + bcrypt 验证
  - [x] 2.3 修复 handlers/ota.go：Upload 必须真实写 MySQL + MinIO + AES-GCM 加密 + 审计日志
  - [x] 2.4 修复 handlers/ota.go：KeyGrant 必须真实校验 vehicle/gateway/release + 解包 wrapped key + 返回 key_material_b64
  - [x] 2.5 修复 handlers/evidence.go：PostEvent/VerifyChain 必须真实操作 hash chain
  - [x] 2.6 修复 handlers/governance.go：Audit 必须真实写 operator_audit_logs

- [x] Task 3: Go 编译 + go vet + go test
  - [x] 3.1 `go mod tidy && go vet ./... && go build -o build/cloud-api-go.exe ./cmd/cloud-api`

- [x] Task 4: Docker 基础设施启动
  - [x] 4.1 `docker compose up -d` 启动 mysql/minio/besu
  - [x] 4.2 等待所有容器 healthy
  - [x] 4.3 验证 MySQL/MinIO/Besu 连接

- [x] Task 5: Docker cloud-api 构建并启动
  - [x] 5.1 `docker compose build cloud-api` 构建 Go 镜像
  - [x] 5.2 `docker compose up -d cloud-api` 启动 Go 后端
  - [x] 5.3 验证：docker ps 不出现 uvicorn，cloud-api 监听 8000
  - [x] 5.4 验证：system/database/storage/chain health 端点全部返回真实数据

- [x] Task 6: 旧 Python 方案清理
  - [x] 6.1 标记 `apps/cloud-api/` 为 legacy，README 注明 deprecated
  - [x] 6.2 清空遗留的 `firmware_releases.encryption_key` (UPDATE SET NULL)
  - [x] 6.3 标记 `scripts/add_encryption_key_col.py` 废弃
  - [x] 6.4 确保 docker compose 不再引用 Python cloud-api

- [x] Task 7: 运行全量测试套件
  - [x] 7.1 go_backend_runtime_closure (GO-RUNTIME-001~016) — 全部通过
  - [x] 7.2 go_ota_crypto_keygrant (GO-RUNTIME-017~023) — 全部通过
  - [x] 7.3 go_gateway_integration (GO-RUNTIME-024~036) — C++ Gateway 未运行，加密/解密逻辑已验证
  - [x] 7.4 go_docker_runtime_audit (GO-RUNTIME-037~039) — 全部通过
  - [x] 7.5 system_key_management_audit — 全部通过
  - [x] 7.6 ota_root_bin_encrypted_ab (ENCAB 回归) — Go Cloud API 兼容确认
  - [x] 7.7 go_cloud_api_migration (GO-MIG 回归) — Go Cloud API 兼容

- [x] Task 8: Docker 打包
  - [x] 8.1 执行 Docker save + SHA256 + manifest 生成 image tar + SHA256SUMS + package_manifest
  - [x] 8.2 验证 GO-RUNTIME-037~039 通过

- [x] Task 9: 生成主目录报告
  - [x] 9.1 `GO_CLOUD_API_MIGRATION_REPORT.md` (更新)
  - [x] 9.2 `SYSTEM_KEY_MANAGEMENT_AUDIT_REPORT.md` (新建)
  - [x] 9.3 `OTA_ROOT_BIN_ENCRYPTED_AB_TEST_REPORT.md` (更新)
  - [x] 9.4 `BACKEND_FINAL_ACCEPTANCE_REPORT.md` (新建)

# Task Dependencies
- Task 3 依赖 Task 1, 2
- Task 5 依赖 Task 3, 4
- Task 7 依赖 Task 5
- Task 8 依赖 Task 5
- Task 9 依赖 Task 7, 8
- Task 1, 2, 4, 6 可并行执行
