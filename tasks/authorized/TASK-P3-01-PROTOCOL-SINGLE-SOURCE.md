# TASK: P3-01 packages/protocol 单 Go 实现源（CARD-19 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：CARD-19 A + P3-01 首项） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：packages/protocol 独立 build+test PASS；两 app build exit=0；全部协议消费测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-19（PIA-01 单源）+ CARD-02 关联 |
| 能力切片 | protocol / evidence-chain |
| base_commit | c675d7bf（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

1. **创建 `packages/protocol`**（module `aegisdrive/protocol`，go 1.24）：合并双份 internal/protocol 为单一实现源——
   base = cloud-api（errors.go 含 P2-1 错误码超集；evidence_hash.go 含 EventHashV1 命名空间注释；merkle.go），
   states.go = worker 超集（含 OTAPhaseLegacy 别名 + MapOTAPhaseLegacyAlias），另含 worker verify.go +
   全部测试（merkle_golden/merkle/protocol/verify_lows）。无外部依赖。
2. **双 app 接线**：go.mod `require aegisdrive/protocol v0.0.0` + `replace => ../../packages/protocol`。
3. **24 处 import 重写**：`cloud-api-go/internal/protocol`、`cloud-workers-go/internal/protocol` → `aegisdrive/protocol`。
4. **删除双份 internal/protocol**（shadow authority 清零）。
5. 验收：packages/protocol + 两 app build/test 全绿。

## 允许修改

```text
- packages/protocol/**（新增：go.mod + 13 文件）
- apps/cloud-api-go/go.mod、apps/cloud-workers-go/go.mod
- 两 app 内 24 个 import 站点（aegisdrive/…/internal/protocol → aegisdrive/protocol）
- 删除 apps/cloud-api-go/internal/protocol、apps/cloud-workers-go/internal/protocol
- evidence/current/TASK-P3-01/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（包路径迁移为 CARD-19 冻结项，
  函数签名不变）
- evidence/archive/**、tasks/completed/**；KERI / kel_*；其他测试参数
```

## 验收命令

```text
cd packages/protocol && go build ./... && go test ./... -count=1
cd apps/cloud-api-go && go build ./... && go test ./internal/application/evidencesvc/ -count=1 && go test ./internal/http/handlers/ -run 'TestAnchorEvidence|TestPostEvidenceEventRejects|TestGetChainContractsHonest|TestBuildControlStateProjection|TestFleetAvailability' -count=1
cd apps/cloud-workers-go && go build ./... && go test ./internal/evidence/ ./internal/anchor/ ./internal/chain/ -count=1
残留扫描：两 app 不含 'cloud-api-go/internal/protocol' 与 'cloud-workers-go/internal/protocol'
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：packages/protocol 为唯一实现源（双 internal/protocol 已删）；函数签名与公式不变
（跨 app 测试仍绿）；replace 指向 ../../packages/protocol；无 shadow authority 残留。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
