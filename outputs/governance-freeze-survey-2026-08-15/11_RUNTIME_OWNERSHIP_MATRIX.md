# 11 — RUNTIME OWNERSHIP MATRIX（运行时 / 部署所有权矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

证据来源：DIRECT（目录/入口点）/ ARCHIVED-20260815（进程事实，5e55621f 时点）/ UNKNOWN。
对每个进程显式区分：CODE EXISTS / WIRED / DEPLOYED / RUNNING / VERIFIED（各为 YES|NO|UNKNOWN）。

| PROCESS | CODE OWNER | DEPLOYMENT OWNER | CONFIG SOURCE | REQUIRED? | OPTIONAL? | PRODUCTION TOPOLOGY | HEALTH CHECK | CODE EXISTS | WIRED | DEPLOYED | RUNNING | VERIFIED | ACCEPTANCE GATE | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| cloud-api | apps/cloud-api-go | UNKNOWN | .env.example/configs | 是 | 否 | 生产主 API | 自检（硬编码 PASS，VEH-F11） | YES | YES | YES（历史） | **NO（EXITED 45h）** | NO | REAL_PROCESS 未过 | ARCHIVED：EXITED；VEH-F11 |
| gateway-v2 | apps/aegistrust-gateway-go | UNKNOWN | SQLite+模拟 | 是 | 否 | 网关 | UNKNOWN | YES | YES | YES（历史） | NO（2 天前跑过） | NO | 执行面 SIMULATED（WG-05） | ARCHIVED WG-05 |
| anchor-worker | apps/cloud-workers-go/cmd | UNKNOWN | compose | 是 | 否 | 链上锚定 | UNKNOWN | YES | YES | YES（历史） | **NO** | NO（旧链历史 tx，当前链不可复现 WG-06） | REAL_BESU FAIL | ARCHIVED EV-01/WG-06/WG-07 |
| evidence-worker / evidence-ingest | apps/cloud-workers-go/cmd | UNKNOWN | compose | 是 | 否 | 证据流水 | UNKNOWN | YES | YES | 历史启动 | NO | NO | REAL_DB 部分 | ARCHIVED WG-07 |
| v2x-worker | apps/cloud-workers-go/cmd/v2x-worker | UNKNOWN | compose（SyntheticProvider 生产接线 WG-04） | 是 | 否 | V2X 处理 | UNKNOWN | YES | YES | 历史启动 | NO | NO | 位置 SIMULATED | ARCHIVED WG-04/WG-07 |
| ota-worker | apps/cloud-workers-go | UNKNOWN | compose | 是 | 否 | OTA | UNKNOWN | YES | YES | **NEVER** | NO | NO | 从未部署 | ARCHIVED WG-07 |
| dk-worker | apps/cloud-workers-go | UNKNOWN | compose | 是 | 否 | DK | UNKNOWN | YES | YES | **NEVER** | NO | NO | 从未部署 | ARCHIVED WG-07 |
| telemetry-worker | apps/cloud-workers-go | UNKNOWN | compose | 是 | 否 | 遥测 | UNKNOWN | YES | YES | **NEVER** | NO | NO | 从未部署 | ARCHIVED WG-07 |
| command-worker | apps/cloud-workers-go | UNKNOWN | compose | 是（PLANNED） | — | 命令投递（模拟 WG-03） | UNKNOWN | YES | YES | **NEVER** | NO | NO | PLANNED | ARCHIVED WG-03/WG-07 |
| settlement-worker | apps/cloud-workers-go/cmd/settlement-feedback-worker | UNKNOWN | compose | 是（终态必需） | — | 结算 | UNKNOWN | YES | YES | **NEVER** | NO | NO | 从未部署（WG-01 阻断终态） | ARCHIVED WG-01/WG-07 |
| projection-worker | apps/cloud-workers-go | UNKNOWN | compose | 是（/api/v2 投影） | — | 投影 | UNKNOWN | YES | YES | **NEVER** | NO | NO | 从未运行（VEH-F15） | ARCHIVED VEH-F15/WG-07 |
| Redis | — | UNKNOWN | compose（qbft-final.yml 引用） | 是 | 否 | 队列 | UNKNOWN | n/a | n/a | YES（历史） | **NO** | UNKNOWN | 未验证 | ARCHIVED WG-02 |
| MySQL | infra/rm2-mysql | UNKNOWN | compose | 是 | 否 | 主存储 | healthy（@33308） | n/a | n/a | YES | **YES（rm2-mysql @33308）** | REAL_DB（schema/reads PASS；8 套件） | 本地 mysqld @3306 身份不明 | ARCHIVED：live 探测 |
| MinIO | — | UNKNOWN | compose | 是 | 否 | 对象存储 | UP | n/a | n/a | YES | **YES（UP）** | **NO（bucket 空）** | REAL_MINIO NOT VERIFIED | ARCHIVED OTA-F01 |
| Besu | deploy/besu（4 validators+rpc） | UNKNOWN | deploy/besu/docker-compose.yml + genesis.json | 是 | 否 | QBFT | UP | n/a | n/a | YES | **YES（UP 46min，chain 已重置）** | **NO（注册表合约无代码）** | REAL_BESU_CONTRACTS FAIL | DIRECT：compose 存在；ARCHIVED EV-01 |
| KERI verifier | packages/authorityprotocol / keri 服务 | UNKNOWN | @:8600 | 是 | 否 | 上游验证 | UP | n/a | n/a | YES | **YES（UP 2h）** | 部分（relay fail-closed PASS） | REAL_PROCESS 部分 | ARCHIVED：live 探测 |

## 关键结论

- CODE EXISTS ≠ WIRED ≠ DEPLOYED ≠ RUNNING ≠ VERIFIED：**系统性地成立**——10 个 worker 中 6 个从未部署、3 个历史启动、0 个当前运行；cloud-api/gateway-v2 当前未运行。
- DEPLOYMENT OWNER：**全部 UNKNOWN**（无声明）。
- 唯一真实运行的外部依赖：Besu（但无合约代码）、KERI verifier、MinIO（空）、rm2-mysql。
- 部署栈文件：`deploy/besu/docker-compose.yml`（DIRECT）；`qbft-final.yml`（ARCHIVED 引用，路径本轮未定位 → UNKNOWN）。

## COUNT SUMMARY

```text
PROCESS_COUNT = 16
CODE_EXISTS_YES = 12（应用）
CURRENTLY_RUNNING_YES = 4（Besu/KERI/MinIO/mysql）
NEVER_DEPLOYED_COUNT = 6（ota/dk/telemetry/command/settlement/projection worker）
DEPLOYMENT_OWNER_GAP_COUNT = 16
ACCEPTANCE_GATE_PASS_COUNT = 0（无进程通过完整 REAL_PROCESS→RESTART→FAILURE_INJECTION 门禁）
```
