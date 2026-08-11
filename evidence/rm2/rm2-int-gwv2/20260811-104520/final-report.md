# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance (Layer 2) 只读核对报告
> run-id: evidence/rm2/rm2-int-gwv2/20260811-104520 @2026-08-11 10:45 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2 (assignee=backend-dev, status=running)
> 分支/HEAD: main @ 12df365 | 模式: 只读核对（未改产品源码 / 未 git 写 / 未启新容器 / 未编业务码）

## 0. 核对起点声明
- 权威范围来源（受控文档）:
  - docs/governance/RM2_P2_SEQUENCING_FULL_CLOSURE.md §2（分层验收 Layer 2 定义）与 §5（第二层定义）
  - docs/architecture/aegistrust_gateway_v2_design.md（Gateway V2 设计 §5 通用流程 / §9 证据反馈闭环 / §12 验收场景）
  - 前置 evidence: evidence/rm2/rm2-11/20260811-103207/final-report.md（RM2-11 DONE → 解锁本卡）
  - 前置 Layer-1 closure: evidence/rm2/rm2-08h/（offline-DK 第三层 E2E = PRODUCTION CLOSED）
- 授权判定（关键）: kanban body 仅引用 RM2_P2_SEQUENCING §2，未含"开发授权=YES/允许修改路径/验收命令"。
  按 AGENTS.md §1 + 角色门禁 + RM2-11 integrator 先例（evidence 20260809-220025）：本卡为**集成验收卡**，
  无开发授权 → 本 run 只做只读核对 + 正式测试采集，**不编码**。

## 1. 验收事实（Layer 2 定义，§2/§5）
第二层（§5）：Gateway-v2 → AegisTrust → TypedAuthorization → execution → evidence → settlement → feedback
（**真实生产接口，禁 internal test orchestrator**）
- 禁止 Gateway-v2 复制 Eligibility/Capability/Trust/Settlement 逻辑（AegisTrust 拥有 authority/governance/settlement/feedback）。

## 2. 实测证据（真实命令，原始输出见本目录 *.txt）
| 项 | 命令/来源 | 结果 |
|---|---|---|
| Cloud AegisTrust TypedAuthorization 生产接线 | tools/e2e_typed_authz_production_test.py（real-MySQL 33308） | **8/0 PASS**（TestProductionWiringRealDB + TestRM2PNewAdaptersRealDB + ALLOW 持久化 + DEPENDENCY_UNAVAILABLE BLOCKED） |
| gateway-v2 compose 服务接线 | docker compose --profile gateway-v2 config --services | config exit=0；cloud-api / gateway-v2 / keri-verifier 均声明 |
| gateway-go 模块 go test ./... | apps/aegistrust-gateway-go | **FAIL**：journal/authority/service/cmd 因 `golang.org/x/sys@v0.6.0: missing go.sum entry` 无法构建；config/digitalkey/evidence/operation/ota/presentation/v2x 单测 PASS |
| gateway-go 生产二进制构建 | go build ./cmd/gateway | **FAIL（exit=1）**：同样的 go.sum 依赖缺失 → 生产二进制无法从 clean checkout 构建 |
| TASK-020 系统切换裁定 | evidence/current/TASK-020-GATEWAY-V2-CUTOVER/20260810T040000Z/final-report.md | **CUTOVER=NO / AUDIT_PASSED_WITH_LIMITATIONS**；Live three-domain compose E2E 未执行 |
| Layer 2 生产接口 E2E 覆盖 | 全仓 grep（tools/*.py + evidence/*） | 无任何 e2e 工具命中 gateway-v2(8081) 生产接口；无 RM2-INT-GWV2 evidence |

## 3. 逐项 Layer-2 验收裁定
| Layer 2 环节 | 现状 | 判定 |
|---|---|---|
| AegisTrust TypedAuthorization（云端权威方） | RM2-04P 生产接线 real-DB 8/0 PASS | ✅ 已验证（单侧） |
| Gateway-v2 生产二进制可构建 | go build ./cmd/gateway FAIL（go.sum 依赖缺失） | ❌ 不能从 clean checkout 构建 |
| gateway-v2 生产接口（端口/契约） | compose 服务已声明 + internal 单测 PASS（非 production-interface） | ⚠️ 源码级单测在，生产接口无 e2e 命中 |
| execution → evidence → settlement → transition（第二层全链，真实生产接口） | 无 live compose E2E；TASK-020 CUTOVER=NO | ❌ 未证明成立 |
| 禁止复制 Eligibility/Capability/Trust/Settlement 逻辑 | 代码审查：gateway-v2 仅验 permit + KERI control + 本地 journal，未复制权威裁决 | ✅ 符合约束 |

## 4. 结论
**Layer 2 = NOT ACCEPTED / BLOCKED。**
- AegisTrust 云端 AuthorizeTyped 生产接线已独立验证（8/0）；Web 端无 Gateway-v2 复制权威逻辑。
- 但第二层"真实生产接口"全链（Gateway-v2 → TypedAuthorization → execution → evidence → settlement →
  transition → 后续 operation）**未通过 live production-interface E2E 证明**：
  (a) gateway-v2 生产二进制当前无法从 clean checkout 构建（go.sum 依赖缺失，真实缺陷）；
  (b) 全仓无 e2e 工具命中 gateway-v2 生产接口（8081）；
  (c) TASK-020 CUTOVER=NO（live three-domain compose E2E 未执行）。
- 按 fail-closed：无 forged PASS；gateway-v2 生产接口路径按**未验证**处理。

## 5. 解除 BLOCK 所需（供治理，本 run 不执行）
需一张**显式开发授权卡**（含允许修改路径 + 验收命令）来：
1. 修复 aegistrust-gateway-go 模块 go.sum 依赖卫生（`go mod download` 补 entry），使生产二进制可 clean-build；
2. 新增生产接口 Layer 2 E2E（tools/ 新脚本，驱动 gateway-v2(8081) → 云端 AuthorizeTyped → execution →
   evidence → settlement → transition，全走生产调用点，禁 test orchestrator）；
3. 重跑 TASK-020 系统切换门禁（live compose E2E + 性能）。
- 不满足即 Layer 2 = NOT ACCEPTED（诚实状态，未伪造 PASS）。

## 6. 建议状态
- kanban RM2-INT-GWV2：保持非 ACCEPTED（等待授权细化卡；建议标记 needs_input/BLOCKED，由治理裁决）。
- 本 evidence 只读核对已归档，无产品源码改动；未提交（工作树已有大量未审阅变更，不混入）。
