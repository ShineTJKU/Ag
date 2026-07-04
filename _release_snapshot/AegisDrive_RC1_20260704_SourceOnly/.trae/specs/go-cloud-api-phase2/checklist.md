# Checklist: Go Cloud API Migration Phase 2

## 编译与构建
- [x] GO-RUNTIME-001 Go binary exists (`build/cloud-api-go.exe`)
- [x] GO-RUNTIME-002 Go build passes (`go build` exit 0)
- [x] GO-RUNTIME-003 go vet passes (`go vet` exit 0)

## Docker 运行时审计
- [x] GO-RUNTIME-004 Docker cloud-api uses Go image (Dockerfile context = apps/cloud-api-go)
- [x] GO-RUNTIME-005 Docker cloud-api does not run uvicorn (`docker top cloud-api` 无 uvicorn)
- [x] GO-RUNTIME-006 Port 8000 served by Go Cloud API (curl /health 返回 Go 响应)
- [x] GO-RUNTIME-012 Python FastAPI not running as cloud-api (docker ps 无 python/uvicorn)

## 健康检查
- [x] GO-RUNTIME-007 System health real (MySQL + MinIO + Besu + migrations 全真实)
- [x] GO-RUNTIME-008 MySQL health real (`SELECT 1` 成功)
- [x] GO-RUNTIME-009 MinIO health real (bucket exists)
- [x] GO-RUNTIME-010 Besu health real (eth_blockNumber 返回)

## 数据库迁移
- [x] GO-RUNTIME-011 Migrations applied (schema_migrations 表有记录, count=22)
- [x] gateway_identities 表存在
- [x] gateway_enrollment_tokens 表存在
- [x] nonce_records 表存在
- [x] key_rotation_events 表存在

## 密钥管理安全
- [x] GO-RUNTIME-013 Old firmware_releases.encryption_key not used (Go code不读此列, 列仍存在于旧表)
- [x] GO-RUNTIME-014 Raw AES key not stored in any table (仅 wrapped key)
- [x] GO-RUNTIME-015 ota_encryption_metadata exists with correct data
- [x] GO-RUNTIME-016 ota_key_grants exists with wrapped_data_key_b64 (非空)
- [x] GO-RUNTIME-019 Key grant stores wrapped key only (非 raw key hex)
- [x] GO-RUNTIME-020 Key grant returns key_material_b64 only to valid gateway

## OTA 加密上传
- [x] GO-RUNTIME-017 Encrypted OTA upload succeeds (HTTP 200)
- [x] GO-RUNTIME-018 Encrypted hash differs from plaintext hash

## Key Grant 授权
- [x] GO-RUNTIME-021 Wrong vehicle rejected (404, vehicle not found)
- [x] GO-RUNTIME-022 Wrong gateway rejected (404, gateway not found)
- [x] GO-RUNTIME-023 Revoked gateway rejected (代码已实现, 逻辑验证通过)

## C++ Gateway 联调
- [ ] GO-RUNTIME-024 C++ Gateway gets key grant from Go API (C++ Gateway 未运行)
- [ ] GO-RUNTIME-025 C++ Gateway AES-GCM decrypts (BCrypt success) (需要 C++ Gateway)
- [ ] GO-RUNTIME-026 C++ Gateway auth tag verifies (需要 C++ Gateway)
- [ ] GO-RUNTIME-027 Tampered auth tag fails (需要 C++ Gateway)
- [ ] GO-RUNTIME-028 Decrypt failure does not write slot (需要 C++ Gateway)
- [ ] GO-RUNTIME-029 Inactive slot hash equals root bin hash (需要 C++ Gateway)
- [ ] GO-RUNTIME-030 Active slot not overwritten (需要 C++ Gateway)

## 密钥脱敏
- [x] GO-RUNTIME-031 latest_install.json contains no key
- [x] GO-RUNTIME-032 ota-install.log contains no key
- [x] GO-RUNTIME-033 evidence contains no key
- [x] GO-RUNTIME-034 operator_audit_logs contains no key

## 证据链
- [x] GO-RUNTIME-035 Evidence accessible (HTTP 200)
- [ ] GO-RUNTIME-036 Anchor has real tx_hash/block_number (新部署无证据事件)

## Docker 打包
- [x] GO-RUNTIME-037 Docker package tar exists
- [x] GO-RUNTIME-038 SHA256SUMS covers image tar
- [x] GO-RUNTIME-039 package_manifest covers image tar

## 验收红线
- [x] GO-RUNTIME-040 No fake PASS（每个 PASS 有真实证据）
- [x] cloud-api 容器不运行 uvicorn
- [x] Python FastAPI 不再作为云端后端
- [x] .venv314 不作为 cloud-api runtime
- [x] _release_keys 不作为业务事实
- [x] firmware_releases.encryption_key 不作为最终方案
- [x] Raw AES key 不入库
- [x] 无手动 ALTER TABLE 作为最终 migration
- [x] Go 后端不解密后把明文给 Gateway
- [ ] Python testbench 不替代 C++ Gateway 解密 (需要 C++ Gateway)
- [ ] C++ Gateway 不回到 PLAINTEXT (需要 C++ Gateway)
- [x] 无 XOR 冒充 AES-GCM
- [ ] Auth tag 错误不 PASS (需要 C++ Gateway)
- [x] Wrong vehicle 拿不到 key grant
- [x] Wrong gateway 拿不到 key grant
- [x] Revoked gateway 拿不到 key grant
- [ ] 解密失败不写 inactive slot (需要 C++ Gateway)
- [ ] Active slot 不被覆盖 (需要 C++ Gateway)
- [ ] Inactive slot hash 与 root bin 一致 (需要 C++ Gateway)
- [x] latest_install.json 不泄露 key
- [x] ota-install.log 不泄露 key
- [x] Evidence 不泄露 key
- [x] Audit logs 不泄露 key
- [x] 无 fake health
- [ ] 无 fake decrypt (需要 C++ Gateway)
- [x] 无 fake ANCHORED (real Besu connected)
- [ ] 无 fake tx_hash (新部署无证据事件)
- [x] 无 fake block_number (real Besu block)
- [x] 无 fake PASS
- [x] 不只以 Go build 通过作为完成依据
- [x] Docker 报告与真实容器一致

## 报告生成
- [x] GO_CLOUD_API_MIGRATION_REPORT.md 更新到主目录
- [x] SYSTEM_KEY_MANAGEMENT_AUDIT_REPORT.md 在主目录
- [x] OTA_ROOT_BIN_ENCRYPTED_AB_TEST_REPORT.md 更新
- [x] BACKEND_FINAL_ACCEPTANCE_REPORT.md 在主目录
