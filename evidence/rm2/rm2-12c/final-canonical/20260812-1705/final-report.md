# RM2-12C FINAL REPORT — Diversity-aware Settlement（canonical 重基线后）

> 日期: 2026-08-12 | 分支: feature/rm2-12c-v2x-diversity-settlement（canonical，BASE=59b1eb8 = 12A ACCEPTED head）
> 结论: **IMPLEMENTED ON CANONICAL BASE / VALIDATED（12C e2e 11/0 + 全链回归全绿）—— 待独立终审**

## 提交链（canonical 重基线后）

| Commit | 内容 |
|--------|------|
| 4a60a3c | cherry-pick 候选链（up97 + 事件状态机 + Hard Gate 决策核心）——重验证 |
| 52c11e9 | cherry-pick 候选链（Witness + 六维域 + B0-B5/PDAF）——重验证 |
| e776f51 | cherry-pick 候选链（e2e driver + 集成）——重验证 |
| **da65d43** | **TECHNICAL CLOSURE（D1 production wiring + D2 true quorum + D3 root 集成 + CASE-1..10）** |

## D1 — production wiring（HARD BLOCKER 已解除）

- `AuthenticityGateChain`（authenticity_gates.go）= 12B→12A→12C 链的**真实生产 caller**，接入 `evaluateTrustInTx`（worker.go）
- 链：V2X ingest → evaluateTrustInTx → root 解析（12B 只读）→ LocationIntegrityProvider（12A）→ ApplyIntegrityGate → event_state + trust factor **同事务持久化**
- fail-closed：chain 错误 propagate；legacy 无位置数据显式处理（FR-14，NO_LOCATION_DATA）；hard gate deny 覆盖 decision=DENY；nil 依赖 fail fast
- **CASE-10 集成证据**（真实 DB）：processEvent → chain → `event_state=TENTATIVE` 持久化 + LOCATION_INTEGRITY factor 行

## D2 — 六维 failure-domain quorum（HARD BLOCKER 已解除）

- `SettleEventV2`：union-find 两两 `SourcesSeparated`（六维），非 key/root 计数
- UNKNOWN→NOT DISTINCT；同 root / 同 admin / 同 sensor_root → 合并单域
- **反例强制**：ROOT-A/ADMIN-X + ROOT-B/ADMIN-X = 1 域（TENTATIVE，不确认）
- legacy `SettleEvent` 保留兼容（新代码必须用 V2）

## D3 — Physical Root 集成

- UNRESOLVED → auxiliary（weight 0.25、TENTATIVE）；SUSPENDED → DENY；同根塌缩 ≤1 单位

## 对抗用例（CASE-1..10 全过）

同根多伪名塌缩 / 异根同 admin / 异根同 sensor / UNKNOWN 非 distinct / UNRESOLVED 仅辅助 / UNTRUSTED 不确认高影响 / 高信誉不覆盖硬门 / 同域共谋见证不构成多样性 / 轮换后根仍 SUSPENDED / 生产 caller 真实持久化。

## 验收（canonical，真实 DB 33308 + 活栈 8556）

```
12C e2e（含 CASE-1..10 + wiring 双证）= PASS=11 FAIL=0
全链回归：12A 9/0 | physical_root 9/0 | pseudonym 12/0 | feedback 5/0 |
          propagation 7/0 | projection 9/0 | v2x_chain 15/0
B0-B5 ablation（1×16×16）：B0..B3 counted=256 PDAF=256 → B4/B5 counted=1 PDAF=1.0
  16→1 为 hypothesis；实验数据 TBD（R-Q3/Q4 纪律，未预填结果）
impact-bounded 语义表（FR-10）：UNVERIFIED 无影响 / TENTATIVE 微调 / CORROBORATED 可见 / CONFIRMED 重大绕行 / DISPUTED 忽略
```

## 状态

RM2-12C = IMPLEMENTATION COMPLETE（canonical）/ VALIDATED（12C e2e 11/0 + 全链回归）/ **独立终审待执行**。
