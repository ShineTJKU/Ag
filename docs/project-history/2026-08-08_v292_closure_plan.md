# AegisTrust V2.9.2 生产闭环整改 — 工作流规划（2026-08-08）

> 依据：全量真闭环审计（audit-全量真闭环验收）+ 用户十一节整改方案
> 原则：**脚本即目标验收规格**——凡"会/已经/最终/形成闭环/链上验证/状态反馈"完成态描述，
> 必须能从正式 HTTP/消息入口出发，在非测试代码中追到真实 DB/Besu/Settlement/Transition/新状态，并用同一 operation_id 重建。

## 生产主链（目标）

```
Business Request → Auth Envelope → Identity/Binding/Capability Check → Execution
→ Evidence → Merkle Batch → Besu Finality → Settlement → Transition
→ Authoritative State → Projection → Response/AuditBundle
```

## P0 优先级（用户指定顺序）

| # | 工作包 | 内容 |
|---|---|---|
| P0-1 | operation_id + Envelope | operations 表（主键 operation_id）+ SignedOperationEnvelope 统一协议 + GET /operations/{id} 状态机（REQUESTED→…→COMPLETED）+ 生产 HTTP/worker 贯穿 |
| P0-2 | Settlement Worker | 公共 settlement-feedback-worker：ANCHORED evidence → 收集 → 链上终局验证 → Settlement → provenance → TransitionCoordinator → 原子状态 → transition evidence → terminal state |
| P0-3 | Transition 接线 | TransitionCoordinator 生产调用：真正修改下一次操作读取的状态（CapabilityEpoch/Lease/reputation） |
| P0-4 | State 反馈 Auth | 新状态持久化 + 下一次 Authorization 真实读取（OTA SUSPENDED→下一次 DENY 等） |
| P0-5 | OTA RecheckOnAccept | Gateway Accept 时生产调用 RecheckOnAccept（Grant 后状态可能变化） |
| P0-6 | low-S 修复 | ECDSA P-256 low-S 强制（s<=n/2）+ 9 项测试（LOW_S→ALLOW / HIGH_S→DENY 等） |
| P0-7 | live Besu | 4 验证者 QBFT + eth_getLogs + finality router + revoke 演示（block finalized→event→projector→MySQL→DENY） |
| P0-8 | OTA 真 E2E | 完整链：campaign→auth→grant→accept→Recheck→manifest→chunk→key→install→evidence→anchor→settlement→transition→AuditBundle |
| P0-9 | DK 真 E2E | unlock→envelope→identity→binding→capability/lease→nonce→auth→unlock→evidence→anchor→settlement→反馈→下次受影响 |
| P0-10 | V2X 真 E2E | signed event→identity→replay→candidate→reputation→trusted/rejected→evidence→anchor→settlement→reputation 转换→后续权重变化 |
| P0-11 | AuditBundle 重建 | 从 operation_id 重建完整责任链（GET /operations/{id} 全状态 + 证据链） |
| FINAL | 独立闭环审计 | auditor+integrator：按完成定义六条逐项验收，输出 closed-loop-audit-final.md |

## 完成定义（六条，缺一即 IMPLEMENTED_NOT_WIRED / PARTIAL，禁写 CLOSED）

1. 正式 HTTP/daemon/stream consumer 有生产入口
2. 非 test 代码存在真实调用链
3. 使用真实 MySQL/Besu/Redis（不用 fake 替代）
4. operation_id 从入口贯穿到终局
5. Settlement 能改变下一次 Authorization 实际读取的状态
6. 独立 E2E evidence 可复现

## 公共契约要点

- Settlement 正式生产对象（settlement_id/operation_id/business_domain/subject_id/evidence_root/anchor_tx_hash/anchor_block_number/decision/reason_code/…）
- 无真实 anchor receipt（receipt.success + block_number>0 + finality_confirmed + evidence_root==anchored_root）→ 禁 SETTLED → BLOCKED，不 fallback
- 概念主张："没有用区块链替代数字签名，而是将身份、密钥、绑定、权限和撤销提升为联盟治理的可信授权状态"
- 依赖链：P0-1→P0-2→P0-3→P0-4→P0-5→P0-6→P0-7→P0-8→P0-9→P0-10→P0-11→FINAL（串行，避免并行 worktree 提交竞争）
