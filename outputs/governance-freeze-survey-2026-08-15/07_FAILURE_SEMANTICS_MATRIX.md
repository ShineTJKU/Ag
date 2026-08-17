# 07 — FAILURE SEMANTICS MATRIX（失败语义矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

分类：ATOMIC_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY / UNDEFINED / CONFLICTING。
证据来源：DIRECT / ARCHIVED-20260815（行号时点 5e55621f，冻结前须重核）/ UNKNOWN。

| ACTION | PRIMARY MUTATION | AUDIT SIDE EFFECT | EVIDENCE SIDE EFFECT | OUTBOX | EXTERNAL EFFECT | ROWS_AFFECTED | CURRENT RETURN | CAN RETURN 200 WITH FAILURE? | PROTOCOL OWNER | STATUS | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Evidence 单锚定（POST /evidence/anchor） | 发送 Besu tx（零地址） | 有 | 无（零地址无存储） | 无 | 链上裸转账（无合约） | n/a | 成功 | **是**（tx 成功即 200，实际无锚定） | 无（CR-010 拟 T1） | **CONFLICTING** | ARCHIVED EV-02 |
| Evidence batch 锚定 | 提升 ANCHORED | 有 | 伪 ANCHORED | 无 | 无合约代码 | 1 行 | 成功 | **是** | 无（T1） | **CONFLICTING** | ARCHIVED EV-01 |
| 声誉证据写入（reputation） | raw INSERT evidence_events | 无 | 空 payload_hash（不可 merkle） | 无 | 无 | 1 行 | 成功 | 是（证据不完整仍成功） | 无 | **CONFLICTING** | ARCHIVED V2X-F06 |
| V2X EvaluateCandidate 证据 | 写证据 | 有 | `_ = s.writeEvidence` 错误被吞（service.go:157,243；werr==nil guard :293） | 无 | 无 | 1 行 | 成功 | **是** | 无 | **UNDEFINED**（应 BEST_EFFORT 但被吞） | ARCHIVED V2X-F07 |
| OTA release anchored 审计 | 写审计（release.anchored） | 先于链上尝试写（otasvc:374-377）；UPDATE 错误被丢弃（ota.go:351-363） | 无 | 无 | 链上尝试可失败 | 1 行 | 成功 | **是**（链失败仍留误导审计） | 无 | **CONFLICTING** | ARCHIVED OTA-F05 |
| OTA 治理操作审计 | 写审计 | 多处审计 insert 错误忽略（ota_extra.go:701-706,733-739,766-770,790-794） | 无 | 无 | 无 | 1 行 | 成功 | 是（审计缺失仍成功） | 无 | **UNDEFINED** | ARCHIVED OTA-F08 |
| DK DecideRequest/RevokeGrant | 改 grant 状态 | 有 | 无 | 无 | 无 | 未检查（service.go:241-246,333-338） | 成功 | **是**（前置态不符 → 200 no-op） | 无 | **UNDEFINED** | ARCHIVED DK-F8 |
| DK status 聚合 | 查询 | — | — | — | — | 列不存在 live 1054 被吞（runtime.go:779-782） | 成功 | 是（恒空返回） | 无 | **CONFLICTING** | ARCHIVED DK-F1 |
| Evidence ingress（PostEvent） | 持久化 event+EVIDENCED | 审计错误被吞（evidence.go:123-126） | 主写 | 无 | 副作用可能 409 | 1 行 | 部分失败 | 部分（先写后验副作用） | 无（CR-011 拟 T2） | **UNDEFINED**（原子性缺失） | ARCHIVED EV-08 |
| Governance grant 持久化 | grant + outbox + receipt 门控 ACTIVE | 有 | 无 | **有**（outbox） | Besu tx（无目标代码） | 1 行 | 成功 | 否（receipt 门控真实） | CR-002/TASK-09 | **DURABLE_EXTERNAL**（链侧不真实） | DIRECT：TASK-09；ARCHIVED |
| Settlement 结算 | 写 settlement_record | — | — | — | — | 0 行 | 无（worker 未部署） | — | 否（诚实 fail-closed） | 无 | **GOVERNANCE_GAP**（不可执行） | ARCHIVED WG-01 |
| OTA 无鉴权 mutation（bind-target/execute-sim/release-proposals） | 匿名写 DB | 无 | 无 | 无 | 无 | 1 行 | 成功 | 是（匿名成功） | 无 | **CONFLICTING**（鉴权缺失） | ARCHIVED OTA-F02 |

## 关键结论

- **200-with-failure 是系统性模式**：至少 8 类 mutation 可返回成功但真实副作用未发生/无法证明。
- 无任何对象达到 ATOMIC_MANDATORY（唯一接近 DURABLE_EXTERNAL 的是 Governance grant outbox，但链侧无合约代码）。
- 审计/证据副作用普遍为 BEST-EFFORT 且错误被吞（而非诚实降级）。

## COUNT SUMMARY

```text
ACTION_COUNT = 12
ATOMIC_MANDATORY_COUNT = 0
DURABLE_EXTERNAL_COUNT = 1
BEST_EFFORT_OBSERVABILITY_COUNT = 0（均被吞而非诚实降级）
UNDEFINED_COUNT = 5
CONFLICTING_COUNT = 6
CAN_RETURN_200_WITH_FAILURE_COUNT = 9
```
