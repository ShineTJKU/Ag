# AegisTrust V2.9.1 闭环改造 — 工作包拆解规划 v0.2（全图版）

> 状态：PROPOSED v0.2（一次建全图）。WP 精确范围以 WP0 gap-matrix 结果为准，卡 body 引用本节。
> 依据：V2.9.1 主文档（§61 Phase 0-8、§62 Slice A-E、§67.2 状态矩阵、§63 验收矩阵、§67.3 冻结出口）
> 吸收 v24 经验：①一次建全图不挤牙膏 ②CR/治理预批准 ③每 WP 独立审计卡（方案 B）④dev docker 实跑自测 + integrator 独立复现 ⑤supervisor 专职监督

## 总顺序（依赖链，Gate 门禁不可跳过）

```text
WP0 差距审计 → G0
  → WP1 身份底座 → audit-WP1 → G1
  → WP2 信誉合法性 → audit-WP2 → G2
  → WP3 数字钥匙 ∥ WP4 OTA ∥ WP5 V2X → audit-WP3/4/5 → G3
  → WP6 证据/锚定/结算公共化 → audit-WP6 → G4
  → WP7 横向工程 → audit-WP7 → G5
  → G-Final 统一验收
```

## 卡清单（24 张）

| 卡 | 名称 | 角色 | 依赖(parents) | 文档依据 |
|---|---|---|---|---|
| WP0 | AS-IS 差距审计 | auditor | — | §67.2 |
| G0 | 差距审计 Gate | auditor | WP0 | §67.2 |
| WP1 | 公共身份底座 | backend-dev | G0 | §62 Slice A + §5/§6 |
| audit-WP1 | WP1 审计 | auditor | WP1 | 方案 B |
| G1 | 身份底座 Gate | auditor | audit-WP1 | Slice A |
| WP2 | 公共信誉合法性最小闭环 | chain-dev | G1 | §62 Slice B + §9 |
| audit-WP2 | WP2 审计 | auditor | WP2 | 方案 B |
| G2 | 信誉治理 Gate | auditor | audit-WP2 | Slice B |
| WP3 | 数字钥匙最小闭环 | backend-dev | G2 | §62 Slice C + §10-16 |
| audit-WP3 | WP3 审计 | auditor | WP3 | 方案 B |
| WP4 | OTA 在线闭环 | backend-dev | G2 | §62 Slice D + §17-25 |
| audit-WP4 | WP4 审计 | auditor | WP4 | 方案 B |
| WP5 | V2X 最小闭环 | chain-dev | G2 | §62 Slice E + §26-42 |
| audit-WP5 | WP5 审计 | auditor | WP5 | 方案 B |
| G3 | 三业务闭环 Gate | integrator | audit-WP3∥audit-WP4∥audit-WP5 | §63.2-63.4 |
| WP6 | 证据/锚定/结算公共化 | chain-dev | G3 | §43-47 + AuditReconstructionBundle |
| audit-WP6 | WP6 审计 | auditor | WP6 | 方案 B |
| G4 | 证据结算 Gate | auditor | audit-WP6 | §63.5 |
| WP7 | 横向工程补全 | backend-dev | G4 | §68-72 + 附录 S |
| audit-WP7 | WP7 审计 | auditor | WP7 | 方案 B |
| G5 | 横向 Gate | integrator | audit-WP7 | §67.3 冻结出口 1-10 |
| G-Final | 统一验收 | auditor+integrator | G5 | §63 全矩阵 |

## 治理预批准（team-lead 预执行，防 Gate 阻塞）

| 决策点 | 预批准内容 | 记录 |
|---|---|---|
| 迁移号治理 | 延续 ISE-R 链 1..59∪63..67，本改造新迁移 up68+ 由 team-lead 分配并登记 | evidence/v29/governance-preapprovals.md |
| Canonical 冻结流程 | 冻结走 §75/附录 M 流程，首版冻结由 team-lead 批准 | 同上 |
| KERI 适配策略 | KeriKeyStateRef 先按文档 §5.8 实现为状态引用对象（不引入完整 KEL 重放） | 同上 |
| 硬件依赖边界 | HSM/SE/NFC-UWB 为 BLOCKED/PROFILE-DEPENDENT，实现用软件降级方案并标注 | 同上 |
| 合约升级治理 | 按 §72 ContractUpgradeProposal 模式，本改造首轮合约新增走治理记录 | 同上 |

## 测试分工（每卡必含）

- **dev（backend-dev/chain-dev）**：写代码 + 单元/集成测试 + **docker 实跑自测**（更新 docker-compose/配置 → 启动最小验证栈 → 真实 DB/链验证 → stdout 落盘 evidence）；迁移 upNN 必须 real-DB 跑 DDL
- **auditor**：每 WP 完成后独立审计卡（重跑正式测试命令，核对七件套，BLOCKER/MAJOR → 下游不解锁）
- **integrator**：G3/G5/G-Final 独立复现（干净环境重跑）
- 禁止用 Mock/UI 截图替代生产 Evidence；禁止 hermes-verify-* 临时脚本

## 关键纪律（架构级 FAIL 项）

- 区块链不进入数字钥匙/V2X/实时控制关键路径
- AnchorReceipt 禁止只靠 tx_hash（须核对 receipt/block_number/finality）
- VehicleKeyGovernanceRound / CapabilityKeyEpoch 不作为新实现对象
- Evidence/Settlement 角色分离（禁止同平台自证）
- 结论状态语义：PASS/FAIL/BLOCKED/NOT_IMPLEMENTED/NOT_VERIFIED/PARTIAL

## 待 WP0 结果填充

- [ ] 各能力项实际差距 → 调整 WP 范围/ALLOWED PATHS/TEST COMMANDS
- [ ] 可复用资产清单（昨晚 V2.4 提交与 V2.9.1 对象映射）
