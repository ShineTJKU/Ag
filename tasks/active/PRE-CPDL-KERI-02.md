# TASK: PRE-CPDL-KERI-02 重建 KERI 权威控制状态链

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 TASK-02） |
| implementation_status | NOT_STARTED |
| validation_status | NOT_STARTED |
| integration_status | NOT_STARTED |
| acceptance_status | NOT_REVIEWED |

## 背景（Phase 1 链 B 审计 + TASK-01 remaining gap）

- 链 B KERI = **BROKEN_LOOP**：V2ControlEventIngress 无条件 verified=1 直写（不调 keri-verifier）
- control_states 生产无写者（Adapter 仅测试接线）；projection-worker 30s 用 PENDING 覆盖
- TASK-01 只做了权限门止血（JWT + identity:control），**未根除"权限即验证"**

## 权威设计不变量（冻结）

```text
kel_* / Go KERI engine = KERI 权威
control_events/control_states = 仅在有效 KERI commit 后派生的兼容/控制读状态
governance_subject_projection = 仅派生投影
```

**HTTP request ≠ verified KERI event**；verified state 只能来自 KERI verifier + KEL commit。
必须删除 `handler accepted → verified=1` 错误语义。

## Worktree

- 路径: `C:\Users\29170\Desktop\AegisDrive-wt-keri-truth`
- 分支: `pre-cpdl-keri-truth`
- BASE: `bc9bae87`（canonical，勿用 e84d3254）

## 允许修改

- `apps/cloud-api-go/internal/http/handlers/api_v2_projection.go`（仅 control ingress 接线）
- `apps/cloud-api-go/internal/http/router.go`（**仅 control event ingress 直接相关部分**）
- `apps/cloud-workers-go/internal/keri/**`
- `apps/cloud-workers-go/internal/controlstate/**`
- `apps/cloud-workers-go/cmd/keri-verifier-go/**`
- `apps/cloud-workers-go/internal/projection/governance.go`
- `apps/cloud-workers-go/cmd/projection-worker/**`
- 相关 KERI migrations / tests

## 禁止

- 禁止全站 permission 整改（TASK-03 范围）
- 禁止修改 DK/OTA/V2X RBAC
- 禁止重构 Operator Audit（TASK-04 范围）
- 禁止改 KERI 密码学/SAID/signature 语义
- 禁止自造第二套 KERI truth store
- 禁止 mock/fallback 制造 PASS

## 实施步骤

1. 删除 V2ControlEventIngress 直接 trusted-state mutation（verified=1 直写 + eager projection）
2. 选择一条生产接线路径：
   - 若 controlstate.Adapter 可生产接线且不会重复验证/apply → 接线
   - 若自调用/重复 KEL apply → 抽 `VerifiedControlStateSink` 窄接口，KERI engine 真 commit 后投影已验证结果
3. **KERI validation 只发生一次；KEL authority 只有一个；control state 只在有效 KEL commit 后派生**
4. subject_id：不盲信 body 提供；查现有 aid↔subject 映射，无可信映射则保存 AID 状态但不强绑 Vehicle 或 fail-closed
5. Projection worker 从 control_states 确定性重建 governance_subject_projection；删除 Cloud API eager write；rebuild 幂等
6. 无效事件（INVALID SIGNATURE/STALE/FORK/INVALID PRIOR/INVALID RECOVERY）产生真实 verdict，绝不 HTTP 200 + verified=1
7. 历史 verified=1 数据迁移：不自动当作已验证；能关联 KEL 的重建，无法证明来源的标记/隔离，fail-closed

## 验收矩阵

```text
valid inception / valid rotation / duplicate / stale / invalid signature /
bad prior / fork / valid recovery / invalid recovery / restart / projection rebuild
```

- invalid event → kel 无 accepted mutation + control_states 无 trusted mutation + projection 无 trusted mutation
- valid event → kel committed + control state derived + projection consistent
- restart/rebuild → same final state
- 无 HTTP handler 因请求被接受就设置 verified=1

## 共享测试规则（Wave-1）

**real-DB integration tests 串行执行**：共用 aegisdrive_rm2_test，禁止与其他 worktree 并行跑 resetSchema 套件。

## 验收命令

```text
go build ./...
go vet ./internal/...
go test -p 1 -tags=integration -count=1 -run "TestKERI|TestControlState|TestV2Control" ./internal/... ./cmd/...
（串行，单独 DB schema 复位后执行）
```

## 输出

- authority diagram
- old path removed / new production path
- changed paths
- migration handling
- tests + 输出
- remaining gaps
- verdict
- 证据归档 evidence/current/PRE-CPDL-KERI-02/<ts>/

## 治理约束（主计划 §统一治理约束）

- 保护 CLOSED_LOOP 链（Evidence/Settlement/OTA/V2X Reputation）
- 每个 mutation 幂等；每个新状态有 producer/consumer/transition/read-back
- API 返回 ID 重启后可读回
- 不碰 CPDL、不碰 TASK-05+
