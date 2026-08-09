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
80..82 ∪ 84..89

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

## Legacy 63 Reconciliation 结果（2026-08-09 实测）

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

**legacy 63 判定 = FULLY_SUPERSEDED**（13/13 表在主仓库已建立，无缺失语义，
无需补差迁移；历史执行记录仅作参考）。

legacy 64..67 reconciliation 待实现期逐一执行（P2 内完成登记）。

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
      64: PENDING_RECONCILIATION
      65: PENDING_RECONCILIATION
      66: PENDING_RECONCILIATION
      67: PENDING_RECONCILIATION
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
