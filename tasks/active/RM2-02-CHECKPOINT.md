# TASK: RM2-02 KeyStateCheckpoint（DB + canonical digest + QBFT 合约锚定）（CORE DESIGN WORK）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2-ADR-001 + RM2_P2_SCOPE_DECISIONS（D/E） |
| 能力切片 | control-plane/checkpoint |
| base_commit | <RM2-01 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-01 合并后冻结>

## 任务目标（RM2-D2 §11-13；P2 决策 D/E）

**结论上限: `KEY STATE CHECKPOINT = QBFT FINALIZED`（真实上链，非仅 MySQL）**

### 决策冻结
- **D**：上链，必须做 `KeyStateCheckpointRegistry` 合约 + 真实 QBFT 锚定
- **E**：本卡在 RM2-01（KERI）之后严格顺序执行

### 必须实现（RM2-D2 §11-13）
```text
key_state_checkpoints 表：
  checkpoint_id BINARY(32) / subject_id / aid / sequence_number / event_digest /
  previous_event_digest / current_control_key_hash / next_control_key_commitment /
  identity_epoch / approval_evidence_root / policy_version / state_digest / status /
  chain_id / tx_hash / block_number / created_at / verified_at / finalized_at
status: PROPOSED / VERIFIED / FINALIZED / DISPUTED / SUPERSEDED

state_digest = canonical SHA256（protocol_version || subject_id || aid || sequence_number ||
  event_digest || current_control_key_hash || next_control_key_commitment || identity_epoch ||
  approval_evidence_root || policy_version）——统一 canonical encoding（packages/canonical）

KeyStateCheckpointRegistry.sol：
  链上只存 checkpointId / subjectHash / sequenceNumber / stateDigest / evidenceRoot /
  policyVersionHash / status
  事件: CheckpointProposed / CheckpointFinalized / CheckpointDisputed / CheckpointSuperseded
  完整 KEL 不上链
```
生产链：
```text
KEL → verify(keripy) → VerifiedControlState → KeyStateCheckpoint → QBFT Finalized
业务授权同时满足: KERI current state valid AND governance checkpoint/state acceptable
```

## 允许修改

```text
contracts/**（KeyStateCheckpointRegistry.sol + 部署脚本）
deploy/contracts/**（部署 manifest 更新）
apps/cloud-workers-go/internal/controlstate/**（checkpoint 生产写/读）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 key_state_checkpoints migration）
apps/cloud-api-go/internal/infrastructure/besu/**（合约 client/verify）
tools/e2e_checkpoint_chain_test.py（新增验收脚本）
evidence/rm2/rm2-02/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）
KERI verifier（RM2-01 范围，不重复）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/controlstate/... -count=1
cd apps/cloud-api-go && go build ./...
cd C:\Users\29170\Desktop\AegisDrive
# 合约部署到真实 QBFT（4 验证者 8555）
python tools/deploy_checkpoint_contract.py 2>&1 | tee evidence/rm2/rm2-02/<ts>/chain.txt
# E2E：Checkpoint PROPOSED → VERIFIED → QBFT FINALIZED → 链上事件 → MySQL 一致
python tools/e2e_checkpoint_chain_test.py   # 全 PASS（含: 链上事件读回、state_digest 独立重算、
                                            # DISPUTED/SUPERSEDED 路径、完整 KEL 不上链断言）
# 回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-02/<ts>/：git/build/tests/chain.txt（部署 tx/block/receipt）/
  state-digest.txt（独立重算 MATCH）/ e2e.txt / db.txt（checkpoint 状态机）/
  production-callers.md（checkpoint 生产读写调用链）/ final-report.md / manifest.sha256

## 提交条件

- 全 PASS + QBFT FINALIZED 实证 + state_digest 独立验证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：合约部署在真实 QBFT；链上事件可读回；state_digest 用第二种实现独立重算；
KEL 未整体上链；checkpoint 有生产读写链（非 test-only）。

## 停止条件

max_remediation_rounds = 2。
