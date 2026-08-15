# TASK: RM3-01B Anchor event/log 存在性校验补齐（CARD-01 iff）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：CARD-01 A+ + Convergence P1「Anchor Finality 补齐」） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；chain + anchor 测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-010（T1 Anchor Finality） |
| 能力切片 | evidence-chain / onchain-anchor |
| base_commit | 0048246c（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

补齐 BINDING CARD-01 `ANCHORED iff` 清单中的 **"expected event/log exists"** 校验：

1. `chain/client.go`：`TxReceipt` 增加 `Logs []ReceiptLog`（address + topics），`GetTransactionReceipt`
   解析 receipt 的 `logs` 数组（receipt 级日志，不依赖未知事件 topic 常量）。
2. `anchor/finality_guard.go`：`evaluateAnchorFinality` 在 code+to 校验后增加
   **hasLogFrom(receipt.Logs, addr)** —— receipt 必须包含来自期望合约地址的日志；
   无 → `EXPECTED_EVENT_MISSING`（FAILED，fail-closed）。
   digest 绑定继续由 readback（VerifyBatchExistsOnChain）承担（CARD-01 readback 子句）。
3. 纯函数 `hasLogFrom`（可单测）。

## 允许修改

```text
- apps/cloud-workers-go/internal/chain/client.go
- apps/cloud-workers-go/internal/chain/client_test.go
- apps/cloud-workers-go/internal/anchor/finality_guard.go
- apps/cloud-workers-go/internal/anchor/finality_guard_test.go
- evidence/current/TASK-RM3-01B/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**；公共接口契约；evidence/archive/**、tasks/completed/**
- 依赖/构建配置；其他测试；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go vet ./internal/anchor/ ./internal/chain/
cd apps/cloud-workers-go && go test ./internal/chain/ -run 'TestGetTransactionReceiptParsesTo' -count=1
cd apps/cloud-workers-go && go test ./internal/anchor/ -run 'TestHasLogFrom|TestCheckAnchorFinalityGuard' -count=1
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对 receipt logs 解析真实（mock 含 logs）；无日志 → EXPECTED_EVENT_MISSING fail-closed；
无 mock 跳过。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
