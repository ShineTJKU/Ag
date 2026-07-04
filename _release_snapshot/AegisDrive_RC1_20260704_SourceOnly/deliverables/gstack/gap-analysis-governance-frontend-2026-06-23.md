# AegisDrive 链上治理板块 & 前端缺失功能差距分析

**日期**：2026-06-23
**场景**：产品评审（差距分析）
**参与成员**：产品官（gstack-product-reviewer）

---

## 📌 TL;DR（执行摘要）

- 整体结论：🔴 **链上治理三层脱节** — 10 个合约已部署但 Go 后端 0 调用，治理查询层 100% 假数据，前端 3 个核心页面完全缺失
- 最致命问题：governance_extra.go 的 9 个接口全部返回硬编码假数据，上线后管理员看到的全是假数据
- 最紧急前端 gap：用户管理、OTA Release 管理、车队总览三个页面完全缺失，但后端 API 都有真实实现
- 架构层面缺失：Go 后端没有链上合约交互层（无 ethclient、无 ABI binding、无交易签名管理）
- 下一步：P0 共 7 项必须完成才能上线

---

## 🎯 核心结论卡片

| 项目 | 内容 |
|------|------|
| Go / No-Go | 🔴 No-Go（当前状态不可上线） |
| 严重度分布 | 🔴 3 / 🟠 7 / 🟡 6 / 🟢 7 |
| 合约利用率 | 10 个合约，0 个被后端调用（0%） |
| 治理后端 stub 率 | 9/9 接口返回假数据（100%） |
| 前端缺失页面 | 3 个完全缺失 + 5 个功能不完整 |
| 关键行动项 | 7 条 P0 + 8 条 P1 |
| 建议负责人 | 后端工程师（链上交互层）+ 前端工程师（3 个新页面） |

---

## 1. 产品官核心结论

### 🔍 产品官（产品评审）

**核心判断**：项目"链上治理"目前是三层脱节 — 链上有 10 个合约、Go 后端完全不调、前端看着假数据。这不是"部分功能未实现"，而是整个治理体系的链上能力处于完全闲置状态。同时前端有 3 个企业级后台必备页面（用户管理、OTA Release 管理、车队总览）完全缺失，但对应的后端 API 都有真实实现，属于纯前端工作量。

**关键建议**：
1. 优先建 Go 链上合约调用基础设施层（ethclient + ABI binding + 交易签名），这是所有链上功能落地的前置条件
2. governance_extra.go 必须 100% 重写，从 MySQL 真实数据 + 链上 resolveEntity 读取，不能有一行硬编码
3. 前端三个缺失页面（用户管理 / OTA Release / 车队总览）可以立即开工，后端 API 已就绪
4. GovernanceView 需从"只读看板"升级为"可操作治理中心"，governance.ts 已定义所有写操作 API 函数但 UI 没调用

---

## 2. 链上治理板块分析

### 2.1 合约能力 vs 后端调用情况（逐合约审计）

| # | 合约 | 链上能力 | 后端实际行为 | 利用率 |
|---|------|---------|-------------|--------|
| 1 | EntityIdentityRegistry | registerEntity / resolveEntity / revokeEntity / **rotateKey** / **updateTrustScore** / **hasPermission** | governance.go 只写 MySQL 不调链上；6 个能力中 4 个完全未暴露 | **0%** |
| 2 | AuthorizationAuditRegistry | recordAuthorizationAudit / getAuditRecord | 授权操作返回硬编码假数据，不调链上 | **0%** |
| 3 | FirmwareReleaseRegistry | releaseFirmware | OTA publish 有 MinIO+DB 但不调链上 | **0%** |
| 4 | OtaAccessGrantRegistry | grantAccess | CreateAccessGrant 返回硬编码 `AG-001` | **0%** |
| 5 | GatewayEvidenceAnchorRegistry | anchor evidence | evidence_extra.go 全 stub | **0%** |
| 6 | EventAuditLog | 通用事件审计 | 完全未调用，审计只写 MySQL 不上链 | **0%** |
| 7 | V2XTrustRegistry | registerEntity / revokeEntity / updateReputation / getEntity | 完全未调用 | **0%** |
| 8 | V2XEventEvidenceRegistry | V2X 事件证据 | 完全未调用 | **0%** |
| 9 | DigitalKeyRegistry | issueKey / revokeKey / getKey | 完全未调用，前端读 MySQL 不读链 | **0%** |
| 10 | DigitalKeyAccessEvidenceRegistry | 访问证据 | 完全未调用 | **0%** |

### 2.2 "假数据"问题严重度评估

**严重度：P0 — 系统性失信**

governance_extra.go（226 行）是 100% 硬编码假数据，覆盖 9 个核心接口：

| 接口 | 返回内容 |
|------|---------|
| ListGovernanceEntities | 2 个写死 entity（ENT-001, ENT-002） |
| ListIdentities | 1 个写死 DID |
| GetIdentity | 拼接 `"did:aegis:" + entityID` |
| ListTrustedNodes | 2 个写死 node |
| ListAuthorizations | 1 个写死 GRANT-001 |
| ListAuthorizationsExpiring | 1 个写死 expiring 授权 |
| GetAuthorization | 拼接 grantID 返回固定结构 |
| ListRevocations | 1 个写死 REV-001 |
| GetTrustView | 1 个写死 95 分信誉 |
| AuthorizePublisher | 接收请求但返回固定 `GRANT-PUB-001` |
| AuthorizeVehicle | 接收请求但返回固定 `GRANT-VEH-001` |

同样问题存在于 evidence_extra.go（6 接口全 stub）和 ota_extra.go（access grants + campaigns 全 stub）。

### 2.3 链上治理还需要哪些板块

#### P0 — 不做就不能上线

**1. 链上合约调用基础设施层（Go 侧）**
- 新建 `internal/infrastructure/chain/` 模块
- ethclient 连接管理（连 Besu RPC）
- 合约 ABI 绑定（abigen 生成 Go binding）
- 交易签名 + nonce 管理（GOVERNANCE_ROLE / ANCHOR_WRITER_ROLE / AUDITOR_ROLE 账户）
- 交易回执查询 + 事件日志解析
- **理由**：没有这层，10 个合约就是 10 个摆设

**2. EntityIdentityRegistry 全功能落地**
- registerEntity → 写 MySQL 后调链上
- resolveEntity → 替换 GetTrustView 硬编码
- revokeEntity → UPDATE MySQL 后调链上
- rotateKey → **新增 API + 前端入口**（密钥轮换是车联网安全核心操作）
- updateTrustScore → **新增 API + 前端入口**
- hasPermission → middleware 层链上权限二次校验
- **理由**：治理体系基石合约，注册不落链 = 链上不知道谁是合法实体

**3. 治理查询层去 stub 化（governance_extra.go 重写）**
- ListGovernanceEntities → 查 MySQL + 链上 resolveEntity
- ListAuthorizations / Expiring → 查 MySQL ota_key_grants + vehicle_gateway_bindings
- GetTrustView → 调链上 resolveEntity()
- ListRevocations → 查 MySQL operator_audit_logs
- AuthorizePublisher/Vehicle → 调链上 + 写 MySQL + 写审计
- **理由**：治理页面展示全是假数据，上线后管理员决策基于虚假信息

#### P1 — 应该做

**4. AuthorizationAuditRegistry 落地**
- 授权操作成功后调 recordAuthorizationAudit()
- 新增 API 查链上审计记录
- 前端增加审计追溯面板（tx_hash + block_number）

**5. FirmwareReleaseRegistry + OtaAccessGrantRegistry 落地**
- OTA publish 后调 releaseFirmware()
- CreateAccessGrant 改为调 grantAccess()
- 前端 OTA Release 管理页显示链上注册状态

**6. 证据锚定真实化**
- evidence_extra.go 的 AnchorEvidence/BatchAnchor/RecoverPending/TamperCheck 全部重写
- 调链上 GatewayEvidenceAnchorRegistry.anchor()
- TamperCheck 对比链上 hash 与本地 hash

**7. DigitalKeyRegistry 落地**
- 新增 API：issue / revoke / getKey
- 前端 DigitalKeyView 从只读升级为可操作

#### P2 — 可以做

**8. V2XTrustRegistry + V2XEventEvidenceRegistry 落地**
**9. 合约角色管理面板**（AccessControl 角色分配 UI）
**10. 链上事件订阅 + 实时通知**（WebSocket 推送）

---

## 3. 前端缺失功能分析

### 3.1 有 API 但无前端页面的 Gap

| # | 后端 API | 前端状态 | Gap |
|---|---------|---------|-----|
| 1 | /auth/users, /auth/roles, /auth/permissions | **无页面** | 无法管理后台用户 |
| 2 | /ota/releases/* (upload/list/publish/revoke/anchor/delete) | **无页面** | 无法管理固件包 |
| 3 | /ota/campaigns (list/create/start/pause/revoke) | **只有详情页** | 无列表和创建入口 |
| 4 | /fleet/vehicles, /fleet/gateways, /fleet/topology, /fleet/live-status 等 8 个 | **无列表页** | 无法看车队全貌 |
| 5 | /governance/audit | **API 函数存在但没调用** | 审计日志无处展示 |
| 6 | /governance/trusted-nodes | **API 函数存在但无 UI** | 可信节点列表无处看 |
| 7 | /governance/authorizations/{id} | **无详情页** | 无法查看授权完整详情 |
| 8 | /governance/revocations | **API 函数存在但无 UI** | 撤销记录无处看 |

### 3.2 有页面但功能不完整

| 页面 | 当前状态 | 缺失功能 |
|------|---------|---------|
| **GovernanceView** | 纯只读展示 | 无注册/撤销/授权/密钥轮换/信任调整入口；无审计日志/可信节点/撤销记录面板 |
| **EvidenceView** | 有 3 个运维按钮 | 缺单条锚定/待锚定列表/恢复待处理/批次列表；后端全 stub |
| **DigitalKeyView** | 只读看板 | 无法签发/撤销钥匙；数据来自 runtime API 非链上 |
| **V2xView** | 候选池表格 | 无链上信任状态；候选确认不上链 |
| **OtaCampaignView** | 只有详情页 | 无列表/创建/操作入口；后端 campaigns API 全 stub |

### 3.3 前端缺失功能（按优先级排序）

#### P0 — 企业级后台必须有的运维/管理功能

**1. 用户管理页面（UserManagementView）**
- 路由 /admin/users（已配权限但缺组件）
- 用户列表 + 创建 + 停用/启用 + 角色/权限展示
- **理由**：API 完备且是真实 DB，只差前端页面。企业后台最低门槛

**2. OTA Release 管理页面（OtaReleaseView）**
- 路由 /ota/releases
- Release 列表 + 上传 + 发布 + 撤销 + 链上锚定 + 删除 + chunks 查看
- **理由**：后端 ota.go 有完整真实实现（MinIO+DB+hash），前端无入口

**3. 车队总览页面（FleetOverviewView）**
- 路由 /fleet
- 车辆列表 + 网关列表 + 拓扑 + 实时状态 + OTA 分发 + 安全流
- 点击 VIN → 跳转详情页
- **理由**：8 个 fleet API 有真实实现，前端只有详情页

**4. GovernanceView 补全写操作**
- 实体表格行增加"撤销"按钮
- 增加"注册实体"表单
- 增加"授权发布者/车辆"入口
- 授权列表增加"撤销"按钮
- 增加审计日志/可信节点/撤销记录面板
- **理由**：governance.ts 已定义所有写操作 API 函数，UI 没调用

#### P1 — 应该做

**5. OTA Campaign 管理页面**（列表 + 创建 + 操作）
**6. EvidenceView 补全运维操作**（单条锚定 + 待锚定列表 + 恢复待处理 + 批次列表）
**7. DigitalKeyView 升级为可操作**（签发/撤销/链上状态）
**8. 密钥轮换功能**（EntityIdentityRegistry.rotateKey 前端入口）
**9. 审计日志展示**（独立页面或 GovernanceView Tab）

#### P2 — 可以做

**10. 区块链浏览器增强**（合约交互/事件日志/交易详情）
**11. 仪表盘告警与通知中心**（复用 alarm store）
**12. 网关运行时详情页**
**13. 报告/部署页面重新定位**（从测试工具改造为运维报告，或移除）

---

## 4. 综合优先级建议

### P0 — 必须做（7 项）

| # | 项目 | 类别 | 理由 |
|---|------|------|------|
| 1 | Go 链上合约调用基础设施层 | 后端/链上 | 10 个合约 0 调用，没有这层一切链上功能都是空谈 |
| 2 | governance_extra.go 去 stub 化 | 后端 | 治理查询层 100% 假数据，上线后管理员看到的全是假的 |
| 3 | EntityIdentityRegistry 全功能落地 | 后端/链上 | 治理基石：注册/撤销/解析/密钥轮换/信任更新/权限检查 |
| 4 | 用户管理页面 | 前端 | API 完备（真实 DB），只差前端。企业后台最低门槛 |
| 5 | OTA Release 管理页面 | 前端 | 后端 ota.go 有完整真实实现，前端无入口。核心运维功能 |
| 6 | 车队总览页面 | 前端 | 8 个 fleet API 有真实实现，前端只有详情页 |
| 7 | GovernanceView 补全写操作 | 前端 | 治理只读不可操作 = 摆设。API 函数已定义 |

### P1 — 应该做（8 项）

| # | 项目 | 类别 | 理由 |
|---|------|------|------|
| 8 | evidence_extra.go 去 stub 化 | 后端 | 证据运维 6 接口全 stub，篡改检测形同虚设 |
| 9 | AuthorizationAuditRegistry 落地 | 后端/链上 | 授权操作不上链 = 无不可篡改授权证据 |
| 10 | FirmwareReleaseRegistry + OtaAccessGrantRegistry 落地 | 后端/链上 | OTA 安全链路断裂 |
| 11 | ota_extra.go 去 stub 化 | 后端 | campaigns + access grants 全 stub |
| 12 | OTA Campaign 管理页面 | 前端 | 只有详情页，无列表/创建/操作 |
| 13 | EvidenceView 补全运维操作 | 前端 | 缺 4 个操作按钮 + 待锚定/批次面板 |
| 14 | DigitalKeyRegistry 落地 + DigitalKeyView 升级 | 后端+前端 | 数字钥匙签发/撤销不上链 |
| 15 | 审计日志展示 | 前端 | 有真实数据但前端没展示，合规要求 |

### P2 — 可以做（7 项）

| # | 项目 | 类别 | 理由 |
|---|------|------|------|
| 16 | V2XTrustRegistry + V2XEventEvidenceRegistry 落地 | 后端/链上 | V2X 信任上链，未来扩展 |
| 17 | 合约角色管理面板 | 前端 | AccessControl 角色分配需 CLI |
| 18 | 链上事件订阅 + 实时通知 | 后端+前端 | 实时感知治理事件 |
| 19 | 区块链浏览器增强 | 前端 | 合约交互/事件日志 |
| 20 | 仪表盘告警与通知中心 | 前端 | 主动告警 |
| 21 | 网关运行时详情页 | 前端 | 网关独立运维视图 |
| 22 | 报告/部署页面重新定位 | 前端 | 测试工具改造或移除 |

---

## ✅ 行动清单

| # | 行动 | 负责方 | 紧急度 | 期望完成 |
|---|------|--------|--------|---------|
| 1 | 新建 `internal/infrastructure/chain/` 模块，ethclient + ABI binding + 交易签名 | 后端 | P0 | 上线前 |
| 2 | governance_extra.go 9 个接口 100% 重写，查 MySQL + 调链上 | 后端 | P0 | 上线前 |
| 3 | EntityIdentityRegistry 6 个能力全部落地为 API + 前端入口 | 后端+前端 | P0 | 上线前 |
| 4 | 新建 UserManagementView（/admin/users），对接已有 API | 前端 | P0 | 上线前 |
| 5 | 新建 OtaReleaseView（/ota/releases），对接已有 API | 前端 | P0 | 上线前 |
| 6 | 新建 FleetOverviewView（/fleet），对接 8 个 fleet API | 前端 | P0 | 上线前 |
| 7 | GovernanceView 补全写操作按钮 + 审计/可信节点/撤销记录面板 | 前端 | P0 | 上线前 |
| 8 | evidence_extra.go 6 个接口去 stub，调链上锚定 | 后端 | P1 | 上线后第一迭代 |
| 9 | AuthorizationAuditRegistry 授权审计上链 | 后端 | P1 | 上线后第一迭代 |
| 10 | ota_extra.go campaigns + access grants 去 stub | 后端 | P1 | 上线后第一迭代 |

---

## ⚠️ 待完善 / 已知局限

- 本次分析基于代码静态审查，未运行时验证合约 ABI 调用的具体参数格式
- abigen 工具链在 Besu 上的具体配置步骤需进一步调研
- 合约角色账户（GOVERNANCE_ROLE 等）的私钥管理方案需设计（目前部署时用的是什么账户未确认）
- 前端页面设计的详细 wireframe 不在本次分析范围内
- ReportsView 和 DeploymentView 的去留需要用户明确决策

---

## 📚 成员产出索引

- gstack-product-reviewer（产品官）原始产出：完整差距分析报告，涵盖 10 合约逐合约审计、governance_extra.go 逐接口 stub 分析、前端 8 项 gap 分析、22 项优先级建议

---

> 本报告由软件工坊 AI 协作生成，关键决策请由工程负责人复核。
