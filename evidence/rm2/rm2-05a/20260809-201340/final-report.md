# RM2-05A — ContextualRisk Production Port — 验收证据 / Final Report

> 运行标识: 20260809-201340 | 角色: backend-dev（实现） | 任务卡: RM2-05A (running, dispatcher 派发)
> 权威范围: docs/governance/RM2_06C_DEPENDENCY_REMEDIATION.md（RATIFIED, 2026-08-09 甲方技术负责人拍板）
> 结论上限: RISK_PORT = WIRED（不得宣称 OTA/DK/V2X full risk policy 闭环 = RM2-05B 后续）

## 1. 授权声明（边界核对）
- 任务卡 RM2-05A 由 kanban dispatcher 置为 running，assignee=backend-dev（本会话）。
- 范围由 RATIFIED 治理决策 RM2_06C_DEPENDENCY_REMEDIATION.md 定义: "ContextualRisk production port (最小)", conclusion = RISK_PORT = WIRED, depends_on = [RM2-04]。
- RM2-04（dependency）状态 = done（kanban, commit a0a2bd5 等），前置满足。
- 迁移号 84: RM2-00B migration plan M5=84 明确定义 "risk_snapshots (append-only) + RiskPolicy 元数据 | RM2-05A"。启工时 registry 实测 83/85 已占用 (M4/M6)、84 空缺，与本任务 M5 槽位精确对应；编号纪律遵守（60-62 预留未动）。

## 2. 改了什么（文件级）
| 文件 | 变更 | 依据 |
|---|---|---|
| apps/cloud-api-go/internal/infrastructure/migrations/up84.go | 新增 | 迁移 M5: risk_snapshots(append-only) + risk_policies(元数据) |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | +1 行 | 注册 {Version:84, Name:create_contextual_risk_tables} |
| apps/cloud-api-go/internal/authorityruntime/risk_adapter.go | 新增 | SQLRiskAdapter: 生产 RiskPort.Evaluate |
| apps/cloud-api-go/internal/authorityruntime/risk_adapter_test.go | 新增 | 纯函数单测（inherentTier/clampScore/levelFor） |
| apps/cloud-api-go/internal/infrastructure/migrations/up84_integration_test.go | 新增 | real-DB DDL 验证（TestUp84RealDB） |
| apps/cloud-api-go/internal/authorityruntime/risk_adapter_integration_test.go | 新增 | real-DB adapter 验证（TestSQLRiskAdapterRealDB） |

## 3. 为什么（设计依据）
- RM2-D2 §23-§28（ContextualRisk / RiskSnapshot / 无万能公式）+ RM2-00B AUTHORITY_MODEL §1 "Context Risk = Runtime calculated; writer=RiskPort.Evaluate; reader=AuthorizeTyped #8; persistence=risk_snapshots(append-only); 无 chain/无 projection"。
- RM2-D2 §34 step 8: Risk 是 INPUT（记录进 snapshot，绝不覆盖硬门禁失败）；§32 RISK_TOO_HIGH。
- RTM R309: "risk_snapshots append-only + RiskPort.Evaluate；LOW/MEDIUM/HIGH/CRITICAL；OTA/DK/V2X 共享引擎不共享业务语义"。
- 迁移方案 RM2-00B MIG v1: M5=84 risk_snapshots + RiskPolicy 元数据。
- fail-closed（RM2-06C DECISION 9 / 硬约束 1）: 禁止 mock/default-LOW fallback；无正式政策源 -> ErrAuthorityUnavailable -> BLOCKED(DEPENDENCY_UNAVAILABLE)。

## 4. 怎么验证（正式命令 + 输出摘要、raw 在 evidence）
| 测试 | 命令 | 结果 |
|---|---|---|
| up84 real-DB migration（fresh 全链 1..85） | go test -tags=integration -count=1 -run TestUp84RealDB -v ./internal/infrastructure/migrations/ | PASS 39.16s（tests-migration-up84.txt） |
| ContextualRisk 生产端口 real-DB | go test -tags=integration -count=1 -run TestSQLRiskAdapterRealDB -v ./internal/authorityruntime/ | PASS 0.14s（tests-risk-integration.txt） |
| 纯函数单测 | go test -count=1 ./internal/authorityruntime/ | ok（tests-unit.txt；含 TestInherentTier/TestClampScore/TestLevelFor） |
| 全模块构建 | go build ./... | exit 0（build.txt） |
| vet | go vet ./... / go vet -tags integration ... | exit 0 |

## 5. 覆盖断言摘要
TestUp84RealDB: risk_snapshots 存在含 §24 全部列；level CHECK 拒绝 EXTREME 且接受 HIGH；risk_policies 存在含元数据列；UNIQUE(domain,policy_version) 拒绝重复 (domain,version)；RunMigrations 二次幂等。
TestSQLRiskAdapterRealDB: ① 无政策域->ErrAuthorityUnavailable(BLOCKED,非默认LOW)；② disabled 政策->ErrAuthorityUnavailable；③ enabled OTA 政策->真实 RiskState(score≈0.30, policy+version)+append-only risk_snapshots 落一行且持久化 level 与返回一致；④ 共享引擎跨域升档：DK_OFFLINE_USE tier=0.70->HIGH；base=0.30 clamp->CRITICAL（且较新 policy_version 生效）；⑤ nil-DB -> ErrAuthorityUnavailable。

## 6. fail-closed 完整性（auditor 可 grep）
- risk_adapter.go 无任何 "return RiskState{...} LOW" 默认分支；所有错误路径均包装 ErrAuthorityUnavailable。
- 结论上限严守 RISK_PORT = WIRED，未宣称 full risk engine / OTA/DK/V2X 业务风险政策（=RM2-05B 后续）。

## 7. 诚实披露
- risk_policies 元数据列集合（engine/base_score/threshold_*) 为 M5 "RiskPolicy 元数据" 的最小实现，按 §25 共享引擎框架设计；具体 per-domain 业务语义（车辆电瓶/离线时长/消息速率等，RM2-D2 §26-28）属 RM2-05B，本卡不实现。
- snapshotID 用 "0x"+sha256 满足 66 字符列宽（与 authorityruntime 既有 digest 约定一致）。
- RiskPort.Evaluate 接口未接收 operation_id；risk_snapshots.operation_id 本卡留空（NULL），operation 线程化归属 RM2-04P 接线（不在本卡结论内）。
