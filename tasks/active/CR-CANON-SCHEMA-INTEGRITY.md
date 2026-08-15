# TASK: CR-CANON-SCHEMA-INTEGRITY migration digest 守门机制（第一优先）

## 状态
| decision_status | RATIFIED（CG-V1-RATIFICATION 派生，用户 2026-08-15 授权） |
| implementation_status | NOT_STARTED |
| cr | 本卡自身即 CR（涉及 schema_migrations 数据模型变更，需走治理批准后动代码） |
| registry 依据 | CLASS.MIGRATION（D1/D2）+ A-12 |

## 目标
给 schema_migrations 增加 migration 内容指纹/checksum 列，并在 startup 与 CI 做 drift 校验，使"同 version 不同 digest"被机器阻断（对应自动检查规则：same namespace + same version + different digest => FAIL）。

## 范围（允许）
- apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（ensureSchemaMigrations / RunMigrations 增加内容指纹记录 + drift 检测）
- 新增迁移或启动时补列（谨慎处理 bootstrap 自身：指纹列随 ensureSchemaMigrations 建表 + 存量行启动回填）
- CI 门禁脚本（对比 registry 中 canonical digest vs 工作树 blob）
- 测试：同 version 不同 digest => FAIL 的回归测试（含 103/104 双变体场景）

## 禁止
- 修改任何已应用 migration 的内容/名称/顺序
- 用 checksum 列"伪装一致"（检测到漂移必须 FAIL，不允许静默通过）
- 触碰 103–108 / ISE / GC 内容（那是 CR-CANON-MIGRATION）

## 验收
1. 全量 RunMigrations 后 schema_migrations 每行有 content_sha256；
2. 篡改任一已应用 migration 文件（改内容不改版本）→ 启动 FAIL（drift 检测）；
3. CI 增加 registry-digest 比对门禁；
4. 既有 8 套集成测试仍 PASS（真实 MySQL 隔离库）；
5. 零生产语义变更（除新增指纹列）。

## 证据
acceptance.log / 回归输出 / manifest.sha256 / changed-paths
