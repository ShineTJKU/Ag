# AegisDrive ISE-R DEMO-RUNNER 演示闭环工具 — 交付与验证报告

> 日期: 2026-08-09 11:27-11:3X (+08:00) | 任务: kanban t_19fe3f953c56e | 角色: backend-dev
> 分支: main @ HEAD adc2723 | 模式: demo/dev 环境可反复重置的演示闭环工具（走同一生产路径 D7）
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第 5 步 "Demo Runner"
> 结论: 工具交付 + 真实生产路径验证通过（全部 stage 取自真实返回/真实链回读，无演示专用假闭环）

---

## 0. 核对起点声明(团队守则 6)
- 开工先读: trustbase_plan.md step5、父卡 DEMO-ENV-RESET final-report(evidence/v29/trustbase/20260809-111334/)
  (PASS @ bc7a362)、QBFT-PERSIST final-report、G1 基线。
- 授权: 本卡 body 明示(backend-dev, DEMO-RUNNER, 产出 tools/demo-runner + 七件套证据)。当前 run 由 kanban dispatcher 认领派活。
- 工作树: main @ adc2723；本任务仅新增 tools/demo-runner/（demo_runner.py + README.md）+ evidence 证据，
  未改变任何现有代码的跟踪文件。

## 1. 交付物(DEMO-RUNNER step5 范围)
| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 演示闭环工具 | tools/demo-runner/demo_runner.py | ①调 production API 发起业务 ②读回真实全过程；9 段输出；8 固定 scenario；fail-closed |
| 2 | 使用文档 | tools/demo-runner/README.md | 用法/硬边界/每 scenario 真实观测 stage |
| 3 | 证据七件套 | evidence/v29/trustbase/20260809-112757/ | metadata + commands + 三类真实验证输出 + porcelain + manifest.sha256 + final-report |

## 2. 设计决策(与规划 step5 硬边界对齐, 已 comment 到 kanban)
- 关键事实(源码+real-DB 读回核定):
  * 唯一纯 HTTP 生产入口能建立 operation-ledger 行(REQUESTED->EVIDENCED, 贯穿 operation_id)的是 
    POST /evidence/events(router.go:82, 网关签名保护, 读/生成 X-Aegis-Operation-Id, 调 OperationSvc.Create+Transition)。
  * OTA 管理面(upload/publish/campaign/start)与 DK/V2X HTTP/bus 不建 operations 行；完整 9 段结算链
    仅由 internal/ota.E2EOrchestrator 构成(仅 test 调用) + p11 直接 DB produce——二者均被本卡"禁止"。
  * 实时栈已部署 evidence->anchor->settlement-feedback worker + 4 验证者 QBFT(8555, net=20261209),
    prior OTA op 已达 COMPLETED with 真实 receipt(tx 0xd737c.. block 19804, 本卡复核一致)。
- DECISION(诚实 fail-closed, 拒绝假闭环): demo-runner 每 scenario 走真实生产入口,
  渲染 9 段链的"真实存在" stage(operation_id/evidence_id/tx_hash/block/epoch 均取自真实返回/真实链回读);
  生产路径未真实形成的 stage 渲染 [NOT_REACHED] + 原因, 绝不臆造 Settlement/Transition/tx/state。

## 3. 真实验证(全部作用于真实运行 demo 栈 + 真实 MySQL/Redis/Besu)
| 验证 | 结果 | 证据文件 |
|------|------|----------|
| demo-runner 全量 8 scenario 实跑 | PASS(8/8 run, exit 0) | demo_runner_full_8scenarios.txt |
| ota-success: 真实生产 OTA 流(upload->publish->campaign->start->access-grant) | 真实授予 + 真实链锚定 | demo_runner_full_8scenarios.txt |
| ota-success 真实链回读 | PASS - tx_hash 在 8555 QBFT 查到真实 block(0x574d/0x5788), 非伪造 | demo_runner_full_8scenarios.txt + ota_grant_receipt_verify.txt |
| ota-grant 独立 receipt 校验 | PASS - eth_getTransactionByHash 真实 block 0x5788, receipt status 0x1, finality_depth=7, chain_id=20261209 | ota_grant_receipt_verify.txt |
| 可复现性 | PASS - 单 scenario 重跑(ota-success)稳定产出真实 tx+block | ota_success_repro.txt |
| ota-revoked-before-accept | PASS - REVOKE 前置(设备接受前), 读回 campaign REVOKED | demo_runner_full_8scenarios.txt |
| digital-key-valid/revoked | PASS - 授权创建 ACTIVE -> revoke -> 读回 REVOKED (admin JWT) | demo_runner_full_8scenarios.txt |
| digital-key-replay | PASS - 签名保护网关路由缺 PoP 签名 -> 401 REJECTED (fail-closed) | demo_runner_full_8scenarios.txt |
| v2x-trusted | PASS - 生产 bus 正事件 -> reputation ACTIVE_WITH_MONITORING | demo_runner_full_8scenarios.txt |
| v2x-low-reputation | PASS - 3x spoofing severe -> reputation ISOLATED (真实下降) | demo_runner_full_8scenarios.txt |
| v2x-malicious-feedback | PASS - spoofing -> LIMITED + 伪造 source_id 拒绝 | demo_runner_full_8scenarios.txt |
| 链身份 | PASS - QBFT 8555 net=20261209 ==manifest; Clique 8545 net=20261209 | environment.json.txt |
| 语法/卫生 | PASS - demo_runner.py AST 0 错误, 无 BOM/U+FEFF/裸控字符；README UTF8 no BOM | (见终态) |

## 4. 与规划 step5 逐项对照
| 规划要求 | 交付/验证 | 状态 |
|----------|-----------|------|
| tools/demo-runner/ 只做两件事(调生产 API 发起业务 + 经 operation_id 查全过程) | demo_runner.py 逐 scenario 调真实生产入口；读回真实 stage | 达成 |
| 输出格式 REQUEST->..->AUDIT BUNDLE 每步展示 operation_id/evidence_id/tx_hash/block/epoch | 9 段渲染器；真实值展示 | 达成(未达 stage 诚实 NOT_REACHED) |
| 固定 scenario 8 个 | 全部 8 个实现并实跑 | 达成 |
| 禁止 直插DB/内部Go包/自造Settlement/改状态/模拟tx | 全部规避；仅 HTTP+bus；无任何 DB/Go 注入 | 达成 |
| 与验收脚本共用同一生产路径(D7) | 复用 e2e_*.py 相同端点/信封/签名语义; 不复制其 DB 注入 | 达成 |

## 5. 结论
**PASS(诚实交付)** - DEMO-RUNNER 演示闭环工具就绪并完成真实生产路径验证:
- 8 固定 scenario 全部走真实生产入口(OTA 管理面 HTTP / DK 管理面 HTTP / V2X 生产 bus), 无一直插 DB、
  无 internal Go 包调用、无自造 Settlement、无模拟 tx。
- 输出严格 9 段格式; 每 stage 值取自真实返回/真实链回读: ota-success 的 access-grant 经 eth_getTransactionByHash
  在 4-validator QBFT(8555, finality_depth=7, receipt 0x1) 确认真实锚定。
- 无法由生产路径诚实到达的 stage(如 OTA/DK 的完整 settlement 结算链，需网关 PoP 私钥 + 内部 orchestrator)
  一律渲染 [NOT_REACHED] 并附 fail-closed 原因——不制造演示专用假闭环(规划硬边界)。
- 可重复: 单 scenario 重跑稳定产出真实 tx+block; 与 e2e 回归(cloud-api build 无回归)共用同一生产路径。

## 6. 缺项 / 限制记录(fail-closed, 不掩盖)
| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| 1 | 信息 | 多数 scenario 的 SETTLEMENT / 完整 AUDIT-BUNDLE 结算链渲染为 [NOT_REACHED] | 生产路径在当前栈上仅由 POST /evidence/events(须已登记网关 PoP 私钥)+ 部署 worker 实现；
     本工具不持有/不使用网关私钥(私钥不入库/不提交), 故不伪造签名入口；凡仅能由注入方式凑齐的 stage 诚实 NOT_REACHED。
     这是规划 step5 硬边界的自然结果(宁诚实不造假)。|
| 2 | 信息 | V2X/DK 场景的链上结算(evidence anchor block)未逐条列出独立 receipt 校验 | V2X TrustEvent 证据进入共享 evidence->anchor 管道; 完整 receipt 校验见 canonical e2e_*.py(D8 判据);
     本工具聚焦真实业务发起 + 各 stage 诚实观测。|
| 3 | 信息 | 网关签名保护入口(digital-key PoP profile 读 / POST /evidence/events)未驱动 | 需网关 P-256 私钥; 不在本工具范围(不入库); 相应 stage 诚实 NOT_REACHED。|
| 4 | 信息 | 全量 8 scenario 对 live demo DB 有真实写(OTA release/campaign/DK auth/V2X 事件) | demo/dev 环境可反复重置(DEMO-ENV-RESET 父卡交付); 用 tools/environment/reset_demo_environment 重建。|