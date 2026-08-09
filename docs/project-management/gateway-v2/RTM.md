# Gateway V2 Requirements Traceability Matrix

## 核心需求

| Req ID | 需求 | 设计章节 | 任务 | 验收类型 | 证据目标 |
|--------|------|----------|------|----------|----------|
| GW-REQ-001 | 所有业务操作使用 canonical SignedOperationEnvelope | Design §3/5 | 013/014 | contract/security | TASK-014 envelope vectors |
| GW-REQ-002 | ECDSA P-256 low-S、time window、nonce replay fail-closed | Design §3/11 | 013/014 | negative | tamper/high-S/replay logs |
| GW-REQ-003 | KERI ACTIVE/ROTATION/FORK/RECOVERY 影响授权 | Design §3/5 | 014 | E2E | KERI state transitions |
| GW-REQ-004 | 固定 hard-gate 顺序且 Trust/Risk 不覆盖失败 | Design §1/5 | 014 | unit/integration | gate ordering matrix |
| GW-REQ-005 | AuthorityPermit 绑定 operation/seq/binding/epoch/expiry | Design §3 | 014 | contract/negative | permit tamper/stale tests |
| GW-REQ-006 | Authority/KERI 不可用时 BLOCKED，无默认 ALLOW | Design §1/11 | 013/014 | dependency failure | readiness/decision logs |
| GW-REQ-007 | OTA Gate A/B/C 均生产可达 | Design §6 | 015 | integration/E2E | gate caller trace |
| GW-REQ-008 | OTA 验证 CEK unwrap、AEAD、chunk/package/plaintext hash | Design §6 | 015 | negative/E2E | crypto/hash evidence |
| GW-REQ-009 | OTA A/B slot、activation、rollback、attestation 真实 | Design §6 | 015 | E2E/crash | slot snapshots |
| GW-REQ-010 | permit 后 revoke 与 accept 后 revoke 均 DENY | Design §6/12 | 015 | attack | two race traces |
| GW-REQ-011 | DK 在线 lease 绑定 owner/device/vehicle/gateway/action | Design §7 | 016 | integration | online unlock trace |
| GW-REQ-012 | DK 离线 lease/use-slot 有 TTL、counter、次数与动作边界 | Design §7 | 016 | negative/crash | offline state DB |
| GW-REQ-013 | DK 双回执冲突进入 DISPUTED，不自动成功 | Design §7 | 016/018 | E2E | reconcile/settlement trace |
| GW-REQ-014 | lease FROZEN 后下一次 unlock DENY | Design §7/9 | 016/018 | feedback E2E | before/after auth |
| GW-REQ-015 | V2X 使用 pseudonym allocation/epoch/counter | Design §8 | 017 | integration | allocation vectors |
| GW-REQ-016 | 单源只能 candidate，多源必须独立验签去重 | Design §8 | 017 | negative/E2E | observation rows |
| GW-REQ-017 | 调用者不能自报 sender_trusted/support_count | Design §8 | 017 | attack | forged quorum test |
| GW-REQ-018 | V2X trust transition 改变下一次权重 | Design §8/9 | 017/018 | feedback E2E | trust epochs |
| GW-REQ-019 | Evidence 本地先持久化、hash-chain、outbox 幂等 | Design §9 | 018 | crash/retry | journal/outbox snapshots |
| GW-REQ-020 | ANCHORED 必须验证 receipt/block/chain/contract/event/root/finality | Design §9 | 018 | negative/E2E | chain verification bundle |
| GW-REQ-021 | Settlement/Transition 重复消费 ALREADY_APPLIED | Design §9 | 018 | crash/idempotency | epoch before/after |
| GW-REQ-022 | operation_id 串联授权、执行、证据、终局、反馈 | Design §5/9/10 | 013..020 | system | audit bundle |
| GW-REQ-023 | AAOS 仅访问 Gateway，不直写 Cloud/Simulator | Design §10/11 | 019 | architecture/contract | network/caller audit |
| GW-REQ-024 | VHAL 提供标准车辆属性，专属安全状态来自 Gateway | Design §10 | 019 | emulator | screenshots + property trace |
| GW-REQ-025 | 行驶限制与驻车实验界面符合 AAOS UX 约束 | Design §10 | 019 | UI/emulator | drive/park evidence |
| GW-REQ-026 | UI 不推断 COMPLETED/ANCHORED/SETTLED | Design §3/10 | 019/020 | negative/UI audit | stale/partial screenshots |
| GW-REQ-027 | Gateway 崩溃恢复不重复执行 | Design §4/5/12 | 013/015/016/018/020 | crash matrix | restart logs |
| GW-REQ-028 | fresh clone 可构建、配置可复现、无秘密提交 | Design §11/12 | 020 | release/security | clean clone bundle |

## 追溯完整性规则

- 新需求没有 Req ID 不得进入任务。
- Req 没有任务、测试或证据目标时标记 GAP，不能进入实现。
- 任务验收后只更新“证据目标”的实际路径，不把需求行直接改为 PASS。
- 删除/改变需求必须通过 CR/ADR，并保留 superseded 记录。
