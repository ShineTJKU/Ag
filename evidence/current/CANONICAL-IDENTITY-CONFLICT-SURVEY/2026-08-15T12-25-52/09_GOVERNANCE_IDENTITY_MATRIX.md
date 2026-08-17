# 09 — GOVERNANCE IDENTITY MATRIX（AREA I：CR / ADR / TASK / KB 治理身份）

> CANONICAL-IDENTITY-CONFLICT-SURVEY / H-I-J-ROUTE-GOV-CAP · STRICT READ-ONLY 调查产物
> 调查时点: 2026-08-15T12:25:52 · 主仓库 HEAD: 67e8ef23eaaf677e0de11481db22a884f4d8d135 (feature/rm2-01b-keri-go)
> 身份定义: 治理对象 ID（CR-* / ADR-* / TASK-* / RM-* / KB-*）+ 该 ID 关联的 title / status / scope。
> 规则: 只登记冲突；不指定 canonical；canonical 由 owner 治理决定。
> 跨分支读取: 全部通过 git show/ls-tree/rev-parse（git -C C:/Users/29170/Desktop/AegisDrive），未 checkout 任何分支。

## 0. 证据源（path @ ref : commit : sha256）

| # | 源 | commit | sha256 |
|---|----|--------|--------|
| G1 | docs/governance/change-requests/README.md（CR 注册表 CR-001..015） | 67e8ef23 | 68e76582a55990dc878517b7086a5cd4fb82dc96a1dc3c9e15235f95c8a6568c |
| G2 | docs/governance/decisions/README.md（ADR 注册表 ADR-001..012 + CR-2026-0814） | 67e8ef23 | d1b5bd0ad6bc9f8742a354b8b212abdd3d6318ad51a5a18378080b18f9d3df56 |
| G3 | docs/governance/change-requests/CR-002-governance-framework.md | 67e8ef23 | 9df257260b6230e55b2b7139e20876d3b207c7c50ad85a60cdaa8c13b9a22485 |
| G4 | docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md | 67e8ef23 | f05e8e6df3cf3653a85679687e61ee766a9c1b27a4a60b62e46ac81720067758 |
| G5 | docs/governance/change-requests/CR-009-backend-truth-protocol-set.md | 67e8ef23 | 98cc790b40a665044232b9efe22d9aa479dda90467900b57c596fa2433636200 |
| G6 | docs/governance/change-requests/CR-11-backend-truth-2.md（CR-11 正文） | 67e8ef23 | 3f8d72c962372f5fde0a1c66e3be10f9a18e4161f0b5739327e3d77dc12b1d13 |
| G7 | docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md | 67e8ef23 | c0d541cebb51e6a001889e08362af326dcd3b5a0cf3dcb2c4192cfde44fe254a |
| G8 | docs/governance/decisions/ADR-013-backend-truth-protocol-architecture.md | 67e8ef23 | 24a7fec23810a448e36d06938fec63f86481a641478c85eba0f79ccfb08a92b1 |
| G9 | docs/keri-besu/README.md（KB-00..10 状态权威） | 67e8ef23 | 3d9f0316b7a6f12f46d97092d818939a87c0bbd8b8bd7b5db2ec010b24e51a8d |
| G10 | docs/audit/AUDIT_KERI_WITNESS_LEDGER.md | 67e8ef23 | 2bdf3344f2cba1d25399c70e015d87a3e51efcb1f361067b37a2104725829ddb |
| G11 | tasks/blocked/TASK-026-AAOS-UI-FOUNDATION.md | 67e8ef23 | 2a2a3dcbe6ff5da71b185c4989f1e27fa973ea231d2271608844d3fd04dcfb44 |
| G12 | tasks/authorized/TASK-026-AAOS-UI-FOUNDATION.md | 67e8ef23 | 8f35c7e2c3c9412284945f2d3300edeec077c2b98823bb9cd428b6ce8d828369 |
| G13 | tasks/blocked/TASK-027-AAOS-GATEWAY-DATA.md | 67e8ef23 | 0bf0c1c96a6b6360166896fe451dcbcab8246d3bcb6de169e0f1b90555b4006c |
| G14 | tasks/authorized/TASK-027-AAOS-GATEWAY-DATA.md | 67e8ef23 | 06fb104f09a30311eee125b22c12b6dc76250c1b2428b6c52870073a978b826d |
| G15 | tasks/authorized/TASK-013-GATEWAY-V2-FOUNDATION.md | 67e8ef23 | 85a0d83699ceba7096f274a437fe6a2c3d31510b4e8f8f644dbc4831630fa0e4 |
| G16 | tasks/active/KB-00-GOVERNANCE-BASELINE.md / KB-01-AUTHORITY-BYPASS-REMEDIATION.md | 67e8ef23 | b9c72e658925266225f46c68ef5450d4e9cc193d3d8379cc440ef633e9ecb254 / 37df72169ad82c2e6bb2c8e418bbdaeeac7854058f675e3787f095ae516f4f37 |
| G17 | docs/project-management/DECISION_LOG.md（D-001..D-011） | 67e8ef23 | 610b32cfe33dfbadaa1357d1a1a6a7a6abcda9ec64bac26cea388e21cc84c2c2 |
| G18 | docs/project-management/STATUS.md | 67e8ef23 | 7d7612463900fdb70497a16f01621341876142cd1835ea15250e39ceb89eb605 |
| G19 | docs/project-history/RM2-ADR-001_capability_epoch_and_keri.md | 67e8ef23 | 5dbff4253070d5a1ff87d2928aaa5a5696ab8ffa11a6ae42e0f65e2cf36ef38a |
| G20 | feature/kb02..kb10 分支 tasks/active/KB-02/03/04 卡（git ls-tree + rev-parse 校验） | kb04=d6f4a894, kb10=df85ffe3 | KB-02=53d9df18c895…, KB-03=be1d5766c6c3…, KB-04=693ad4812fe6…（各分支 blob 相同） |
| G21 | feature/kb01-authority-bypass-remediation:tasks/active/KB-01-*.md | 940024dc | 333e7c6d31a4…（与主 HEAD 的 37df7216… 不同） |

## 1. 冲突矩阵

| ID | 身份 | 冲突双方 | 分类 | 严重度 | Owner | refs（path@ref:commit:sha256 / FILE:LINE） | runtime_impact | required_decision |
|----|------|----------|------|--------|-------|----------------------------------------------|----------------|-------------------|
| I-01 | TASK-026 | G11 tasks/blocked/TASK-026（BLOCKED / decision_status=PENDING_TASK_025 / implementation=NOT_STARTED / title="AAOS UI Foundation" / 范围=design system+scaffold+导航+a11y） vs G12 tasks/authorized/TASK-026（ACCEPTED / RATIFIED / COMPLETED / title="AAOS Cockpit UI Foundation（首页屏幕切片）" / 范围=首页视觉壳，commit 9640ce0b） | DUPLICATE_GOVERNANCE_ID / SAME_ID_DIFFERENT_CONTENT | HIGH | 收敛/规划 Agent + Product Owner | G11@67e8ef23:2a2a3dcb…; G12@67e8ef23:8f35c7e2…; git diff --no-index 53+/21- | 同 ID 两张任务卡（title/status/scope 均不同）：验收引用哪张卡决定 ACCEPTED 是否成立；blocked 卡若被当作当前卡将误判任务未实现 | 决定 TASK-026 唯一任务卡（删/归档/合并 blocked 或 authorized）；不指定 canonical |
| I-02 | TASK-027 | G13 tasks/blocked/TASK-027（PROPOSED_FOR_AUTHORIZATION / READY_FOR_AUTHORIZATION / title="AAOS Gateway Presentation Data"） vs G14 tasks/authorized/TASK-027（RATIFIED / IMPLEMENTED_VERIFIED / ACTIVE / title="AAOS Gateway Snapshot 真实只读接入"） | DUPLICATE_GOVERNANCE_ID / SAME_ID_DIFFERENT_CONTENT | HIGH | 收敛/规划 Agent + Product Owner | G13@67e8ef23:0bf0c1c9…; G14@67e8ef23:06fb104f…; git diff --no-index 73+/28- | 同 ID 两张任务卡；authorized 卡引用 GET /api/v2/gateway/presentation/snapshot（aegistrust-gateway-go 面，非 Cloud router） | 决定 TASK-027 唯一任务卡与 API 引用归属（Go Gateway 面） |
| I-03 | CR-010..015（CR-10..15） | 文件名 CR-10/11/12/13/14/15-backend-truth-{1..6}.md（非 padded） vs G1 注册表行 CR-010..CR-015（padded） vs CR-11 正文标题 "# CR-011"（G6 L1，padded） | ALIAS（padded/non-padded）/ REGISTRY_DRIFT | MAJOR | 治理 owner | G1@67e8ef23:68e76582… L33-38; docs/governance/change-requests/CR-{10..15}-*.md; G6@67e8ef23:3f8d72c9… L1 | 编号拼写三处不一致（文件名/注册表/正文）；脚本按 ID 匹配会漏配 | 决定 CR 编号 padded 规范并统一（CR-010 vs CR-10）；不指定 canonical |
| I-04 | CR-002 | G1 注册表状态=AUTHORIZED（L24） vs G3 文件 overall_status=APPLIED（integration_commit b2a4513） vs AGENTS.md 声称 RATIFIED/APPLIED | STATUS_CONFLICT / REGISTRY_DRIFT | MAJOR | 治理 owner | G1@67e8ef23:68e76582… L24; G3@67e8ef23:9df25726… L7-11 | 注册表落后于文件；状态查询方（脚本/agent）按注册表会读到 AUTHORIZED 而非 APPLIED | 决定注册表状态刷新机制 |
| I-05 | CR-008 状态引用 | G7 ADR-012 关联行 "CR-008（…，SUBMITTED）" vs G4 CR-008 文件+AUTHORIZED（2026-08-15）+G1 注册表 AUTHORIZED + G9 已更正为 AUTHORIZED | STATUS_CONFLICT | MAJOR | 治理 owner | G7@67e8ef23:c0d541ce… L5; G4@67e8ef23:f05e8e6d… L5; G9@67e8ef23:3d9f0316… L19 | ADR-012 仍是 SUBMITTED 快照，与已批准的 CR-008 冲突 | 决定 ADR 引用 CR 状态时以哪个时点为准并同步 |
| I-06 | ADR-013 | G8 文件存在（PROPOSED / PIA-01） vs G2 注册表未登记（只列 ADR-001..012） vs CR-009 引用 ADR-013 | REGISTRY_DRIFT / ORPHAN | MAJOR | 治理 owner | G8@67e8ef23:24a7fec2…; G2@67e8ef23:d1b5bd0a… L10-23; G5@67e8ef23:98cc790b… L5 | ADR-013 决策（packages/protocol 单一实现源 + error codes 注册表）无注册表记录；审计引用缺失 | 决定 ADR-013 补登记 |
| I-07 | ADR-001..010 | G2 注册表登记 ADR-001..009（ACCEPTED）+ADR-010（RATIFIED 补录） vs 物理目录 docs/governance/decisions/ 仅 5 文件（README, ADR-011, ADR-012, ADR-013, CR-2026-0814）——ADR-001..010 无物理文件；G10 审计已记录 "ADR-001..009 注册为 ACCEPTED 但仓库无对应物理 ADR 文件" | REGISTRY_DRIFT / ORPHAN（注册表有、文件无） | MAJOR | 治理 owner | G2@67e8ef23:d1b5bd0a… L12-21; G10@67e8ef23:2bdf3344… L185 | 注册表指向不存在文档；ADR 决策正文不可审计 | 决定 ADR-001..010 补写物理文件或降级为历史索引 |
| I-08 | CR-003 | G1 注册表登记 CR-003（SUBMITTED / TASK-002 / 待审计） vs 目录无 CR-003-*.md 文件 | REGISTRY_DRIFT / ORPHAN | MAJOR | 治理 owner | G1@67e8ef23:68e76582… L25 | 注册表条目无正文 | 决定 CR-003 补文件或从注册表移除 |
| I-09 | RM2-ADR-001 | G19 文件存在（ACCEPTED, 2026-08-09, DECISION-01 CapabilityEpoch） vs G2 注册表未登记 vs DECISION_LOG（G17）无对应条目；被 RM2-06 任务卡（cr 字段）引用 | ORPHAN_CANONICAL_REFERENCE / REGISTRY_DRIFT | MAJOR | 治理 owner | G19@67e8ef23:5dbff425…; G2@67e8ef23:d1b5bd0a…; tasks/active/RM2-06-CAPABILITY-SETTLEMENT.md:15 | 已 ACCEPTED 的 RM2 冻结决策不在任何注册表；审计无法按 ADR 索引发现 | 决定 RM2-ADR-001 登记/改名入 decisions/ |
| I-10 | ADR 注册表 ↔ DECISION_LOG | G2 声称与 DECISION_LOG（G17）保持同步 vs G17 只有 D-001..D-011（无 ADR-011/012/013 对应条目，无 PIA-01） | REGISTRY_DRIFT | MAJOR | 治理 owner | G2@67e8ef23:d1b5bd0a… L5-6; G17@67e8ef23:610b32cf… | 两注册表脱节；DECISION_LOG 缺最近 3 个 ADR | 决定双注册表同步机制或单一权威 |
| I-11 | TASK-013..020 状态（DECISION_LOG 快照） | G17 D-009/D-010（2026-08-09）："TASK-013..020 remain BLOCKED until approved" / "only TASK-013 is released" vs 实际任务卡 TASK-013..019 final_status=ACCEPTED（G15 等）、TASK-020=BLOCKED | STATUS_CONFLICT / REGISTRY_DRIFT | MAJOR | 治理 owner | G17@67e8ef23:610b32cf… L18-19; tasks/authorized/TASK-013..020-*.md | DECISION_LOG 为旧快照；与任务卡矛盾 | 决定 DECISION_LOG 条目时点标注/刷新 |
| I-12 | TASK-013 状态（STATUS.md） | G18 STATUS.md（2026-08-09）："TASK-013 AUTHORIZED/NOT_STARTED; no production implementation" vs G15 任务卡 ACCEPTED（commit 6a2820b per gateway-v2/README） | STATUS_CONFLICT | MAJOR | 治理 owner | G18@67e8ef23:7d761246… L29,41; G15@67e8ef23:85a0d836… | STATUS.md 落后任务卡 6 天+；报告方会误读 Gateway V2 进度 | 决定 STATUS.md 刷新周期 |
| I-13 | KB-02..KB-10 任务身份（分支空间） | G9/CR-008 声称 KB-01..KB-10 逐包释放 vs 主 HEAD tasks/active/ 仅 KB-00/KB-01 卡 vs feature/kb02..kb10 分支各有 KB-00..KB-04 卡（KB-02/03/04 blob 跨分支一致：53d9df18/be1d5766/693ad481） | MULTI_CANONICAL（分支空间任务卡） | HIGH | KB 线 owner | G9@67e8ef23:3d9f0316… L46-58; git ls-tree feature/kb0{2..4}…:tasks/active/KB-0{2,3,4}-*.md; CR-008@67e8ef23:f05e8e6d… L10 | KB-02..04 任务卡只存在于分支（未合并入主），治理状态机在主 HEAD 不可见；KB-01 卡在主 HEAD（37df7216）与 kb01 分支（333e7c6d）内容不同 | 决定 KB 任务卡合并/分支收敛策略；不指定 canonical |
| I-14 | KB-00/KB-01 跨分支一致性 | KB-00 主 HEAD=8609efc99def 与 kb01 分支相同；KB-01 主 HEAD=58ba2c77afe1 与 kb01 分支=333e7c6d31a4 **不同** | SAME_ID_DIFFERENT_CONTENT（跨分支变体） | HIGH | KB 线 owner | git rev-parse HEAD:tasks/active/KB-01-*.md=58ba2c77…; feature/kb01-authority-bypass-remediation:tasks/active/KB-01-*.md=333e7c6d… | 同 ID KB-01 卡在 main 与 kb01 分支内容分叉 | 决定 KB-01 卡变体归属（同 I-13 决策） |
| I-15 | CR-2026-0814-RM2-GOVERNANCE-CLOSURE | 文件位于 decisions/ 目录（ID 前缀 CR-）vs 注册表放于 decisions/README.md CR 列表（L36）vs change-requests/ 目录无此文件 | NAMESPACE_SAFE_REUSE（目录归属观察） | MINOR | 治理 owner | docs/governance/decisions/CR-2026-0814-RM2-GOVERNANCE-CLOSURE.md@67e8ef23; G2@67e8ef23:d1b5bd0a… L36 | CR 类型对象存放在 ADR 目录，检索路径不一致 | 决定 CR 归档目录约定 |

## 2. 特殊问题回答

**Q8（有没有同 CR/ADR/TASK ID 不同正文？）— 有：**
1. **TASK-026**: tasks/blocked/ 与 tasks/authorized/ 两张同 ID 卡，title/status/scope 全不同（I-01，HIGH）——最典型。
2. **TASK-027**: 同上（I-02，HIGH）。
3. **KB-01**: 主 HEAD 卡与 feature/kb01 分支卡内容不同（I-14，HIGH）。
4. **CR-002**: 注册表（AUTHORIZED）与文件（APPLIED）状态不同（I-04）。
5. **CR-008 状态引用**: ADR-012 写 SUBMITTED，CR-008 文件/注册表写 AUTHORIZED（I-05）。
6. **CR-011 编号拼写**: 文件名 CR-11 vs 正文标题 CR-011（I-03，同一对象不同拼写，非不同正文）。

**未发现同 ID 的 ADR 双文件**；ADR-001..010 是注册表有、文件无（反向缺失，I-07）。

## 3. 计数汇总（AREA I）

- 冲突登记数: 15（I-01..I-15）
- CRITICAL: 0
- HIGH: 4（I-01, I-02, I-13, I-14）
- MAJOR: 10（I-03, I-04, I-05, I-06, I-07, I-08, I-09, I-10, I-11, I-12）
- MINOR: 1（I-15）
- 阻塞: TASK-026/027 双卡不收敛会阻塞 AAOS 验收引用；KB 分支任务卡不合并会阻塞 KB 线治理状态机（均需 owner 决策后解除，非技术阻塞）
- 需要 governance decision 的 owner: 治理 owner（CR/ADR/注册表）、收敛/规划 Agent + Product Owner（TASK 双卡）、KB 线 owner（KB 卡分支空间）
