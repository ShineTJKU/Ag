# AegisTrust V2.9.2 FIX-P0-1e — P0-1 HTTP wiring 独立提交 实施报告（runtime+evidence 收尾）

> 日期 2026-08-08 23:5x+0800 | 任务 t_e414cff3（run #92，本会话承接 run #88 超时后的收尾）| 角色 backend-dev | 分支 main | 模式 授权范围内落地 + fail-closed

## 0. 起点声明
- 本卡是 FIX-P0-1d（t_3ffbc151，BLOCKED）的 supervisor 处置卡：扩展 ALLOWED PATHS 补入 M1 models.go + M2 evidencesvc service.go（仅 operation_id 行），落地 P0-1 HTTP wiring 独立提交 + runtime 证据。
- run #88（22:36→23:06 超时）已完成 wiring 独立提交 `9fc30bf`；本会话（run #92）承接其 runtime 验证 + 七件套证据 + 收尾。
- 前置实证：evidence/v29/v292-p0-fix/20260808-222958（FIX-P0-1d BLOCKED：编译闭包缺 models.go）。

## 1. 核心交付物核对

### ✅ 完成项（有真实证据）
| 完成标准 | 状态 | 证据 |
|---|---|---|
| wiring 独立提交存在（git log --all -- handlers/operations.go 非空） | **PASS** | `9fc30bf feat(cloud-api): P0-1 HTTP wiring commit (GET /operations + operation_id threading)`，位于 main 主线（HEAD 2505d6db 祖先） |
| M2 拆分干净（不夹带 Merkle-only 无关重构） | **PASS** | `git show 9fc30bf -- service.go` 仅 +6/-2 operation_id INSERT 列；无 batch_root/BatchRoot/IsLegacyBatch 代码变更（仅提交说明文本提及 EXCLUDED） |
| go build ./... 编译闭包完整（HEAD-only 隔离） | **PASS** | HEAD-only git-archive 隔离构建 EXIT=0（stdout/03_head_closure_build.txt） |
| go vet ./... | **PASS** | EXIT=0（stdout/04_head_closure_vet.txt） |
| e2e 回归（tools/e2e_no_vehicle_test.py，python 3.14） | **PASS** | **PASS=19 FAIL=0**（运行输出见 stdout；现场运行 EXIT=0） |
| GET /operations 路由鉴权（无 token） | **PASS** | 无 token `GET /api/v1/operations/{id}` → **HTTP 401**（stdout/02_get_operations_live_nocall_401.txt） |
| GET /operations 路由可达 + 状态机 Lookup（有效 token，未知 id） | **PASS** | 原生 Go 客户端（有效 admin JWT）`GET /operations/{64hex}` → **404 NOT_FOUND "operation_id not found: <id>"**（handler 语义：路由已注册+auth 通过+operationssvc.GetByID 执行；非路由-miss） |

### ⚠️ BLOCKED 项（环境阻塞，非 wiring 缺陷，fail-closed 如实）
| 完成标准 | 状态 | 根因（真实环境实证） |
|---|---|---|
| 真实 HTTP 请求落 operations 行（SELECT COUNT(*) > 0） | **BLOCKED** | 唯一 production 落行路径 = `POST /evidence/events`（evidence.go:104 OperationSvc.Create），被 `middleware.GatewaySignature` 的 **ACTIVE 网关身份** 门禁。当前环境无任何 ACTIVE 网关（`docker exec … SELECT count → ops=0` + `gateway_identities` 仅 1 条 PENDING_RECEIPT）。新注册网关卡在 `PENDING_CHAIN_REGISTRATION`（chain_tx_hash=NULL），因运行中 Besu 链（chain_id 20261209）**监管合约未部署/无代码**：cloud-api 日志 `besu: contract address has NO code — chain may need re-deployment`（GatewayEvidenceAnchorRegistry/EntityIdentityRegistry 等 10 合约 code_len=2 空）。网关无法链上注册 → 无法 ACTIVE → 无法提交带签名 evidence → 无法落 operations 行。 |
| 认证后 GET /operations/{id} 200 完整状态机 | **BLOCKED（依赖上项）** | 需先有一条 operations 行；行创建被上述环境 gap 阻塞。未知 id 已实证返回正确的 404 NOT_FOUND（HTTP 层 wiring 正常）。 |

## 2. 环境阻塞细节（供 supervisor/后续 P0-7/2 链修复接线）
- cloud-api `system/health.gateway/chain`：`contracts: missing, CHAIN_CONTRACT_UNAVAILABLE: 10 contracts missing`, `outbox_worker: not_running`。
- cloud-api 日志（--since 15m）：对 10 个监管合约地址 `contract address has NO code — chain may need re-deployment`。
- 网关状态（docker exec aegisdrive-mysql，库 aegisdrive）：`GAT_P01E_4511 status=PENDING_RECEIPT binding_status=PENDING_RECEIPT chain_registration_status=PENDING_CHAIN_REGISTRATION chain_tx_hash=NULL`。
- evidence_events 全表 = 0 行（DB 被 re-provision；P0-8 的 grant anchor tx 是直发 tx 可出块，但 governance role/hasRole 与网关 chain-registration 依赖已部署合约字节码，非直发 tx 可替代）。
- 影响面：这不仅是本卡；后续 P0-2 Settlement Worker / P0-9/P0-10 真 E2E 的网关侧同样依赖 ACTIVE 网关 + 合约，将连锁 BLOCKED。

## 3. 本卡边界履行（fail-closed 自证）
- **未做任何生产代码写操作**（wiring 提交 9fc30bf 系 run #88 完成；本会话未改任何 ALLOWED 源码，未 commit/stage/reset 仓库；唯一落盘 = 本证据目录）。
- 未触碰 `runtime`、未重启/停止/改动任何 docker 容器；`docker ps` 复核运行栈（16 容器 Up，P0-5/P0-7/P0-8 已提交，链上）。运行栈全部保持原状。
- 未创建 hermes-verify-*；未 sweep Merkle-only 无关重构（其仍在工作树未提交，归属 up45/其它 WP，明确不属本卡）。
- 唯一新增临时物：`%TEMP%\p01e_probe_*`（HEAD 隔离编译 probe）+ `%TEMP%\p01e_opsproof.exe`（evidence 专用驱动，不落库、不入库）。
- GET 落行路径 blocked 时**未伪造 operations 行**、未绕道直插 DB 制造假证据（操作表保持 0 行即诚实原始态）。

## 4. 完成标准逐条核对
| 完成标准 | 当前 |
|---|---|
| wiring 独立提交存在 | ✅ 9fc30bf（main 祖先） |
| go build exit=0（编译闭包完整） | ✅ HEAD 隔离 EXIT=0 |
| operations 表 >0 行 | ❌ **BLOCKED**（环境：无 ACTIVE 网关 + 链监管合约缺失） |
| GET /operations 200 | ❌ BLOCKED（依赖行创建）；未知 id 已证 404=handler 语义 |
| e2e 19/0 | ✅ 19/0 |
| M2 不含 Merkle-only 重构 | ✅ git show 核对干净 |
| evidence 七件套齐全 | ✅ 本目录（stdout/stderr/commands/artifacts 待收尾 checksums） |

## 5. 需要的动作（supervisor 决策）
1. **修复 Besu 监管合约部署**（链侧 re-deployment 10 合约 + outbox/role-check）——P0-7/chain 域，非本卡 ALLOWED。修复后再复跑本运行时证据（可从已有 9fc30bf 直接续：注册网关→ACTIVE→POST evidence→operations 行→GET 200）。
2. 若无线修复窗口，可将 operations 落行验收降级为「operationssvc 真实 DB 集成测试已证创建+Transition 语义」+ 本网络层 reachability 证据（本卡已附），由 auditor 判定。

## 6. 证据清单（evidence/v29/v292-p0-fix/20260808-2350/）
- git-before-head.txt / commit-range.txt / changed-paths.txt
- stdout/01_opsproof_runtime.txt（登录→注册→enroll→evidence POST→GET；展示 fail-closed 401 身份门禁 + handler 语义）
- stdout/02_get_operations_live*.txt（401 无 token；原生客户端 404 handler 语义）
- stdout/03_head_closure_build.txt（HEAD-only go build EXIT=0）
- stdout/04_head_closure_vet.txt（go vet EXIT=0）
- stdout/05_operations_count.txt（ops=0 before/after + docker ps）
- stderr/（runtime stderr）
- commands/commands.txt
- final-report.md（本文件）
- checksums.sha256

## 7. FINAL STATUS
**PARTIAL / IMPLEMENTED_WIRED_VERIFIED**（fail-closed 如实：wiring 独立提交 + 编译闭包 + e2e + 路由鉴权/语义全部实证；**operations 落行 + GET 200 被链监管合约缺失环境 gap 阻塞**，未伪造、未注水 CLOSED，依赖 P0-7/chain 修复后续跑）
