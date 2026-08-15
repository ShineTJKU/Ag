# TASK: RM3-01 Evidence Anchor Fail-Closed（CARD-01 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-01 = A+，BINDING 矩阵 §2） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15，7 命令 exit=0，3 套测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | f1be0d03（fix）+ 29467f3b（evidence） |
| cr | CR-010（T1 Anchor Finality，SUBMITTED；本任务执行已冻结 CARD-01，不需新 CR） |
| 能力切片 | evidence-chain / onchain-anchor |
| base_commit | 6a991bfa |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 6a991bfa

## 任务目标（可验收）

按 BINDING 矩阵 §2 CARD-01 冻结定义实现 Evidence 锚定 fail-closed：

1. **合约代码守卫（worker canonical 路径）**：`apps/cloud-workers-go/internal/anchor/worker.go` 提升 ANCHORED 前必须验证：
   - 配置的 registry 合约地址非零（`chain.ResolveContractAddress` 结果）
   - 目标地址存在合约代码（`eth_getCode != 0x`）——需在 `apps/cloud-workers-go/internal/chain/client.go` 增加 `GetCode`
   - 回执 `tx.to == 期望合约地址`（TxReceipt 需携带 To 字段）
   - 读取回读校验可用（`VerifyBatchExistsOnChain`/`GetBatchOnChain`）时：digest 绑定一致
   任一不满足 → 不得 ANCHORED；按语义进入 FAILED（带 reason）或保持 ANCHORING/PENDING_RECEIPT 重试，fail-closed。
2. **零地址修复（sync 兼容路径）**：`apps/cloud-api-go/internal/http/handlers/system.go` `sendBesuRawTransaction`
   增加 `to string` 参数并校验非零；`evidence.go` 的 `AnchorEvidence`（DEPRECATED sync 路径）按矩阵
   §3.6「handler 不得直写 ANCHORED」改为 fail-closed：返回明确废弃错误（410/503 + 提示走 worker 锚定），
   不再发送零地址交易。
3. **前最终性语义**：确认 `ANCHOR_PENDING/ANCHORING` 为交易已发送但未达 finality 的合法状态；禁止任何路径
   把「tx 已发」表述为 ANCHORED（铁律 #6）。

## 允许修改

```text
- apps/cloud-workers-go/internal/anchor/worker.go（提升分支守卫）
- apps/cloud-workers-go/internal/chain/client.go（新增 GetCode；TxReceipt.To）
- apps/cloud-workers-go/internal/chain/*.go（仅上述新增所需）
- apps/cloud-api-go/internal/http/handlers/system.go（sendBesuRawTransaction 签名）
- apps/cloud-api-go/internal/http/handlers/evidence.go（AnchorEvidence fail-closed）
- apps/cloud-workers-go/internal/anchor/*_test.go（新增/修改测试）
- apps/cloud-workers-go/internal/chain/*_test.go（新增 GetCode 测试）
- apps/cloud-api-go/internal/http/handlers/*_test.go（evidence anchor 相关测试）
- evidence/current/TASK-RM3-01/（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（BINDING 矩阵本体与治理资产）
- 公共接口/API 契约（本任务仅 fail-closed 废弃 sync 锚定，不改路由签名；如必须改契约 → 停止并补 CR）
- evidence/archive/**、tasks/completed/**
- 依赖版本/构建配置
- 其他测试的参数与超时
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go vet ./internal/anchor/ ./internal/chain/ && go test ./internal/chain/ -run 'TestClientGetCode|TestResolveContractAddress' -count=1
cd apps/cloud-workers-go && go test ./internal/anchor/ -run 'TestPromotionGuard' -count=1        # 新增单元测试
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ && go test ./internal/http/handlers/ -run 'TestAnchorEvidenceFailClosed' -count=1
```
退出码 0 为 PASS；任一非 0 = FAIL。

## 必须产生的证据

- 三组验收命令输出 + 退出码
- changed-paths 清单
- git diff / commit metadata
- manifest.sha256
- 残留检查（无临时进程/端口）

## 提交条件

- 全部验收 PASS → validation_status=VALIDATED，integration_status=COMMITTED，candidate_commit=<sha>
- 任一失败 → validation_status=REJECTED，进入修复轮次（max=2）；第 3 轮仍失败 → 根因报告

## 审计要求

独立重放验收；核对：变更路径在允许范围内；测试与存档一致；无 mock 掩盖（GetCode 失败必须 fail-closed，
禁止用假 code 常量跳过）；manifest 完整。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告（需求/设计/测试/工具）→ 新 CR/ADR。
