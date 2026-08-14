# TASK: CONSOLE-WEB-P0-TRUTH 前端真值契约（DataOrigin + API Registry + 状态语义）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_COMMIT |
| commit | <提交哈希，集成后填写> |
| cr | CR-FE-TRUTH |
| 能力切片 | console-web |
| base_commit | <a277159a 完整 sha 由实现 Agent 填写> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = a277159a（当前 HEAD；实现 Agent 从干净 worktree 开始）

## 任务目标

按设计文档 v1.1（§5 DataOrigin、§7 状态语义层、§6 信息架构）完成 Cloud Console
真值契约（**纯云端产品域，不含攻击/测试/OVB 入口**——双域边界 v1.1 §0 冻结）：

1. **DataOrigin 类型系统**：`types/api/common.ts` 新增 `DataOrigin`（LIVE_TELEMETRY /
   CHAIN_DERIVED / BACKEND_DERIVED / SIMULATED / DEMO_CONFIG / UNKNOWN）、
   `DataTuple<T>`（value/source/observed_at/updated_at/correlation_id/evidence_ref/truth_level）
2. **统一状态语义层**：`types/api/status.ts` 新增 SYSTEM / IDENTITY / AUTHORIZATION /
   OPERATION / EVIDENCE / DATA_ORIGIN 六组枚举；`utils/statusMapper.ts` 重构为
   单一语义映射源（禁止各页面自定义语义色）
3. **apiRegistry 全量重写**：以 `apps/cloud-api-go/internal/http/router.go` 为唯一
   事实源——删 7 个假 PLANNED、登记 ops/health-matrix/ledger/offline/KERI 代理系列
4. **DataOriginBadge 组件**：新增来源角标（LIVE/CHAIN/DERIVED/SIM/DEMO/UNKNOWN）
5. **接线 B2 缺口**（封装未接线）：HealthSummaryView 接 `/system/ops/health-matrix`；
   EntityPanoramaView 接 `getGovernanceV2`；EvidenceView 接 Merkle 三件套；
   GovernanceView 接 `getTrustEvents`
6. **补齐 B1 缺口封装**（API 层）：operations ledger、DK authorizations/offline-lease、
   OTA 供应商/OEM/ECU 准入、campaign precheck、API v2 剩余端点

**明确不做**（双域边界）：
- 不做 Verify Lab / 攻击按钮 / 场景注入（归 LOCAL DEMO 域，CR-LOCAL-TEST-UI）
- 不展示 OVB 状态、CAN/UDS/SOME-IP 测试交互
- 不新增任何"为演示特制"的测试逻辑

## 允许修改

```text
- apps/console-web/src/config/apiRegistry.ts
- apps/console-web/src/types/api/common.ts
- apps/console-web/src/types/api/status.ts（新增）
- apps/console-web/src/api/opsLedger.ts（新增）
- apps/console-web/src/api/digitalKey.ts（补 authorizations/offline-lease）
- apps/console-web/src/api/ota.ts（补 precheck/供应商/OEM/ECU）
- apps/console-web/src/api/governance.ts（补 v2 剩余端点）
- apps/console-web/src/utils/statusMapper.ts
- apps/console-web/src/components/common/DataOriginBadge.vue（新增）
- apps/console-web/src/views/overview/HealthSummaryView.vue
- apps/console-web/src/views/audit/EntityPanoramaView.vue
- apps/console-web/src/views/evidence/EvidenceView.vue
- apps/console-web/src/views/governance/GovernanceView.vue
- apps/console-web/src/**/*.spec.ts（对应新增类型/映射的测试）
```

## 禁止修改

```text
- docs/baseline/**
- docs/governance/**（除本 CR 文档本身）
- 公共 API / 协议契约 / 数据模型（后端）
- apps/cloud-api-go/**、apps/cloud-workers-go/**、apps/gateway-cpp/**
- packages/ovb-adapter/**、OpenVehicleBench
- evidence 历史目录
- package.json / lock 文件（本任务不新增依赖）
- 3D 视觉层（P4 CR-FE-GEO 范围）
- 旧 demo 删除（P5 CR-FE-LEGACY 范围）
```

## 验收命令

```powershell
cd apps/console-web
# 1. 类型检查
npx vue-tsc --noEmit; if ($LASTEXITCODE -ne 0) { exit 1 }
# 2. 单测（原 139 + 新增 DataOrigin/statusMapper spec）
npx vitest run; if ($LASTEXITCODE -ne 0) { exit 1 }
# 3. 生产构建
npm run build; if ($LASTEXITCODE -ne 0) { exit 1 }
# 4. 注册表对照（apiRegistry vs router.go 逐条）
#    - 假 PLANNED 清零
#    - ops/health-matrix/ledger/offline/KERI 系列已登记
#    - 可脚本化检查：提取 router.go 路径集合 vs apiRegistry 路径集合，差集为 0
# 5. 冒烟：dev 起后各接线视图无 501（或 BLOCKED 原因记录）
```

## 必须产生的证据

- apiRegistry vs router.go 对照表（新增/删除/改路径，逐条）
- typecheck / vitest / build 输出与退出码
- 接线视图冒烟记录（无 501 或 BLOCKED 原因）
- changed-paths 清单
- manifest.sha256
- 失败运行同样归档（result: FAIL + 失败项）

## 提交条件

- 全部验收 PASS → validation_status = VALIDATED, integration_status = COMMITTED
- 任一失败 → validation_status = REJECTED, COMMIT = NONE, 进入修复轮次（上限 2）
- 超过上限 → 暂停，输出根因报告

## 审计要求

审计 Agent 独立重放验收命令，核对：
1. 变更路径全部在允许范围内
2. apiRegistry 对照表真实（差集为 0 可复核）
3. 无 mock/fallback 掩盖（501 不得伪装 PASS）
4. manifest.sha256 完整

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 →
需求/设计/测试/工具判定 → 新 CR/ADR（如需要）。
