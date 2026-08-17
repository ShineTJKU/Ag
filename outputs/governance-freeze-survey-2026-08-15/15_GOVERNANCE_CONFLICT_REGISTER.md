# 15 — GOVERNANCE CONFLICT REGISTER（治理冲突登记册）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

TYPE：MULTI_AUTHORITY / MULTI_WRITER / STATE_COLLISION / TRANSITION_BYPASS / PROTOCOL_MISSING / PROTOCOL_AMBIGUOUS / PROTOCOL_CONFLICT / DOC_DRIFT / MIGRATION_CONFLICT / DEPLOYMENT_OWNERSHIP_GAP。
证据来源：DIRECT / ARCHIVED-20260815 / UNKNOWN。

| ID | OBJECT | SOURCE A | SOURCE B | TYPE | RUNTIME IMPACT | SECURITY IMPACT | BLOCKS FREEZE? | REQUIRED DECISION | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| CONFLICT-01 | Evidence ANCHORED | evidence_integrity_contract 定义 | anchor worker 实现（无 code 守卫） | PROTOCOL_CONFLICT | 伪 ANCHORED 记录 | 审计链零证明 | **YES** | 冻结 T1 定义 + fail-closed 实现 | ARCHIVED EV-01 |
| CONFLICT-02 | Evidence 写者 | 契约（隐含单写口） | 三写者（PostEvent/ingest/batch + 声誉 raw INSERT） | MULTI_WRITER | 哈希链基线不一 | 完整性弱化 | **YES** | 冻结 T2 单写口 | ARCHIVED EV-03/V2X-F06 |
| CONFLICT-03 | vehicles.status（ACTIVE） | 生命周期语义 | fleet 可用性语义 | STATE_COLLISION | 假在线/假 ACTIVE | 身份/状态误导 | **YES** | 冻结 T4 分离 | ARCHIVED VEH-F02/F04 |
| CONFLICT-04 | OTA campaign 状态 | /start → STARTED | /actions START → RUNNING | STATE_COLLISION（同对象双词汇） | action 启动的活动无法 key-grant（403） | 授权阻断 | **YES** | 冻结 T5 单一状态机 | ARCHIVED OTA-F04 |
| CONFLICT-05 | Effective Authority 投影 | KERI 上游定义 | console 投影标注 AUTHORITATIVE | PROTOCOL_MISSING + MULTI_AUTHORITY | 合成行可呈现为权威 | 身份伪造风险 | **YES** | 冻结投影边界 + 读取校验 | ARCHIVED VEH-F10 |
| CONFLICT-06 | chain_confirmed/chain_connected | （应来自链） | 硬编码 true | PROTOCOL_MISSING | 假绿 | 误导安全判断 | **YES** | 冻结 T1/T3 真值语义 | ARCHIVED DK-F2/EV-04 |
| CONFLICT-07 | Migration 版本 | 源码（≤102） | live DB（104；60-63、103-104 不在源码） | MIGRATION_CONFLICT | schema 漂移不可复现 | 未来迁移冲突 | **YES** | 冻结版本分配政策 + 对齐 | ARCHIVED V2X-F12 |
| CONFLICT-08 | Settlement 终态 | operations 16 态定义 | settlement worker 不存在 | DEPLOYMENT_OWNERSHIP_GAP | 终态不可达 | 结算缺失 | **YES**（终态冻结依赖） | 部署 owner + 语义 | ARCHIVED WG-01 |
| CONFLICT-09 | CR 注册表状态 | README（CR-009 AUTHORIZED、010-015 SUBMITTED） | CR 文件本身（未跟踪；提案声明 PROPOSED/NOT IMPLEMENTED） | DOC_DRIFT + MULTI_AUTHORITY | 治理状态不可信 | 变更门禁失效 | **YES** | 注册表与文件对齐 + 提交跟踪 | DIRECT：README vs 提案头 |
| CONFLICT-10 | RBAC | permission 模型（CR-002） | 读取面未应用（Auth-only） | PROTOCOL_MISSING | PII 暴露 | **高风险** | **YES** | 冻结读取面 RBAC 覆盖 | ARCHIVED GOV-AUTHZ-01/02 |
| CONFLICT-11 | OTA mutation 鉴权 | （应鉴权） | 3 路由零鉴权 | PROTOCOL_MISSING | 匿名可写 | **高风险** | **YES** | 冻结 API 鉴权矩阵 | ARCHIVED OTA-F02 |
| CONFLICT-12 | DK grant 链上真实性 | gateway profile 声称 chain-confirmed | 无链上锚定 | PROTOCOL_CONFLICT | 假确认 | 授权误导 | YES | 冻结 DK 授权链上语义 | ARCHIVED DK-F2/F3 |
| CONFLICT-13 | trust_events 时间线 | 文档称 canonical 源 | ops 决策不写 | PROTOCOL_AMBIGUOUS | 时间线不完整 | 审计缺口 | PARTIAL | 冻结 V2X 决策→时间线映射 | ARCHIVED V2X-F04 |
| CONFLICT-14 | KERI 控制 outbox | 上游写者（kb05-e3-worker） | 仓库代码无引用 | DEPLOYMENT_OWNERSHIP_GAP | outbox 永不结算 | 控制面悬空 | YES | 明确外部写者边界 | ARCHIVED FS-10 |
| CONFLICT-15 | 失败语义 | HTTP 200 语义 | 副作用未发生（8 类） | PROTOCOL_MISSING | 假成功 | 误导操作 | **YES** | 冻结 T6 副作用语义 | ARCHIVED DK-F8/V2X-F07/OTA-F08/EV-08 |
| CONFLICT-16 | API 契约文档 | api_interface_registry.md（124 路由） | 实际路由（162） | DOC_DRIFT | 治理引用误导 | 低 | PARTIAL | 注册表重写 | ARCHIVED FS-04 |
| CONFLICT-17 | gateway 执行结果 | EXECUTED/EVIDENCED 语义 | SIMULATED 执行 / nil EvidenceService | PROTOCOL_CONFLICT | 假终态 | 误导 | YES | 冻结执行结果语义 | ARCHIVED WG-05/OTA-F09 |
| CONFLICT-18 | control_states 写者 | 控制面 | 仓库外写者 + 合成行 | MULTI_WRITER | 数据污染 | 身份误导 | YES | 冻结写者边界 | ARCHIVED FS-10/VEH-F10 |
| CONFLICT-19 | 规范状态常量（internal/protocol/states.go） | apps/cloud-api-go/internal/protocol/states.go（自称权威） | apps/cloud-workers-go/internal/protocol/states.go（同值重复声明） | MULTI_AUTHORITY（重复规范源；CR-009 PIA-01 议题） | 双份常量漂移风险（EvidenceState*/BatchState*/OTAPhase*/V2XStatus* 逐字重复） | 状态语义双源 → 越权重定义风险 | **YES** | PIA-01：packages/protocol 单一 Go 实现源（ADR_REQUIRED） | DIRECT（HEAD 核验）：cloud-api states.go:10-26,30-43,47-52 vs cloud-workers states.go:10-26,30-43,55-60,96-101 |

## COUNT SUMMARY

```text
CONFLICT_COUNT = 19
MULTI_AUTHORITY_COUNT = 3（CONFLICT-05、09、19）
MULTI_WRITER_COUNT = 2（02、18）
STATE_COLLISION_COUNT = 2（03、04）
TRANSITION_BYPASS_COUNT = 0（本册；见 05 号矩阵 7 项）
PROTOCOL_MISSING_COUNT = 7（05、06、10、11、15 + 关联）
PROTOCOL_AMBIGUOUS_COUNT = 1（13）
PROTOCOL_CONFLICT_COUNT = 4（01、12、17 + 关联）
DOC_DRIFT_COUNT = 2（09、16）
MIGRATION_CONFLICT_COUNT = 1（07）
DEPLOYMENT_OWNERSHIP_GAP_COUNT = 2（08、14）
BLOCKS_FREEZE_YES_COUNT = 16
BLOCKS_FREEZE_PARTIAL_COUNT = 2
```
