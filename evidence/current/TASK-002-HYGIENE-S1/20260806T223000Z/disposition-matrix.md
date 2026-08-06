# TASK-002 工作树处置矩阵（只读分类）

生成时间: 2026-08-06T22:30:00+08:00
数据源: evidence/current/TASK-002-HYGIENE-S1/20260806T223000Z/git-status.txt
分类原则: 只分类，不修复；本任务未执行任何 git 索引/内容操作（git status 快照前后无差异）

## 一、删除组（D，约 9337 项）

| 路径组 | 数量 | 变更类型 | 来源 | 是否需要 | 处置决定 | 后续任务 |
|--------|------|----------|------|----------|----------|----------|
| _release_snapshot/** | 6188 | 删除 | 旧 release 快照 | 否（副本已存在于 archive/release-snapshots/AegisDrive_RC1_20260704_SourceOnly） | ARCHIVE（已迁移，删除原跟踪路径=确认迁移） | TASK-004 |
| AegisDrive_UI_References/** | 2282 | 删除 | 旧 UI 参考 | 否（副本已存在于 references/ui/AegisDrive_UI_References） | ARCHIVE（已迁移） | TASK-004 |
| apps/gateway-cpp、apps/qt-cockpit、apps/vehicle-simulator/** | 425 | 删除 | 源码迁移 | 是（新位置 cockpit-runtime/ 已存在对应目录） | ARCHIVE（已迁移，删除旧路径前抽样哈希比对） | TASK-004 |
| reports/**（根历史报告+图+生成脚本） | 209 | 删除 | 历史报告 | 部分（docs/reports/root-archive/ 已建立） | ARCHIVE（核对已归档部分） | TASK-004 |
| outputs/** | 50 | 删除 | 旧截图/测试产物 | 否（副本在 artifacts/outputs/） | ARCHIVE | TASK-004 |
| deliverables/** | 5 | 删除 | 交付物文档 | 否（迁移至 docs/deliverables/） | ARCHIVE | TASK-004 |
| .trae/** | 52 | 删除 | 本地工具状态 | 否 | DELETE_AS_GENERATED（本地工具态，磁盘已不存在） | TASK-004 |
| .tmp_research_paper_writing_skills/** | 43 | 删除 | 临时目录 | 否（正式副本 reports/external/Research-Paper-Writing-Skills-main） | DELETE_AS_GENERATED | TASK-004 |
| .workbuddy/** | 8 | 删除 | 本地 Agent 记忆 | 否（已加入 .gitignore） | DELETE_AS_GENERATED | TASK-004 |
| scripts/（一次性脚本 14 项） | 14 | 删除 | 按 2026-08-02 目录规范迁移 | 按 INDEX.md 记录已迁移 | ARCHIVE（已按规范迁移） | TASK-004 |
| contracts/（build-info 生成物 2 + SECURITY_REMEDIATION_REPORT 1） | 3 | 删除 | 生成物/报告 | 生成物否，报告已归档 | DELETE_AS_GENERATED（build-info）+ ARCHIVE（报告） | TASK-006 |
| 根目录一次性脚本/测试（test_*.py、verify_*.py、*_e2e.py、start/stop/status-*.ps1 等） | ~40 | 删除 | 历史验证脚本 | 待定 | SPLIT_TO_TASK（归档至 scripts/deprecated 或删除，需人工确认） | TASK-005 |
| 根目录一次性报告（*_REPORT.md、*_inventory.md、overview.md、DESIGN.md 等） | ~20 | 删除 | 历史文档 | 待定 | SPLIT_TO_TASK（归档至 docs/reports/root-archive/） | TASK-005 |
| 根目录 misc（1.bin、3DFront.zip、.codebuddy、gw_*.txt、login.json 等） | ~10 | 删除 | 根杂物 | 否 | ARCHIVE（root-archive 已建） | TASK-005 |

## 二、修改组（M，142 项）

| 路径组 | 数量 | 来源 | 是否需要 | 处置决定 | 后续任务 |
|--------|------|------|----------|----------|----------|
| apps/**（cloud-api-go / cloud-workers-go / vehicle-ingress-go / console-web） | 75 | WP9/10 既有开发 | 是（未验证） | KEEP_FOR_REVIEW | TASK-010 |
| scripts/** | 26 | 既有开发 | 是 | KEEP_FOR_REVIEW | TASK-010 |
| contracts/**（artifacts/cache 生成物 18 + 源码/测试/脚本 4） | 22 | 部署与开发 | 生成物否 | DELETE_AS_GENERATED（18 生成物）+ KEEP_FOR_REVIEW（4 源码） | TASK-006/TASK-010 |
| infra/**（compose + genesis） | 8 | 既有开发 | 是 | KEEP_FOR_REVIEW | TASK-010 |
| docs/protocols/**（evidence_integrity_contract.md、gateway_signed_request_contract.md） | 2 | **协议契约修改** | 是（影响基线） | SPLIT_TO_TASK（需边界审计，判定是否补 CR） | TASK-012 |
| docs/reports/** | 2 | 报告更新 | 是 | KEEP_FOR_REVIEW | — |
| configs/**（env + 合约地址） | 3 | 配置 | 待验证 | KEEP_FOR_REVIEW | TASK-010 |
| src/aegisdrive.egg-info/SOURCES.txt | 1 | 生成物 | 否 | DELETE_AS_GENERATED | TASK-006 |
| pnpm-lock.yaml | 1 | 依赖变更 | 待审 | KEEP_FOR_REVIEW（依赖变更需审计） | TASK-010 |

## 三、新增组（??，约 112 项）

| 路径组 | 来源 | 处置决定 | 后续任务 |
|--------|------|----------|----------|
| cockpit-runtime/**（gateway-cpp/qt-cockpit/vehicle-simulator 迁移源） | 源码迁移 | KEEP_FOR_REVIEW（与删除组配对核验） | TASK-004/TASK-010 |
| apps/cloud-api-go 新 svc 与 handlers（wp9/wp10） | 既有开发 | KEEP_FOR_REVIEW | TASK-010 |
| apps/cloud-workers-go 新增（verify/raw_signature 等） | 既有开发 | KEEP_FOR_REVIEW | TASK-010 |
| apps/console-web 新视图/组件/spec | 既有开发 | KEEP_FOR_REVIEW | TASK-010 |
| contracts/ 新合约源码与 build-info | 开发+生成物 | KEEP_FOR_REVIEW（源码）/ DELETE_AS_GENERATED（build-info） | TASK-006/TASK-010 |
| docs/project-history、docs/design、docs/deliverables、docs/audit 新报告 | 文档 | KEEP_FOR_REVIEW | — |
| scripts/entrypoints、deprecated、test_only、verification、cockpit.ps1 | 脚本整理 | KEEP_FOR_REVIEW | TASK-010 |
| infra/docker 新 Dockerfile/compose | 开发 | KEEP_FOR_REVIEW | TASK-010 |
| wp9_migrate_run*.txt、soc_wp9_integration*.txt | 一次性运行日志 | DELETE_AS_GENERATED | TASK-006 |
| reports/screenshots 新 qt-cockpit png | 截图 | ARCHIVE（按规范移入 artifacts） | TASK-006 |
| archive/**、artifacts/**、references/**、design/**、创新性研究/ | 归档/参考 | KEEP（已按目录规范） | — |

## 四、覆盖率

| 类别 | 组数 | 处置覆盖 |
|------|------|----------|
| 删除组 | 14 | 100%（无 BLOCKED_UNKNOWN_ORIGIN；迁移来源均可由新位置/INDEX.md 佐证） |
| 修改组 | 9 | 100% |
| 新增组 | 11 | 100% |

## 五、结论

- 无 unknown-origin 组：全部删除组都可追溯到迁移目标或清理记录（INDEX.md 2026-08-02、archive/、references/、cockpit-runtime/）
- 最大风险组：docs/protocols/ 契约文档修改（TASK-012，先于其他处理）
- 全部处置仅产生后续任务，不产生"大清理提交"
