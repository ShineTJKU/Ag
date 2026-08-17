# 14 — FORBIDDEN REDEFINITION MATRIX（禁止重定义矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

对每个受保护事实：记录哪些角色 MUST NOT redefine（frontend / CPDL / handler / worker / DB default / test fixture / fallback constant）；
无正式权威源 → 写 **NOT YET FROZEN**，禁止假装已冻结。证据来源：DIRECT / ARCHIVED-20260815 / UNKNOWN。

| FACT | CURRENT AUTHORITY SOURCE | frontend | CPDL | handler | worker | DB default | test fixture | fallback constant | 当前违规 | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|
| Effective Authority | KERI 上游（UPSTREAM；NOT YET FROZEN 于后端） | 禁 | 禁 | 禁 | 禁 | 禁 | 禁 | 禁 | 后端投影可误标 AUTHORITATIVE（VEH-F10） | DIRECT：CR-009 §1.2；ARCHIVED VEH-F10 |
| Evidence ANCHORED | evidence_integrity_contract（T1 拟冻结；**NOT YET FROZEN**——定义 vs 实现冲突） | 禁 | 禁 | 禁 | **禁（worker 现违规：无守卫提升）** | 禁 | 禁 | 禁 | anchor-worker receipt 0x1+block>0 即 ANCHORED（EV-01） | ARCHIVED EV-01 |
| Vehicle Registration | 无 BINDING（CR-013 拟 T4；**NOT YET FROZEN**） | 禁 | 禁 | **禁（现违规：强制 ACTIVE）** | 禁 | **禁（DDL DEFAULT 'ACTIVE' 陷阱）** | 禁 | 禁 | 绑定非 ACTIVE 仍置 ACTIVE（VEH-F02/F08） | ARCHIVED VEH-F02/F08 |
| Gateway Binding | 无（T4 拟；NOT YET FROZEN） | 禁 | 禁 | 禁（现不一致：console 只显示 ACTIVE） | 禁 | 禁 | 禁 | 禁 | 非 ACTIVE 绑定不可见（VEH-F03） | ARCHIVED VEH-F03 |
| OTA Campaign State | 无（CR-014 拟 T5；**NOT YET FROZEN**） | 禁 | 禁 | **禁（现违规：双 handler 双词汇）** | 禁 | 禁 | 禁 | 禁 | STARTED/RUNNING 冲突（OTA-F04） | ARCHIVED OTA-F04 |
| Operation State | 无（NOT YET FROZEN） | 禁 | 禁 | 部分（各域写入口） | 部分（worker 未部署） | 禁 | 禁 | 禁 | 终态不可达（WG-01） | ARCHIVED WG-01 |
| Settlement State | 无（NOT YET FROZEN） | 禁 | 禁 | 禁 | 禁（worker 不存在） | 禁 | 禁 | 禁 | 无实现 | ARCHIVED WG-01 |
| Capability Epoch | KERI 上游（UPSTREAM；NOT YET FROZEN） | 禁 | 禁 | 禁 | 禁 | 禁 | 禁 | 禁 | 无 | DIRECT：CR-009 §1.2 |
| Evidence Hash（prev/payload/event） | evidence_integrity_contract（T2 拟；NOT YET FROZEN） | 禁 | 禁 | **禁（声誉路径空 payload_hash）** | **禁（ingest 信任发送者）** | 禁 | 禁 | **禁（EV-06 64 零占位）** | V2X-F06/EV-03/EV-06 | ARCHIVED EV-03/V2X-F06/EV-06 |
| Canonical Writer | 无（CR-011 拟 T2；**NOT YET FROZEN**） | 禁 | 禁 | 禁（现三写者） | 禁（现三写者） | 禁 | 禁 | 禁 | EV-03 三写者 | ARCHIVED EV-03 |
| Failure Result（mutation 结果） | 无（CR-015 拟 T6；**NOT YET FROZEN**） | 禁 | 禁 | **禁（现违规：200 no-op/吞错）** | **禁（现违规：吞错）** | 禁 | 禁 | 禁 | DK-F8/V2X-F07/OTA-F08/EV-08 | ARCHIVED DK-F8/V2X-F07/OTA-F08/EV-08 |
| chain_confirmed / chain_connected | 无（T1/T3 拟；NOT YET FROZEN） | 禁 | 禁 | **禁（现违规：硬编码 true）** | 禁 | 禁 | 禁 | 禁 | DK-F2/EV-04 | ARCHIVED DK-F2/EV-04 |
| KERI VERIFIED | KERI 上游（UPSTREAM） | 禁 | 禁 | **禁（relay 可 fail-closed）** | 禁 | 禁 | 禁 | 禁 | 无（relay fail-closed PASS） | ARCHIVED |

## 关键结论

- 受保护事实共 13 项：**0 项已正式冻结**（全部 NOT YET FROZEN 或 UPSTREAM_OWNED）——本轮禁止假装已冻结。
- 当前违规集中在：handler（强制 ACTIVE、双状态机、硬编码 true）、worker（伪 ANCHORED、吞错、占位 hash）、DB default（ACTIVE 陷阱）、test/fallback（无直接违规证据 → UNKNOWN）。
- frontend/CPDL 无直接重定义事实（前端展示性违规另见 ARCHIVED FS-01/FS-06：假成功 toast、store 数据冒充 CPDL）。

## COUNT SUMMARY

```text
FORBIDDEN_FACT_COUNT = 13
NOT_YET_FROZEN_COUNT = 11
UPSTREAM_OWNED_COUNT = 2（Effective Authority、Capability Epoch）
REDEFINITION_VIOLATION_COUNT = 8（handler 4、worker 5、DB default 1，去重后）
FRONTEND_VIOLATION_COUNT = 2（ARCHIVED FS-01/FS-06，展示层）
```
