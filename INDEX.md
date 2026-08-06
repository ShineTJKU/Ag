# AegisDrive 主目录导航

> 本文件是仓库快速入口枢纽。项目概览看 [README.md](file:///c:/Users/29170/Desktop/AegisDrive/README.md)，
> 完整结构维护看 [docs/PROJECT_STRUCTURE.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/PROJECT_STRUCTURE.md)，
> 验证命令看 [RUNBOOK.md](file:///c:/Users/29170/Desktop/AegisDrive/RUNBOOK.md)。

---

## 一、主目录一览

| 目录 | 用途 | 关键入口 |
|------|------|----------|
| [apps/](file:///c:/Users/29170/Desktop/AegisDrive/apps) | 云端/控制面应用与服务 | 见下方“模块代码入口” |
| [cockpit-runtime/](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime) | 本地座舱、C++ 网关、模拟器运行时 | [gateway-cpp/](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime/gateway-cpp)、[start_aegis_stack.sh](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime/start_aegis_stack.sh) |
| [contracts/](file:///c:/Users/29170/Desktop/AegisDrive/contracts) | Solidity 合约、部署脚本、合约测试 | [hardhat.config.js](file:///c:/Users/29170/Desktop/AegisDrive/contracts/hardhat.config.js)、[run-security-tests.sh](file:///c:/Users/29170/Desktop/AegisDrive/contracts/run-security-tests.sh) |
| [packages/](file:///c:/Users/29170/Desktop/AegisDrive/packages) | 共享库、参考实现、golden-test 源 | [core/](file:///c:/Users/29170/Desktop/AegisDrive/packages/core)、[ota/](file:///c:/Users/29170/Desktop/AegisDrive/packages/ota)、[v2x/](file:///c:/Users/29170/Desktop/AegisDrive/packages/v2x) |
| [configs/](file:///c:/Users/29170/Desktop/AegisDrive/configs) | 环境/链/场景/信号配置模板 | [deployment/](file:///c:/Users/29170/Desktop/AegisDrive/configs/deployment)、[scenarios/](file:///c:/Users/29170/Desktop/AegisDrive/configs/scenarios) |
| [infra/](file:///c:/Users/29170/Desktop/AegisDrive/infra) | Docker / K8s / Besu / nginx 基础设施 | [docker/docker-compose.yml](file:///c:/Users/29170/Desktop/AegisDrive/infra/docker/docker-compose.yml)、[k8s/](file:///c:/Users/29170/Desktop/AegisDrive/infra/k8s) |
| [scripts/](file:///c:/Users/29170/Desktop/AegisDrive/scripts) | 构建/验证/打包/运维脚本 | 见下方“脚本速查” |
| [docs/](file:///c:/Users/29170/Desktop/AegisDrive/docs) | 架构/部署/协议/审计/项目管理文档 | 见下方“文档导航” |
| [hardware/](file:///c:/Users/29170/Desktop/AegisDrive/hardware) | 硬件对接笔记（树莓派/QNX/Linux Edge） | [README.md](file:///c:/Users/29170/Desktop/AegisDrive/hardware/README.md) |
| [artifacts/](file:///c:/Users/29170/Desktop/AegisDrive/artifacts) | 构建产物、运行时状态、截图、报告 | [outputs/](file:///c:/Users/29170/Desktop/AegisDrive/artifacts/outputs)、[reports/](file:///c:/Users/29170/Desktop/AegisDrive/artifacts/reports) |
| [archive/](file:///c:/Users/29170/Desktop/AegisDrive/archive) | 历史快照、备份、release snapshots | [backups/](file:///c:/Users/29170/Desktop/AegisDrive/archive/backups) |
| [references/](file:///c:/Users/29170/Desktop/AegisDrive/references) | 第三方/视觉参考资料（非运行时源码） | [README.md](file:///c:/Users/29170/Desktop/AegisDrive/references/README.md) |
| [aegisdrive_testbench/](file:///c:/Users/29170/Desktop/AegisDrive/aegisdrive_testbench) | 根入口 shim，指向 apps/testbench/ | [__main__.py](file:///c:/Users/29170/Desktop/AegisDrive/aegisdrive_testbench/__main__.py) |

根目录配置文件：[package.json](file:///c:/Users/29170/Desktop/AegisDrive/package.json)（前端 monorepo）、[pyproject.toml](file:///c:/Users/29170/Desktop/AegisDrive/pyproject.toml)（Python）、[pnpm-workspace.yaml](file:///c:/Users/29170/Desktop/AegisDrive/pnpm-workspace.yaml)、[.env.example](file:///c:/Users/29170/Desktop/AegisDrive/.env.example)。

根目录 Python 引导：[sitecustomize.py](file:///c:/Users/29170/Desktop/AegisDrive/sitecustomize.py)（Python 启动时自动加载，把 packages/* 和 apps/testbench 注入 sys.path）、[aegisdrive_testbench/__main__.py](file:///c:/Users/29170/Desktop/AegisDrive/aegisdrive_testbench/__main__.py)（`python -m aegisdrive_testbench` 根入口 shim）。两者均保留原位。

---

## 二、模块代码入口

| 模块 | 路径 | 入口 |
|------|------|------|
| Cloud API (Go) | [apps/cloud-api-go/](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go) | [cmd/cloud-api/main.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/cmd/cloud-api/main.go) |
| Cloud Workers (Go) | [apps/cloud-workers-go/](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go) | cmd/{evidence,anchor,ota,digital-key,v2x,command,telemetry}-worker |
| Console Web (Vue) | [apps/console-web/](file:///c:/Users/29170/Desktop/AegisDrive/apps/console-web) | [src/main.ts](file:///c:/Users/29170/Desktop/AegisDrive/apps/console-web/src/main.ts)、[vite.config.ts](file:///c:/Users/29170/Desktop/AegisDrive/apps/console-web/vite.config.ts) |
| C++ Gateway | [cockpit-runtime/gateway-cpp/](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime/gateway-cpp) | [src/main.cpp](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime/gateway-cpp/src/main.cpp)、[CMakeLists.txt](file:///c:/Users/29170/Desktop/AegisDrive/cockpit-runtime/gateway-cpp/CMakeLists.txt) |
| Vehicle Ingress (Go) | [apps/vehicle-ingress-go/](file:///c:/Users/29170/Desktop/AegisDrive/apps/vehicle-ingress-go) | internal/bus/bus.go |
| Signal Hub | [apps/signal-hub/](file:///c:/Users/29170/Desktop/AegisDrive/apps/signal-hub) | [app/main.py](file:///c:/Users/29170/Desktop/AegisDrive/apps/signal-hub/app/main.py) |
| Vehicle Digital Twin | [apps/vehicle-digital-twin/](file:///c:/Users/29170/Desktop/AegisDrive/apps/vehicle-digital-twin) | [app/main.py](file:///c:/Users/29170/Desktop/AegisDrive/apps/vehicle-digital-twin/app/main.py) |
| Testbench | [apps/testbench/](file:///c:/Users/29170/Desktop/AegisDrive/apps/testbench) | [aegisdrive_testbench/cli.py](file:///c:/Users/29170/Desktop/AegisDrive/apps/testbench/aegisdrive_testbench/cli.py) |
| Solidity 合约 | [contracts/](file:///c:/Users/29170/Desktop/AegisDrive/contracts) | [contracts/](file:///c:/Users/29170/Desktop/AegisDrive/contracts/contracts)（DigitalKeyRegistry / EventAuditLog / V2XTrustRegistry / OtaAccessGrantRegistry） |

---

## 三、文档导航

| 主题 | 入口 |
|------|------|
| 项目结构与放置规范 | [docs/PROJECT_STRUCTURE.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/PROJECT_STRUCTURE.md) |
| **AI Agent 操作规则（第一入口）** | [AGENTS.md](file:///c:/Users/29170/Desktop/AegisDrive/AGENTS.md) |
| **治理层（策略/CR/决策/审计）** | [docs/governance/](file:///c:/Users/29170/Desktop/AegisDrive/docs/governance) |
| **项目基线（受控权威索引）** | [docs/baseline/](file:///c:/Users/29170/Desktop/AegisDrive/docs/baseline) |
| **封闭任务包** | [tasks/](file:///c:/Users/29170/Desktop/AegisDrive/tasks)（authorized / active / blocked / completed） |
| **验收证据** | [evidence/](file:///c:/Users/29170/Desktop/AegisDrive/evidence)（current / archive） |
| 系统架构 | [docs/architecture/system_architecture.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/architecture/system_architecture.md) |
| 协议契约 | [docs/protocols/](file:///c:/Users/29170/Desktop/AegisDrive/docs/protocols)（docker_network / runtime_status 等） |
| 部署 | [docs/deployment/](file:///c:/Users/29170/Desktop/AegisDrive/docs/deployment)（docker / besu_qbft / local / server / troubleshooting） |
| 测试 | [docs/testing/test_plan.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/testing/test_plan.md) |
| 审计/修复报告 | [docs/audit/](file:///c:/Users/29170/Desktop/AegisDrive/docs/audit)（含 [AegisDrive_Batch_Remediation_2026-08-02.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/audit/AegisDrive_Batch_Remediation_2026-08-02.md)） |
| 项目管理 | [docs/project-management/](file:///c:/Users/29170/Desktop/AegisDrive/docs/project-management)（STATUS / ROADMAP / BACKLOG / RISK_REGISTER / DECISION_LOG / PROJECT.yaml / capabilities.yaml） |
| API 参考 | [docs/API_REFERENCE.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/API_REFERENCE.md) |
| 项目手册 | [docs/AegisDrive_Project_Manual.md](file:///c:/Users/29170/Desktop/AegisDrive/docs/AegisDrive_Project_Manual.md) |

---

## 四、脚本速查

正式脚本都在 [scripts/](file:///c:/Users/29170/Desktop/AegisDrive/scripts) 根，按 `aegis-<动作>-<对象>.ps1/.sh` 命名（双平台镜像）。常用：

- 启停：`aegis-up` / `aegis-down` / `aegis-doctor`
- 验收：`aegis-acceptance` / `aegis-quality-gate`
- 打包：`aegis-package` / `make_offline_delivery`
- 链：`aegis-cloud-chain-up/down/check/logs` / `aegis-qbft-final-up/down`
- K8s：`k8s-up` / `k8s-down` / `k8s-check`
- C++：`aegis-cpp-build` / `aegis-cpp-check`
- 公共库：[_aegisdrive_fullstack_common.ps1](file:///c:/Users/29170/Desktop/AegisDrive/scripts/_aegisdrive_fullstack_common.ps1)（被 11 个脚本 dot-source，**非临时脚本，勿删**）

归档子目录（不在脚本根出现，避免主目录混乱）：

| 子目录 | 用途 |
|--------|------|
| [scripts/entrypoints/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/entrypoints) | 用户面启动包装 |
| [scripts/acceptance/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/acceptance) | 验收脚本 |
| [scripts/verification/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/verification) | 可复用/阶段性验证脚本（含密钥扫描、P0/Phase 验证） |
| [scripts/test_only/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/test_only) | TEST_ONLY/DEBUG_ONLY 回归测试（P0 OTA、AES 篡改、证据锚定） |
| [scripts/deprecated/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/deprecated) | 一次性 patch + 探针（已弃用，仅留作回溯） |
| [scripts/validators/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/validators) | 校验器 |
| [scripts/monitoring/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/monitoring) | 监控 |
| [scripts/templates/](file:///c:/Users/29170/Desktop/AegisDrive/scripts/templates) | 模板 |

---

## 五、本轮主目录整理记录（2026-08-02）

### 删除（确认冗余/无用）
- `1.bin`（根目录）—— 与 `archive/backups/root-archive/1.bin` 完全相同（290282 字节，同时间戳），根目录为误放副本
- `ota_signing_debug.log`（根目录）—— 7/9 OTA 签名调试日志，一次性产物
- `scripts/_create_proxy_subset.ps1`、`scripts/_fix_aegisdrive_subset_init.ps1` —— 被 `_fix_subset_final.ps1` 取代的迭代版 patch
- `artifacts/outputs/` 下 8 个 ad-hoc 浏览器测试脚本：`login_test.js`、`login_test_v2.js`、`login_test_v3.js`、`login_test.py`、`bugfix_test.js`、`qa_test_final.js`、`integration_test.js`、`screenshot_dashboard.js` —— 无任何引用、端口混乱（5174/5175/5200）、无复用价值

### 归档（保留但移出主目录）
- `scripts/verification/` ← 8 个：`_scan_frontend_secrets.py`、`_test_secret_scan.py`、`_generate_all_reports.py`、`_phase2_verify.py`、`_test_audit_logs.py`、`_verify_go_final.py`、`_verify_p0_final.ps1`、`_do_docker_package.py`
- `scripts/test_only/` ← 3 个：`_p0_ota_docker_verify.py`、`_test_auth_tag_tamper.py`、`_test_evidence_anchor.py`
- `scripts/deprecated/` ← 9 个：`_fix_state_json.ps1`、`_fix_subset_final.ps1`、`_fix_vehicle_cfg.ps1`、`_fix_vendor_deps.ps1`、`_patch_simulator.ps1`、`_copy_aegisdrive_subset.ps1`、`_check_audit.py`、`_debug_db.py`、`_trigger_ota_install.py`

### 保留原位
- `scripts/_aegisdrive_fullstack_common.ps1` —— 全栈脚本公共函数库，被 11 个生产脚本 dot-source，**不是临时脚本**（下划线前缀名不副实，但改名需同步更新 11 处引用，风险大于收益，保留原名）
- `aegisdrive_testbench/`（根目录）—— sys.path 引导 shim，让 `python -m aegisdrive_testbench` 能从根运行，指向 apps/testbench/

### 清理
- 全仓库 `__pycache__/` 目录（排除 node_modules/vendor/.venv）
