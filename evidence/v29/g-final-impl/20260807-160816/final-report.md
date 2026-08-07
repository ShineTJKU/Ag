# G-Final-impl 最终报告 — G4 GAP-1 生产接线落地（chain.Client adapter + 结算编排）

> 日期：2026-08-07 | 任务：kanban t_19fdb3f28f120（G-Final-impl）| 角色：chain-dev 实现
> 分支：main | HEAD：b85adaa（本卡未改 HEAD；变更未提交时 HEAD 不变）
> 范围来源（唯一）：本任务卡 body + G5 gate-approval §5/§7（supervisor 义务 #53）+ audit-report-wp7 §5 GAP-1
> 授权：本卡 body 明确"实现（apps/cloud-api-go 或 apps/ 对应位置）"= 开发授权
> 证据根：evidence/v29/g-final-impl/20260807-160816/（七件套）

## 0. 核对起点声明
- 开工前已读：G5 gate-approval.md（§4 出口表 / §5 GAP-1 wiring 复核 / §7 缺口 GAP-1）、
  audit-report-wp7.md（§5 GAP-1：SettleTrusted/VerifyAnchorProvenance apps/ 0 调用点，chain.Client adapter 未走线）、
  evidence/v29/fix-wp6-01/.../final-report.md（出处/独立平台强制先例）。
- 基线实测（改前）：evidencev29 go vet PASS / go test PASS；cloud-workers-go go build PASS + chain+anchor 测试 PASS；
  Docker 可用但仅 aegisdrive-rm2-mysql 在跑（无 Besu）。17 个独立 Go module 无 go.work，evidencev29 未被任何 app module require。

## 1. 缺口复验（代码级确认，独立于审计报告）
| 事实 | 复验结果 |
|---|---|
| SettleTrusted/VerifyAnchorProvenance apps/ 0 调用点 | 全仓 grep 仅 packages/evidencev29 自引用+测试，apps/ 无引用 |
| 真实 chain.Client adapter 未落地 | apps/cloud-workers-go/internal/chain 有 GetTransactionReceipt/GetBatchOnChain 等真实链读原语，但无 ChainReader 适配、无编排调用 |
| evidencev29 模块隔离 | 无 go.work/无 replace；任何 app module 均不 require evidencev29 |

## 2. 变更说明（文件级）
### 2.1 新增包 `apps/cloud-workers-go/internal/deposition/`（生产接线）
- **chainreader.go** — `RealChainReader` 实现 `evidencev29.ChainReader`：
  - `GetTransactionReceipt`：包装 `chain.Client.GetTransactionReceipt` + `GetBlockNumber`，产出
    Found/Success/BlockNumber/BlockHash/Finalized（Finalized = 块深确认 ≥ finalityDepth，链不可达则 false，fail-closed）。
  - `GetOnChainRoot`：`chain.Client.GetBatchOnChain(anchorID)` 返回链上 merkleRoot；链上无该锚返回 ""（fail-closed）。
- **settle.go** — 生产调用点（adapter 入口）：
  - `RebuildAnchorReceiptFromChain`：从*真实链状态*重建 AnchorReceipt（回调方自报字段仅作查询，确认识别来自链）。
  - `ProduceSettledTrusted`：装配 Settlement 状态机 + 真实链重建锚 + `evidencev29.SettleTrusted`，
    仅当真实链交叉核验通过才到达 SETTLED_TRUSTED；无真实链 reader 即拒绝。
  - `VerifyProvenance`：只读路径暴露 `evidencev29.VerifyAnchorProvenance`（不改结算状态）。
- **settle_test.go** — 8 项 fail-closed 单测（nil reader / 同平台自造 / 空 source / fabricated tx / 未 finalize / root 不匹配 / real-chain-verified allows / nil reader provenance）。
- **chainreader_realchain_test.go** — 2 项真实链 E2E 回归（见 §4）。

### 2.2 已修改
- `apps/cloud-workers-go/internal/chain/client.go` — 新增 `GetBlockNumber(ctx)`（只读，供 finality 深度判定；纯增量，不改既有语义）。
- `apps/cloud-workers-go/go.mod` — `require aegisdrive/evidencev29` + `replace => ../../packages/evidencev29`（本地模块接线）。
- `apps/cloud-workers-go/vendor/modules.txt` + `vendor/aegisdrive/evidencev29/` — vendor 同步。

### 2.3 治理依据
- 依赖变更（go.mod require+replace）仅为本地库接线，未改包版本/未发布；新增本地 replace 指针，属"只加接线"。
- 无数据库迁移改动（未新增列/表），未触发 A1 新 up 登记。
- packages/evidencev29 库层 orchestration/settlement 语义**零改动**（本次仅 apps/ 侧接线），符合硬边界"不改库层 orchestration 语义"。

## 3. 信任边界与攻击面（adapter 设计）
| 面 | 处理 |
|---|---|
| 调用方自报 confirmation 字段 | 不信任：`RebuildAnchorReceiptFromChain` 全部从真实链重新读取；自造空/错值 → 拒绝 |
| 无真实链 reader | nil reader → error（绝不 SETTLED_TRUSTED），fail-closed |
| 同平台自证明（Source==结算域） | `VerifyAnchorProvenance` 拒绝：role.PlatformID==a.Source → DENIED |
| 伪造 tx / 未上链 / 未 finalize / root 不匹配 | 链读不到/未确认/根不同 → 拒绝 |
| 链节点不可达（读失败） | `GetTransactionReceipt`/`GetBlockNumber` err → Found=false/Finalized=false，宁可 ANCHOR_PENDING 也绝不假 SETTLED_TRUSTED |
| 真实链上锚定但被自批为结算角色 | SamePlatformSelfMade_Denied 回归证明：即使 tx 真实存在链上仍被拒 |

## 4. 验证与正式命令输出（真实、可重跑）
| # | 命令(cwd) | 结果 | 证据文件 |
|---|---|---|---|
| 1 | go build ./... (cloud-workers-go) | exit 0 | stdout/cloudworkers_build.txt |
| 2 | go vet ./... (cloud-workers-go) | exit 0 | stdout/cloudworkers_vet.txt |
| 3 | go test -count=1 -v ./internal/deposition/... （无 live 链 env） | **8 PASS / 2 SKIP / 0 FAIL**，exit 0 | stdout/deposition_unit_tests.txt |
| 4 | go test -count=1 -v -run TestRealChainWiring ./internal/deposition/...（live Besu） | **2 PASS / 0 FAIL**：AnchoredSettlesTrusted + SamePlatformSelfMade_Denied | stdout/realchain_wiring_tests.txt |
| 5 | go test -count=1 ./... （live Besu，realchain 自动跑） | **全模块 ok**，exit 0 | stdout/cloudworkers_full_tests.txt |
| 6 | go test -count=1 -v -run TestSettleTrusted\|TestVerifyAnchor ./...（evidencev29 库层） | **7 PASS**，库层未回归 | stdout/evidencev29_gap1_orchestration_tests.txt |
| 7 | 真实 Besu 起链 + 合约部署（deploy_anchor_registry） | 真链部署：contract_address=0x8464…c318bc block=23；ANCHOR_WRITER_ROLE block=24 hasRole=true | environment.json + stdout 部署摘要（上节终端输出） |

### 4.1 真实链接线回归（核心，成败关键）
- `TestRealChainWiring_AnchoredSettlesTrusted`：在真实 Besu 上 `RecordBatch`(registerBatch) 真锚一批
  → `RealChainReader.GetOnChainRoot` 从链上读回根 → `ProduceSettledTrusted` 经真实链交叉核验 → **SETTLED_TRUSTED**（PASS）。
- `TestRealChainWiring_SamePlatformSelfMade_Denied`：同一批，`Source` 自报为结算平台
  → 即使 tx 真实在链上亦 **DENIED**（fail-closed 回归 PASS）。

## 5. §67.3 出口补证表（任务卡第 4 条：逐项证据或明确 G-Final 范围）
| 出口 | 本卡判定 | 证据 / 范围 |
|---|---|---|
| #1 P0 对象/接口/状态机/权威来源 冻结 | **G-Final 范畴**（本卡不制造冻结声明） | 本卡实现的最小 ChainReader 契约 = evidencev29.ChainReader（2 方法）已在库层冻结；全对象一揽子冻结属 G-Final 整体验收，不在本接线卡内判定 |
| #2 关键公共对象唯一 Schema 版本 | **G-Final 范畴** | governance_schema_registry(up55) DDL 已存在（WP7 归档）；"唯一版本覆盖逐对象证明"留 G-Final 统一验收 |
| #4 API/服务间鉴权契约冻结 | **G-Final 范畴** | workloadbinding mTLS(§70) 为既有基线（WP0 IMPLEMENTED）；冻结状态 G-Final 确认 |
| #6 链/KMS/数据库恢复路径通过测试 | **G-Final 范畴** | 恢复路径测试不在本接线卡范围；本卡提供的是"真实链读写路径"证据（上面 §4 全真实链），恢复测试由 G-Final 补 |
- 说明：本卡为 **G5 移交的 GAP-1 实现缺口**（G4 GAP-1 生产编排接线），出口 #1/#2/#4/#6 属 G5 移交清单中"G-Final 统一验收逐项闭合"部分（G5 gate-approval 已有诚实 NOT_VERIFIED 归因）。本卡不注水补 PASS，如实标注范围。

## 6. 结论
**PASS**（G4 GAP-1 生产接线在 apps/ 落地：真实链 adapter + 编排调用点 + 真实链接线回归 + fail-closed 全覆盖）
- 库层语义零改动；仅 apps/cloud-workers-go 加接线（新包 deposition + chain.GetBlockNumber + go.mod require/replace + vendor）。
- "落地前不得在真实部署产生 SETTLED_TRUSTED" 硬约束在**未接线前已 fail-closed 满足**，本卡接线后**真实链可产生 SETTLED_TRUSTED 且仅经真实链核验**。
- 无 hermes-verify-* 临时脚本；全部验证用正式 go / docker 命令；证据为真实 stdout 落盘。

## 7. 不变性声明
- 未改 packages/evidencev29 库层 orchestration/settlement 语义；未改合同/Solidity。
- 数据库迁移零改动（无新列/表），未触发 A1 登记。
- 变更仅限：apps/cloud-workers-go 的 go.mod、internal/chain/client.go、internal/deposition/、vendor 同步、evidence 七件套。
- 仓库既有脏树（apps/cloud-workers-go 下 evidence/protocol/anchor 等 pre-existing 未提交改动）非本卡引入，本卡提交时只暂存本卡文件，不混入大杂烩。