# AegisDrive 项目基线（Baseline）

Baseline: v1.0（2026-08-06 建立受控索引）
状态: BASELINED（索引层）

本目录是**受控索引**，不是文档副本。它声明哪些文档是权威来源、产品的
边界是什么、谁可以修改什么。基线变更必须通过 Change Request（CR-002 及以后）。

## 修改权限

```text
docs/baseline/README.md    → 只能通过 CR 修改
本索引指向的权威文档      → 只能通过 CR 修改
```

## 一、权威来源索引

| 基线主题 | 权威文档 | 说明 |
|----------|----------|------|
| 产品目标与边界 | `docs/AegisDrive_Project_Manual.md` | 项目手册，产品范围总述 |
| 系统架构 | `docs/architecture/system_architecture.md` | 运行边界与架构 |
| 协议契约 | `docs/protocols/` | docker_network、runtime_status、evidence_integrity、gateway_signed_request 等 |
| API 契约 | `docs/api_interface_registry.md`、`docs/API_REFERENCE.md` | 前后端接口注册表 |
| 数据模型 | `contracts/contracts/`、`infra/besu/genesis.json` | 链上模型以合约源码为准 |
| 部署拓扑 | `docs/deployment/`、`infra/docker/` | compose 文件为配置权威 |
| 验收门禁 | `docs/verification/release_gate_checklist.md` | release gate 定义 |
| 测试计划 | `docs/testing/test_plan.md` | 测试体系定义 |
| 设计文档 | `docs/design/`、`docs/architecture/` | 已批准设计的当前状态 |
| 治理规则 | `docs/governance/policies/` | 操作铁律、边界、证据规范 |
| 项目管理 | `docs/project-management/` | 状态、路线图、风险、决策 |

## 二、产品边界

### 负责（In Scope）

- 车辆安全网关（身份、授权、签名、消息信封、协议契约）
- 证据链（事件证据、哈希链、Merkle 锚定、链上锚点）
- OTA / DigitalKey / V2X 全流程
- 云端控制面（cloud-api-go、cloud-workers-go）
- 车辆接入（ingress、signal hub、digital twin）
- 控制台与座舱（console-web、Qt cockpit、C++ gateway）
- 基础设施编排（Docker / Besu QBFT / K8s）
- 验证体系（合约测试、回归、门禁、密钥扫描、TARA）

### 不负责（Out of Scope）

- 完整 AUTOSAR 实现
- 任意量产 ECU 二进制运行
- 云端交通系统 / 真实路侧设施
- 替代供应商硬件模型
- 凭空模拟缺失外部系统（模拟器仅开发/演示，不进生产安全路径）

详细边界：`docs/governance/policies/boundary-contract.md`

## 三、能力树（当前进度的事实源）

能力树的唯一权威状态文件：

```text
docs/project-management/capabilities.yaml
```

进度统计按「已接受能力」计算，不按代码量。

## 四、基线变更流程

1. 需要改变基线（接口/模型/拓扑/验收/依赖/安全边界）→ 提交 CR 到
   `docs/governance/change-requests/`
2. CR AUTHORIZED 后才允许编码
3. 实现 → 审计 → 证据归档 → 更新 capabilities.yaml 与 PROJECT.yaml
4. 基线文档变更随 CR 提交一起进入同一提交序列（governance 提交在前）

## 五、版本历史

| 版本 | 日期 | 变更 | 授权 |
|------|------|------|------|
| v1.0 | 2026-08-06 | 建立受控索引，声明权威源与边界 | CR-002 |
