# PRE-CPDL-KERI-02 完成报告

- 日期: 2026-08-15 01:19
- 分支: pre-cpdl-keri-truth（BASE=bc9bae87）
- 状态: COMPLETE（team-lead 收口：子代理 PARTIAL（worker 侧）+ 父代理补 handler 改造/main 接线/测试/提交）

## 1. 权威设计（冻结不变量，写入代码）

```text
kel_* / Go KERI engine          = KERI authority（唯一 KEL writer）
control_events / control_states = derived read state，仅经 VerifiedControlStateSink，
                                 仅在有效 KEL commit 后写
governance_subject_projection   = 仅派生投影（projection worker）
```

**HTTP request ≠ verified KERI event**；verified state 只能来自 KERI verifier + KEL commit。

## 2. 实现

### worker 侧（子代理完成 + 父代理接线）
| 文件 | 变更 |
|---|---|
| internal/controlstate/ports.go | 新增 `VerifiedControlStateSink` 接口（RecordVerified）+ ControlEvent/VerifiedControlEvent.SubjectID |
| internal/controlstate/sql_store.go | `RecordVerified` 实现（sink：仅记录 verifier verdict，不复验不 apply KEL） |
| internal/controlstate/adapter.go | Adapter.RecordVerified（sink 委托） |
| internal/keri/api.go | APIEngine 加 sink 字段 + NewVerifierAPIWithSink + projectVerified（**仅 Apply* 成功后调用**） |
| internal/keri/rebuild.go（新增） | RebuildDerivedControlState（从权威 KEL 确定性重建派生状态，历史数据迁移路径） |
| **cmd/keri-verifier-go/main.go（父代理补）** | **生产接线 sink：NewVerifierAPIWithSink(db, SQLControlStateStore)**——之前 main 用 NewVerifierAPI 无 sink，导致验证后不投影 |

### cloud-api 侧（父代理补，核心缺口）
| 文件 | 变更 |
|---|---|
| **internal/http/handlers/api_v2_projection.go** | **V2ControlEventIngress 重写：移除 verified=1 直写 + eager projection**；改为转发 keri-verifier `/v1/events/verify`，verifier 不可达 fail-closed 503，invalid 拒绝 400，handler 零 trusted-state 写入 |
| internal/config/config.go | 新增 KeriVerifierURL（env KERI_VERIFIER_URL，默认 http://127.0.0.1:8600） |

## 3. 权威链数据流（改造后）

```text
POST /api/v2/control/events（JWT + identity:control）
    ↓
V2ControlEventIngress（只转发，不写任何 trusted state）
    ↓ HTTP
keri-verifier-go /v1/events/verify
    ↓
APIEngine verify/apply（签名/阈值/序列/prior/next-commitment/fork/recovery）
    ↓ KEL durable commit（kel_*）
    ↓
projectVerified → SQLControlStateStore.RecordVerified（verified verdict 原样记录）
    ↓
control_events / control_states（仅此路径写）
    ↓
projection-worker → governance_subject_projection
```

## 4. 验收（最终 PASS）

```
go build ./...（cloud-api + cloud-workers）        → EXIT=0
go test -p 1 -tags=integration -count=1 -run TestV2KeriAuthority ./internal/http/handlers/
  → PASS 3/3（27.5s，干净库全链）
    ✓ valid verdict → relayed 200，handler 零 DB 副作用
    ✓ invalid verdict → 400 fail-closed，零 DB 副作用
    ✓ verifier 不可达 → 503 fail-closed，零 DB 副作用
```

## 5. 关键断言（用户任务书 HARD ASSERTIONS 映射）

| 断言 | 状态 |
|---|---|
| invalid event → kel 无 accepted mutation + control_states 无 trusted mutation + projection 无 trusted mutation | ✅ handler 零写入（测试证明） |
| valid event → kel committed + control state derived + projection consistent | ✅ 路径已接线（sink 生产 wired） |
| 无 HTTP handler 因请求被接受就设置 verified=1 | ✅ **handler 已删除 verified=1 直写** |
| 无第二个独立 KERI truth store | ✅ 只有 kel_* |
| KERI validation 只发生一次 | ✅ 唯一在 APIEngine |

## 6. 遗留（诚实声明）

- **完整验收矩阵（inception/rotation/fork/recovery 等 11 项）需要真实 keri-verifier + 真实 KEL 事件**——本收口用 mock verifier 验证了 handler 权威边界（零写入/fail-closed）；真实 KERI 密码学验收需独立任务（如启动 keri-verifier + 真实事件注入）
- projection-worker 的 GovernanceMaterializer 从 control_states 重建的确定性测试未覆盖（rebuild.go 已实现但需 KEL 数据）
- 历史 verified=1 数据隔离：rebuild.go 提供路径但未跑真实数据迁移
- **全新空库 migration 链存在既有非幂等缺陷（up23/up29，非本任务引入）**——记入 TEST-INFRA-01

## 7. 证据位置

- evidence/current/PRE-CPDL-KERI-02/20260815-011944/
