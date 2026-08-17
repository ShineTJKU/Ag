# FINAL_GOVERNANCE_SURVEY_REPORT — AegisDrive 后端治理总表冻结前事实审计

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

## 1. 审计事实

- AUDIT_HEAD = `67e8ef23eaaf677e0de11481db22a884f4d8d135`
- BRANCH = `feature/rm2-01b-keri-go`
- WORKTREE = DIRTY（13 个 console-web 文件 M；未跟踪：CR-009..015、ADR-013、CR-FE-TRUTH、
  BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED、evidence/current/* 审计、outputs/*；含本次审计产出目录）
- BASELINE_REFERENCE = HEAD `67e8ef23`（事实源）；历史 `5e55621f` / `03be37a4` 只作历史参考
- 历史参考：AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815（HEAD=5e55621f：CRITICAL=4/HIGH=10/MAJOR=30；
  EV-01/02 锚定造假、OTA-F02 无鉴权 mutation、WG-01 settlement 未部署、VEH-F02 强制 ACTIVE、
  OTA-F04 双状态机、EV-04/DK-F2 假 chain 字段、V2X-F12 migration 漂移 104 vs 102）
- 产出：`outputs/governance-freeze-survey-2026-08-15/`（00–18 + 本报告，19 份）

## 2. 方法论

STRICT READ-ONLY。证据 = FILE:LINE / finding ID / migration version / route / table.column / commit。
无法证明 → UNKNOWN。冲突只记录不裁决；缺权威 → GOVERNANCE_GAP；多写者 → MULTI_WRITER_CONFLICT；
多规范源 → MULTI_AUTHORITY_CONFLICT。所有代码行号类证据标注 provenance
（DIRECT=本 HEAD 核验 / ARCHIVED-20260815=5e55621f 时点，冻结前须重核）。
本轮不产出修复清单、不修改任何治理对象、不创建正式 Governance Matrix。

## 3. 汇总计数

```text
GOVERNED_OBJECT_COUNT            = 86（01，Agent 在 HEAD 67e8ef23 核验版：GOVERNED=11、PARTIALLY_GOVERNED=35、GOVERNANCE_GAP=9、CONFLICTING=26、LEGACY=1、PROPOSED_NOT_FROZEN=2、UPSTREAM_OWNED=2）
UNIQUE_AUTHORITY_COUNT           = 3（02；均为上游：KEL valid / Besu finalized / Capability valid）
UNKNOWN_AUTHORITY_COUNT          = 8（02：无 authority 的关键事实）
MULTI_AUTHORITY_CONFLICT_COUNT   = 3（15：CONFLICT-05/09/19）

SINGLE_WRITER_OK_COUNT           = 6（03）
MULTI_WRITER_CONFLICT_COUNT      = 4（03：vehicles.status、gateway binding、evidence_events、ota_campaigns.status）+2（15 登记）
NO_WRITER_COUNT                  = 4（03 对象级）；7（09 表级）

STATE_COLLISION_COUNT            = 7（04 SEMANTIC_COLLISION，5 类 distinct）+2（15 登记）
TRANSITION_BYPASS_COUNT          = 8（05 T1..T5,T7..T9；CANONICAL_SERVICE_EXISTS=3）

PROTOCOL_MISSING_COUNT           = 7（05）+7（15 登记）
PROTOCOL_CONFLICT_COUNT          = 4（15）+4（05 CONTRACT_CONFLICT）+3（04 CONTRACT_CONFLICT）

RBAC_GAP_COUNT                   = 18（08）；AUTH_GAP = 4
TRUTH_SOURCE_GAP_COUNT           = 2（06）；HARDCODED_TRUTH = 10；FAKE_DERIVED = 4

MIGRATION_CONFLICT_COUNT         = 2（10：60-63、103-104 只存在于 live）
DEPLOYMENT_OWNER_GAP_COUNT       = 16（11）

CR_ADR_OPEN_DECISION_COUNT       = 16（16）；RATIFIED = 0；PROTOCOL_FROZEN = 0；
CR 未跟踪 = 0（治理基线提交 fdf9dc3a 已全部受控，2026-08-15）

KERI_BOUNDARY_CLEAR              = NO（17：投影层未冻结，PROJECTION_RISK=2）
GOVERNANCE_FREEZE_READY          = NO（18）
```

## 4. 域判定摘要（对照 ARCHIVED 主报告与本次矩阵）

| 域 | 判定 | 本次矩阵依据 |
|---|---|---|
| Vehicle | CONFLICTING（强制 ACTIVE、双义 ACTIVE、runtime 无写者） | 01-A、04、05、09 |
| Control/Authority | UPSTREAM_OWNED 但投影未冻结（合成行可标 AUTHORITATIVE） | 01-B、17 |
| Digital Key | CONFLICTING（假 chain_confirmed、leases 列错、死列、200 no-op） | 01-C、03、07、09 |
| OTA | CONFLICTING（双状态机、3 无鉴权 mutation、permit 阻断） | 01-D、03、05、08 |
| V2X | CONFLICTING（MARK_RISK 假、空 payload_hash、模拟位置、witness 无写者） | 01-E、03、06、07 |
| Evidence | CONFLICTING（三写者、伪 ANCHORED、零地址 tx、占位 hash） | 01-F、03、05、07 |
| Operations | **GOVERNED**（canonical 16 态 + up83 CHECK + operationssvc/settlement worker；残留 1 handler bypass T5 + 1 duplicate authority T6；终态依赖 settlement 部署 WG-01） | 01-G、05、11 |
| Governance | PARTIALLY_GOVERNED（grant 持久化真实；RBAC 读取面缺失；注册表漂移） | 01-H、08、16 |
| Settlement | GOVERNANCE_GAP（无写者、从未部署） | 01-I、03、11 |
| Truth/Platform | CONFLICTING（8 类硬编码/伪造真值；诚实面存在但无协议） | 01-J、06 |
| Runtime | CONFLICTING/GAP（6/10 worker 从未部署；自检假 PASS；部署 owner 全缺） | 01-K、11 |

## 5. 冻结就绪判定与最终结论

```text
FINAL VERDICT = READY_WITH_BLOCKERS
```

- **READY**：00–18 + 19 卡事实基础完整（24 份产出，86 个治理对象、19 项冲突、全量计数），
  已具备生成《AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1》所需的事实。
- **WITH BLOCKERS**：16/19 冲突 BLOCKS_FREEZE=YES；0 个协议冻结、0 个 CR RATIFIED、
  0 个能力 VALIDATED/ACCEPTED、migration/deployment owner 全缺。
  冻结动作（BINDING）必须等待 owner 对 `19_OWNER_DECISION_CARDS.md` 逐张拍板（19 项 → OWNER DECISION）。

## 5.5 治理前置与决策卡状态（2026-08-15 追加）

```text
P0-A-1 CR/ADR 受控跟踪 = DONE（治理基线提交 fdf9dc3a：CR-009..015 + FE-TRUTH + 提案 + ADR-013 + 注册表 README 入受控；
        未改技术内容、未 RATIFY；状态与 owner 标签一致）
P0-A-2 migration 证据仲裁 = DONE（10B_MIGRATION_EVIDENCE_ARBITRATION.md + 10 号矩阵更新：
        MIGRATION 60-63 = EVIDENCE_CONFLICT；MIGRATION 103-108 = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN；
        60-62 源码注释确认治理预留空档；103-108 确认 KERI workline 变体 + gc-04 同号异内容；不选版本、不重编号）
P0-B   load-bearing 证据重核 = DONE（19 张卡 CURRENT FACT 均为 HEAD 67e8ef23 行号；
        关键 CONFIRMED：EV-01/02 零地址+无守卫、DK-F2/F3 硬编码、OTA-F02 无鉴权、VEH-F10 误标、
        FS-10 无仓库引用、V2X-F04 决策不写 trust_events、DK-F8/V2X-F07 吞错、WG-05 全 SIMULATED；
        PARTIAL：WG-01 compose 定义存在 infra/docker/docker-compose.aegisdrive-final.yml:282 但部署状态未复测、
        FS-04 注册表过时未逐条重数）

STATUS BLOCK:
FACT DISCOVERY       = COMPLETE
GOVERNANCE INVENTORY = COMPLETE
CONFLICT DISCOVERY   = COMPLETE
OWNER ADJUDICATION   = COMPLETE（19/19 决策卡拍板，PENDING=0，2026-08-15；决策卡已写回 19_OWNER_DECISION_CARDS.md）
PROTOCOL FREEZE      = COMPLETE（规则层面，见 BINDING Matrix）
BINDING MATRIX       = GENERATED — docs/governance/AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md
                      （STATUS=BINDING，commit 6a991bfa，2026-08-15；含 12 铁律 + IMPLEMENTATION_STATE +
                       19 卡逐字约束 + §3 治理对象矩阵 + §4 migration 治理）
实现/验收            = 按 BINDING Matrix 的 IMPLEMENTATION_STATE 逐对象推进（另立任务）
```

## 6. 本报告非 remediation

本报告只包含 FACT / OWNER / AUTHORITY / CONFLICT / GAP / REQUIRED GOVERNANCE DECISION。
代码修复（EV-01/02、OTA-F02、WG-01、DK-F1 等）与正式治理总表的生成，
留待 owner 基于本审计统一拍板后另行执行。STOP：本轮审计到此结束。

## 7. 产出清单

- 00_AUTHORITY_SOURCE_INVENTORY.md（57 源，12 类）
- 01_GOVERNED_OBJECT_MATRIX.md（73 对象 × 20 字段）
- 02_AUTHORITY_OWNERSHIP_MATRIX.md（14 事实 + 5 区分）
- 03_CANONICAL_WRITER_MATRIX.md（15 对象写者）
- 03_DOMAIN_AK_VEHICLE_RUNTIME_20FIELD_MATRIX.md（Agent 产出：Domain A/K 20 字段矩阵，745 行，
  **行号在 AUDIT_HEAD 67e8ef23 直接核验**；含 vehicles 5 写路径、outbox canonical 意图、controlstate sink、
  chain.go:21-23/113-118 硬编码等 HEAD 级证据）
- 04_STATE_VOCABULARY_MATRIX.md（19/19 token、89 行分类——Agent 在 HEAD 67e8ef23 直接核验，含 V1..V13 冲突/碰撞登记）
- 05_STATE_MACHINE_OWNERSHIP.md（11 lifecycle + 补充 Trust Event；T1..T14 bypass/gap 登记——Agent HEAD 核验；CANONICAL_SERVICE_EXISTS=3）
- 06_TRUTH_SOURCE_MATRIX.md（17 字段）
- 07_FAILURE_SEMANTICS_MATRIX.md（12 mutation）
- 08_API_GOVERNANCE_MATRIX.md（17 抽样 API）
- 09_DATABASE_OWNERSHIP_MATRIX.md（26 表）
- 10_MIGRATION_GOVERNANCE_MATRIX.md（版本 1..104）
- 11_RUNTIME_OWNERSHIP_MATRIX.md（16 进程）
- 12_ACCEPTANCE_GOVERNANCE_MATRIX.md（27 能力 + 10 关键能力）
- 13_CHANGE_CONTROL_MATRIX.md（18 对象）
- 14_FORBIDDEN_REDEFINITION_MATRIX.md（13 事实）
- 15_GOVERNANCE_CONFLICT_REGISTER.md（18 冲突）
- 16_CR_ADR_STATUS_MATRIX.md（CR-009..015 + ADR-013）
- 17_UPSTREAM_BOUNDARY_MATRIX.md（7 上游对象）
- 18_GOVERNANCE_FREEZE_READINESS.md（Q1..Q16）
- 19_OWNER_DECISION_CARDS.md（19 张 Owner 决策卡 + 12 铁律 + 优先级映射 + 重核摘要；OWNER DECISION = PENDING）
- 10B_MIGRATION_EVIDENCE_ARBITRATION.md（migration 证据仲裁：60-63/103-108 = EVIDENCE_CONFLICT）
