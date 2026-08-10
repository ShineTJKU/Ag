# AAOS Cockpit 实施计划

Status: IN_PROGRESS / UI_FOUNDATION_ACCEPTED

Parent: CR-004, TASK-024

Last updated: 2026-08-10

## 1. 交付范围

交付一个可在 Android Studio 构建、在 AAOS AVD/设备运行、只连接 Gateway V2 的
AegisTrust Cockpit。它展示 Home、operation timeline、OTA、Digital Key、V2X、安全
实验室和诊断，并在驾驶/stale/offline/失败场景下 fail-closed。

不包含 OEM AAOS 系统镜像、Android Auto 手机投射、Google Play 上架、量产车辆权限
签发、旧 Gateway 切流和未由 CR 批准的公共 API/依赖变更。

## 2. 任务链

| Gate | Task | 内容 | 前置 | 当前状态 |
|------|------|------|------|----------|
| A0 | TASK-025 | CR：UI 技术/版本、Presentation schema、权限、环境 | TASK-024 | BLOCKED / 待批准 |
| A1 | TASK-026 | 原生 AAOS UI foundation、主题、导航、状态壳 | TASK-024 | ACCEPTED / HOME_SLICE_ONLY (`9640ce0`) |
| A2 | TASK-027 | 现有 Gateway snapshot DTO/repository/首页真实绑定 | TASK-026/031 | BLOCKED / 等待 TASK-031 收敛后授权 |
| A3 | TASK-028 | VHAL 与 CarUxRestrictions、最严格策略 | TASK-025/027 | BLOCKED |
| A4 | TASK-029 | Home/Timeline/OTA/DK/V2X/Lab/Diagnostics | TASK-027/028 | BLOCKED |
| A5 | TASK-030 | AVD/设备运行时、VHAL、多分辨率、系统闭环证据 | TASK-029 | BLOCKED |

TASK-026 首页视觉壳已接受。TASK-027 可先消费现有 snapshot，不必等待 Presentation v2；
TASK-025 与 TASK-027 可并行推进治理和最小真实增量。TASK-028..030 只有前置任务达到
任务包规定状态并更新 base commit 后，才可移动到 `tasks/authorized/`。

## 3. 实施阶段

### A0 治理冻结

1. 决定 Views 或 Compose，并锁定 Android Gradle Plugin、Kotlin、AndroidX/BOM 版本。
2. 确认原生 AAOS 应用身份、最低 API、所需 `android.car` 权限和 AVD image。
3. 批准 additive Presentation schema 与兼容策略；决定轮询或事件 transport。
4. 明确 Gateway↔AAOS 配对、TLS/client identity、endpoint 配置和轮换方式。
5. 确认 Car App Library 是否存在合法受支持类别；默认不纳入主线。

退出条件：CR/ADR 状态 RATIFIED，公共契约/golden vectors 和 dependency allowlist 可执行。

### A1 UI foundation

建立 design tokens、响应式 scaffold、导航、统一页面状态、焦点/触控/旋钮行为和中英文
资源。所有页面先使用显式 fake preview，不声称 Gateway 集成。退出条件是构建、lint、
单元/截图测试在批准的 SDK 上可复现。

### A2 Gateway data

实现受管 endpoint、认证 client、DTO 严格解析、schema/freshness 校验、单快照缓存、超时
和退避。Gateway Go golden JSON 与 Android parser 共用可审计向量。所有缺失/未知值
fail-closed。

详细两阶段计划与字段/状态/验收矩阵见 `AAOS_LIVE_INTEGRATION_PLAN.md`。TASK-027 首轮
只接当前 schema；additive Presentation v2、生产身份和轮询时间语义仍由 A0 冻结。

### A3 Vehicle/UX

实现 `CarPropertyManager` 和 `CarUxRestrictionsManager` adapter。测试 speed/gear/电量/
车门可用、不可用、权限失败、service 重连和 UX/VHAL 冲突。状态合取必须通过表驱动
测试，未知或冲突不得允许交互。

TASK-028 的 Definition of Ready 包括 TASK-027 repository、TASK-025 权限/AVD/property
matrix 和可注入 CarUxRestrictions 的运行时环境，不能只用 fake adapter 验收。

### A4 领域页面

按 UI 设计实现七个页面，所有 badge 和时间线来自 repository model。安全实验室仅在
五重条件满足时出现，并调用正式 Gateway operation 接口；若写接口没有单独 CR 和任务
授权，则本阶段只交付只读演示入口和阻止原因。

### A5 运行时验收

在指定 AAOS AVD/设备启动 APK，接入真实 Gateway，注入可复现 VHAL 场景，运行三业务
域闭环。归档命令、输出、退出码、环境、屏幕截图、视频/日志（如允许）、operation_id、
changed-paths 和 manifest。运行时门禁 PASS 后才能申请刷新 TASK-020 cutover 审计。

## 4. 建议验收矩阵

| 类别 | 必测场景 | 证据 |
|------|----------|------|
| Build | clean assemble/lint/unit test | 原始输出、APK hash、依赖清单 |
| Contract | current/previous/unsupported/malformed schema | vectors、Android/Go test 输出 |
| Connectivity | online/timeout/offline/recovery/stale | 截图、状态日志、时间 |
| Vehicle | P/0、D/速度、unknown、冲突 | VHAL 注入命令、UI 截图 |
| UX | CarUx allow/restrict/service loss | restriction trace、交互录制 |
| OTA | Gate A/B/C、revoke、rollback、receipt 缺失 | 同 operation_id 证据包 |
| DK | online/offline/counter/FROZEN/DISPUTED | 同 operation_id 证据包 |
| V2X | single candidate/quorum/expired/transition | observation/transition trace |
| Layout | compact/standard/wide、touch/rotary | 分辨率元数据与截图 |
| Security | endpoint 边界、秘密扫描、无 Cloud/DB direct call | network/caller audit |

## 5. 质量与停止条件

- 任何页面不得用 mock/fallback 掩盖真实依赖缺失。
- 验收结果只用 PASS/FAIL/ERROR/BLOCKED/SKIPPED/DISABLED。
- 每任务最多两个 remediation rounds；超出输出根因并停止。
- 依赖、公共协议、车辆权限或构建配置超出任务白名单时立即停止并申请 CR。
- 性能阈值在目标 AVD/硬件和采样方法确定后冻结；此前只采集基线，不写虚假 SLA。
- TASK-030 未 PASS 前，TASK-020 保持 BLOCKED_FOR_CUTOVER，旧 Gateway 不切流。

## 6. 关键决策与责任

| 决策 | 建议 | 需要批准者 |
|------|------|------------|
| UI 路线 | 原生 AAOS；技术实现由 TASK-025 锁定 | Product Owner/Architect |
| Car App Library | 仅受支持类别获批后增加 adapter | Product Owner/Compliance |
| AOSP Car UI | 仅 OEM image 阶段评估 | OEM/Platform Owner |
| Presentation schema | additive versioned contract，缺失 fail-closed | Architecture/API Owner |
| 交互许可 | CarUx ∧ VHAL parked ∧ Gateway interactive ∧ fresh | Security/UX |
| 实验室 | demo profile + 驻车；默认隐藏 | Security/Product |

## 7. 交付物

- 设计：`docs/design/aaos_cockpit_ui_engineering_design.md`
- 架构：`docs/architecture/aaos_cockpit_runtime_architecture.md`
- 治理/实现任务：TASK-025..TASK-030
- 产品代码：后续任务仅在 `apps/aaos-cockpit/**` 及批准的 Gateway 契约路径内变更
- 证据：`evidence/current/<TASK-ID>/<timestamp>/`
