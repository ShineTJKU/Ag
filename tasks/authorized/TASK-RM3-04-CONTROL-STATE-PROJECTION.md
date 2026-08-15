# TASK: RM3-04 control_states 投影（CARD-05/18 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-05 = A+B（control_states → DERIVED CACHE）、CARD-18 = A*） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；console 投影 3 用例 PASS；残留扫描干净） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-008（KERI-Besu 控制面，AUTHORIZED）；ADR-012（PROPOSED，方向一致） |
| 能力切片 | identity-authz / control |
| base_commit | 6a991bfa（波次基线；RM3-01/02/03 已合入） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING 矩阵 §2 CARD-05/18 修正 console 身份投影：

1. `console.go` 身份块：`control_states` 行存在时**不再标 AUTHORITATIVE/CURRENT**；
   改为 `authority=DERIVED` + `source="control_states (derived cache; not root authority)"`。
2. 携带 provenance/freshness：`verification_source` + `verified_at`；
   `verified_at` 24h 内 → `freshness=CURRENT`，更早 → `STALE`，无 → `UNKNOWN`。
3. `effective_authority` **独立字段**：本投影不得从 control_states 推导 → 恒 `UNKNOWN`（CARD-05：
   EffectiveAuthority 归 Platform Control & Semantic Layer / canonical authorization gate）。
4. 无行 → 保持 `authority=UNKNOWN` / `availability=UNAVAILABLE`（诚实空语义）。
5. 投影逻辑抽为纯函数 `buildControlStateProjection`（可单测）。

## 允许修改

```text
- apps/cloud-api-go/internal/http/handlers/console.go
- apps/cloud-api-go/internal/http/handlers/console_identity_test.go（新增）
- evidence/current/TASK-RM3-04/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**；公共接口契约（identity 块为 additive 字段变更，CPDL 消费方按
  诚实语义处理，铁律 #8）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试
- KERI 上游 / kel_*（UPSTREAM_OWNED，CARD-18：KERI schema 归 KERI 线）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestBuildControlStateProjection' -count=1 -v
残留扫描（仓库根）：console.go 不含 'KERI derived, E1-accepted'；identity 块含 '"authority": "DERIVED"'。
注：其余 /console 块（vehicles/bindings/operations/grants/activity）的 AUTHORITATIVE 标签为**主表直接
读取**（CPDL 真实 SQL，ARCHIVED 主报告确认为 HONEST），其语义真值问题归 CARD-03/RM3-05，不在本卡范围。
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：投影不再声称 AUTHORITATIVE；freshness 三态正确；effective_authority 恒 UNKNOWN（不派生）；
无 KERI 上游改动。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
