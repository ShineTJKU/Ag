# Gateway V2 RAID Register

Last reviewed: 2026-08-10

## Risks

| ID | 风险 | 概率 | 影响 | 等级 | 缓解 | 触发/Owner | 状态 |
|----|------|------|------|------|------|------------|------|
| GW-R01 | CR-004 未授权，工程无法合法开始 | High | High | Critical | 已记录 GW-AUTH-20260809-001；继续按任务门禁释放 | G0 / Product Owner | Mitigated 2026-08-09 |
| GW-R02 | 脏工作树使 base commit 和变更归属不可信 | High | High | Critical | 每任务隔离路径、冻结 base、先快照 changed-paths | 每任务 / Converger | Open |
| GW-R03 | AuthorityRuntime 仍有未接线或占位逻辑 | High | High | Critical | TASK-014 读代码+负向测试，禁止按文档假设 | G2 / Implementer | Closed (`988897c`) |
| GW-R04 | KERI verifier/keripy 依赖不可复现 | Medium | High | High | 锁版本、容器化、reference vectors、不可用 BLOCKED | G2 / Implementer | Open |
| GW-R05 | Cloud Authority 与 Gateway local gate 形成双权威 | Medium | High | High | Permit 明确权威事实；Gateway 只复核执行前不变量 | G2 / Architect | Open |
| GW-R06 | SQLite/本地状态损坏导致 replay 或重复执行 | Medium | High | High | 事务、WAL、fsync、integrity check、crash matrix | G1/G6 / Implementer | Open |
| GW-R07 | OTA 三 Gate 在竞态下仍可能写 slot | Medium | Critical | Critical | 两个 revoke race + Gate C 原子边界测试 | G3 / Auditor | Closed (`de0a70d`) |
| GW-R08 | 离线 DK 状态回滚/复制导致 slot 重用 | Medium | High | High | monotonic counter、checkpoint、事务、重启测试 | G3 / Auditor | Closed (`e385d71`) |
| GW-R09 | V2X quorum 仍接受自报数量/信任 | Medium | High | High | observation 必须独立验签、去重、持久化 | G3 / Auditor | Closed (`fb42230`) |
| GW-R10 | Evidence 上传成功被误当成链上终局 | High | High | Critical | 严格状态枚举与 receipt verification；UI 负向图 | G4/G5 / Auditor | Closed (`0cbeea1`) |
| GW-R11 | AAOS 驾驶限制使目标界面不可用 | Medium | Medium | Medium | 行驶最小界面、驻车完整界面、早期 emulator spike | G5 / UI Owner | Mitigated (`70ad164`; emulator pending) |
| GW-R12 | 顺序任务导致 16 周关键路径延迟 | Medium | Medium | Medium | 每里程碑交付真实 demo 增量；范围冻结 | PM / Planner | Open |
| GW-R13 | 外部依赖/版本变更扩大供应链风险 | Medium | High | High | CR 明列依赖、锁版本、SBOM、离线构建验证 | G1/G6 / Security | Open |
| GW-R14 | 旧/新 Gateway 同时存在造成路由误接 | Medium | High | High | 独立端口/profile、服务身份、默认不启 legacy adapter | G1/G6 / Ops | Open |
| GW-R15 | 外部 AAOS/live compose 环境未就绪导致切换证据不完整 | High | Critical | Critical | TASK-019 build 与 TASK-023 image build 已 PASS；补齐 runtime/E2E/performance 后重跑独立审计 | G6 / Ops | Open |
| GW-R16 | 安全治理 Cockpit 不属于公开 Car App Library 支持类别 | Medium | High | High | 默认原生 AAOS 私有/系统应用路线；类别获批前不承诺 Android Auto/Play 分发 | TASK-025 / Product | Open |
| GW-R17 | UI 依赖或 Presentation schema 未经 CR 直接引入导致双协议/不可复现 | High | High | Critical | TASK-025 先锁版本、schema、vectors；TASK-026..030 保持 blocked | A0 / Architect | Open |
| GW-R18 | 不同 AAOS image 的 VHAL 属性/权限差异导致演示失真 | Medium | High | High | 冻结 image/设备和 property matrix；unknown fail-closed；真实注入留证 | TASK-025/028/030 / Platform | Open |
| GW-R19 | UI 将缓存或无回执事件渲染成绿色终态 | Medium | Critical | Critical | Gateway source + fresh + terminal_verified + receipt 四重条件和负向截图 | TASK-027/029/030 / Auditor | Open |
| GW-R20 | 等待 Presentation v2 使首页长期停留 Preview，失去真实演示增量 | High | Medium | High | TASK-027 先只消费当前 schema；缺失字段保持 Unknown，不补造 | TASK-027/031 / Android | Mitigating |
| GW-R21 | Android 在网络失败时回退示例数据，造成虚假在线/成功 | Medium | Critical | Critical | Preview 与 runtime 分离；failure→Offline/Stale/NoEndpoint；负向截图 | TASK-027/030 / Auditor | Open |
| GW-R22 | Gateway/VHAL/CarUx 对驻车状态不一致导致限制被放宽 | Medium | Critical | Critical | 三源 AND、Unknown/conflict=false、SIGNAL_CONFLICT evidence | TASK-028/030 / Security | Open |

## Assumptions

| ID | 假设 | 验证时点 | 失效处理 |
|----|------|----------|----------|
| GW-A01 | 用户希望新 Gateway 并行建设，验收后再决定替换 | G0 | 修改 CR-004 |
| GW-A02 | AegisTrust RM2-00B/ADR-001 仍是最新设计依据 | G0 | 新 ADR/CR |
| GW-A03 | 开发验收可使用本地 QBFT、Simulator 和 AAOS Emulator | G0/G5 | 重新定义环境与门禁 |
| GW-A04 | Go 是 Gateway V2 可接受的实现语言 | G0 | 重新评估架构与排期 |
| GW-A05 | 量产硬件能力可通过 Provider 接口保留而非本轮实现 | G0 | 扩大范围并新建任务 |
| GW-A06 | 首轮 Cockpit 作为私有 AAOS 演示应用，不要求 Play/Android Auto 分发 | TASK-025 | 改走受支持类别并新增合规/模板适配任务 |

## Issues

| ID | 当前问题 | 影响 | 下一动作 | 状态 |
|----|----------|------|----------|------|
| GW-I01 | CR-004 仅 SUBMITTED | TASK-013..020 BLOCKED | 已授权并记录 | Closed 2026-08-09 |
| GW-I02 | Gateway 两份旧实现核心文件不一致 | 切换基线不清晰 | V2 并行，TASK-020 后另行收敛 | Open |
| GW-I03 | AuthorityRuntime 的 envelope seq/epoch 解析存在固定值实现 | Permit 绑定可能失效 | TASK-014 已接入 envelope 字段并有固定零值守卫 | Closed (`988897c`) |
| GW-I04 | AAOS/Android 工程尚不存在 | UI 依赖和环境未知 | G5 已建 Android Studio 工程；Gradle 8.9 wrapper、APK、lint 已通过；运行时 AVD/VHAL 仍待环境补齐 | Mitigated (`70ad164`) |
| GW-I05 | AAOS 首页视觉壳已完成但仍为 Preview，当前 snapshot 字段不足以展示完整三域闭环 | 演示尚非真实数据 | TASK-027 先接当前 schema；TASK-025 再扩展 Presentation v2；TASK-028/030 补车辆/runtime | Open |

## Dependencies

| ID | 依赖 | 提供方 | 需要时点 | 验证方式 | 状态 |
|----|------|--------|----------|----------|------|
| GW-D01 | CR-004 authorization | Product Owner | G0 | CR 状态 | Satisfied 2026-08-09 |
| GW-D02 | packages/canonical | AegisTrust | G1 | golden vectors | Available/Unvalidated |
| GW-D03 | Cloud AuthorityRuntime | cloud-api-go | G2 | production wiring tests | Partial/Unvalidated |
| GW-D04 | keripy verifier | services/keri-verifier | G2 | inception/rotation/fork/recovery | Planned/Unvalidated |
| GW-D05 | Vehicle Simulator adapter | cockpit runtime | G3 | contract tests | Existing/Unvalidated |
| GW-D06 | Evidence/anchor/settlement workers | cloud-workers-go | G4 | true-chain E2E | Existing/Partial |
| GW-D07 | Android SDK + AAOS image | Development environment | G5 | emulator boot/test | Not checked |
| GW-D08 | Independent auditor | Project governance | 每 Gate | replay evidence | Unassigned |
| GW-D09 | 批准的 Android UI dependency set 与 Presentation schema | Product/Architecture | TASK-025 | CR/ADR + golden vectors | Not approved |
| GW-D10 | 可启动 AAOS AVD/设备、VHAL 注入和 CarUxRestrictions 环境 | Platform/Ops | TASK-028/030 | boot/injection trace | Not available |
| GW-D11 | 可启动的 Gateway V2 endpoint 与 current snapshot 样本 | Gateway/Ops | TASK-027 | HTTP GET + commit + JSON hash | Required |

## Review Rules

Critical 每次里程碑评审；High 每周；Medium 双周。风险关闭必须链接证据或正式接受决定。
