# FIX-PROJECTION-01 最终报告（投影生产接线）

> 任务: t_19fdce2aefa2c | 角色: chain-dev (实现) | 分支: main | HEAD: a7aeda1
> 父提交: c0f6177 (WP-PROJECTION) | 关闭: audit-PROJECTION FIND-1 (MAJOR)
> 完成标准状态语义: **PRODUCTION-WIRED**

## 1. 变更说明（治理依据）

### 改了什么（文件级）
- **新增 `cmd/projection-worker/main.go`**：生产 daemon，同时拥有两个生产入口：
  - INGRESS：经 `projectioningest.Ingestor`（`projection.NewProjector` + `Project` 的生产调用方）
    消费权威 finalized 事件流（归档证据或 live Besu 终局门）→ 幂等 inbox → 域 projector → MySQL 读模型。
  - QUERY：`projectioningest.QueryServer`（`ReadDerivedState` 的生产调用方）HTTP 对外
    `GET /projection/state?domain=<d>&subject=<s>`。
  - 源模式：`archived`（归档 JSON，可复现/重建）或 `besu`（live eth_getLogs+终局门，接口已接并编译）。
  - 运行模式：`WORKER_RUN_ONCE=true` 单次 ingest 后退出（bounded，无挂起）。
- **新增 `internal/projectioningest/`**：ingestor.go（Event Ingestor 启动入口，生产调用 Project）、
  query.go（ReadDerivedState 对外 HTTP 入口）、source.go（归档 + Besu EventSource 构造）、
  单元/接线集成测试、归档 fixture。
- **新增 `internal/config/projection.go` + `config.go` 接线**：`Projection ProjectionConfig` 字段，
  PROJECTION_SOURCE_MODE / ARCHIVE_PATH / CONTRACT / FROM_BLOCK / FINALITY_DEPTH / BLOCK_WINDOW /
  TOPIC0 / QUERY_ADDR / CURSOR_NAME 配置，复用现有 DATABASE_URL / CHAIN_ID / OTA_WORKER_POLL_MS。
- **修改 `internal/projection/projector.go`（缺陷修复）+ `projection_unit_test.go`（新测试）**：
  见 §3 缺陷。

### 治理依据
- 授权门禁：kanban 卡 t_19fdce2aefa2c（team-lead 指派 chain-dev，run55），body 显式要求"实现生产接线"、
  单 commit、证据七件套 + final-report。team-lead 08-08 处置：① commit 已实现代码 ② 补七件套 ③ daemon 必须
  有退出/超时机制 ④ rg 复核生产调用方。
- 无新增数据库迁移（投影 schema 复用已 A1 登记的 up76）；无公共接口/协议契约/依赖版本变更。
- 修改已接受的 `internal/projection`（WP-PROJECTION c0f6177 提交）属于**生产缺陷修复**（AGENTS.md 规则 8），
  由本次生产 daemon 端到端复现暴露，非范围蔓延。

## 2. 信任边界与攻击面
- MySQL 仅为查询投影，非权威源：每行由 accepted finalized 链事件折叠；无业务层直写最终状态路径。
- 终局由 EventSource 断言（live Besu `ClassifyLogFinality` 或归档 fixture 已提交终局）；projector 拒绝非终局事件（fail-closed）。
- 幂等键（chain_id+contract+tx_hash+log_index+event_signature）端到端保留；inbox 唯一约束保证
  DELETE->replay->reconstruct 确定性。域 event_id 存 64 字符 sha256(idempotencyKey) 摘要，可重新推导。
- QueryServer 只读：非法 domain 400；未投影 subject 返回 state:null；错读返回 500。无写入面。

## 3. 缺陷（本次端到端暴露并修复）
**PROD-DEFECT（MAJOR）**：canonical 域事件表 `event_id VARCHAR(64)`（由 up68/up69/up72 声明；
up76 `CREATE TABLE IF NOT EXISTS` 对已存在表是 no-op，不会加宽），而 projector 把完整幂等键
（~94+ 字符）写入 event_id → "Data too long for column 'event_id'"。此前单元/接线集成测试用
VARCHAR(128) 镜像掩盖了此不匹配，故真实生产 daemon 在 canonical schema 上无法折叠。
**修复**：`projection.EventID` 返回 sha256(idempotencyKey) 的 64 字符十六进制摘要作为域 event_id；
完整幂等键仍在 inbox（`chain_event_inbox`, idempotency_key VARCHAR(512）。审计者可重算 event_id。
inbox/幂等/重建语义不变（指纹 0xf68ecf...22b2c 与审计基线一致）。

## 4. 怎么验证（正式命令 + 输出摘要，可重跑）
见 `commands.txt` 与 `stdout/`、`manifest.json`。关键复现：
- `go build ./...` / `go vet ./...` → exit 0。
- 单元（-count=1）：chain/projection/projectioningest 全 ok。
- real-DB 集成（-tags=integration，AEGIS_TEST_MYSQL_DSN 指向 aegisdrive-rm2-mysql）：
  - `TestProjection_IngestThenRebuild`：projected=9 inbox=9 fp=0xf68ecf...22b2c，DELETE->replay 等价，业务查询恢复。4/4 PASS。
  - `TestProjectionWire_ProductionIngressAndQuery`：ingress projected=5, pass2 duplicates=5,
    query v2x=HIGH foundation=KERI_VERIFIED。PASS。
- canonical up76 real-DB：PASS（全链 1..76）。
- 生产 daemon（内置二进制 projection-worker.exe）：
  - once 模式（WORKER_RUN_ONCE=true）：`pass=1 projected=5 duplicates=0 events=5 cursor_block=17` → `projection-worker stopped`，轻量退出，无挂起。
  - 持久模式 serving：`GET /projection/state?domain=v2x&subject=veh-002` → `{"state":{"tier":"HIGH"}}`；
    `?domain=foundation&subject=did:keri:EKdr...fa1` → `{"state":{"status":"KERI_VERIFIED"}}`；
    `?domain=bogus` → HTTP 400。
  - 真实 MySQL 投影行：inbox=5, foundation=1 (event_id len=64), legitimacy=1, v2x=2, evidence=1, chain_projection_state=3。
- rg 生产调用方复核：`cmd/projection-worker/main.go:67 NewProjector`；4 个非测试文件 import internal/projection；
  ingestor.go:163 `.Project(...)`、query.go:92 `.ReadDerivedState(...)`。

## 5. FIND-1 关闭判定
FIND-1（MAJOR，生产接线不可复现）关闭：internal/projection 现在有明确生产调用方
（daemon main + Ingestor + QueryServer），且端到端投影查询可复现（归档证据 → 真实 MySQL 读模型 → HTTP 查询）。

## 6. 诚实的限制（NOT 注水）
- live Besu eth_getLogs+QBFT 终局路径：已接生产接线并编译，但本环境无 live Besu；以归档证据 fixture 验证
  折叠/查询真实落库。besu LogRouter 由部署方按合约 ABI 提供（main.go 注释如实注明）。
- daemon 持久模式（WORKER_RUN_ONCE=false）由启动 shell 生命周期终止；once 模式是有界/可退出验证路径
  （满足团队"勿再挂起"要求）。
- 共享测试 DB 交叉污染：`internal/projection` 与 `internal/projectioningest` 集成测试共享物理表名，
  单次 `go test` 同跑两包会因残留状态偶发 FAIL；各自独立跑均 PASS（既有测试卫生限制，非代码缺陷）。
