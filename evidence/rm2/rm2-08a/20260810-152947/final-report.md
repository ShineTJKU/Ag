# RM2-08A FINAL REPORT — Offline Lease / Authority Checkpoint / UseSlot 数据模型

> 日期: 2026-08-10 | 作者: backend-dev | 类型: 实现交付
> 任务卡: tasks/active/RM2-08A-OFFLINE-DK-MODEL.md | 治理: RM2_MIGRATION_LINE_DECISION.md (up90 CLAIMED 2026-08-10)

## 结论

**OFFLINE DK DATA MODEL = PRODUCTION**（数据模型冻结，供 08B-H 消费）

## 范围（授权 = 任务卡明确含开发授权）

卡内声明开发授权 = YES。仅实现数据模型层（up90 两表 + REST 签发接口），
不做离线验证/回执/对账逻辑（08B-H）。C++ 边界已由用户正式开放，但本卡不改车端。

## 变更文件

| 文件 | 变更 |
|------|------|
| apps/cloud-api-go/internal/infrastructure/migrations/up90.go | 新增 offline_dk_leases + offline_dk_use_slots（含状态/预算/单调约束）|
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | 注册 {Version:90, create_offline_dk_model} |
| apps/cloud-api-go/internal/infrastructure/migrations/up90_integration_test.go | 新增 real-DB 全链验证测试 |
| apps/cloud-api-go/internal/http/handlers/digital_key_offline_lease.go | 新增 POST /api/v1/digital-key/offline-lease/issue（云签发 bounded lease，B3 checkpoint 门禁）|
| apps/cloud-api-go/internal/http/router.go | 注册 offline-lease/issue 路由 |
| tools/e2e_offline_dk_model_test.py | 新增离线 DK 模型 e2e |

## 迁移治理

- up90 已按 RM2_MIGRATION_LINE_DECISION.md（2026-08-10 扩展 reservced 90..99）登记 claim：
  owner=RM2-08A, purpose=offline_dk_leases/use_slots。
- 未占用 up60-62 / 80-89 预留槽。新增文件不含任何历史迁移改写。

## 数据模型

offline_dk_leases:
  lease_id/device_id/vehicle_id/gateway_id/binding_digest/authority_checkpoint_id(BINARY(32),
  引用 RM2-02 key_state_checkpoints)/allowed_actions/validity_start/validity_end/
  remaining_use_count/max_use_count/use_slot_counter/capability_epoch_at_issue/
  trust_epoch_at_issue/status/created_at/updated_at
  status: ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED
  CHECK: validity_end>validity_start, max_use_count>0, remaining<=max

offline_dk_use_slots:
  slot_id/lease_id/sequence_no/counter_value/device_nonce/requested_action/payload_digest/
  used_at/device_receipt/gateway_receipt/status(UNUSED/CONSUMED/RECONCILED/INVALID)
  UNIQUE(lease_id,sequence_no)      # 防 double consume
  UNIQUE(lease_id,counter_value)    # 防低 counter 重放/回滚
  CHECK(counter_value>0)            # 防回滚到 0

## 云签发接口

POST /api/v1/digital-key/offline-lease/issue
- 绑定 device/vehicle/gateway/action/counter/checkpoint
- authority_checkpoint_id 为空 -> DENY (CHECKPOINT_REQUIRED)
- checkpoint 不在 key_state_checkpoints 或非 FINALIZED/VERIFIED -> DENY (CHECKPOINT_INVALID, B3)
- 返回所有离线校验所需字段（binding_digest/checkpoint/validity/budget/epochs）

## 验证（全部正式命令）

1. go build ./... (cloud-api-go)        exit 0
2. go build ./... (cloud-workers-go)    exit 0
3. go test ./internal/http/handlers/    PASS (exit 0)
4. TestUp90RealDB (real aegisdrive_rm2_test 33308, full chain up1..up90) PASS
5. tools/e2e_offline_dk_model_test.py   PASS=10 FAIL=0 (live aegisdrive DB 3307 + cloud-api 8001)
6. 回归 e2e_no_vehicle_test.py          PASS=19 FAIL=0
7. 回归 e2e_dk_chain_test.py            PASS=14 FAIL=0
8. 回归 e2e_dk_feedback_test.py         PASS=8 FAIL=0

## 部署记录

- 重建 cloud-api 镜像 aegisdrive-cloud-api-go:rm2-08a（从 RM2-08A 源码 Dockerfile build）。
- 重建 cloud-api-rm2a-local 容器（8001），启动时自动应用 up90 到 aegisdrive DB。
- 直播 MySQL aegisdrive(3307) schema_migrations 含 90_create_offline_dk_model。
- 说明：既有 Dockerfile 因 go.mod replace ../../packages/* 与 build context apps/cloud-api-go
  不匹配（go mod download 无法解析）；用临时 build context（apps/cloud-api-go + packages 布局，
  模块 /work + /packages 满足 replace 相对路径）成功构建。这是仓库既有 Dockerfile 缺陷，
  不在本卡范围修改。

## 记录限制

- 离线验证/消费/回执/对账逻辑（08B-H）未实现——本卡仅冻结数据模型 + 签发接口。
- C++ Gateway 离线 verifier 未实现（08C 范围）。按 SCOPE_DECISIONS I，不得以 Go reference 宣称车端完成。
- EXHAUSTED 状态通过 DB UPDATE 触发验证（数据模型支持该状态）；消费逻辑 08B+。

## 验收门禁对照（卡 停止条件）

- max_remediation_rounds = 2（本卡 0 轮修复即全 PASS）
- migration number 在 reserved 90..99 内（90）✓
- UNIQUE/CHECK 约束真实存在（information_schema 实证）✓
- lease 绑定 checkpoint（BINARY(32) 引用 + B3 门禁）✓
- 无 Cloud 也能离线验证所需字段完整 ✓