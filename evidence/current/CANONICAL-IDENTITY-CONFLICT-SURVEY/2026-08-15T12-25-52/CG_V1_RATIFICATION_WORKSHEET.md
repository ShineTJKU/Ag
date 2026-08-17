# CG_V1_RATIFICATION_WORKSHEET — 14 类受控对象逐行裁决

**Task**: CANONICAL-GOVERNANCE-V1-RATIFICATION | **来源**: AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md + CANONICAL-IDENTITY-CONFLICT-SURVEY（18 矩阵）
**规则**: 每行必须唯一 owner + 唯一 source；不允许 UNKNOWN_OWNER/双 owner/双 source；本工作表为裁决输入，STATUS 由治理批准后置为 RATIFIED。

---

## 裁决表（14 行）

| # | OBJECT | 证据-based OWNER 候选 | SOURCE 候选 | VERSION_RULE 候选 | CHANGE_CONTROL 候选 | 需你/owner 拍板点 | STATUS |
|---|---|---|---|---|---|---|---|
| 1 | migration ID（schema migrations） | DB/迁移治理（main 唯一权威线，RM2_MIGRATION_LINE_DECISION） | main 线 migrations.go 注册表 | 每 ID 唯一内容；先 claim 后使用；不可重写/重放 | DB 治理批准；新号从 reserved namespace 领取 | **GC v98-104 归属（UNKNOWN_OWNER）+ ISE v55-67 处置** | PENDING |
| 2 | 协议版本（AEGIS-PROTOCOL-V1 等） | platform-protocol-owner | **packages/authorityprotocol（候选，需裁决 vs 三份 internal/protocol 副本）** | 版本+内容 SHA256+语义指纹；跨语言 parity | protocol 治理批准 | **canonical 协议包选型**（authorityprotocol 是否确认为唯一权威） | PENDING |
| 3 | 错误码 / reason code | BACKEND + SECURITY_GOVERNANCE | **重建 registry/error-codes.csv 或裁定 canonical errorcodes.go**；生产码须回填 | 每码唯一语义+拼写；新码先登记 | security 批准 | **错误码权威源选型**（csv 重建 vs Go registry vs 两者同步） | PENDING |
| 4 | 状态 token（每对象状态机） | 域 owner（OTA=RM2-00B/CR-009；operations=RM2-00B；vehicle/fleet；evidence；gateway） | 每表词表 + DB CHECK；跨域 token registry | 新 token 过命名空间检查；跨域复用显式声明 | 域治理批准 | **跨域 token registry 的 owner**（谁维护 d-12 词表） | PENDING |
| 5 | DB 列语义（status/state/epoch/verified…） | data-model owner | 数据模型 registry + 列命名规范 | 通用字段单义；status/state 二选一 | data-model 批准 | data-model owner 确认 | PENDING |
| 6 | 合约逻辑名 / 地址 | chain/contract 治理 | 单一地址权威 manifest（五家族收敛）；生成式消费 | 每逻辑名一地址；变更走 chain-reset 生命周期 | contract 治理批准 | 地址权威 manifest 选型（f-1/f-2） | PENDING |
| 7 | 链身份（CHAIN_ID+genesis） | DEPLOYMENT + SECURITY_GOVERNANCE | 单一 genesis + deployment-manifest 身份校验 | 同 CHAIN_ID 禁多 genesis | 部署治理批准 | **live 链真值裁决**（2026-08-15 重建链意图） | PENDING |
| 8 | config key（env var） | backend/security | 单一 env 权威（config.go + .env.example 层级） | 每 key 单义单默认；secret 必填；fail-closed | backend/security 批准 | KERI_VERIFIER_URL/V2X_AUTHENTICITY 分歧归属 | PENDING |
| 9 | API 路由（METHOD+PATH） | API contract owner | router.go（运行期事实源）；registry/文档由 router 派生 | 路由身份=method+path；auth/permission 单义 | API 治理批准 | registry 重建（162 路由为准）确认 | PENDING |
| 10 | CR/ADR/TASK/KB/RM/PF ID | governance | 单一治理 registry（decisions/README + change-requests/README；DECISION_LOG 收敛） | padded ID 统一；每 ID 唯一文件唯一 status | governance 批准 | TASK-026/027 双卡处置、KB 卡分支空间 | PENDING |
| 11 | 能力 ID + 状态 | governance | capabilities.yaml（唯一权威；修 implementation_paths） | 每能力单状态；summary=leaves | governance 批准 | capabilities.yaml 修复授权 | PENDING |
| 12 | 哈希 profile（event_hash/merkle/fingerprint） | EVIDENCE + protocol | 单一哈希实现 + profile registry | profile ID+preimage 单义；event_hash_v1 公式冻结 | evidence/protocol 治理批准 | **event_hash 唯一公式 + owner**（三实现收敛） | PENDING |
| 13 | 服务/容器名 + compose 拓扑 | 部署/运维 | 单一 compose 权威（双 final 收敛）+ 命名约定 | 每服务单镜像单容器名 | 部署治理批准 | 双 final compose 选型 | PENDING |
| 14 | magic string（AEGIS-*） | platform-protocol-owner | 单一常量 registry（Go/C++/前端生成式共享） | 每串单义；跨语言 parity | protocol 治理批准 | 确认 | PENDING |

---

## 103–108 KERI_WORKLINE 专节（本任务只准备，不裁决）

| 问题 | 事实（01 矩阵） | 待裁决 |
|---|---|---|
Q-103A | 103/104 双变体：KB `9dfbb708` 重写（control_state_provenance/quarantine，已上 live DB）vs GC 原版（gc04_reputation_events_classification / tgr_anchor_outbox） | 哪个 blob 是 canonical？ |
Q-103B | 非 canonical blob 存在于 GC 线 | 如何登记（historical_status=SUPERSEDED/ORPHANED，保留不删）？ |
Q-103C | live DB 已应用 KB 变体（10:17） | 若 live DB 处于非 canonical → forward/repair/compat 三选一（整改阶段执行） |
Q-103D | 105-108 单一 blob 无冲突；v109 注册链 102→109 | v109 合法前置链（KB 103-108 vs 102）？ |

## 机器可读 Canonical Registry — schema 草案

```json
{
  "$schema": "https://aegisdrive.local/canonical-registry/v1.schema.json",
  "canonical_objects": [
    {
      "canonical_object_id": "MIG.103",
      "object_class": "migration",
      "canonical_owner": "<KERI_WORKLINE 裁决>",
      "canonical_source": "apps/cloud-api-go/internal/infrastructure/migrations/up103.go@<canonical ref>",
      "canonical_version": "103",
      "content_digest": "sha256:<canonical blob sha256>",
      "effective_from": "2026-08-15",
      "supersedes": null,
      "compatibility_status": "RATIFIED",
      "change_control_ref": "CR-CANON-MIGRATION",
      "ratification_ref": "CG-V1-RATIFICATION",
      "migration_namespace": "schema_migrations",
      "migration_name": "control_state_provenance",
      "historical_status": "ACTIVE",
      "production_observed": true
    }
  ]
}
```

自动检查规则：`same namespace + same version + different content_digest => FAIL`（对应 A-12 未来 drift guard）。

---

## 下一步（本工作表批准后）

1. 14 行 STATUS → RATIFIED（逐行批准）；GC v98-104 owner 先定；
2. 103-108 KERI_WORKLINE decision 落档；
3. 派生 4 个 CR-CANON-* 任务卡；
4. Canonical Registry 首个版本落盘（JSON，migration 行 + event_hash 行先行）。

---

## 裁决结果（2026-08-15 用户拍板，逐行 RATIFIED）

| # | OBJECT | CANONICAL_OWNER（已定） | CANONICAL_SOURCE（已定） | STATUS |
|---|---|---|---|---|
| 1 | migration ID | DB/MIGRATION_GOVERNANCE | main 线 migrations.go registry | **RATIFIED**（D1/D2） |
| 2 | 协议版本 | PROTOCOL | packages/authorityprotocol | **RATIFIED**（D4） |
| 3 | 错误码 | BACKEND + SECURITY_GOVERNANCE | registry/error-codes.csv（重建为唯一机器可读源） | **RATIFIED**（D5） |
| 4 | 状态 token | 域 owner + 跨域 token registry | 每表词表 + DB CHECK | **RATIFIED**（OTHER_7_ROWS） |
| 5 | DB 列语义 | data-model | 数据模型 registry + 命名规范 | **RATIFIED**（OTHER_7_ROWS） |
| 6 | 合约逻辑名/地址 | chain/contract 治理 | 单一地址权威 manifest（deployment-scoped） | **RATIFIED**（D6） |
| 7 | 链身份 | DEPLOYMENT + SECURITY_GOVERNANCE | 单一 genesis + manifest 身份校验 | **RATIFIED**（D6） |
| 8 | config key | backend/security | 单一 env 权威 | **RATIFIED**（OTHER_7_ROWS） |
| 9 | API 路由 | API contract | router.go（运行期事实源） | **RATIFIED**（OTHER_7_ROWS） |
| 10 | CR/ADR/TASK ID | governance | 单一治理 registry | **RATIFIED**（OTHER_7_ROWS） |
| 11 | 能力 ID+状态 | governance | capabilities.yaml | **RATIFIED**（OTHER_7_ROWS） |
| 12 | 哈希 profile | EVIDENCE + PROTOCOL | 单一哈希实现 + profile registry | **RATIFIED**（D7） |
| 13 | 服务/拓扑 | 部署/运维 | 单一 compose 权威 | **RATIFIED**（OTHER_7_ROWS） |
| 14 | magic string | platform-protocol | 单一常量 registry | **RATIFIED**（OTHER_7_ROWS） |

### 关键裁决明细

- **D1** GC v98–104 namespace owner = DB/MIGRATION_GOVERNANCE；GC 线 = **SEALED_CONFLICT**；后续语义必须重新编号后引入；禁止继续占用 98–104。
- **D2** main migration line = 全局唯一 canonical authority；ISE v55–67 / GC v98–104 不得作为并行 canonical line；已存在历史文件只允许登记/封存/前向修复；禁止改写已发布 migration blob/version。
- **D3** KERI_WORKLINE 显式裁决：**KB 103/104 blob（9dfbb708）= CANONICAL**（live DB 事实仅作证据，canonical 身份由本次治理裁决赋予）；其他 103/104 digest = NONCANONICAL_HISTORICAL 或 SEALED_CONFLICT；reapply=FORBIDDEN；version_reuse=FORBIDDEN；已应用其他 digest 的环境 = MIGRATION_DRIFT → forward reconciliation，禁止改 schema_migrations 伪装一致。不使用 SUPERSEDED（无正式继承证据）。
- **D4** packages/authorityprotocol = 唯一协议权威；三份 internal/protocol 只能删除/适配/降为 consumer。
- **D5** registry/error-codes.csv 重建为唯一机器可读 canonical registry；生产 Go 码为重建证据输入，非共同权威；后续代码由 registry 生成或被 validator 校验。
- **D6** 2026-08-15 live 链 = **NEW_DEPLOYMENT_BASELINE**（非静默覆盖）：previous deployment identity = RETIRED/HISTORICAL；new = ACTIVE；transition/ref 记录；contract addresses = deployment-scoped；chain id/genesis/validator set/contracts 绑定同一 deployment identity。**"新部署基线" ≠ "旧链从未存在"；"当前 live" ≠ "所有历史文档自动失效"。**
- **D7** event_hash_v1 = H(canonical_encode(EventHashInputV1))；owner = EVIDENCE + PROTOCOL；冻结 input fields/field order/type encoding/string-byte encoding/null/empty/numeric/timestamp/normalization/algorithm/domain-version tag；三种历史公式必须有 legacy formula ID，不能都叫 event_hash。

### 全局规则

- **RATIFIED 的是治理定义，不等于当前代码已 CONFORMANT**。registry 分开两个状态字段：`governance_status = RATIFIED` 与 `implementation_conformance = CONFORMANT | NONCONFORMANT | NOT_VERIFIED`。
- 状态词表：CANONICAL / NONCANONICAL_HISTORICAL / SEALED_CONFLICT / RETIRED；SUPERSEDED 仅在有正式继承关系时使用（本裁决未使用）。
- 自动检查：same namespace + same version + different digest => FAIL。