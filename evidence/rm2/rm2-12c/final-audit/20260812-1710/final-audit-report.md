# RM2-V2X-AUTHENTICITY-CLOSURE — FINAL INDEPENDENT AUDIT

> 日期: 2026-08-12 | 角色: 独立终审（只读核验；未修改任何代码）
> 审计范围: 12A branch 59b1eb8 + 12B branch 2f2d8d9 + 12C canonical branch 80ebd7d
> 结论: **13 问全 PASS → FINAL VERDICT = PASS → RM2-12A / RM2-12B / RM2-12C 全部 ACCEPTED**

## 13 问核验

| # | 审计问 | 裁决 | 证据 |
|---|--------|------|------|
| 1 | 12A 是否真正 independent-oracle validated？ | **PASS** | A1-A9 独立重审（final-audit-rework 59b1eb8）：DeadReckoningOracle 独立算法零引用被测函数；7 金标向量手工标注；oracle 曾抓出自身真 bug；fresh 全链复现 |
| 2 | 12B env closure 是否真实？ | **PASS** | env-closure 9c34dac（RESULT PASS=15 FAIL=0 + ANCHORED 明细）+ Phase E fresh 复现 v2x_chain **15/0** + 其余 5 项全绿 |
| 3 | 12C 是否基于 canonical accepted BASE？ | **PASS** | BASE=59b1eb8（12A ACCEPTED head，direct parent dce903d，dirty=0）；候选链 cherry-pick 后每项重验证；旧 out-of-order worktree 移除、候选分支保留 -candidate |
| 4 | production wiring 是否存在真实 caller？ | **PASS** | `evaluateTrustInTx` 内调用 `AuthenticityGateChain.Evaluate`（worker.go）；CASE-10 集成：processEvent→chain→event_state=TENTATIVE 持久化 + LOCATION_INTEGRITY factor 行（真实 DB） |
| 5 | SettleEvent 是否真正使用 failure-domain diversity？ | **PASS** | `SettleEventV2`：union-find + 两两 `SourcesSeparated`（六维）；CASE-2 反例（ROOT-A/ADMIN-X + ROOT-B/ADMIN-X = 1 域） |
| 6 | UNKNOWN 是否仍 fail-closed？ | **PASS** | CASE-4（UNKNOWN 非 distinct）；HardGateChain UNRESOLVED→DROP；chain UNRESOLVED→auxiliary（0.25/TENTATIVE） |
| 7 | same-root / same-domain 是否不能刷 quorum？ | **PASS** | CASE-1（同根 3 伪名 1 域）/ CASE-2（同 admin）/ CASE-3（同 sensor）/ CASE-8（8 共谋 1 域） |
| 8 | Witness count 是否与 independence 分离？ | **PASS** | CASE-8 + WitnessClass 契约（signature 要求、simulated 标注）；witness 计数不构成多样性 |
| 9 | Hard Gate 是否始终先于 Soft Evidence？ | **PASS** | HardGateChain 严格顺序（Credential→Location→Root→Replay/Revoke）；SettleEventV2 先过滤硬门再加权；INV-4（高信誉 1.0 不覆盖硬门） |
| 10 | 是否存在 mock/shortcut/bypass？ | **PASS** | 无 mock 生产依赖（chain 构造 nil 依赖 fail fast）；legacy 显式 NO_LOCATION_DATA 路径（非静默）；无 skip/弱化 assertion |
| 11 | 是否有未经执行的实验结果被写成结论？ | **PASS** | B0-B5 ConfirmedEvents 单元格 TBD（0 未预填）；PDAF 标注 analytical/synthetic hypothesis；16→1 明确 hypothesis |
| 12 | 是否存在 capability_v2x_epoch 虚假主张？ | **PASS** | 全仓 capability_epoch_records 写入者 grep=0（仅 OTA/DK 腿）；12B/12C 均未声称推进 |
| 13 | Git/evidence 是否可复现？ | **PASS** | 提交链可追溯（12A: eede2b9..59b1eb8；12B: 7ec4679..2f2d8d9；12C: 4a60a3c..80ebd7d）；evidence manifest.sha256 + timestamp；fresh 命令输出归档 |

## 最终状态

```
RM2-12A = ACCEPTED     canonical commit 59b1eb8
RM2-12B = ACCEPTED     canonical commit 2f2d8d9
RM2-12C = ACCEPTED     canonical commit 80ebd7d
```

## 残余（非阻塞，如实记录）

- RM2-G6 攻击注入（T1-T8）未执行 → B0-B5 实验数据保持 TBD（设计如此，非缺口）
- gateway-go vet 网络阻塞 SKIP（modernc.org/sqlite 未缓存；gateway-go 未被本主线修改）
- 导航消费方（impact-bounded 语义表）未实现——FR-10 契约文档化（范围冻结）
