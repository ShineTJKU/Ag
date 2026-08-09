# TASK: RM2-01 KERI Verifier 服务（keripy）+ ControlStatePort（CORE DESIGN WORK）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2-ADR-001（OPTION A）+ RM2_P2_SCOPE_DECISIONS（A/B/C/E） |
| 能力切片 | control-plane/keri |
| base_commit | <G3 全部 done 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-G3 done 后当前 HEAD>

## 任务目标（RM2-D2 §6-8、§14；ADR-001 DECISION-02；P2 决策 A/B/C/E）

**结论上限: `KERI CONTROL STATE = PRODUCTION VERIFIED`（真实 Inception/Rotation/Fork/Recovery，非 verify demo）**

### 决策冻结
- **A**：keripy 独立容器/venv + 版本锁定（requirements.lock），不依赖宿主 Python 3.14
- **B**：先真实 keripy 本地生成 KEL；随后接 Gateway/controller 生产事件源
- **C**：真实 Inception / Rotation / Fork / Recovery；Witness 本地可验证 profile（不建公网 witness 网络，但测试 profile 必须能验证 witness/receipt 语义）
- **E**：RM2-01 → RM2-02 严格顺序

### 必须实现（RM2-D2 §6.1 接口 + 生产链）
```text
services/keri-verifier（Python + keripy）
  POST /v1/events/verify（aid/event/signatures/receipts → valid/seq/event_digest/current_key_digest/next_commitment/status）
  GET  /v1/aids/{aid}/state
  POST /v1/aids/{aid}/recover（Recovery Policy 满足后允许）

Go 侧 ControlStatePort
  Resolve(ctx, subjectID) → ControlState
  VerifyEvent(ctx, event) → VerifiedControlEvent
```
生产链最终形态：
```text
Gateway/controller → KERI event → keripy verifier → VerifiedControlState → Go ControlStatePort → AuthorizeTyped
```

### 最低完成范围（固定，禁止缩水）
```text
INCEPTION → ACTIVE
ROTATION → seq N → N+1 → old key DENY → new key ALLOW
FORK → same sequence / conflicting event → FORKED → business FREEZE
RECOVERY → verified recovery → new ACTIVE state
```

### control_states / control_events 落库（RM2-D2 §9-10）
- control_states（subject_id PK/aid/seq/latest_event_digest/current_key_digest/next_key_commitment/status/...）
- control_events（UNIQUE(aid, sequence_number, event_digest)；同 aid+seq 不同 digest → CONTROL_FORK → status=FORKED）
- 迁移号：按 RM2 预留 80..82∪84..89 中 claim（决策 D 的 Checkpoint 用另一号；本卡用 M1 域号）

## 允许修改

```text
services/keri-verifier/**（新增：src/tests/requirements.lock/Dockerfile）
apps/cloud-workers-go/internal/controlstate/**（新增：adapter + ControlStatePort）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 control_states/control_events migration）
infra/docker/docker-compose.aegisdrive-final.yml（keri-verifier 服务）
tools/e2e_keri_control_test.py（新增验收脚本）
evidence/rm2/rm2-01/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）
依赖版本（keripy 版本锁定除外）、构建配置（keri-verifier 服务除外）
```

## 验收命令

```text
cd services/keri-verifier && python -m venv .venv && .venv/bin/pip install -r requirements.lock
# 或 docker compose build keri-verifier
cd services/keri-verifier && .venv/bin/pytest -q        # Inception/Rotation/Fork/Recovery 单测全 PASS
cd C:\Users\29170\Desktop\AegisDrive\apps\cloud-workers-go
go build ./... && go test ./internal/controlstate/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_keri_control_test.py   # 全 PASS：
#   INCEPTION→ACTIVE / ROTATION seq N→N+1 old-key DENY new-key ALLOW /
#   FORK same-seq-conflict→FORKED→FREEZE / RECOVERY→ACTIVE /
#   witness/receipt profile 验证
# 回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-01/<ts>/：git/build/tests/keri-vectors.txt（keripy 参考向量）/
  db.txt（control_states/events）/ e2e.txt / production-callers.md（ControlStatePort 生产调用链）/
  final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 四类 KERI 事件实证 + witness/receipt profile → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：keripy 版本锁定；FORK 检测真实；ControlStatePort 有生产调用链（非 test-only）；
无"verify demo"缩水；迁移号在 reserved 内。

## 停止条件

max_remediation_rounds = 2。
