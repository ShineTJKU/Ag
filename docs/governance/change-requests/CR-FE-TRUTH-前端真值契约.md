# CR-FE-TRUTH 前端真值契约：DataOrigin + API Registry + 数据接线

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED |
| 提交人 | Hermes（安全架构师） |
| 授权日期 | （待用户拍板） |
| 关联能力 | console-web |

## 1. 变更原因

AegisDrive 云端体系已完成重构（KERI Go 唯一权威 / 15 合约 / RM2-11 API v2 /
ops 聚合端点），但前端仍停留在"演示优先 + 散装拼装"：审计确认 B1（后端有前端无
约 25 路由）、B2（封装未接线 6+ API）、B3（注册表 7 假 PLANNED）、A3（前端
Promise.allSettled 代替后端聚合）。不改的代价：前端继续与真实系统脱节，答辩时
"前端展示的与云端真实能力"无法对应。

## 2. 当前问题

- `apps/console-web/src/config/apiRegistry.ts` 一半过期一半缺失（D4）
- `HealthSummaryView.vue:488` 仍 `Promise.allSettled` 拼 6+ API，后端
  `/system/ops/health-matrix` 已实现（A3）
- 前端无法区分 LIVE/CHAIN/SIMULATED 数据来源（C2 根因）
- `getGovernanceV2`、Merkle 三件套、trust-events 等封装后零视图调用（B2）

## 3. 受影响范围

- `apps/console-web/src/config/apiRegistry.ts`（重写）
- `apps/console-web/src/types/**`（新增 DataOrigin / 数据元组 / 状态语义层类型）
- `apps/console-web/src/api/**`（补齐 B1 缺口封装）
- `apps/console-web/src/views/overview/HealthSummaryView.vue`（接 health-matrix）
- `apps/console-web/src/views/**`（接线 B2 封装）
- `apps/console-web/src/utils/statusMapper.ts`（统一状态语义映射）

## 4. 不受影响范围

- 不改任何后端代码（cloud-api-go / cloud-workers-go / gateway-cpp / simulator / OVB）
- 不新增前端运行时依赖（本 CR 纯契约/接线/类型）
- 不做 3D 视觉（P4 CR-FE-GEO）
- 不删旧 demo（P5 CR-FE-LEGACY）

## 5. 设计决策

1. **宪法原则**：Console 不创造事实，只展示事实、触发受控操作、解释裁决结果
2. **双域边界（设计 v1.1 §0 冻结）**：Cloud Console 无攻击/测试/OVB 入口；
   Verify Lab / 攻击注入归独立 LOCAL DEMO 域（CR-LOCAL-TEST-UI，不在本 CR）
3. **DataOrigin 六层**：LIVE_TELEMETRY / CHAIN_DERIVED / BACKEND_DERIVED /
   SIMULATED / DEMO_CONFIG / UNKNOWN
4. **数据元组**：value/source/observed_at/updated_at/correlation_id/evidence_ref/truth_level
5. **统一状态语义层**：SYSTEM/IDENTITY/AUTHORIZATION/OPERATION/EVIDENCE/DATA_ORIGIN
   六组枚举，禁止各页面自定义语义色
6. **apiRegistry 全量重写**：以 `apps/cloud-api-go/internal/http/router.go` 为
   唯一事实源，删假 PLANNED，登记 ops/health-matrix/ledger/offline/KERI 系列
   （经 cloud-api 代理访问，前端不直连 8600）

## 6. 公共接口变化

无后端接口变化。前端新增类型导出：
- `types/api/common.ts`：`DataOrigin`、`DataTuple<T>`、`TruthLevel`
- `types/api/status.ts`：统一状态语义层枚举

## 7. 状态机变化

无。前端状态映射层只读后端状态机（operations 九态 / install task 八态 /
ANCHORED 诚实降级规则），不新增状态。

## 8. 失败语义

- 后端 501（NOT_IMPLEMENTED）→ 前端显示 BackendRequiredNotice，不伪造 PASS
- 数据来源 UNKNOWN → 显示 UNKNOWN 角标，不上色
- health-matrix 不可用 → 保持逐项降级（不回归 Promise.allSettled 拼装，显示聚合失败原因）

## 9. 实现文件范围

```text
- apps/console-web/src/config/apiRegistry.ts
- apps/console-web/src/types/api/common.ts（新增 DataOrigin）
- apps/console-web/src/types/api/status.ts（新增）
- apps/console-web/src/api/**（补齐 B1 缺口）
- apps/console-web/src/utils/statusMapper.ts
- apps/console-web/src/views/overview/HealthSummaryView.vue
- apps/console-web/src/views/**（仅接线，不重构布局）
- apps/console-web/src/components/common/DataOriginBadge.vue（新增）
```

## 10. 测试要求

```powershell
cd apps/console-web
npx vue-tsc --noEmit          # EXIT=0
npx vitest run                # 原 139 + 新增 DataOrigin/statusMapper spec PASS
npm run build                 # 成功
```

## 11. 证据要求

- apiRegistry vs router.go 逐条对照表（新增/删除/改路径）
- 接线后各视图无 501 的冒烟记录（或 BLOCKED 原因）
- typecheck/vitest/build 输出与退出码
- changed-paths 清单

## 12. 回滚方案

前端纯增量：回退 = git revert 本 CR 提交；apiRegistry 旧版保留在 git 历史可还原。
无数据/状态影响。

## 13. 授权状态

NOT AUTHORIZED（待授权人签名）

授权人（收敛 Agent / 人工）签名与日期：
