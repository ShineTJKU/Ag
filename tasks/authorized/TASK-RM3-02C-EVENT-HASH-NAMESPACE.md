# TASK: RM3-02C event_hash 命名空间化（Owner Convergence §3）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 Convergence 指令 §3：不同公式不得共用 event_hash 名） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：cloud-api/workers/evidencev29 build+test 全 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-02 关联（算法不变，仅命名） |
| 能力切片 | evidence-chain |
| base_commit | 20a0fa2e（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 Owner Convergence §3 实施事件哈希命名空间化（**算法不改，名字分开**）：

1. **命名空间注册表**：`docs/protocols/EVENT_HASH_NAMESPACE.md` —— 登记
   EvidenceEventHashV1（canonical，AEGIS-EVIDENCE-V1 7 字段）/ LegacyEvidenceEventHash /
   EvidenceRecordHashV1（§43.1 AEGIS:EVIDENCE:v2）/ DigitalKeyEventHashV1 / V2XEventHashV1 /
   **TrustEventHashV1 / SettlementEventHashV1 = RESERVED**（禁止复用 EvidenceEventHashV1 公式）。
2. **代码命名入口**（别名，公式不变）：
   - cloud-api + worker `protocol.EvidenceEventHashV1(...) == EventHash(...)`
   - `evidencev29.(*EvidenceRecord).EvidenceRecordHashV1() == EventHash()`
3. `evidence_events.event_hash` 列 = EvidenceEventHashV1（唯一公式；历史行不重算不改名，铁律 #12）。

## 允许修改

```text
- docs/protocols/EVENT_HASH_NAMESPACE.md（新增）
- apps/cloud-api-go/internal/protocol/evidence_hash.go
- apps/cloud-api-go/internal/protocol/protocol_test.go
- apps/cloud-workers-go/internal/protocol/evidence_hash.go
- packages/evidencev29/evidence_record.go
- evidence/current/TASK-RM3-02C/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（仅新增别名，不改既有签名）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/protocol/ -run 'TestEvidenceEventHashV1Namespace|TestEventHashDeterminism' -count=1
cd apps/cloud-workers-go && go build ./... && go test ./internal/protocol/ -run 'TestEventHashDeterminism' -count=1
cd packages/evidencev29 && go build ./... && go test ./... -count=1
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：别名与既有函数结果一致（算法未改）；注册表覆盖全部事件哈希公式；
Trust/Settlement 为 RESERVED；无既有签名变更。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
