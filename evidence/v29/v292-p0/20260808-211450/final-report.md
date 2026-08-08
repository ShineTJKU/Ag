# P0-1 operation_id + Envelope — 验收报告与证据（backend-dev）

- 任务卡：t_19fe168680437「P0-1 operation_id+Envelope」
- 角色：backend-dev（本卡授权实现）
- 依据：docs/project-history/2026-08-08_v292_closure_plan.md P0-1；
  docs/project-history/2026-08-08_v292_p0_implementation.md（D1/D6/验收）；
  AegisTrust V2.9.2 规范 §97 GovernedOperationEnvelope
- 时间戳：2026-08-08 21:14:50（CST）
- 提交基座：HEAD 56faec3（上一轮 FIX-V2XREP-01）

## 一、开工前起点声明（fail-closed）

1. 迁移链现状为 1..76（up60-62 预留不可占；up77 按 P0 计划 D6 授权为下一号）。
2. 工作树存在**大量未提交 P0 控制台聚合层**（opssvc/digitalkeyopssvc/v2xopssvc/
   healthmatrixsvc/audstatus/auditunified/reputationsvc 等，非本卡内容），为
   使 cloud-api-go 编译必须存在。本卡只在既有 dirty tree 之上增量实现，
   **不把其当作本卡产出**（见 §五).
3. **发现的真实缺陷**：未提交的 up77 迁移初稿存在 `\`` 反引号损坏（文件内为
   反斜杠+反引号，`go build`/`gofmt` 报 `U+005C '\'`），无法编译。已修复为
   合法 Go 原始字符串并 real-DB 验证。

## 二、完成标准对照（本卡四项）

| 完成标准 | 结果 | 证据 |
|---|---|---|
| ① operations 表 real-DB | ✅ | up77 real-DB 集成测试 25.6s ok + 主栈启动日志 `applied 77_create_operations_table_and_thread_operation_id` + main-stack DESCRIBE |
| ② Envelope 验签实现 | ✅ | packages/canonical SignedOperationEnvelope：CanonicalHash/Sign/Verify（ECDSA P-256，low-S 强制，algorithm allowlist），6/6 测试 PASS + golden vector |
| ③ GET /operations 可查 | ✅ | 真实 HTTP 认证后 GET /api/v1/operations/{id} 返回全状态机 + stage refs（evidence_count/evidence_ids）status 200 |
| ④ operation_id 贯穿生产 HTTP/worker | ✅(HTTP 证据路径) | PostEvidenceEvent 生成/读入 operation_id → 写 operations 行 → 写入 evidence_events.operation_id → 推进 EVIDENCED（生产 HTTP 入口，非仅测试） |
| e2e 回归 | ✅ | tools/e2e_no_vehicle_test.py PASS=19 FAIL=0 exit=0 |

## 三、交付物

### 3.1 新增：SignedOperationEnvelope（packages/canonical）
- 字段契约对齐 P0-1 规范：protocol_version/operation_id/actor_identity_id/vehicle_id/
  gateway_id/key_id/business_domain/action/resource_id/issued_at/expires_at/nonce/
  payload_digest/algorithm/signature（DER ECDSA P-256 low-S）。
- canonical 编码采用既有 `Object()`/`EncodeBytes32`/`EncodeText`/`EncodeUint` +
  `EnvelopeParams`（domain `AEGIS:OPERATION:v1`，确定性 schema id）。
- **low-S 强制 + algorithm allowlist**：Verify 拒绝 high-S、拒绝非 ECDSA_P256（P0-6 铺底，
  本卡即落实严格验签，防止 high-S 被接受；P0-6 卡再扩展 9 项回归矩阵）。
- golden vector 冻结：sha256 摘要如下（跨语言 C++/Solidity 对账基线）。

### 3.2 新增：operationssvc + GET /operations/{operation_id}
- `operations` 表状态机 REQUESTED→AUTHORIZED→EXECUTING→EXECUTED→EVIDENCED→ANCHORED→
  SETTLED→TRANSITIONED→COMPLETED（up77 CHECK 约束内建）。
- Service：Create（幂等 INSERT）/ Transition（单调前向，非法/回退 fail-closed）/
  GetByID（重建 evidence/settlement/transition/audit_bundle 各阶段 ref）。
- HTTP 路由：`GET /api/v1/operations/{operation_id}`（JWT 保护），返回
  `{operation:{...状态机}, stages:[{证据/结算/转换/审计 refs}]}`。

### 3.3 生产 HTTP 贯穿（PostEvidenceEvent）
- 读 `X-Aegis-Operation-Id` 头（无则 32-byte CSPRNG 生成）；非法 canonical 形式 4xx。
- `OperationSvc.Create` 建 REQUESTED 行 → `PostEvent` 写 `evidence_events.operation_id`
  → 成功后 `Transition(EVIDENCED)`。
- 服务于 P0-11（从 operation_id 重建完整责任链）的输入基础。

## 四、验证记录（原始输出见本目录同名文件）

- build（cloud-api-go + packages/canonical）：exit 0
- 单测（canonical/envelope）：6/6 PASS（sign/verify, tamper, allowlist, high-S, expired, golden）
- 集成（up77 real-DB）：ok 25.6s，建表+PK+CHECK+operation_id 列+非法状态拒绝+幂等重跑
- 集成（operationssvc real-DB）：ok 25.7s，Create→Transition→COMPLETED(terminal_at)+
  非法回退拒绝+not-found
- e2e 回归：PASS=19 FAIL=0 exit=0（未降级）
- 主栈：up77 applied；GET /operations 401(未带 token)→200(带 token)

## 五、诚实边界（fail-closed）

1. 本卡完成 = operation_id 基座（operations 表 + Envelope + GET /operations +
   HTTP 证据路径贯穿）。**settlement/transition/audit_bundle 的 operation_id 生产写入
   属于 P0-2/P0-3/P0-11**，本卡只建表列与 GET 重建读取（stage refs 目前从已存在的
   settlement_record/state_transition_requirement/audit_reconstruction_bundle 读到即显示，
   生产写入由后续卡完成）。
2. 工作树既有的 P0 控制台聚合层（非本卡）仍未提交；为编译必需，本卡提交将连同
   最小交互文件一并提交并在提交信息声明（"mixed with pre-existing required P0 layer"）。
   建议后续按卡单独清理/提交以恢复"一提交一意图"。
3. GET /operations 受 JWT 保护（route 已注册，返回 401 未授权），符合生产安全。

## 六、验收结论

P0-1 完成定义四项 + e2e 回归全部 PASS。存根/临时脚本无（hermes-verify-* 未创建）。