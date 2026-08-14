# TASK: RM2-09 V2X Pseudonym / AllocationEpoch（DOMAIN 主线）


> **2026-08-13 状态对齐（代码事实）**：main: internal/v2x/{allocation,policy,verifier,worker,golden}.go + allocation_integration/golden/worker_p0 测试。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | COMPLETED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§6 范围锁定）+ RM2_P2_SCOPE_DECISIONS（J/K） |
| 能力切片 | v2x/pseudonym-allocation |
| 授权 | **开发授权 = YES（本卡明确授权实现 V2X 伪名/AllocationEpoch 生命周期）** |
| migration | RM2 reserved 90..99 内 claim（查 registry，next-free 应 ≤92） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-08H 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §6；RM2_P2_SCOPE_DECISIONS J/K；RM2-D2 §66-70）

**结论上限: `V2X PSEUDONYM & ALLOCATION = PRODUCTION`（完整生命周期，非 PC5 仿真）**

### 范围锁定（用户拍板，禁止扩缩）
做：
```text
PseudonymAllocation（pseudonym_id / allocation_epoch / validity / counter range / quota）
AllocationEpoch 生命周期（创建/激活/过期/吊销/配额耗尽）
pseudonym → vehicle 保护映射（受保护，不能从伪名反推车辆）
TrustEpoch linkage（伪名分配关联 trust epoch）
Settlement feedback（恶意行为 → settlement → LOWER_TRUST → 下一消息权重改变）
```
保留 `LEGACY_PROFILE`（sender_id == vehicle_id）兼容；新 RM2 profile 默认 pseudonym。
不做：PC5 PHY / MAC / 5G modem / 无线信道仿真。

### 必须实现
1. **v2x_allocations 表**：allocation_id/pseudonym_id/vehicle_id/epoch_id/valid_from/valid_until/
   counter_floor/counter_ceiling/quota_remaining/trust_epoch_at_issue/status/created_at
   - status: ACTIVE / EXHAUSTED / EXPIRED / REVOKED
   - UNIQUE(pseudonym_id)；CHECK(counter_ceiling > counter_floor)
2. **消息验证**：pseudonym + epoch + counter + timestamp + payload digest + signature
   - expired epoch DENY / counter replay DENY / quota exhausted DENY / allocation revoked DENY
3. **伪名保护映射**：伪名与车辆关系仅权威侧可解析（表独立 + 权限），消息面不泄露
4. **LEGACY_PROFILE 兼容**：sender_id==vehicle_id 的旧消息仍按现有 v2x 逻辑处理
5. **Settlement feedback**：恶意行为（合法主体恶意消息）→ Evidence → Settlement →
   LOWER_TRUST → 下一次评估读取新 trust epoch（复用 06E 反馈闭环 + capability/trust epoch）
6. **不伪造 support_count / sender_trusted**：多源确认按去重来源和可信权重（08E 语义复用）

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 v2x_allocations 等）
apps/cloud-workers-go/internal/v2x/**（pseudonym allocator / verifier / epoch manager）
apps/cloud-workers-go/internal/settlement/**（V2X malicious settlement，只读复用）
tools/e2e_v2x_pseudonym_test.py（新增验收脚本）
evidence/rm2/rm2-09/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/DK/Offline（07/08 范围不越界）
PC5 PHY/MAC/modem/信道仿真
已有 e2e 脚本参数（新增文件除外）
LEGACY_PROFILE 语义（保留原 v2x 行为）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_v2x_pseudonym_test.py  # 全 PASS：
#   allocation 创建/激活 → 消息验证（pseudonym+epoch+counter 单调）
#   expired epoch DENY / counter replay DENY / quota exhausted DENY / revoked DENY
#   LEGACY_PROFILE（sender_id==vehicle_id）兼容
#   伪名→车辆映射保护（外部查询不可反推）
#   恶意合法主体 → Evidence → Settlement → LOWER_TRUST → 下一消息权重改变
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-09/<ts>/：git/build/tests/e2e.txt / db.txt（v2x_allocations + 约束）/
  negative.txt（四类 DENY + 伪名保护）/ feedback.txt（settlement→LOWER_TRUST→weight 变化）/
  production-callers.md（allocator/verifier 生产调用链）/ migration.txt / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 四类 DENY + LEGACY 兼容 + settlement feedback 实证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：四类 DENY；伪名保护映射（不可反推）；LEGACY 兼容；settlement 真反馈；
迁移号 reserved 内；无 PC5 越界。

## 停止条件

max_remediation_rounds = 2。
