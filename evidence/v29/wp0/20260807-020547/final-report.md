# WP0 AS-IS 差距审计 —— 最终报告（AegisDrive → AegisTrust V2.9.1）

> 角色：auditor | 模式：只读（未修改任何代码/文档）
> 仓库：C:\Users\29170\Desktop\AegisDrive（branch=main，HEAD=b780f26d6bafcf9413e968ae1021d8c60418d52a）
> 授权：任务卡 t_0a2857df（WP0 V2.9.1 AS-IS 差距审计，只读）
> 产物：本报告 + gap-matrix.md + 七件套（evidence\v29\wp0\20260807-020547\）

---

## 0. 核对起点声明

- 依据 SOP aegistrust-v29-remodel §4（WP0 差距审计）与 §3（状态语义）、§8（禁止事项）。
- 权威目标文档：C:\Users\29170\Desktop\AegisTrust 连续控制、多域权能、可信操作结算与区块链审计三业务闭环开发基线.md（264,599 字节）；对照矩阵位于 §67.2（行 6936-6958）。
- 已核对仓库边界：branch=main，HEAD=b780f26，与任务卡声明一致。
- 授权状态：本卡仅只读审计，禁止实现性编码。审计中未执行任何 git 写操作、未运行测试、未启动容器。

## 1. 方法

对 §67.2 的 18 项能力行逐行在真实仓库检索/细读代码：
- git log 核对提交链（WP2-WP10 LSP 提交存在）。
- packages/contracts/apps/src 定向检索关键符号（KERI/KeriKeyStateRef/RootControlEpoch/DomainGovernanceEpoch/EffectiveAuthoritySnapshot/KeyTransitionRequirement/GovernanceProjection/DomainCapability/DomainUseKey/IndependentEvidenceSet/AnchorReceipt/OfflineAccessLease/AuditReconstructionBundle/C-VAKG 等），跳过 node_modules/dist/build/archive/references/.venv。
- 对每项结论给到文件:行级证据或"全仓 0 命中"的 fail-closed 负证据。
- 状态语义严格采用 §3 四值（IMPLEMENTED/PARTIAL/NOT_IMPLEMENTED/NOT_VERIFIED）；BLOCKED 单列用于缺资产项。

## 2. 核心结论

### 2.1 强健可复用基线（V2.4 work，CURRENT）
- 数字钥匙 Grant/Lease/UseSlot 引擎 + 双回执结算（packages/digitalkey + DigitalKeyGovernanceRegistry.sol）—— 能力行 3 主体。
- OTA AES-GCM / KeyGrant / 多 ECU 事务（packages/ota + packages/otaupgrade + OtaAccessGrantRegistry.sol）—— 能力行 2。
- V2X 伪名 / 事件 / 结算去重（packages/v2xlight + packages/v2x 信誉）—— 能力行 4 主体。
- 确定性 TrustDecisionSnapshot / Canonical Encoding（packages/trust + packages/canonical）—— 能力行 5/10。
- API mTLS 与工作负载身份（packages/workloadbinding）—— 能力行 12，完整实现。
- 合约/Schema 升级治理 + 迁移链（ContractUpgradeProposal.sol + packages/contractmigration + up63-67）—— 能力行 13，完整实现。
- Resilience / SOC / TARA（apps/cloud-workers-go/internal/{resilience,soc} + packages/taplus）—— 能力行 14/15。

### 2.2 V2.9.1 规范空白（全仓 0 命中，NOT_IMPLEMENTED）
1. 控制状态：KeriKeyStateRef / KERI Validator —— 0 命中（能力行 6）。
2. 多域权能：RootControlEpoch / DomainGovernanceEpoch / EffectiveAuthoritySnapshot / KeyTransitionRequirement / DomainCapabilityEpoch / DomainUseKeyEpoch —— 0 命中（能力行 7/8）。
3. 独立证据结算：IndependentEvidenceSet / AnchorReceipt / Settlement / AuditReconstructionBundle —— 0 命中（仅数字钥匙槽位 START/END_RECEIPT 锚定，非完整独立证据集）。OfflineAccessLease 仅 schema 名称引用（能力行 3 补面）。
4. C-VAKG 对比实验：VAKG/C-VAKG 0 命中（能力行 9）。

### 2.3 明确 IMPLEMENTED（可直接复用，无需重构）
- 能力行 2（OTA AES-GCM/KeyGrant）、12（API mTLS）、13（合约/Schema 升级治理）。

### 2.4 BLOCKED（缺资产，不建 mock 冒充）
- 能力行 16（真实安全硬件，仅 hardware_profile placeholder + KMS 护栏）、17（真实 V2X 标准互操作，模拟适配器）、18（生产合规）。

## 3. 后续 WP 拆分建议

依赖顺序：WP1 → WP5 → (WP3 ∥ WP7) → WP9 → WP6 → WP10

- WP1  [控制状态/治理投影]：新建 KeriKeyStateRef、KERI Validator、GovernanceProjection（能力 6/7/1）。最高优先，全部 V2.9.1 对象依赖。
- WP5  [密钥/权能治理]：RootControlEpoch / DomainGovernanceEpoch / EffectiveAuthoritySnapshot / KeyTransitionRequirement / 按需权能派生 / C-VAKG（能力 7/8/9）。
- WP3  [公共 Trust 治理]：复用 packages/trust，接 GovernanceProjection + 门限/职责分离（能力 5/10）。
- WP7  [三业务结算重构]：OfflineAccessLease + UseSlot 接 IndependentEvidenceSet；V2X 结算接独立证据集；统一 AnchorReceipt/Settlement/AuditReconstructionBundle（能力 3/4，§43-47）。
- WP9  [确定性证据]：固化 golden vectors + 跨语言测试向量 + Settlement 版锚定链（能力 10）。
- WP6  [OTA 闭环封装]：复用 packages/otaupgrade + GovernanceProjection 授权（能力 2）。
- WP10 [HA/法规/合规]：复用 packages/taplus + 法规条款级矩阵 + RPO/RTO（能力 14/15/18）。
- WP-BLOCKED：真实硬件 / V2X 标准 / 生产合规（能力 16/17/18）保持 BLOCKED，不 mock 冒充。

## 4. 需人工复核/后续注意

- 工作树有 9594 个未提交变更（V2.4 遗留）。本卡结论基于已提交基线（HEAD b780f26）；未提交变更不在审计范围。任何实现卡开工前须先清理/确认基线，避免大杂烩提交。
- 本卡为静态 AS-IS 审计，未执行测试（auditor 只读边界）。能力行 2/12/13 的 IMPLEMENTED 仅指代码存在且语义覆盖；"需回归"/NOT_VERIFIED 验证由后续 WP 验收承担（§11 每卡审计 + 集成验证）。

## 5. 交付物清单
- gap-matrix.md（18 项 §67.2 能力行逐行证据 + 汇总表 + WP 拆分）
- environment.json / source.json / manifest.json / checksums.sha256 / commands / stdout / stderr
