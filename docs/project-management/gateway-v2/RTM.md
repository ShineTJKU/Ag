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
| GW-REQ-029 | Cockpit 使用统一页面状态并显示来源、观测时间和新鲜度 | AAOS UI Design §3/5/7 | 026/027/029 | unit/UI/runtime | state matrix + screenshots |
| GW-REQ-030 | 交互许可取 CarUxRestrictions、VHAL parked、Gateway interactive、fresh 的最严格合取 | AAOS UI Design §4; Runtime §4 | 028/030 | unit/emulator/negative | policy table + VHAL/UX trace |
| GW-REQ-031 | Presentation schema 不支持、非法时间或缺 receipt 时 fail-closed | Runtime §3/4/7 | 025/027/030 | contract/negative | golden vectors + UI evidence |
| GW-REQ-032 | Home/Timeline/OTA/DK/V2X/Lab/Diagnostics 覆盖完整演示信息架构 | AAOS UI Design §3 | 026/029 | UI/instrumentation | navigation + page screenshots |
| GW-REQ-033 | Safety Lab 仅 demo profile + 驻车 + UX allow + Gateway allow + fresh 可用 | AAOS UI Design §3.7/4 | 025/028/029/030 | security/runtime | allow/deny matrix |
| GW-REQ-034 | compact/standard/wide、touch/rotary、中英文与无障碍可验证 | AAOS UI Design §6 | 026/029/030 | UI/accessibility | device profiles + audit |
| GW-REQ-035 | AAOS 进程不持有 Cloud token、Authority signer、CEK 或执行器凭据 | Runtime §6 | 025/027/030 | security/caller audit | config/secret/network scan |
| GW-REQ-036 | 最终展示证据使用真实 Gateway、AVD/设备和可审计 VHAL 输入，不以 mock 截图验收 | Runtime §8 | 030 | system/runtime | full evidence manifest |
| GW-REQ-037 | 首个真实增量只消费当前 Gateway snapshot，不以缺失 v2 字段阻塞或补造业务事实 | Live Plan §1/3 | 027/031 | contract/UI | current-schema vectors + live GET |
| GW-REQ-038 | Android parser 对 source/observed_at/connectivity/receipt 非法值 fail-closed | Live Plan §3.1/3.2 | 027 | unit/negative/runtime | parser vectors + state trace |
| GW-REQ-039 | 请求失败后历史快照立即降级，不回退 Preview 成功数据 | Live Plan §3.2/3.4 | 027/030 | negative/UI | timeout/offline/recovery screenshots |
| GW-REQ-040 | release 无受信 endpoint 时进入 NoEndpoint，禁止 localhost/Cloud/Simulator fallback | Live Plan §3.3 | 025/027/030 | security/runtime | config/network/source audit |
| GW-REQ-041 | VHAL 属性 Unknown 不以 0/P/关闭等安全值填充 | Live Plan §4.1 | 028/030 | unit/emulator | unavailable/error/permission trace |
| GW-REQ-042 | Gateway、VHAL、CarUx 任一拒绝/未知/冲突都禁止交互 | Live Plan §4.3/4.4 | 028/030 | policy/negative | cross-source truth table |
| GW-REQ-043 | VHAL/CarUx 验收必须使用指定 AVD/设备真实注入，不以 fake adapter 接受 | Live Plan §4.5 | 028/030 | runtime/audit | image/property/injection bundle |

## 追溯完整性规则

- 新需求没有 Req ID 不得进入任务。
- Req 没有任务、测试或证据目标时标记 GAP，不能进入实现。
- 任务验收后只更新“证据目标”的实际路径，不把需求行直接改为 PASS。
- 删除/改变需求必须通过 CR/ADR，并保留 superseded 记录。
