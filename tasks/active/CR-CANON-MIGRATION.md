# TASK: CR-CANON-MIGRATION 迁移线收敛（ISE/GC/KB）

## 状态
| decision_status | RATIFIED（D1/D2/D3） | implementation_status | NOT_STARTED |
| registry 依据 | CLASS.MIGRATION + migrations[] 记录（103/104 KB=canonical；GC=SEALED_CONFLICT；ISE v55-67=SEALED_CONFLICT） |

## 目标
按 D1/D2/D3 收敛迁移身份：main 唯一权威线；ISE v55-67 / GC v98-104 登记为 NONCANONICAL_HISTORICAL/SEALED_CONFLICT（保留不删、禁止重放/复用版本号）；103/104 KB blob 为 canonical；live DB 若偏离 canonical → MIGRATION_DRIFT → forward reconciliation（禁止改 schema_migrations 伪装）。

## 范围
- Canonical Registry 迁移行补全（105-108/109 前置链、ISE/GC 封存登记）
- live DB 对账报告（当前变体 vs canonical）
- 若需前向修复：以新 migration 引入（重编号语义），不动旧 blob
- v109 前置链裁定落档（KB 103-108 vs 102）

## 禁止
- 改写任何已应用 migration blob / 版本号复用 / 重放非 canonical digest
- 修改 schema_migrations 制造一致

## 验收
1. registry 迁移行与 01 矩阵 digest 一致；2. live DB 对账报告产出；3. 无任何已应用 migration 被改写（diff 证明）；4. 前向修复（如有）以新号引入并通过 SCHEMA-INTEGRITY 门禁。
