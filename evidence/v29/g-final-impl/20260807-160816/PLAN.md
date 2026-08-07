# G-Final-impl (t_19fdb3f28f120) — G4 GAP-1 生产接线实施方案

任务：G-Final-impl GAP1生产接线（G5 移交义务 §67.3 出口#6 等）
角色：chain-dev（实现）| 看板 aegistrust-v29 | 授权：本任务卡 body 明确"实现"，含开发授权

## 0. 核对起点（开工先读）
- 已读最新证据：evidence/v29/gate-approval.md（G5 节 §4/§5/§7）、
  evidence/v29/audit/audit-report-wp7.md（GAP-1 MAJOR 源头）、
  evidence/v29/fix-wp6-01/.../final-report.md（出处强制先例）。
- 权威范围来源：本任务卡 body + G5 gate-approval §5（GAP-1 wiring 复核）+ supervisor 义务 #53。
- 基线（实测）：HEAD=b85adaa；evidencev29 go vet PASS / go test PASS；
  cloud-workers-go go build PASS / chain+anchor 测试 PASS；Docker 可用但仅 rm2-mysql 在跑（无 Besu）。

## 1. 缺口复验（本人代码级确认）
- SettleTrusted/VerifyAnchorProvenance 在 apps/ 0 调用点（全仓 grep 仅 packages/evidencev29 自引用+测试）。
- 真实 chain.Client adapter（把真实 Besu 链交叉核验接入云端编排）未落地。
- 17 个独立 go module，无 go.work；evidencev29 未被任何 app module require。

## 2. 设计（信任边界与攻击面标注）
### 2.1 接线宿主：apps/cloud-workers-go（理由）
- orchestration.go:34 明示 ChainReader 由 cloud-workers-go/internal/chain.Client 自然实现。
- 该 internal/chain.Client 已具备真实链读原语：GetTransactionReceipt / GetBatchOnChain /
  VerifyBatchExistsOnChain（ABI v2 0x20 offset 已修复）。cloud-api-go 的 besu.Client 缺
  批量根读与 finality 判定，在此复制是负优化。故不加到 cloud-api-go。

### 2.2 模块依赖（只加接线必需的最小改动）
- apps/cloud-workers-go/go.mod 增加 require aegisdrive/evidencev29 + replace => ../../packages/evidencev29。
- 不移 17 模块构建配置（go.work），避免大杂烩；测试在模块内跑 go test ./...（真实命令），
  `go test ./apps/...` 因 apps 非单 module 且无 go.work 无法在根目录直跑 —— 如实记录差异。

### 2.3 新增包 internal/deposition
- chainreader.go：RealChainReader 实现 evidencev29.ChainReader
  - GetTransactionReceipt：包装 chain.Client.GetTransactionReceipt；Found=非nil；
    Success=status=="0x1"；BlockNumber/BlockHash 解析；Finalized=当前块深确认（current-block >= 深度）。
  - GetOnChainRoot：用 chain.Client.GetBatchOnChain(anchorID) 返回链上 merkleRoot（anchor=已锚证据批次）
- settle.go：生产调用点（adapter 入口）
  - VerifyProvenance/ProduceSettledTrusted：构造 SettlementRole + 组装 AnchorReceipt，
    调用 evidencev29.VerifyAnchorProvenance / SettleTrusted；
    无真实链 reader 时 fail-closed 拒绝（绝不 SETTLED_TRUSTED）。

### 2.4 接线回归（真实链 + fail-closed）
- realchain 集成测试（skip 除非 AEGIS_BESU_RPC_URL 可用 + 预备好的已锚 root）：
  真实链上锚定 -> SETTLED_TRUSTED；同平台自造 -> 拒绝。
- 纯单元 fail-closed 测试：nil reader / 空 source / 同平台 -> 拒绝。

## 3. 实现顺序
1. go.mod 依赖
2. deposition/chainreader.go + settle.go
3. 单测（fail-closed）与真实链集成测试
4. 起真实 Besu（infra/docker 单节点），跑真实链接线回归
5. go vet / go test 落盘
6. 七件套 + final-report + 提交

## 4. 验证命令（正式）
- cd apps/cloud-workers-go; go vet ./...
- go test -count=1 ./internal/deposition/... ./internal/chain/...
- docker compose 起 Besu；AEGIS_BESU_RPC_URL=真实链 跑接线集成
- go build ./...

## 5. 完成标准
evidence/v29/g-final-impl/<ts>/ 七件套 + final-report.md（adapter 设计 + 接线回归输出 + 出口补证表）

## 6. 硬边界
- 不改 packages/evidencev29 库层 orchestration 语义（只加接线层）
- 不创建 hermes-verify-*；不 git 大杂烩
- fail-closed：真实链不可用即拒绝，不伪造 SETTLED_TRUSTED
