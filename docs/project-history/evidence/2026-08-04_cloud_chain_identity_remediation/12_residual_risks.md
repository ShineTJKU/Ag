# 12_residual_risks.md — 残余风险

| # | 风险 | 等级 | 处置建议 |
|---|---|---|---|
| 1 | fingerprint 双算法（AEGIS legacy / SPKI）保留，新 enrollment 仍可能为 legacy 指纹 | LOW | C++ gateway 升级为 SPKI 指纹后统一（未来任务） |
| 2 | 链上身份不参与运行时认证决策（认证仍只查 MySQL） | MEDIUM | ISE Identity 层独立任务：resolveEntity 进中间件 |
| 3 | enrollment 成功但 outbox worker 永久失败时，绑定停在 PENDING_RECEIPT 无自动失败补偿 | MEDIUM | 运营监控 chain_registration_status；可加过期策略 |
| 4 | up54 历史分类用字符串前缀启发式（AEGIS/PEM），非密码学解析 | LOW | 迁移层有意避免引入 Go 依赖；新 enrollment 不受影响 |
| 5 | 历史 PayloadHash 错误上链记录需人工治理 RevokeEntity + 重登记（链未运行，未执行） | MEDIUM | 链恢复后执行治理操作 |
| 6 | writeback 多表写回（bindings/gateways/identities/vehicles）无单事务包裹 | LOW | 崩溃中间态有 outbox recoverStuck + 幂等 COALESCE 兜底 |
| 7 | governance 治理注册与 enrollment 的 permissions/validUntil/trustScore 参数仍不同（业务语义差异） | LOW | 属设计差异，非正确性缺陷 |
| 8 | live E2E（Besu/MySQL/全栈）未执行（环境 BLOCKED） | MEDIUM | 链与栈恢复后执行 live 验收 |

## 已消除的风险
- PayloadHash 冒充链上公钥 → 消除（buildIdentityRegistration 强制真实公钥+指纹校验）
- enrollment 伪造 tx_hash 置 ACTIVE → 消除（删除分支，ACTIVE 唯一入口=成功 receipt）
- 治理 0x 前缀导致合约 revert → 消除（64 hex 无前缀）
- up50 默认 ACTIVE 泄漏 → 消除（enrollment 显式写生命周期列，writeback 成功/失败同步）
