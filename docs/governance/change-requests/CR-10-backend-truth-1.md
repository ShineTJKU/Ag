# CR-10 T1 Anchor Finality（锚定最终性契约修订）

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED（待逐项评审授权） |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分） |
| 授权日期 | （待拍板） |
| 关联 | CR-009（AUTHORIZED）· 规范 §4 T1 · 协议 T1 |

## 1. 变更原因

runtime_status_contract §3.4 定义了 ANCHORED 状态语义（tx_hash+block+receipt 0x1），但未规定"合约代码存在性/chain identity/expected event/readback/manifest"前提——EVM 对无代码地址交易同样返回 receipt 0x1，锚定可在零链上持久化下记录 ANCHORED（EV-01）；POST /evidence/anchor 发零地址（EV-02，违反 cloud_api_chain_write_boundary §3）；占位 hash 上链（EV-06）；旧链 proof 无法区分（WG-06）。

## 2. 当前问题

规范 §18 T1 矩阵 10 项 + §4.9 负向 14 项（zero address / no-code / wrong code hash / wrong chainId / wrong manifest / revert / no event / digest mismatch / readback mismatch / old-chain replay / RPC down / tx-only / block-only / wrong event replay）

## 3. 受影响范围

- EV-01：无合约仍 ANCHORED（CONTRACT_MISSING 前提 + DEPLOYMENT）
- EV-02：零地址（CONTRACT_VIOLATION + IMPLEMENTATION_DEFECT）
- EV-06：占位 hash；EV-04 chain_connected 假真值（与 T3 联合）
- WG-06：旧链历史 proof 不可复现

## 4. 不受影响范围

- KERI 工作线（只消费 frozen output）；
- 本 CR 为协议冻结（Wave 0），不实现生产代码；
- 纯实现缺陷（规范 §11 IMPLEMENTATION_DEFECT_ONLY）不在本 CR 定义语义，由 Wave 1 任务包执行。

## 5. 设计决策

AMEND `docs/protocols/runtime_status_contract.md`（§3.4/§8 ANCHORED 前提 + BOUND 澄清 + anchor_status 词汇对齐）；AMEND `docs/security/cloud_api_chain_write_boundary.md`（链身份/合约存在性/事件/readback）；新建 AnchorFinalityProofV1 数据模型（规范 §4.5）

## 6. 公共接口变化

1. Evidence Processing Stage（SEALED/BATCHED）与 Anchor Finality State（NOT_REQUESTED/PENDING/ANCHORED/FAILED/BLOCKED/UNKNOWN）分离（§4.2）
2. ANCHORED 唯一判定 14 条件（§4.3）+ ChainInstanceIdentityV1（§4.4）
3. Canonical writer = anchor/finality service；handler/UI/OTA handler 禁止直写 ANCHORED（§4.6）
4. Failure semantics 表（§4.7）

## 7. 状态机变化

见 §6 与规范对应章节 transition/finality 定义；非法转换返回 STATE_CONFLICT / FAILED / BLOCKED，禁止静默。

## 8. 失败语义

按规范对应章节 failure semantics 表；关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围（Wave 0 仅文档）

ANCHORED 投影必须可回溯 AnchorFinalityProofV1；旧链 proof 标记 HISTORICAL_PROOF/UNVERIFIABLE_ON_CURRENT_CHAIN，不得作为 current finality

## 10. 测试要求（Wave 0 验收）

```text
docs/protocols/runtime_status_contract.md
docs/security/cloud_api_chain_write_boundary.md
（生产代码路径由 Wave 2-B 声明）
```

## 11. 证据要求

```text
evidence/current/CR-10-<TASK>/<timestamp>/
  git_status.txt / git_log.txt / changed_paths.txt
  contract_revision.md            # 契约修订 diff + 版本
  acceptance_matrix.md            # 规范 §18 对应矩阵逐项
  manifest.sha256
```

## 12. 回滚方案

Wave 0 仅改文档，git revert 可回滚；数据迁移遵循 NO_BLIND_REWRITE（规范 §13）。

## 13. 授权状态

NOT AUTHORIZED — 待逐项评审拍板

授权人（收敛 Agent / 人工）签名与日期：____