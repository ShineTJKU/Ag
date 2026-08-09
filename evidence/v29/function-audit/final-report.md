# AegisTrust V2.9.1 全链路函数级验收 — 最终报告（final-report）

> 日期：2026-08-07 | 任务：kanban t_19fdb623b4c21 | 角色：auditor（函数级验收）| 分支：main | HEAD：9369636
> 交付物：本文件 + function-coverage-matrix.md + degradation-list.md（同目录 evidence/v29/function-audit/）
> 模式：只读核对 + 正式命令独立复现（go build/vet/test、real-DB 集成测试）

## 1. 核对起点声明
- 开工先读：evidence/v29/final-acceptance.md（9369636, PASS-with-limits）、gate-approval.md、
  aegistrust-v29-remodel SOP；据此确认前序 G-Final 已宣布「GAP-1 闭环 + PASS-with-limits + 不冻结」。
- 授权状态：本卡 = 函数级验收审计（auditor 只读），无实现性编码授权；未启动任何容器
  （直连既有隔离 MySQL aegisdrive-rm2-mysql :33308）。
- 本审计独立于前序包级验收，按任务要求做**函数级**（逐导出函数）判定，目标：全链路闭环达成是否有
  函数级证据支撑 + 降级/假实现/未接线诚实披露。

## 2. 独立复现结果（正式命令，stdout 非空非伪造）
| 验证 | 命令 | 结果 |
|---|---|---|
| 8 库 build | `go build ./...`（各包目录） | 全部 exit 0 |
| 8 库 vet | `go vet ./...` | 全部无输出（clean） |
| 8 库 unit test | `go test -count=1 ./...`（各包目录） | 141 项 PASS（0 SKIP 冒充；contractmigration 1 环境门控） |
| 2 apps build | `go build ./...` | cloud-workers-go、cloud-api-go 均 exit 0 |
| 三业务投影 real-DB | `go test -tags=integration -run TestUp70RealDB\|TestUp71RealDB\|TestUp72RealDB`（G3 已登记 DSN+AEGIS_BOOTSTRAP_ADMIN_PASSWORD） | **3 PASS**（up1..73 全链：22.87s/25.88s/25.95s） |
| evidencev29 real-chain 接线 | `chainreader_realchain_test.go` | **NOT_RE-RUN**（环境无 Besu:8545 + signer key → SKIP）；G-Final 已归档真实 PASS |

## 3. 函数级证据（详见 function-coverage-matrix.md）
- 8 个 in-scope 库包导出函数全部枚举并映射到 file:line 与测试函数，绝大多数为 **IMPLEMENTED+TESTED**（库级真实可重跑）。
- 三业务投影 DDL + 不变量在真实 MySQL 上独立重跑 **PASS**（up70 数字钥匙 / up71 OTA / up72 V2X）。
- evidencev29 的证据/结算闭环有**唯一生产接线**（deposition→chain.Client 真实链读），且 fail-closed 语义
  （SettleTrusted 仅经真实链核验、ApplyAnchor 同平台自证拒绝）在库级 fully tested。

## 4. 全链路闭环函数级通路评估
「授权→执行→证据→锚定→结算→反馈」链路分层：
- **证据→锚定→结算→反馈（evidencev29 线）**：函数级通路真实可达。库级 SettleTrusted/VerifyAnchorProvenance
  fully tested；生产 wiring 在 apps/cloud-workers-go/internal/deposition 落地（ProduceSettledTrusted 等真实调用点）；
  依赖真实链读（chain/client.go）。real-chain E2E 前序 G-Final 已归档真实 PASS。**此段 = 有函数级+接线层+真实链证据**。
- **授权→执行（identityfoundation/digitalkeyv29/legitimacy/v2xclosure/trust/canonical 库）**：**库级函数**
  IMPLEMENTED+TESTED，但 **apps/ 生产调用点 0**（DEG-1），且持久化仓库为内存 map（DEG-2）。
  生产数字钥匙/V2X/信誉评估由 apps/workers 与 opssvc **独立实现**（各自复刻 trust/legitimacy 语义）。
  → **「库构成生产授权/执行闭环」无函数级生产调用证据**，fail-closed = **NOT_VERIFIED**。
- **contractmigration**：库级真实 DB 能力（Adapt→sql.DB）+ 集成测试，但 apps/ 0 生产调用点；real-DB 测试默认
  SKIP（DEG-3）。→ 库能力存在，生产接线 NOT_VERIFIED。

## 5. 降级/假实现/未接线清单（详见 degradation-list.md）
- **DEG-1（MAJOR）**：7/8 库包 apps/ 0 生产调用点 + 生产业务双轨独立实现，库↔生产非同一代码路径。
- **DEG-2（MAJOR，=GAP-C）**：identityfoundation/digitalkeyv29/legitimacy/v2xclosure 持久化均为内存 map，
  无运行中 MySQL 投影 consumer。
- **DEG-3（MINOR）**：contractmigration real-DB 集成测试默认 SKIP（environment-gated）。
- **DEG-4（INFO）**：cloud-api-go 部分旧端点存在 NOT_IMPLEMENTED 分支（多数为 service-nil 防御守卫，非 stub）。
- **DEG-5（INFO）**：evidencev29 real-chain 测试本环境 Besu 未起 → NOT_RE-RUN（引用 G-Final 证据）。

## 6. 结论（二元）
### **需人工复核（NOT PASS）**

**判定依据（fail-closed）**：
1. **全链路闭环达成 = PARTIAL（分域）**。证据/结算闭环（evidencev29→deposition→真实链）有完整函数级+接线层+
   真实链证据（PASS）；但「授权→执行」由 7 个库包对象的闭环**无 apps/ 生产调用点支撑**（DEG-1），
   且这 4 个业务库持久化退化为内存 map（DEG-2）。因此「除车端外全链路函数级闭环」**不能整体声明达成**。
2. **前序 G-Final 结论（PASS-with-limits）与本函数级审计的差异**已定位到根因：G-Final 验收的是
   「evidencev29+deposition 生产接线」这一**证据结算段闭环**（确为 PASS）；本审计进一步发现**其余 7 个 in-scope
   库包（identityfoundation/digitalkeyv29/legitimacy/v2xclosure/trust/canonical/contractmigration）无生产调用点**，
   这是 G-Final 限制清单（GAP-C + 各 §63 NOT_VERIFIED）的函数级放大，属于**必须由人工/后续切片裁决**的架构边界。
3. 未发现「Mock/fixture 冒充生产」「伪 tx_hash 冒充链上锚定」「测试名↔函数体不符」「注水 PASS」四类造假。
   库层测试真实可复现；real-DB 三业务投影独立重跑 PASS。

**明确不构成 PASS 的项（必须人工复核后裁决）**：
- DEG-1 双轨：生产 worker/opssvc 与 v29 库是否为有意并行的两套实现（可接受架构）还是应接线的缺口（MAJOR）。
  若团队主张「库层即生产闭环依据」，现有证据不足（缺生产调用点），需补充接口契约：库↔worker 语义一致性证明。
- DEG-2 内存持久化：四个业务库的 Store/Registry 是否计划在后续切片接入 MySQL，还是生产本就由 apps/workers 独立承担。
- DEG-4：aud_status/ops 等旧端点 501 分支的真实可达性（需逐端点确认）。

**结论**：**需人工复核** —— 证据结算闭环本身 PASS，且未发现造假；但因「7/8 库包无生产调用点 + 4 库内存持久化」
两项 MAJOR 未裁决，无法在函数级给出「除车端外全链路闭环达成」的整体 PASS。请 team-lead / 收敛角色按
DEG-1/DEG-2 裁决库↔生产双轨是设计意图还是待接线缺口，并决定是否将 contractmigration 生产接线纳入后续切片。

## 7. 审计不变性声明
- **未修改任何代码**：本轮仅产出 evidence/v29/function-audit/ 下三个文档（新增 untracked 文件）；HEAD 保持
  9369636 不变；git status --porcelain 行数 9606→9609 增量 = 3，全部来自 function-audit/ 新建目录，无源码/配置/迁移改动。
- **无 git 写操作**：未 commit/branch/tag/reset/checkout。
- **未启动容器**：复用既有运行中的隔离 MySQL aegisdrive-rm2-mysql（已 Up）；对 Besu real-chain 仅做只读探活
  （eth_blockNumber 连接失败即止），未拉起任何栈。
- **正式命令验证**：全部为 go build/vet/test + Get-FileHash（未见 / 未用 hermes-verify-* 临时脚本）。
