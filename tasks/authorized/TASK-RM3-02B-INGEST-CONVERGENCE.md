# TASK: RM3-02b ingest 写者收敛（CARD-02 STRICT + Convergence P1）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：CARD-02 A+ + Runtime-first Convergence P1「ingest 写者迁移」） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；evidence 包全量测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-011（T2）+ CARD-19 关联（代码单口合并留 P3） |
| 能力切片 | evidence-chain |
| base_commit | 0048246c（convergence 线，含 Wave-A） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

收敛 ingest worker（cloud-workers-go/internal/evidence/raw.go）直写路径到 CARD-02 STRICT 语义：

1. `NormalizeRawEvidence`：**不再信任 wire 的 event_hash/payload_hash/prev_event_hash/sequence_number**
   （STRICT：wire 值只作幂等键 + 原样保全在 Data，不作 canonical 事实）：
   - payload_hash 恒用 canonical AEGIS-EVIDENCE-V1 公式从 payload 重算
   - PreviousHash/CurrentHash/Seq 置空（由插入路径的 canonical 链头分配）
   - evidence_id 保持确定性幂等键（producer=vehicle + wire seq）
2. `InsertNormalizedEventWithDedup`：**Transactional Global Chain Head**（与 cloud-api PostEvent 同语义）：
   - STRICT reject：调用方携带 seq/current_hash/previous_hash → 报错
   - 头行 `SELECT ... FOR UPDATE` → 分配 seq → 绑定 prev_hash → canonical event_hash（同一公式）
   - ON DUPLICATE KEY 幂等（evidence_id 唯一索引）
3. 纯函数 `canonicalChainFields`（可单测，公式与 cloud-api 一致）。
4. 语义单口已达成；**代码单口**（ingest 直插合并到 PostEvent 调用）依赖 CARD-19 packages/protocol 单源 → 留 P3。

## 允许修改

```text
- apps/cloud-workers-go/internal/evidence/raw.go
- apps/cloud-workers-go/internal/evidence/raw_test.go
- apps/cloud-workers-go/internal/evidence/protocol_hash_test.go
- evidence/current/TASK-RM3-02B/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试
- KERI / kel_*（UPSTREAM_OWNED）；cloud-api PostEvent（已由 RM3-02 冻结）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go vet ./internal/evidence/
cd apps/cloud-workers-go && go test ./internal/evidence/ -count=1
残留扫描：raw.go 不含 'raw.PayloadHash'（wire 信任路径）、'raw.EventHash'（canonical 赋值）、'Seq: raw.SequenceNumber'
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：wire 哈希不再被信任（grep 通过）；插入路径含 FOR UPDATE 链头 + STRICT reject；
canonical 公式与 cloud-api PostEvent 一致；幂等保留。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
