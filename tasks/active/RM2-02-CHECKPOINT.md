# TASK: RM2-02 KeyStateCheckpoint Real-Chain Settlement（收敛窄任务 · 2026-08-13 用户裁决）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED（合约/客户端/部署脚本/迁移已实现） |
| validation_status | **DEPLOYED + SMOKE PASS（2026-08-14）** |
| integration_status | **COMMITTED（部署到 canonical chainId=20261209）** |
| acceptance_status | NOT_REVIEWED |
| final_status | **DEPLOYED（Propose→Finalize→Query 真实链上 PASS，见 evidence/current/RM2-DEPLOY15/）；WIRED 待业务接线验收** |
| cr | RM2-ADR-001 + RM2_P2_SCOPE_DECISIONS（D/E）+ 2026-08-13 用户三档方案 Wave A + 2026-08-14 统一部署 |
| 能力切片 | control-plane/checkpoint |

## 2026-08-14 部署结果（BLOCKED 已解除）

- 前次 BLOCKED 根因：旧链数据卷 genesis alloc 未生效（状态树空）→ **已通过重启链 + 删除旧数据卷解决**（当前链应用完整 genesis alloc）
- **KeyStateCheckpointRegistry 已部署**：0x8c07e99293d19618125e254ea3e13d55fb7ad72e（block=61）
- **CHECKPOINT_WRITER_ROLE 已授予** deployer（0x7e42dee4...）
- **Smoke PASS（8/8）**：Propose tx=0xb9a526... block=0xb2 → Finalize tx=0x7ef596... block=0xb3 → GetCheckpoint state=FINALIZED seq=1 → IsFinalized=true
- **RPC 变更**：canonical RPC 从 127.0.0.1:8555 改为 **127.0.0.1:8545**（qbft-rpc 容器暴露端口）
- 证据：evidence/current/RM2-DEPLOY15/20260814-101707/

### 验收核对表（11 项）——状态更新

- 当前运行链：p07-besu-validator-1..4（8555 RPC，chainId=20261209，block=45555）
- **eth_getCode 实证：10 个已部署合约地址在该链 codeLen=0** → 当前链 ≠ 08-08 部署 10 合约的链
- 在 8555 直接部署 checkpoint 将产生**孤儿链**（checkpoint 新链、其余 10 合约旧链，论文锚定链断裂）
- **解除条件**：恢复/重建持有 10 合约的同一条链（容器 qbft-rpc:8545 / 宿主 8556 拓扑），或经用户裁决在新链统一重部署 10+1 合约

### 验收核对表（11 项，全部必须 PASS）

```text
1. KeyStateCheckpointRegistry 部署到真实 Besu QBFT（receipt.success=true, block_number>0）
2. contract address 写入 canonical contract registry（configs/chain）
3. deploy receipt.success = true
4. block_number > 0
5. writer role 真实授予（CHECKPOINT_WRITER_ROLE）
6. Go checkpoint client 真实调用（checkpoint_registry.go）
7. propose → finalize → query PASS（链上事件读回）
8. finalized checkpoint 被 OTA / authorization 实际消费（ota_permit_gate B3 路径）
9. unfinalized / disputed checkpoint → DENY/BLOCK（fail-closed）
10. restart 后仍可查询（持久化）
11. evidence + independent audit
```

## 基础提交

BASE_COMMIT = <RM2-01 合并后冻结>

## 任务目标（RM2-D2 §11-13；P2 决策 D/E）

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
