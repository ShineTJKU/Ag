# G1-WORKTREE-HYGIENE 脏工作树治理 — final-report

- 任务: t_19fe3f953c169 G1-WORKTREE-HYGIENE（backend-dev）
- 治理依据: docs/project-history/2026-08-09_trustbase_plan.md 第1步
- 完成时间: 2026-08-09 09:05Z
- 起点 HEAD: 6f85e1fd；终点 HEAD: 7b78419e（+6 提交）

## 治理结果：从 9625 行脏工作树 → git status --porcelain 空

起点工作树 = 9337 删除 + 134 修改 + 154 未跟踪。按 KEEP/RESTORE/GENERATED/HISTORICAL-LEGACY 四类收口。

### 提交清单（6 commits，一个工程意图一个提交）
| 提交 | 类型 | 内容 |
|---|---|---|
| 632c54b | feat(auth) HYGIENE-AUTH | 认证/协议/evidence 硬化 57 文件 +6011/-496（gateway_signature PoP 全生命周期门禁、protocol signature/merkle/evidence-hash、raw/ingest_worker、verify-onchain-merkle 工具、vendor trust/canonical/otaupgrade、raw_signature+security_regression） |
| fc8c25c | chore(g1) HYGIENE-LEGACY | 隔离 _release_snapshot（6188 文件 虚路径>260 破坏 Windows fresh clone）+ .gitignore |
| 1c4a7a6 | feat(config) HYGIENE-CONFIG | console-web 前端重构、configs/infra/docker、docs/protocols、scripts、evidence/v29、pnpm-lock、.gitignore 81 文件 |
| 8139bb3 | feat(console,ingress,infra) HYGIENE-NEW | console 新窗口/组件、ingress attack test、infra chain-init、scripts/entrypoints+verification、tools、uv.lock 60 文件 |
| 5a03841 | docs(g1) HYGIENE-DOCS-EVIDENCE | docs/project-history+audit+reports+deliverables、evidence/v29+current 499 文件 |
| 7b78419 | chore(g1) HYGIENE-GENERATED | untrack 实时看板 index.html（持续 churn）+ 最终 GENERATED gitignore 规则 |

### 分类明细
- **KEEP（漏提交实现）**: cloud auth/protocol/evidence Go、console-web Vue/TS、contracts/infra/config、scripts/tools、docs/project-history、evidence → 已提交
- **RESTORE**: 9337 删除全恢复至 HEAD（apps/gateway-cpp、qt-cockpit、vehicle-simulator、AegisDrive_UI_References、.trae、.tmp、outputs、reports、根级 md/script 等）；configs/env/platform.qbft.local.env（*.env 禁止提交）、docker-compose.qbft-final.yml（build context 回归）
- **GENERATED（gitignore）**: cockpit-runtime/、artifacts/、contracts/artifacts/、创新性研究/、references/、design/、reports/screenshots/、.hermes/、archive/release-snapshots、backups、WP9 run logs、evidence/v29/dashboard/index.html
- **HISTORICAL-LEGACY（隔离出主线）**: _release_snapshot/（RC1/RC2 源码导出副本，路径超 MAX_PATH 破坏 fresh clone）

### 验收四条件
| # | 条件 | 结果 | 证据 |
|---|---|---|---|
| 1 | git status --porcelain 空 | PASS | final_porcelain.txt = 0 行 |
| 2 | fresh clone 可构建 | PASS | fresh clone(7b78419) EXIT=0 porcelain=0；cloud-api/workers go build=0 + go test=0 FAIL |
| 3 | P0 canonical E2E 通过 | PASS | tools/e2e_no_vehicle_test.py PASS=19 FAIL=0（p0_e2e_no_vehicle.txt） |
| 4 | 无"测试依赖未提交文件" | PASS | fresh clone 零未跟踪文件可构建可测 |

### 真实缺陷 / fail-closed 记录
- e2e_ota_chain_test.py PASS=15 FAIL=1（step7 grant block=None）：E2E 工具 BESU=:8545 指向旧 aegisdrive-besu-rpc 网络，而 cloud-api CHAIN_RPC_URL=qbft-validator-1:8545（QBFT 网 :8555）；两端点不匹配 = 既有环境/工具差异，非 G1 引入。canonical P0 E2E(e2e_no_vehicle_test) 全绿。
- migration 集成测试首次缺 AEGIS_BOOTSTRAP_ADMIN_PASSWORD 致 up22 断言失败（env-config）；设置后 up1..up79 全套通过。

### 安全治理
- 未提交任何 *.env（platform.qbft.local.env 已 RESTORE）；ANCHOR_SIGNER_PRIVATE_KEY 等 demo/local 凭据已在 HEAD 历史（既有，超 G1 范围，已 flag）
- AegisDrive@123456 为 live 栈一致使用的 demo admin（e2e 与 migration 验证其正确）
- 未修改 docs/baseline、docs/governance/policies、evidence/archive、tasks/completed

### 交付物
本目录七件套：final-report / commands / environment / freeze_porcelain / deleted_paths / decisions / manifest.sha256 + 各验证输出（p0_e2e_no_vehicle.txt、fresh_clone_build_test.txt、migration_real_db_test.txt、git_log、head_toplevel）
