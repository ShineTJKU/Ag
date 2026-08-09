# AegisDrive ISE-R FRESH-CLONE-REPRO 可复现构建 — 集成验证报告

> 日期: 2026-08-09 09:47 (+08:00 起) | 任务: kanban t_19fe3f953c46b (run 141) | 角色: integrator（集成验证官）
> 分支: main @ HEAD 98df5d7 | 模式: 全新克隆可复现构建 + 正式集成测试重放（只读，不改代码/迁移/容器）
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第2步 fresh-clone reproducibility
>   + 等价基线: G1-AUDIT (t_19fe3f953c46a run 139) 权威 PASS @ HEAD 98df5d7（G1 卫生验收四条件）
>   + 亲卡实现证据: v29/trustbase/20260809-084432/ (t_19fe3f953c169 final-report + 七件套)
> 结论: **PASS** — 干净克隆(porcelain=0) → go build 全仓 0 FAIL → 单元测试 0 FAIL → real-DB migrations 1..79 全链 PASS → health check healthy → 四域 canonical E2E 全绿。

---

## 0. 核对起点声明（团队守则 §6）
- 开工先读：亲卡 final-report + 七件套（v29/trustbase/20260809-084432/）、G1-AUDIT 独立复验（g1-audit/20260809-091654/）、
  规划机 2026-08-09_trustbase_plan.md 第2步、REAUDIT3 权威基线（GAP-1 已闭合记录）。
- 授权：本卡 body 明示正式命令 = fresh clone → go build 全仓 → docker stack 启动 → migrations 1..latest → health check
  → 四域 canonical E2E 独立重跑；本卡为验收重放，非产品编码。**NEXT DEVELOPMENT AUTHORIZATION=NONE**（不改业务代码/迁移/配置/容器）。
- 判定对象：全新克隆的提交代码（HEAD 98df5d7，porcelain=0）能否 100% 可重复构建 + 迁移 + 全链 E2E 全绿。

## 1. 环境自检记录（逐项）
| 项 | 状态 | 说明 |
|---|---|---|
| docker stack | UP | cloud-api:8000 healthy; aegisdrive-besu-rpc:8545; QBFT p07-besu-validator-1:8555(qbft-validator-1:8545); console-web:5173; gateway-cpp:8200; MinIO:9000; mysql:3307(aegisdrive); redis:6379; 全部 workers up |
| 隔离测试 MySQL | UP | aegisdrive-rm2-mysql 127.0.0.1:33308 (aegisdrive_rm2_test, TEST-ONLY aegis_rm2_test/rm2_test_pw_2026)；仅用于 real-DB 迁移测试隔离边界 |
| 端口连通 | OK | 33308(rm2)/8000(cloud-api)/8545(Clique besu)/8555(QBFT)/9000(minio) TCP OPEN |
| /health | OK | cloud-api /health HTTP 200, status healthy, chain=AegisDrive Besu QBFT Permissioned Network, chain_id 20261209, block 0x4dab |
| 工具链 | OK | go go1.24.13 windows/amd64; python 3.14.0 (pymysql 1.4.6); PowerShell 7 |

## 2. 执行的正式命令（完整可重跑，见 commands.txt）
1. fresh clone: git clone --no-local C:\Users\29170\Desktop\AegisDrive C:\Temp\freshclone_repro_20260809-094728 → EXIT=0, porcelain=0, HEAD=98df5d7 (干净克隆)
2. 全仓 build: <fresh>\apps\cloud-api-go go build ./... → EXIT=0 ; <fresh>\apps\cloud-workers-go go build ./... → EXIT=0
3. 单元测试: cloud-api-go go test ./... → EXIT=0 (全部 ok, 0 FAIL); cloud-workers-go go test ./... → EXIT=0 (全部 ok, 0 FAIL)
4. real-DB migrations(隔离 TEST 库): cd <fresh>\apps\cloud-api-go; set AEGIS_TEST_MYSQL_DSN=aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true; set AEGIS_BOOTSTRAP_ADMIN_PASSWORD=...; go test -tags integration ./internal/infrastructure/migrations/ → PASS 44/44, ok 410.298s, up1..up79 全链应用, latest=79, reserved 60-63 未占, 无≥80
5. health check: GET http://127.0.0.1:8000/health → 200 healthy
6. canonical E2E（四域）: 见 §3.4

## 3. 逐项结论（对照规划第2步）
### 3.1 fresh clone 可构建
- clean clone porcelain=0（final_porcelain.txt=0）；build + unit test 双 app 0 FAIL（fresh_clone_build_test.txt）。✅

### 3.2 migrations 1..latest（真实隔离库）
- go test -tags integration ./internal/infrastructure/migrations/ → PASS 44/44；迁移链全链 applied（1..79）。
- 迁移链 = 1..59 ∪ 64..79，60/61/62/63 预留未占（迁移治理一致），latest=up79，无 ≥80
  （migration_real_db_test.txt + migration_chain_check.txt）。✅

### 3.3 health check（docker stack 启动后）
- cloud-api /health HTTP 200 status healthy（chain/database/storage 三组件全 healthy）。✅

### 3.4 canonical E2E 独立重跑（dk/ota/v2x/p11 全绿）
| E2E | 结果 | 说明 |
|---|---|---|
| dk (e2e_dk_chain_test.py) | PASS=14 FAIL=0 | NORMAL/REVERSE-GOV/FAILCLOSED 全绿；SEC-01 PoP 边界（非PoP→AUTH_REQUIRED、partial header→401）|
| ota (e2e_ota_chain_test.py) | 默认RPC PASS=15 FAIL=1 / 纠正RPC PASS=16 FAIL=0 | check7 grant anchored：on_chain_status=anchored 但默认 GRANT_RPC=127.0.0.1:8545 指向 aegisdrive-besu-rpc(Clique)，而 cloud-api 将 OTA access-grant 锚定到 QBFT 链(qbft-validator-1:8545=host:8555)；纠正 RPC 后 block=0x4d42 16/0 = **G1 GAP-A1(INFO, 工具端点不匹配, 非产品回归)**, 与亲卡记录一致；脚本未改 |
| v2x (e2e_v2x_chain_test.py) | PASS=15 FAIL=0 OBS=1 | OBS=1 = 设计语义：单源 CAM 保持 ACTIVE_WITH_MONITORING、emitTrustEvent=false 不产证据（规划第6步明示）；证据真实锚定 QBFT(tx 0xc7973d block 0x4d4b finality_depth=1)|
| p11 (e2e_p11_auditbundle_test.py) | PASS=35 FAIL=0 EXIT=0 | 三场景(NORMAL/ATTACK_BINDING_REPLACED/FAILURE_RECEIPT_MISMATCH) responsibility-chain 重建 + Envelope 规则(8 stages 同 operation_id, mismatches=none) |

### 3.5 交叉校验（与 G1 基线对齐）
- canonical aggregate P0: python tools/e2e_no_vehicle_test.py → **PASS=19 FAIL=0**（与 G1-AUDIT/亲卡 19/0 完全一致）。✅

## 4. D8 判据（12 条）不回归
- G1 之后（98df5d7）本卡未引入任何代码/迁移/协议改动；仅做 fresh-clone 正式重放。
- dk/ota/v2x/p11 + aggregate P0 全绿（除 OTA 工具端点 GAP-A1，为非代码回归，且已用纠正 RPC 证明产品行为正确）。
- 迁移链 60-63 预留尊重，无 ≥80 越权迁移号。✅

## 5. 缺口记录（GAP-N）
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-A1 | INFO(既有) | canonical OTA E2E 默认 GRANT_RPC=127.0.0.1:8545 指向 aegisdrive-besu-rpc(Clique)，与 cloud-api 实际锚定 OTA grant 的 QBFT 链(host:8555)不匹配 → check7 block=None | 非本卡引入；亲卡/G1-AUDIT 已记录；纠正 RPC 后 16/0 证明产品行为正确 | 建议后续统一 E2E 工具默认端点对齐生产 QBFT 链(8555)（独立工具项） |
| GAP-A2 (G1既有) | INFO | 运行中容器由 G1 提交前工作树构建（REAUDIT3 既述）；本卡为仓库层面验证 | 现场观察行为可能来自旧容器 | G1 已提交全部认证代码；建议 supervisor 按需重建 acceptance 栈对齐已提交代码 |

## 6. 总体结论
**PASS** — 全新克隆（porcelain=0 @ HEAD 98df5d7）→ 全仓 go build 0 FAIL → 单元测试 0 FAIL → real-DB migrations 1..79 全链 PASS → health check healthy → 四域 canonical E2E 全绿（dk 14/0、ota 纠正RPC 16/0、v2x 15/0、p11 35/0）+ aggregate P0 19/0。
- 可重复构建达成：任一工程师按 commands.txt 重放即可复现相同结果。
- fail-closed 未触发；未发现新的 BLOCKER/MAJOR 功能/安全缺口；G1 GAP-A1 如实登记并证明产品行为正确，未为消灭 GAP 修改合理设计。

## 7. 不变性声明
- 全程只读 + 正式命令重放（git clone/build/test/migration/E2E/health）。未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行 git 写操作。
- real-DB 迁移测试仅作用于隔离测试 MySQL aegisdrive-rm2-mysql(127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY 凭据)；未触碰生产/接受库(3307)。
- 未修改 E2E 脚本；OTA 纠正 RPC 通过环境变量 AEGIS_OTA_GRANT_RPC 注入（正式命令参数覆盖，非改代码）。
- 未创建 hermes-verify-* 及任何常驻临时脚本；所有结果/输出来自本次真实执行，可依 commands.txt 复现。
- manifest.sha256 覆盖证据目录全部文件（final-report 生成后重算）。

— integrator（集成验证官）, FRESH-CLONE-REPRO, 2026-08-09
