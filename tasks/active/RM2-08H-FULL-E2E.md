# TASK: RM2-08H Full Offline DK E2E（Offline Digital Key 最终门禁）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§3 08H + §5 第三层）+ RM2_P2_SCOPE_DECISIONS（H/I） |
| 能力切片 | digital-key/offline-dk-full-e2e |
| 授权 | **开发授权 = YES（本卡明确授权 backend-dev 实现产品切片：reconnect HTTP surface + offline-DK evidence bridge + offline-DK settlement/transition）** |
| migration | 复用 up90（08A 已建 offline_dk_leases/use_slots）；如需补表在 reserved 90..99 内 claim 并登记 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = fcb85ef（08H PROPOSED 设计 + fresh verified base，worker 已交付）

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §3 08H + §5 第三层）

**结论上限: `OFFLINE DK FULL E2E = PRODUCTION CLOSED`**
（若 C++ verifier 未达要求：`OFFLINE_DK_REFERENCE_MODEL=PASS / OFFLINE_DK_GATEWAY_PRODUCTION=NOT_IMPLEMENTED / RM2-08=PARTIAL`——本卡 C++ 08C 已交付且通过 08G 独立验证，应可 FULL）

### 3 个治理决策（worker 已列，team-lead 授权如下）
1. **reconnect HTTP surface**：新增 `POST /api/v1/digital-key/offline-lease/reconcile`（08F reconciler 的生产 HTTP 入口；若已有等价入口则复用并登记）
2. **offline-DK evidence bridge**：离线使用证据（DeviceReceipt+GatewayReceipt 配对）进入 Evidence 链（复用 RM2 evidence 管线，canonical + hash chain）
3. **offline-DK settlement/transition**：对账结果产生 Settlement（真实交易驱动）→ Transition（SUSPEND/REVOKE lease 或抵销 use budget）→ 下一次 DK 授权读取新状态

### 完整链（第三层，必须一条不落）
```text
online issue（08A 签发接口）
→ disconnect cloud（C++ 本地验证，08C）
→ offline use（08B/D）
→ replay rejection（08D/G）
→ budget exhaustion（08B/D）
→ reconnect（reconcile HTTP surface）
→ dual receipt reconciliation（08E/F）
→ Evidence（bridge）
→ Settlement（真实交易）
→ Transition（lease/capability 状态变更）
```

### 无手工 SQL / 无 test-only orchestrator / 无 fake handler
E2E-05 全链走生产调用点。

## 允许修改

```text
apps/cloud-api-go/internal/http/handlers/digitalkey*.go（reconcile 入口，若需）
apps/cloud-workers-go/internal/digitalkeyoffline/**（settlement/transition bridge）
apps/cloud-workers-go/internal/settlement/**（offline DK settlement）
tools/e2e_offline_dk_full_test.py（新增最终验收脚本）
scripts/verification/offline_dk_full.ps1（可选）
evidence/rm2/rm2-08h/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/V2X（07/09 范围不越界）
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_offline_dk_full_test.py  # 全 PASS：
#   online issue → offline C++ verify → use → replay reject → budget exhaust
#   → reconnect → dual receipt reconcile → Evidence → Settlement(tx) → Transition → next auth 读新状态
#   无手工 SQL grep
python tools/e2e_no_vehicle_test.py 19/0  # 回归
```

## 必须产生的证据

- evidence/rm2/rm2-08h/<ts>/：git/build/tests/e2e.txt（全链逐段）/
  no-manual-sql.txt / negative.txt（replay/budget/rollback/offline-expiry/device-clone/dual-receipt-mismatch）/
  chain.txt（settlement tx/block/receipt）/ production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全链 PASS + 无手工 SQL + settlement 真实交易 → RM2-08 = DONE → COMMITTED

## 审计要求

独立重放全链；无手工 SQL；settlement 真实；C++ verifier 参与离线段（非仅 Go reference）。

## 停止条件

max_remediation_rounds = 2。
