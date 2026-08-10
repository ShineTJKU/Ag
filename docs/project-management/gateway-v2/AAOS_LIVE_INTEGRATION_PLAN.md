# AAOS 真实 Gateway Snapshot 与 VHAL/驾驶限制实施计划

Status: PLANNED / NOT_IMPLEMENTED

Owner: Gateway V2 / AAOS workstream

Parent: CR-004, TASK-031

Last updated: 2026-08-10

## 1. 目标结论

下一阶段按固定顺序推进：

```text
TASK-027 现有 Gateway snapshot 真实只读接入
    ↓
TASK-025 Presentation v2 / 身份 / 时间 / 权限治理冻结
    ↓
TASK-028 VHAL + CarUxRestrictions + 最严格交互策略
    ↓
TASK-029 领域页面真实状态
    ↓
TASK-030 AAOS AVD/设备运行时与演示证据
```

TASK-027 不扩展公共 API、不新增 Android 依赖，只消费当前已存在的
`/api/v2/gateway/presentation/snapshot`。它的目标是把首页 `DEMO PREVIEW` 替换为真实、
可降级、只读的 Gateway 数据。完整三域字段、轮询时间语义、TLS/client identity 和车辆
权限仍由 TASK-025/CR 冻结，TASK-028 在其后实施。

## 2. 当前事实与差距

### 2.1 已具备

- Gateway endpoint：`GET /api/v2/gateway/presentation/snapshot`。
- 当前字段：`gateway_id`、`source`、`observed_at`、`connectivity`、`signals`、`events`、
  `interactive`、`terminal_verified`。
- Gateway 当前将超过 30 秒或非 `gateway-v2` 来源的 snapshot 标为 `STALE`。
- 终态事件缺少 `receipt_id` 时，Gateway 不给出 `terminal_verified=true`。
- Android 侧已有 `GatewayClient`、1500ms connect/read timeout 和首页视觉壳。
- TASK-026 的 assembleDebug、lintDebug 已 PASS。

### 2.2 尚缺

- Android DTO/严格 parser、repository、生命周期和统一 UI state。
- endpoint 的受控注入、debug emulator 路径与生产 fail-closed 规则。
- 当前 snapshot 到首页卡片/Trust Spine 的明确映射。
- offline/stale/非法 JSON/错误来源/未来时间/无 receipt 的客户端防御。
- VHAL `CarPropertyManager`、`CarUxRestrictionsManager`、权限、AVD 和冲突策略。
- Presentation v2 的 `schema_version/fresh_until/readiness/domains/operations` 等增强字段。

## 3. 工作流 A：真实 Gateway Snapshot

### A0 Definition of Ready

TASK-027 进入授权前必须满足：

1. 基于 TASK-026 已接受提交创建准确 base commit。
2. 只消费现有 endpoint/字段，不修改 Gateway Go 类型或公共 API。
3. 不新增 JSON、HTTP、协程或测试依赖；若确需新增，退回 TASK-025/CR。
4. 明确 debug endpoint 来源和 release 无配置时的 `NO_ENDPOINT/BLOCKED` 行为。
5. Gateway 可在本机启动并返回真实 `source=gateway-v2` snapshot。

### A1 数据模型与 parser

Android 内部模型必须与 wire DTO 分离：

```text
GatewaySnapshotDto → validate → GatewaySnapshot → CockpitUiState
```

| 当前字段 | Android 模型 | UI 使用 | 拒绝/降级条件 |
|----------|--------------|---------|---------------|
| `gateway_id` | `gatewayId` | readiness/source | 空值 → InvalidPayload |
| `source` | `source` | 来源徽标 | 非 `gateway-v2` → Stale/UntrustedSource |
| `observed_at` | `observedAtEpochSec` | 新鲜度/观测时间 | ≤0、未来超界、逆序 → Stale/ClockUnsafe |
| `connectivity` | enum | Online/Stale/Offline | 未知枚举 → UnsupportedPayload |
| `signals.speed_kph` | vehicle preview | 状态条，仅 Gateway 视角 | 非有限数/负异常值 → Unknown |
| `signals.gear` | gear string | 状态条/服务端交互解释 | 未知值不自行当作 P |
| `signals.battery_pct` | percent | 状态条 | 非 0..100 → Unknown |
| `events[]` | operation event | Trust Spine/最近事件 | 缺 operation/state/time → 丢弃整份或事件，规则需固定 |
| `interactive` | serverInteractive | 只可收紧 | false 永不被客户端放宽 |
| `terminal_verified` | terminalVerified | 终态徽标 | stale/offline 或无 receipt → 强制 false |

parser 采用 fail-closed：必需字段失败时整份 payload 进入 `InvalidPayload`；可选展示字段失败
时输出 Unknown，但不能创建成功、在线或可交互状态。原始 JSON 不写日志。

### A2 Repository 与状态机

统一状态：

```text
NoEndpoint | Loading | Online(snapshot) | Stale(snapshot)
| Offline(lastSnapshot?) | InvalidPayload | UntrustedSource | Error
```

- Activity/页面不得直接操作 `HttpURLConnection` 或解析 JSON。
- 网络调用不在主线程；生命周期停止后取消或丢弃回调。
- 只缓存最近一次完整验证通过的 snapshot，缓存保留原始 observed_at。
- 请求失败时可展示最后一次 snapshot，但必须立即降级为 Offline/Stale。
- 恢复连接只能由新的一次完整验证通过的响应触发。
- 客户端可以把 Gateway Online 收紧为 Stale，不能把 Gateway Stale/Offline 放宽为 Online。
- 轮询周期、缓存 TTL 和客户端时钟容差属于时间语义；TASK-025 未批准前只做 onResume
  单次加载或显式刷新，不自行冻结生产周期。

### A3 Endpoint 与安全边界

演示环境允许受控 debug endpoint，例如 AAOS Emulator 到宿主机的固定地址；它必须位于
debug-only 配置，并在界面上显示 endpoint 别名而非可编辑 URL。release 未配置受信 endpoint
时必须进入 `NoEndpoint`，不得回退到 localhost、Cloud 或 Simulator。

TASK-027 禁止：任意 URL 输入、明文生产 endpoint、Cloud token、客户端 Authority、数据库
访问、Simulator direct call、写操作、证书私钥或 CEK。

TLS/client identity、证书轮换、network security config 和生产 endpoint 管理由 TASK-025/CR
批准后再实现；TASK-027 只交付本机演示的 read-only integration。

### A4 UI 绑定与 Preview 退出规则

| UI 区域 | Online | Stale/Offline | Invalid/NoEndpoint |
|---------|--------|---------------|--------------------|
| `DEMO PREVIEW` | 改为 `GATEWAY LIVE`，显示来源/时间 | `HISTORICAL SNAPSHOT` | `NOT CONNECTED` |
| 车辆状态条 | 使用 snapshot signals，标 `Gateway context` | 保留历史值 + 时间 | 全部 Unknown |
| Gateway readiness | gateway_id、connectivity、observed_at | 明确 stale/offline | 明确错误分类 |
| Trust Spine | 使用 events，按观测时间排序 | 只读灰化 | 空态说明 |
| 绿色终态 | source + Online + fresh + terminal_verified + receipt | 禁止 | 禁止 |

Preview 常量可保留在 debug preview/helper，但 runtime 默认路径不能在请求失败时回退为示例成功。

### A5 TASK-027 验收

| Gate | 必测 | 证据 |
|------|------|------|
| Build | assembleDebug、lintDebug | 输出、APK hash、依赖 diff |
| Gateway contract | Go presentation tests、真实 endpoint GET | JSON、HTTP code、Gateway commit |
| Parser | valid/missing/unknown enum/malformed/future/receipt missing | vectors 与测试输出 |
| Connectivity | online/timeout/refused/recovery/stale | repository state trace |
| UI | Preview→Live、stale/offline/no endpoint | AVD 截图或 instrumentation |
| Security | only Gateway endpoint、无 Cloud/Simulator/write/secret | source/network guard |
| Git | task allowlist、无 dependency/public API diff | changed-paths、diff |

若 AVD 不可用，构建/契约可达到 `IMPLEMENTED_VERIFIED`，但 UI runtime 验收保持 BLOCKED，
不得宣称完整接入 ACCEPTED。

## 4. 工作流 B：VHAL 与驾驶限制

### B0 Definition of Ready

TASK-028 只有在以下条件全部满足后授权：

1. TASK-027 的真实 Gateway repository 已稳定输出统一状态。
2. TASK-025 已批准最低 API、AAOS image、应用身份、车辆权限、时间语义和测试依赖。
3. 可用 AAOS AVD/设备支持 VHAL property 注入和 CarUxRestrictions 切换。
4. property ID/area/permission matrix 已针对目标 image 核实。

### B1 VHAL 信号矩阵

| 语义 | 首选平台 API | Repository 输出 | Unknown 条件 |
|------|--------------|-----------------|--------------|
| speed | `CarPropertyManager` / vehicle speed property | Available(value,timestamp) | unavailable/error/NaN/权限失败 |
| gear | gear selection/current gear property | Park/Neutral/Drive/Reverse/Unknown | 未支持枚举/断连 |
| battery | EV battery level（适用时） | percent/Unknown | 不适用、area 错误 |
| doors | door lock/position（适用时） | per-area/Unknown | area 不存在/权限失败 |

VHAL 只提供车辆属性。它不能生成 Authority、operation state、receipt、terminal_verified
或 evidence。属性为 Unknown 时 UI 显示 Unknown，不用 0、P、关闭等安全值填充。

### B2 CarUxRestrictions

`CarUxRestrictionsManager` 是客户端分心限制主来源。adapter 必须：

- 在 Activity/进程生命周期内注册并注销 listener；
- 启动和恢复时重新读取当前限制，不沿用旧 allow；
- service unavailable、未知 restriction 或回调异常时输出 RestrictedUnknown；
- 向 UI 只暴露标准化状态，不泄漏平台对象；
- 行驶中禁止长列表、深层导航和所有实验室操作。

### B3 三源交互策略

```text
canInteract = gatewayState is Online/Fresh
              AND gateway.interactive == true
              AND vhal.speed confirms stationary
              AND vhal.gear confirms Park
              AND carUxRestrictions allows interaction
```

任何 unknown、conflict 或 service loss 都是 false。Gateway、VHAL 和 CarUx 只允许共同
收紧，任一来源不得覆盖另一个来源的拒绝。

| Gateway | VHAL | CarUx | UI 模式 |
|---------|------|-------|---------|
| Online/interactive | P + stationary | Allow | Parked full read-only/authorized actions |
| Online/interactive | Driving | 任意 | Driving summary |
| Online/interactive | Unknown/conflict | Allow | RestrictedUnknown |
| Online/not interactive | P | Allow | Read-only |
| Stale/Offline | P | Allow | Historical read-only |
| 任意 | 任意 | Restricted/Unknown | Driving/restricted summary |

### B4 冲突与时钟

- Gateway signals 与本地 VHAL 不一致时，交互采用更严格结果并记录 `SIGNAL_CONFLICT`。
- VHAL timestamp 过期、逆序或时钟不可比较时输出 Unknown；阈值由 TASK-025 冻结。
- UI 可以同时显示“Gateway context”和“Vehicle live”，但不能混合成新的业务终态。
- service 重连后必须获取新值，不能用断连前的 parked 状态自动恢复交互。

### B5 TASK-028 验收

| 类别 | 场景 | 证据 |
|------|------|------|
| Property | P/0、D/速度、unknown、unsupported area、权限失败 | VHAL 注入命令、callback trace |
| UX | allow/restricted/service unavailable/reconnect | CarUx trace、UI mode |
| Conflict | Gateway parked/VHAL driving 及反向冲突 | policy test、截图 |
| Lifecycle | cold start/background/resume/service reconnect | timestamps、state trace |
| Security | 无 Authority/terminal 推断、权限最小化 | source/manifest audit |
| Runtime | 至少一套指定 AVD/设备 | image/API/property matrix |

没有真实 AVD/设备和可复现注入时，TASK-028 结果只能是 BLOCKED，不允许仅凭 fake adapter
进入 ACCEPTED。

## 5. 里程碑与关键路径

| Milestone | 内容 | 退出条件 | 依赖 |
|-----------|------|----------|------|
| M1 Live snapshot | endpoint、DTO/parser、repository、首页真实状态 | build/contract/negative/runtime 证据 | TASK-026 |
| M2 Governance freeze | Presentation v2、身份、权限、时间、测试依赖 | RATIFIED CR/ADR | M1 发现清单 |
| M3 Vehicle context | VHAL/CarUx adapters 与三源策略 | AVD property/restriction matrix PASS | M1+M2 |
| M4 Domain binding | 三域详情和 timeline 使用真实模型 | operation_id/receipt 追溯 | M1+M3 |
| M5 Runtime acceptance | 多分辨率、触控/旋钮、离线/恢复、截图 | TASK-030 PASS | M4 |

建议相对工期：M1 3–5 工程日，M2 1–2 评审日，M3 4–6 工程日，M4 4–6 工程日，
M5 2–3 验收日。它是规划估算，不是承诺日期。

## 6. RACI

| 工作 | Product Owner | Architect/API | Android | Gateway | Platform/AVD | Auditor |
|------|---------------|---------------|---------|---------|--------------|---------|
| 当前 snapshot 消费边界 | A | R | C | C | I | C |
| Presentation v2/身份/时间 | A | R | C | C | C | C |
| Android repository/UI binding | I | C | R | C | I | C |
| VHAL/CarUx/权限 | C | C | R | I | R | C |
| runtime evidence | I | C | R | C | R | A/R |

## 7. RAID 与停止条件

- 当前 schema 对完整三域展示不足：TASK-027 只实现现有字段，不补造业务字段。
- endpoint/TLS 身份未冻结：release 默认 NoEndpoint；生产连接等待 TASK-025。
- AVD image/property 不确定：TASK-028 不提前写死 permission/property matrix。
- 客户端与 Gateway stale 阈值漂移：TASK-025 冻结时间语义；此前客户端只可收紧。
- 测试依赖可能需要新增：发现后停止 TASK-027，进入 TASK-025 dependency allowlist。
- 每任务最多两个 remediation rounds；超过上限输出根因，不继续打补丁。
- TASK-030 未 PASS 前，TASK-020 保持 BLOCKED_FOR_CUTOVER，旧 Gateway 不切流。

## 8. 下一次授权建议

TASK-031 接受后，优先把 TASK-027 更新为 `READY_FOR_AUTHORIZATION`，范围限定为现有 snapshot
的 read-only integration。TASK-025 同步进入评审，但不阻塞这个最小真实增量。TASK-028
继续 BLOCKED，直到 TASK-025 和 TASK-027 都满足 Definition of Ready。
