# scripts/ 分类清单 (Scripts Classification Manifest)

> 维护说明：本清单按 **production / verification / test_only / deprecated** 四类对
> `scripts/` 目录下的脚本进行分类。分类依据为文件名、脚本意图与（必要时）脚本内容。
> 新增脚本时必须同步更新本清单，并将危险/测试脚本放入对应子目录。
>
> Related audit: **AUD-01 脚本越权收口**。直接 SQL 状态提升脚本仅允许出现在
> `scripts/test_only/` 与 `scripts/deprecated/` 下，由 `verify_no_direct_sql.ps1`
> 在 CI 中强制扫描。

---

## 分类策略 (Policy)

| 类别 | 目录/位置 | 含义 | 是否修改正式状态 |
|------|-----------|------|------------------|
| **production** | `scripts/` 根（部署/运行类） | 正式部署、运行、打包、迁移脚本 | 是（受控） |
| **verification** | `scripts/` 根（验证/检查类） | 只读验证、健康检查、报告生成、CI 门禁 | 否 |
| **test_only** | `scripts/test_only/` | 测试、调试、手动恢复脚本；**默认拒绝执行** | 是（绕过正式链路） |
| **deprecated** | `scripts/deprecated/` | 已废弃脚本，仅保留用于追溯 | — |

### 强制规则
- 任何对 `vehicle_gateway_bindings.status` / `gateway_identities.key_status` /
  `gateways.status` 的直接 SQL 提升为 `ACTIVE` 的代码，**只能**出现在
  `test_only/` 或 `deprecated/` 路径下。其他位置出现将被
  `verify_no_direct_sql.ps1` 判为 CI 失败（exit 1）。
- `test_only/` 下的脚本应在文件头标注 `TEST_ONLY` / `DANGEROUS` /
  `NOT_FOR_PRODUCTION` / `DO NOT USE IN FINAL DELIVERY`，并通过环境变量门控
  默认拒绝执行。

---

## 1. production — 正式部署/运行脚本

### 平台生命周期 (aegis-* up/down/clean)
- `aegis-up.ps1` / `aegis-up.sh` — 启动 AegisDrive 全栈
- `aegis-down.ps1` / `aegis-down.sh` — 停止全栈
- `aegis-clean.ps1` / `aegis-clean.sh` — 清理全栈
- `aegis-doctor.ps1` / `aegis-doctor.sh` — 平台健康诊断
- `aegis-platform-init.ps1` — 平台初始化
- `aegis-package.ps1` / `aegis-package.sh` — 平台打包
- `_aegisdrive_fullstack_common.ps1` — 全栈脚本共享公共函数（production 辅助）

### Fullstack 启停
- `start_aegisdrive_fullstack.ps1` — 启动 fullstack
- `stop_aegisdrive_fullstack.ps1` — 停止 fullstack
- `demo_aegisdrive_full_flow.ps1` — 全流程演示编排（见 test_only 说明，若仅用于演示场景则应归入 test_only）

### 数据库 / 初始化
- `aegis-db-migrate.ps1` — 数据库迁移
- `aegis-create-admin.ps1` — 创建管理员账号
- `add_encryption_key_col.py` — 加密密钥列迁移（DB schema 演进）
- `fix-min-gas-price.ps1` — 修复 Besu min-gas-price 配置

### 镜像构建与分发
- `build-images.ps1` / `build-images.sh` — 构建 Docker 镜像
- `save-images.ps1` / `save-images.sh` — 导出镜像
- `load-images.ps1` / `load-images.sh` — 加载镜像
- `package-release.ps1` / `package-release.sh` — 发布打包
- `package_aegisdrive_release.ps1` — AegisDrive 发布打包
- `cockpit.ps1` — Qt 座舱统一入口（start/dev/status/package-zip/package-exe/clean-cache）
- `package_aegisdrive_single_exe.ps1` — Qt 座舱单 EXE 自解压启动器打包
- `package_vehicle_simulator_windows.ps1` — Qt 座舱/车辆模拟器（Windows）便携运行包打包
- `package_aegisdrive_local_cockpit.ps1` — 旧本地驾驶舱打包入口（legacy，优先使用 `cockpit.ps1 package-zip/package-exe`）
- `_do_docker_package.py` — Docker 打包辅助（production 辅助）

### 云链 / QBFT 生命周期
- `aegis-cloud-chain-up.ps1` / `.sh` — 云链启动
- `aegis-cloud-chain-down.ps1` / `.sh` — 云链停止
- `aegis-cloud-chain-package.ps1` / `.sh` — 云链打包
- `aegis-cloud-chain-logs.ps1` / `.sh` — 云链日志（运维查看）
- `aegis-docker-clean-cloudchain.ps1` / `.sh` — 清理云链容器
- `aegis-docker-clean-qbft.ps1` / `.sh` — 清理 QBFT 容器
- `aegis-qbft-final-up.ps1` / `.sh` — QBFT final 启动
- `aegis-qbft-final-down.ps1` / `.sh` — QBFT final 停止
- `aegis-qbft-final-package.ps1` / `.sh` — QBFT final 打包
- `aegis-qbft-final-logs.ps1` / `.sh` — QBFT final 日志
- `aegis-qbft-generate.ps1` / `.sh` — QBFT 配置生成
- `aegis-qbft-generate-modified.ps1` — QBFT 配置生成（变体）
- `aegis-qbft-generate-simple.ps1` — QBFT 配置生成（简化）

### C++ 网关构建
- `aegis-cpp-build.ps1` / `.sh` — 构建 gateway-cpp
- `aegis-cpp-check.ps1` / `.sh` — 检查 gateway-cpp 构建

### Kubernetes
- `k8s-up.ps1` / `.sh` — K8s 部署
- `k8s-down.ps1` / `.sh` — K8s 卸载

### 运行时组件启动
- `start_gateway.py` — 启动网关服务
- `start_simulator.py` — 启动车辆模拟器
- `cockpit.ps1 start` — 推荐的 Qt 座舱单 EXE 启动入口
- `cockpit.ps1 dev` — Qt 座舱源码树开发启动入口
- `cockpit.ps1 status` — 推荐的 Qt 座舱运行状态检查入口
- `run_qt_cockpit.ps1` — 启动 QT 驾驶舱（legacy wrapper，被 `cockpit.ps1 start` 调用）
- `run_qt_cockpit_instance.ps1` — 启动单个 QT 驾驶舱实例（高级/多实例）
- `run_multi_qt_cockpits.ps1` — 启动多个 QT 驾驶舱（高级/多实例）
- `run_vehicle_simulator.ps1` — 运行车辆模拟器
- `run_gateway_with_logs.ps1` — 带日志启动网关
- `run_simulator_with_logs.ps1` — 带日志启动模拟器
- `clean_runtime.py` — 清理运行时状态（运维工具）

### 文档/产物生成
- `generate-api-docs.ps1` / `.sh` — 生成 API 文档
- `generate-project-manual.ps1` / `.sh` — 生成项目手册
- `export_source_snapshot.ps1` / `.py` — 导出源码快照
- `aegisdrive_delivery_generator.py` — 交付物生成器

---

## 2. verification — 只读验证脚本（不修改正式状态）

### CI 门禁 / 扫描
- `verify_no_direct_sql.ps1` — **AUD-01 CI 门禁**：扫描直接 SQL 状态提升，仅放行 test_only/deprecated
- `_scan_frontend_secrets.py` — 前端密钥扫描
- `aegis-quality-gate.ps1` / `.sh` — 质量门禁

### 验收
- `aegis-acceptance.ps1` / `.sh` — 验收脚本
- `acceptance/acceptance.ps1` — 验收套件
- `acceptance/start.ps1` — 验收启动

### 健康检查 / 只读探测
- `check_aegisdrive_fullstack.ps1` — 检查 fullstack 状态
- `check_enc_upload.py` — 检查加密上传
- `check_minio.py` — 检查 MinIO
- `check_mysql.py` — 检查 MySQL
- `check_services.py` — 检查服务
- `check_qt_environment.ps1` — 检查 QT 环境
- `check_runtime_ports.ps1` — 检查运行时端口
- `k8s-check.ps1` / `.sh` — K8s 状态检查
- `aegis-cloud-chain-check.ps1` / `.sh` — 云链检查
- `aegis-qbft-final-check.ps1` / `.sh` — QBFT final 检查

### 阶段/功能验证
- `_check_audit.py` — 审计链路验证
- `_p0_ota_docker_verify.py` — P0 OTA docker 验证
- `_phase2_verify.py` — Phase2 验证
- `_verify_go_final.py` — Go cloud-api 最终验证
- `_verify_p0_final.ps1` — P0 最终验证
- `_generate_all_reports.py` — 生成全部报告（只读汇总）
- `ota_gateway_ab_verify.py` — OTA 网关 A/B 验证
- `verify_key_fix.py` — 密钥修复验证

---

## 3. test_only — 测试/手动恢复脚本（默认拒绝执行）

> 这些脚本会修改正式状态、绕过正式链路（governance outbox / 合约 / audit），
> 或仅用于测试/调试。**不得用于正式交付**。直接 SQL 状态提升类脚本必须在此目录下。

### 已收口：直接 SQL 状态提升（AUD-01）
- `test_only/_p0_promote_binding.py` — **DANGEROUS**：直接 SQL 提升 Gateway Binding/
  Identity/Gateway 状态为 ACTIVE，绕过 enrollment、governance outbox、链上 receipt
  与 audit evidence。已加 `DANGEROUS_ALLOW_DIRECT_SQL` 门控（默认拒绝执行）。
- `test_only/_fix_db3.py` — **DANGEROUS**：历史 schema 回填脚本，含直接
  `UPDATE gateways SET status='active'`。已从 `scripts/` 根迁入 `test_only/`，加
  `DANGEROUS_ALLOW_DIRECT_SQL` 门控（默认拒绝执行）。
- `test_only/_test_revoked.py` — **DANGEROUS**：吊销态网关 key-grant 测试脚本，含直接
  `UPDATE gateways SET status='ACTIVE'` 还原。已从 `scripts/` 根迁入 `test_only/`，加
  `DANGEROUS_ALLOW_DIRECT_SQL` 门控（默认拒绝执行）。

### 数据库手动恢复（已收口至 test_only/）
- `test_only/_fix_db2.py` — **DANGEROUS**：历史 schema 回填脚本，含直接
  `ALTER / UPDATE operator_audit_logs` 和 `UPDATE firmware_releases`。
  已从 `scripts/` 根迁入 `test_only/`，加 `DANGEROUS_ALLOW_DIRECT_SQL` 门控。
- `test_only/_fix_db4.py` — **DANGEROUS**：历史 schema 回填脚本，含直接
  `ALTER / UPDATE operator_audit_logs`。
  已从 `scripts/` 根迁入 `test_only/`，加 `DANGEROUS_ALLOW_DIRECT_SQL` 门控。
- `test_only/_fix_db5.py` — **DANGEROUS**：历史 schema 回填脚本，含直接
  `ALTER / UPDATE operator_audit_logs`。
  已从 `scripts/` 根迁入 `test_only/`，加 `DANGEROUS_ALLOW_DIRECT_SQL` 门控。
- `_debug_db.py` — DB 调试（只读查询）
- `fix_hash_chain.py` — 哈希链修复

### 功能测试（修改状态以验证行为）
- `_test_audit_logs.py` — 审计日志测试
- `_test_auth_tag_tamper.py` — 认证标签篡改测试
- `_test_evidence_anchor.py` — 证据锚定测试
- `_test_secret_scan.py` — 密钥扫描测试
- `_trigger_ota_install.py` — 触发 OTA 安装
- `test_aes_gcm.py` — AES-GCM 单元测试
- `test_kg_debug.py` — 密钥授权调试测试
- `run_go_migration_tests.py` — Go 迁移测试
- `go_integration_test.py` — Go 集成测试

> 注：`_test_revoked.py` 因含直接 `UPDATE gateways SET status='ACTIVE'` 已迁入
> `test_only/`（见上方“已收口”小节）。

### 调试脚本
- `debug_aes_compat.py` — AES 兼容性调试
- `debug_enc_upload3.py` — 加密上传调试 #3
- `debug_key_store.py` — 密钥存储调试
- `debug_upload_enc.py` — 加密上传调试
- `debug_upload_enc2.py` — 加密上传调试 #2
- `reproduce_backend_crash.ps1` — 后端崩溃复现

### 端到端 / 场景测试
- `test_digital_key_flow.ps1` — 数字钥匙流程测试
- `test_docker_fullstack.ps1` — Docker fullstack 测试
- `test_evidence_anchor_integration.ps1` — 证据锚定集成测试
- `test_grant_id_contract_flow.ps1` — 授权 ID 合约流程测试
- `test_high_concurrency_ingress.ps1` — 高并发 ingress 测试
- `test_ota_evidence_semantics_contract.ps1` — OTA 证据语义合约测试
- `test_ota_key_grant_wrapped_contract.ps1` — OTA 密钥授权合约测试
- `test_ota_simulator_flow.ps1` — OTA 模拟器流程测试
- `test_ota_ui_contract_status.ps1` — OTA UI 合约状态测试
- `test_v2x_simulator_flow.ps1` — V2X 模拟器流程测试
- `test_vehicle_simulator_flow.ps1` — 车辆模拟器流程测试
- `test_vendor_runtime_integration.ps1` — 厂商运行时集成测试
- `stress_simulator_events.ps1` — 模拟器事件压测
- `probe_runtime_matrix.ps1` — 运行时矩阵探测
- `demo_aegisdrive_full_flow.ps1` — 全流程演示（驱动演示场景，修改状态）

### 上传/发布测试（修改状态）
- `publish_and_check.py` — 发布并检查
- `run_encab.py` — 运行 encab
- `upload_final_encab.py` — 上传最终 encab

---

## 4. deprecated — 已废弃脚本

> 已废弃脚本，仅保留用于历史追溯。直接 SQL 状态提升 / DML/DDL 模式在此目录下
> 被 `verify_no_direct_sql.ps1` 放行（仅追溯用途）。

- `deprecated/add_encryption_key_col.py` — **DEPRECATED**：旧 Python Cloud API
  时期的临时迁移脚本，向 `firmware_releases` 添加 `encryption_key` 列。
  Go Cloud API 使用正式迁移框架，且从不存储原始加密密钥。

---

## 非脚本资产
- `final_test_data.json` — 测试数据文件（非脚本）
- `templates/qbft-node-config-template.properties` — QBFT 节点配置模板

---

## AUD-01 收口状态

- ✅ `scripts/_p0_promote_binding.py` 已迁出根目录至 `scripts/test_only/`，并加标注与环境变量门控。
- ✅ `scripts/_fix_db3.py` 已迁出根目录至 `scripts/test_only/`（含直接
  `UPDATE gateways SET status='active'`），加标注与环境变量门控。
- ✅ `scripts/_test_revoked.py` 已迁出根目录至 `scripts/test_only/`（含直接
  `UPDATE gateways SET status='ACTIVE'`），加标注与环境变量门控。
- ✅ `scripts/_fix_db2.py` 已迁出根目录至 `scripts/test_only/`（含直接
  `ALTER / UPDATE operator_audit_logs` 和 `UPDATE firmware_releases`），
  加标注与环境变量门控。
- ✅ `scripts/_fix_db4.py` 已迁出根目录至 `scripts/test_only/`（含直接
  `ALTER / UPDATE operator_audit_logs`），加标注与环境变量门控。
- ✅ `scripts/_fix_db5.py` 已迁出根目录至 `scripts/test_only/`（含直接
  `ALTER / UPDATE operator_audit_logs`），加标注与环境变量门控。
- ✅ `scripts/add_encryption_key_col.py` 已迁出根目录至 `scripts/deprecated/`
  （含直接 `ALTER TABLE firmware_releases`），标注 DEPRECATED。
- ✅ `scripts/verify_no_direct_sql.ps1` 已扩展为 Tier 1+Tier 2 双层扫描：
  - Tier 1（AUD-01 状态提升）：禁止 `vehicle_gateway_bindings` / `gateway_identities`
    / `gateways` 直接设为 ACTIVE
  - Tier 2（高危 DML/DDL）：禁止 `operator_audit_logs` / `firmware_releases` /
    `evidence_events` / `evidence_batches` / `vehicles` / `gateways` 的直接
    `UPDATE` / `ALTER`
- ✅ 扫描器在 `scripts/` 根目录已无违规（`verify_no_direct_sql.ps1` 退出码 0），
  AUD-01 收口扩展完成，状态可置为 **CLOSED**。
- ✅ Grep 确认 `apps/`、`packages/`、`infra/`、`contracts/` 等 production/verification 代码路径均未调用 `_p0_promote_binding`；唯一引用位于 `docs/audit/authorization_lifecycle_audit.md`（审计历史记录，符合预期）。

---

## 5. Release Gate Scripts

> 本节汇总发布门禁（release gate）相关脚本。这些脚本是 `docs/verification/release_gate_checklist.md`
> 中“Mandatory Commands”一节的实际执行入口，任一失败即阻断发布。

### `verify_full.ps1`（仓库根目录，不在 `scripts/` 下）

- **定位**：最终的发布门禁脚本，位于仓库根目录（不在 `scripts/` 目录下）。
- **作用**：运行 6 个验证步骤，构成权威的“全栈是否健康”检查：
  1. Cloud API health（云 API 健康）
  2. Console login（控制台登录）
  3. Gateway health（网关健康）
  4. Besu `blockNumber`（链块高）
  5. Evidence Anchor（证据锚定）
  6. OTA E2E（OTA 端到端）
- **退出码语义**：任一步骤失败 → 非零退出 → 阻断发布。这是 authoritative 的“is the stack healthy”检查，
  其他子检查均不能替代它。
- **门禁等级**：阻断发布（YES）。

### `scripts/aegis-cpp-check.ps1`

- **作用**：探测 C++ 网关二进制（gateway binary）是否存在，路径采用多候选探测
  （multiple candidate paths），找到后启动网关并对 `:8200/health` 进行健康检查。
- **失败行为**：探测失败、启动失败、健康检查失败 → 非零退出。
- **门禁等级**：阻断发布（YES）。
- **配套**：见 §1 production 分类下的 `aegis-cpp-check.ps1` / `.sh`。

### `scripts/test_high_concurrency_ingress.ps1`

- **三种运行模式**：
  - `-SkipLive`：仅代码级测试（不连真实网关）。
  - `-UseExistingGateway`：基于已有 fixture 的真实网关测试。
  - `-AutoEnrollFixture`：自动 enroll 一个全新的网关，再跑 5 个 live 测试用例。
- **5 个 live 测试用例**（任一失败 → 阻断发布）：
  1. valid envelope accepted（合法信封被接受）
  2. duplicate nonce rejected（重复 nonce 被拒）
  3. invalid signature rejected（非法签名被拒）
  4. seq regression rejected（序列号回退被拒）
  5. unregistered gateway rejected（未注册网关被拒）
- **门禁等级**：阻断发布（YES）；`-AutoEnrollFixture` 为发布门禁的默认模式。

> ⚠️ **重要澄清**：`test_high_concurrency_ingress.ps1` **不是** 100/500/1000 网关容量压测。
> 它验证的是“带真实 enrolled 网关的签名信封正确性”。真正的容量压测状态为
> **READY_FOR_LOADTEST**（尚未运行），详见
> `docs/verification/release_gate_checklist.md` §4。不要把这里的“高并发 ingress 测试通过”
> 当作容量压测通过的依据。

### `scripts/verify_no_direct_sql.ps1`

- **作用**：AUD-01 的 CI 门禁，扫描 production / verification 路径下的直接 SQL 状态提升
  （direct SQL state-promotion）。允许出现的位置仅限 `scripts/test_only/` 与 `scripts/deprecated/`。
- **门禁等级**：阻断发布（YES）。
- **细节**：见上文 §2 verification 与“AUD-01 收口状态”小节（Tier 1 + Tier 2 双层扫描）。

### Command worker profile 说明

- `cloud-command-worker` 属于 **PLANNED**（AUD-09/10/11），**不在**默认 `docker compose up` 中启动。
- 若需开发期启动：
  ```
  docker compose --profile planned-command up -d cloud-command-worker
  ```
- 详见 `docs/verification/release_gate_checklist.md` §3。
