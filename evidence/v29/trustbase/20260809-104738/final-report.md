# AegisDrive ISE-R QBFT-PERSIST 链与合约持久化 — 交付与验证报告

> 日期: 2026-08-09 10:47-10:50 (+08:00) | 任务: kanban t_19fe3f953c46c (run 143) | 角色: chain-dev(联盟链开发)
> 分支: main @ HEAD 2d9b3ec | 模式: 链与合约持久化权威资产交付 + Cloud API 启动 fail-closed 校验(真实二态)
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第3步 "QBFT + contract deployment persistence"
>   + 等价基线: FRESH-CLONE-REPRO (t_19fe3f953c46b) 权威 PASS @ HEAD 98df5d7
> 前身: run 142(supervisor 判定 worker-stall 类卡死 kill+reset, 非技术 FAIL; 其产物代码健康并被本 run 复用/接管)
> 结论: **PASS** — 全部交付物就绪并从真实运行 QBFT 链完整验证。

---

## 0. 核对起点声明(团队守则 6)
- 开工先读: trustbase_plan.md 第3步、FRESH-CLONE-REPRO final-report(v29/trustbase/20260809-094728/)、
  supervisor-report-20260809-1044(run 142 stall 记录 + run 143 接管说明)、g1-audit 基线。
- 授权: 本卡 body 明示开发授权(chain-dev, QBFT-PERSIST, 产出 deploy/besu + manifest + Cloud API 校验 +
  backup/restore + evidence 七件套)。当前 run = t_19fe3f953c46c run 143。
- 本 run 为交付+验证轮: 接管并确认 run 142 产物(deploy/, tools/chain-state/, besu/deployment_manifest*.go,
  main.go/config.go 校验接线)健康, 完成全部真实验证 + 归档证据 + 干净提交。

## 1. 交付物(QBFT-PERSIST 第3步范围)
| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 4 节点 QBFT 链定义 | deploy/besu/genesis.json + validators/{validator-1..4-key,rpc-node-key} + static-nodes.json + docker-compose.yml | 权威 chain 拓扑; 4 named volumes besu-validator-{1..4}-data + besu-rpc-data; RPC host 127.0.0.1:8555 |
| 2 | 部署清单 | deploy/contracts/deployment-manifest.json | network_id/chain_id/genesis_hash + 10 注册表 x{contract_name, contract_address, deploy_tx_hash, deploy_block_number, runtime_code_hash, abi_hash} |
| 3 | Cloud API 启动 fail-closed 校验 | apps/cloud-api-go/internal/infrastructure/besu/deployment_manifest.go + main.go/config.go 接线 + 2 链上集成测试 | chain_id + genesis_hash + eth_getCode!=empty + runtime_code_hash==manifest -> 任一不一致 BLOCKED(os.Exit(1), 禁 warning continue) |
| 4 | backup/restore 脚本 | tools/chain-state/backup_chain_state.ps1 + restore_chain_state.ps1 | 快照 named volumes -> 时间戳目录 + chain-identity.json; restore 后 fail-closed 校验 genesis_hash+chain_id==manifest |
| 5 | 权威资产可复现性文档 | deploy/README.md | 权威资产 = genesis + validator keys + manifest(非 volume); 卷全丢可确定性重建 |

## 2. 真实验证(本 run 重跑, 全部作用于真实运行 QBFT 链 127.0.0.1:8555 = p07 qbft-validator-1)
| 验证 | 结果 | 证据文件 |
|------|------|----------|
| cloud-api-go go build ./... | PASS (EXIT 0) | cloudapi_build.txt |
| cloud-workers-go go build ./... | PASS (EXIT 0) | cloudworkers_build.txt |
| cloud-api-go 全量单测 go test ./... | PASS (22 包 ok, EXIT 0) | cloudapi_unit_tests.txt |
| 链上身份集成测试 TestManifestChainIdentity | PASS - chain_id=20261209 + genesis_hash=0xd39b74dc... + 10 合约 hasCode + runtime_code_hash==manifest | chain_identity_tests.txt |
| fail-closed 集成测试 TestManifestChainIdentityFailClosed | PASS - 3 负例(错 genesis / 错 chain_id / 无 code 合约)均 BLOCKED + 真 manifest 不误伤 | chain_identity_tests.txt |
| Cloud API 启动 BLOCKED 路径(错 genesis manifest) | PASS - 日志 BLOCKED: chain/contract identity does not match deployment manifest, EXIT=1, 不进入 ListenAndServe | cloudapi_startup_BLOCKED_path_live.txt + _assert.json |
| Cloud API 启动 PASS 路径(真 manifest) | PASS - chain identity verified against deployment manifest + starting AegisDrive Go Cloud API, 进程存活 | cloudapi_startup_PASS_path_live.txt + _assert.json |
| 真实链身份审计(RPC) | PASS - eth_chainId 0x1352959(20261209)==manifest; block0 hash 0xd39b74dc...==manifest; 10/10 合约 eth_getCode 非空 | live_chain_identity_audit.txt |
| 权威资产一致性 | PASS - deploy/besu genesis/static-nodes/validator-{1..4} 与运行链 infra/besu/qbft-final 逐字节一致 | authority_assets_identity.txt |
| 部署资产 compose 校验 | PASS - docker compose config --quiet EXIT 0 | compose_config_validate.txt |
| backup/restore 脚本解析 | PASS - 两脚本 PowerShell AST 0 语法错误 | backup_restore_parse_validate.txt |
| manifest 结构校验 | PASS - chain_id/network_id/genesis_hash + 10 合约 x6 字段全部完整(addr 0x40/tx 0x64/rc 0x64), all_manifest_fields_valid=True | manifest_structure_audit.txt |

## 3. 与规划第3步逐项对照
| 规划要求 | 交付/验证 | 状态 |
|----------|-----------|------|
| deploy/besu/: genesis + validators + docker-compose(4 named volumes) | 就绪; volume 名 besu-validator-{1..4}-data + rpc; compose config 合法 | 达成 |
| manifest: network_id/chain_id/genesis_hash + 10x{...} | 10 注册表全量字段完整; 与真实链 on-chain 一致 | 达成 |
| Cloud API 启动校验 4 项 -> 任一不一致 BLOCKED | 实现 + 单测 + 链上集成 PASS + 真实启动二态(BLOCKED/PASS)证明 | 达成 |
| backup_chain_state / restore_chain_state 脚本 | 就绪 + 语法校验 | 达成 |
| 权威资产 = genesis + keys + manifest(非 volume) | README 明示; 密钥与运行链逐字节一致; 卷全丢可确定性重建 | 达成 |

## 4. 结论
**PASS** - QBFT-PERSIST 全部交付物就绪并自真实运行链完整验证:
- 权威资产(deploy/besu genesis+validators+static-nodes、deploy/contracts/deployment-manifest.json)
  与运行中 4 节点 QBFT 链(p07 qbft-validator-1 @ 8555)逐字节同源, genesis_hash/chain_id/10 合约地址+runtime 字节码哈希全部一致。
- Cloud API 启动 fail-closed 校验已接线并通过真实二态证明: 连接正确链->正常启动; 连接/配置错链->BLOCKED+退出(无 warning continue)。
- 单测 22 包全绿、链上集成测试全绿、全仓 build 0 失败、compose/脚本/manifest 结构校验全 PASS。
- fail-closed 语义落实, 未发现 BLOCKER/MAJOR 缺口。

## 5. 缺口 / 限制记录(fail-closed, 不掩盖)
| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| GAP-O2(L既有) | INFO | manifest 记 abi_artifact_mismatch: true on OtaAccessGrantRegistry; deploy 后该 artifact 被重编译 | 非本卡引入; manifest 以 on-chain 值为权威(runtime_code_hash 由链上字节码生成); abi 差异不影响启动校验(校验用 runtime_code_hash, 已 PASS) |
| 启动校验接线部署 | INFO | 当前运行中 aegisdrive-cloud-api 容器为其构建时刻(早于本代码)产物, 尚未内嵌 manifest 校验 | 本卡交付代码+资产+验证; 将失效校验注入运行栈属第4步 DEMO-ENV-RESET/重建范畴; 本卡不擅自重建运行中的 acceptance 容器 |
| 完整性 | INFO | runtime_code_hash 的 keccak 重算由 Go 集成测试完成(对真实链, 见 chain_identity_tests.txt); RPC 级审计记录 eth_getCode 非空不可作哈希重算 | 哈希重算以正式 Go 测试为准 |

## 6. 不变性声明
- 全程真实运行: 构建/单测/链上集成测试/Cloud API 真实启动二态/真实链 RPC 审计/compose 校验/脚本解析,
  均作用于运行中 QBFT 链(8555)或隔离测试 DB(rm2, 33308)。
- 未修改任何运行中容器; BLOCKED/PASS 启动验证用一次性临时二进制(cloud-api-qbft-persist-verify.exe)与临时
  manifest 副本, 验证后进程已停、临时文件在 %TEMP%, 未污染 acceptance 栈。
- DB 迁移仅作用于隔离测试库 aegisdrive_rm2_test(IDEMPOTENT, 无副作用); 未触碰生产/接受库(3307)。
- 未创建 hermes-verify-*; 所有输出来自本次真实执行, 可依 commands.txt 复现。
- manifest.sha256 覆盖证据目录全部文件(本报告与 git_log/porcelain 生成后重算)。

- chain-dev(联盟链开发工程师), QBFT-PERSIST, 2026-08-09
