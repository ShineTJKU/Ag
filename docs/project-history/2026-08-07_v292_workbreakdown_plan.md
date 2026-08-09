# AegisTrust V2.9.2 实现收敛与生产闭环 — 工作包拆解 v1.0（执行版）

> 依据：`AegisTrust_连续控制多域权能可信操作结算与区块链审计_V2.9.2_实现收敛与生产闭环修订版.md`
> （SHA-256 a3ff4bc4…，10550 行）§96/§97/§98/§100/§101 + 函数级验收 degradation-list（DEG-1/2）
> 原则（V2.9.2 规范优先级 #11-15）：不再新增权威对象；生产代码必须 Port/Adapter 调规范库；
> MySQL 只是查询投影非权威源；Requirement 只有真实完成才 SATISFIED；operation_id 贯穿。

## 依赖链

```text
WP-WIRING → audit-WIRING → WP-PROJECTION → audit-PROJECTION
→ WP-FEEDBACK → audit-FEEDBACK → WP-OTA-E2E → audit-OTA-E2E
→ G-V292-E2E（integrator 独立复现）
```

## 卡清单（9 张）

| 卡 | 名称 | 角色 | 依据 | 验收（Gate 标准） |
|---|---|---|---|---|
| WP-WIRING | AuthorityRuntime 生产接线（G3） | backend-dev | §96.1/§100.1/§101.1 G3-WIRING + 规范 #11 | 每个 P0 规范包有生产调用点；关键 worker 不再复制语义；shadow compare 迁移 |
| audit-WIRING | WIRING 审计 | auditor | 方案 B | 重跑测试 + 调用图核查 |
| WP-PROJECTION | 链事件投影（G4） | chain-dev | §96.2 + G4-PROJECTION | projector 真实运行；重放权威事件完整重建；删投影库后可恢复 |
| audit-PROJECTION | PROJECTION 审计 | auditor | 方案 B | 重跑 + 重建验证 |
| WP-FEEDBACK | Settlement 反向治理（G6） | chain-dev | §98 + G6-FEEDBACK | Case A 真实闭环（OTA 冲突→SUSPEND→新 CapabilityEpoch）；SATISFIED 语义 |
| audit-FEEDBACK | FEEDBACK 审计 | auditor | 方案 B | 重跑 + 状态真实变化核对 |
| WP-OTA-E2E | OTA 端到端（G7 优先） | backend-dev | §100.1 + G7-E2E | 1 正常 + 2 攻击路径 + real-DB + 真实链/归档 + operation_id 重建 AuditBundle |
| audit-OTA-E2E | OTA-E2E 审计 | auditor | 方案 B | 独立复现 |
| G-V292-E2E | 全链独立复现 | integrator | §101.1 | 全部 Gate 产物 + 独立重跑 |

## 关键规范锚（worker 必读）

- **AuthorityRuntime**（§96.1/§100.1）：Cloud API/Worker → AuthorityRuntime → 规范库（identityfoundation/legitimacy/otaupgrade/evidencev29…）；禁止 worker 复刻 EvaluateTrust/reputationLevel 等（DEG-1 消除，shadow compare 迁移）
- **Projector**（§96.2）：Besu Finalized Event → Chain Event Ingestor → Idempotent Event Inbox → Domain Projector（7 个）→ MySQL Read Model；幂等键 = chain_id/contract_address/tx_hash/log_index/event_signature；DELETE→replay→byte/row 等价重建；无法重建则 G4 不 PASS
- **GovernedOperationEnvelope**（§97）：非权威审计关联对象；operation_id 贯穿 API/worker/Evidence/Settlement/审计导出；禁授权 A 执行 B 证据挂 C
- **TransitionCoordinator**（§98）：SETTLED → Requirement → Coordinator → Authority Command → 新状态真实形成 → Re-verify → TransitionEvidence → Requirement.SATISFIED；Requirement 不 SATISFIED 前不得宣称状态已变化
- **OTA 第一优先级**（§100.1）：保留 AES-GCM/ECDH 数据面；规范库负责"谁有权/何时复核/怎样结算/怎样反馈"；首攻闭环 = Gateway Binding 替换 → O24 复核 DENY → Evidence → Settlement → 旧 Binding 受限 → 新 Binding 治理后重申请
- **状态语义**：IMPLEMENTED+TESTED-LIBRARY / PRODUCTION-WIRED / REAL-DB-VERIFIED / REAL-CHAIN-VERIFIED-ARCHIVED / PROJECTION-GAP / NOT_USED(PRODUCTION)；禁止把库级 PASS 写成生产可用
