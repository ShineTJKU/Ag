# OVB 平台对 AegisDrive（第一个仿真项目）的缺陷审计清单

- 版本：0.1（2026-08-14）
- 审计方式：只读。基于 OVB 仓库（head 3fa2263）与 AegisDrive 仓库（head a277159a）代码、CR 文档、
  README 能力声明、CI 定义交叉核对。
- 视角：① 能否"完美仿真"AegisDrive（决策链+硬件绑定+实验）；② 开源定位下的复用性。
- 分级：P0 = 阻断完美仿真 / P1 = 显著降低保真度 / P2 = 开源复用性缺陷。
- 基线事实：AegisDrive 车端 = Cloud(8000)→GatewayV2(8081, 决策链：permit→journal→execution→evidence)→
  vehicle-simulator(8400, CR-007 OVB 后端)→OVB Runtime API v1(C ABI, 进程内)。

---

## 一、P0 — 阻断"AegisDrive 在 OVB 上完美仿真"的缺陷

| # | 缺陷 | 证据 | 对 AegisDrive 的影响 |
|---|---|---|---|
| P0-1 | **Runtime API 无远程/进程外传输**（仅进程内 C ABI） | `CR-020-runtime-api-external-c-abi.md:96` "IPC/network/remote transports = NOT_IMPLEMENTED"；README runtime-api 段 | Gateway V2 是 Go HTTP 服务，无法直接成为 OVB 受管 Provider（需 cgo 链接 .so 或自定义 wire 协议，均不可行/重）；当前唯一路径是经 vehicle-simulator HTTP 桥接，执行链仍是间接的，且 executor 全部 SIMULATED（AegisDrive `internal/execution/executors.go:16` "no real ECU provider is wired into this image"） |
| P0-2 | **无 V2X/无线/GNSS 数据面**（BSM/CAM/pseudonym/BLE 全仓零实现，grep 命中均为 "UNAVAILABLE" 等子串误报） | OVB `libs/` 全量检索无 V2X/BSM/CAM/GNSS/pseudonym/wireless/BLE 符号 | AegisDrive V2X 域（论文 S3、来源真实性、witness、物理根折叠）无法获得任何"执行真值"；SOME/IP 只能做车内以太网消息总线代理，不能声称无线/物理真实性；V2X 只能停留在 AegisDrive 侧受控合成 |
| P0-3 | **无故障注入/攻击编排/脚本钩子** | `CR-027-scenario-orchestration.md:236` "fault injection, attack orchestration, full SIL/HIL test framework … NOT implemented"；README:221；`CR-015-governed-frame-rewrite.md:200`；G5 计划才把 "Security fault injection as a first-class Scenario capability" 列为目标（`docs/implementation/plans/G5-ECU-SECURITY-HSM-SIMULATION.md:78`） | S1-S4 需要的"历史消息混入、陈旧 Epoch、伪造帧、恶意 witness"无法用 OVB 场景动作表达（固定动作集：PROVIDER_READY/ADVANCE/SIGNAL_WRITE|READ/UDS_REQUEST/SOME/IP/assertions/recording/STOP）；只能在 AegisDrive 侧外部脚本注入，绕过 OVB 的执行真值 |
| P0-4 | **无网络损伤模拟**（延迟/丢包/带宽/抖动） | README:78 "rate limiting, latency/loss simulation are NOT_IMPLEMENTED" | 论文 S2 的敏感性链路（5Mbps/30ms、10Mbps/10ms、100Mbps/2ms）无法在 OVB 数据面内表达；只能整体外包给 tc/网络层，且与 OVB 的 tick 语义脱节 |
| P0-5 | **确定性 tick 时间，无墙上时钟语义** | README 多处 "no wall-clock correctness"；CR-019 等 "deterministic injected tick source" | 论文 S1/S2 的 P50/P95/P99 决策时延、S4 收敛时间等实验终点无法从 OVB 数据面获得可信数值；时延只能在系统边界（HTTP 层）测量，AVB 内无法归因 |

## 二、P1 — 显著降低保真度 / 需要适配层的缺陷

| # | 缺陷 | 证据 | 影响与对策 |
|---|---|---|---|
| P1-1 | **OTA 无 A/B 双槽位与回滚语义** | README G3-M8 段 "dual-bank OTA, production secure boot, cloud OTA campaigns and DoIP programming are NOT implemented"；CR-029 编程模型 = 单软件态原子提交（V1→V2→V3）+ DID 0xF194 读回 | AegisDrive `internal/vehicle/adapter.go` 是 A/B 槽位 API（CurrentSlot/Prepare/WriteChunk/Activate/Attest + 回滚），语义不匹配；需要适配层把槽位映射为"当前态→编程→提交→读回"；回滚/启动校验（boot activate verify）无执行载体 |
| P1-2 | **QEMU guest 无宿主网络出口**（只接 can-host-socketcan） | CR-026 实现范围；G3-M5 证据（guest 仅 CAN 连通） | Gateway V2 无法整体进 QEMU guest（无 HTTP 出口到 Cloud）；"网关在车机里"形态不可行，只能保持独立进程 + 桥接 |
| P1-3 | **分布式/跨进程租约协调 NOT_IMPLEMENTED** | `CR-010-lease-registry-generation-fencing.md:116-117` "cross-process or distributed lease coordination is NOT_IMPLEMENTED"；runtime 单进程、session-local | 论文 S4 的"多验证者、多组织、多主机"实验无法在 OVB 内表达；多 runtime 并行仿真无租约互斥 |
| P1-4 | **无多车/车队编排** | 单 vehicle-config/会话；README "max 16 sessions"；无 fleet/多车场景 | 论文容量目标（100/500/1000 车）与 V2X 车-车协同不可仿真；单次只能仿一台车的域内拓扑 |
| P1-5 | **UDS SecurityAccess 仅 TEST-ONLY provider** | README "SecurityAccessProvider contract with a deterministic SIMULATION/TEST-ONLY provider (never production OEM crypto)" | 可接受（诚实分层），但 AegisDrive 0x27 解锁语义需与 OVB seed/key 机制对齐（目前 AegisDrive 侧有独立 0x27 实现，双套语义，答辩需统一口径） |
| P1-6 | **DBC VAL_ 值表/信号类型属性不支持** | `CR-017-governed-dbc-signal-semantics.md:353` "VALUE TABLES (VAL_) = NOT_IMPLEMENTED (rejected)" | 当前 AegisDrive 手写 DBC 未用 VAL_，无碍；但通用 DBC 资产复用（如第三方车辆 DBC）受限制 |
| P1-7 | **SOME/IP-TP、SD 重复阶段、StopSubscribeEventgroup 缺失** | README G3-M3/M4 段 | 若用 SOME/IP 作 V2X/HPC 消息总线或服务发现仿真，长消息与 SD 细节受限 |
| P1-8 | **物理 ECU 适配器 BLOCKED（G4-M4）** | ROADMAP:42 "G4-M4 stays BLOCKED — external physical ECU/hardware-CAN conditions" | "完美仿真"止步于软件/QEMU 层；硬件在环无载体（诚实标注即可，不阻塞答辩） |

## 三、P2 — 开源复用性缺陷（定位"开源项目"后的硬伤）

| # | 缺陷 | 证据 | 修复要点 |
|---|---|---|---|
| P2-1 | **两仓库均无 LICENSE 文件** | OVB 仅 `LICENSE_POLICY.md`，`PROJECT.yaml` license_status=PENDING_MAINTAINER_DECISION；AegisDrive 根目录无 LICENSE* | 开源声明不成立、不可再分发、不可被第三方依赖；必须先定许可（建议 OVB Apache-2.0 + AegisDrive 对应兼容许可） |
| P2-2 | **无跨仓 CI 集成** | OVB CI（`.github/workflows/ci.yml`）：baseline 校验 + cmake + ctest，无 vcan E2E；AegisDrive CI：仅 pnpm lint/typecheck/test/build（前端），后端 Python/Go/OVB 适配器全不在 CI | 任何一个 PR 都可能无声破坏集成契约；E2E 依赖本地 WSL 手工构建 .so |
| P2-3 | **共享库无版本化发布产物** | 无 release artifact / 无版本下载；适配器靠运行时 `OVB_API_VERSION` 检查兜底 | 需要 OVB 发布 `libovb_runtime_api_shared.so`（版本化）+ AegisDrive CI 拉取 pin 版本 |
| P2-4 | **AegisDrive 资产重复造轮子且未 digest 绑定** | `packages/ovb-adapter/assets/`：aegisdrive_vehicle.dbc（手写 8 信号 704B）、vss_ovb_mapping.json；`ovb_config.json` 的 dbc_path 无 SHA-256 | 与 OVB governed 资产（reference/vehicle-configs/assets/body.dbc、orv1-core/vss-dbc-mapping.json）重复；复用原则下应消费 OVB 资产并按 digest 绑定（OVB CR-022 资产必须 digest 绑定） |
| P2-5 | **VSS 信号集与 OVB 参考资产完全脱节** | OVB `reference/orv1-core/vss-subset.json` 仅含 `Vehicle.Cabin.Door.Row1.DriverSide.IsLocked`；AegisDrive 映射用 `Vehicle.Speed`、`Vehicle.Powertrain.*`、`Vehicle.Body.Doors.*` 等，无交集 | "第一个项目"的资产集成应当形成 OVB 内一份 `aegisdrive` 车辆包（G4-M1 格式），信号集与 OVB vss-subset 对齐合并 |
| P2-6 | **OVB 仓库无 AegisDrive 车辆包/场景/测试档案** | `reference/packages/` 仅 ovb-reference-vehicle、ovb-custom-vehicle；`reference/scenarios/` 无 aegisdrive 场景；profiles/ 无 aegisdrive 档案 | 第一项目资产（package.yaml + scenario + test profile + runtime binding）应在 OVB 侧归档，构成可复用基线 |
| P2-7 | **OVB README 能力声明漂移** | README:78 仍写 "UDS 0x34/0x36/0x37 NOT_IMPLEMENTED"（与 G3-M8/CR-029 已实现矛盾）；README runtime-api v1 段写 "AegisDrive adapter = NOT_IMPLEMENTED / PENDING"（与 AegisDrive CR-007 实际 ACCEPTED + E2E 36/36 矛盾） | 第三方读者会误判项目完成度；需要按里程碑修正 README 快照文字 |
| P2-8 | **Windows 开发者不可直跑 OVB** | vcan 仅 Linux/WSL；E2E 证据全部来自 WSL 手工环境；无容器化 OVB 运行时镜像 | 开源参与门槛高；需要 WSL 一键脚本或 devcontainer |
| P2-9 | **实验/科研管线零支持** | OVB 无 ground-truth/盲态判分/run 统计/功效支持 | S1-S4 科研管线需在 AegisDrive 侧全新建；OVB 证据 schema 无 truth record 关联（可选扩展，非缺陷但影响"第一项目完整支持"声明） |

## 四、明确的非缺陷（不要过度修复）

- GatewayForwarder 不做授权决策 = 正确边界（保持）。
- TEST-ONLY SecurityAccess / SIMULATED witness = 诚实分层（保持，标注）。
- Runtime API v1 ABI 冻结 + v2/v3 加法兼容 = 兼容性资产（保持）。
- 单进程租约、POSIX same-host = G1 范围正确的裁剪（保持）。

## 五、建议收口顺序（按"开源 + 第一项目"叙事优先级）

1. **立即做（P2，低成本高回报）**：P2-1 许可落地、P2-2 跨仓 CI（OVB 构建 .so → AegisDrive E2E job，WSL/容器内 vcan）、P2-3 共享库版本化发布、P2-7 README 快照修正、P2-6 AegisDrive 车辆包入 OVB。
2. **答辩前做（P1-1 + AegisDrive 侧）**：OTA 执行接线——把 AegisDrive vehicle.Adapter/OTA executor 映射到 OVB G3-M8 编程链（A/B 槽位由适配层表达），证据 stamp 从 SIMULATED 变 OVB_RUNTIME。
3. **规划期（P0，需 OVB 新 CR / G6）**：P0-1 远程传输（HTTP/gRPC transport，或 wire 协议网关）、P0-3 受控故障注入动作集、P0-4 网络损伤参数化。P0-2 建议不做"无线仿真"，而做"受控事件输入 + witness provider 接口"（与论文 S3 口径一致，成本低一个量级）。
4. **明确不做的**：P0-5 墙上时钟语义（与 OVB 确定性定位冲突，时延测量留在系统边界）；P1-3/P1-4 分布式与车队（超出第一项目范围，登记为未来能力）。
