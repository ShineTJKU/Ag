# AegisTrust V2.9.1 WP4 OTA 在线闭环 — 运行 #21 最终报告（Slice D off-chain authority + up71 持久化）

> 日期：2026-08-07 | 任务：kanban t_68417802（WP4 OTA在线闭环，run #21）| 角色：backend-dev（实现）
> 分支：main（HEAD 5e99091）| 授权：A6/A1 预批准 + gate 放行（audit-fix-wp2 PASS 关闭 G2 MAJOR-1）+ team-lead unblock(10:18)/re-dispatch(10:19)
> 结论状态：**PARTIAL**（见下）

## 0. 起点与授权

- Run #13 曾以 fail-closed 判定 NOT_AUTHORIZED/NO-CODE（G2=NOT_VERIFIED + MAJOR-1 未修 + 无开发授权）。
- 之后 FIX-WP2-01（eef0266）修复 MAJOR-1（tierAtLeast 归一化），audit-fix-wp2.md 独立复验 **PASS**（HEAD 5e99091, 22/22）、明确"可放行 WP3/4/5"；A6 预批准满足；A1 授权 up71；任务 10:18 unblock、10:19 re-dispatch（run #21）。
- 据 FIX-WP2-01 先例（实现卡显式步骤=开发授权）+ A6/A1 + unblock，判定授权成立并开始实现（已在卡 comment 记录此判定，含"body 缺字面开发授权"披露）。

## 1. 交付内容（V2.9.1 §62 Slice D 第一切片）

### 1.1 packages/otaupgrade（纯 off-chain 确定性权威，嵌套 Go module）
新增 slice_d.go：V2.9.1 在线单 ECU OTA 闭环对象（§62 Slice D / §21 O0-O35 / §46.2 / §63.3 / §63.5）
- GatewayAuthEpoch（SIGNING / KEY_AGREEMENT key 隔离，#67）
- GatewayKeyAgreementEpoch（wrap 配额、旧 epoch 不可获新 CEK，#69/#70）
- ExecutionIndex（GatewayExecutionIndex + ECUAttestationIndex 单次不可复用，#59/#60）
- OtaReceipt 双回执（Gateway/ECU，#63）且单回执不可结算
- OtaSettlement（§46.2）fail-closed：双回执 + 包摘要一致 + EvidenceRoot + 已锚定 + 引用 TrustEvent 源才 SETTLED_TRUSTED（#63/#64、§63.5 #112/#113/#114）；CEK 永不上证据/哈希路径（#66）

新增 slice_d_test.go：7 个测试全部映射 §63.3/§63.5 验收点。

### 1.2 apps/cloud-api-go 迁移 up71（A1授权，质量门禁 real-DB 验证）
migrations.go 注册 {Version:71, Name:"create_ota_online_loop_tables", Up:up71} + unc up71 DDL 建 5 张 Slice D 增量表：
- ota_gateway_auth_epochs（signing key / key_kind / chain_tx_hash，#67）
- ota_gateway_key_agreement_epochs（ecdh_pub_ref / cek_wrap_count，#69/#70）
- ota_execution_indices（UNIQUE(kind,vehicle,ecu,value) 非复用，#59/#60）
- ota_dual_receipts（GATEWAY/ECU，#63）
- ota_settlements（evidence_root / policy_version / 默认 SETTLEMENT_PENDING，#63.5 #112/#113）
每表带 chain_tx_hash 投影溯源（§53.3）。

新增 up71_integration_test.go：real-DB 全链 up1..up71 轮跑 + 断言表/列/唯一索引/默认值/记录/幂等。

## 2. 验证证据（正式命令，stdout 落盘 evidence/v29/wp4/20260807-103153/）

- packages/otaupgrade: go build ✓ / go vet ✓ / go test -run TestSliceD 7/7 PASS / go test 全量（含既有）PASS（ok aegisdrive/otaupgrade）—— stdout/sliced_tests.txt、otaupgrade_build.txt、otaupgrade_vet.txt、otaupgrade_tests.txt
- pps/cloud-api-go: TestUp71RealDB real-DB **PASS**（10:26 运行，全链 up1→up71 应用，5 表 + 列 + uq_ota_eidx 唯一 + status 默认 SETTLEMENT_PENDING + schema_migrations=71 + 幂等重跑）；见 stdout/up71_integration.txt。当时共享 migrations.go 一致（仅 up69+up71）。

## 3. BLOCKED-ON-SIBLING（诚实披露，fail-closed）

- 在证据归档时刻（约 10:31），并行 WP5（V2X，up72）在同一共享文件 pps/cloud-api-go/internal/infrastructure/migrations/migrations.go 尚在编辑中：注册表已引用 Up: up72 但 unc up72 尚未落盘 → **undefined: up72**，导致该包当前**无法编译**。
- 这是 A6 三业务并行派发在单工作树共享文件上的并发编辑竞态（SOP §8 禁止事项 #10 场景），**非本次 up71 引入**：up71 函数体/注册结构完整且已单独 real-DB 验证 PASS。
- 因此本次**未提交** 共享的 migrations.go（提交它等于把无法编译的中间态入库，违反 AGENTS.md"提交前验收通过"）。packages/otaupgrade 为非共享独立 module，可独立提交。
- 解锁所需：WP5 完成 up72 函数体使共享文件恢复可编译（或 team-lead 指定 migrations.go 单一属主/合并协议），随后可安全提交 up71 并重跑 fresh real-DB 复验。

## 4. 完成标准对照（PARTIAL）

| 项 | 状态 |
|---|---|
| Slice D off-chain authority（epoch/index/receipt/settlement） | **已完成**，7/7 测试 PASS |
| up71 real-DB DDL 验证 | **已完成并 PASS**（10:26） |
| up71 提交入库 | **BLOCKED-ON-SIBLING**（共享文件被 WP5 未完成 up72 破坏编译） |
| 云端服务编排（O0-O35 全流程接线 / KMS / Besu 锚定 / MinIO） | **NOT_IMPLEMENTED（后续切片）** — 超出本跑可验证证据范围 |

## 5. 交付物边界声明

本跑交付 V2.9.1 Slice D 的**确定性权威 + 持久化**两子层并带真实证据；云端编排接线（O16 Key Delivery、O31-EvidenceRoot 写入、O32 锚定、O33 Settlement 落库）属后续切片，未在本跑范围内声称完成。未注水 PASS；共享文件提交受阻如实记录。