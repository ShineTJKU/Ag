# EVENT HASH NAMESPACE — 事件哈希命名空间注册表

```text
STATUS      = BINDING（Owner Runtime-first Convergence 指令 §3，2026-08-15）
AUTHORITY   = BACKEND-RUNTIME-CONVERGENCE-V1 主计划 §1 P1
PURPOSE     = 不同公式的"事件哈希"不得共用 `event_hash` 一个名字（Owner 明令）。
             现有 AEGIS-EVIDENCE-V1 算法不改；其它公式重新命名 namespace。
```

## 1. 注册表

| NAMESPACE | 公式/算法 | 定义位置 | 用途 | 状态 |
|---|---|---|---|---|
| **EvidenceEventHashV1** | `sha256(protocol_version\|vehicle_id\|gateway_id\|event_type\|seq\|prev_hash\|payload_hash)`（7 字段，AEGIS-EVIDENCE-V1） | `apps/cloud-api-go/internal/protocol/evidence_hash.go` `EventHash`（别名入口 `EvidenceEventHashV1`）；worker 侧 `apps/cloud-workers-go/internal/protocol/evidence_hash.go`（CARD-19 单源化前双份，语义一致） | `evidence_events.event_hash` 唯一规范公式 | **CANONICAL** |
| **LegacyEvidenceEventHash** | 6 字段旧公式（无 identity 字段的 legacy caller 回退） | `apps/cloud-api-go/internal/application/evidencesvc/service.go` `legacyEventHash` | 仅 legacy 无身份事件；新事件必须 7 字段 | LEGACY / DEPRECATED |
| **EvidenceRecordHashV1** | `H("AEGIS:EVIDENCE:v2" \|\| canonical_record_without_signature)`（§43.1） | `packages/evidencev29/evidence_record.go` `EvidenceRecord.EventHash`（别名 `EvidenceRecordHashV1`） | evidence_record v29 链 | DISTINCT（不同算法，独立命名） |
| **DigitalKeyEventHashV1** | digitalkeyv29 engine 自有 hash（hashToHex） | `packages/digitalkeyv29/engine.go`（`EventHash` 字段 = 本命名空间） | digital key v29 事件 | DISTINCT |
| **V2XEventHashV1** | v2xclosure 事件 hash | `packages/v2xclosure/event.go`（`EventHash` 字段 = 本命名空间） | V2X 事件 | DISTINCT |
| **TrustEventHashV1** | （未定义） | — | trust 域若引入事件哈希，禁止复用 EvidenceEventHashV1 公式 | RESERVED / NOT YET DEFINED |
| **SettlementEventHashV1** | （未定义） | — | settlement 域若引入事件哈希，禁止复用 EvidenceEventHashV1 公式 | RESERVED / NOT YET DEFINED |

## 2. 规则

```text
1. evidence_events.event_hash 列 = EvidenceEventHashV1（唯一公式；legacy 行保留，禁止改写）
2. 任何域引入新事件哈希 → 先在本表登记 namespace，禁止叫裸 `event_hash`
3. Trust/Settlement 命名空间 RESERVED：不得用 EvidenceEventHashV1 公式冒充
4. 同一公式在不同 app 的重复实现（双 internal/protocol）由 CARD-19 单源化收敛（P3）
5. 历史行不重算、不改名（铁律 #12）
```

## 3. 代码入口

```text
- protocol.EvidenceEventHashV1(...)  ==  protocol.EventHash(...)  （别名，公式不变）
- evidencev29.(*EvidenceRecord).EvidenceRecordHashV1()  ==  .EventHash()  （别名，公式不变）
- legacyEventHash → LegacyEvidenceEventHash 命名空间（函数名不变，文档标注）
```
