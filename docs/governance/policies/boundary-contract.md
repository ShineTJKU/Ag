# AegisDrive 边界契约（Boundary Contract）

Last updated: 2026-08-06
权威规则文件。定义四类边界：产品、架构、任务、提交。

## 一、产品边界

### AegisDrive 负责

- 车辆安全网关：身份、授权、签名请求、消息信封、协议契约
- 证据链：事件证据、哈希链、Merkle 锚定、链上锚点（Besu）
- OTA 全流程：策略、分块校验、解密、安装证明、审计
- DigitalKey：数字钥匙签发、授权、撤销、访问审计
- V2X：信任注册、事件证据、候选声誉评估
- 云端控制面：cloud-api-go、cloud-workers-go（evidence/anchor/ota/dk/v2x/command/telemetry/audit/soc）
- 车辆接入：ingress、signal hub、digital twin、simulator
- 控制台与座舱：console-web、Qt cockpit、C++ gateway runtime
- 基础设施编排：Docker / Besu QBFT / K8s
- 验证体系：合约测试、回归、验收门禁、密钥扫描、威胁建模（TARA）

### AegisDrive 不负责

- 完整 AUTOSAR 实现
- 任意量产 ECU 二进制运行
- 云端交通系统 / 车路协同真实路侧设施
- 替代供应商硬件模型
- 凭空模拟缺失的外部系统（模拟器仅用于开发/演示，不进入生产安全路径）
- 非本仓库的第三方产品功能

## 二、架构边界（组件职责）

| 组件 | 负责 | 不负责 |
|------|------|--------|
| gateway-cpp | 消息信封、签名、证据策略、API 服务器 | 合约逻辑、前端渲染 |
| cloud-workers-go | 链上锚定、工作流执行、SOC 处理 | 车辆信号采集 |
| vehicle-ingress-go | 车辆侧数据接入 | 云端业务规则 |
| console-web / qt-cockpit | 人机界面、工作流状态展示 | 业务规则强制执行 |
| contracts/ | 链上注册表与审计逻辑 | 链下策略执行 |
| signal-hub / digital-twin | 信号语义与孪生状态 | ECU 网络拓扑、执行器真值 |

架构权威文档：`docs/architecture/system_architecture.md` 及 `docs/protocols/` 下的
协议契约。组件越界行为属于架构偏差，需要 CR。

## 三、任务边界

任务包必须精确声明路径（见 `tasks/templates/TASK-template.md`）。

### 默认禁止路径（任何任务通用）

```text
docs/baseline/**
docs/governance/**        # 策略与 CR 只能由治理流程修改
evidence/archive/**
tasks/completed/**        # 历史任务不可改写
contracts/artifacts/**    # 生成物，由工具生成
artifacts/**              # 生成物
*.env、*.pem、*.key       # 秘密，永远禁止提交
```

### 默认允许路径（仅任务声明的范围）

```text
实现 Agent 只能修改任务包「允许修改」列出的路径。
「允许修改」未列出的任何路径，一律视为禁止修改。
```

## 四、提交边界

一个提交只表达一个工程意图。禁止混入以下组合：

- 治理授权 + 功能实现
- 接口设计 + 测试修复
- 正式证据 + 状态更新
- 跨能力切片的多个实现

标准提交序列（按顺序）：

```text
1. governance: CR 授权 / ADR 记录
2. audit:      实现前基线审计（可选）
3. feat/fix:   实现 + 测试（单一意图）
4. evidence:   正式证据归档 + manifest
5. chore:      状态更新（PROJECT.yaml / capabilities.yaml）
```

提交信息风格：遵循仓库现有约定，如
`feat(wp10): ...`、`fix(migration): ...`、`chore(governance): ...`。

## 五、越界判定表

| 现象 | 判定 | 处理 |
|------|------|------|
| 修改了任务包未允许的路径 | 越界 | 审计 Agent 标记 FAIL，提交拒绝 |
| 提交中混入无关变更 | 越界 | 拆分为独立提交 |
| 修改公共接口未走 CR | 越界 | 回退 + 补 CR |
| 测试失败却声称完成 | 造假 | 审计 Agent 标记 FAIL + 证据缺失 |
| 用 mock 掩盖未实现能力 | 造假 | 标记 BLOCKED 或降级状态 |
| 只改文档不实现 | 造假 | 标记 FAIL |
