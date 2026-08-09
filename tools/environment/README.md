# DEMO-ENV-RESET — demo/dev 环境重置 + seed（可重建、可复现）

对应 `docs/project-history/2026-08-09_trustbase_plan.md` 第 4 步。
任务：AegisTrust V2.9.2 / ISE-R 的一个**可反复重置**的演示/开发环境，
与正式验收(acceptance)环境严格分离。

## 文件

| 文件 | 作用 |
|------|------|
| `reset_demo_environment.ps1` | 全量确定性重置 + seed（默认 DryRun；`-ExecuteFullReset` 才真正破坏） |
| `seed_demo.py` | 最小基础数据 seed（读 `seed/demo/*.json`，走生产 HTTP API） |
| `seed/demo/*.json` | 6 个固定结构 seed 描述文件（只含公开标识，私钥生成于 `runtime/demo-seed/`，不入库） |

## 运行顺序（与规划第 4 步一一对应）

```text
0. 环境分离守卫（acceptance 资产不动）
1. 停止业务写入（停 8 个写状态 worker）
2. 清 Redis stream/pending
3. 重建 demo MySQL schema（drop + recreate）
4. 迁移 1..latest（apps/cloud-api-go cmd/migrate）
5. 检查 Besu chain identity（chain_id + genesis_hash == manifest）
6. 校验 contract manifest（eth_getCode != empty + runtime_code_hash）
7. seed 最小基础数据（seed/demo -> 生产 API）
8. 启动 workers
9. health check
   输出 DEMO_READY / DEMO_FAILED
```

## 使用

```powershell
# 只读演练（默认，不破坏任何数据）
powershell -File tools/environment/reset_demo_environment.ps1

# 真正重置 + seed（会删 demo DB schema 并重建 + 迁移 + seed）
powershell -File tools/environment/reset_demo_environment.ps1 -ExecuteFullReset

# 单独跑 seed
python tools/environment/seed_demo.py
```

## 硬边界

- **不在本工具内伪造闭环**：OTA/digital-key/V2X 业务场景产物由
  `tools/e2e_*.py`（D8 判据 12 条）在 DEMO_READY 后走真实生产路径生成，
  seed 只建立最小基础数据（admin + 演示车辆）。
- **数据模型/迁移语义不变更**：本工具只“重建 + 重放既有迁移链 + seed”，
  不加新迁移、不改 schema。若需新增迁移号，走治理决策（up60-62 预留不可占）。
- **私钥不入库**：seed/demo 只含公开标识；网关 P-256 临时 keypair 生成在
  `runtime/demo-seed/`（.gitignore 已忽略 `*.key`/`*.pem`/`runtime/`）。

## 迁移前置条件（真实 DB 已验证）

迁移链（up1..up79）的 `up22_seed_admin_user_and_default_data` 需要环境变量
`AEGIS_BOOTSTRAP_ADMIN_PASSWORD` 才能 seed 管理员（up68-75 集成测试不自设该
变量，up76-79 自设）。reset 工具的 migrate 步已从 env 文件读取并注入该变量。
手工执行时：

```powershell
$env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD = 'AegisDrive@123456'   # 与 env 文件一致
go run ./cmd/migrate
```
