# Tasks

## 第一阶段：AUD-01 脚本越权收口（优先级最高）

- [x] Task 1: 迁移 _p0_promote_binding.py 到 test_only/deprecated 并加守护
  - [x] SubTask 1.1: 创建 scripts/test_only/ 或 scripts/deprecated/manual_recovery/ 目录
  - [x] SubTask 1.2: 移动 scripts/_p0_promote_binding.py 到目标目录
  - [x] SubTask 1.3: 文件头标注 TEST_ONLY / DANGEROUS / NOT_FOR_PRODUCTION / DO NOT USE IN FINAL DELIVERY
  - [x] SubTask 1.4: 添加 DANGEROUS_ALLOW_DIRECT_SQL=1 环境变量门控，默认拒绝执行
  - [x] SubTask 1.5: grep 全仓库确认 production/verification 路径不调用 _p0_promote_binding.py
- [x] Task 2: 添加 CI 扫描规则禁止直接 SQL 状态提升
  - [x] SubTask 2.1: 创建 scripts/verify_no_direct_sql.ps1 扫描脚本
  - [x] SubTask 2.2: 扫描规则覆盖 UPDATE vehicle_gateway_bindings/gateway_identities/gateways SET status='ACTIVE'
  - [x] SubTask 2.3: 仅 test_only/deprecated 路径允许，其他路径失败
- [x] Task 3: 输出 scripts 分类清单
  - [x] SubTask 3.1: 列出 production / verification / test_only / deprecated 四类脚本
  - [x] SubTask 3.2: 在 scripts/README.md 或分类清单文档中记录

## 第二阶段：AUD-02 / AUD-03 / AUD-04 OTA legacy 数据模型退出

- [x] Task 4: CreateAccessGrant 主路径迁移到 ota_access_grants
  - [x] SubTask 4.1: 审计 handlers/ota*.go 当前 CreateAccessGrant 实现
  - [x] SubTask 4.2: 主路径 INSERT ota_access_grants，返回新表 grant_id
  - [x] SubTask 4.3: legacy ota_key_grants 仅 LEGACY_COMPAT dual-write
  - [x] SubTask 4.4: legacy dual-write 失败写 audit/warning，不静默
- [x] Task 5: StartCampaign access grant 创建以 ota_access_grants 为主
  - [x] SubTask 5.1: 审计 StartCampaign 当前 grant 创建逻辑
  - [x] SubTask 5.2: 迁移主路径到 ota_access_grants，幂等创建
- [x] Task 6: GetKeyGrant 优先查 ota_access_grants
  - [x] SubTask 6.1: 审计 keygrantsvc 当前 GetKeyGrant 实现
  - [x] SubTask 6.2: 主路径查 ota_access_grants
  - [x] SubTask 6.3: legacy fallback 标 LEGACY_COMPAT + warning + 日志
- [x] Task 7: CEK wrap material 迁移评估
  - [x] SubTask 7.1: 审计 CEK 当前来源（是否仍从 ota_key_grants release_default 取）
  - [x] SubTask 7.2: 标 PARTIAL（写路径 dual-write ota_key_wraps，但 existing releases 仍只有 legacy CEK）
- [x] Task 8: OTA legacy 退出测试
  - [x] SubTask 8.1: Test CreateAccessGrant writes ota_access_grants
  - [x] SubTask 8.2: Test dual-write legacy only as compatibility
  - [x] SubTask 8.3: Test StartCampaign creates grants idempotently
  - [x] SubTask 8.4: Test revoked grant rejected
  - [x] SubTask 8.5: Test expired grant rejected
  - [x] SubTask 8.6: Test vehicle mismatch rejected
  - [x] SubTask 8.7: Test gateway mismatch rejected
  - [x] SubTask 8.8: Test new table missing 时才 fallback legacy
  - [x] SubTask 8.9: Test legacy fallback 有 warning/audit

## 第三阶段：AUD-05 / AUD-06 / AUD-07 Digital Key legacy 退出

- [x] Task 9: digitalkey-worker 主路径迁移到 digital_key_authorizations
  - [x] SubTask 9.1: 审计 digitalkey/worker.go 当前 scanExpiredKeys/processRevocation 实现
  - [x] SubTask 9.2: scanExpiredKeys 迁移到 digital_key_authorizations
  - [x] SubTask 9.3: processRevocation 迁移到 UPDATE digital_key_authorizations
  - [x] SubTask 9.4: ota_key_grants 逻辑仅保留 migration/backfill/test_only 标注
- [x] Task 10: Gateway profile DIGITAL_KEY grant 数据源迁移
  - [x] SubTask 10.1: 审计 Gateway profile 当前 active_grants 来源
  - [x] SubTask 10.2: DIGITAL_KEY grant 来自 digital_key_authorizations
  - [x] SubTask 10.3: revoked/expired authorization 不出现在 active_grants
- [x] Task 11: processReputationPenalty 并发一致性复核
  - [x] SubTask 11.1: 审计 score -> level/status 更新并发安全性
  - [x] SubTask 11.2: 标 PARTIAL（无 SELECT FOR UPDATE，并发写者可导致 level/status 短暂不一致）
- [x] Task 12: Digital Key legacy 退出测试
  - [x] SubTask 12.1: Test expired digital_key_authorizations -> EXPIRED
  - [x] SubTask 12.2: Test revoked authorization not present in Gateway profile
  - [x] SubTask 12.3: Test ota_key_grants 不再驱动 digital key worker 主路径
  - [x] SubTask 12.4: Test forged client authorization rejected
  - [x] SubTask 12.5: Test concurrent reputation penalty 标 PARTIAL

## 第四阶段：AUD-08 / AUD-12 / AUD-13 真实并发与失败恢复验证

- [x] Task 13: V2X 真实并发验证（AUD-08）
  - [x] SubTask 13.1: V2X 多 worker 并发处理同一 entity_id 测试计划/脚本
  - [x] SubTask 13.2: 验证 score 不丢失更新、event_count 正确、Evidence 不重复、重试不重复扣分
  - [x] SubTask 13.3: 标 PARTIAL（源码级守护测试通过，无真实 MySQL 多实例环境）
- [x] Task 14: Telemetry 真实验证（AUD-12）
  - [x] SubTask 14.1: revoked binding rejected 测试
  - [x] SubTask 14.2: heartbeat dedup 生效测试
  - [x] SubTask 14.3: retention cleanup 生效 + evidence-linked row 不删除测试
  - [x] SubTask 14.4: 标 PARTIAL（无真实 Redis/MySQL 环境）
- [x] Task 15: Anchor receipt 验证（AUD-13）
  - [x] SubTask 15.1: 多 anchor-worker 不重复 claim batch 验证
  - [x] SubTask 15.2: PENDING_RECEIPT 不直接变 ANCHORED 验证
  - [x] SubTask 15.3: 只有真实 receipt + block_number 才 ANCHORED 验证
  - [x] SubTask 15.4: 标 PARTIAL（无真实 Besu receipt latency 数据）

## 第五阶段：AUD-09 / AUD-10 / AUD-11 Command 诚实 PLANNED

- [x] Task 16: Command PLANNED 标注复核
  - [x] SubTask 16.1: 确认 worker.go 继续写明 PLANNED
  - [x] SubTask 16.2: 确认 commandsPoll 返回 PLANNED，不伪装 NO_COMMAND
  - [x] SubTask 16.3: 确认 processAck 无生产调用写入最终报告
  - [x] SubTask 16.4: 守护测试继续保护 PLANNED 标注

## 第六阶段：AUD-14 容器交付收口

- [x] Task 17: Docker final compose 收口
  - [x] SubTask 17.1: final compose 保持唯一正式交付入口
  - [x] SubTask 17.2: demo/testbench profile 与 final profile 明确分离
  - [x] SubTask 17.3: vehicle-simulator/signal-hub 等演示服务不混入正式高并发描述
  - [x] SubTask 17.4: 镜像 tag 标 PARTIAL（自建镜像 :latest 无法完全替换，第三方镜像已固定版本）
- [x] Task 18: Docker 脚本安全收口
  - [x] SubTask 18.1: up/down/check 脚本默认不删 volumes
  - [x] SubTask 18.2: reset 脚本显式确认
  - [x] SubTask 18.3: clean 脚本默认 dry-run
- [x] Task 19: doctor 脚本
  - [x] SubTask 19.1: 创建/完善 doctor 脚本检查 Gateway runtime volume
  - [x] SubTask 19.2: 检查 Besu nodekey
  - [x] SubTask 19.3: 检查 Cloud profile fingerprint
  - [x] SubTask 19.4: 检查 Redis/MySQL/Besu connectivity
  - [x] SubTask 19.5: 检查 worker health
- [x] Task 20: 输出 services 清单
  - [x] SubTask 20.1: final services 清单
  - [x] SubTask 20.2: demo/testbench services 清单

## 第七阶段：AUD-15 / AUD-16 文档一致性修复

- [x] Task 21: 更新 high_concurrency_vehicle_cloud_design.md
  - [x] SubTask 21.1: 高并发代码改造标 PASS
  - [x] SubTask 21.2: 真实容量压测标 READY_FOR_LOADTEST（未跑 100/500/1000 gateways）
  - [x] SubTask 21.3: V2X 标 PARTIAL（代码级事务已补，真实 DB 并发未跑）
  - [x] SubTask 21.4: Telemetry 标 PARTIAL（真实 Redis/MySQL 未跑）
  - [x] SubTask 21.5: Digital Key 标 PARTIAL（legacy 退出未完全完成）
  - [x] SubTask 21.6: Command 标 PLANNED
- [x] Task 22: 更新 authorization_lifecycle_audit.md
  - [x] SubTask 22.1: 标为 historical，不得继续作为当前结论
  - [x] SubTask 22.2: 不得继续写已修复问题为当前 OPEN
- [x] Task 23: 更新 high_concurrency_refactor_validation.md
  - [x] SubTask 23.1: 反映 P4-1/P4-2/P4-3/P4-4 真实状态
- [x] Task 24: 新增/更新 final engineering closure report
  - [x] SubTask 24.1: 汇总 AUD-01 ~ AUD-16 最终状态
  - [x] SubTask 24.2: 文档不能和代码事实打架

## 第八阶段：总表输出与验收

- [x] Task 25: 输出 AUD-01 ~ AUD-16 总表
  - [x] SubTask 25.1: 表格包含 AUD / 原状态 / 修改动作 / 测试 / 最终状态 / 备注
  - [x] SubTask 25.2: 覆盖全部 16 项
- [x] Task 26: 全量测试验收
  - [x] SubTask 26.1: go test ./... (cloud-api-go / cloud-workers-go / vehicle-ingress-go)
  - [x] SubTask 26.2: go vet ./...
  - [x] SubTask 26.3: go build -buildvcs=false ./...
  - [x] SubTask 26.4: docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet
  - [x] SubTask 26.5: 涉及 C++ Gateway 时 cmake build + gateway tests（本轮未改 C++，跳过）

# Task Dependencies

- Task 2 依赖 Task 1（先迁移脚本才能写扫描规则）
- Task 8 依赖 Task 4/5/6（先改代码才能写测试）
- Task 12 依赖 Task 9/10/11
- Task 25 依赖 Task 1-24 全部完成
- Task 26 依赖 Task 25
- Task 1（AUD-01 脚本越权）优先级最高，必须先完成
- 第二/三阶段（OTA/Digital Key legacy 退出）可部分并行
- 第四阶段（真实并发验证）依赖第二/三阶段完成
- 第七阶段（文档修复）依赖前六阶段完成
