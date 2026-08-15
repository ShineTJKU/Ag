# ADR-013 Protocol Shared Implementation Architecture（PIA-01）

| 字段 | 值 |
|------|-----|
| 状态 | PROPOSED（随 CR-009 评审） |
| 日期 | 2026-08-15 |
| 关联 | CR-009（Backend Truth Protocol Set v1）§10 PIA-01 |

## 1. 决定

建立 `packages/protocol` 作为以下原语的**唯一 Go 实现源**，替代 `apps/cloud-api-go/internal/protocol` 与 `apps/cloud-workers-go/internal/protocol` 双份副本：

```text
canonical_json / evidence_hash / merkle / signature / fingerprint / shared cross-process states / validation helpers
```

并建立 machine-readable 单一错误码注册表（`docs/protocols/registries/error_codes.yaml`），由注册表生成/校验 `packages/protocol/errorcodes_gen.go`，消除三套错误码词汇（protocol §12 / api errors.go / packages/canonical errorcodes.go）。

## 2. 依据

- 协议层勘察 08_DUPLICATION_RISK_MATRIX：两份 internal/protocol 逐字节相同（6 文件），但 states.go 已角色分叉、errors.go 已语义漂移（10 个死 P2-1 码）、verify.go 是第三份签名验证实现；
- 根因：`aegisdrive_protocol_contract_v1.md` 第 10-11 行契约认可双位置为 Go shared library——无单一真源；
- packages/canonical 是 CBOR profile（AEGIS-DETERMINISTIC-CBOR-V1），非 JCS JSON 六原语替代品；引用不存在的 registry/*.yaml、error-codes.csv；
- 两 app 已用 `replace` 引用 packages/*，抽取共享模块技术可行。

## 3. 非目标

- 不合并 packages/canonical 与 packages/protocol（职责不同：CBOR/OperationState vs 六协议原语）；
- 不把各域状态 token（Vehicle ACTIVE / Binding ACTIVE / Governance ACTIVE）合并进一个 shared Status enum（必须对象命名：GatewayBindingState/OtaCampaignState/AnchorFinalityState…）；
- 不动 evidencev29/merkle.go（settlement 平面独立算法）。

## 4. 迁移路径

1. 语义相同实现抽入 packages/protocol；
2. 两 app 经 import/alias 迁移；
3. parity/golden tests PASS；
4. 删除副本；
5. CI 防复制实现回归检查。

## 5. 风险

- 跨模块重构影响面大（cloud-api/workers/gateway-cpp 三方引用）；建议在 Wave 2-F 执行，且必须先完成 T1/T2 契约冻结（避免边重构边改语义）；
- C++ protocol_contract.cpp 与 Go 的 parity 需保持（golden fixtures）。

## 6. 状态

PROPOSED — 待 CR-009 评审通过后生效。