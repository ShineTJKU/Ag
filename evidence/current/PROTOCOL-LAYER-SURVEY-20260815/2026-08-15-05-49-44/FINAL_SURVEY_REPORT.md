# FINAL_SURVEY_REPORT — Backend Truth / Lifecycle / Finality Protocol Discovery and Gap Audit
TASK = BACKEND-TRUTH-PROTOCOL-SURVEY | MODE = STRICT READ-ONLY | 2026-08-15
AUDIT_HEAD = 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go) | REFERENCE_HEAD = 5e55621f (unchanged)
Sibling reports: 01_NORMATIVE_SOURCE_INVENTORY · 02_PROTOCOL_CONTRACT_INVENTORY · 03_SEMANTIC_IMPLEMENTATION_MATRIX · 04_CANONICAL_WRITER_MATRIX · 05_STATE_VOCABULARY_MATRIX · 06_OTA_STATE_MACHINE_AS_IMPLEMENTED · 07_SIDE_EFFECT_MATRIX · 08_DUPLICATION_RISK_MATRIX · 09_FINDING_ROOT_CAUSE_MATRIX · 10_PROTOCOL_GAP_MATRIX · 11_REVISION_PROPOSAL

---

## 0. EXECUTIVE SUMMARY

AegisDrive **没有完整的 Backend Truth Protocol Set**。协议层是碎片化的：存在高质量核心契约（runtime_status_contract BINDING、evidence_integrity_contract FULL、cloud_api_chain_write_boundary、gateway_signed_request AEGIS-SIGN-V1、up83+operationstate 16 态 doc-code-DB 三方一致），但 (1) 六大候选语义域中 4 个完全没有协议（EvidenceIngress 写者权威、BackendTruth、OtaCampaignLifecycle、CriticalSideEffect），2 个只有部分（AnchorFinality 前提、VehicleLifecycle inventory）；(2) 契约间冲突密集（身份格式角色反转、批次词汇、OTA 阶段词汇两套、错误码三套、docker_network STALE）；(3) 协议本身认可双份 Go 实现副本（无单一真源）；(4) baseline 引用的"权威"文档中 system_architecture.md 等 5 份是 7 行空壳。

79 条审计 finding 重分类后：**52 条 IMPLEMENTATION_DEFECT（纯代码 bug，不需要协议 CR）**、10 条 PRODUCTION_WIRING_DEFECT、7 条 DEPLOYMENT_DEFECT、2 条 UPSTREAM_KERI_OWNED、2 条 CONTRACT_MISSING、2 条 DATA_MIGRATION、2 条 DOCUMENTATION_DRIFT、1 条 CONTRACT_AMBIGUOUS、1 条 CONTRACT_CONFLICT。

**必须开协议 CR 的只有 5 项**：EV-03 写者权威（AMBIGUOUS→需定义）、OTA-F04 campaign 词汇（CONFLICT）、V2X-F10 up72 对象模型（MISSING）、VEH-F09 Vehicle360 scope（MISSING）、跨切面错误码注册表统一（三套冲突）。其余 74 条是代码/接线/部署/文档问题，不需要新协议。

---

## 1. NORMATIVE SOURCE DISCOVERY（§2/§3）

docs/protocols/ 7 份**不是**协议全集。全仓发现约 45 个规范源，类型分布：
- BINDING_CONTRACT（~10）：docs/protocols 6 份有效 + docs/security/cloud_api_chain_write_boundary + docs/architecture/aegisdrive_ota_e2e_interaction_protocol_contract + aegisdrive_v2x_trust_runtime_boundary + docs/deployment/docker_network_contract
- CANONICAL_CODE（~12）：packages/canonical/*（envelope/schema/errorcodes/signed_operation/trustevent/keriwire/cbor/operationstate）、cloud-api/workers/ingress/gateway-cpp 的 protocol 实现
- DATABASE_CONSTRAINT（~18）：up77/up83/up80/up81/up89/up90/up92/up95/up96/up97 等 CHECK 枚举；0 个 ENUM() 列（状态均为 VARCHAR+CHECK）
- TEST_ACCEPTANCE：golden_cases/*（Go/C++ parity 固定公式）
- ADR_CR_DECISION：CR-002/CR-008/CR-2026-0814、RM2-00A/B/08H 等
- LEGACY_DOC stub：system_architecture.md / evidence_model.md / chain_governance.md / api_contract.md / acceptance_criteria.md（7 行空壳，却被 baseline/AGENTS.md/capabilities.yaml 引用为权威）
- PROPOSED_DOC：2026-08-08_communication-protocols-v2.md、2026-08-08_auth-protocol-contract.md

**契约间冲突**（详见 02）：signed_request §4 vs §5（换行符）；identity vs protocol_contract_v1 §3（AEGIS 角色反转）；runtime_status_contract §2 枚举 vs golden_cases/代码（BATCHED 词汇）；evidence_integrity_contract 声称 C++ BatchRoot 是空 stub vs 代码是 full impl；fingerprint doc 记录实现违反 identity Rules P1/P3；ota_install_response 枚举 vs C++ "INSTALLED" vs protocol_v1 §7.2 13-phase；docker_network(protocols/) STALE vs docker_network(deployment/)。
**来源缺失**：packages/canonical 引用 registry/schema-registry.yaml、registry/crypto-registry.yaml、registry/error-codes.csv、05 canonical-encoding.md——全部不存在（CONTRACT_MISSING provenance）。

---

## 2. SIX GAP AREAS（§9-§15，详见 10）

| AREA | EXISTING PROTOCOL | COVERAGE | 判定 |
|---|---|---|---|
A. EvidenceAnchorFinality | runtime_status_contract §3.4/§8 + chain_write_boundary | PARTIAL | 状态语义已定义（tx_hash+block+receipt 0x1）；**锚定前提（合约代码/chain identity/expected event/readback/manifest）缺失**；EV-01=CONTRACT_MISSING(前提)+DEPLOYMENT(链无合约)；EV-02=IMPLEMENTATION_DEFECT（零地址，契约已规定目标合约） |
B. EvidenceIngress/SingleWriter | evidence_integrity_contract（merkle-only） | NONE | 无 single-writer 规则；11 个生产写者、>=4 种 hash 基；EV-03=CONTRACT_AMBIGUOUS（公式有、权威无） |
C. BackendTruth | 无 | NONE | 无 missing/unknown/unavailable 规则；chain_confirmed/chain_connected/peer/total_tx/自检等字段无契约管辖（多为 IMPLEMENTATION_DEFECT，字段定义缺失=CONTRACT_MISSING 次级） |
D. VehicleLifecycle | runtime_status_contract §7/§9（binding+enrollment） | PARTIAL | binding 生命周期有契约；vehicles.status（inventory）强制 ACTIVE=CONTRACT_VIOLATION(R1/R2)+IMPLEMENTATION_DEFECT；单字段多义（inventory+授权前提） |
E. OtaCampaignLifecycle | 无（ota_install_response 只管 install response） | NONE | campaign 状态无契约；双词汇 STARTED/RUNNING=CONTRACT_CONFLICT+CONTRACT_MISSING；附带：ota_access_grants 无 revoke 写者、firmware_releases 双生命周期、binding_status 列不存在被静默引用、FROZEN 阻塞 CLOSE |
F. CriticalSideEffect | 无统一规则（outbox.go 代码+chain_write_boundary 部分） | NONE | 无 mandatory/atomic/eventual + 失败语义契约；R7 多属 IMPLEMENTATION_DEFECT（契约规则本身缺失） |

---

## 3. CANONICAL WRITER / MULTI-WRITER（§5，详见 04）

| SEMANTIC OBJECT | CANONICAL WRITER | CONFLICT |
|---|---|---|
evidence_events | PostEvent（唯一权威，全局 seq+prev_hash） | **MULTI_WRITER_CONFLICT**：7 个次级写者（ingest worker 信任发送方、v2x/dk/command/telemetry worker、reputationsvc 空 hash） |
evidence ANCHORED | anchor-worker（receipt 0x1+block） | IMPLEMENTATION_DEFECT（无代码守卫）+DEPLOYMENT（链无合约）；对照：governance outbox worker **有** VerifyContracts fail-closed（outbox.go:345） |
vehicles.status | enroll vehicle.go:596（强制 ACTIVE）vs outbox 回写（receipt 门控） | **MULTI_WRITER_CONFLICT**（条件互斥） |
binding status | outbox receipt 回写（单一 ACTIVE 路径） | 契约匹配；DEPLOYMENT（cloud-api 停+链无合约→ACTIVE 不可达）；与 vehicle ACTIVE 跨行矛盾（VEH-F02） |
ota_campaigns.status | 7 个 handler 写者，双词汇 | **CONTRACT_CONFLICT**（STARTED vs RUNNING）+CONTRACT_MISSING（无契约） |
v2x_candidates | ops svc 4 写者 + worker 平行模型 + reputationsvc | **分权 MULTI_WRITER_CONFLICT**（protocol_v1 §9.1 声称 worker 权威，与持久化候选机冲突）；MARK_RISK 假 |
operations | operationssvc 16 态（up83+operationstate 三方一致） | 终态 SETTLED/COMPLETED **NO_PRODUCTION_WRITER**（settlement 未部署）；gateway SQLite 同名 operations 表=CONTRACT_AMBIGUOUS |
governance grants | outbox receipt 回写（单一写者，up102 契约明确） | DEPLOYMENT_DEFECT（host 停+链无代码→ACTIVE 不可达） |
trust_events | v2x worker + dk worker | **NO_PRODUCTION_WRITER**（worker 未部署）；ops 决策不写（V2X-F04）；up42 声称 5 域实写 2 域=DOCUMENTATION_DRIFT |
settlement_record | settlement-feedback-worker | **NO_PRODUCTION_WRITER**（从未部署，WG-01） |

---

## 4. STATE VOCABULARY COLLISION（§6，详见 05）

>=16 个状态列 / 14 张表共享少量 token，无契约覆盖超过 2 个：
- **ACTIVE**：三种门控（binding/grant=receipt 门控；vehicle=非门控强制；ota_key_grants=大小写分裂 'active' vs 'ACTIVE'，读取者只看小写→StartCampaign 行不可见）；ota_access_grants 无 revoke 写者；up50 回填默认 ACTIVE/VERIFIED 无凭据
- **BOUND**：契约=pre-ACTIVE 中间态，代码=post-ACTIVE 运营态（token 反转）
- **PENDING**：多义（真实 pre-chain 态 / up94 8 平面"未派生"占位 / evidence_events.anchor_status 即席 7-token 表 {PENDING,UPLOADED,BATCHING,BATCHED,PENDING_ANCHOR,CHAIN_UNAVAILABLE,ANCHORED,FAILED} 不符合 runtime_status_contract §2 枚举）
- **ANCHORED**：firmware_releases.status 双生命周期（锚定覆盖 PUBLISHED→key-grant 拒绝，PUBLISHED 不可恢复）
- **RUNNING vs STARTED vs STARTED_WITH_ERRORS**：campaign 同义双 token；后两者被 keygrantsvc 白名单排除→授权死锁
- **VERIFIED**：identity trust 平面 vs KERI checkpoint 平面（后者无生产写者）
- **FAILED**：vehicles.ota_status 无写入者（死字段）；evidence anchor 相关 FAILED 有契约
- **SETTLED**：operations/settlement/otaupgrade 库三对象，写者未部署
- **FROZEN**：ota_install_tasks 非终态，summary 丢弃→CLOSE 不可能
- **COMPLETED/RECEIVED**：vehicles.ota_status 死词汇（runtime_status_contract §2 明令禁止 COMPLETED 作 runtime 状态）

---

## 5. DUPLICATION（§16，详见 08）

- 两份 internal/protocol：canonical_json/evidence_hash/signature/fingerprint/merkle **逐字节相同**；states.go 角色差异（workers 有 legacy OTA alias，3 份副本）；errors.go 语义漂移（api 有 10 个死 P2-1 码，注释谎称被引用）；verify.go 是第三份签名验证实现
- 根因：protocol_contract_v1 第 10-11 行**契约认可双位置**为 Go shared library——无单一真源
- packages/canonical 是 CBOR profile，非六原语替代品；修复=抽取 packages/protocol 单一模块（replace 机制已就绪）
- 三个错误码词汇表（protocol §12 17 码 / api errors.go 27 码 / canonical errorcodes.go 12 码，引用不存在的 CSV）→ CONTRACT_CONFLICT
- OTA 阶段词汇两套（protocol_v1 §7.2 vs ota_install_response install_status）→ CONTRACT_CONFLICT；OTA chunk merkle（crypto/hash.go 第三种算法）无契约→CONTRACT_MISSING

---

## 6. FINAL QUESTIONS（§24）

**Q1. 是否存在完整 Backend Truth Protocol Set？** 否。核心生命周期契约（runtime_status_contract）与单项契约质量高，但无统一协议集；六大语义域 4 个完全无协议、2 个部分；契约间冲突 6+ 处；协议认可双副本。
**Q2. 六缺口：** A=PARTIAL（runtime_status_contract 状态语义全，前提缺）；B=NONE（写者权威未定义）；C=NONE（无 truth 契约）；D=PARTIAL（binding 有契约，vehicle inventory 无）；E=NONE（campaign 无契约）；F=NONE（副作用语义无契约）。
**Q3. 真正 CONTRACT_VIOLATION（极少）：** VEH-F02（runtime R1/R2：ACTIVE 无 tx+block）、VEH-F08（DDL 默认 ACTIVE，潜在）、EV-02（chain_write_boundary §3：锚定目标必须是注册表）、SV-05（evidence anchor_status 词汇 vs §2 枚举，次级）。
**Q4. CONTRACT_MISSING 导致：** EV-03 写者权威（AMBIGUOUS 主）、EV-04/EV-05/DK-F2/F3 字段真实性（次级）、V2X-F10 up72、VEH-F09 Vehicle360 scope、OTA chunk merkle、campaign 词汇（CONFLICT 主+MISSING 次）。
**Q5. 纯代码 bug 不应开协议 CR：** 52 条 IMPLEMENTATION_DEFECT，明确 IMPLEMENTATION_DEFECT_ONLY 的包括 DK-F1（SQL 1054）、EV-02（零地址）、DK-F8（RowsAffected）——契约/schema 是权威且正确，只有代码错。
**Q6. 仅 runtime/deployment 未完成：** 10 PRODUCTION_WIRING + 7 DEPLOYMENT（settlement 未部署、链无合约、6/10 worker 未部署、VEH-F01 无写者、DK-F7 死列、V2X-F08/F09 写者缺失/合成）——operationstate 16 态与 fail-closed settlement 规则**已完全契约化**，不是协议缺失。
**Q7. 多个 canonical writer：** evidence_events（1 权威+7 次级）、vehicles.status（2 冲突写者）、ota_campaigns（7 handler 双词汇）、v2x_candidates（ops+worker 分权）、ota_key_grants（大小写分裂）、operations 终态（无写者）、trust_events（2 worker，ops 不写）。= 7 个状态对象。
**Q8. 状态词碰撞：** ACTIVE（3 门控+大小写）、PENDING（多义）、RUNNING/STARTED/STARTED_WITH_ERRORS、BOUND（反转）、ANCHORED（双生命周期）、VERIFIED（双平面）、FAILED（死字段）、SETTLED（3 对象）、anchor_status（即席 7-token）、COMPLETED（禁词被用作死词汇）。= 10+ 类碰撞。
**Q9. internal/protocol 副本漂移？** 是。6 文件逐字节相同（今天仍一致），但 states.go 已角色分叉、errors.go 已语义漂移（10 死码）、protocol_test.go 测试面不对称；根因是契约认可双位置。
**Q10. 最少必须冻结/修订：** RP-1 runtime_status_contract（锚定前提+BOUND+词汇）、RP-2 证据写者权威（§8.1 或新契约）、RP-4 campaign 状态词汇、RP-6 副本单一化+错误码统一。P1 再冻结 RP-3/5/7/8。冻结后 52 条 IMPLEMENTATION_DEFECT 可安全按代码修复。

---

## 7. FINAL VERDICT（§25）

```
AUDIT_HEAD = 5e55621f296eee7b8229007ff71e7e792e3378ea
NORMATIVE_SOURCE_COUNT = ~45（docs/protocols 7 + architecture/security 6 + canonical 8 + app protocol 6 + migration constraints ~18）
BINDING_CONTRACT_COUNT = ~10
CANONICAL_CODE_SOURCE_COUNT = ~12

CONTRACT_VIOLATION = 3（VEH-F02, EV-02, VEH-F08; +SV-05 次级）
CONTRACT_MISSING = 2 primary（V2X-F10, VEH-F09）+ 跨切面（字段真实性、OTA chunk merkle、错误码 provenance、campaign）
CONTRACT_AMBIGUOUS = 1（EV-03）
CONTRACT_CONFLICT = 1 primary（OTA-F04）+ 跨切面（错误码三套、OTA 词汇两套、BOUND、docker_network）
IMPLEMENTATION_DEFECT = 52
PRODUCTION_WIRING_DEFECT = 10
DEPLOYMENT_DEFECT = 7
DATA_MIGRATION_GOVERNANCE_DEFECT = 2（V2X-F12, +VEH-F08 次级）
DOCUMENTATION_DRIFT = 2（trust_events 5域声明, 契约 doc 声称 vs 代码）
UPSTREAM_KERI_OWNED = 2（OTA-F03, FS-10; +VEH-F10 次级）
TEST_ACCEPTANCE_DEFECT = 0 primary

MULTI_WRITER_STATE_COUNT = 7
STATE_VOCABULARY_COLLISION_COUNT = 10+

NEW_PROTOCOL_REQUIRED = 5 CREATE_NEW（RP-3 BackendTruth, RP-4 OtaCampaign, RP-5 SideEffect, RP-9 Vehicle360, RP-10 up72-or-deprecate）
EXISTING_PROTOCOL_REVISION_REQUIRED = 6 AMEND/MERGE（RP-1 runtime_status, RP-2 ingress-authority, RP-6 single-location+errorcodes, RP-7 OTA vocab, RP-8 vehicle lifecycle, RP-11 anchor vocab）

KERI CHANGES REQUIRED = NO

FINAL VERDICT = PROTOCOL_LAYER_FRAGMENTED
```

**判定理由**：核心生命周期契约（runtime_status_contract BINDING、evidence_integrity_contract FULL、chain_write_boundary、gateway_signed_request、up83+operationstate 三方一致）质量高且被生产引用；但协议体系碎片化——6 大缺口 4 个全缺、契约间 6+ 处冲突、错误码/OTA 词汇/状态 token 多套定义、契约认可双份实现副本、baseline 引用的权威文档存在空壳。79 条 finding 中 74 条是代码/接线/部署/文档问题（修复不需要协议 CR），但**协议层必须先冻结**（RP-1/2/4/6 四项），否则 52 条 IMPLEMENTATION_DEFECT 修复会继续基于漂移的词汇/权威定义，产生新的不一致。修复顺序建议：协议冻结（CR）→ 代码修复 → 部署/运行时验证。

END OF SURVEY (read-only; no fixes; no commits).