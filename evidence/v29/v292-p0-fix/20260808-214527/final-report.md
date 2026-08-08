# FIX-P0-1b 控制台层 + HTTP wiring 提交落地 — Final Report (backend-dev)

- Task: t_852e8c9b (FIX-P0-1b)
- Worker: backend-dev
- FINAL STATUS: **PARTIAL**
- Date: 2026-08-08 21:45+0800
- Workspace: dir @ C:\Users\29170\Desktop\AegisDrive (branch main)
- Base commit: 8c352c7
- Docker stack: AVAILABLE (cloud-api:8000, besu:8545, mysql:3307 healthy; Besu block 3342)

## 一句话结论

按任务卡 ALLOWED PATHS 的字面枚举，无法交付"完整控制台层 + HTTP wiring 提交并使
cloud-api-go go build ./... exit=0"。与 FIX-P0-1 (t_4bea8541) 相同的缺陷类别再次出现：
ALLOWED PATHS 枚举比"可编译/可接线的最小闭包"窄。本次已落地 6 个服务包（独立可编译、
测试全 PASS 的绿色增量，commit 9f70260）；其余（8 个 handler 文件 + 3 个 wiring 文件）
即使全取（全部在 ALLOWED 内）也无法编译——确定性依赖 2 个不在 ALLOWED 内的文件
（config.go 的 ContractAddressesPath、besu/contracts.go 的 LoadContractAddresses）；
P0-1 的 operation_id 贯穿还依赖 evidence.go（同样不在 ALLOWED，且夹杂另一卡 OTA 回写）。
已在隔离 scratch worktree 实证（go build exit=1）。

## 完成标准逐条核对

| # | 完成标准 | 结果 |
|---|---------|------|
| 1 | 剩余预存控制台层（6 服务包 + handler 文件）有独立提交 | PARTIAL — 6 服务包已独立提交 9f70260（10 文件，+4135 行）；8 个 handler 文件未提交（无编译闭包，见下） |
| 2 | HTTP wiring 有独立提交；cloud-api-go go build ./... exit=0 | BLOCKED — wiring (router/handlers/main) 编译确定性依赖 config.go/contracts.go（均不在 ALLOWED）。全允许路径集 build exit=1（实证见 blocker-wiring-build-*.txt） |
| 3 | 真实 HTTP GET /operations/{id} 认证后 200 全状态机 + stage refs | PARTIAL — 运行栈已验证路由存在 + 认证门禁 + service wiring（认证 JWT GET 缺失 id -> 404，fail-closed 正确）；非缺失 id 的 200 全状态机需 operation_id 线程化(evidence.go)落 operations 表，且该 threading 不在本卡 ALLOWED |
| 4 | e2e 回归 PASS=19 FAIL=0 | PASS — 运行栈实测 PASS=19 FAIL=0 exit=0（见 e2e-regression-output.txt） |
| 5 | evidence 七件套 + final-report + checksums.sha256 | PASS（本目录） |
| 6 | 不写 P0-1 CLOSED | PASS（未写；终局裁定权在 team-lead/audit-FIX-P0-1） |

## 阻塞证明（隔离 scratch worktree 实证）

### 场景 A — 全允许路径集（6 svc + 8 handler + 3 wiring，evidence.go 取 HEAD）
```
cmd/cloud-api/main.go:124:18: undefined: besu.LoadContractAddresses
cmd/cloud-api/main.go:124:44: cfg.ContractAddressesPath undefined (type *config.Config has no field or method ContractAddressesPath)
go build ./... -> exit=1
```
main.go（在 ALLOWED 内）的 P0-1 wiring 调用两个符号，仅存在于未跟踪/未在 ALLOWED 的
besu/contracts.go（LoadContractAddresses）与 config/config.go（ContractAddressesPath）。

### 场景 B — 已提交的绿色增量（仅 6 服务包，9f70260）
```
go build ./... -> exit=0   （隔离 HEAD+6svc 实证）
6 服务包单测全 PASS（4 包测试通过，2 包无测试文件）
```

### 依赖谱系（与 FIX-P0-1 结论同构）
- 第 1 层：wiring (router/handlers/main) import 6 服务包 -> 已在本卡 ALLOWED
- 第 2 层：wiring 的 main.go 依赖 config.go / contracts.go 增补 -> 不在 ALLOWED
- 第 3 层：P0-1 operation_id 线程化（PostEvidenceEvent）实装在 evidence.go -> 不在 ALLOWED，
  且该文件工作树变更还夹杂另一卡（OTA install-task 回写，P0-8 范围），整体提交会 sweep 他人范围

## 已交付

- commit 9f70260 chore(cloud-api): commit pre-existing P0-console layer svc pkgs
  (auditunified/audstatus/healthmatrix/reputation/otainstalltasks/otaprecheck)
  - +10 文件，+4135 行（仅 6 个服务目录的 service.go + 有的 service_test.go）
  - 自包含：隔离 HEAD 下 go build ./... exit=0，单测全 PASS（无回归，纯增量）
  - 全部在任务 ALLOWED PATHS 内，无 sweep
- e2e 回归运行栈 PASS=19/0
- HTTP 运行栈验证 GET /operations 路由 + 认证门禁（404 on missing，fail-closed 正确）

## 运行中栈 HTTP 核验（end-state，供参考）

- cloud-api:8000 /health OK，Besu 3342，DB/MinIO healthy
- login admin JWT OK（HTTP 200）
- GET /api/v1/operations/{64-hex} with operator JWT -> 404 NotFound
  （路由已注册 + 认证门禁工作 + service wiring 存在；非缺失 id 的 200 需 operations 行，
  其仅能由 evidence.go 线程化写入，未在本卡提交）

## 为什么不能继续推进（硬边界）

- 任务硬边界："禁止 sweep 他人未提交文件；上述清单外文件一律不提交；不 git add -A"。
- 提交 wiring（3 文件）而不提交 config.go/contracts.go = 拉出不可编译树，违反完成标准第 2 条。
- 提交 config.go/contracts.go/evidence.go = 越出 ALLOWED PATHS / 违反 FORBIDDEN PATHS。
- 只提交 6 服务包 = 本卡 ALLOWED 内唯一自洽且可编译的绿色增量，故交付之。

## 建议（给 supervisor / chain-dev）

1. 再扩一次 ALLOWED PATHS（针对"让 go build ./... 通过"的最小闭包）：
   - apps/cloud-api-go/internal/config/config.go（+ContractAddressesPath）
   - apps/cloud-api-go/internal/infrastructure/besu/contracts.go（+LoadContractAddresses）
   - 若要让 GET /operations 有数据可返：apps/cloud-api-go/internal/http/handlers/evidence.go
     （但需与其中 OTA install-task 回写拆分开卡，避免 sweep P0-8）
2. 或：由 supervisor/持有这些未提交文件的卡先落地 config/contracts/evidence，再重派本卡做
   wiring 提交（一次提交一种意图）。
3. 本卡 9f70260（6 服务包）是必要前提片段，保留。

## Evidence 清单（本目录）
- commit-range.txt / changed-paths.txt / commit-flp0b-svconly.txt
- build-committed-6svc-output.txt + build-committed-6svc-exit.txt  (9f70260 build exit=0)
- blocker-wiring-build-output.txt + blocker-wiring-build-exit.txt  (全允许路径集 build exit=1)
- test-6svc-output.txt + test-6svc-exit.txt                        (6 服务包单测 exit=0)
- e2e-regression-output.txt                                        (PASS=19 FAIL=0 exit=0)
- http-get-operations-live.txt                                     (运行栈 GET /operations 404)
- metadata.json / checksums.sha256 / final-report.md
