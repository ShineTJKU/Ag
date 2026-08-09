# RM2-01 ControlStatePort production callers (生产调用链)

> part of evidence/rm2/rm2-01/20260809-234020
> 结论严格限定为 RM2-01 范围：KERI verifier + ControlStatePort + MySQL 持久化。
> 与 RM2-02 边界：把 ControlStatePort 作为 AuthorizeTyped 第 2 步硬门禁接入，属
> RM2-02（RM2-02-CHECKPOINT 卡明确"ControlState DB + KeyStateCheckpoint + 合约"后接线），
> 本卡不越界。

## 生产链（非 test-only）

```
Gateway / controller（生成受控真实 KERI 事件）
   │  对 (aid, event, signatures, receipts) 做真实 Ed25519 签名
   ▼
ControlEvent
   │
   ▼
Adaper.VerifyEvent(ctx, event)          apps/cloud-workers-go/internal/controlstate/adapter.go
   │
   ├─► VerifierClient.VerifyEvent(ctx)   verifier_client.go   -- HTTP POST /v1/events/verify
   │        │  REAL keri 验证（keripy 1.3.6，容器 aegisdrive-keri-verifier:latest）
   │        │  eventing.SerderKERI(verify=True) + eventing.validateSigs(ed25519, threshold kt)
   │        │  next-commitment 链校验 + 本地 witness/receipt profile（Decision C）
   │        ▼  仅信任 valid=true 硬门禁
   │    VerifiedControlEvent{ilk, keys, key_digest, next_commitment, witness_state_digest}
   │
   └─► SQLControlStateStore.UpsertEvents  sql_store.go   -- 单事务写 control_events + control_states
            control_events  UNIQUE(aid, sequence_number, event_digest)；冲突 digest → ErrControlForked
            control_states  projection 刷新（current_key_digest / next_key_commitment / witness_state_digest / status）

Adaper.Resolve(ctx, subjectID)          adapter.go   -- 读 control_states projection；缺失 → 错误（fail-closed）
   │
   ▼
ControlState{status: ACTIVE/FORKED/DISPUTED/...}
   │   (§196) AuthorizeTyped 必须见 ACTIVE 才继续；FORKED/DISPUTED/RECOVERY_REQUIRED → FREEZE
   ▼
（RM2-02 接线点，本卡不实现）
```

## 关键信任边界 / 攻击面（fail-closed）

1. **唯一 KERI 事实源**：keri-verifier（keripy）是协议真相；Go 侧只消费 valid=true，
   从不自己算 KERI 签名/摘要（不重复实现 crypto）。任何"verifier 不可用"→ 上层 BLOCKED，
   绝不 default-ALLOW。
2. **witness 本地 profile（Decision C）**：receipt 必须是真实 `rct` 消息 +
   指定 witness 公钥的 Ed25519 签名；`eventing.receipt(pre, sn, said)` 复现被签消息，
   `eventing.validateSigs` 验 witness 签名；digest 必须等于事件 SAID。无公网 witness 网络。
3. **FORK 可检测**：同 (aid, seq) 不同 digest → 引擎抛 CONTROL_FORKED；
   DB UNIQUE 键兜底（control_events 两行并存 fork 记录），Adapter 将 control_states 置 FORKED；
   FORKED → 上层 FREEZE（§196）。
4. **缺省 fail-closed**：control_states 无行（sql.ErrNoRows）→ Resolve 错误而非臆造 ACTIVE；
   未验证事件绝不持久化。
5. **忠实持久化**：control_events 不写空占位；ilk/key_digest/keys_json/next_commitment_json/
   witness_state_digest 均来自 verifier 真结果（修复 run #22 原始 sql_store 空写缺陷）。

## 权威验收（authoritative gates）

- pytest（keri 容器内，15/15）：Inception/Rotation/Fork/Recovery/next-commitment + 4× witness/receipt
- live_smoke（真实 HTTP，17/17）：INCEPTION→ACTIVE / ROTATION seq1 new-key-ALLOW old-key-DENY /
  FORK→FORKED / RECOVERY→seq2 ACTIVE / WRONG-SIG reject / UNKNOWN-AID 404
- go test ./internal/controlstate/...（unit 3/3）
- TestUp80RealDB 真实 MySQL（44s，full chain 1..85 + DDL + UNIQUE 幂等 + fork 双记录 + 重跑幂等）
- TestControlStateSQLStore 真实 MySQL（idempotent replay / ErrControlForked / MarkForked FORKED /
  未知 subject fail-closed）
- TestControlStateAdapter 真实生产链（HTTP→keripy→MySQL→Resolve，忠实 key 持久化；未知 subject fail-closed）
- tools/e2e_keri_control_test.py（PASS=12 FAIL=0；含 witness/receipt http profile）
