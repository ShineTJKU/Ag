# 04_database_migration_review.md — up54 迁移评审

## 新增列
| 表 | 列 | 类型/默认 | 用途 |
|---|---|---|---|
| gateway_identities | chain_registration_status | VARCHAR(32) NOT NULL DEFAULT 'PENDING_CHAIN_REGISTRATION' | 链上登记生命周期 |
| gateway_identities | chain_tx_hash | VARCHAR(128) NULL | 登记交易哈希 |
| gateway_identities | chain_block_number | BIGINT NULL | 登记区块号 |
| gateway_identities | chain_registered_at | DATETIME NULL | 链上确认时间 |
| gateway_identities | chain_last_error | TEXT NULL | 最近错误 |
| governance_anchor_outbox | payload_json | JSON NULL | 结构化身份引用 |

## 幂等性
- 全部通过 addColumnIfMissing（INFORMATION_SCHEMA 检查），重复执行安全。
- 历史处置 UPDATE 条件限定 chain_registration_status='PENDING_CHAIN_REGISTRATION'（新列默认值），
  幂等：已标记 IDENTITY_REENROLL_REQUIRED 的行不会被重复更新为其他值。

## 历史数据处置（不生成虚假公钥）
- 可解析真实公钥（AEGIS-ECDH-P256:… / PEM）→ 保持 PENDING_CHAIN_REGISTRATION（可由 outbox worker 重新登记）。
- FINGERPRINT_ONLY:… / 空 / 其他任意字符串（含裸 64-hex 旧 fingerprint 行）→ IDENTITY_REENROLL_REQUIRED。
- 已错误上链的历史记录（PayloadHash 已入链）：迁移无法从 DB 判断链上内容，不自动撤销；
  需治理 RevokeEntity + 重新 enrollment/登记（见修复报告 §16-17）。

## 兼容性
- JSON 列：MySQL 5.7+；项目 compose 为 mysql:8，ota_install_tasks.precheck_result_json 等已用 JSON 类型。
- 无破坏性操作（无 DROP、无列类型变更、无 DELETE）。

## 验证
- migrations_identity_test.go：up54 注册顺序、新列声明、历史分类 SQL、禁止伪造公钥（源码守卫）。
- live 迁移执行：BLOCKED（本地 MySQL 凭据未知，未在未知数据库自动执行）。
