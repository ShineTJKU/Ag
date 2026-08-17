# 07 — CONFIG KEY IDENTITY MATRIX (AREA G)

调查范围: env var / config structs / compose / .env.example / deployment config / CI config。
模式: STRICT READ-ONLY 调查; 不修复、不选 canonical; canonical 归属由 owner 治理决定。
ref → commit 同 06 矩阵。

方法: apps/cloud-api-go/internal/config/config.go (4 变体) 与 apps/cloud-workers-go/internal/config/config.go (4 变体) 的 getEnv 提取 + 全 ref blob 矩阵 + compose env 提取 + MySQL schema_migrations (aegisdrive_rm2_test)。

## 1. KEY 矩阵 (同 config key → 不同语义/默认/必需性/secret 分类)

| # | CONFIG KEY | SCOPE(进程/文件) | 默认值 | required/optional | secret 分类 | fail-closed/fallback | 变体 (blob 前8, ref) | 分类 |
|---|---|---|---|---|---|---|---|---|
| G-1 | BESU_RPC_URL | cloud-api config.go (HEAD/main/gc01/om) | http://127.0.0.1:8545 | optional (默认非空) | 非 secret | 三键别名链 BESU_RPC_URL→CHAIN_RPC_URL→AEGIS_CHAIN_RPC_URL | 一致 (1279f09d/5cf8e1b9/8de6fcff/9da143cb 均同) | CONSISTENT(单进程) 但 3 别名 → DIFFERENT_SCOPE_OK 风险 |
| G-2 | CHAIN_ID / AEGIS_CHAIN_ID | cloud-api config.go | 20261209 | optional | 非 secret | fallback 链 | 一致; 但链实际身份见 F-3 (genesis 4 份) | SEMANTIC_CONFLICT (值与链身份脱钩) |
| G-3 | CONTRACT_ADDRESSES_PATH / AEGIS_CONTRACT_ADDRESSES_PATH | cloud-api config.go | configs/chain/contract_addresses.besu.json | optional | 非 secret | 文件缺失且 AEGIS_REQUIRE_CONTRACT_ADDRESSES≠true → 静默编译常量回退 | key 定义一致 (4 变体同); 但该路径文件内容 6 变体 (见 06 M2) | SEMANTIC_CONFLICT |
| G-4 | DEPLOYMENT_MANIFEST_PATH | cloud-api config.go | deploy/contracts/deployment-manifest.json | optional | 非 secret | 缺失且 AEGIS_REQUIRE_CHAIN_MANIFEST≠true → 跳过 fail-closed 校验 | 一致 | CONSISTENT (但 F-4 旧 manifest 未作废) |
| G-5 | AEGIS_REQUIRE_CONTRACT_ADDRESSES | cloud-api main.go:138 / contracts.go:98 | 未设置 = false (fail-OPEN) | optional | 非 secret | 默认不启用 → 回退编译常量 | aegisdrive-final.yml@HEAD 设 true; @om 不设; qbft-final.yml 不设 | DANGEROUS_DEFAULT (安全门默认关) |
| G-6 | AEGIS_REQUIRE_CHAIN_MANIFEST | cloud-api main.go:152 | 未设置 = false (fail-OPEN) | optional | 非 secret | 默认不启用 → manifest 缺失不阻塞 | aegisdrive-final.yml@HEAD 设 true; @om 不设; qbft-final.yml 不设 | DANGEROUS_DEFAULT |
| G-7 | KERI_VERIFIER_URL | cloud-api config.go | HEAD: 127.0.0.1:8600; gc01: 同 key + KERI_URL fallback; main: **无此 key** | HEAD/gc01 optional; main N/A | 非 secret | gc01 增加 KERI_URL 回退 (解析顺序不同) | HEAD 1279f09d: KeriVerifierURL; main 5cf8e1b9: 无; gc01 8de6fcff: KERIVerifierURL(getEnv("KERI_VERIFIER_URL", getEnv("KERI_URL", ...))); om 9da143cb: 无 | SEMANTIC_CONFLICT |
| G-8 | KERI_URL | 仅 gc01 config.go (8de6fcff) | http://127.0.0.1:8600 | gc01 only | 非 secret | 仅 gc01 存在 (其他 ref 无) | gc01 | DIFFERENT_SCOPE_OK (新增别名) |
| G-9 | AEGIS_KERI_VERIFIER_URL | docker-compose.aegisdrive-final.yml gateway-v2/keri-verifier env | HEAD: http://keri-verifier:8600; r11 线 (3a726cf1): http://keri-verifier:8080 | optional | 非 secret | 与 KERI_VERIFIER_URL 是不同 key 名 (进程内不同消费者) | HEAD a5dc4612 vs r11 3a726cf1 vs om 672a0dde | SEMANTIC_CONFLICT (r11 默认指向 8080, 但服务绑定 8600) |
| G-10 | V2X_AUTHENTICITY_REQUIRED | cloud-workers-go config.go | HEAD: "true" (fail-closed); r11 线 4b7d8f8f: **key 被删除** | HEAD required(default true); r11 无 | 非 secret | HEAD: 缺失链 → CHAIN_NOT_CONFIGURED 启动失败; r11: 无此门 → 静默 reputation-only | HEAD d94d5760 vs r11 4b7d8f8f | SEMANTIC_CONFLICT (一处 fail-closed 一处 fail-open) |
| G-11 | DATABASE_URL | cloud-api config.go + compose | Go 默认 mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive (Python scheme + 3307); qbft-final.yml: @mysql:3306/aegisdrive; cloud.yml: @mysql:3306/aegisdrive; 实况 DB: aegisdrive_rm2_test | optional (默认非空) | **credential** (默认含明文口令 root/root) | 无 fail-closed (连错库不阻塞) | 全 ref 同 (7cb2df3a 等) | SEMANTIC_CONFLICT (默认库名 aegisdrive vs 实况 aegisdrive_rm2_test; 端口 3307 vs 3306) |
| G-12 | JWT_SECRET | cloud-api config.go + platform.production.env | Go 默认 "" (空); cloud.yml 硬编码 change-me-local-demo | optional | **secret** | 空默认 → 依赖环境注入, 无 fail-closed 检查 | 全 ref 同 | DANGEROUS_DEFAULT (空/示例密钥) |
| G-13 | OTA_KEY_WRAP_SECRET | cloud-api config.go | "" | optional | **secret** | 空默认 | 一致 | DANGEROUS_DEFAULT |
| G-14 | ANCHOR_SIGNER_PRIVATE_KEY / OTA_PERMIT_SIGNER_PRIVATE_KEY | cloud-api config.go | "" | optional (但锚定必需) | **secret** | 空默认无 fail-closed | 一致 | DANGEROUS_DEFAULT |
| G-15 | MINIO_* (ENDPOINT/ACCESS_KEY/SECRET_KEY/BUCKET) | cloud-api config.go + compose | minioadmin/minioadmin (config.go 默认); compose aegisdrive_local_dev_password | optional | ACCESS/SECRET = **secret** (默认明文) | 无 | 一致 | DANGEROUS_DEFAULT (默认口令) |
| G-16 | .env.example (root) | 全进程 env_file | 12 个 AEGIS_* key (AEGIS_PROFILE/CHAIN_RPC_URL/CHAIN_ID...) | 稀疏 | 无 secret | 与 configs/env/*.example.env 分属不同 scope | 7cb2df3a[全部 28 ref 一致] | DIFFERENT_SCOPE_OK (但权威性未定义) |
| G-17 | configs/env/*.example.env (14 个 profile) | 各部署 profile | 见 qbft-final.local/server、platform.production、cloud-chain.server 等 | profile 内必填项用 placeholder (YOUR_SERVER_IP) | platform.production 含 DATABASE_URL/JWT_SECRET/MINIO 示例 | placeholder 无校验 | 除 platform.local.example.env (b9674f4d[om,ise] vs 6980ffc5) 外全 ref 一致 | CONSISTENT(跨 ref) 但 profile 间 key 集合不同 → MULTI_CANONICAL (多个 profile 声称 final) |
| G-18 | AEGIS_PROFILE | 各 env/compose | local / qbft-final / qbft-final-server / cloud-chain-server / platform.qbft... | 必需 | 非 secret | 决定加载哪套 compose/env | qbft-final 与 aegisdrive-final 与 platform-production 并存 | MULTI_CANONICAL (profile 身份) |
| G-19 | ANCHOR_PROVIDER / CHAIN_MODE | config.go + env | besu-real / local | optional | 非 secret | CHAIN_MODE 默认 local → 与 fail-closed manifest 校验并存 | 一致 | CONSISTENT |
| G-20 | CI (.github/workflows/ci.yml) | CI | branches: main, develop | - | - | CI 无 contract/config 校验; **develop 分支不存在** (无 refs/heads/develop) | 单文件 | UNKNOWN (CI 与真实分支集不符) |

## 2. 关键差异明细

### 2.1 config.go 变体 (apps/cloud-api-go/internal/config/config.go)
- 1279f09d (HEAD, bfx, k01..k10, pa, pkt, prb, tag): 含 KeriVerifierURL(getEnv("KERI_VERIFIER_URL", "http://127.0.0.1:8600"))
- 5cf8e1b9 (main, g10, g2m13, r11, r12a, r12b, r12c, r12cc, wip): **无 KERI 相关 key**
- 8de6fcff (gc01): KERIVerifierURL(getEnv("KERI_VERIFIER_URL", getEnv("KERI_URL", "http://127.0.0.1:8600"))) — 字段名不同 + fallback 不同
- 9da143cb (om, ise): 无 KERI key (老一代)
- sha256: 1279f09d=2a2b5a7ccf11..., 5cf8e1b9=caaa1ef19e7d..., 8de6fcff=6cb9a4ffbb94..., 9da143cb=?(om 未计算)

### 2.2 cloud-workers-go config.go 变体
- d94d5760 (HEAD, main, g10, bfx, k01..k10, r12c, gc01, pa, pkt, prb, tag): 含 V2XAuthenticityRequired(V2X_AUTHENTICITY_REQUIRED 默认 "true")
- 4b7d8f8f (r11, r12a, r12b, r12cc, wip): **删除 V2XAuthenticityRequired** (sha256 3a7aebbb77cd...)
- d5fa0778 (g2m13) / 8b687cfd (om, ise): 另两变体 (未逐 key diff)

### 2.3 migration Version ID 身份冲突 (属于 config/registry 层)
- migrations.go 注册表 17 变体; 版本 100-104 语义在不同线完全不同:
  - HEAD/k01..k10/tag: 100=add_operator_audit_actor_columns, 101=thread_operation_id_dk_v2x, 102=create_governance_authorization_grants; k01+ 追加 103=control_state_provenance, 104=control_state_quarantine; k05+ 追加 105=keri_control_bridge, 106=control_state_chain_binding; k06+ 107=keri_governance_projection; k08+ 108=control_remediation_requirements
  - gc01 (45c8239e): 100=gc04_trust_epoch_foundation, 101=gc04_policy_rules, 102=gc04_reputation_policy_v01, 103=gc04_reputation_events_classification, 104=tgr_anchor_outbox → **同一 Version ID 不同语义** (SAME_VERSION_DIFFERENT_SEMANTICS)
  - bfx (4374f3b9): 100-102 + 109=create_revoked_tokens_persistence; up109.go 注释: "OWNERSHIP: migration id 109 is owned by BACKEND-BUGFIX-WAVE-A / A06. Ids 103-108 are RESERVED for the external KERI workline... never be renumbered/forged here" (blob 54a1f957, sha256 275f448b...)
  - main/g10/r12c/r12cc (50e0b1a7): 注册表止于 **97** (无 98-102); origin/main (f6e6c592) 更老
  - up103 内容: kb 变体 afb25cbb (sha256 b9ffa716a3fc..., 2322B, KERI provenance 列) vs gc01 变体 61f02d78 (sha256 ?, 1194B, gc04 reputation_events 分类) → 同名文件同 Version 不同内容
  - up104: kb c5fa1f83 (bcbbfefffcb7..., 2759B) vs gc01 09921a97 (cdc4c84a..., 1494B)
- 实况 DB (aegisdrive_rm2_test.schema_migrations, 105 行): 1-102 主线名 + **103 control_state_provenance / 104 control_state_quarantine / 105 keri_control_bridge / 106 control_state_chain_binding / 107 keri_governance_projection / 108 control_remediation_requirements (2026-08-15 10:17:25) + 109 create_revoked_tokens_persistence (10:20:35)** → 即 kb 变体 103-108 + bfx 109 已落库
- 治理裁决文档 docs/governance/RM2_MIGRATION_LINE_DECISION.md: "1. main is the sole authoritative migration line. ... never by rewriting historical migrations" → **实况 DB 迁移内容与治理声明的权威线不一致** (SHADOW_AUTHORITY / REGISTRY_DRIFT)

## 3. FINDINGS

### G-1 CRITICAL — migration Version ID 103-108: kb 与 gc01 同号不同内容; 实况 DB 应用了 kb 变体 (SAME_VERSION_DIFFERENT_SEMANTICS / REGISTRY_DRIFT / SHADOW_AUTHORITY)
- refs: up103 kb afb25cbb@k01..k10/tag vs gc01 61f02d78@rm2-gc-01-r0; up104 kb c5fa1f83 vs gc01 09921a97; registries 见 §2.3
- runtime_impact: 用 gc01 源码对已应用 kb 103/104 的库跑 migrate → 同一 version 已存在但内容不同 → 跳过或冲突; main 源码(≤97) 认为库超前; 实况库 schema 与任一分支源码的完整对齐都不可信
- required_decision: 版本号唯一化/命名空间机制 (不能靠 "reserved" 注释); 裁决实况 DB 的 103-108/109 归属与回滚/补齐策略

### G-2 HIGH — KERI_VERIFIER_URL 安全语义跨分支不同 (SEMANTIC_CONFLICT)
- HEAD: 单 key 无 fallback; gc01: 追加 KERI_URL fallback; main/om/ise: 无 key → 同 key 在不同进程/分支解析行为不同; 字段名 KeriVerifierURL vs KERIVerifierURL 编译级不同
- runtime_impact: 控制事件验证目标 URL 随分支漂移; main 线构建的 cloud-api 无 KERI 验证配置但代码路径存在 (PRE-CPDL-KERI-02 注释称 Cloud API 从不自置 verified=1)
- required_decision: 统一 key 集与 fallback 语义

### G-3 HIGH — AEGIS_REQUIRE_CONTRACT_ADDRESSES / AEGIS_REQUIRE_CHAIN_MANIFEST 默认 fail-OPEN 且部署间不一致 (DANGEROUS_DEFAULT)
- config.go 默认未设置; aegisdrive-final.yml@HEAD 两键均 true, @om 与 qbft-final.yml 均不设 → 同一 "final" 拓扑两种安全姿态
- runtime_impact: 未显式设置时 cloud-api 静默回退编译常量 (Family A) 且跳过 manifest 身份校验 → 锚到错误链/错误合约
- required_decision: 默认 fail-closed 或强制显式声明

### G-4 HIGH — V2X_AUTHENTICITY_REQUIRED 在 r11 线被删除 (SEMANTIC_CONFLICT)
- HEAD d94d5760 (默认 true, 缺失链启动失败) vs r11 4b7d8f8f (key 移除, 静默 reputation-only)
- runtime_impact: 同 worker 在不同分支: 一处强制真实性门, 一处无门
- required_decision: 恢复或显式降级声明

### G-5 HIGH — DATABASE_URL 默认/实况不一致 (SEMANTIC_CONFLICT)
- Go 默认 mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive; compose 指向 @mysql:3306/aegisdrive; 实况容器 aegisdrive-rm2-mysql 库 aegisdrive_rm2_test (端口 33308 宿主)
- runtime_impact: 默认配置连不上实况库 (库名/端口不同); 明文 root/root 默认
- required_decision: 统一 DATABASE_URL 语义与默认值

### G-6 MAJOR — 空/示例 secret 默认 (DANGEROUS_DEFAULT)
- JWT_SECRET/OTA_KEY_WRAP_SECRET/ANCHOR_SIGNER_PRIVATE_KEY/OTA_PERMIT_SIGNER_PRIVATE_KEY 默认 ""; MINIO 默认 minioadmin/minioadmin; cloud.yml 硬编码 JWT_SECRET=change-me-local-demo、AEGIS_BOOTSTRAP_ADMIN_PASSWORD=AegisDrive@123456
- runtime_impact: 未注入即空密钥签名/空锚定签名者; 示例口令入库
- required_decision: secret 必填校验 + 移除硬编码示例

### G-7 MAJOR — CI 与分支集/合约身份脱钩 (UNKNOWN)
- ci.yml 仅 lint/typecheck/test/build, 无合约/config/DB 身份校验; 触发分支 main/develop, 但无 refs/heads/develop; origin/main 停在 2026-07-04 initial upload
- required_decision: CI 增加 manifest/genesis/migration-line 一致性 gate

### G-8 MINOR — .env.example 稀疏与 configs/env 双轨 (DIFFERENT_SCOPE_OK 未定义权威)
- 见 §1 G-16/G-17

## 4. Q7 回答

**Q7: 有没有同 config key 不同安全语义?** —— **有。**
- KERI_VERIFIER_URL: HEAD 单 key vs gc01 双 key fallback vs main 无 key (G-2, G-7)
- AEGIS_REQUIRE_CONTRACT_ADDRESSES / AEGIS_REQUIRE_CHAIN_MANIFEST: 代码默认 fail-OPEN, 仅 HEAD 的 aegisdrive-final.yml 显式 fail-closed, om/qbft-final 不设 (G-3)
- V2X_AUTHENTICITY_REQUIRED: HEAD 默认 true (fail-closed) vs r11 线删除 (fail-open) (G-4)
- DATABASE_URL: 默认值 (root/root@3307/aegisdrive) 与实况 (aegisdrive_rm2_test@33308) 不同, 且默认含明文口令 (G-5)
- JWT_SECRET / ANCHOR_SIGNER_PRIVATE_KEY / OTA_* 空默认 + 示例值 (G-6)
- 另外: migration Version ID 100-104 在 gc01 与 kb/main 线语义完全不同 (G-1), 属 registry 层身份冲突而非 env key, 但其安全影响 (schema 分叉) 高于普通 config。

## 5. 计数汇总 (AREA G)

- 冲突数: 8 (G-1..G-8)
- CRITICAL: 1 (G-1) / HIGH: 4 (G-2, G-3, G-4, G-5) / MAJOR: 2 (G-6, G-7) / MINOR: 1 (G-8)
- 是否阻塞: 是 — G-1 (迁移版本身份分叉 + 实况库已应用 kb 变体) 与 G-3 (安全门默认关) 阻塞任何跨分支 DB/链迁移与生产启动判定。
- 需要的 governance decision: ① migration 版本命名空间与实况库归属; ② fail-closed 默认值策略; ③ KERI_VERIFIER_URL/V2X_AUTHENTICITY_REQUIRED 跨分支语义对齐; ④ secret 默认值治理; ⑤ DATABASE_URL 权威定义; ⑥ CI gate 增补。
