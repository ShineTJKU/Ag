# 09 — DATABASE OWNERSHIP MATRIX（数据库所有权矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

证据来源：DIRECT / ARCHIVED-20260815 / UNKNOWN。特别检查：一张表是否被多个 domain 当作权威真值。

| TABLE | DOMAIN OWNER | CANONICAL WRITER | READERS | AUTHORITATIVE COLUMNS | DERIVED COLUMNS | LEGACY COLUMNS | DEAD COLUMNS | CONSTRAINTS | MIGRATION OWNER | CHANGE CONTROL | 多域真值? | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| vehicles | VEHICLE（拟 T4） | 5 写路径（RegisterVehicle vehicle.go:68-71、RegisterEntity governance.go:177-180、EnrollGateway vehicle.go:596、outbox outbox.go:602-607、RevokeEntity governance.go:352-354） | fleet/console/CPDL | id、vin、status（语义冲突） | last_updated（now() 伪造） | — | — | status DEFAULT 'ACTIVE'（migrations.go:1519） | UNKNOWN | CR_REQUIRED | **是**（vehicle lifecycle + fleet availability + control 投影消费） | ARCHIVED VEH-F02/F08/GOV-02；DIRECT（Agent 矩阵） |
| gateways | GATEWAY | 绑定 handler | console | id | — | — | — | status DEFAULT 'ACTIVE'（:1531） | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED VEH-F08 |
| gateway_runtime_states | RUNTIME | **无写者** | console（恒空） | — | — | — | — | up9 | UNKNOWN | CR_REQUIRED | 否（NO_PRODUCTION_WRITER） | ARCHIVED VEH-F01 |
| evidence_events | EVIDENCE（T2 拟单写口） | **三写者**（PostEvent/ingest/batch + 声誉 raw INSERT） | 审计/console | sequence、prev_hash、payload_hash（声誉行空） | — | — | — | 哈希链约束（实现不统一） | UNKNOWN | CR_REQUIRED | **是**（Evidence + V2X 声誉都写） | ARCHIVED EV-03/V2X-F06 |
| evidence_batches | EVIDENCE | evidence worker | 审计 | — | — | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED EV-04 |
| evidence_anchors | EVIDENCE | anchor worker（无守卫） | 审计 | status（伪 ANCHORED） | — | — | — | — | UNKNOWN | CR_REQUIRED | 否（但语义定义于契约） | ARCHIVED EV-01 |
| operations | OPERATIONS | operationssvc + 各域 | console/CPDL | status（16 态）、operation_id | — | — | — | — | UNKNOWN | CR_REQUIRED | **是**（多域写入口） | ARCHIVED 主报告 §5 |
| settlement_record | SETTLEMENT | **无写者** | operations（读） | — | — | — | — | — | UNKNOWN | CR_REQUIRED | 否（NO_PRODUCTION_WRITER） | ARCHIVED WG-01 |
| settlement_outbox | SETTLEMENT | **无写者** | — | — | — | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED WG-01 |
| digital_key_grants | DIGITAL KEY | ops 服务 | gateway profile/status | status、evidence_id（不填）、anchor_status（不填） | chain_confirmed（硬编码） | — | evidence_id/anchor_status（up47 死列） | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED DK-F2/F7 |
| digital_key_authorizations | DIGITAL KEY | ops 服务 | 无人读取（status 不查） | — | — | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED DK-F4/F5 |
| digital_key_leases / offline_dk_leases | DIGITAL KEY | **无生产 ACTIVE 写者** | status 聚合（查询列错） | — | — | — | — | 列名不匹配（validity_start/end vs valid_from/until） | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED DK-F1/F9 |
| ota_campaigns | OTA（T5 拟单状态机） | **双 handler** | console/keygrantsvc | status（STARTED/RUNNING 冲突） | — | — | — | — | UNKNOWN | CR_REQUIRED | **是**（campaign 域 + key grant 域消费同一 status） | ARCHIVED OTA-F04 |
| ota_install_tasks | OTA | otasvc | console ops | status | — | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED：F4 真实 |
| ota_key_grants | OTA | keygrantsvc | 安装流 | status | — | — | — | 依赖 campaign 状态词汇 | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED OTA-F04 |
| ota_settlements / dual_receipts | OTA/SETTLEMENT | 无（schema-only） | — | — | — | — | — | up（3623/3638 schema-only） | UNKNOWN | CR_REQUIRED | 否（NO_PRODUCTION_WRITER） | ARCHIVED OTA-F07 |
| firmware_releases | OTA | release 服务 | 安装流 | — | — | — | — | MinIO 依赖 | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED OTA-F01 |
| v2x_candidates | V2X | ops 状态机 | console | status | risk_level（从未更新） | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED V2X-F01 |
| v2x_witness_evidence | V2X | **无写者** | 共识（无） | — | — | — | — | — | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED V2X-F08 |
| trust_events | V2X | v2x worker | console /governance/trust-events | — | — | — | — | — | UNKNOWN | CR_REQUIRED | **是**（文档称 canonical 源，ops 决策不写） | ARCHIVED V2X-F04 |
| control_states | CONTROL | VerifiedControlStateSink（controlstate/sql_store.go:126-164,179-239）+ 测试残留（ELEGACY） | console | status（AUTHORITATIVE 误标风险） | — | — | ELEGACY 合成行 | up80（:34-57）；kel_* 由 worker DDL 建 | UNKNOWN | UPSTREAM_COORDINATION | **是**（KERI 上游 + 控制面 + console 投影） | DIRECT（Agent 矩阵）；ARCHIVED VEH-F10 |
| kel_current_state | KERI | 上游/外部 | 控制面 | — | — | — | — | — | UNKNOWN | UPSTREAM_COORDINATION | 是 | ARCHIVED：2 行 |
| governance_authorization_grants | GOVERNANCE | grant 服务 | console/CPDL | status（receipt 门控 ACTIVE） | — | — | — | outbox 关联 | UNKNOWN | CR_REQUIRED | 否（真实） | DIRECT：TASK-09 |
| vehicle_gateway_bindings | VEHICLE/GATEWAY | outbox worker（意图 canonical outbox.go:594-601；handler 绕过） | console | status（DEFAULT 'WAITING_GATEWAY' up28；BindingStatus 枚举 status.go:48-58） | — | — | — | — | UNKNOWN | CR_REQUIRED | 否（但 ANCHORED waypoint 被跳过 outbox.go:579-583） | DIRECT（Agent 矩阵）：migrations.go:2171 |
| governance_subject_projection | CONTROL | projection-worker（DELETE+rebuild 单事务 projection/governance.go:44） | /api/v2 | — | — | — | — | up94 | UNKNOWN | CR_REQUIRED | 否（ATOMIC_MANDATORY） | DIRECT（Agent 矩阵）：up94.go:5-27 |
| revoked_tokens | AUTHZ | 认证服务（内存） | 中间件 | — | — | — | — | 非持久化 | UNKNOWN | DIRECT_BUGFIX | 否 | ARCHIVED GOV-AUTHZ-03 |
| v2x_trust_views/checkpoints/comm_grants/observation/event_claims/pseudonym（up72 闭环节点） | V2X | **无写者/读者** | — | — | — | — | 全部死表 | up72 | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED V2X-F10 |
| governance_subject_projection | CONTROL | projection-worker（从未运行） | /api/v2 | — | — | — | — | up94 | UNKNOWN | CR_REQUIRED | 否 | ARCHIVED VEH-F15 |

## 关键结论

- **多域真值表**：vehicles（3 域消费）、evidence_events（Evidence+V2X 声誉）、ota_campaigns（campaign+key grant）、trust_events（文档 canonical 但 ops 决策不写）、control_states（KERI+控制面+console）、kel_current_state（上游+控制面）。
- **死列/死表**：digital_key_grants.evidence_id/anchor_status、up72 六表、v2x_witness_evidence、settlement_*、gateway_runtime_states。
- **migration owner 全部 UNKNOWN**（无 owner 声明）→ 冻结前必须裁定。

## COUNT SUMMARY

```text
TABLE_COUNT = 28
MULTI_DOMAIN_TRUTH_TABLE_COUNT = 6
NO_PRODUCTION_WRITER_TABLE_COUNT = 7
DEAD_COLUMN_OR_TABLE_COUNT = 4（组）
MIGRATION_OWNER_UNKNOWN_COUNT = 28
AUTHORITATIVE_COLUMN_CONFLICT_COUNT = 4（vehicles.status、evidence_events.*、ota_campaigns.status、control_states.status）
```
