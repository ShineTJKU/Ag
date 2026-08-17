# FINAL_CANONICAL_IDENTITY_AUDIT_REPORT — AegisDrive Canonical Identity / Version / Provenance 冲突审计

**TASK**: CANONICAL-IDENTITY-CONFLICT-SURVEY | **Mode**: STRICT READ-ONLY（只调查，不修复，不选 canonical）
**Type**: GOVERNANCE / PROVENANCE / CONSISTENCY AUDIT
**Date**: 2026-08-15 | **Evidence dir**: evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/

---

## 0. 执行摘要

对 27 个 worktree / 26 个本地分支 / 2 个 remote refs / live MySQL / live Besu 的全仓只读调查确认：

"同一个 ID/version/name/token/registry key/contract identity 被多个不同内容占用，而系统仍把它们当作同一个 canonical object" 的问题**不是迁移 103–108 的孤例，而是系统性现象**——12 个审计领域全部发现冲突，3 个被引用的 canonical registry 文件（error-codes.csv / schema-registry.yaml / crypto-registry.yaml）**全仓不存在**，生产错误码/状态机/哈希权威被 internal/protocol 影子实现 bypass。

**FINAL VERDICT = SYSTEMIC_CANONICALIZATION_FAILURE**
**CANONICAL_GOVERNANCE_READY = NO**

---

## 1. AUDIT REALITY

AUDIT_HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135（会话中被并发推进至 fdf9dc3a，均为 governance docs 提交）
BRANCH = feature/rm2-01b-keri-go
WORKTREE_COUNT = 27
BRANCH_REF_COUNT = LOCAL_BRANCH 26 + REMOTE_REF 2 = 28
GIT_STATUS = 主 checkout 42 条既有未提交项（未触碰）

## 2. 领域冲突计数（来源矩阵 01–17；migration 跨域行已去重，权威计数 = AREA A）

| 领域 | 冲突数 | 关键严重度 |
|---|---|---|
| A 迁移（权威） | ID_COLLISION=27 / CHECKSUM_CONFLICT=18 / ORPHAN=1 / UNKNOWN_OWNER=0 | CRITICAL 5 |
| B 协议身份 | 9 | CRITICAL 1（B-08 迁移跨域行）/ HIGH 2 |
| C 错误码 | 10 | HIGH 3 |
| D 状态 token | 12 | HIGH 5 |
| E DB 语义 | 8 | HIGH 3 |
| F 合约/链 | 9 | CRITICAL 3 |
| G 配置 key | 8 | CRITICAL 1（g-1 迁移跨域行）/ HIGH 4 |
| H API 路由 | 19 | HIGH 5 |
| I CR/ADR/TASK | 15 | HIGH 4 |
| J 能力/特性 | 10 | HIGH 5（J-05 边界 CRITICAL） |
| K 哈希 profile | 6 | CRITICAL 1（K-01） |
| L 部署/服务 | 8 | CRITICAL 1 |
| 跨切面 13–17 | 36 | CRITICAL 12（含迁移/链/合约跨域行） |

## 3. 汇总指标

MIGRATION_ID_CONFLICTS = 27 ID 碰撞 / 18 语义分叉（ISE v55-67、GC v98-104、KB 103/104、ORG v28/44、v63 孤儿）
PROTOCOL_ID_CONFLICTS = 9
ERROR_CODE_CONFLICTS = 10
STATE_ID_CONFLICTS = 12
DB_SEMANTIC_CONFLICTS = 8
CONTRACT_ID_CONFLICTS = 9
CONFIG_ID_CONFLICTS = 8
API_ROUTE_CONFLICTS = 19
GOVERNANCE_ID_CONFLICTS = 15
CAPABILITY_ID_CONFLICTS = 10
HASH_PROFILE_CONFLICTS = 6
DEPLOYMENT_ID_CONFLICTS = 8
CROSS_CUTTING = 36

SHADOW_AUTHORITY_COUNT = 4（cc-14 权威）+ 单域实例（f-2/f-6/d-08/d-09/g-1/e-01/e-02 幻影列）→ 系统级 ≥10
ORPHAN_REFERENCE_COUNT = 7（cc-15 口径：3 registry 文件 + cockpit-runtime 路径 + ADR-010 + CR-003 + live 链 15 合约）→ 系统级 ≥12（含 B-06/C-02/J-06/I-09）
UNKNOWN_OWNER_COUNT = 1（GC01 v98–104 命名空间，rm2-gc-01-r0 无 in-repo ownership 声明）；另有 8 迁移行 UNKNOWN_PROVENANCE 分类（ORG 初版）

SAME_ID_DIFFERENT_CONTENT_TOTAL ≈ 38（迁移 18 语义分叉 + 错误码族 6 + 状态 7 + 合约 1 + 哈希 2 + 治理卡 1 + DB 2 + 配置 1；精确去重见 18 号注册表）
MULTI_CANONICAL_TOTAL ≈ 10（B-05/d-02/f-1/f-8/H-12/H-13/l-1/l-4/J-10/I-13/cc-13-10）
RUNTIME_SOURCE_DRIFT_TOTAL ≈ 14（A-13/B-02/d-09/e-01/e-02/f-9/J-05/l-3/K-04/cc-15-08..10/cc-16-01..03）

CRITICAL ≈ 14（去重后唯一根因：迁移 5 + event_hash 1 + 链/合约 7 + GC 所有权 1）；明细口径（S2–S6）19
HIGH ≈ 54 ｜ MAJOR ≈ 70 ｜ MINOR ≈ 16（明细口径；含迁移映射，跨域行去重后以 A 节为准）

## 4. 特殊问题回答（Q1–Q10）

- **Q1 103–108 是否唯一？** **NO**。语义级同 ID 冲突覆盖 **18 个版本 ID**（ISE v55-59/64-67、GC v98-104、KB v103/104、ORG v28/44）；内容级碰撞 27 个。且 103–108 内部仅 **103/104 双变体**（KB 9dfbb708 重写 vs GC 原版），**105–108 全历史单一 blob**。
- **Q2 还有哪些对象？** 协议库双副本（cloud-api vs cloud-workers）、错误码三套（protocol/internal/canonical）、状态机（operations 三词表、campaign 双写者）、合约地址（15 合约 × 4–6 家族）、配置 key、API 路由、CR/ADR/TASK 卡、能力状态、哈希公式（event_hash 三实现）、部署拓扑（双 final compose）。
- **Q3 同协议版本不同内容？** **有**：AEGIS-PROTOCOL-V1 在 cloud-api 与 cloud-workers 的 internal/protocol 副本语义分叉（错误码 27 vs 17、states/merkle 不同）；迁移版本号亦属同型。
- **Q4 同 error code 不同语义？** **有**：AUTH_REVOKED/AUTH_EXPIRED 双域；replay 7 拼写；签名无效 4 拼写；mismatch/revoked 重叠族。
- **Q5 同状态列不同状态机？** **有，6 处硬事实**：ota_campaigns.status、operations.status（3 词表）、gateway binding pending 4 token、evidence 双列、firmware_releases 双生命周期、gateways.trust_status。
- **Q6 同 contract name 不同 runtime identity？** **有，系统性**：EntityIdentityRegistry 即 4 地址；15 合约在 A/B/C/D/E 五家族间至少 2 地址；CHAIN_ID 20261209 被 4 份不同 genesis 复用。
- **Q7 同 config key 不同安全语义？** **有**：KERI_VERIFIER_URL、AEGIS_REQUIRE_*（缺省 fail-OPEN）、V2X_AUTHENTICITY_REQUIRED（被删）、DATABASE_URL（明文默认）、JWT/OTA/ANCHOR secrets（空/示例默认）。
- **Q8 同 CR/ADR/TASK ID 不同正文？** **有**：TASK-026/027 双卡（blocked vs authorized）、KB-01 主/分支分叉、CR-002/CR-008 状态冲突、ADR-001..010 注册表有文件无、CR-003 无正文、CR-10..15 padded 拼写别名。
- **Q9 同 API route 不同 auth policy？** **有，7 组**：evidence/events、key-grant、chunks（实现签名 vs 文档无）、enroll、profile、heartbeat、manifest；另有 C++ runtime `/api/v1/gateway/*` 9 条无鉴权。
- **Q10 canonical 存在但生产用 shadow copy？** **有，4 处 SHADOW_AUTHORITY**：canonical errorcodes 被 bypass（0 调用者）；operationstate 影子（e2e_opid.go 硬编码）；JCS vs CBOR 双权威；merkle/evidence_hash 三实现。另 contracts.go 编译回退 vs 地址文件 vs manifest（f-2）。

## 5. 关键阻塞（owner 治理裁决前不应推进）

| 根因簇 | 严重度 | 阻塞 | 需要 owner |
|---|---|---|---|
| 迁移版本号三线冲突（ISE 55-67 / GC 98-104 / KB 103-104）+ v109 注册链断裂 + live DB 不可复现 | CRITICAL | MERGE + RELEASE | DB/迁移治理；GC 命名空间 UNKNOWN_OWNER |
| live 链真值漂移（2026-08-15 重建链，genesis 不符、15 合约 0 代码、旧 manifest 未作废） | CRITICAL | RELEASE | DEPLOYMENT + SECURITY_GOVERNANCE |
| 合约地址多家族（f-1/f-2）+ CHAIN_ID 多 genesis（f-3） | CRITICAL | MERGE + RELEASE | chain/contract 治理 |
| event_hash 三公式（K-01）+ merkle 双实现（K-03/cc-14-04） | CRITICAL | RELEASE | EVIDENCE / protocol |
| canonical 错误码/状态机被 shadow（cc-14） | HIGH | MERGE | BACKEND + SECURITY_GOVERNANCE |
| ota_campaigns 双状态机（d-01）+ operations 三词表（d-02/e-03） | HIGH | RELEASE（OTA 语义） | OTA / RM2-00B |
| otaprechecksvc 幻影列 → 门禁静默失效（e-01/e-02） | HIGH | RELEASE | ota precheck |
| C++ runtime 9 条无鉴权路由（H-13）+ gateway-cpp 双源码（J-05） | HIGH | RELEASE | Gateway/security |
| 双 final compose（l-1）+ service 名多镜像（l-2） | CRITICAL/HIGH | RELEASE | 部署/运维 |

## 6. 结论与后续

- **103–108 的 canonical 内容仍由 KERI_WORKLINE 决定**（本轮未指定任何 canonical）。
- 本报告与 18 号注册表建议作为 **AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1** 的输入（见同目录治理矩阵 V1），统一冻结 IDENTITY/NAMESPACE/CANONICAL OWNER/CANONICAL SOURCE/VERSION RULE/CHANGE CONTROL。
- 未修复任何内容；全部 18 份矩阵 + 注册表 + 本报告即本轮全部交付物。