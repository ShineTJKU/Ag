# RM2-04P Production TypedAuthorization Wiring — FINAL REPORT

> run-id: 20260809-210953 | 2026-08-09 (+08:00) | backend-dev
> 权威卡: RM2-04P (docs/governance/RM2_06C_DEPENDENCY_REMEDIATION.md, RM2-04P 段) [P1, RATIFIED]
> kanban: RM2-04P running, assignee=backend-dev, parents=[RM2-03A, RM2-04, RM2-05A]
> 卡结论上限: **PRODUCTION TYPED AUTHZ = WIRED**（不得宣称 UI/Projection/全景 —— RM2-11 范围）

## 0. 起点声明（开工先读）
- BASE_COMMIT = `8212829`（RM2-04 + RM2-03A + RM2-05A 后 HEAD；即 RM2-04P 责任基线）。
- 读：RM2-D2 §33-36/§55-57、RM2-00B AUTHORITY_MODEL §2.4/§4、tasks/active/RM2-04P、RM2_06C_DEPENDENCY_REMEDIATION.md 硬约束、RM2-03A/05A/04 evidence。
- 环境：隔离测试 MySQL 容器 aegisdrive-rm2-mysql（127.0.0.1:33308，库 aegisdrive_rm2_test，迁移链已含 up85）。

## 1. 授权与范围
授权来源：RM2_06C_DEPENDENCY_REMEDIATION.md（DECISION 5：split out RM2-04P P1, production wiring；DECISION 9/硬约束 1：禁止 mock/default-ALLOW fallback；DECISION 10：Control 用 CURRENT identity profile，G3 不等 KERI）+ kanban RM2-04P assigned backend-dev（本会话）。
范围：生产 typed-auth 接线 —— 真实入口→AuthorizeTyped→生产 adapters→persisted decision→AuthoritySnapshot→reason code→返回业务 handler。禁止 UI/Projection/Panorama（RM2-11）、禁止 mock fallback。
边界核对：`NewRuntime` 此前没有任何生产调用点（仅测试调用）；RM2-04 evidence production-callers 诚实披露"尚无生产调用"——本卡补齐生产 host + 装配。Policy 不在卡明列 adapter 清单,但仍必须在 production 中实现才能到达持久化 ALLOW 路径（见§5 披露）。

## 2. 改了什么（文件级）
| 文件 | 变更 | 依据 |
|---|---|---|
| apps/cloud-api-go/internal/authorityruntime/control_adapter.go | 新增 SQLControlAdapter (ControlStatePort) | 卡"Control 先接现有身份表（CURRENT profile）" |
| apps/cloud-api-go/internal/authorityruntime/trust_adapter.go | 新增 SQLTrustAdapter (TrustPort, entity_reputation) | 卡 production adapters(trust) |
| apps/cloud-api-go/internal/authorityruntime/nonce_store.go | 新增 MySQLNonceStore (NonceStore, nonce_records) | step1 replay 守卫生产化（无新迁移） |
| apps/cloud-api-go/internal/authorityruntime/policy_adapter.go | 新增 RM2BasePolicyAdapter (PolicyPort, 最小 typed policy) | step9 生产化使 ALLOW 可到达（见§5） |
| apps/cloud-api-go/internal/authorityruntime/prod.go | 新增 ProductionPorts/NewProductionRuntime（单一生产装配） | 卡 adapter 装配 |
| apps/cloud-api-go/internal/authorityruntime/host.go | 新增 AuthorizationHost（唯一生产授权边界） | 卡 authorization host；"不得复制第二套 AuthorizeTyped" |
| apps/cloud-api-go/internal/authorityruntime/store.go | 修改 MySQLDecisionStore: snapshot_id/decision_id 改定宽 digest | 修复真实持久化溢出缺陷（原 id>VARCHAR(66)） |
| apps/cloud-api-go/internal/http/handlers/handlers.go | 修改 NewHandlers 注入 AuthorizationHost | 卡 handlers 接线 |
| apps/cloud-api-go/internal/authorityruntime/production_wiring_integration_test.go | 新增 real-DB 生产接线 e2e（GATE-0/1/2） | 正式集成测试 |
| apps/cloud-api-go/internal/authorityruntime/rm2p_adapters_integration_test.go | 新增 新 adapter real-DB 负向矩阵 | 正式集成测试 |
| apps/cloud-api-go/internal/authorityruntime/rm2p_adapters_integration_test.go | 新增（同上） | — |
| tools/e2e_typed_authz_production_test.py | 新增 RM2-04P e2e acceptance 驱动 | 卡验收命令 |

## 3. 为什么（设计依据）
- RM2-D2 §34 11 步 + §35 硬门禁不可被覆盖 + RM2-00B §4；§83 业务服务内部调用 AuthorityRuntime（非 RM2-11 public API）。
- 卡硬约束：禁止 mock/default-ALLOW；缺失正式端口 → BLOCKED(DEPENDENCY_UNAVAILABLE)，不得 DefaultControl=VALID/DefaultEligibility=ACTIVE/Risk=LOW。
- DECISION 10：G3 用 CURRENT identity/control profile，KERI（RM2-01/02）后续升级 SQLControlAdapter。
- fail-closed 贯穿：每个新 adapter 对 nil-DB / 无 profile / 未知状态 → ErrAuthorityUnavailable → runtime BLOCKED，绝无默认通过。

## 4. 怎么验证（正式命令，raw 在 evidence）
| 证据文件 | 命令 | 结果 |
|---|---|---|
| build.txt | `go build ./...`（cloud-api-go） | EXIT=0 |
| tests.txt | `go test ./internal/{authorization,authorityruntime,http/handlers}/` + `go test -tags=integration -v ./internal/authorityruntime/` | 全 PASS（26 行 PASS/ok；含生产接线 GATE-0/1/2 与新 adapter 负向） |
| api.txt | `python tools/e2e_typed_authz_production_test.py`（驱正式命令） | RESULT PASS=8 FAIL=0, ALL PASS |
| db.txt | real MySQL SELECT authorization_decisions + authority_snapshots | ALLOW 决策 + snapshot 均已落库 |
| negative-tests.txt | GATE-0 缺 elig→BLOCKED(DEPENDENCY_UNAVAILABLE); GATE-2 SUSPENDED→DENY(CAPABILITY_SUSPENDED); TestUnwiredAuthorityBlocks PASS | 全 PASS |
| 回归 | `python tools/e2e_no_vehicle_test.py` | PASS=19/0 |

## 5. 诚实披露（auditor 复核点）
- **Policy 为本卡自主实现的最小 typed policy**（卡未列 policy，但无它则 ALLOW 持久化路径不可达）。RM2BasePolicyAdapter 仅按解析后的 CapabilityState 决定（ACTIVE→ALLOW, RESTRICTED→ALLOW_RESTRICTED, 其他→DENY），把显式 trust/risk 阈值政策留 RM2-05B（policy step 需要解析后的 Trust/Risk，须改 AuthorizeTyped 契约，超出本卡范围）。已无 mock：这是一个真实、可审计、fail-closed 的 policy adapter。
- **store.go 修正为真实缺陷修复**（RM2-04 遗留：snapshot/decision_id 生成超列宽，真实 op 落库必失败）。不加新迁移、不改契约。
- **OTV/DK/V2X live handler 的权威 gating 硬化**（把 AuthorizeTyped 对现有 legacy 检查替代为权威门禁）归 RM2-06C-B/RM2-07（其卡显式"授权复核经 RM2-04P host"）。本卡交付 host + 生产可调用边界 + real-DB e2e，不越权改写 live 业务流程语义。
- 未建 UI/Projection/API-v2 全景（RM2-11），符合禁止范围。

## 6. 结论
**PRODUCTION TYPED AUTHZ = WIRED**。真实 ECDSA 信封经唯一生产 host 驱动 AuthorizeTyped，全生产 adapters 装配，ALLOW decision+snapshot 落库，缺失端口 fail-closed BLOCKED。self-report 候选，独立最终验收由 auditor（RM2-FINAL / G 门禁）重放正式命令 + 核对证据。

— backend-dev | 2026-08-09
