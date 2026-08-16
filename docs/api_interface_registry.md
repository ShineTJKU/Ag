# AegisDrive API 接口注册表

> 版本: v1.0 | 日期: 2026-06-27

---

## 一、概述

所有 AegisDrive 接口在此统一登记生命周期、归属分类、Dashboard 使用权限。

### 生命周期

| 状态 | 说明 |
|---|---|
| ACTIVE | 正式使用中 |
| DEPRECATED | 已废弃，保留兼容 |
| INTERNAL | 内部调试/开发用 |
| PLANNED | 计划中，未实现 |

### 归属 (Owner)

| 归属 | 说明 |
|---|---|
| dashboard | Dashboard 首页使用 |
| vehicle | 车辆管理/单车详情 |
| gateway | Gateway 安全网关 |
| ota | OTA 固件管理 |
| digital-key | 数字钥匙 |
| v2x | 车路协同 |
| evidence | 证据审计 |
| governance | 链上治理 |
| debug | 调试/测试 |
| settings | 系统设置 |
| system | 系统级 |

---

## 二、接口统计

| 服务 | 总计 | ACTIVE | INTERNAL | DEPRECATED | PLANNED |
|---|---|---|---|---|---|
| Cloud API | 96 | 92 | 4 | 0 | 0 |
| Gateway API | 16 | 11 | 5 | 0 | 0 |
| Simulator API | 12 | 12 | 0 | 0 | 0 |
| **合计** | **124** | **115** | **9** | **0** | **0** |

---

## 三、Dashboard 使用的接口 (usedByDashboard = true)

| 接口 | 路径 | 用途 |
|---|---|---|
| runtime/matrix | GET /api/v1/runtime/matrix | 全服务状态矩阵 |
| system/health | GET /api/v1/system/health | 系统健康 |
| fleet/status | GET /api/v1/fleet/status | 车队聚合状态 |
| fleet/gateway-bindings | GET /api/v1/fleet/gateway-bindings | 绑定关系 |
| fleet/security-stream | GET /api/v1/fleet/security-stream | 安全事件流 |
| evidence/status | GET /api/v1/evidence/status | 证据状态 |
| evidence/pending | GET /api/v1/evidence/pending | 待锚定列表 |
| chain/status | GET /api/v1/chain/status | 链状态 |
| chain/block/latest | GET /api/v1/chain/block/latest | 最新区块 |
| besu/block/latest | GET /api/v1/besu/block/latest | Besu 区块 |
| besu/validators | GET /api/v1/besu/validators | 验证者列表 |
| governance/identities | GET /api/v1/governance/identities | 身份列表 |
| governance/authorizations | GET /api/v1/governance/authorizations | 授权列表 |
| governance/revocations | GET /api/v1/governance/revocations | 撤销列表 |
| digital-key/status | GET /api/v1/digital-key/status | DK 状态 |
| v2x/candidates | GET /api/v1/v2x/candidates | V2X 候选池 |
| gateway/health | GET /gateway/health | Gateway 健康 |
| gateway/profile | GET /gateway/profile | Gateway Profile |
| simulator/health | GET /simulator/health | Simulator 健康 |

---

## 四、禁止 Dashboard 使用的接口

| 接口 | 原因 |
|---|---|
| /simulator/cockpit/state | 单车 telemetry（车速/电量/档位/车门等） |
| /simulator/state | 完整状态，含单车信号 |
| /simulator/signals | 写入信号，测试用 |
| /simulator/scenarios/apply | 测试场景，测试用 |
| /fleet/vehicles | 完整列表，数据量大 |
| /fleet/gateways | 完整列表，数据量大 |

---

## 五、INTERNAL 接口

| 接口 | 说明 |
|---|---|
| /deployment/status | 部署检查（开发者工具） |
| /reports/runs | 测试运行列表（开发者工具） |
| /reports/latest | 最新报告（开发者工具） |
| /reports/files/{name} | 报告文件（开发者工具） |
| /evidence/verify-chain | 证据链验证（调试工具） |
| /evidence/tamper-check | 篡改检测（调试工具） |
| /gateway/digital-key/evaluate | DK 简化评估（Simulator 调用） |
| /gateway/ota/install (简化) | OTA 简化安装（Simulator 调用） |
| /gateway/v2x/evaluate (简化) | V2X 简化评估（Simulator 调用） |

---

## 六、接口注册表文件

- **前端**: `apps/console-web/src/config/apiRegistry.ts`
- **类型**: `ApiRegistryEntry` (id, domain, name, method, path, lifecycle, owner, description, usedByDashboard, safeToCallFromUi, notes)
- **分组函数**: `getApisByDomain()`, `getApisByLifecycle()`, `getDashboardApis()`


---

## 七、Verified Contract Deltas（AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1，2026-08-16）

> 本注册表 v1.0（2026-06-27）的接口统计（96/124）已过时：生产 Router 现注册 **176** 条
> 可达路由（cloud-api-go 161 + gateway-v2 5 + vehicle-ingress 6 + keri-verifier 3 +
> projection-worker 1）。**执行事实来源 = 生产 Router**（apps/cloud-api-go/internal/http/router.go），
> 机器可读快照见 `docs/api-contract/API_CONTRACT_SNAPSHOT_V1.json`（CI diff 基线，规则见
> `docs/api-contract/README.md`）。

验收修复产生的**行为契约变更**（全部经实时验证 + 独立审计重放 881/881 PASS）：

| 接口 | 变更后契约 |
|---|---|
| POST /api/v1/ota/campaigns/{id}/start | 无 grant → 403 BLOCKED（reason=NO_GRANT），campaign 保持 READY |
| POST /api/v1/ota/campaigns/{id}/revoke | 200 status=CANCELLED（规范终态；不再返回 REVOKED） |
| POST /api/v1/ota/campaigns/{id}/pause | 非法状态转移 → 409 CAMPAIGN_STATE（收敛至 otacampaignsvc.Transition） |
| POST /api/v1/ota/campaigns/{id}/actions | 未知 campaign → 404；状态机违例 → 409 CAMPAIGN_STATE |
| POST /api/v1/ota/campaigns | 响应 status=DRAFT（规范枚举） |
| POST /api/v1/ota/access-grants | 新增可选 scope（OTA_INSTALL|KEY_DECRYPT，默认 OTA_INSTALL） |
| GET /api/v1/governance/authorizations/{grantId} | 修复（legacy key-grant 分支不再引用不存在列） |
| POST /api/v1/governance/authorizations/{id}/revoke | 支持 governance_authorization_grants 撤销（→ REVOKED） |
| POST /api/v1/auth/login | DISABLED 账号 → 403 ACCOUNT_DISABLED |
| POST /api/v1/auth/logout | 生效：同一 JWT 在 logout 后 → 401（token 现携带 jti） |
| POST /api/v1/digital-key/ops/requests | 重复 request_id → 409 CONFLICT |
| POST /api/v1/digital-key/authorizations | 非法 valid_from/valid_until → 400 VALIDATION_ERROR |
| POST /api/v1/gateways/enroll | 绑定冲突门禁覆盖 BOUND/PENDING（DEC-07 规范状态） |
| POST /api/v1/evidence/batch-anchor | 非规范（非 64-hex）哈希行被跳过，不再 500 |

完整缺陷登记（F-001..F-049，含 P2 观察）与修复提交见：
`evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/final/FINDINGS.md`。
