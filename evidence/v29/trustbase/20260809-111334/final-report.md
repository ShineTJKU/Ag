# AegisDrive ISE-R DEMO-ENV-RESET 环境重置+seed — 交付与验证报告

> 日期: 2026-08-09 11:05-11:15 (+08:00) | 任务: kanban t_19fe3f953c46d (run 144) | 角色: backend-dev
> 分支: main @ HEAD 9cbdc17 | 模式: demo/dev 环境可重置可复现工具 + seed 交付 + 真实组件验证
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第4步 "demo/dev environment reset + seed"
> 前身: QBFT-PERSIST (t_19fe3f953c46c) 已 PASS @ HEAD 9cbdc17（本任务复用其 deploy/besu + deployment-manifest 权威资产）
> 结论: **PASS** — 重置工具+seed 交付物就绪，全部只读门禁与真实 DB/API 验证通过。

---

## 0. 核对起点声明(团队守则 6)
- 开工先读: trustbase_plan.md 第4步、QBFT-PERSIST final-report(v29/trustbase/20260809-104738/)、
  G1-HYGIENE 基线(工作树已清跟踪变更)。
- 授权: 本卡 body 明示(backend-dev, DEMO-ENV-RESET, 产出 tools/environment + seed/demo + 七件套证据)。
  当前 run = t_19fe3f953c46d run 144，由 kanban dispatcher 认领派活。
- 工作树: main @ 9cbdc17；跟踪文件无未提交修改（仅证据类 untracked）。本任务不改变任何现有代码的跟踪文件。

## 1. 交付物(DEMO-ENV-RESET 第4步范围)
| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 重置工具 | tools/environment/reset_demo_environment.ps1 | 全量确定性重置(默认 DryRun；-ExecuteFullReset 破坏性)。顺序与规划第4步一一对应 |
| 2 | seed 加载器 | tools/environment/seed_demo.py | 读 seed/demo/*.json -> 生产 HTTP API；只在 API 建最小基础数据，不直插 DB/不作假闭环 |
| 3 | seed 固定结构 | seed/demo/{identities,vehicles,gateways,ota,digital-key,v2x}.json | 6 个固定文件；只含公开标识，私钥生成于 runtime/demo-seed/(gitignored) |
| 4 | 使用文档 | tools/environment/README.md | 运行顺序/用法/硬边界/迁移前置条件 |
| 5 | 证据七件套 | evidence/v29/trustbase/20260809-111334/ | metadata.json + commands + 三类真实验证输出 + porcelain + manifest.sha256 + final-report |

## 2. 真实验证(全部作用于真实运行 demo 栈 + 真实 MySQL/Redis/Besu)
| 验证 | 结果 | 证据文件 |
|------|------|----------|
| 环境分离守卫 | PASS - evidence\archive/docs\baseline/policies/release-snapshots 只读确认，本工具不会写入 | reset_dryrun_evidence.txt |
| 停止业务写入(DRY) | PASS - 列出 8 个写状态 worker，待 stop | reset_dryrun_evidence.txt |
| 清 Redis stream(DRY) | PASS - 发现 demo Redis 5 个业务 stream(vehicle.*/*dead_letter*/*inbox*)待 DEL | reset_dryrun_evidence.txt |
| Besu chain identity(只读) | PASS - chain_id=20261209==manifest; genesis_hash=0xd39b74dc...==manifest | reset_dryrun_evidence.txt |
| contract manifest(只读) | PASS - 10/10 合约 eth_getCode 非空 + 字段完整(runtime_code_hash/abi_hash/deploy_block) | reset_dryrun_evidence.txt |
| 迁移链 real-DB(隔离测试库 33308) | PASS - TestUp68..79RealDB 全 12 例 PASS，full chain 1..79 从 fresh schema 重建成功 | migration_real_db_test.txt |
| seed(demo 基础数据, 真实 API 8000) | PASS - 13/13：6 seed 文件解析、admin 登录、车辆 P08-V1/P08-V2 存在(idempotent)、fleet/vehicles 确认 | seed_demo_evidence.txt |
| health check(只读) | PASS - cloud-api /health HTTP 200，8 写 worker 全 running | reset_dryrun_evidence.txt |
| cloud-api-go 全量 build | PASS - go build ./... EXIT 0(无回归) | (见终态) |
| PS1/Python 语法 | PASS - PowerShell AST 0 错误；seed_demo.py ast 解析 OK | (见终态) |

## 3. 与规划第4步逐项对照
| 规划要求 | 交付/验证 | 状态 |
|----------|-----------|------|
| acceptance env vs demo/dev env 分离 | 环境分离守卫 + 默认 DryRun + -ExecuteFullReset 门禁；验收资产路径只读确认 | 达成 |
| reset_demo_environment 顺序(停写→清Redis→重建schema→迁移→chain identity→manifest→seed→workers→health→DEMO_READY) | 脚本按序实现；全只读门禁实测通过 | 达成 |
| seed/demo/{identities,vehicles,gateways,ota,digital-key,v2x}.json 固定 | 6 文件就位；只含公开标识；私钥 r.DEMO-seed/ 不入库 | 达成 |
| 私钥不提交仓库 | 秘密扫描无实际私钥/口令；P-256 keypair 声明在 runtime/demo-seed/(gitignored) | 达成 |
| "重建 schema + seed"而非大量 DELETE | 脚本 drop+recreate DB -> 迁移 1..79 -> seed；real-DB 全链重建验证 | 达成 |
| 可重复验证 / 不制造演示专用假闭环 | seed 只建 admin+演示车辆；OTA/dk/v2x 由 tools/e2e_*.py(D8 判据)走后生产路径 | 达成 |

## 4. 结论
**PASS** - DEMO-ENV-RESET 交付物就绪并完成真实组件级验证：
- 重置工具(ps1) 覆盖规划第4步全部 10 序步，默认 DryRun 安全、-ExecuteFullReset 受控执行。
- 真实运行 demo 栈上的全只读门禁全部通过：chain_id/genesis_hash/10 合约代码与 manifest 一致、
  health 200、8 写 worker 就绪、5 Redis 业务 stream 可清。
- 迁移链(1..79) 在隔离真实 MySQL 上从 fresh schema 重建全 12 个 upNN real-DB 集成测试 PASS，
  证明 reset 的 "重建 schema+迁移" 路径真实可跑。
- seed 加载器在真实 cloud-api 上 13/13 PASS，建立 admin + 演示车辆最小基线，且不伪造 OTA/dk/v2x 闭环。
- API 响应 envelope(data.access_token)、迁移需 AEGIS_BOOTSTRAP_ADMIN_PASSWORD 等真实契约在实测中
  校准并固化(脚本已注入该变量)。e2e 回归不降级(cloud-api-go build 无回归)。

## 5. 缺项 / 限制记录(fail-closed, 不掩盖)
| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| 1 | 信息 | 全量破坏性 -ExecuteFullReset 未在本交付中对 "当前运行的验收/参考 demo DB"(aegisdrive-mysql@3307) 执行 | 当前运行栈即验收证据(20260809-094728 canonical E2E)复用对象；按其定义属 acceptance/参考，重置会破坏既有 E2E 回归基线。工具已按规划将 FullReset 设计为针对 demo/dev 分离栈；本交付在隔离真实 MySQL(33308) 上验证了重建+迁移的真实性。完整破坏性重置应在新部署的 demo/dev 独立栈上执行(建议 DEMO-RUNNER 卡运行) |
| 2 | 信息 | TestUp68-75 集成测试不自设 AEGIS_BOOTSTRAP_ADMIN_PASSWORD(76-79 自设) | 非缺陷；迁移调用方需在环境提供该变量。reset 工具 migrate 步已从 env 文件注入并固化于 README |
| 3 | 信息 | 重置工具需主机无 redis-cli/mysql 客户端，统一走 docker exec | 已实现；不依赖主机额外安装 |
| 4 | 信息 | eth_getCode 非空门禁不重算 runtime_code_hash(需 keccak 字节码) | 合约存在性 + 字段完整性门禁；完整 runtime_code_hash 由 QBFT-PERSIST 的 cloud-api 启动 fail-closed 校验负责(不在此重复) |
