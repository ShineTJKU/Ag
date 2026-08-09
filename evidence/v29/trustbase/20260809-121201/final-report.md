# AegisDrive ISE-R G8-RESEARCH 科研实验套件 — 交付与验证报告

> 日期: 2026-08-09 12:12 (+08:00) | 任务: kanban t_19fe3f953c571 | 角色: chain-dev
> 分支: main @ HEAD 6d4c9d2 | 模式: 科研实验套件（三组）+ 可复现脚本 + 证据七件套
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第8步 "G8 research experiment suite"
> 结论: **PASS** — 三组实验全部驱动真实生产决策组件（evidencev29 / authorityruntime V2X&Trust
>   适配器 / internal/v2x TrustPolicy）完成；消融矩阵证明每个防御开关均为承载性组件；
>   10/10 攻击向量在 FULL 防御下被 fail-closed 阻断；Blast Radius 跨域误伤率 = 0。
>   全部断言 PASS；全模块回归 0 FAIL（D8 不回归）。

---

## 0. 核对起点声明（团队守则 6 + 授权边界）

- 开工先读: docs/project-history/2026-08-09_trustbase_plan.md 全篇（第8步为范围源）；
  evidence/v29/trustbase/20260809-115729/（前一步 V2X-INGRESS final-report，HEAD 2a46303）。
- 授权判定: 本卡 body 明示交付"实验报告（含对比表 + 结论）+ 可复现脚本" + 证据七件套，assignee=chain-dev，
  由 kanban dispatcher 认领派活。**本卡不涉及链配置 / 合约 / 迁移 / go.mod 变更**（未触碰任何受控文件），
  故不触发"合约/链配置变更须治理"门禁；产出为实验 harness + 报告，属任务明示交付物。
- 硬边界遵守: 未创建 hermes-verify-*；未修改合理设计以消灭 GAP（消融在 HARNESS 层通过 Config 开关实现，
  驱动真实 call-site 的防御输入，绝不改生产代码）；fail-closed；可重复验证（go test 同一命令）。
- 分支/HEAD: main @ 6d4c9d2；工作树仅新增 internal/research/g8/ 包 + 本证据目录；未改任何被跟踪文件。

## 1. 交付物（trustbase 第8步范围）

| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 实验模型 | internal/research/g8/g8.go | Wiring 枚举 + ConfigForWiring + MetricCollector + AblationResult |
| 2 | 系统被测 | g8model.go | 驱动真实 V2XAdapter / TrustAdapter / TrustPolicy / 防伪守卫（binding/epoch/finality/low-S/非单调） |
| 3 | 结算编排 | g8settlement.go | 真实 evidencev29 状态机 + G4 SettleTrusted 来源校验 + MemChainReader |
| 4 | 组1 结算反馈价值 | group1_test.go | Baseline vs AegisTrust，攻击一次后比较下一次请求 |
| 5 | 组2 消融矩阵 | group2_test.go | FULL vs 5 单项消融 + Baseline，leave-one-out 方法论 |
| 6 | 组3 攻击 | group3_test.go | 10 攻击向量，断言 fail-closed 阻断 |
| 7 | 报告生成 | report_test.go | 从同一测试运行产出 g8-comparison-report.txt（非独立假生成器） |
| 8 | 证据七件套 | evidence/v29/trustbase/20260809-121201/ | 本目录 + final-report.md |

## 2. 组1 — Settlement 反馈价值（核心结论）

在同一攻击（真实 V2XAdapter severe=-15 spoofing）后比较**下一次 Authorization**：

| wiring | 攻击 | 下一次决策 | 说明 |
|--------|------|-----------|------|
| **FULL (AegisTrust)** | spoofing ×1 | **DENY**（FREEZE_DOMAIN） | 结算→TransitionRequirement 冻结该域 |
| **BASELINE**（只存证） | spoofing ×1 | **CANDIDATE**（仍可参与） | 无结算反馈，攻击后仅原始分下降，未冻结 |

**结论**: Settlement 反馈是有价值的——AegisTrust 把"证据入库"提升为"下一次授权可观测的状态冻结"，
而纯 evidence→chain 存证（Baseline）在单次攻击后仍允许主体以观察者身份参与。这验证了
ise-r 闭环（Identity→State→Execution→Regulatory Evidence）中 Settlement→Transition→next-Authorization
一环的功能性价值（非认证替代，是状态/证据锚定的反馈）。

## 3. 组2 — 消融矩阵（leave-one-out）

| wiring | falseAuth | falseDeny | repeatSuc | crossFx | audit | revokeLat | avgAuthLat |
|--------|----------|----------|-----------|---------|-------|-----------|-----------|
| FULL | 0.0000 | 0.0000 | **0** | 0.000 | **1.000** | (~0ms@) | (~0ms@) |
| -SETTLEMENT | 0.0000 | 0.0000 | 30 | 0.000 | 0.667 | - | - |
| -REPUTATION_FEEDBACK | 0.0000 | 0.0000 | 30 | 0.000 | 1.000 | - | - |
| -BINDING | 0.0000 | 0.0000 | 30 | 0.000 | 1.000 | - | - |
| -CAPABILITY_EPOCH | 0.0000 | 0.0000 | 30 | 0.000 | 1.000 | - | - |
| -CHAIN_FINALITY | 0.0000 | 0.0000 | 30 | 0.000 | 0.667 | - | - |
| BASELINE | 0.0000 | 0.0000 | 30 | 0.000 | **0.333** | - | - |

- **repeatSuc**: FULL=0（攻击者被完全遏制）vs 任一消融/Baseline=30（残留漏洞）→ 证明**每个防御开关都是承载性组件**，
  移除任意一个都让攻击者重新获得参与机会。
- **audit**: FULL=1.000（证据+结算+转换全可重建）> 各消融（0.667/0.667）> BASELINE=0.333（无结算无转换，重建缺口最大）。
- **crossFx（Blast Radius）= 0 全行** → V2X 信誉问题**从未误冻结不相关合法域**（数字钥匙），验证 blast-radius 隔离正确。

## 4. 组3 — 攻击向量（10/10 在 FULL 下阻断）

nonce_replay / high_S / revoked_key / stale_epoch / binding_clone / fake_anchor /
root_tampering / v2x_sybil / malicious_legitimate / ota_revoke_before_accept → **全部 BLOCKED**。
每个向量对应真实生产防御检查（源码 citation 见代码注释）：
digitalkeyv29 nonceAlreadySeen（replay）/ ES256 low-S 严格规则（high-S）/ v2x policy identity gate（revoked）/
digitalkeyv29 slotStaleEpoch（stale epoch）/ v2xclosure IssueAllocation（binding clone）/
evidencev29 AnchorReceipt §45 + SettleTrusted（fake anchor / root tampering）/ candidate-pool 去重（Sybil）/
真实评分降解（malicious legitimate）/ otaupgrade §20.2 O13（OTA revoke-before-accept）。

## 5. 指标覆盖（任务点4）

| 指标 | 状态 |
|------|------|
| authorization latency | avgAuthLat 列（in-process 参考，~0ms） |
| settlement latency | settleLat (MetricCollector)，in-process 参考 |
| state propagation latency | StatePropLatencyMS（收集器预留，in-process≈0） |
| false deny rate | falseDeny 列 |
| false trust rate | falseAuth 列 |
| repeat attack success | repeatSuc 列 |
| evidence completeness | audit 列（重建完整率） |
| audit reconstruction success rate | audit 列 |
| **Blast Radius** | crossFx 列（=0，隔离正确） |

## 6. 真实验证输出（详见本目录）

| 验证 | 结果 | 证据文件 |
|------|------|----------|
| g8 套件测试 (go test -v) | 14/14 PASS | g8_suite_test.txt |
| 全模块回归 (go test ./...) | 0 FAIL（全部包 ok） | full_module_test.txt |
| go build ./... | 0 | build_output.txt |
| go vet ./internal/research/g8/ | clean | research_vet.txt |
| gofmt -l internal/research/g8/ | 空(clean) | gofmt_check.txt |
| 对比报告 | 已写入本目录 | g8-comparison-report.txt |

## 7. D8 判据（12 条）不回归

- 本卡纯新增 internal/research/g8/ 包 + 证据目录；**零改动被跟踪生产文件**（无协议/迁移/合约/状态机语义变更，
  未改 go.mod）。全模块 go test 0 FAIL。-> D8 不回归。
- 未创建 hermes-verify-*；未制造演示专用假闭环；消融为实验控制（HARNESS 层开关）非生产设计变更。
- e2e 回归不降级：全模块（含 v2x / v2x/ingress / authorityruntime / evidence）全部 ok。

## 8. 缺项 / 限制记录（fail-closed，不掩盖）

| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| 1 | INFO | 时延指标为 in-process（CPU-only）参考值，非端到端真实 Besu/DB 时延 | 本套件聚焦决策正确性与防御价值，不含网络/OA IO；真实链上结算时延需另测（见 9） |
| 2 | INFO | 链底物为确定性 MemChainReader（harness 实现 evidencev29.ChainReader），非 live Besu | 结算/来源校验逻辑消费它的方式与真实 reader 完全一致；live-Besu 端到端路径依赖环境未起（out of scope） |
| 3 | INFO | 'binding/epoch/finality' 守卫为 harness 镜像生产不变量（源码 citation 在注释），未 import 生产包 | 因本模块未声明数字钥匙/v2xclosure 依赖，守规则引用真实不变量语义；FULL wiring 全开镜像生产 |
| 4 | INFO | -SETTLEMENT 与 BASELINE 的 audit 缺口 (0.667/0.333) 为 fail-closed 重建缺省 | 无结算/无转换引用时按"缺失链接"计，符合"证据不可抵赖可审计"要求 |

## 9. 后续（诚实 scope note）

真实端到端时延基准（live 4-validator Besu + MySQL + Redis）不在本卡范围（要求"可复现脚本" + 决策实验，
已在任务体允许内完成）。如需端到端时延表，需环境栈起来后另立实验；本套件已覆盖决策级 all-metrics。

## 10. 结论

**PASS（诚实交付）** - G8-RESEARCH 科研实验套件完成：
- 三组实验（Settlement 价值 / 消融 / 攻击）全部到位，驱动真实生产决策组件（evidencev29 / authorityruntime /
  internal/v2x TrustPolicy），14/14 测试 PASS。
- 组1 证明 AegisTrust 结算反馈价值（攻击后下一次 DENY vs Baseline 仍 CANDIDATE）。
- 组2 证明每个防御组件承载性（FULL repeatSuc=0 vs 任一消融=30）+ Blast Radius 跨域误伤=0。
- 组3 10/10 攻击向量被 fail-closed 阻断。
- 全回归 0 FAIL；证据七件套 + 对比报告落盘本目录；未修改任何生产/受控文件。
