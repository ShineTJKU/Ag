# 06 — TRUTH SOURCE MATRIX（真值来源矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

对 API 响应安全/状态字段逐项判定：AUTHORITATIVE? / DERIVED? / CONFIGURED? / HARDCODED? / UNKNOWN SUPPORTED? / CURRENT VIOLATION。
证据来源：DIRECT / ARCHIVED-20260815（行号时点 5e55621f，冻结前须重核）/ UNKNOWN。

| DTO FIELD | SOURCE | SOURCE TYPE | AUTHORITATIVE? | DERIVED? | CONFIGURED? | HARDCODED? | UNKNOWN SUPPORTED? | CURRENT VIOLATION | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| chain_confirmed（gateway profile / 授权列表） | vehicle.go:917 硬编码 true | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 从未链上确认却声明确认 | ARCHIVED DK-F2 |
| chain_connected（/evidence/status） | evidence_extra.go:63 硬编码 true；healthmatrix ChainConnected=AnchoredEvents>0 代理（healthmatrixsvc/service.go:267） | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 假绿；代理口径非连通性 | ARCHIVED EV-04；DIRECT（Agent 矩阵） |
| risk_level（/v2x/ops/candidates/{id}/action MARK_RISK） | 只写审计不改状态 | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | 否 | 否 | 成功但字段不更新 | ARCHIVED V2X-F01 |
| status（多端点） | 混合（DB 真实 + 强制 ACTIVE + 双状态机） | 混合 | 部分 | 部分 | 否 | 部分（ACTIVE） | 部分 | 强制 ACTIVE/双词汇 | ARCHIVED VEH-F02/OTA-F04 |
| health（/runtime/matrix 自检） | runtime.go:397-411 硬编码 PASS | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 自检无意义 | ARCHIVED VEH-F11 |
| peer（/chain/peers、/besu/peers） | chain.go:113-118、besu.go:121-126 编造 peer-N | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 假 peer 列表 | ARCHIVED EV-05 |
| total_tx（/besu/metrics） | besu.go:281 total_tx=totalBlocks | PRODUCTION_IMPLEMENTATION | 否 | **是（错误派生）** | 否 | 否 | 否 | 区块数冒充交易数 | ARCHIVED EV-05 |
| valid_until（gateway profile） | vehicle.go:924 假 now()+30d | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是（伪造）** | 否 | 假过期 | ARCHIVED DK-F3 |
| last_updated（vehicles） | 查询时 now() | PRODUCTION_IMPLEMENTATION | 否 | **是（伪造派生）** | 否 | 否 | 否 | 假新鲜度 | ARCHIVED GOV-02 |
| availability（/fleet/status） | fleet.go:17-20 启发式（status ACTIVE 等） | PRODUCTION_IMPLEMENTATION | 否 | **是（启发式）** | 否 | 部分（OPERATIONAL :59） | 否 | 生命周期/可用性混义 | ARCHIVED VEH-F04/F07 |
| freshness | 无协议（T3 拟定） | — | 否 | 否 | 否 | 否 | 否 | 未定义 | DIRECT：CR-009 T3 |
| authority（console identity 块） | console.go:151-161 control_states 标 AUTHORITATIVE | PRODUCTION_IMPLEMENTATION | 否 | **是（误标）** | 否 | 否 | 否 | 合成行可被标权威 | ARCHIVED VEH-F10 |
| verified（KERI 相关） | verifier relay（fail-closed PASS） | REAL_PROCESS | 部分（上游） | 否 | 否 | 否 | 是（UNKNOWN） | 与业务授权混义风险 | ARCHIVED：relay fail-closed PASS |
| trusted（V2X） | 基于模拟位置（WG-04） | PRODUCTION_IMPLEMENTATION | 否 | 是（模拟输入） | 否 | 否 | 否 | 真实性建立在模拟上 | ARCHIVED WG-04 |
| deployed_at / version / chain_id（/chain/contracts） | chain.go:21-23 硬编码（2026-06-23T00:00:00Z、1.0.0） | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 假部署时间/版本（与 live 链冲突） | DIRECT（Agent 矩阵，HEAD 核验 chain.go:21-23） |
| placeholder 地址/hash | GOV-03 chain_address='' / latest_tx_hash=nil；EV-06 64 零占位 hash | PRODUCTION_IMPLEMENTATION | 否 | 否 | 否 | **是** | 否 | 空串/占位冒充地址/哈希 | ARCHIVED GOV-03/EV-06 |
| operations 终态（SETTLED/COMPLETED） | settlement worker 缺失 | — | 否 | 否 | 否 | 否 | 否 | 终态不可达（诚实 fail-closed） | ARCHIVED WG-01 |
| deployment readiness（/deployment/status） | runtime.go:817-841 文件存在检查 | PRODUCTION_IMPLEMENTATION | 否 | 是（错误派生） | 否 | 否 | 否 | 非部署健康 | ARCHIVED VEH-F12 |

## 关键结论

- **HARDCODED**：chain_confirmed、chain_connected、health self-PASS、peer-N、now()+30d、占位 hash/空地址 —— 6 类字段。
- **伪造派生**：total_tx=totalBlocks、last_updated=now()、availability 启发式、deployment 文件存在检查。
- **诚实面**（未列为违规）：CPDL /console/* 读取、UNKNOWN/NOT_CONFIGURED 语义（healthmatrixsvc）、KERI relay fail-closed —— 均为 ARCHIVED 主报告确认真实。

## COUNT SUMMARY

```text
FIELD_COUNT = 19
AUTHORITATIVE_COUNT = 1（verified 部分）
HARDCODED_TRUTH_COUNT = 10
FAKE_DERIVED_COUNT = 4
CONFIGURED_TRUTH_COUNT = 1（NOT_CONFIGURED 诚实）
UNKNOWN_SUPPORTED_COUNT = 2
TRUTH_SOURCE_GAP_COUNT = 2（freshness、STALE 无协议）
```
