# TASK: KB-00-GOVERNANCE-BASELINE — KERI-Besu 治理基线锁定（审计台账 + CR + ADR + 注册表 + 验收映射）

## 状态（五维分离，语义见 operating-policies.md）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-008 AUTHORIZED 2026-08-15，KB-00 治理冻结） |
| implementation_status | COMPLETED（本轮文档/治理工件已产出） |
| validation_status | VALIDATED（KB-00 独立 pre-audit 7/7 PASS，2026-08-15） |
| integration_status | COMMITTED（本任务卡随 TASK BASELINE COMMIT 提交） |
| acceptance_status | NOT_REVIEWED（post-commit seal audit 后提升，记录于 evidence/current/KB-00-GOVERNANCE-BASELINE/） |
| final_status | READY_FOR_REVIEW |
| commit | 随 `task(keri-besu): authorize KB-01 authority-bypass remediation` 提交（hash 见 seal 证据） |
| cr | CR-008（AUTHORIZED 2026-08-15） |
| 能力切片 | control-plane/keri、chain-governance、control-state 治理、授权边界（KB-00 基线） |
| base_commit | 17264f885c343d0b73ab6f065db6cc3e189036d5 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 17264f885c343d0b73ab6f065db6cc3e189036d5

（branch `feature/rm2-01b-keri-go`，`git rev-parse HEAD` 实测；
round 简报的 217e784c 已被后续 TASK-05 提交 fab19fa8/912c3b24/17264f88 取代。）

## 任务目标

锁定 KERI–Besu 双最终性控制平面的治理基线，产出以下工件并保证
**CURRENT FACTS 与 TARGET/PROPOSED 严格分离**：

1. `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md` — KB-00 基线重审计台账（CURRENT FACTS
   带证据路径；GAPS；TARGET 按 AD-KB ID 引用并声明 NOT IMPLEMENTED）。
2. `docs/keri-besu/README.md` — 四文档索引 + KB 工作包→仓库工件映射。
3. `docs/keri-besu/ACCEPTANCE_MAPPING.md` — KB-01..KB-10 → VVP 验收标准 ID 映射。
4. `docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md`
   （AUTHORIZED 2026-08-15）+ change-requests/README.md 注册行。
5. `docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md`
   （PROPOSED，2026-08-15）+ decisions/README.md 注册行。
6. `docs/project-management/DECISION_LOG.md` 追加 D-011。
7. 本任务卡（tasks/active/KB-00-GOVERNANCE-BASELINE.md）。

验收判定标准：不产生任何生产代码/合约/迁移/DB 变更；新文档中无
「已实现 IMPLEMENTED」的虚假声明；注册表行存在且编号与物理文件一致。

## 允许修改

```text
- docs/**（但排除：docs/baseline/**、docs/governance/policies/**、evidence/archive/**）
- tasks/active/KB-00-GOVERNANCE-BASELINE.md
```

（实际落盘：docs/audit/AUDIT_KERI_WITNESS_LEDGER.md、docs/keri-besu/README.md、
docs/keri-besu/ACCEPTANCE_MAPPING.md、docs/governance/change-requests/
CR-008-aegisdrive-keri-besu-dual-finality.md、docs/governance/change-requests/README.md
（仅追加 CR-008 行 + Last updated）、docs/governance/decisions/
ADR-012-keri-besu-dual-finality-control-plane.md、docs/governance/decisions/README.md
（仅追加 ADR-012 行 + Last updated）、docs/project-management/DECISION_LOG.md
（仅追加 D-011 行 + Last updated）、tasks/active/KB-00-GOVERNANCE-BASELINE.md）

## 禁止修改

```text
- 生产代码（apps/**、packages/** 非文档文件）、Solidity 合约（contracts/**）、
  migrations、数据库、docker/进程
- docs/baseline/**
- docs/governance/policies/**
- evidence/archive/**、tasks/completed/**
- 既有 CR/ADR 物理文件与注册表已有行（不得覆盖/改写，仅允许追加新行）
- git add / commit / stage / push
```

## 验收命令（只读，可复现）

```text
# 1. 工作树范围：新增/修改仅限允许路径
git status --porcelain   # 无 production 代码改动；本任务文件在允许路径内

# 2. 审计台账存在且为 DRAFTED；注册行存在
Test-Path docs/audit/AUDIT_KERI_WITNESS_LEDGER.md
Select-String -Path docs/governance/change-requests/README.md -Pattern 'CR-008'
Select-String -Path docs/governance/decisions/README.md -Pattern 'ADR-012'
Select-String -Path docs/project-management/DECISION_LOG.md -Pattern 'D-011'

# 3. 新文档中不得出现 TARGET 内容被宣称 IMPLEMENTED 的虚假声明
#    （允许的 IMPLEMENTED 仅指 CURRENT FACTS 部分，如 verifier 生产路径）
Select-String -Path docs/keri-besu/*.md, docs/audit/AUDIT_KERI_WITNESS_LEDGER.md `
  -Pattern 'KeriControlRegistry.*implemented|witness network.*implemented|bridge.*implemented' -CaseSensitive:$false
#    期望：除明确标注 NOT IMPLEMENTED / TARGET 外无匹配（人工核对上下文）

# 4. ID 一致性：物理文件与注册行编号一致
#    CR-008 / ADR-012 / D-011 三个编号必须分别与
#    docs/governance/change-requests/CR-008-*.md、
#    docs/governance/decisions/ADR-012-*.md、
#    DECISION_LOG.md 的 D-011 行一一对应

# 5. 保留检查：未改动 docs/baseline/**、docs/governance/policies/**、
#    evidence/archive/**、tasks/completed/**（git status 确认）
```

## 必须产生的证据

依据 `docs/governance/policies/acceptance-evidence.md`（验收包结构 + metadata.json +
manifest.sha256）：

- git-status.txt：验收时工作树状态（含本任务新增文件清单）
- 命令原文与输出：上述验收命令的执行输出与退出码
- changed-paths.txt：本任务实际变更路径清单（全部在允许范围内）
- 残留检查：无进程/端口/临时文件残留（本任务不启动任何进程）
- manifest.sha256：证据目录内全部文件哈希
- 证据目录：`evidence/current/KB-00-GOVERNANCE-BASELINE/<YYYYMMDDTHHMMSSZ>/`

## 提交条件

- 全部验收 PASS → 允许提交（`chore(governance): KB-00 KERI-Besu baseline freeze` 或
  等价单一意图提交），validation_status = VALIDATED，integration_status = COMMITTED，
  candidate_commit = <sha>
- 任一验收失败 → validation_status = REJECTED，COMMIT = NONE，保留工作区供审计；
  进入修复轮次（max_remediation_rounds = 2）
- 超过修复轮次上限 → 暂停任务，输出根因报告，必要时新建 CR/ADR

## 审计要求

由审计 Agent 独立重放全部验收命令，核对：
1. 变更路径全部在允许范围内（无生产代码/合约/迁移/DB）
2. 测试结果与存档一致
3. 无 mock/fallback 掩盖；无「TARGET 写成 IMPLEMENTED」的虚假完成
4. manifest.sha256 完整；注册行与物理文件编号一致（CR-008/ADR-012/D-011）

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 →
需求/设计/测试/工具判定 → 新 CR/ADR（如需要）。
