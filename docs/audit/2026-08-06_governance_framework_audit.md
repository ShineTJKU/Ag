# AegisDrive 治理框架差距审计

| 字段 | 值 |
|------|-----|
| 审计 ID | AUD-20260806-001 |
| 日期 | 2026-08-06 |
| 审计对象 | 项目现状 vs 「基线—变更—实现—验收—证据」五层治理体系（CR-002） |
| 基线 | v1.0（docs/baseline/README.md） |
| 审计时 HEAD | d732fd7（wp10） |
| 结论 | GAP-001..006 已识别；整改以 CR-002 落地，实施任务 TASK-001 执行中 |

## 一、审计范围与方法

- 范围：仓库结构、项目管理文档、git 状态、证据存放、Agent 入口
- 方法：只读检查（git status/log、目录与文档审查），不运行构建/测试
- 证据引用均为可重放事实（文件路径、git 输出）

## 二、现状 vs 目标体系

| 体系层 | 框架要求 | 审计前现状 | 判定 |
|--------|----------|-----------|------|
| 1. 基线层 | 受控基线：产品是什么/边界/权威文档 | 无 docs/baseline/；权威文档分散在 docs/architecture、docs/protocols 等，无"不可修改"声明 | **GAP-001** |
| 2. 状态层 | 机器可读状态：PROJECT.yaml + capabilities.yaml | 有 STATUS.md 等 Markdown 文件，无机器可读状态；无能力树 | **GAP-002** |
| 3. 变更层 | CR 控制公共边界变化 | 有 DECISION_LOG（5 条），无 CR 模板/注册表 | **GAP-003** |
| 4. 任务层 | 封闭任务包（base_commit + 允许/禁止路径 + 验收命令） | BACKLOG 为待办表，无封闭任务包 | **GAP-004** |
| 5. 证据层 | evidence/current + archive + manifest.sha256 | 证据散落 artifacts/、docs/reports/、archive/，无 manifest 与六值结果集 | **GAP-005** |
| 6. Agent 入口 | AGENTS.md 操作规则 | 无根级 AGENTS.md | **GAP-006** |

## 三、GAP 明细

### GAP-001 无基线层
- 事实：`docs/` 无 baseline 目录；权威文档无修改权限声明
- 风险：Agent 可能修改契约文档或产品文档声称实现
- 整改：建立 `docs/baseline/README.md` 受控索引（CR-002 §9）

### GAP-002 无机器可读状态
- 事实：`docs/project-management/` 只有 Markdown；EVIDENCE_INDEX 全 UNKNOWN
- 风险：状态无法被 CI/Agent 自动校验，IMPLMENTED 与 ACCEPTED 混淆
- 整改：`PROJECT.yaml` + `capabilities.yaml`（27 个切片，四维状态）

### GAP-003 无 CR 流程
- 事实：DECISION_LOG 为索引式记录，无模板、无授权状态机
- 风险：公共边界变化无门禁
- 整改：CR 注册表 + 模板；历史变更追溯登记 CR-001

### GAP-004 任务非封闭
- 事实：BACKLOG 条目无 base_commit、无路径边界、无验收命令
- 风险：Agent 越界修改、混入无关变更、无法复现验收
- 整改：`tasks/` 生命周期目录 + TASK 模板；P0 转 TASK-001/002/003

### GAP-005 证据不统一
- 事实：历史证据目录结构不一（reports、artifacts、root-archive），无
  manifest.sha256，无失败证据规范
- 风险：验收不可重放，状态不可验证
- 整改：`evidence/` 目录 + manifest 模板 + 六值结果集（acceptance-evidence.md）

### GAP-006 无 Agent 入口
- 事实：根目录无 AGENTS.md；Agent 无操作规则
- 风险：模糊指令被直接当开发指令执行
- 整改：根级 `AGENTS.md`（角色、权威源、禁止项、完成定义、提交规则）

## 四、整改映射

| GAP | 整改动作 | 归属 |
|-----|----------|------|
| GAP-001 | docs/baseline/ | CR-002 / TASK-001 |
| GAP-002 | PROJECT.yaml + capabilities.yaml | CR-002 / TASK-001 |
| GAP-003 | docs/governance/change-requests/ + decisions/ | CR-002 / TASK-001 |
| GAP-004 | tasks/ | CR-002 / TASK-001 |
| GAP-005 | evidence/ | CR-002 / TASK-001 |
| GAP-006 | AGENTS.md | CR-002 / TASK-001 |
| 附加 | 根目录杂物归档（.tmp_gapmat 删除、.up64ddl_extracted.sql 归档、.workbuddy 忽略） | CR-002 / TASK-001 |
| 延续 | Git 工作树分类（数千删除） | CR-003 / TASK-002 |
| 延续 | 门禁证据刷新（EVIDENCE_INDEX UNKNOWN） | TASK-003 |

## 五、整改后遗留风险

| 风险 | 说明 | 处置 |
|------|------|------|
| 27 个能力均无 dated 验收证据 | capabilities.yaml 诚实标注 NOT_REVIEWED | 提升状态需补证据，纳入门禁流程 |
| 历史报告未独立重放 | evidence 字段仅为追溯引用 | 审计 Agent 逐能力重放 |
| 工作树数千未审阅删除 | TASK-002 只分类不操作 | 分类完成后由收敛 Agent 决定 keep/restore |
| 本地环境差异（Windows/Linux） | 门禁部分命令需双平台 | TASK-003 记录 BLOCKED 项 |

## 六、审计结论

项目具备强 CR 治理雏形（docs/project-management/），但未形成「基线—能力—
任务—证据」闭环。按 CR-002 整改后，六层体系可支撑多 Agent 持续开发。
审计 Agent 未修改任何文件（本报告由治理流程记录）。
