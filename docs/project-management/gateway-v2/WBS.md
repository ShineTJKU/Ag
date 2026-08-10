# Gateway V2 Work Breakdown Structure

## WBS 总览

| WBS | 工作包 | 对应任务 | 前置 | 规模 | 当前状态 |
|-----|--------|----------|------|------|----------|
| 0.1 | 项目章程、范围、RTM、RAID、门禁 | TASK-021 | 用户规划指令 | M | COMPLETED / REVIEW_PENDING |
| 0.2 | CR-004/设计评审与授权 | TASK-022 | 0.1 | S | COMMITTED / REVIEW_PENDING |
| 1.0 | 协议与 Gateway 服务骨架 | TASK-013 | 0.2 | L | ACCEPTED (`6a2820b`) |
| 2.0 | AuthorityPermit/KERI/本地复核 | TASK-014 | 1.0 | L | ACCEPTED (`988897c`) |
| 3.0 | OTA 三 Gate | TASK-015 | 2.0 | XL | ACCEPTED (`de0a70d`) |
| 4.0 | Digital Key 在线/离线 lease | TASK-016 | 3.0 | XL | ACCEPTED (`e385d71`) |
| 5.0 | V2X pseudonym/candidate | TASK-017 | 4.0 | XL | ACCEPTED (`fb42230`) |
| 6.0 | Evidence/Anchor/Settlement/Transition | TASK-018 | 5.0 | XL | ACCEPTED (`0cbeea1`) |
| 7.0 | AAOS/VHAL/展示 | TASK-019 | 6.0 | L | ACCEPTED (`70ad164`; APK/lint/build PASS, emulator pending) |
| 8.0 | 系统验收与切换建议 | TASK-020 | 7.0 | L | BLOCKED_FOR_CUTOVER (`70ad164`) |
| 8.1 | Gateway V2 镜像构建完整性 | TASK-023 | 8.0 | S | ACCEPTED (`2732a43`; build PASS) |
| 7.1 | AAOS Cockpit 工程设计与拆分 | TASK-024 | 7.0 | M | ACCEPTED / DESIGN_ONLY (`ee5b620`) |
| 7.2 | UI 技术/协议/权限治理 | TASK-025 | 7.1 | M | BLOCKED |
| 7.3 | UI foundation | TASK-026 | 7.2 | L | ACCEPTED / HOME_SLICE_ONLY (`9640ce0`) |
| 7.4 | 当前 Gateway snapshot 真实接入 | TASK-027 | 7.3, TASK-031 | L | READY_FOR_AUTHORIZATION |
| 7.5 | VHAL/CarUxRestrictions | TASK-028 | 7.2, 7.4 | L | BLOCKED |
| 7.6 | 领域页面 | TASK-029 | 7.4, 7.5 | XL | BLOCKED |
| 7.7 | AAOS runtime acceptance | TASK-030 | 7.6 | L | BLOCKED |
| 7.8 | Snapshot→VHAL/CarUx 实施规划 | TASK-031 | 7.3 | M | ACCEPTED / DESIGN_ONLY (`47ab59e`) |

规模只表示相对复杂度，不表示完成状态：S≤3、M≈5、L≈8、XL≈13 个理想工程日。

## 0. 项目控制

- 0.1.1 建立文档索引与权威关系。
- 0.1.2 冻结范围和成功标准。
- 0.1.3 建立 RTM 和验收门禁。
- 0.1.4 建立 RAID、RACI、周度节奏。
- 0.2.1 CR 技术评审。
- 0.2.2 安全边界评审。
- 0.2.3 依赖/数据/运维评审。
- 0.2.4 人工授权或退回。

## 1. Foundation

- 1.1 authorityprotocol 类型与 canonical vectors。
- 1.2 Gateway 配置、KeyProvider、SQLite migration。
- 1.3 operation 状态机、nonce、idempotency。
- 1.4 live/ready、限流、结构化日志。
- 1.5 Presentation 基础投影。
- 1.6 crash/restart 契约测试。

## 2. Authority/KERI

- 2.1 Cloud AuthorityPermit signer。
- 2.2 Gateway Permit verifier/trust anchor。
- 2.3 key-state sequence 与 capability epoch 真实解析。
- 2.4 Control/Identity/Binding/Eligibility/Capability 固定门禁。
- 2.5 短 TTL authority cache 与过期 BLOCKED。
- 2.6 rotation/fork/recovery/stale/tamper/replay 测试。

## 3. OTA

- 3.1 pre-state 与 Gate A Permit 消费。
- 3.2 manifest/chunk/CEK/AES-GCM/hash。
- 3.3 Gate B accept recheck。
- 3.4 Gate C first irreversible recheck。
- 3.5 inactive slot/write/verify/activate/rollback。
- 3.6 install attestation 与阶段投影。
- 3.7 revoke race、损坏包、断电恢复测试。

## 4. Digital Key

- 4.1 online lease Permit 与车辆上下文复核。
- 4.2 offline lease/use-slot/counter 数据模型。
- 4.3 lock adapter 与 Gateway receipt。
- 4.4 DeviceReceipt/GatewayReceipt reconcile。
- 4.5 replay/rollback/conflict/expiry/frozen 测试。

## 5. V2X

- 5.1 allocation/pseudonym/epoch/counter 验证。
- 5.2 CanonicalV2XIngressMessage 与 adapter 边界。
- 5.3 独立 observation 去重和可信权重。
- 5.4 candidate/confirmed/expired 状态机。
- 5.5 trust transition 回读与下一次权重变化。
- 5.6 forged quorum/replay/rate/location 负向测试。

## 6. Evidence Feedback

- 6.1 canonical evidence 与本地 hash chain。
- 6.2 transactional outbox、重试、幂等 ACK。
- 6.3 anchor receipt 严格验证。
- 6.4 settlement/transition operation 关联。
- 6.5 三域 next authorization 变化。
- 6.6 crash/retry/wrong chain/root/fake receipt 测试。

## 7. AAOS

- 7.1 Android Automotive 工程与设备配置。
- 7.2 Gateway 配对与只访问 Gateway 的网络边界。
- 7.3 VHAL speed/gear/battery/door。
- 7.4 首页、三域详情、operation 时间线。
- 7.5 CarUxRestrictions 与驻车实验界面。
- 7.6 多分辨率、断网、stale、旋钮/触控测试。
- 7.7 工程 UI/运行时架构设计与官方组件适用性裁决（TASK-024）。
- 7.8 锁定 UI 依赖、Presentation schema、权限/镜像/配对 CR（TASK-025）。
- 7.9 主题、响应式 scaffold、导航、统一状态和无障碍（TASK-026）。
- 7.10 现有 Gateway snapshot DTO/repository、首页真实绑定和失败降级（TASK-027）。
- 7.11 VHAL/CarUx adapter、三源合取、冲突与 fail-closed（TASK-028）。
- 7.12 Home/Timeline/OTA/DK/V2X/Lab/Diagnostics（TASK-029）。
- 7.13 AVD/设备、VHAL、多分辨率与三域系统证据（TASK-030）。
- 7.14 定义 snapshot→Presentation v2→VHAL/CarUx 关键路径、DoR/DoD 和证据（TASK-031）。

## 8. System Acceptance

- 8.1 fresh clone/build/compose。
- 8.2 正向三域 E2E。
- 8.3 G6 攻击矩阵。
- 8.4 ACK 点崩溃恢复。
- 8.5 AAOS 展示真实性审计。
- 8.6 性能基线与资源上限。
- 8.7 独立审计与 cutover 建议。
