# RM2 MIGRATION LINE DECISION（A+ 裁决）

> 状态: **RATIFIED** | 2026-08-09 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2-D2 §95、RM2-00B_migration_plan、RM2-ADR-001、kanban RM2-06
> 性质: 治理决策，不修改任何历史 migration

## DECISION

```text
DECISION:
main is the sole authoritative migration line.

LEGACY:
feature/ise-r-rm2-core migration chain is frozen.

CANONICAL CURRENT:
1..59 ∪ 64..79 ∪ 83

RM2 RESERVED:
  80..82 ∪ 84..89  →  全部消耗（80 control_state / 81 checkpoint / 82 eligibility / 83 typed_auth /
  84 risk / 85 capability_epoch / 86 suppliers / 87 oem / 88 ecu / 89 pre_state+permit）
  90..99 = RM2 reserved namespace（EXTENDED 2026-08-10，RM2-08A 起）

RM2 ASSIGNED (2026-08-10 更新):
  83: RM2-04       85: RM2-06       86: RM2-07A      87: RM2-07B
  88: RM2-07C      89: RM2-07D      90: RM2-08A（offline_dk_leases/use_slots）← CLAIMED

LEGACY 63..67:
must not be replayed, renumbered, or silently merged.

Each legacy migration must be classified as:
FULLY_SUPERSEDED
PARTIALLY_SUPERSEDED
NOT_SUPERSEDED

Any missing semantics must be introduced through a new
canonical migration from the reserved RM2 namespace.

RM2-06 AUTHORIZED MIGRATION:
85

NO HISTORICAL MIGRATION REWRITE.
```

## 规则细则

1. **main 从裁决起是唯一迁移事实源**。RM2-04 已在主线用 up83 完成真实 DB 验证，
   继续把 worktree 63..67 当权威会破坏已形成的事实链。
2. **feature/ise-r-rm2-core 冻结**：只能作为历史实现来源，禁止继续新增 migration；
   其 63..67 不得复制、重编号、重放、静默合并进 main。
3. **每条 legacy migration 须 reconciliation**（逐表/列/索引/FK/约束/默认值/backfill/语义）
   并分类 FULLY_SUPERSEDED / PARTIALLY_SUPERSEDED / NOT_SUPERSEDED。
   - PARTIALLY/NOT_SUPERSEDED → 用 RM2 预留新号补差（如 up80），不重放 63。
   - 保证：历史编号不改、已执行 DB 不破坏、fresh DB 可一致构建。
4. **RM2 migration 命名空间**：80..82 ∪ 84..89。每张卡开工时 claim 未使用号并登记
   migration_id / owner_task / purpose / base_commit / status；号码不与业务永久绑定
   （某卡可能不需要 schema change）。
5. **RM2-06 授权号 = 85**（capability_epoch_records + capability_heads），
   开工前须确认 85 未被占用；base 冻结在 RM2-04 接受提交上。

## Legacy 63..67 Reconciliation 结果（2026-08-09 实测）

### legacy 63 — FULLY_SUPERSEDED（已核对）
legacy 63 创建的表（ISE-R worktree 链）与 main 注册表逐表核对：

| legacy 63 表 | main 创建点 | 判定 |
|---|---|---|
| governance_anchor_outbox | up30 | COVERED |
| v2x_events | up33 | COVERED |
| v2x_reputation | up33 | COVERED |
| digital_key_tasks | up34 | COVERED |
| cloud_commands | up35 | COVERED |
| telemetry_summaries | up35 | COVERED |
| digital_key_authorizations | up39 | COVERED |
| ota_access_grants | up41 | COVERED |
| ota_key_wraps | up41 | COVERED |
| trust_events | up42 | COVERED |
| ota_install_tasks | up46 | COVERED |
| digital_key_requests | up47 | COVERED |
| digital_key_grants | up47 | COVERED |

**legacy 63 = FULLY_SUPERSEDED**（13/13 表在主仓库已建立，无缺失语义，无需补差）。

### legacy 64 — FULLY_SUPERSEDED（已核对）
legacy up64 无 CREATE TABLE、无 ALTER TABLE（空/数据操作），无独立 schema 语义。
main up64 建立 OTA governance 全套（ota_campaign/upgrade_permit/vehicle_upgrade_transaction 等 9 表）。
**legacy 64 = FULLY_SUPERSEDED**（无 schema 语义需要补差）。

### legacy 65 — PARTIALLY_SUPERSEDED（已核对，需补差）
legacy up65 建 `quarantine_events`（含 CHECK 约束：
status IN (IDENTITY_UNVERIFIED, REEVALUATION_PENDING, PROMOTED_OPERATIONAL, PROMOTED_TRUSTED, DISCARDED, EXPIRED_UNRESOLVED)、
verification_decision IN (ACCEPT_QUARANTINED, ...)）。
**main 全仓 0 命中 quarantine_events**（同编号 up65 建的是 contract_proposal_mirror/migration_authority_ledger/
migration_shadow_view/projection_rebuild_state，语义完全不同）。
→ **需从 RM2 reserved 命名空间新建补差 migration**（如 up80），补 quarantine_events 表 + CHECK 约束。
不得重放 legacy 65，不得改写 main up65。

### legacy 66 — PARTIALLY_SUPERSEDED（已核对，需补差）
legacy up66 建 `quarantine_promotion_decisions`（CHECK：
decision IN (PROMOTE_OPERATIONAL, PROMOTE_TRUSTED, KEEP_QUARANTINED, DISCARD, EXPIRE_UNRESOLVED)）。
**main 全仓 0 命中**（同编号 up66 建的是 alert_deliveries/alert_routes/alert_rules/anchor_reconcile_*/
audit_export_bundles/evidence_outbox/incident_cases，语义完全不同）。
→ **需补差**（可与 quarantine_events 并入同一补差 migration），不得重放/改写。

### legacy 67 — PARTIALLY_SUPERSEDED（已核对，需补差）
legacy up59 建 `attestation_challenges`；legacy up67 为其加 fencing/幂等扩展
（lease_generation/fencing_token/create_idempotency_key/last_error_at 4 列 +
uq_ac_create_idem/uq_ac_fencing/idx_ac_status_lease/idx_ac_gw_status_exp 4 索引 + backfill）。
**main 全仓 0 命中 attestation_challenges**（表+扩展均不存在——ISE-R RM2-E2 旧工作线独有语义）。
→ **需治理裁决**：attestation 语义是否属于 AegisTrust 当前范围（若否 = NOT_SUPERSEDED 且声明不在范围内；
若是 = 补差 migration），不得重放/改写。

### 补差迁移策略（PARTIALLY_SUPERSEDED 一律走 reserved namespace）
```text
不得:
  - 重放 legacy 65/66/67
  - 改写 main up65/66/67
  - 把 worktree 版本覆盖主线版本

必须:
  - 从 RM2 reserved (80..82 ∪ 84..89) 新建补差 migration
  - 只添加缺失语义（quarantine 表/CHECK、attestation 若在范围内）
```

## RM2-04 up83 追溯批准（明确治理补正，非"隐含授权"）

RM2-04 used migration 83 before explicit migration-line ratification.

A+ decision now **RETROACTIVELY RATIFIES migration 83** based on:
- committed implementation (a0a2bd5)
- real-DB verification (up83 real-DB PASS)
- no collision (83 unused elsewhere in canonical line)
- accepted RM2-04 result (kanban done + seven-piece evidence)

治理原则：**先用了再说 ≠ 授权**。本裁决为事后明确补正；今后任何新 migration 必须先 claim + 登记
（migration_id / owner_task / purpose / base_commit / status），不得先行使用。

## 机器可读登记（dispatcher/worker 无需猜测授权）

```yaml
rm2:
  authoritative_line: main
  reserved:
    - 80
    - 81
    - 82
    - 84
    - 85
    - 86
    - 87
    - 88
    - 89

  assigned:
    83: RM2-04
    85: RM2-06

legacy:
  feature/ise-r-rm2-core:
    status: FROZEN
    migrations:
      63: FULLY_SUPERSEDED
      64: FULLY_SUPERSEDED
      65: PARTIALLY_SUPERSEDED   # quarantine_events missing in main -> backfill from reserved
      66: PARTIALLY_SUPERSEDED   # quarantine_promotion_decisions missing -> backfill
      67: PARTIALLY_SUPERSEDED   # attestation_challenges missing -> scope decision + backfill if in scope

  backfill_plan:
    quarantine: RM2 reserved new migration (e.g. up80) - creates quarantine_events +
                quarantine_promotion_decisions + CHECK constraints; never replays 65/66
    attestation: PENDING_SCOPE_DECISION - if in AegisTrust scope, backfill via reserved;
                 else declare NOT_SUPERSEDED and out-of-scope
```

## Dispatcher / RM2-06 worker 裁决

```text
TEAM-LEAD GOVERNANCE DECISION — RM2 MIGRATION LINE

DECISION = APPROVED A+

1. `main` is the sole authoritative migration line.
2. The historical `feature/ise-r-rm2-core` migration line
   (`1..59 ∪ 63..67`) is frozen and MUST NOT receive new migrations.
3. Canonical current migration registry is:
   `1..59 ∪ 64..79 ∪ 83`.
4. RM2 migration namespace is reserved:
   `80..82 ∪ 84..89`.
5. RM2-04 ownership of migration 83 is ratified retroactively
   as an already committed and real-DB-verified migration.
6. RM2-06 is authorized to claim migration 85.
7. Legacy migrations 63..67 MUST NOT be copied, renumbered,
   replayed, or silently merged into main.
8. Each legacy migration shall be reconciled against canonical
   main and classified:
   FULLY_SUPERSEDED /
   PARTIALLY_SUPERSEDED /
   NOT_SUPERSEDED.
9. Any missing schema semantics shall be introduced using a new
   canonical RM2 migration, never by rewriting historical migrations.
10. RM2-06 is now UNBLOCKED with respect to migration governance,
    provided its base is rebased/frozen on the RM2-04 accepted commit
    and migration 85 is unused at execution start.
```

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-09
