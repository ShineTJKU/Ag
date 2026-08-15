# TASK: RM3-03 假真值清除（CARD-06/12 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-06 = A（healthmatrix 限 B 例外）、CARD-12 = A*） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；handler 2 测试 PASS；残留扫描干净） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-012（T3，SUBMITTED；本任务执行已冻结 CARD-06/12） |
| 能力切片 | chain / digital-key / truth |
| base_commit | 6a991bfa（波次基线；RM3-01/02 已合入） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING 矩阵 §2 CARD-06/12 清除 API 响应中的硬编码/编造真值：

1. `chain.go GetChainContracts`：移除硬编码 `version "1.0.0"` / `deployed_at "2026-06-23T00:00:00Z"` / `chain_id`；
   version/deployed_at → UNKNOWN/null；新增 `code_verified` = 实时 `eth_getCode` 探测（false/true/UNKNOWN）。
2. `chain.go GetChainPeers`：移除编造 `peer-N` id；无 RPC/错误 → `connected=false` + `peers_available=false`；
   有 count 但无真实 id → `peers=[]` + `peer_ids=null`（不合成）。
3. `evidence_extra.go GetEvidenceStatus`：`chain_connected` 改为真实 RPC 观测（GetBlockByNumber），
   新增 `chain_connected_status`（OBSERVED/UNAVAILABLE/NOT_CONFIGURED）；禁止硬编码 true。
4. `healthmatrixsvc`：`ChainConnected` 标注 `DERIVED` + `source_ref=anchored_events_count`（CARD-06 允许
   healthmatrix 有限 DERIVED 例外）；不冒充链上权威。
5. `vehicle.go`：`chain_confirmed` true → `"UNKNOWN"` + reason（无链上 proof 不得 true/false，CARD-12）；
   `valid_until` NULL → 保持 NULL（移除 now()+30d 伪造）。

## 允许修改

```text
- apps/cloud-api-go/internal/http/handlers/chain.go
- apps/cloud-api-go/internal/http/handlers/evidence_extra.go
- apps/cloud-api-go/internal/http/handlers/vehicle.go
- apps/cloud-api-go/internal/http/handlers/chain_truth_test.go（新增）
- apps/cloud-api-go/internal/application/healthmatrixsvc/service.go
- evidence/current/TASK-RM3-03/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**；公共接口契约（本任务仅真值语义，不改路由；字段值类型变更按
  CARD-12 强制；网关侧无 chain_confirmed 消费方，已核验）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ ./internal/application/healthmatrixsvc/
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestGetChainContractsHonest|TestGetChainPeersNoFabricated' -count=1 -v
残留扫描（仓库根）：Select-String chain.go/evidence_extra.go/vehicle.go/healthmatrixsvc 不含
  'chain_confirmed.: true|chain_connected.: true|peer-|AddDate(0,0,30)|2026-06-23'
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描结果；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对无硬编码残留（grep 通过）；chain_confirmed 三态（UNKNOWN 而非 false/true）；
GetChainPeers 无 peer-N 合成；healthmatrix 标注 DERIVED。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
