# Tasks: Go Cloud API Phase 3 — Final Backend-Gateway Closure

- [X] Task 1: 当前状态审计 + 清理
  - [X] 1.1 生成 `reports/go_cloud_api_migration_state/latest.md` 状态报告
  - [X] 1.2 清理 `firmware_releases.encryption_key` 列历史值 (SET NULL)
  - [X] 1.3 确认 Docker cloud-api 无 Python/uvicorn

- [X] Task 2: Go Cloud API 编译验证 + Docker 部署
  - [X] 2.1 `go mod tidy && go vet ./... && go test ./... && go build`
  - [X] 2.2 `docker compose up -d --build` 重建所有容器
  - [X] 2.3 验证 health 全绿 (MySQL/MinIO/Besu/migrations)
  - [X] 2.4 验证 login 可用

- [X] Task 3: OTA AES-GCM 上传 (统一 release_id=FINAL-GO-ENCAB-001)
  - [X] 3.1 上传 1.bin 到 Go Cloud API (encryption_mode=AES-256-GCM)
  - [X] 3.2 记录 plaintext hash、encrypted hash、key_grant_id、MinIO object keys
  - [X] 3.3 publish release
  - [X] 3.4 key grant 成功获取 key_material_b64

- [X] Task 4: Key Grant 正反向验证
  - [X] 4.1 valid gateway 获取 key grant → 200
  - [X] 4.2 wrong vehicle 被拒绝
  - [X] 4.3 wrong gateway 被拒绝
  - [X] 4.4 revoked gateway 被拒绝（真实 DB 更新 gateway.status='REVOKED' → 403 → 恢复 ACTIVE）

- [X] Task 5: C++ Gateway 编译启动
  - [X] 5.1 `cmake --build apps/gateway-cpp/build --config Release` 编译
  - [X] 5.2 启动 C++ Gateway (127.0.0.1:8200)
  - [X] 5.3 curl Gateway health → 200

- [X] Task 6: C++ Gateway AES-GCM 解密联调
  - [X] 6.1 Gateway 从 Go API 获取 manifest
  - [X] 6.2 Gateway 从 Go API 下载 chunks
  - [X] 6.3 Gateway 从 Go API 获取 key grant
  - [X] 6.4 Gateway AES-GCM 解密 → auth tag 验证通过
  - [X] 6.5 plaintext SHA-256 等于 1.bin SHA-256
  - [X] 6.6 写 inactive slot_B.bin
  - [X] 6.7 active slot_A.bin 未覆盖
  - [X] 6.8 slot_state.json 正确更新

- [X] Task 7: Auth Tag Tamper 负向测试
  - [X] 7.1 篡改 manifest 中的 auth_tag
  - [X] 7.2 Gateway 执行安装 → auth tag verification FAILED
  - [X] 7.3 inactive slot 不被写入
  - [X] 7.4 latest_install.json 记录失败
  - [X] 7.5 ota-install.log 记录失败
  - [X] 7.6 evidence/audit 记录失败原因

- [X] Task 8: Evidence / Hash Chain / Anchor 收口
  - [X] 8.1 执行成功 OTA install 触发 Gateway 上报 evidence
  - [X] 8.2 Go API 写 evidence_events (event_hash, prev_event_hash)
  - [X] 8.3 Go API 执行 anchor → Besu 交易
  - [X] 8.4 chain_anchors 有 tx_hash 和 block_number
  - [X] 8.5 verify-chain 返回 valid=true

- [X] Task 9: Audit Logs 收口
  - [X] 9.1 验证 operator_audit_logs 包含 auth.login, ota.upload.encrypted, ota.publish, ota.key_grant.issued
  - [X] 9.2 验证 operator_audit_logs 包含 ota.install.evidence.posted, evidence.event.created, evidence.anchor
  - [X] 9.3 operator_audit_logs count > 0

- [X] Task 10: Secret Scan
  - [X] 10.1 扫描 runtime/gateway/ota 目录（latest_install.json, ota-install.log）
  - [X] 10.2 扫描 reports 目录
  - [X] 10.3 扫描 build/package_manifest.json
  - [X] 10.4 扫描 docker logs cloud-api
  - [X] 10.5 扫描 operator_audit_logs 和 evidence_events
  - [X] 10.6 确认无 key_material_b64, raw_key, key_hex, private_key, JWT, password 明文

- [X] Task 11: Docker 打包
  - [X] 11.1 `docker save docker-cloud-api:latest -o build/aegis-cloud-api-go-image.tar`
  - [X] 11.2 生成 SHA256SUMS
  - [X] 11.3 生成/更新 package_manifest.json

- [X] Task 12: 统一生成全部报告
  - [X] 12.1 GO_CLOUD_API_MIGRATION_REPORT.md
  - [X] 12.2 BACKEND_FINAL_ACCEPTANCE_REPORT.md
  - [X] 12.3 OTA_ROOT_BIN_AB_TEST_REPORT.md
  - [X] 12.4 OTA_ROOT_BIN_ENCRYPTED_AB_TEST_REPORT.md
  - [X] 12.5 SYSTEM_KEY_MANAGEMENT_AUDIT_REPORT.md
  - [X] 12.6 FINAL_BACKEND_GATEWAY_INTEGRATION_CLOSURE_REPORT.md (新建，最终结论)

- [X] Task 13: 最终验收检查 (43 项 GO-FINAL)
  - [X] 13.1 GO-FINAL-001~043 全部核实
  - [X] 13.2 确认 0 FAIL, 0 SKIP, 0 PARTIAL
  - [X] 13.3 所有报告结论一致

# Task Dependencies
- Task 1 → Task 2 → Task 3 → Task 4
- Task 3 → Task 5 → Task 6 → Task 7
- Task 6 → Task 8
- Task 3, 6, 8 → Task 9
- Task 6, 7, 8 → Task 10
- Task 2 → Task 11
- All tasks → Task 12 → Task 13
- Task 2, 4, 5 可部分并行
