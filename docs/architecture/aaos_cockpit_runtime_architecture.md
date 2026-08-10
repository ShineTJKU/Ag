# AAOS Cockpit 运行时架构

Status: DESIGN_BASELINE_CANDIDATE

Task: TASK-024

Last updated: 2026-08-10

本文将 CR-004 的“AAOS 只连接 Gateway，VHAL 只提供车辆属性”细化为可实现边界。
它不改变现有协议；标记为 `CR REQUIRED` 的内容只能在 TASK-025 批准后实现。

## 1. 运行时上下文

```text
Cloud Authority / Evidence Workers
               │ signed Permit / receipts
               ▼
AegisTrust Gateway V2 ── Presentation API ──► AAOS GatewayRepository
        │                                           │
        │ vehicle adapters                          ├─ schema/freshness validation
        ▼                                           │
Vehicle / VHAL ─────────────────────────────► VehicleSignalRepository
                                                    │
AAOS CarUxRestrictionsManager ──────────────► UxRestrictionRepository
                                                    │
                                                    ▼
                                   CockpitStateCoordinator
                                   (显示/交互合取，不做 Authority)
                                                    │
                                                    ▼
                            Home / Timeline / OTA / DK / V2X / Lab
```

Authority 决策只来自 Cloud 签发并由 Gateway 验证的 Permit；车辆执行只由 Gateway 在本地
gate 后驱动；Cockpit 只把已验证事实投影成 UI。`CockpitStateCoordinator` 只计算页面
可见性和交互限制，不能生成 Permit、改变 operation 状态或推断终局。

## 2. 建议包结构

```text
com.aegisdrive.cockpit
├─ data/gateway       HTTP client, DTO, parser, cache, GatewayRepository
├─ data/vehicle       CarPropertyManager adapter, property availability
├─ data/restrictions  CarUxRestrictions adapter
├─ domain/model       immutable UI-domain models
├─ domain/policy      freshness and interaction fail-closed policy
├─ ui/navigation      destinations and parked-mode routing
├─ ui/home            home state and screen
├─ ui/timeline        operation timeline
├─ ui/ota             OTA detail
├─ ui/digitalkey      DK detail
├─ ui/v2x             V2X detail
├─ ui/lab             parked-only safety lab
├─ ui/diagnostics     non-secret runtime diagnostics
└─ designsystem       tokens, components, icons, accessibility
```

如果采用 Compose，ViewModel 暴露不可变 `StateFlow<CockpitUiState>`；如果保持 Views，
同一状态模型通过 lifecycle-aware observer 消费。UI 技术不能改变数据和 Authority 边界。

## 3. 数据源契约

### 3.1 Gateway Presentation

现有 `/api/v2/gateway/presentation/snapshot` 提供 `gateway_id/source/observed_at/
connectivity/signals/events/interactive/terminal_verified`，足以做构建契约验证，不足以
承载完整三域演示、阶段失败原因、新鲜度上界和逐 operation 终态证明。

建议的 additive v2 schema（`CR REQUIRED`）：

| 字段 | 目的 | 约束 |
|------|------|------|
| `schema_version` | 客户端兼容性 | 未支持版本整体 fail-closed |
| `fresh_until` | 明确 Gateway 新鲜度判定 | 客户端不可延长 |
| `readiness` | 依赖/Authority/执行器健康摘要 | 不是授权决定 |
| `authority_summary` | decision/permit/epoch/expiry 摘要 | 不含签名私钥或完整敏感载荷 |
| `domains` | OTA/DK/V2X 聚合状态 | 每项必须带来源和 observed_at |
| `operations[]` | 完整阶段时间线 | operation_id、domain、phase、result、receipt、failure_reason、evidence_digest |
| `demo_profile` | 安全实验室显式开关 | 生产默认 false，由 Gateway 管理 |

推荐通过新版本 endpoint 或带明确版本的兼容响应演进；禁止客户端把缺失字段补成成功。
是否沿用轮询、引入 SSE/WebSocket 或增量 event endpoint 也属于公共接口决策，需 CR。

### 3.2 Vehicle/VHAL

`VehicleSignalRepository` 通过 `CarPropertyManager` 读取并订阅：

| 语义 | 典型车辆属性 | UI 用途 |
|------|--------------|---------|
| speed | PERF_VEHICLE_SPEED | 显示、驻车纵深判断 |
| gear | GEAR_SELECTION/CURRENT_GEAR | 驻车纵深判断 |
| battery/fuel | EV_BATTERY_LEVEL/FUEL_LEVEL | 状态展示 |
| door | DOOR_LOCK/DOOR_POS | 车辆上下文展示 |

具体 property ID、权限、area 和刷新率必须针对选定 AAOS image/车型核实。属性状态为
UNAVAILABLE/ERROR、权限不足或 service 断开时输出 Unknown，不使用零值伪装。

VHAL 是车辆信号源，不是 AegisTrust operation、Authority、receipt 或 terminal truth 的
来源。Gateway snapshot 内已有的 speed/gear 只用于服务端交互策略及交叉诊断，客户端
不得用两份车辆信号拼出业务成功。

### 3.3 CarUxRestrictions

`UxRestrictionRepository` 订阅 `CarUxRestrictionsManager`。manager 未就绪、回调断开、
restriction 未识别或 UX 与 VHAL 冲突时输出 Restricted。客户端必须在生命周期恢复后
重新订阅，不得沿用进程退出前的“允许交互”。

## 4. 状态合成

```text
GatewayState ─┐
VehicleState ─┼─► CockpitStateCoordinator ─► CockpitUiState
UxState ──────┘
```

合成是纯函数并有表驱动测试。最小策略：

```text
fresh = gateway.connectivity == ONLINE
        AND now <= gateway.fresh_until
        AND clock_is_sane

parked = ux.allows_interaction
         AND vehicle.speed_is_zero
         AND vehicle.gear_is_park

interactive = fresh
              AND parked
              AND gateway.interactive

lab_interactive = interactive AND gateway.demo_profile
```

未知值永远不能使表达式为 true。客户端可收紧 Gateway 许可，不能放宽 Gateway
`interactive=false`。所有 terminal badge 直接取已验证字段，并再次检查 operation receipt
存在；这属于渲染防御，不是客户端 Authority。

## 5. 网络、缓存与生命周期

- 初始基线建议前台每 2 秒读取 snapshot；degraded 后退避到 5/10/30 秒。具体数字需
  TASK-025/性能验证冻结。
- connect/read timeout 均设上限，单实例请求；页面离开或进程停止时取消协程/调用。
- 仅缓存最近一次完整且 schema 验证通过的 snapshot；缓存带观测时间和完整性元数据。
- 网络失败后立即在视图层标 stale，不等待缓存 TTL；恢复后用完整 snapshot 原子替换。
- 事件必须按 Gateway sequence/observed_at 排序并拒绝明显逆序回退；重复 operation event
  通过 canonical identity 去重，不在 UI 生成新 ID。
- endpoint、client identity 和 trust material 由受管配置提供；生产禁止任意 URL 输入。

## 6. 身份、传输与秘密

AAOS 应用仅访问车辆内部 Gateway endpoint。目标实现应使用双向认证或经 CR 批准的
配对 client identity、服务端身份校验和证书/密钥轮换。UI 进程不得持有 Cloud token、
Authority signer、CEK、车辆执行器凭据或数据库访问权。

日志只记录 correlation ID、operation ID 的允许形式、状态码、时延和错误分类；默认
脱敏 device identity、pseudonym、证书和 receipt 载荷。诊断页只显示指纹摘要。

## 7. 错误语义

| 失败 | Repository 输出 | UI | 交互 |
|------|-------------------|----|------|
| Gateway timeout/5xx | Stale(lastSnapshot) 或 Offline | 历史时间 + 重试状态 | 禁止 |
| TLS/client identity 失败 | ConnectionRejected | 配对/身份错误 | 禁止 |
| schema 不支持 | UnsupportedSchema | 需要升级 | 禁止 |
| JSON/字段校验失败 | InvalidPayload | 数据不可验证 | 禁止 |
| VHAL 权限/属性失败 | VehicleUnknown | 属性未知 | 禁止深交互 |
| CarUx service 失败 | RestrictedUnknown | 行驶限制模式 | 禁止 |
| receipt 缺失 | UnverifiedTerminal | 待验证/争议 | 不显示绿色终态 |
| 时钟异常 | ClockUnsafe | 时间不可验证 | 禁止 |

错误恢复不清空审计上下文；用户能看见最后一次成功观测时间，但不得把缓存重新标成
ONLINE。

## 8. 测试分层与证据

1. 单元：DTO 校验、状态合成、时钟、stale/offline、未知/冲突、receipt 规则。
2. 契约：Gateway golden JSON 与 Android parser 双向兼容，旧/新 schema 负向向量。
3. Android instrumentation：导航、焦点、无障碍、生命周期、旋转/窗口尺寸。
4. AAOS runtime：真实 AVD/设备、CarUxRestrictions、VHAL speed/gear/battery/door 注入。
5. 系统闭环：真实 Gateway 和三域 operation，截图与日志使用同一 operation_id/时间窗。

Preview、fake repository 和测试 VHAL 仅用于开发测试。最终 TASK-030 证据必须说明镜像、
AVD/设备、Gateway commit、输入命令、输出、截图 hash 和退出码；不能只提交静态 mock。

## 9. 可观测性

至少记录 snapshot 请求成功率/时延、stale 时长、schema 错误、VHAL 属性可用性、UX
restriction 变化、页面渲染状态和 crash-free session。任何指标都不含秘密；性能目标
在选定 AVD/硬件后由 CR/验收任务冻结，设计阶段不伪造量产阈值。

## 10. 变更门禁

以下任一项发生时必须先走 CR/ADR：公共 Presentation 字段或 transport、AndroidX/Compose/
Car App 依赖版本、最低 API、车辆权限、配对身份、安全实验室写接口、OEM/system app
定位。页面内部布局可在 TASK-029 白名单内迭代，但不得改变 Authority 和失败语义。
