# TASK: RM2-INT-GWV2 Gateway-v2 Integration Acceptance（Layer 2）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§2 分层验收）+ RM2_P2_SCOPE_DECISIONS |
| 能力切片 | integration/gateway-v2 |
| 授权 | **开发授权 = YES（本卡明确授权实现 Gateway-v2 集成验收：修复 build + e2e 工具 + live E2E + CUTOVER）** |
| migration | 通常无新迁移；若需要 reserved 90..99 内 claim |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-11 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §2）

**结论上限: `GATEWAY-V2 LAYER 2 INTEGRATION = ACCEPTED`（真实生产接口，非 internal test orchestrator）**

### 分层验收背景（用户 §2）
Layer 1（AegisTrust canonical closure）已成立（P1 + 07/08/09/10/11 全 done）。
本卡 = Layer 2：Gateway-v2 → AegisTrust TypedAuthorization → execution → evidence → settlement → transition → subsequent operation。

### backend-dev 只读验证列出的 3 个缺口（必须全部关闭）
1. **go.sum 卫生**：`apps/aegistrust-gateway-go`（或 gateway-go 生产二进制）clean-build 失败——
   go.sum 缺 `golang.org/x/sys@v0.6.0` → `go mod tidy` 修复 + 重新 build 验证
2. **e2e 工具命中生产接口 8081**：新增 tools/e2e_gateway_v2_integration_test.py，
   必须走 gateway-v2 生产接口（8081），不走 internal libraries
3. **TASK-020 CUTOVER**：live 三域 compose E2E 执行（OTA/DK/V2X 经 gateway-v2 生产路径）
   → Evidence → Settlement → Transition → subsequent operation

### 禁止（用户 §2 硬约束）
- Gateway-v2 不得复制 Eligibility / Capability / Trust / Settlement 逻辑
  （AegisTrust 拥有 authority/governance/settlement/feedback semantics）
- 不把 TASK-013..022 混进 RM2 开发历史（本卡只做集成验收接线）
- 不绕过生产接口用 internal test orchestrator

### 完整 Layer 2 链（必须真实）
```text
Gateway-v2（8081 生产接口）
→ AegisTrust TypedAuthorization（云侧生产 wiring 8/0 已验证）
→ Gateway execution
→ Evidence return
→ Settlement
→ Transition
→ subsequent Gateway operation
```

## 允许修改

```text
apps/aegistrust-gateway-go/**（build 修复 + 集成接线，仅本卡范围）
apps/cloud-api-go/internal/http/handlers/**（gateway-v2 对接，若需要）
tools/e2e_gateway_v2_integration_test.py（新增验收脚本）
infra/docker/docker-compose.aegisdrive-final.yml（gateway-v2 服务接线，若需要）
scripts/verification/gateway_v2_integration.ps1（可选）
evidence/rm2/rm2-int-gwv2/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
TASK-013..022 的 CR 历史（不混入 RM2）
Eligibility/Capability/Trust/Settlement 逻辑复制到 gateway-v2
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/aegistrust-gateway-go && go mod tidy && go build ./... && go vet ./...  # EXIT 0
cd apps/cloud-api-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_gateway_v2_integration_test.py  # 全 PASS：
#   gateway-v2 8081 生产接口可达
#   Operation → TypedAuthorization（云侧）→ execution → evidence → settlement → transition
#   subsequent Gateway operation 读取新状态
#   三域（OTA/DK/V2X）live compose E2E（CUTOVER）
#   grep 证明无 Eligibility/Capability/Trust/Settlement 复制到 gateway-v2
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-int-gwv2/<ts>/：git/build/tests/e2e.txt（Layer 2 全链）/
  gateway-v2.txt（8081 生产接口）/ cutover.txt（三域 live E2E）/ no-copy.txt（grep 证明）/
  production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 3 缺口全关闭（build/e2e/cutover）+ no-copy 实证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：8081 生产接口真实命中；三域 live E2E；go.sum 卫生；无逻辑复制；
不混入 TASK 历史。

## 停止条件

max_remediation_rounds = 2。
