# TASK: RM2-11 Projection + API v2 + Entity Panorama（PRODUCT 主线）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（干净树 e2e 9/0 @ 20260812-closure-PASS；回归项 BLOCKED=环境 besu 栈，见 evidence） |
| integration_status | COMMITTED（fix 2f29cb0 + feat 66cdfbc + evidence 5522f2f @ feature/rm2-11-projection-api-closure） |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED（awaiting audit） |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§8 范围锁定）+ RM2_P2_SCOPE_DECISIONS（M/N） |
| 能力切片 | governance/projection-api-ui |
| 授权 | **开发授权 = YES；closure 完成（前置：2f29cb0 evidencev29 源模块同步修复）** |
| migration | 通常无需新迁移（复用现有表；若需投影表在 reserved 90..99 内 claim） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-10 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §8；RM2_P2_SCOPE_DECISIONS M/N）

**结论上限: `PROJECTION + API v2 + ENTITY PANORAMA = PRODUCTION`（范围锁定，非前端重构）**

### 范围锁定（用户拍板，禁止扩缩）
必做：
```text
projection-worker production deployment（compose service）
Governance read model（projection 表）
/api/v2/control/* / /api/v2/governance/* / /api/v2/authorizations/* / /api/v2/operations/*
AuditBundle query
Entity Panorama 单页
```
Entity Panorama 展示：Control State / KeyStateCheckpoint / Identity / Binding / Eligibility /
CapabilityEpoch / Trust / Risk / Latest Authorization / Execution / Evidence / Anchor /
Settlement / Transition + 状态 CURRENT/PROJECTED/FINALIZED/DISPUTED/BLOCKED/PENDING。
**不做大量 CRUD 页面、不做大规模 UI 美化重构。**

### 必须实现
1. **projection-worker 部署**：compose service（原 PROJECTION-WIRED 但未部署的 worker），
   QBFT finalized event → MySQL read model
2. **Governance read model**：projection 表（subjects 聚合：control/identity/binding/eligibility/
   capability/trust/risk 最新状态 + operation 时间线）
3. **API v2 核心子集**（用户 §8 锁定）：
   ```text
   GET /api/v2/control/subjects/{id}
   GET /api/v2/subjects/{id}/governance
   GET /api/v2/subjects/{id}/capabilities
   GET /api/v2/subjects/{id}/eligibility
   GET /api/v2/authorizations/{id}
   GET /api/v2/operations/{operation_id}
   GET /api/v2/operations/{operation_id}/audit-bundle
   ```
   + 必要 control-event ingress；不复制整个 /api/v1/*
4. **Entity Panorama**：单页 UI 展示完整时间线（答辩价值 > 十几个 CRUD 页面）
5. **诚实状态**：CURRENT/PROJECTED/FINALIZED/DISPUTED/BLOCKED/PENDING 精确映射；
   不存在 receipt/block 时不得显示 FINALIZED

## 允许修改

```text
apps/cloud-workers-go/internal/projection/**（projection worker，若已有则部署+接线）
apps/cloud-api-go/internal/http/handlers/api_v2*.go（新增 v2 路由）
apps/cloud-api-go/internal/http/router.go（挂载 v2）
apps/cloud-api-go/internal/application/projectionquery/**（read model）
infra/docker/docker-compose.aegisdrive-final.yml（projection-worker 服务）
apps/console-web/**（Entity Panorama 单页，限本卡范围）
tools/e2e_api_v2_projection_test.py（新增验收脚本）
evidence/rm2/rm2-11/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/DK/V2X/传播业务实现（07-10 范围不越界）
大量 CRUD 页面 / UI 美化重构
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd apps/cloud-api-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_api_v2_projection_test.py  # 全 PASS：
#   projection-worker 部署 + QBFT finalized → read model
#   /api/v2/* 核心子集 7 端点返回正确投影
#   AuditBundle query（operation_id 贯穿）
#   Entity Panorama 页面可达 + 状态精确映射（无 receipt 不显示 FINALIZED）
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-11/<ts>/：git/build/tests/e2e.txt / api-v2.txt（7 端点响应样例）/
  projection.txt（worker 部署 + read model）/ panorama.txt（页面 + 状态映射）/
  production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 7 端点实证 + projection 部署实证 + 诚实状态映射 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：7 端点返回真实投影；projection-worker 在 compose 且运行；Entity Panorama 状态诚实；
无 CRUD 泛滥。

## 停止条件

max_remediation_rounds = 2。
