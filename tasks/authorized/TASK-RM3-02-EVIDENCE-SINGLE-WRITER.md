# TASK: RM3-02 Evidence 单一写口（CARD-02 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-02 = A+，BINDING 矩阵 §2） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；evidencesvc 13 测试 + handler 2 测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-011（T2，SUBMITTED；本任务执行已冻结 CARD-02，不需新 CR） |
| 能力切片 | evidence-chain / evidence-policy |
| base_commit | 6a991bfa（波次基线）；RM3-01 已先行合入 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 6a991bfa（实现基线含 RM3-01 f1be0d03/29467f3b/d1e88038）

## 任务目标（可验收）

按 BINDING 矩阵 §2 CARD-02 冻结定义实现 Evidence 单一语义写口：

1. **PostEvent = 唯一语义写口**（`apps/cloud-api-go/internal/application/evidencesvc/service.go`）：
   - **Transactional Global Chain Head**：head 行 `SELECT ... FOR UPDATE` 锁 + 序列分配 + prev_hash 绑定 +
     哈希计算 + 插入 + 提交在**同一事务**（跨进程串行，不再只靠进程内 mutex）。
   - **STRICT**：调用方携带 seq / current_hash / previous_hash / anchor_status / evidence_id → `CallerSuppliedFieldError`（400），
     不再静默覆盖。
   - **Idempotency**：`ProducerID + IdempotencyKey` 存在时派生确定性 evidence_id（uuid5(producer, sha256(producer|key))），
     已处理请求幂等返回。
   - **Historical noncanonical evidence → PRESERVE**（不重写历史行）。
2. **up45 已删列修复（DIRECT_BUGFIX）**：`evidencesvc/service.go` VerifyBatchIntegrity/loadBatchRow 不再 SELECT
   `batch_root`/`is_legacy_merkle`（up45 已删）；只以 merkle_root 为唯一完整性根；legacy on-chain 比较不可用 → 如实 UNKNOWN。
3. **HTTP 边界 STRICT**：`PostEvidenceEvent` 将 `CallerSuppliedFieldError` 映射为 400 VALIDATION_ERROR。
4. ingest worker（cloud-workers-go/internal/evidence/raw.go）直写路径 = 已知第二写者 → 本任务**不**合入，
   记录为 RM3-02b 后续任务（需先按 CARD-19 packages/protocol 单源收敛后统一写口）。

## 允许修改

```text
- apps/cloud-api-go/internal/domain/evidence/models.go（ProducerID/IdempotencyKey 字段）
- apps/cloud-api-go/internal/application/evidencesvc/service.go
- apps/cloud-api-go/internal/application/evidencesvc/card02_test.go（新增）
- apps/cloud-api-go/internal/http/handlers/evidence.go
- apps/cloud-api-go/internal/http/handlers/evidence_card02_test.go（新增）
- evidence/current/TASK-RM3-02/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体与治理资产）
- 公共接口/API 契约（本任务不改路由；EvidenceEvent 新增字段为可选、向后兼容）
- evidence/archive/**、tasks/completed/**
- 依赖版本/构建配置；其他测试参数
- ingest worker（raw.go）——留 RM3-02b
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/application/evidencesvc/ ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/application/evidencesvc/ -count=1 -v
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestPostEvidenceEventRejects' -count=1 -v
```
退出码 0 为 PASS。

## 必须产生的证据

- 验收命令输出 + 退出码；changed-paths；manifest.sha256；残留检查。

## 提交条件

全部验收 PASS → VALIDATED + COMMITTED；任一失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对 STRICT reject 在 DB 访问前生效（无 mock 跳过）；幂等派生确定性；
up45 列修复无残留引用（grep batch_root/is_legacy_merkle 仅注释允许）。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
