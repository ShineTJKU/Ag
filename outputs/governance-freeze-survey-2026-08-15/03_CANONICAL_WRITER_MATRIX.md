# 03 — CANONICAL WRITER MATRIX（规范写者矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

证据来源：DIRECT / ARCHIVED-20260815（行号时点 5e55621f，冻结前须重核）/ UNKNOWN。
写者分类：SINGLE_WRITER_OK / MULTI_WRITER_BY_DESIGN / MULTI_WRITER_CONFLICT / NO_PRODUCTION_WRITER / UNKNOWN。

| OBJECT | EXPECTED_CANONICAL_WRITER | ACTUAL_PRODUCTION_WRITERS | WRITE PATH COUNT | DIRECT SQL WRITERS | WORKER WRITERS | HANDLER WRITERS | CONFLICT | REQUIRED GOVERNANCE ACTION | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| evidence_events | 拟单一 EvidenceWriter（CR-011/T2） | HTTP PostEvent、ingest worker（raw.go:375）、batch/anchor worker、声誉路径 raw INSERT（V2X-F06） | ≥4 | 声誉路径（reputationsvc:312-323 绕过 PostEvent） | ingest/batch/anchor | PostEvent | **MULTI_WRITER_CONFLICT** | CR_REQUIRED（T2 单写口 + 失败不吞） | ARCHIVED EV-03/V2X-F06 |
| vehicles.status | 拟 Vehicle Lifecycle 单状态机（CR-013/T4） | 5 条写路径：RegisterVehicle INSERT（vehicle.go:68-71）、RegisterEntity INSERT（governance.go:177-180）、EnrollGateway 强制 ACTIVE（vehicle.go:596）、outbox worker 回写（outbox.go:602-607）、RevokeEntity UPDATE（governance.go:352-354） | 5（+DDL default 陷阱） | DDL DEFAULT 'ACTIVE'（migrations.go:1519） | outbox worker（回写） | RegisterVehicle/RegisterEntity/EnrollGateway/RevokeEntity | **MULTI_WRITER_CONFLICT**（handler 直写与 outbox 回写并存，无单写口） | CR_REQUIRED（T4 分离 + receipt 驱动） | ARCHIVED VEH-F02/VEH-F08；DIRECT（Agent 矩阵，HEAD 核验） |
| gateway binding | 拟绑定流程（T4；outbox worker 注释声称「real successful receipt is the ONLY path」outbox.go:587-601） | EnrollGateway（vehicle.go:498,552-575）、RegisterEntity gateway 路径（governance.go:186-189）、outbox worker ACTIVE/FAILED 回写（outbox.go:578-623）、RevokeEntity（governance.go:363-365）、RevokeAuthorization（governance.go:473-477）、outbox SubjectRevocation（outbox.go:669-673） | 6 | 无 | outbox worker（意图 canonical） | 4 个 handler 直写 | **MULTI_WRITER_CONFLICT**（handler 绕过 receipt 路径；ANCHORED waypoint 被跳过 outbox.go:579-583） | CR_REQUIRED | ARCHIVED VEH-F03；DIRECT（Agent 矩阵） |
| gateway_runtime_states | 网关运行时（未知） | 无 | 0 | 无 | 无 | 无 | **NO_PRODUCTION_WRITER** | CR_REQUIRED（或 DECOMMISSION） | ARCHIVED VEH-F01 |
| ota_campaigns.status | 拟 T5 单一 transition writer | /start（ota_extra.go:609-752）、/actions START（otainstalltaskssvc:596-613） | 2 | 无 | 无 | 两个 handler | **MULTI_WRITER_CONFLICT**（双状态机） | CR_REQUIRED（T5 单一状态机） | ARCHIVED OTA-F04 |
| digital_key_grants | DK ops 服务 | ops 服务（DecideRequest/RevokeGrant） | 1 | 无 | 无 | ops 服务 | SINGLE_WRITER_OK（写路径唯一；但无 RowsAffected 校验 → 200 no-op） | DIRECT_BUGFIX（RowsAffected）+ CR_REQUIRED（语义） | ARCHIVED DK-F8 |
| digital_key_leases | DK ops 服务 | ops 服务（理论）；无生产 ACTIVE lease 写入 | 0（生产） | 无 | 无 | ops 服务 | **NO_PRODUCTION_WRITER**（抑制回路休眠 DK-F9；status 查询列错 DK-F1） | CR_REQUIRED | ARCHIVED DK-F1/DK-F9 |
| v2x_candidates.risk_level | V2X ops | 无（MARK_RISK 只写审计） | 0 | 无 | 无 | 无 | **NO_PRODUCTION_WRITER** | CR_REQUIRED（或移除） | ARCHIVED V2X-F01 |
| trust_events | V2X worker | worker（EvaluateCandidate 不写） | 1 | 无 | worker | 无 | SINGLE_WRITER_OK（但 ops 决策不进时间线 → 覆盖不全） | CR_REQUIRED | ARCHIVED V2X-F04 |
| operations | operationssvc | operationssvc + 各域服务 | 多 | 无 | 各 worker（部分未部署） | 各 handler | MULTI_WRITER_BY_DESIGN（账本设计多入口；终态依赖未部署 settlement） | CR_REQUIRED + DEPLOYMENT_ONLY（WG-01） | ARCHIVED 主报告 §5/WG-01 |
| settlement_record | settlement worker | 无 | 0 | 无 | 无（worker 从未部署） | 无 | **NO_PRODUCTION_WRITER** | DEPLOYMENT_ONLY + CR_REQUIRED | ARCHIVED WG-01 |
| governance_authorization_grants | grant 服务 | grant 服务（outbox+receipt 门控） | 1 | 无 | 无 | grant 服务 | SINGLE_WRITER_OK（真实持久化；Besu tx 无目标代码 → 链侧不真实） | CR_REQUIRED（链侧） | DIRECT：TASK-09（git 5807c054）；ARCHIVED 主报告 §5 |
| control state projections（control_states） | 控制面（KERI 上游消费；ADR-012:45-49 拟降级为派生缓存，PROPOSED） | VerifiedControlStateSink（controlstate/sql_store.go:126-164,179-239）+ 测试残留（ELEGACY 合成行） | 1（in-repo）+ 残留 | 无 | controlstate sink | 无 | SINGLE_WRITER_OK（sink 唯一 in-repo 写者；数据卫生问题：ELEGACY 残留 + 投影标注风险 VEH-F10；keri_control_outbox 的外部写者 kb05-e3-worker 属另一对象，见 CONFLICT-14） | UPSTREAM_COORDINATION + CR_REQUIRED | DIRECT（Agent 矩阵，HEAD 核验）；ARCHIVED VEH-F10/FS-10 |
| revoked_tokens | 认证服务 | 认证服务（内存 map） | 1（内存） | 无 | 无 | 认证服务 | SINGLE_WRITER_OK（但非持久化 → 重启失效） | DIRECT_BUGFIX（持久化） | ARCHIVED GOV-AUTHZ-03 |
| ota_key_grants | keygrantsvc | keygrantsvc | 1 | 无 | 无 | keygrantsvc | SINGLE_WRITER_OK（但依赖 campaign 状态词汇冲突） | CR_REQUIRED（依赖 T5） | ARCHIVED OTA-F04 |

## COUNT SUMMARY

```text
OBJECT_COUNT = 15
SINGLE_WRITER_OK_COUNT = 6
MULTI_WRITER_BY_DESIGN_COUNT = 1
MULTI_WRITER_CONFLICT_COUNT = 4
NO_PRODUCTION_WRITER_COUNT = 4
UNKNOWN_WRITER_COUNT = 0
（注：SINGLE_WRITER_OK 仅指写路径唯一，不表示语义/真实性问题已解决；MULTI_WRITER_CONFLICT：vehicles.status、gateway binding、evidence_events、ota_campaigns.status）
```
