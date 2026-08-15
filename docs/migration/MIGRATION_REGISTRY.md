# MIGRATION REGISTRY — 中央迁移登记册（v1，110+ 生效）

```text
STATUS      = ACTIVE（Owner Runtime-first Convergence 指令，2026-08-15）
AUTHORITY   = BACKEND-RUNTIME-CONVERGENCE-V1 主计划 §0
GENERATED   = 2026-08-15
SCOPE       = 唯一中央版本登记；110 起所有新迁移必须在此登记后方可取号
```

## 0. 铁律（Owner 冻结，CARD-07 + Convergence 指令）

```text
1. 历史 migration 不重写：不 rename、不删除、不改 checksum、不重写 Git 历史（55-67/98-104/103-104 撞号区
   只登记 Legacy Provenance，不收拾"漂不漂亮"）
2. applied migration = immutable
3. same version + different checksum = HARD GOVERNANCE CONFLICT（登记，不裁决归属）
4. 新版本号只经本 registry 分配（110+）；任何分支/工作线禁止自抢号
5. 历史冲突 → Legacy Provenance 登记 → 目标 schema vs live schema 比对 → 不一致部分用
   forward-only reconciliation migration（110+）收敛
6. 026add29（CG-V1 D3）与 CARD-07 冲突 → D3 = SUPERSEDED（owner 裁定）
```

## 1. 登记格式（110+ 每个版本必填）

```text
version:        <int>
owner:          <domain | KERI_WORKLINE | BACKEND/Wave-A | MIGRATION_GOVERNANCE>
checksum:       <sha256 of migration source>
commit:         <canonical source commit>
path:           <canonical file path>
dependencies:   <required prior versions>
status:         CANONICAL | RESERVED | LEGACY_PROVENANCE | FORWARD_RECONCILIATION
```

## 2. Legacy Provenance 登记（历史撞号区，不重写）

### 2.1 55-67 区（WP 编号预留 + 治理预留）

| 区间 | 事实 | 证据 |
|---|---|---|
| 56-59 | 各 WP 注释声明"reserved for later WP"（WP1-5 编号规则） | migrations.go:2277-2278,2304,2385-2386,2457-2458,2561,2651 |
| 57 | `trust_event`（单数）死表（CARD-13 DEPRECATION）：无生产写者，不得双轨；活表 = `trust_events`（up42），写者 = trusteventsvc.Post | migrations.go:2395；handlers/p305_guard_test.go（2026-08-15，TASK-P3-05） |
| 60-62 | **governance-reserved（do not occupy）**，8 处注释 + :4471 禁复用 | migrations.go（同上 + 2784,2845,4471） |
| 63 | 从未创建、从未占用 | 全 ref 无 up63 |

### 2.2 98-104 区（并行分支同号异内容 —— HARD CONFLICT 登记）

| 版本 | 分支 A 内容（当前主线） | 分支 B 内容（其他） | 状态 |
|---|---|---|---|
| up98 | rm2-12C（事件状态格，4a60a3c5） | gc-02 schema/epoch（91b6d2df） | HARD_CONFLICT |
| up99 | rm2-12C（settlement 集成，e776f519） | gc-02 OfflineLeaseV2 epoch（b7c7ab08） | HARD_CONFLICT |
| up100 | TASK-05 operator audit actor（rm2-01b） | gc-04 trust-epoch（778684be） | HARD_CONFLICT |
| up101 | TASK-06 operation_id（14e0aa47） | gc-04 policy_rules（3b7260b9） | HARD_CONFLICT |
| up102 | TASK-09 governance grants（5807c054） | gc-04 reputation policy（50429250） | HARD_CONFLICT |
| up103 | KERI kb01 controlstate（9dfbb708） | gc-04 policy classification（50429250） | HARD_CONFLICT |
| up104 | KERI kb01（9dfbb708） | gc-04 tgr_anchor_outbox（1f8f68aa） | HARD_CONFLICT |

### 2.3 103-109 区（KERI workline 变体 + Wave-A）

| 版本 | 引入提交 | 工作线 | 内容 | 状态 |
|---|---|---|---|---|
| 103 | 9dfbb708 | KERI kb01 | controlstate provenance | LEGACY_PROVENANCE（KB 变体；D3 SUPERSEDED） |
| 104 | 9dfbb708 | KERI kb01 | 同上续 | LEGACY_PROVENANCE |
| 105 | a1e78be1 | KERI kb05 | KERI→Besu bridge | LEGACY_PROVENANCE |
| 106 | a1e78be1 | KERI kb05 | 同上续 | LEGACY_PROVENANCE |
| 107 | e9d83cbd | KERI kb06 | 双授权 gate | LEGACY_PROVENANCE |
| 108 | 1badb24c | KERI kb08 | settlement→KERI remediation | LEGACY_PROVENANCE |
| **109** | feefc45f | BACKEND/Wave-A | **revoked_tokens 持久化（保留，owner 明令）** | CANONICAL（Wave-A 合入后） |

## 3. 已登记 1..102（当前主线）

- 1..79：内嵌 migrations.go（含 60-62 治理预留空档；55-67 区见 2.1）
- 80..102：单文件 up80.go..up102.go（当前主线内容：TASK-05/06/09 的 100/101/102 为当前分支事实）
- checksum 跟踪：当前缺失（历史版本暂记 UNKNOWN，未来补登记不追溯改写）

## 4. 110+ 分配（唯一路径）

```text
1. 需求方提交迁移提案（版本号待分配）
2. 本 registry 分配下一可用版本号（110, 111, ...）并登记 owner/checksum/commit/dependencies
3. 实现按登记路径提交；应用后登记 status=CANONICAL
4. reconciliation migration（110+）：fresh DB 直接跑到目标；existing DB 按 Legacy Provenance 比对
   差异后 forward-only 补齐（不重写任何历史迁移）
```

### 已分配版本

| version | owner | checksum | commit | dependencies | status |
|---|---|---|---|---|---|
| **110** | BACKEND / MIGRATION_GOVERNANCE | （待应用后回填） | 待回填 | 1..109 | CANONICAL（apply 后）；实现已提交（up110.go） |
| **111** | BACKEND / MIGRATION_GOVERNANCE | （待应用后回填） | 待回填 | 1..110 | CANONICAL（apply 后）；实现已提交（up111.go，vehicles.status 去成功默认值） |
| **112** | BACKEND / MIGRATION_GOVERNANCE | （待应用后回填） | 待回填 | 1..111 | CANONICAL（apply 后）；实现已提交（up112.go，ota_campaigns.status CARD-04 枚举收敛 + CHECK） |
| **113** | BACKEND / MIGRATION_GOVERNANCE | BA510EDC… | 13a5afc1 | 1..112 | CANONICAL（DEC-07；gateway_bindings.status BOUND 枚举 + CHECK） |
| **114** | BACKEND / MIGRATION_GOVERNANCE | PENDING | PENDING | 1..113 | ALLOCATED（P4 gate fix 2026-08-15：ota_campaigns.updated_at forward-only 补齐；up27 无此列，otacampaignsvc 转换写它） |

## 5. 当前待办（P0）

```text
- [x] 110 起 reconciliation 设计：目标 schema = 主线 1..109（up110.go 已实现：
      evidence_batches 镜像列 drop-if-exists、up83/up102/up109 幂等复用、offline_dk_leases
      规范列 ensure；legacy-extra 表（tgr_anchor_outbox/trust_epoch/policy_rules/controlstate-*）
      一律保留不删，登记 LEGACY_EXTRA）
- [ ] live DB 复测（schema_migrations 实际版本）→ 与主线 1..109 比对 → 差异清单（待真实环境）
- [x] Wave-A 合入（含 109 revoked_tokens）→ 已合入集成线（0048246c）
- [ ] registry 机器可读化（MIGRATION_REGISTRY.json，version/owner/checksum/commit/dependencies）
```
