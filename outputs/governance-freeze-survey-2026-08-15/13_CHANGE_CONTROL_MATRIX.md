# 13 — CHANGE CONTROL MATRIX（变更控制矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

CHANGE_REQUIRES 只能：DIRECT_BUGFIX / CR_REQUIRED / ADR_REQUIRED / CR_AND_ADR / UPSTREAM_COORDINATION / DEPLOYMENT_ONLY / MIGRATION_GOVERNANCE / UNKNOWN。
判定依据：operating-policies.md §二「需要 CR 的变更」清单（DIRECT）+ boundary-contract.md（DIRECT）+ 各对象现状。

| OBJECT | CURRENT AUTHORITY | CURRENT GOVERNANCE DOC | CHANGE REQUIRES | WHO MAY PROPOSE | WHO MUST REVIEW | DEPENDENT DOMAINS | MIGRATION REQUIRED? | BACKWARD COMPAT REQUIRED? | RUNTIME REVALIDATION REQUIRED? | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|
| Vehicle lifecycle 语义 | 无（CR-013 拟 T4） | operating-policies §二 | **CR_REQUIRED** | 规划/收敛 | 治理评审 | Gateway Binding、OTA、fleet、CPDL | 是（vehicles） | 是 | 是 | DIRECT：CR-013 SUBMITTED；ARCHIVED VEH-F02 |
| Gateway Binding 语义 | 无 | 同上 | CR_REQUIRED | 同上 | 治理评审 | Vehicle、console | 可能 | 是 | 是 | ARCHIVED VEH-F03 |
| Evidence canonical writer | evidence_integrity_contract（CR-011 拟 T2） | 契约 + CR-011 | **CR_REQUIRED** | 同上 | 治理 + 证据域 | V2X 声誉、审计 | 是（evidence_events） | 是 | 是 | DIRECT：CR-011 SUBMITTED；ARCHIVED EV-03 |
| Evidence ANCHORED 定义 | evidence_integrity_contract（CR-010 拟 T1） | 契约 + CR-010 | **CR_REQUIRED** | 同上 | 治理 + 链域 | 审计、Settlement | 可能 | 是 | 是（REAL_BESU） | DIRECT：CR-010 SUBMITTED；ARCHIVED EV-01 |
| OTA Campaign 状态机 | 无（CR-014 拟 T5） | CR-014 | **CR_REQUIRED** | 同上 | 治理 + OTA 域 | key grant、安装流 | 是 | 是 | 是 | DIRECT：CR-014 SUBMITTED；ARCHIVED OTA-F04 |
| OTA install response scope | ota_install_response_contract | 契约 + CR-014 | CR_REQUIRED | 同上 | 治理 + 网关域 | gateway-v2 | 否 | 是 | 是 | DIRECT：契约 + CR-014 |
| DK 状态/租约语义 | 无 | — | **CR_REQUIRED** | 同上 | 治理 + DK 域 | 网关 profile | 是（digital_key_leases 列名） | 是 | 是 | ARCHIVED DK-F1/F9 |
| DK SQL 列名错误（offline_dk_leases） | 无 | — | **DIRECT_BUGFIX**（列名修复） | 实现 | 实现 + 收敛 | DK status | 是（migration） | 否（内部修复） | 是 | ARCHIVED DK-F1 |
| Operations 终态语义 | 无 | — | CR_REQUIRED | 同上 | 治理 | Settlement、各 worker | 否 | 是 | 是 | ARCHIVED WG-01 |
| Settlement worker 部署 | 无 | — | **DEPLOYMENT_ONLY**（部署）+ CR_REQUIRED（语义） | 部署/收敛 | 治理 | Operations | 否 | 是 | 是 | ARCHIVED WG-01 |
| packages/protocol 单一源（PIA-01） | 无（双 internal/protocol 漂移） | CR-009 PIA-01 | **ADR_REQUIRED** | 规划 | 架构评审 | 全部 Go 服务 | 否 | 是 | 是 | DIRECT：提案 §0 PIA-01 |
| Truth 语义（UNKNOWN/UNAVAILABLE/STALE） | 无（CR-012 拟 T3） | CR-012 | **CR_AND_ADR** | 规划 | 治理 + 架构 | 全读取面 | 否 | 是 | 是 | DIRECT：CR-012 SUBMITTED |
| KERI control 语义 | KERI WORKLINE（上游） | ADR-012；CR-009 §1.2 | **UPSTREAM_COORDINATION** | 后端不得单方改 | KERI 工作线 | 控制面、console | 否 | 是 | 是 | DIRECT：ADR-012 存在；CR-009 §1.2 |
| control_states 投影 | 无 | ADR-012 | CR_REQUIRED + UPSTREAM_COORDINATION | 控制面 | 治理 + KERI | console | 是 | 是 | 是 | ARCHIVED VEH-F10/FS-10 |
| Migration 版本分配 | 无 | 无 | **MIGRATION_GOVERNANCE** | 各域 | 治理（单一 registry） | 全部 | — | 是 | 是 | DIRECT：migrations 结构；ARCHIVED V2X-F12 |
| API 契约（路由/鉴权） | docs/api_interface_registry.md（过时 FS-04） | 注册表 + operating-policies §二 | **CR_REQUIRED** | 同上 | 治理 + API 域 | 前端/CPDL | 否 | 是 | 是 | ARCHIVED FS-04/OTA-F02 |
| 鉴权/RBAC 应用 | CR-002 RBAC | operating-policies | CR_REQUIRED | 同上 | 治理 + 安全 | 全部 | 否 | 是 | 是 | ARCHIVED GOV-AUTHZ-01/02 |
| 证据格式（Merkle/哈希链） | CR-001 | 契约 | **CR_REQUIRED** | 同上 | 治理 | 审计 | 是 | 是 | 是 | DIRECT：CR-001 CLOSED |
| 验收门禁定义 | docs/verification/release_gate_checklist.md | operating-policies §一·五 | CR_REQUIRED | 治理 | 治理 | 全部 | 否 | 是 | 是 | DIRECT：文件存在 |

## 关键结论

- 绝大多数对象当前权威缺失 → 冻结后几乎所有语义变更需 CR_REQUIRED。
- 仅 2 类 DIRECT_BUGFIX 场景（DK 列名、RowsAffected 校验类）；KERI 侧一律 UPSTREAM_COORDINATION。
- PIA-01（协议单源）与 Truth 语义（T3）需要 ADR（架构级）。

## COUNT SUMMARY

```text
OBJECT_COUNT = 18
DIRECT_BUGFIX_COUNT = 1
CR_REQUIRED_COUNT = 11
ADR_REQUIRED_COUNT = 1
CR_AND_ADR_COUNT = 1
UPSTREAM_COORDINATION_COUNT = 1（+1 组合）
DEPLOYMENT_ONLY_COUNT = 1
MIGRATION_GOVERNANCE_COUNT = 1
UNKNOWN_COUNT = 0
```
