# AegisDrive Cloud-Chain Identity Remediation Report（R2-IDENTITY）

> 任务：CLOUD-CHAIN-R2-IDENTITY-REMEDIATION | 模式：IMPLEMENT_AND_VERIFY | 优先级：P1
> 日期：2026-08-04 | 提交策略：两个本地提交（不 push）
> 证据目录：`docs/project-history/evidence/2026-08-04_cloud_chain_identity_remediation/`

---

## 1. 审计基线 commit
- BASE COMMIT = `0347eb8e199bd0f5982e623887997f1cf07795d8`（"Initial upload of AegisDrive project"）
- BRANCH = main；HEAD 基线同上；工作区基线 9586 条未提交变更（既有脏状态，本次仅新增本修复的变更与证据文件）。

## 2. 原始缺陷
1. **链上身份公钥=占位哈希**：outbox worker 用事件 PayloadHash 同时充当 registerEntity 的
   publicKeyHash 与 publicKeyPem（outbox.go 原 311-315）→ 链上身份不可验签。
2. **伪造 tx 降级**：enrollment 在合约缺失时用 `sha256(gateway_id:vehicle_id:now)` 伪造 tx_hash +
   block=1 并将 binding 置 ACTIVE（vehicle.go 原 494-528）。
3. **治理路径必 revert**：governance.go 传 `"0x"+sha256(公钥)`（66 字符）作为 publicKeyHash，
   合约 require 恰 64 字符 → 链上登记从未成功。
4. **默认 ACTIVE 泄漏**：up50 的 status/binding_status/trust_status 默认 ACTIVE/ACTIVE/VERIFIED，
   enrollment INSERT 不写这些列 → 链上未确认时认证状态已是 ACTIVE。
5. **失败路径不同步**：writebackBusinessState 失败分支只更新 key_status，status/binding_status
   保持默认 ACTIVE → 链上失败后签名认证仍可能通过。
6. **指纹盲信**：enrollment 不重算 fingerprint，直接信任请求声明值。

## 3. 根因
身份数据流把"事件完整性摘要（PayloadHash）"与"身份材料（公钥/指纹）"混用；enrollment 依赖
DB 默认值与请求声明而非服务端验证；两条链上注册路径（outbox/治理）参数语义不一致。

## 4. 修改文件
| 文件 | 修改 |
|---|---|
| apps/cloud-api-go/internal/infrastructure/crypto/public_key.go | 新增：NormalizePublicKey / FingerprintForFormat / MarshalSPKIPEM / FingerprintMatches / IsFingerprintOnly / IsVerifiablePublicKey |
| apps/cloud-api-go/internal/infrastructure/crypto/public_key_test.go | 新增：公钥规范化行为测试（11 场景） |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | 新增 up54：链上登记状态列 + outbox payload_json + 历史身份分类 |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations_identity_test.go | 新增：up54 源码守卫 |
| apps/cloud-api-go/internal/infrastructure/outbox/outbox.go | Entry+PayloadJSON；EnqueueWithPayload/Tx；buildIdentityRegistration；loadGatewayIdentity；updateIdentityChainState；chainStatusForOutboxStatus；submitTx 真实公钥注册；writeback 全状态同步 |
| apps/cloud-api-go/internal/infrastructure/outbox/outbox_identity_test.go | 新增：身份注册行为测试 + 源码守卫 |
| apps/cloud-api-go/internal/http/handlers/vehicle.go | enrollment：公钥必填+规范化+指纹校验；删除伪造 tx；显式生命周期列；事务内 outbox；ACTIVE 只归 writeback |
| apps/cloud-api-go/internal/http/handlers/vehicle_identity_test.go | 新增：enrollment/governance 源码守卫 |
| apps/cloud-api-go/internal/http/handlers/governance.go | 治理注册：去 0x 前缀；NormalizePublicKey；无公钥则跳过链上 |

## 5. 修改后的身份数据流
见 `evidence/03_identity_data_flow_after.md`（enrollment → outbox → 链上 → writeback 全链路）。

## 6. 公钥规范化规则
- 接受：`AEGIS-ECDH-P256:<base64 SEC1>`（legacy）、SPKI PEM、raw hex SEC1；全部强制 ECDSA P-256。
- 拒绝：空、非法 PEM/DER、非 ECDSA（RSA 等）、非 P-256 曲线、FINGERPRINT_ONLY、裸 64-hex、
  任意非密钥字符串。
- fingerprint：AEGIS 格式 → `sha256(AEGIS 字符串)`（与 C++ gateway 字节一致）；
  PEM/raw → `sha256(SPKI DER)`。服务端重算并与声明比对（大小写不敏感）。
- 链上：publicKeyHash=重算 fingerprint（64 hex，无 0x）；publicKeyPem=规范化 SPKI PEM。

## 7. DB schema 变化
- gateway_identities：+chain_registration_status / chain_tx_hash / chain_block_number /
  chain_registered_at / chain_last_error（up54，幂等 addColumnIfMissing）。
- governance_anchor_outbox：+payload_json JSON。
- 详见 `evidence/04_database_migration_review.md`。

## 8. Outbox 语义
- payload_hash = 事件完整性摘要（保留，不再承担身份材料职责）。
- payload_json = 稳定身份引用 {entity_id, entity_type, key_id, public_key_fingerprint,
  public_key_algorithm, identity_record_id（事务内回填）, requested_at}。
- worker 以 subject_id 为准加载 gateway_identities 可信记录，重算指纹比对后构造链上参数。
- enrollment 与 outbox 同事务（EnqueueWithPayloadTx）：DB 失败回滚 outbox 行，无孤立事件。

## 9. 合约参数映射（EntityIdentityRegistry.registerEntity）
| 参数 | 语义 | 来源 |
|---|---|---|
| entityId | gateway_id / entity_id | subject_id |
| entityType | "gateway"（outbox）或治理声明的类型 | 调用方 |
| publicKeyHash | 服务端重算 fingerprint（64 hex，无 0x） | NormalizePublicKey |
| publicKeyPem | 规范化 SPKI PEM（真实公钥） | NormalizePublicKey |
| permissions | outbox: "gateway:vehicle_binding"；治理: "ota,vehicle"/"ota,governance,anchor" | 调用方 |
| validFrom/validUntil/trustScore/keyVersion | now / +5y(outbox) 或 +1y(治理) / 80 或 50 / 1 | 调用方 |

## 10. 状态转换
见 `evidence/05_state_transition_matrix.md`。不变式：ACTIVE 唯一入口 = writeback 成功 receipt。

## 11. Fail-closed 行为
- enrollment：公钥缺失/不可解析/指纹不匹配 → 400/422 拒绝；无合约 → CHAIN_UNAVAILABLE（不伪造）。
- outbox worker：身份记录缺失/撤销/占位公钥/指纹不一致 → PERMANENT_FAILED（不上链）；
  合约缺失/RPC 失败 → FAILED/RETRYABLE_FAILED（不伪造 receipt）。
- 治理：无公钥 → skipped；公钥无效 → failed。
- 所有路径均不写伪造 tx_hash；ACTIVE/ANCHORED 必须真实 receipt。

## 12. 测试结果
```text
go test ./... (cloud-api-go)    → 全 PASS（含新增 crypto/outbox/migrations/handlers 守卫）
go test ./... (cloud-workers-go)→ 全 PASS
go test -race (outbox/crypto/handlers) → PASS
C++ gateway 测试（首轮基线）     → PASS
```
详见 `evidence/06_unit_test_results.txt`、`evidence/07_race_test_results.txt`。
注：handlers 测试为 hermetic/源码守卫；行为测试集中在 crypto 与 outbox 纯函数。

## 13. Live 环境 BLOCKED 项
- Besu 未运行 → 无法执行真实 registerEntity / receipt 轮询 / 链上一致性验证。
- Docker 未运行、MinIO 未监听 → 无全栈 E2E。
- MySQL 3306 凭据未知 → 未在未知数据库执行迁移（up54 仅在代码层验证）。
- 相关能力均未以 mock 冒充 PASS（见 `evidence/09_live_environment_status.md`）。

## 14. 历史错误身份记录处理方式
- 无真实公钥（FINGERPRINT_ONLY/裸指纹/任意串）→ up54 标记 `IDENTITY_REENROLL_REQUIRED`，
  需重新 enrollment（不自动生成公钥）。
- 有真实公钥但尚未链上登记 → 保持 `PENDING_CHAIN_REGISTRATION`，可由修复后 outbox worker 登记。
- 已用 PayloadHash 错误上链的历史记录 → 迁移无法识别与自动修复，需治理 RevokeEntity 后重新登记。

## 15. 残余风险
- fingerprint 双算法（legacy AEGIS / SPKI）为兼容 C++ gateway 保留；新 enrollment 仍可能收到
  legacy 指纹。统一为 SPKI 需 C++ 侧升级（未来工作，不影响本修复的正确性）。
- 链上身份仍不参与运行时认证决策（本任务范围外，见首轮 ISE 报告）。
- outbox 无回滚补偿：enrollment 成功但 worker 永久失败时，业务绑定停在 PENDING_RECEIPT，
  不会自动失败——运营需监控 chain_registration_status。
- up54 历史分类基于字符串前缀启发式（AEGIS/PEM），非密码学解析（迁移层避免引入 Go 依赖）。

## 16. 是否需要重新 enrollment
- 新部署：不需要。
- 现有可验证公钥身份（AEGIS/PEM）：不需要重 enrollment，outbox worker 可补登记。
- FINGERPRINT_ONLY / 占位身份：**需要重新 enrollment**（chain_registration_status 标记）。

## 17. 是否需要链上撤销旧身份
- 是（有治理权限时）：历史上以 PayloadHash 登记的 EntityIdentityRegistry 记录应
  RevokeEntity + 重新 registerEntity（真实公钥）。本修复不自动执行链上撤销（链未运行）。

## 18. 后续中央状态机任务边界
- 本任务未触碰中央状态机（statemachine.go 死代码问题）、Merkle 聚合、OTA 任务系统、前端。
- 建议后续独立任务：将身份登记状态机接入 IsValidTransition 或清理死代码；统一 fingerprint
  为 SPKI 并升级 C++；链上身份参与认证决策（ISE Identity 层）。
