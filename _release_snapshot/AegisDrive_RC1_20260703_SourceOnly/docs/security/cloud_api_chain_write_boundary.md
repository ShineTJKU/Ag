# Cloud API Chain Write Boundary

> **定位**: Cloud API 是 AegisDrive 链写操作的唯一白名单代理层
> **原则**: 前端和外部用户不得直接调用 Besu 写接口

---

## 架构边界

```
                      ┌──────────────┐
                      │  Console Web  │  (前端，只读展示)
                      └──────┬───────┘
                             │ HTTP GET (只读查询)
                             ▼
┌─────────────────────────────────────────────────────────┐
│                     Cloud API (:8000)                    │
│                                                         │
│  ┌─────────────────────────────────────────────────┐   │
│  │              白名单代理层 (Write Boundary)         │   │
│  │  - request validation (请求验证)                  │   │
│  │  - idempotency_key (幂等键)                       │   │
│  │  - operator audit log (操作审计日志)              │   │
│  │  - signer isolation (签名者隔离)                  │   │
│  │  - nonce lock (nonce 锁)                          │   │
│  │  - error mapping (错误映射)                       │   │
│  │  - tx receipt verification (交易收据验证)         │   │
│  └─────────────────────────────────────────────────┘   │
│                             │                           │
└─────────────────────────────┼───────────────────────────┘
                              │ JSON-RPC (内网)
                              ▼
                     ┌────────────────┐
                     │  Besu (:8545)   │
                     │  仅内网可达      │
                     └────────────────┘
```

---

## 安全规则

### 1. 前端不直连 Besu

- Console Web 不允许直接访问 `:8545`
- Console Web 不允许发起 JSON-RPC 调用
- 所有链数据查询走 Cloud API 的 GET 接口

### 2. 外部用户不直接调用 Besu 写接口

- Besu RPC 端口不暴露到公网
- 本地开发环境可映射 8545，但仅限开发者使用
- 服务器部署时，8545 仅监听内网或仅 Cloud API 可访问
- 不提供任意 JSON-RPC proxy / passthrough 接口

### 3. 所有链写操作走 Cloud API 白名单接口

Cloud API 的链写操作路径：

| 写操作 | Cloud API 端点 | 目标合约 |
|--------|---------------|---------|
| 证据锚定 | `POST /api/v1/evidence/anchor` | GatewayEvidenceAnchorRegistry |
| 证据批量锚定 | `POST /api/v1/evidence/batch-anchor` | GatewayEvidenceAnchorRegistry |
| 实体注册 | `POST /api/v1/governance/entities/register` | EntityIdentityRegistry / V2XTrustRegistry |
| 实体撤销 | `POST /api/v1/governance/entities/{id}/revoke` | EntityIdentityRegistry |
| 授权签发 | `POST /api/v1/governance/publishers/authorize` 等 | AuthorizationAuditRegistry / OtaAccessGrantRegistry |
| 授权撤销 | `POST /api/v1/governance/authorizations/{id}/revoke` | AuthorizationAuditRegistry |
| 固件发布 | `POST /api/v1/ota/releases/publish` | FirmwareReleaseRegistry |
| 活动管理 | `POST /api/v1/ota/campaigns` | OtaAccessGrantRegistry |
| 数字钥匙签发 | `POST /api/v1/digital-key/grants/issue` | DigitalKeyRegistry |
| V2X 事件上报 | `POST /api/v1/v2x/events/report` | V2XEventEvidenceRegistry |

### 4. Cloud API 负责的安全责任

每笔链写操作，Cloud API 负责：

| 责任 | 说明 |
|------|------|
| **请求验证** | 校验请求格式、字段类型、必填项 |
| **幂等键** | 使用 `request_id` 防止重复提交 |
| **操作审计日志** | 记录谁、何时、做了什么操作 |
| **签名者隔离** | signer 私钥仅由 Cloud API 持有，不暴露给调用方 |
| **Nonce 锁** | 管理交易 nonce，防止并发冲突 |
| **错误映射** | 将链上错误翻译为 API 友好错误码 |
| **交易收据验证** | 等待交易确认，提取 tx_hash 和 block_number |

### 5. Cloud API 禁止的行为

- **禁止暴露任意 JSON-RPC proxy** — 不允许透传原始 RPC 请求
- **禁止暴露私钥** — signer 私钥不在日志、响应、错误信息中出现
- **禁止伪造锚定** — 无真实 Besu 收据时返回 PENDING/FAILED，不返回假 ANCHORED
- **禁止伪造 tx_hash/block_number** — 锚定成功时必须包含链上真实交易哈希和区块号

### 6. Besu RPC 网络安全

| 环境 | Besu 8545 策略 |
|------|---------------|
| 本地开发 | 可映射 localhost:8545（仅开发者） |
| Docker Compose | 仅 aegis-net 内网可达，不暴露宿主机端口（可选） |
| 服务器部署 | 仅监听内网接口，防火墙限制仅 Cloud API IP 可访问 |

### 7. 合约层访问控制（后续必须实施）

Cloud API 的白名单代理保护**不是合约权限的替代品**：

- 即使 Cloud API 限制了写入口，合约层仍需 `onlyOperator` 等访问控制
- 如果 Besu RPC 被意外暴露或被攻击者直接调用，合约级权限是最后防线
- 详见 `contract_access_control_audit.md`
