# RM2-01B G10-A — Python KERI Retirement Readiness Gate

**日期**：2026-08-13
**BASE**：a8bd72de（G9 delta）
**状态**：G10-A INVENTORY COMPLETE（deletion NOT AUTHORIZED；G10-B rehearsal 待授权）

## R1 — 生产/测试代码引用 Python KERI endpoint

```text
生产代码（HTTP client → AEGIS_KERI_VERIFIER_URL，不硬编码 Python）：
  apps/cloud-workers-go/internal/controlstate/verifier_client.go（baseURL env）
  apps/cloud-workers-go/internal/controlstate/adapter.go（生产 control gate）
  apps/cloud-workers-go/internal/controlstate/ports.go
  apps/aegistrust-gateway-go/internal/config/config.go（AEGIS_KERI_VERIFIER_URL env）
  apps/aegistrust-gateway-go/internal/service/service.go

测试代码（直接引 Python 8600）：
  internal/controlstate/adapter_integration_test.go（KERI_VERIFIER_URL=http://127.0.0.1:8600）
  internal/keri/g8_differential_integration_test.go（G8 harness Python side）
  internal/keri/g9c_shadow_integration_test.go（MODE-0 Python-primary）
  tools/e2e_keri_control_test.py

文档/证据（不阻塞）：ADR-011、RM2-00B、CR-004、历史 evidence
```

**结论**：生产调用方全部通过 `AEGIS_KERI_VERIFIER_URL` env 间接连接——
**G9 已证明切换到 Go 只需改 env**（C6）。测试代码引用 Python 属 TEST ONLY。

## R2 — compose / Docker / CI / scripts / env

```text
infra/docker/docker-compose.aegisdrive-final.yml:
  keri-verifier 服务定义（image aegisdrive-keri-verifier:latest）
  ports: "127.0.0.1:8600:8600"
  gateway AEGIS_KERI_VERIFIER_URL 默认 http://keri-verifier:8080
    ⚠ 容器内部 8080 vs 宿主 8600 不一致（compose 内网走 8080；测试走 8600）
    切 Go 时需将 gateway env 指向 Go 服务（同网络别名或端口）

services/keri-verifier/Dockerfile：独立镜像（python:3.12-slim + keripy）
tools/e2e_keri_control_test.py：E2E 引用（TEST ONLY）
无 CI 引用（仓库无 GitHub Actions 配置）
```

**结论**：Python verifier 生命周期 = compose 服务 + 独立 Dockerfile。共享
依赖风险：Dockerfile 仅用于该服务，不影响其他 Python 服务。

## R3 — Python-only 行为检查

```text
witness        Go G4 VerifyWitnessReceipt + G8-R1 HTTP wiring 已覆盖 ✓
ixn            Go G9 prior-key verification 已覆盖（keripy 语义）✓
recovery       Go G5 ApplyRecoveryRotation + /recover 已覆盖 ✓
error mapping  Go apiReasonOf（AUTH_SIGNATURE_INVALID 兜底等）与 Python 对齐 ✓
state query    Go /state 返回 aid/status/sequence/event_digest/
               current_key_digest/next_commitment/keys/
               witness_state_digest/recovery/verification_source ✓
               （与 Python resolve 字段一致，已核对 kel_engine.py:280-287）

PYTHON-ONLY SEMANTIC CAPABILITY = 0
```

**排除**：legacy Python multi-key concat / ixn INVALID_KEYS 是旧实现缺陷
（S13-S17/S23 EXPECTED_DIVERGENCE），按权威 oracle 判断不阻塞 retirement。

## R4 — Go authority 覆盖实际调用方

```text
controlstate verifier_client → HTTP surface（verify/state/recover）→ Go 同 surface ✓
gateway service.go → 通过 controlstate Adapter → Go ✓
G9 HG-4 mutation canary（icp/rot/ixn/recovery）在 Go primary 全 PASS ✓

CALLER                       CURRENT TARGET     REQUIRED
controlstate verifier       Go (env switch)     YES
gateway                     Go                  YES
integration tests           Go                  YES
G8 differential harness     Python + Go         TEST ONLY
legacy rollback tooling     Python              TEMPORARY（G9 MODE-3 定义）
```

## R5 — Python rollback target state 同步

```text
Python 权威源 = 内存 KELStore（重启即空，无持久化）
G9 C2 确认：当前无真实活跃 state（Python aids=[]）
Go authority 持久化在 MySQL DurableKELStore

rollback capability 现状：
  若切 Go primary 后需 rollback 回 Python：
  - Python 无法从 Go DB 恢复（内存、无持久化、无 replay 入口）
  - 当前可行路径 = 事件 replay 到 Python（需 replay 工具，尚未实现）
  → ROLLBACK CAPABILITY = LIMITED（仅支持"Python 仍 primary 期间"的回退，
    不支持"Go primary 已积累 state 后"回退到 Python 等价 state）
```

**这是 G10 阻塞项候选**：若要求真实 rollback 能力，需先实现 Python replay
工具；若接受"cutover 后不再回退 Python"（单向前进），则记录为
ARCHITECTURAL DECISION。

## R6 — keripy / Falcon 共享依赖检查

```text
services/keri-verifier/requirements.lock：keri/falcon 等（独立容器）
其他 Python 服务（signal-hub/testbench/vehicle-digital-twin）各自
requirements.txt，无 keripy 依赖（git grep keriverifier/kel_engine 仅
services/keri-verifier 与证据）
→ 无共享依赖误删风险
```

## R7 — 完全关闭 Python KERI 服务的运行可行性

```text
依赖 Python verifier 的运行时组件：
  controlstate verifier_client（env 指向 Go 后不再触 Python）
  G8 differential harness（TEST ONLY，可保留 legacy test image）

若 Go authority 全量接管（AEGIS_KERI_VERIFIER_URL → Go）：
  production callers = 0 触 Python
  但 compose 中 keri-verifier 服务仍定义、容器仍运行
  → "Python 没流量" ≠ "可以删"（G10 纪律）
```

## 结论

```text
R1-R7 全部回答完成
PYTHON-ONLY SEMANTIC CAPABILITY = 0
生产调用方可通过 env 切换全部走 Go
阻塞项候选：
  B1. R5 rollback capability LIMITED（Python 无持久化/replay）
      —— 需决策：接受单向前进 or 实现 Python replay 工具
  B2. R2 compose 8080/8600 端口不一致 —— G10-C 删除前需清理

G10-A STATUS = INVENTORY COMPLETE（deletion HOLD）
G10-B Decommission Rehearsal 待授权
```
