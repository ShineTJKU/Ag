# 00 — AUTHORITY SOURCE INVENTORY（权威源全仓发现）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

## 证据来源约定（本系列矩阵通用）

- **DIRECT** = 主 Agent 在 AUDIT_HEAD `67e8ef23` 直接核验（git、文档、目录、注册表、文件内容）。
- **ARCHIVED-20260815** = 引自 `evidence/current/AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815/2026-08-15-05-09-02/`
  （该审计在 HEAD `5e55621f` 执行；路径/行号为该时点事实，冻结前须在 `67e8ef23` 重核）。
- **UNKNOWN** = 未能证明。

## A. Governance 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 操作铁律 | docs/governance/policies/operating-policies.md | GOVERNANCE_DECISION | 状态语义/CR 门禁/证据规则 | committed | DIRECT 读取；十条铁律+权威源优先级+五维状态 |
| 边界契约 | docs/governance/policies/boundary-contract.md | GOVERNANCE_DECISION | 产品/架构/任务/提交边界 | committed | DIRECT 读取 |
| 证据规范 | docs/governance/policies/acceptance-evidence.md | GOVERNANCE_DECISION | 证据归档格式 | committed | 存在；内容未在本轮逐行重读 → 行级结论 UNKNOWN |
| CR 注册表 | docs/governance/change-requests/README.md | GOVERNANCE_DECISION | CR 状态注册 | **M（未提交修改）** | DIRECT 读取；与 CR 文件本身存在漂移风险（DOC_DRIFT，见 15/16） |
| CR-009 | docs/governance/change-requests/CR-009-backend-truth-protocol-set.md | PROPOSED_ONLY | 后端真实性协议冻结提案 | **未跟踪（??）** | 文件存在；注册表声称 AUTHORIZED；提案正文声明 PROPOSED/NOT IMPLEMENTED/NOT ACCEPTED |
| CR-010..015 | docs/governance/change-requests/CR-10-backend-truth-1.md .. CR-15-backend-truth-6.md | PROPOSED_ONLY | T1..T6 协议修订提案 | **未跟踪（??）** | 注册表称 SUBMITTED；正文状态需逐文件重读（16 号矩阵） |
| 提案总纲 | docs/governance/change-requests/BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md | PROPOSED_ONLY | T1..T6+PIA-01 规范输入 | **未跟踪（??）** | DIRECT 读取头部：PROPOSED、PRE-IMPLEMENTATION、NOT IMPLEMENTED、NOT ACCEPTED；基线 5e55621f |
| 前端真值提案 | docs/governance/change-requests/CR-FE-TRUTH-前端真值契约.md | PROPOSED_ONLY | 前端真值契约 | **未跟踪（??）** | 存在；内容未读 → UNKNOWN |
| ADR-011 | docs/governance/decisions/ADR-011-KERI-GO-REPLACEMENT.md | GOVERNANCE_DECISION | KERI Go 替代决策 | committed | 存在；内容未读 → 细节 UNKNOWN |
| ADR-012 | docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md | GOVERNANCE_DECISION | KERI-Besu 双最终性控制平面 | committed | 存在；内容未读 → 细节 UNKNOWN（17 号矩阵依据） |
| ADR-013 | docs/governance/decisions/ADR-013-backend-truth-protocol-architecture.md | PROPOSED_ONLY | 后端真值协议架构 | **未跟踪（??）** | 存在；正文未读 → 状态 UNKNOWN/PENDING |
| 治理关闭政策 | docs/governance/decisions/CR-2026-0814-RM2-GOVERNANCE-CLOSURE.md | GOVERNANCE_DECISION | 治理关闭阶段规则 | committed | 存在；内容未读 → UNKNOWN |
| 审计目录 | docs/governance/audits/** | DERIVED_DOC | 历史审计结论 | committed | 未枚举 |

## B. Protocol 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 证据完整性契约 | docs/protocols/evidence_integrity_contract.md | BINDING_PROTOCOL | Evidence 写入/哈希链/锚定 | committed | 存在；CR-011 拟修订（T2 Evidence Ingress Authority） |
| 运行状态契约 | docs/protocols/runtime_status_contract.md | BINDING_PROTOCOL | 运行时状态/chain 语义 | committed | 存在；CR-010 拟修订（T1 Anchor Finality） |
| OTA 安装响应契约 | docs/protocols/ota_install_response_contract.md | BINDING_PROTOCOL | install response 语义 | committed | 存在；CR-014 拟澄清 scope |
| 网关签名请求契约 | docs/protocols/gateway_signed_request_contract.md | BINDING_PROTOCOL | 签名请求/GSIG | committed | 存在 |
| 网关身份契约 | docs/protocols/gateway_profile_identity_contract.md | BINDING_PROTOCOL | 网关身份 | committed | 存在 |
| 网关指纹 | docs/protocols/gateway_profile_fingerprint.md | BINDING_PROTOCOL | 指纹 | committed | 存在 |
| 网络契约 | docs/protocols/docker_network_contract.md | BINDING_PROTOCOL | docker 网络 | committed | 存在 |

## C. Canonical Code 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 语义包 | packages/canonical/（go.mod） | CANONICAL_CODE | 共享语义 | committed | DIRECT 目录存在；内容未读 → 具体语义 UNKNOWN |
| 权威协议包 | packages/authorityprotocol/（go.mod） | CANONICAL_CODE | authority 协议 | committed | DIRECT 目录存在 |
| 协议内部包 | apps/cloud-api-go/internal/protocol/ + apps/cloud-workers-go/internal/protocol/ | CANONICAL_CODE | 双方自称权威的状态常量 | committed | DIRECT：`internal/protocol/states.go` 在两个 app 中逐字重复声明（EvidenceState*/BatchState*/OTAPhase*/V2XStatus*），登记 V14 / CONFLICT-19；与 packages/protocol 单源冲突是 CR-009 PIA-01 议题 |
| 领域包 | packages/{digitalkey,digitalkeyv29,evidence,evidencev29,ota,otaupgrade,v2x,v2xclosure,v2xlight,trust,lifecycle,legitimacy,identityfoundation,taplus,contractmigration,workloadbinding} | CANONICAL_CODE | 各域语义实现 | committed | DIRECT 目录存在（go.mod 列表） |

## D. Database Constraints 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 迁移实现 | apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | DATABASE_CONSTRAINT | 内嵌迁移（早期版本） | committed | DIRECT 存在 |
| 迁移单文件 | apps/cloud-api-go/internal/infrastructure/migrations/up80.go..up102.go | DATABASE_CONSTRAINT | up80..up102 | committed | DIRECT 列表（up100/101/102 存在；无 103+） |
| 迁移测试 | apps/cloud-api-go/internal/infrastructure/migrations/up*_integration_test.go | TEST_ACCEPTANCE | 迁移验收 | committed | DIRECT 列表（多版本含 guard/livecheck 测试） |
| DDL 默认值 | vehicles.status DEFAULT 'ACTIVE'（migrations.go:1519）、gateways DEFAULT 'ACTIVE'（:1531） | DATABASE_CONSTRAINT | 潜在假 ACTIVE 陷阱 | committed | ARCHIVED-20260815 VEH-F08 |
| 空迁移目录 | apps/cloud-api-go/migrations/ | UNKNOWN | 空目录 | committed | DIRECT：目录存在但无文件 |

## E. Production State Machines 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 锚定 worker | apps/cloud-workers-go/internal/anchor/worker.go:488-499 | PRODUCTION_IMPLEMENTATION | ANCHORED 提升（缺合约代码守卫） | committed | ARCHIVED EV-01 |
| 证据 ingress | apps/cloud-api-go/internal/http（PostEvent）、ingest worker raw.go:375 | PRODUCTION_IMPLEMENTATION | 三写者之一 | committed | ARCHIVED EV-03 |
| 车辆生命周期 | apps/cloud-api-go 车辆 handler（vehicle.go:596 强制 ACTIVE） | PRODUCTION_IMPLEMENTATION | 注册/绑定状态 | committed | ARCHIVED VEH-F02 |
| OTA 双状态机 | ota_extra.go:609-752（/start STARTED）vs otainstalltaskssvc:596-613（/actions START RUNNING） | PRODUCTION_IMPLEMENTATION | campaign 状态 | committed | ARCHIVED OTA-F04 |
| 操作 16 态账本 | operationssvc（canonical 16-state ledger） | PRODUCTION_IMPLEMENTATION | operations 状态机 | committed | ARCHIVED 主报告 §5 |
| settlement | internal/settlement + cmd/settlement-feedback-worker | PRODUCTION_IMPLEMENTATION | 结算终态 | committed 但从未部署 | ARCHIVED WG-01 |

## F. API Contracts 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 路由注册 | apps/cloud-api-go/internal/http/router.go（162 路由：100 GET/59 POST/1 PATCH/2 DELETE） | API_CONTRACT | 实际路由事实 | committed | ARCHIVED 主报告 §4/§8（api_inventory.md） |
| API 注册表 | docs/api_interface_registry.md | API_CONTRACT | 契约文档 | committed | ARCHIVED FS-04：文档声称 124 路由/0 PLANNED，实际 162，缺 /api/v2、/console、ops → 过时 |
| API 参考 | docs/API_REFERENCE.md | API_CONTRACT | 参考文档 | committed | 存在；一致性未逐行核 → UNKNOWN |
| CPDL 面 | /console/* 门面（CPDL 客户端） | API_CONTRACT | 前端消费契约 | committed | ARCHIVED：CPDL = PRODUCTION_WIRED + HONEST |

## G. Runtime/Deployment 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| Besu compose | deploy/besu/docker-compose.yml | DEPLOYMENT_CONTRACT | Besu 拓扑（4 validators+rpc） | committed | DIRECT 存在；ARCHIVED：chain 已重置、注册表合约无代码 |
| 生产栈 | qbft-final.yml（worker/redis 拓扑） | DEPLOYMENT_CONTRACT | 生产 compose | 未定位 | ARCHIVED WG-02 引用；路径本轮未定位 → UNKNOWN |
| 部署文档 | deploy/README.md、docs/deployment/、infra/ | DEPLOYMENT_CONTRACT | 部署权威 | committed | DIRECT 目录存在；基线 README 指向 docs/deployment/+infra/docker/（与 deploy/ 漂移） |
| 环境样例 | .env.example | DEPLOYMENT_CONTRACT | 配置源 | committed | 存在；未读 → UNKNOWN |

## H. Acceptance 类

| SOURCE | PATH | TYPE | 规范角色 | GIT 状态 | NOTES |
|---|---|---|---|---|---|
| 能力树 | docs/project-management/capabilities.yaml | TEST_ACCEPTANCE | 能力状态唯一源 | committed | DIRECT：27 切片全 CLAIMED_IMPLEMENTED、acceptance_decision=NOT_TAKEN、evidence_paths 空 |
| 证据索引 | docs/project-management/EVIDENCE_INDEX.md | TEST_ACCEPTANCE | 门禁证据索引 | committed | DIRECT：Release Gate Evidence 全部 UNKNOWN/TBD |
| 门禁清单 | docs/verification/release_gate_checklist.md | TEST_ACCEPTANCE | release gate 定义 | committed | 存在；内容未读 → UNKNOWN |
| 验收证据 | evidence/current/<TASK-ID>/** | TEST_ACCEPTANCE | dated 证据 | 未跟踪/部分 | DIRECT 目录列表（50+ 任务目录）；真实性由 12 号矩阵判定 |
| 历史审计 | evidence/current/AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815/ | DERIVED_DOC | 事实参考（HEAD 5e55621f） | 未跟踪 | DIRECT 读取 FINAL_AUDIT_REPORT.md + fake_placeholder_findings.md |
| 历史状态审计 | evidence/current/AEGISDRIVE-CURRENT-STATE-AUDIT-20260815/、PROTOCOL-LAYER-SURVEY-20260815/ | DERIVED_DOC | 参考 | 未跟踪 | 目录存在 |

## COUNT SUMMARY

```text
BINDING_PROTOCOL_COUNT = 7
GOVERNANCE_DECISION_COUNT = 7
CANONICAL_CODE_COUNT = 2（+17 个领域包目录）
DATABASE_CONSTRAINT_COUNT = 5
PRODUCTION_IMPLEMENTATION_COUNT = 7
API_CONTRACT_COUNT = 4
DEPLOYMENT_CONTRACT_COUNT = 4
TEST_ACCEPTANCE_COUNT = 5
DERIVED_DOC_COUNT = 4
LEGACY_DOC_COUNT = 1（capabilities.yaml 引用 cockpit-runtime/gateway-cpp 旧路径）
PROPOSED_ONLY_COUNT = 9（CR-009..015 + ADR-013 + 提案总纲 + 前端真值提案）
UNKNOWN_COUNT = 2（qbft-final.yml 路径、apps/cloud-api-go/migrations 空目录）
TOTAL_SOURCES = 57
```
