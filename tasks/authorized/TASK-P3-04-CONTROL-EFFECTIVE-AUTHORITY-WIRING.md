# TASK: P3-04 control_states / EffectiveAuthority 消费接线核验

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：P3-04） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；P3-04 守卫测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-05/18（control_states DERIVED + sink 唯一语义写者 + EffectiveAuthority 独立） |
| 能力切片 | control / authority |
| base_commit | 831066c0（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

核验并固化「KERI authority → control_states DERIVED → EffectiveAuthority consumer」消费链：

1. **核验（已存在，生产接线）**：
   - verifier 引擎 `NewVerifierAPIWithSink`（keri/api.go）+ `keri-verifier-go/main.go:50 sinkFor` 接线 ✓
   - `VerifiedControlStateSink`（controlstate/sql_store.go RecordVerified）为 control_states 唯一后端语义写者 ✓
     （KERI 引擎 internal/keri/rebuild.go 为上游域重建，非后端写者）
   - `handlers.go:97` 生产接线 `authorityruntime.NewAuthorizationHost(NewProductionRuntime(db))` ✓
   - 授权门（OTA permit/approval/supplier/ECU、DK/V2X ingress）消费 authorityruntime ✓
   - 快照持久化：`store.go` → `authority_snapshots`（up83 活表）✓
2. **死表登记**：`effective_authority_snapshots`（up68）无任何生产写者 → LEGACY_DEAD（不 DROP，数据保全；
   快照真值 = authority_snapshots/up83）。
3. **守卫测试**：handlers 必须接线生产 runtime；store 写 authority_snapshots 而非 up68 死表；
   handlers 不得直写 control_states。

## 允许修改

```text
- apps/cloud-api-go/internal/http/handlers/p304_guard_test.go（新增）
- docs/governance/AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md（§3.2 IMPLEMENTATION_STATE 回写）
- docs/migration/MIGRATION_REGISTRY.md（up68 死表备注）
- evidence/current/TASK-P3-04/
```

## 禁止修改

```text
- KERI 引擎 / kel_*（UPSTREAM_OWNED）；controlstate sink 逻辑（已冻结）
- authorityruntime 内部（已生产接线）；evidence/archive/**；tasks/completed/**
- 公共接口契约；依赖/构建配置；其他测试
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ ./internal/authorityruntime/
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestEffectiveAuthorityProductionWired|TestControlStateWritersAreCanonical' -count=1 -v
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：生产 runtime 接线存在；store 目标表 = authority_snapshots；无 handler 直写 control_states；
up68 死表仅登记不删除。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
