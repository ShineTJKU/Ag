# TASK: RM2-08A Offline Lease / Authority Checkpoint / UseSlot 数据模型

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§3）+ RM2_P2_SCOPE_DECISIONS（H/I） |
| 能力切片 | digital-key/offline-dk-model |
| 授权 | kanban RM2-08A claimed 时；开发授权 = YES（本卡明确含开发授权字样） |
| migration | **up90**（RM2 reserved 已扩展 90..99；登记 claim：90=RM2-08A offline_dk_leases/use_slots，治理文件 RM2_MIGRATION_LINE_DECISION.md 2026-08-10 更新） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-07G 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §3；RM2-D2 §60-63 Offline Digital Key）

**结论上限: `OFFLINE DK DATA MODEL = PRODUCTION`（数据模型冻结，供 08B-H 消费）**

### 背景（决策 I：最终 verifier 必须在 Gateway/C++ 侧）
本卡只做**数据模型层**（云端可签发 + Gateway 可离线校验所需的最小字段集），
不实现离线逻辑（08B-H）。C++ 边界已由用户正式开放。

### 必须实现
1. **离线 lease 模型**：
   - `offline_dk_leases`（lease_id/device_id/vehicle_id/gateway_id/binding_digest/authority_checkpoint_id/
     allowed_actions[]/validity_start/validity_end/remaining_use_count/max_use_count/use_slot_counter/
     capability_epoch_at_issue/trust_epoch_at_issue/status/created_at/updated_at）
   - status: ACTIVE / CONSUMED / EXPIRED / REVOKED / EXHAUSTED
2. **authority checkpoint 引用**：lease 必须绑定 `authority_checkpoint_id`（引用 RM2-02 key_state_checkpoints 或等价快照），
   离线验证时无需 Cloud 即可校验 checkpoint digest
3. **UseSlot 模型**：`offline_dk_use_slots`（slot_id/lease_id/sequence_no/counter_value/device_nonce/
   requested_action/payload_digest/used_at/device_receipt/gateway_receipt/status）
   - UNIQUE(lease_id, sequence_no) + UNIQUE(lease_id, counter_value) 防重放/防回滚
4. **防重放/防回滚约束**：DB 约束强制 counter 单调递增（CHECK counter_value > 0），
   sequence_no 唯一（防 double consume）
5. **cloud 签发能力**：REST 接口签发 bounded lease（绑定 device/vehicle/gateway/action/counter/checkpoint），
   拒绝无 checkpoint 的 lease
6. **迁移**：新 migration（M8 域号）+ real-DB 验证

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 offline_dk_leases/use_slots）
apps/cloud-api-go/internal/http/handlers/digitalkey*.go（lease 签发接口）
apps/cloud-workers-go/internal/digitalkey/**（offline lease 服务）
tools/e2e_offline_dk_model_test.py（新增）
evidence/rm2/rm2-08a/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/V2X（07/09 范围不越界）
离线验证逻辑（08B-H 范围）
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/application/dk* ./internal/http/handlers/digitalkey* -count=1
cd apps/cloud-workers-go && go build ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_offline_dk_model_test.py  # 全 PASS：
#   lease 签发成功（绑定 device/vehicle/gateway/action/counter/checkpoint）
#   无 checkpoint → 拒绝
#   use_slots UNIQUE(lease,seq) / UNIQUE(lease,counter) 防重放
#   counter CHECK > 0 防回滚
#   EXHAUSTED 状态（remaining_use_count 归零）
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-08a/<ts>/：git/build/tests/e2e.txt / db.txt（offline_dk_leases+use_slots 表结构 + 约束）/
  constraints.txt（UNIQUE/CHECK 实证）/ production-callers.md（lease 签发生产链）/
  migration.txt / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 防重放/防回滚约束实证 + checkpoint 引用实证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：UNIQUE/CHECK 约束真实存在；lease 绑定 checkpoint；无 Cloud 也能验证所需字段完整；
迁移号 reserved 内。

## 停止条件

max_remediation_rounds = 2。
