# Trusted Gateway v3 — 可信车辆安全网关（KERI+链双状态确认 + OVB 衔接 + 演示控制台）

`apps/trusted-gateway-v3` 是依据
[`docs/demo/AEGISDRIVE_OVB_TRUSTED_SECURITY_DEMO_DESIGN.md`](../../docs/demo/AEGISDRIVE_OVB_TRUSTED_SECURITY_DEMO_DESIGN.md)
实现的新版可信车辆安全网关。它把设计书第 5-7 节的**双决策模型**
（KERI 身份连续性 + 链上治理状态 + 车辆绑定 + Trust + Runtime Policy）
落成车辆侧可执行的硬门禁决策链，并提供可视化演示控制台。

## 与 gateway-v2 的关系

- gateway-v2（`apps/aegistrust-gateway-go`）是既有交付；v3 是演示/增强线。
- v3 修复了 v2 授权门的两处缺口（见 2026-08-15 审计）：
  1. **KERI 状态字段映射**：v2 的 `HTTPControlState` 用 `json:"seq"` 解析，
     keri-verifier 实际返回 `"sequence"` → 生产正路径 seq 恒为 0。
     v3 的 `KeriHTTPProvider` 按真实响应契约解析（`internal/truth/truth_test.go`
     有回归测试）。
  2. **链上治理状态消费**：v2 授权门只有 KERI 单状态；v3 新增
     Governance 门（chainHead.status / controlEpoch / sequence / SAID 比对），
     链不可达 → BLOCKED，无 optimistic ALLOW（CR-008 D-7）。
- v3 决策链的 fork 语义：KERI fork → **FREEZE**（即使 Trust=100）。

## 目录结构

```text
cmd/gateway/           入口（装配 config → truth → chain → vehicle → console）
internal/config/       环境配置（fail-closed）
internal/gate/         决策链：envelope→keri→governance→binding→trust→policy
internal/truth/        truth 边界：HTTP 真实客户端 + SIMULATED demo provider
internal/vehicle/      OVB HTTP 桥客户端 + simulator 执行后端
internal/scenario/     设计书 §9-10 的 6 个演示场景
internal/console/      演示控制台（Go embed 静态 UI + decide API + 场景/状态覆盖）
bridge/ovb-bridge/     OVB 侧 HTTP 桥进程参考实现（C++，Linux 部署）
```

## 快速开始（演示模式，无需云端）

```powershell
# 构建
cd apps/trusted-gateway-v3
go build ./cmd/gateway

# 运行（SIMULATED truth，决策链完整可演示）
$env:AEGIS_LISTEN_ADDR="127.0.0.1:8090"
$env:AEGIS_GATEWAY_ID="gw-01"
$env:AEGIS_VEHICLE_ID="vehicle-01"
$env:AEGIS_TRUST_ANCHOR_PEM="demo-anchor"
$env:AEGIS_DEMO_TRUTH="1"
$env:AEGIS_VEHICLE_BACKEND="simulator"
.\gateway.exe
```

打开 http://127.0.0.1:8090 ：

- 左侧选择演示场景（正常 OTA / 治理已撤销 / KERI 状态异常 / 非法绑定 / 低信任 / 动态信誉）
- 或自定义请求参数 + 状态覆盖（KERI 状态、链状态、Trust 分数、绑定 Gateway）
- 右侧实时展示决策链：Envelope → KERI → Governance → Binding → Trust → Policy → 决策 → 车辆执行

## 与云端真实交互（生产模式）

```powershell
$env:AEGIS_LISTEN_ADDR="127.0.0.1:8090"
$env:AEGIS_GATEWAY_ID="gw-01"
$env:AEGIS_VEHICLE_ID="vehicle-01"
$env:AEGIS_TRUST_ANCHOR_PEM="<cloud-signer-pem>"
# 真实服务地址：
$env:AEGIS_KERI_VERIFIER_URL="http://keri-verifier:8082"     # GET /v1/aids/{aid}/state
$env:AEGIS_CHAIN_GOVERNANCE_URL="http://governance-bridge:8091" # POST /v1/governance/head
$env:AEGIS_CLOUD_API_URL="http://cloud-api:8001"             # binding/trust/policy 读模型
# 车辆执行后端：ovb（连 OVB 桥）或 simulator
$env:AEGIS_VEHICLE_BACKEND="ovb"
$env:AEGIS_OVB_BRIDGE_URL="http://<ovb-host>:9301"
.\gateway.exe
```

任何服务不可达 → 对应门 BLOCKED，决策为 BLOCKED，不会伪造 ALLOW。
界面 header 显示 `source=cloud` 或 `source=simulated`，执行结果标注
`provider=ovb|simulator`，诚实区分真实与模拟。

## OVB 衔接

OVB 是 Linux/POSIX 平台（SocketCAN/vcan/QEMU），Runtime API 是进程内
C ABI（`libs/runtime-api`）。v3 通过**自定义 HTTP/JSON 桥协议**衔接：

```text
Trusted Gateway v3 (Go, 任意平台)
        │  HTTP/JSON v1
        ▼
ovb-gateway-bridge (C++, Linux OVB host)
        │  libovb_runtime_api (C ABI, 进程内)
        ▼
OVB Runtime API v2（vehicle-config 会话：信号读写 / UDS / 帧写入）
```

- 桥进程参考实现：`bridge/ovb-bridge/ovb_gateway_bridge.cpp`（含 CMake，
  在 OVB 构建树内链接 `OpenVehicleBench::runtime_api`）。
- 桥协议契约与 Gateway 侧客户端：`internal/vehicle/ovb.go`
  （契约测试 `internal/vehicle/vehicle_test.go` 用 httptest 对协议形状做回归）。
- OVB 桥不可达 → 执行结果 BLOCKED；`provider=ovb` 永不伪装成 simulator。

## 决策链语义

```text
ALLOW iff (全部 PASS)
  envelope 绑定字段完整
  AND KERI: status==ACTIVE && !fork && sequence==请求引用
  AND Governance: chainHead.status==ACTIVE
       && chainHead.sequence==KERI sequence
       && chainHead.controlEpoch==capability epoch
       && (chainHead.eventSaidRef=="" || ==本地 KEL event_digest)
  AND Binding: gateway==绑定网关 && actor 已绑定车辆
  AND Trust: score >= required
  AND Policy: permitted
否则 → DENY；服务不可达 → BLOCKED；KERI fork → FREEZE
```

测试覆盖（`internal/gate/gate_test.go`）：happy path ALLOW、治理撤销、
KERI stale、KERI fork FREEZE、sequence/epoch/SAID mismatch、非法绑定、
低信任、策略拒绝、KERI 不可达 BLOCKED、治理 provider 缺失 BLOCKED、
envelope 不完整。

## 运行冒烟（PS 脚本）

```powershell
scripts/run_demo.ps1
```

启动 demo 模式网关并跑一遍 normal-ota / governance-revoked / illegal-binding
三个场景的 API 断言。
