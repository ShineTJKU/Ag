# 08 — API GOVERNANCE MATRIX（API 所有权 / RBAC 矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

标记：AUTH_OK / RBAC_OK / AUTH_GAP / RBAC_GAP / OWNER_UNKNOWN。证据来源：DIRECT / ARCHIVED-20260815 / UNKNOWN。
背景：路由总数 162（100 GET / 59 POST / 1 PATCH / 2 DELETE）——ARCHIVED api_inventory.md；鉴权机制 = JWT + GatewaySignature（GSIG）+ permission 模型（permissions=23、role_permissions=23 种子行）。

| METHOD | PATH | DOMAIN | OWNER | AUTH | REQUIRED_PERMISSION | MUTATION\|READ | CANONICAL SERVICE | DIRECT DB ACCESS? | PROTOCOL | CURRENT STATUS | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|
| POST | /evidence/anchor | EVIDENCE | UNKNOWN | 有 | UNKNOWN | MUTATION | anchor 服务 | 否 | evidence_integrity_contract | AUTH_OK（语义 BROKEN，见 07） | ARCHIVED EV-02 |
| POST | /evidence/events | EVIDENCE | UNKNOWN | GSIG-only | UNKNOWN | MUTATION | PostEvent | 否 | 契约（T2 拟） | AUTH_OK（前端浏览器必 401 → FS-02） | ARCHIVED FS-02 |
| POST | /ota/ecus/bind-target | OTA | UNKNOWN | **无** | 无 | MUTATION | 无（handler 直写） | 是 | 无 | **AUTH_GAP + RBAC_GAP** | ARCHIVED OTA-F02（router.go:77-81；ota_ecu.go:105） |
| POST | /ota/ecus/execute-sim | OTA | UNKNOWN | **无** | 无 | MUTATION | 无（handler 直写） | 是 | 无 | **AUTH_GAP + RBAC_GAP** | ARCHIVED OTA-F02（ota_ecu.go:169） |
| POST | /ota/oem/release-proposals | OTA | UNKNOWN | **无** | 无 | MUTATION | 无（handler 直写） | 是 | 无 | **AUTH_GAP + RBAC_GAP** | ARCHIVED OTA-F02（ota_oem.go:92） |
| GET | /auth/users | AUTHZ | UNKNOWN | JWT-only | 未应用 user:manage | READ（PII email/phone） | auth 服务 | 否 | CR-002 RBAC | AUTH_OK + **RBAC_GAP** | ARCHIVED GOV-AUTHZ-01（router.go:105-110） |
| GET | /auth/roles、/auth/permissions | AUTHZ | UNKNOWN | JWT-only | 未应用 | READ | auth 服务 | 否 | CR-002 | AUTH_OK + RBAC_GAP | ARCHIVED GOV-AUTHZ-01 |
| GET | /fleet/*、/runtime/matrix、/deployment/status、/ops/entities/{id}/panorama、/operations/{id}、/system/ops/health-matrix、/reports/* | OPS | UNKNOWN | JWT-only | 未应用 | READ（敏感） | 各服务 | 否 | CR-002 | AUTH_OK + **RBAC_GAP**（约 17 端点） | ARCHIVED GOV-AUTHZ-02 |
| POST | /besu/permissioning/nodes/propose-add\|remove | CHAIN | UNKNOWN | **无** | 无 | MUTATION（假 no-op） | 无 | 否 | 无 | **AUTH_GAP**（假成功） | ARCHIVED GOV-AUTHZ-04 |
| GET | /chain/contracts、/chain/peers、/besu/peers、/besu/metrics/summary | CHAIN | UNKNOWN | 有 | UNKNOWN | READ（编造字段） | 无 | 否 | 无 | AUTH_OK（真值问题见 06） | ARCHIVED EV-05 |
| GET | /digital-key/status | DIGITAL KEY | UNKNOWN | 有 | UNKNOWN | READ | status 聚合 | 否 | 无 | AUTH_OK（语义 BROKEN DK-F1） | ARCHIVED DK-F1 |
| GET | /evidence/status | EVIDENCE | UNKNOWN | 有 | UNKNOWN | READ | 读取服务 | 否 | 契约 | AUTH_OK（chain_connected 假） | ARCHIVED EV-04 |
| GET | /gateways/{id}/runtime | VEHICLE | UNKNOWN | 有 | UNKNOWN | READ | 无（表无写者） | 否 | 无 | AUTH_OK（恒 404） | ARCHIVED VEH-F01 |
| POST | /v2x/ops/candidates/{id}/action（MARK_RISK） | V2X | UNKNOWN | 有 | UNKNOWN | MUTATION（假） | ops 服务 | 否 | 无 | AUTH_OK（副作用缺失 V2X-F01） | ARCHIVED V2X-F01 |
| GET | /console/*（CPDL） | CPDL | UNKNOWN | 有 | 部分 | READ | CPDL 门面 | 否（真实 SQL） | CPDL 契约 | AUTH_OK + 部分 RBAC_OK | ARCHIVED：CPDL PRODUCTION_WIRED + HONEST |
| GET/POST | /governance/grants 等 | GOVERNANCE | UNKNOWN | 有 | UNKNOWN | MIXED | grant 服务 | 否 | CR-002 | AUTH_OK（真实持久化） | DIRECT：TASK-09 |
| POST | /ota/campaigns/{id}/start 与 /actions START | OTA | UNKNOWN | 有 | UNKNOWN | MUTATION | 两个 handler | 否 | 无（T5 拟） | AUTH_OK（双状态机冲突 OTA-F04） | ARCHIVED OTA-F04 |

## 关键结论

- **AUTH_GAP**：3 个 OTA mutation 路由无任何鉴权（匿名可写）+ 1 个 Besu permissioning 假 no-op 无鉴权。
- **RBAC_GAP**：permission 模型存在但读取面基本未应用（/auth/users PII、约 17 个敏感读端点）。
- **admin ≠ bypass**：未发现 admin 绕过逻辑的明确证据 → UNKNOWN（未逐路由核验）。
- mutation 必须 Auth：**违反者 4 处**（OTA-F02 ×3 + GOV-AUTHZ-04）。

## COUNT SUMMARY

```text
API_COUNT（审计抽样）= 17（全量 162 见 ARCHIVED api_inventory.md）
AUTH_OK_COUNT = 13
RBAC_OK_COUNT = 2
AUTH_GAP_COUNT = 4
RBAC_GAP_COUNT = 18（含 17 端点组）
OWNER_UNKNOWN_COUNT = 17（全部抽样端点均无明确 owner 声明）
```
