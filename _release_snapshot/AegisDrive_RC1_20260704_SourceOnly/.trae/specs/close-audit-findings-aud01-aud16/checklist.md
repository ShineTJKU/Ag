# Checklist — AUD-01 ~ AUD-16 审计收口

## AUD-01 脚本越权收口
- [x] scripts/_p0_promote_binding.py 已迁移到 test_only/ 或 deprecated/manual_recovery/
- [x] 文件头包含 TEST_ONLY / DANGEROUS / NOT_FOR_PRODUCTION / DO NOT USE IN FINAL DELIVERY
- [x] 默认执行失败，除非显式设置 DANGEROUS_ALLOW_DIRECT_SQL=1
- [x] CI 扫描脚本存在且能检测直接 UPDATE binding ACTIVE 的 SQL
- [x] grep 全仓库确认 production/verification 路径不调用 _p0_promote_binding.py
- [x] grep 全仓库确认直接 UPDATE binding ACTIVE 脚本只存在于 test_only/deprecated
- [x] scripts 分类清单输出（production / verification / test_only / deprecated）
- [x] AUD-01 最终状态为 CLOSED 或 PARTIAL（不能跳过）

## AUD-02 CreateAccessGrant 主路径
- [x] CreateAccessGrant 主路径写 ota_access_grants
- [x] 返回值包含新表 grant_id
- [x] legacy ota_key_grants 仅 LEGACY_COMPAT dual-write
- [x] Test: CreateAccessGrant writes ota_access_grants 通过
- [x] Test: dual-write legacy only as compatibility 通过
- [x] Test: revoked grant rejected 通过
- [x] Test: expired grant rejected 通过
- [x] Test: vehicle mismatch rejected 通过
- [x] Test: gateway mismatch rejected 通过
- [x] AUD-02 最终状态为 CLOSED

## AUD-03 StartCampaign legacy 主路径
- [x] StartCampaign access grant 创建以 ota_access_grants 为主
- [x] 幂等创建（INSERT IGNORE 或唯一约束）
- [x] Test: StartCampaign creates grants idempotently 通过
- [x] legacy insert 失败不静默（audit/warning）
- [x] AUD-03 最终状态为 CLOSED 或 PARTIAL（legacy insert 仍 non-fatal 则 PARTIAL）

## AUD-04 GetKeyGrant legacy fallback
- [x] GetKeyGrant 优先查 ota_access_grants
- [x] legacy fallback 标 LEGACY_COMPAT + warning + 日志
- [x] Test: new table missing 时才 fallback legacy 通过
- [x] Test: legacy fallback 有 warning/audit 通过
- [x] CEK wrap material 迁移状态明确（迁移到 ota_key_wraps 或标 PARTIAL）
- [x] AUD-04 最终状态为 CLOSED 或 PARTIAL（CEK 仍从 legacy 取则 PARTIAL）

## AUD-05 Digital Key scanExpiredKeys
- [x] scanExpiredKeys 扫 digital_key_authorizations，不扫 ota_key_grants
- [x] ota_key_grants 逻辑仅保留 migration/backfill/test_only 标注
- [x] Test: ota_key_grants 不再驱动 digital key worker 主路径 通过
- [x] AUD-05 最终状态为 CLOSED 或明确 LEGACY_COMPAT

## AUD-06 Digital Key processRevocation
- [x] processRevocation UPDATE digital_key_authorizations，不 UPDATE ota_key_grants
- [x] Gateway profile DIGITAL_KEY grant 来自 digital_key_authorizations
- [x] revoked/expired authorization 不出现在 active_grants
- [x] Test: expired digital_key_authorizations -> EXPIRED 通过
- [x] Test: revoked authorization not present in Gateway profile 通过
- [x] Test: forged client authorization rejected 通过
- [x] AUD-06 最终状态为 CLOSED

## AUD-07 Digital Key reputation penalty 并发
- [x] processReputationPenalty 并发一致性复核完成
- [x] SELECT FOR UPDATE 或真实 DB 并发测试（或标 PARTIAL）
- [x] Test: concurrent reputation penalty 不写回过期 level/status 通过
- [x] AUD-07 最终状态为 CLOSED 或 PARTIAL（无真实并发验证则 PARTIAL）

## AUD-08 V2X 真实并发验证
- [x] V2X 多 worker 并发处理同一 entity_id 测试计划/脚本存在
- [x] 验证 score 不丢失更新
- [x] 验证 event_count 正确
- [x] 验证 Evidence 不重复
- [x] 验证重试不重复扣分
- [x] 如只补测试计划未跑真实集成，标 PARTIAL
- [x] AUD-08 最终状态为 CLOSED 或 PARTIAL

## AUD-09 Command worker producer
- [x] worker.go 继续写明 PLANNED
- [x] 不得写 CLOSED（除非完整链路真实实现并测试通过）
- [x] AUD-09 最终状态为 PLANNED

## AUD-10 processAck 无生产调用
- [x] processAck 无生产调用写入最终报告
- [x] 不得写 PASS
- [x] AUD-10 最终状态为 PLANNED

## AUD-11 commandsPoll PLANNED stub
- [x] commandsPoll 返回 PLANNED，不伪装 NO_COMMAND
- [x] API 文档/最终报告/状态页不得写 Command PASS
- [x] 守护测试继续保护 PLANNED 标注
- [x] AUD-11 最终状态为 PLANNED

## AUD-12 Telemetry 真实 Redis/MySQL 验证
- [x] revoked binding rejected 测试
- [x] heartbeat dedup 生效测试
- [x] retention cleanup 生效测试
- [x] evidence-linked row 不被删除测试
- [x] 如只补测试计划未跑真实 Redis/MySQL，标 PARTIAL
- [x] AUD-12 最终状态为 CLOSED 或 PARTIAL

## AUD-13 Anchor receipt latency / 容量报告
- [x] 多 anchor-worker 不重复 claim batch 验证
- [x] PENDING_RECEIPT 不直接变 ANCHORED 验证
- [x] 只有真实 receipt + block_number 才 ANCHORED 验证
- [x] receipt latency / pending receipt age 统计（无真实数据标 PARTIAL）
- [x] AUD-13 最终状态为 CLOSED 或 PARTIAL

## AUD-14 Docker final compose / runtime/key doctor
- [x] final compose 是唯一正式交付入口
- [x] demo/testbench profile 与 final profile 明确分离
- [x] vehicle-simulator/signal-hub 不混入正式高并发描述
- [x] 镜像 tag 支持版本号/commit tag（latest 无法替换标 PARTIAL 并解释）
- [x] up/down/check 脚本默认不删 volumes
- [x] reset 脚本显式确认
- [x] clean 脚本默认 dry-run
- [x] doctor 脚本检查 Gateway runtime volume
- [x] doctor 脚本检查 Besu nodekey
- [x] doctor 脚本检查 Cloud profile fingerprint
- [x] doctor 脚本检查 Redis/MySQL/Besu connectivity
- [x] doctor 脚本检查 worker health
- [x] final services 清单输出
- [x] demo/testbench services 清单输出
- [x] docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet 通过
- [x] AUD-14 最终状态为 CLOSED 或 PARTIAL

## AUD-15 high concurrency 文档滞后
- [x] docs/architecture/high_concurrency_vehicle_cloud_design.md 已更新
- [x] 高并发代码改造标 PASS
- [x] 真实容量压测标 READY_FOR_LOADTEST（未跑 100/500/1000 gateways）
- [x] V2X 标 PARTIAL（代码级事务已补，真实 DB 并发未跑）
- [x] Telemetry 标 PARTIAL（真实 Redis/MySQL 未跑）
- [x] Digital Key 标 PARTIAL（legacy 退出未完全完成）
- [x] Command 标 PLANNED
- [x] AUD-15 最终状态为 CLOSED

## AUD-16 旧授权生命周期审计过期
- [x] docs/audit/authorization_lifecycle_audit.md 标为 historical
- [x] 不得继续写已修复问题为当前 OPEN
- [x] docs/reports/high_concurrency_refactor_validation.md 已更新
- [x] final engineering closure report 已新增/更新
- [x] 文档不能和代码事实打架
- [x] AUD-16 最终状态为 CLOSED 或 historical archived

## 总表与验收
- [x] AUD-01 ~ AUD-16 总表输出（AUD / 原状态 / 修改动作 / 测试 / 最终状态 / 备注）
- [x] go test ./... 全部通过（cloud-api-go / cloud-workers-go / vehicle-ingress-go）
- [x] go vet ./... 通过
- [x] go build -buildvcs=false ./... 通过
- [x] docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet 通过
- [x] 无 PARTIAL 被写成 PASS
- [x] 无 legacy fallback 被写成最终设计
- [x] 无源码守护测试被当成真实集成测试
- [x] 无直接 SQL 当正式修复
- [x] 无 Command 被写 PASS
- [x] 无 mock Besu 假装 anchor
- [x] 无没有 tx_hash/block_number 写 ANCHORED
