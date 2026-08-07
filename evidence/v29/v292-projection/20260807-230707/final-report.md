# WP-PROJECTION — 链事件投影 final-report（G4-PROJECTION）

任务卡 : t_19fdca148d725 (chain-dev)
角色   : chain-dev（联盟链开发工程师，实现）
依据   : V2.9.2 spec §96.2 Projector 架构 + §101.1 G4-PROJECTION + 规范优先级 #12
         + 2026-08-07_v292_workbreakdown_plan.md + governance-preapprovals A1
状态   : REAL-DB-VERIFIED（G4-PROJECTION 三点全 PASS）

## 1. 做了什么（文件级）

| 文件 | 变更 |
|---|---|
| apps/cloud-workers-go/internal/chain/events.go | **新增** G4 入口原语：`GetLogs`（eth_getLogs）+ `ClassifyLogFinality`（QBFT 终局门，fail-closed）+ block-tag 解析 + keccak topic。 |
| apps/cloud-workers-go/internal/chain/events_test.go | **新增** 5 项单元测试（终局门 fail-closed、archived 无头终局、removed 拒绝、block tag、topic）。 |
| apps/cloud-workers-go/internal/projection/event.go | **新增** 投影规范化 `ChainEvent`（含 §96.2 幂等键五字段）+ `Domain` 枚举（foundation/legitimacy/digitalkey/ota/v2x/evidence/transition）+ sqlDB 接口。 |
| apps/cloud-workers-go/internal/projection/source.go | **新增** `EventSource` 权威事件源接口 + `ArchivedEventSource`（明确归档证据路径）+ `sortFinalizedEvents`（拒绝未终局事件，fail-closed）。 |
| apps/cloud-workers-go/internal/projection/inbox.go | **新增** `IdempotentEventInbox`（MySQL，INSERT IGNORE + 唯一 idempotency_key）+ 游标 + ProjectionFingerprint。 |
| apps/cloud-workers-go/internal/projection/projector.go | **新增** `Projector`：终局事件 → 幂等收件箱 → 7 域投影折叠 → MySQL 读模型；`EmptyProjection`（DELETE）+ `Rebuild`（DELETE→replay→row/byte 等价断言）。 |
| apps/cloud-workers-go/internal/projection/domains.go | **新增** `foldDerived`：foundation/legitimacy/digitalkey/v2x 逐主题派生读状态写 `chain_projection_state`（替代 4 内存 Store 的生产化接线）；ota/evidence/transition 以事件日志为投影。 |
| apps/cloud-workers-go/internal/projection/projection_unit_test.go | **新增** 6 项纯单元测试（幂等键展开、排序拒绝、archived 终局、派生折叠）。 |
| apps/cloud-workers-go/internal/projection/projection_integration_test.go | **新增** real-DB 集成测试（ingest→project→rebuild 全链路 + 3 个 fail-closed 攻击路径）。 |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | **追加** 迁移 **up76** `create_chain_event_inbox_and_cursor_tables`：`chain_event_inbox`/`projection_cursor`/`chain_projection_state` + 7 域 `*_chain_events` 读模型。 |
| apps/cloud-api-go/internal/infrastructure/migrations/up76_integration_test.go | **新增** up76 real-DB 迁移验证。 |
| evidence/v29/governance-preapprovals.md | **登记 A1**：up76 取用 + 语义说明。 |

## 2. 为什么（设计依据）

- V2.9.2 规范 #12：不再新增权威对象；MySQL 只是查询投影非权威源。
- §96.2 Projector 链：Besu Finalized Event → Chain Event Ingestor → Idempotent
  Event Inbox → Domain Projector ×7 → MySQL Read Model。幂等键 = chain_id +
  contract_address + tx_hash + log_index + event_signature。
- G4-PROJECTION 三点：MySQL projector 真实运行；重放权威事件可完整重建；删除
  投影库后业务查询可恢复。
- 4 个内存 Store（identityfoundation store.go / digitalkeyv29 memory.go /
  legitimacy store.go / v2xclosure store.go）的投影语义被逐域折叠进 MySQL
  `chain_projection_state`，作为其生产替代的接线实现（§96.2 "或者作为其生产替代
  的接线实现"）。MySQL 永不接受业务层直接"写最终态"——每行都是由已接受的终局链事件
  折叠而来（§53.3）。
- 权威事件源采用"明确归档证据"路径（`ArchivedEventSource`）：本环境 Besu 未运行，
  故使用提交的归档终局事件流做确定性重建验证；归档与实时路径共享同一投影机制（唯一
  差异在入口原语，实时路径由 internal/chain unit 覆盖）。

## 3. 怎么验证（正式命令 + 输出摘要）

环境：Go 1.24.13；real MySQL `aegisdrive-rm2-mysql`（127.0.0.1:33308，
aegisdrive_rm2_test，TEST-ONLY 凭据）；AEGIS_TEST_MYSQL_DSN 显式注入。

- go build ./...   （workers 与 api） exit 0
- go vet ./...      （workers 与 api） exit 0
- go test ./internal/chain/ ./internal/projection/（单元，无 DB） ALL PASS
- go test -tags=integration -run TestProjection ./internal/projection/ -v
  4/4 PASS：
    TestProjection_IngestThenRebuild          PASS（projected=9 inbox=9
      fp=f68ecf…22b2c domainRows=9，DELETE→replay 后 row/fingerprint 等价，
      业务查询恢复，游标推进）
    TestProjection_RejectsNonFinalized        PASS（非终局事件拒绝，fail-closed）
    TestProjection_RejectsIncompleteIdempotencyKey PASS
    TestProjection_UnknownDomainRejected      PASS
- go test -tags=integration -run TestUp76RealDB ./internal/infrastructure/migrations/ -v
  PASS（全链 up1..up76 真实 DDL 运行 + 3 表 + 7 域表存在 + 唯一 idempotency 索引 + 幂等，21~26s）

完整 stdout/日志见本目录 stdout/ 与 commands.txt。

## 4. G4-PROJECTION gate 验收

- [x] MySQL projector 真实运行   : TestProjection_IngestThenRebuild 落 9 事件行 +
      派生状态到真实 MySQL；游标推进到各域最高终局块。
- [x] 重放权威事件可完整重建      : DELETE/EMPTY 投影 + replay + row/fingerprint
      等价（fpBefore==fpAfter，domainRows 9==9）。
- [x] 删除投影库后业务查询可恢复   : ReadDerivedState 在 delete+rebuild 后返回
      KERI_VERIFIED / HIGH 派生态。

## 5. 状态语义

- projection 链（ingest→inbox→7 域投影→MySQL 读模型）: REAL-DB-VERIFIED
- 4 内存 Store 生产化接线（派生读状态表）           : REAL-DB-VERIFIED
- eth_getLogs + QBFT 终局门（实时 Besu 入口）         : UNIT-VERIFIED
  （无 Besu 实链，未做 real-chain 终局测试 → 不宣称 REAL-CHAIN）
- 迁移 up76                                            : REAL-DB-VERIFIED（A1 登记）

## 6. 诚实未覆盖 / 移交

- 实时 Besu eth_getLogs 路径仅 unit（mock RPC + 终局规则）覆盖；未接真实 Besu
  部署终局事件（本环境 Besu 未运行）——不宣称 REAL-CHAIN-VERIFIED。
- digitalkey/ota/evidence/transition 域的派生读状态实现为事件日志投影 + 浅派生
  （与内存 Store 语义对齐的最小接线），未做深度业务读模型——留待后续 WP 按需深化。
- TransitionCoordinator（§98）/ 结算反馈（G6）不属本卡范围。
- 未重写既有数据面；未占 up60-62 预留位；无 hermes-verify-* 临时脚本。

## 7. 合规

- 迁移 up76 已登记 governance-preapprovals A1。
- 无 hermes-verify-* 临时脚本（fresh 验证全用正式命令）。
- MySQL 仅查询投影，不成为权威源（每行由 accepted 终局事件折叠）。
- 新增文件 gofmt 干净；migrations.go 仅追加 up76（既有 CRLF/BOM 风格未扰动）。
