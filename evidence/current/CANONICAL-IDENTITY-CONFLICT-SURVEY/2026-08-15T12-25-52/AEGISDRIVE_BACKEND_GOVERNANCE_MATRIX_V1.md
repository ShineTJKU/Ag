# AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 — Canonical Identity 统一冻结注册表

**状态**: **RATIFIED（2026-08-15 用户逐条拍板，14 行全部批准）**；逐类冻结记录见 CG_V1_RATIFICATION_WORKSHEET.md 裁决结果节。
**重要**: governance_status=RATIFIED **不等于** implementation_conformance=CONFORMANT；两类状态分开维护（当前除 NOT_VERIFIED 外均为 NONCONFORMANT，属 4 张 CR-CANON-* 整改积压）。
**来源**: CANONICAL-IDENTITY-CONFLICT-SURVEY 2026-08-15（18 矩阵 + 注册表 + 最终报告，evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/）
**目的**: 任何 Agent 在新建/修改 migration、协议版本、错误码、状态枚举、DB 列、合约地址、config key、API 路由、CR/ADR/TASK、能力状态、哈希 profile、服务拓扑前，必须先查本注册表；同类对象存在即复用 canonical，不存在才走变更控制申请。

---

## 1. 总则（对 Agent 的强制检查点）

1. **查注册表先行**：新建任何受控对象前，先在本矩阵 + 对应 CANONICAL SOURCE 中检索 IDENTITY+NAMESPACE；命中则必须复用 canonical，不得另起副本。
2. **版本号 ≠ 身份**：VERSION 必须与 CONTENT（或语义指纹）绑定；同版本号不同内容 = 冲突（本轮已证实 27 个迁移 ID、多套错误码/状态词表存在此问题）。
3. **单一权威源**：每个 IDENTITY CLASS 只有一个 CANONICAL SOURCE；生产代码/文档/DB 只能消费该源，禁止 SHADOW（绕过 canonical 的副本）。
4. **变更走 CHANGE CONTROL**：任何变更需对应 OWNER 批准并在 CANONICAL SOURCE 登记；未登记变更 = 无效。
5. **冲突即升级**：发现同 ID 不同内容 / 同版本不同语义 / 多 canonical 时，立即停止并升级给 OWNER 治理，不得自行选择"最新"或按时间裁决。

---

## 2. 受控对象注册表（六列冻结）

| IDENTITY | NAMESPACE | CANONICAL OWNER | CANONICAL SOURCE | VERSION RULE | CHANGE CONTROL |
|---|---|---|---|---|---|
| migration ID | schema migrations | DB/迁移治理（main 为唯一权威线，RM2_MIGRATION_LINE_DECISION） | main 线 migrations.go 注册表（migrations 目录） | 版本号先 claim 后使用；每 ID 仅一个内容，不可重写/重放/重编号；建议加 checksum 列（A-12） | DB 治理批准；GC/ISE/KB 遗留槽须裁决重编号；新号从 reserved namespace 领取 |
| 协议版本（AEGIS-PROTOCOL-V1 / SIGN-V1 / EVIDENCE-V1 / OTA-V1 / V2X-TRUST-V1 / DIGITAL-KEY-V1） | 协议契约 | platform-protocol-owner | 单一公共协议包（候选 packages/authorityprotocol，待治理裁定 vs internal/protocol 双副本） | 版本号 + 内容 SHA256 + 语义指纹；跨语言 parity 必须一致 | protocol 治理批准；消除 cloud-api/cloud-workers/gateway-cpp 副本（B-02/cc-13-14/15） |
| 错误码 / reason code | 错误语义 | BACKEND + SECURITY_GOVERNANCE | 单一错误码注册表（重建 registry/error-codes.csv 或裁定 canonical errorcodes.go；生产码须回填 C-03） | 每码唯一语义+唯一拼写；新码先登记后使用；禁止同码不同域（C-04） | security 批准；replay/签名/mismatch 家族统一映射表（C-05/06/07） |
| 状态 token（每对象状态机） | 各域 status/state | 域 owner（OTA=RM2-00B/CR-009；operations=RM2-00B；vehicle/fleet；evidence；gateway） | 每表一个词表 + DB CHECK 约束；跨域 token registry（d-12） | 新 token 必须过命名空间检查；同 token 跨域复用需显式声明（NAMESPACE_SAFE_REUSE） | 域治理批准；ota_campaigns 双状态机（d-01）、operations 三词表（d-02）先收敛 |
| DB 列语义（status/state/epoch/verified/finalized…） | 数据模型 | data-model owner | 单一数据模型 registry + 列命名规范（status vs state 二选一，e-07） | 通用字段语义登记；禁止同名两义（e-08） | data-model 批准；幻影列（e-01/e-02）先修复 |
| 合约逻辑名 / 地址 | 链上合约 | chain/contract 治理 | 单一地址权威 manifest（f-1/f-2 五家族收敛）+ 生成式消费（f-9） | 每逻辑名一地址；地址变更走 chain-reset 生命周期（f-4） | contract 治理批准；删除 contracts.go 静默回退（f-2） |
| 链身份（CHAIN_ID + genesis_hash） | 链实例 | DEPLOYMENT + SECURITY_GOVERNANCE | 单一 genesis + deployment-manifest 身份校验 | 同 CHAIN_ID 禁止多 genesis（f-3）；genesis_hash 上链核验 | 部署治理批准；live 链真值漂移（cc-16-03）先裁决 |
| config key（env var） | 运行配置 | backend/security owner | 单一 env 权威（config.go + .env.example 层级，g-8） | 每 key 单义+单默认；secret 必填校验（g-6）；fail-closed 默认（g-3） | backend/security 批准；KERI_VERIFIER_URL/V2X_AUTHENTICITY_REQUIRED 分歧（g-2/g-4）先统一 |
| API 路由（METHOD + PATH） | HTTP 表面 | API contract owner | router.go（运行期事实源）；registry/文档由 router 派生 | 路由身份=method+path；auth/permission/DTO 单义 | API 治理批准；162 路由 vs 124 registry 漂移（H-01）先重建；C++ /api/v1/gateway/* 鉴权（H-13）先裁决 |
| CR / ADR / TASK / KB / RM / PF ID | 治理对象 | governance | 单一治理 registry（decisions/README + change-requests/README；DECISION_LOG 收敛，I-10） | padded ID 统一约定（CR-011 与 CR-11，I-03）；每 ID 唯一文件唯一 status | governance 批准；TASK-026/027 双卡（I-01/02）、KB 卡分支空间（I-13/14）先收敛 |
| 能力 ID + 状态 | 能力树 | governance（capabilities.yaml 唯一权威） | capabilities.yaml（implementation_paths 修好，J-06） | 每能力单状态；summary 与 leaves 一致（J-01） | governance 批准；PROJECT.yaml 刷新（J-02）；KB 台账并入（J-04） |
| 哈希 profile（event_hash/merkle/fingerprint） | 证据/身份哈希 | EVIDENCE + protocol | 单一哈希实现 + profile registry（K-01 三公式收敛） | profile ID + preimage/canonicalization 单义；跨语言 parity | evidence/protocol 治理批准；C++ legacy batch_root（K-03）先处置 |
| 服务/容器名 + compose 拓扑 | 部署拓扑 | 部署/运维 | 单一 compose 权威（l-1 双 final 收敛）+ service 命名约定（l-2） | 每服务单镜像单容器名；生产拓扑唯一 | 部署治理批准；platform-production 语义（l-4）、文档权威（l-7）先裁决 |
| magic string / canonical string（AEGIS-*） | 跨语言常量 | platform-protocol-owner | 单一常量 registry（Go/C++/前端生成式共享） | 每串单义；跨语言 parity | protocol 治理批准 |

---

## 3. 当前冲突到治理的映射（先修清单，按严重度）

### CRITICAL（owner 裁决前阻塞 merge/release）
1. **迁移三线冲突**：ISE v55-67 / GC v98-104 / KB 103-104 同 ID 不同内容 + v109 注册链断裂 + live DB 不可复现 → owner=DB/迁移治理；GC 命名空间 UNKNOWN_OWNER 需先定 owner。
2. **live 链真值漂移**：2026-08-15 重建链、genesis 不符、15 合约 0 代码、旧 manifest 未作废 → owner=DEPLOYMENT + SECURITY_GOVERNANCE。
3. **合约地址多家族** + CHAIN_ID 多 genesis → owner=chain/contract 治理。
4. **event_hash 三公式** + merkle 三实现 → owner=EVIDENCE + protocol。

### HIGH（release 前必治理）
- ota_campaigns 双状态机（d-01）、operations 三词表（d-02/e-03）、otaprechecksvc 幻影列（e-01/e-02）、C++ 无鉴权路由（H-13）、gateway-cpp 双源码（J-05）、双 final compose（l-1）、错误码双副本（C-01）、canonical 被 shadow（cc-14）。

---

## 4. 使用方式

- **Agent 新建前**：查 §2 对应行 → 若对象存在，复用 canonical；若不存在，按 VERSION RULE 在 CANONICAL SOURCE 中申请，经 CHANGE CONTROL 批准后登记。
- **Agent 发现冲突**：按 §1.5 停止并升级，附证据（PATH/REF/COMMIT/SHA256）。
- **治理冻结动作**：本矩阵为 PROPOSED；每个 IDENTITY CLASS 的 OWNER 逐行批准后才生效（批准后在该行标注 RATIFIED + 日期）。
- **与既有治理文件的关系**：RM2_MIGRATION_LINE_DECISION（迁移线）、ADR-012/CR-008（KERI-Besu 架构）、CR-009（backend truth protocol set）保持有效；本矩阵为其统一"身份注册层"。

---

## 5. 交付说明

- 本矩阵与 01..18 矩阵、FINAL_CANONICAL_IDENTITY_AUDIT_REPORT.md 同目录（evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/）。
- 全部内容来自 STRICT READ-ONLY 调查；未修改任何代码/迁移/协议/CR/ADR/DB/compose/manifest。
- 103–108 canonical 内容仍由 KERI_WORKLINE 决定；本矩阵不指定任何 canonical。
- 下一步建议：由规划/收敛 Agent 将 §3 CRITICAL 清单逐项转为任务卡（每项含 owner、canonical 选型依据、验收=registry 登记），并推动 §2 各行 RATIFIED。