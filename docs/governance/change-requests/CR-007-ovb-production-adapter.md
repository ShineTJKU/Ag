# CR-007 AegisDrive OpenVehicleBench 生产适配器（OVB Production Adapter）

| 字段 | 值 |
|---|---|
| 状态 | AUTHORIZED |
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED（2026-08-11 独立审计 ACCEPT，见 `docs/governance/audits/2026-08-11_g2-m13_ovb_adapter_final_audit.md`） |
| governance_commit | 见本 CR 提交记录 |
| 提交人 | 规划/收敛 Agent（依据 Product Owner 委托授权，G2-M13 任务书） |
| 授权日期 | 2026-08-11 |
| 关联能力 | vehicle-simulator / vehicle signal / diagnostic / OVB 集成 |
| 前置变更 | OpenVehicleBench CR-020（Runtime API v1）；OVB CR-021（证据工件锚定） |

## 1. 变更原因

AegisDrive 的车辆执行链此前全部为本地模拟（`apps/vehicle-simulator` 的
`AegisVehicleSignalBus` 本地造值），没有诊断栈（无 UDS/ISO-TP），没有任何外部
车辆执行平台。OpenVehicleBench 已完成 G2 系列：Runtime API v1（CR-020）是
AegisDrive 唯一允许消费的边界。本 CR 建立生产集成边界：

```text
AegisDrive (vehicle-simulator / 业务模块)
  -> OpenVehicleBenchAdapter (packages/ovb-adapter, 唯一集成边界)
  -> OVB Runtime API v1 C ABI (libovb_runtime_api_shared.so)
  -> OVB runtime -> DBC -> ISO-TP -> UDS -> 真实 vcan 数据面
```

## 2. 当前问题

1. `apps/vehicle-simulator/src/signal_bus.py` 本地维护 VSS 信号状态并落盘
   （state.json），是“本地造值”路径；没有外部权威后端。
2. AegisDrive 全仓库无 UDS/ISO-TP/OBD 实现（探索审计确认无 0x10/0x22/0x27
   服务实现），诊断能力为零。
3. `apps/aegistrust-gateway-go/internal/vehicle/adapter.go` 声明了
   `Adapter` 接口但无实现（OTA 槽位契约，非信号/诊断契约）。
4. 没有证据/结果与外部执行平台的关联模型；`ovb_evidence_query` 在 OVB
   base 上是 stub（已由 OVB CR-021 解决）。

## 3. 受影响范围

- 新增 `packages/ovb-adapter/`（新 Python 包：ctypes C ABI 绑定 + 适配器 +
  VSS<->OVB 信号映射 + 配置 + 失败语义映射）。
- 修改 `apps/vehicle-simulator/`（后端选择 seam：LEGACY_SIMULATION |
  OVB_RUNTIME；UDS/流量/录制/回放/结果/证据 HTTP 端点）。
- 新增受控资产：`packages/ovb-adapter/assets/`（DBC、VSS 映射、配置 JSON）。
- 新增测试：单元测试（失败路径/NRC/版本/会话隔离）与 E2E 验收脚本。
- 未改动：cloud-api-go / gateway-cpp / aegistrust-gateway-go / console-web /
  contracts / AAOS / 数据库 schema / 证据格式。

## 4. 不受影响范围

- `docs/baseline/**`、`docs/governance/policies/**`、`evidence/archive/**`、
  `tasks/completed/**`。
- AegisDrive 现有公共 API 契约不变；LEGACY 模式行为完全保持。
- 区块链/链上锚定设计不在本 CR 范围。

## 5. 设计决策

1. **唯一集成边界**：`packages/ovb-adapter/aegisdrive_ovb_adapter/` 是
   AegisDrive 唯一触碰 OVB 的模块；业务代码只见 VSS 路径、语义诊断结果、
   权威状态。CAN ID / DBC bit / ISO-TP / FF/CF/FC / STmin / 序列号不向
   业务层暴露。
2. **后端选择**：`AEGIS_OVB_VEHICLE_BACKEND=legacy|ovb`（默认 legacy）。
   OVB 为权威后端时无本地乐观回退；未映射信号显式 DISABLED；后端不可用
   显式 BLOCKED。
3. **结果映射**：OVB 六态（PASS/FAIL/ERROR/SKIPPED/DISABLED/BLOCKED）
   原样传递；UDS NRC 是合法诊断结果（保留 request SID / NRC / payload），
   不折算为传输/HTTP/内部异常。
4. **证据关联**：AegisDrive 操作 id <-> OVB operation id <-> OVB 证据工件
   （sealed trace path，OVB CR-021）；证据不可用时显式失败，绝不伪造。
5. **语言**：Python（与 vehicle-simulator 一致），ctypes 消费共享 C ABI；
   OVB 侧仅新增 SHARED 构建产物（OVB 已按 GOV-LEAN-01 完成，契约不变）。

## 6. 公共接口变化

- AegisDrive 侧新增（模拟器 HTTP）：
  `/simulator/uds/request`、`/simulator/traffic/events`、
  `/simulator/recording/start|stop`、`/simulator/replay/run|query`、
  `/simulator/operations/{id}`、`/simulator/evidence/{id}`、
  `/simulator/session/state|stop`、`/simulator/backend`。
- 现有端点 `/simulator/state`、`/simulator/signals` 在 OVB 模式下信号
  来自 OVB 权威后端；LEGACY 模式字节级兼容。
- OVB 公共契约不变（OVB_RUNTIME_API_VERSION=1）。

## 7. 状态机变化

无新增业务状态机。会话生命周期委托 OVB（CREATED -> CONFIGURED -> RUNNING
-> STOPPED / FAILED），适配器只透传。

## 8. 失败语义

- OVB 库不可用 -> BLOCKED（构造期 FailedBackend，所有操作 BLOCKED）。
- 版本不支持 -> 显式 OVB_API_VERSION_UNSUPPORTED，无静默降级。
- DBC 资产损坏/缺失 -> 显式失败，禁止执行。
- UDS NRC -> 合法诊断结果（FAIL + NRC），非基础设施错误。
- 证据不可用 -> 显式 EVIDENCE_UNAVAILABLE，不伪造。

## 9. 实现文件范围（允许修改）

```text
ALLOWED:
  packages/ovb-adapter/**                  （新增）
  apps/vehicle-simulator/src/main.py
  apps/vehicle-simulator/src/vehicle_backend.py   （新增）
  apps/vehicle-simulator/tests/**          （新增）
  docs/governance/change-requests/CR-007-*.md
  docs/governance/change-requests/README.md
  evidence/current/CR007-OVB-PRODUCTION-ADAPTER/**
FORBIDDEN: 其余全部（尤其 cloud-api-go、gateway-cpp、
  aegistrust-gateway-go、contracts、docs/baseline、policies、archive）
```

## 10. 测试要求

1. `python -m unittest discover -s packages/ovb-adapter/tests`（13 用例全过）。
2. E2E：`apps/vehicle-simulator/tests/ovb_e2e_acceptance.py`（WSL/Linux 真实
   vcan_ovb_a/vcan_ovb_b + 真实 libovb_runtime_api_shared.so + 真实
   vehicle-simulator 应用），17 步场景 + 多帧 UDS + 多会话隔离 + 版本失败 +
   失败关闭。
3. LEGACY 回归：`AEGIS_OVB_VEHICLE_BACKEND=legacy` 启动模拟器，状态/写信号
   行为不变；UDS 端点显式 DISABLED。

## 11. 证据要求

- `evidence/current/CR007-OVB-PRODUCTION-ADAPTER/<时间戳>/`：
  命令原文、输出、退出码、环境、manifest.sha256、metadata.json。
- E2E 输出必须含 17 步断言逐条 PASS 与最终 "ALL PASS"。

## 12. 回滚方案

回滚 = 还原本 CR 涉及文件并恢复 `AEGIS_OVB_VEHICLE_BACKEND` 默认 legacy；
LEGACY 路径无行为变化，模拟器功能不依赖本 CR 可独立运行。
