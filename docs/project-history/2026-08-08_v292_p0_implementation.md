# AegisTrust V2.9.2 P0 生产闭环整改 — 详细实现规格（2026-08-08）

> 目标：脚本（`tools/e2e_no_vehicle_test.py` 及扩展）即目标验收规格。
> 完成定义六条（缺一即 IMPLEMENTED_NOT_WIRED / PARTIAL，禁写 CLOSED）：
> ①生产入口 ②非测试调用链 ③真实 MySQL/Besu/Redis ④operation_id 贯穿 ⑤Settlement 改变下一 Authorization 状态 ⑥独立 E2E 可复现
> 现状基础：docker 全栈运行中（cloud-api:8000 / besu:8545 / mysql:3307 / minio:9000）；e2e 19/0 PASS；
> `ProduceSettledTrusted`/`SettleTrusted`/`RunSettlementFeedback`/`TransitionCoordinator` 有代码有测试但**无生产调用方**（审计 NOT CLOSED）。

---

## ⚓ P0 实施决策（用户拍板，2026-08-08，冲突即 fail-closed 停止上报，禁止替代架构）

### D1. operation_id：入口生成，32-byte canonical ID
- **唯一生成点**：HTTP 请求 = Cloud API 正式接收业务请求时生成；非 HTTP 消息入口 = 第一个受信 ingress consumer 生成
- worker/Evidence/Anchor/Settlement/Transition **不得重新生成**；禁止 `deposition-<id>` 硬编码派生；禁止各业务多套 ID；禁止用 DB 自增替代
- 256-bit CSPRNG；DB `BINARY(32)`；HTTP/日志展示 64 位 hex；链上 bytes32 用同一 ID（无第二套链上 ID）
- 重试去重不依赖 operation_id：另设 `idempotency_key / request_id`，重复业务请求必须映射回原 operation_id

### D2. Settlement：独立 production daemon（settlement-feedback-worker）
- OTA/Digital Key/V2X 共用的治理终局组件，**不塞进单个 OTA handler**
- 主触发：Anchor Worker 确认真实链回执 + Evidence Batch 标 ANCHORED/FINALIZED 后，经 **DB transactional outbox** 发布 `ANCHOR_FINALIZED`（携带 operation_id/evidence_batch_id/evidence_root/tx_hash/block_number/contract_address/chain_id）
- 消费后 6 项验证：①receipt success ②block_number>0 ③所属链/genesis 正确 ④合约地址正确 ⑤anchored root==本地 evidence root ⑥达到 QBFT finality
- 通过后：Produce Settlement → 写 provenance → RunSettlementFeedback → TransitionCoordinator → 更新 authoritative state → transition evidence → operation terminal
- 必须：at-least-once consumer / operation_id 唯一约束 / settlement_id 唯一约束 / 幂等 Transition / crash-retry 不重复推进 epoch
- DB 轮询仅 recovery/reconciliation，不作主触发

### D3. live Besu：正式验收必须 4 Validator QBFT
- 开发 smoke 可单节点；**P0-7/最终验收/答辩必须 4 Validator**（V1-V4，固定 genesis/QBFT 配置）
- Validator-1 兼暴露 RPC；不要求额外 RPC-only 节点
- 验收证明：tx submitted → QBFT finalized → receipt → eth_getLogs → chain event router → Projection Worker → MySQL → 下一 Authorization 读新状态
- 单节点结果不能作为"联盟链终局"最终证据

### D4. 合约：全部重新部署（旧地址一律失效）
- 链已重建（数据卷清空）→ 旧 10 个 registry 地址全部失效
- P0-7 前：新固定 QBFT genesis → 起 4 Validator → 部署当前生产配置引用的全部合约（10 个 registry）→ 生成 deployment manifest → Cloud API/Workers/Gateway 用 manifest 更新配置
- manifest 至少：chain_id/genesis_hash/contract_name/address/deploy_tx_hash/deploy_block/runtime_code_hash/ABI-version-hash/timestamp
- 启动校验：`eth_getCode(address) != empty`（建议 runtime_code_hash 比对）；旧地址在新链不存在 → **启动 FAIL/BLOCKED**，禁 fallback

### D5. low-S：发送端+验证端同时改，不保留 high-S 兼容
- 顺序：①改所有生产 signer（含 gateway-cpp）签名后 low-S normalization ②cross-language vectors（C++/Go 对同一 canonical payload 规则一致）③verifier 强制 `0<r<n` 且 `0<s<=n/2`，high-S 一律 DENY ④切换生产验证规则
- 回归 9 项：VALID_LOW_S→ALLOW / VALID_HIGH_S→DENY / MALFORMED_DER→DENY / R_ZERO→DENY / S_ZERO→DENY / WRONG_KEY→DENY / BODY_MUTATED→DENY / NONCE_REPLAY→DENY / EXPIRED→DENY
- 若 gateway-cpp 现产 high-S：先修 signer 再开严格 verifier；**禁止为兼容永久接受 high-S**

### D6. migration：下一号 up77
- 正式迁移已到 up76 → P0-1 新对象从 **up77** 开始；不占 60-62、不复用 63
- 可顺序 up77/78/79；**不得修改已执行过的旧迁移文件**
- 第一批 up77 建议：operations + operation_id 唯一约束/index + operation provenance 字段

### D7. E2E：验收脚本与 Demo Runner 分开，走同一生产路径
- **Canonical Acceptance E2E**（优先，Gate/CI/独立复现）：直接调正式 HTTP/Redis/MySQL/Besu 生产入口，不绕生产 wiring 直调 internal library；自动验证 operation_id→auth→exec→evidence→anchor→settlement→transition→新状态→二次授权受影响→AuditBundle；退出码真实（PASS=0）
- **Demo Runner**（E2E 全 PASS 后建）：一键启动场景/格式化展示/拉真实 operation/AuditBundle；**不得有独立业务实现**，只调同一正式 API
- 验收与答辩是两个 presentation layer，底下只有一条真实 production path

### D8. CLOSED 判据（12 条，任缺一条不得标 CLOSED/PASS）
1. 有正式 HTTP/daemon/stream ingress
2. 非测试代码完整 production call chain
3. operation_id 从入口到 AuditBundle 不变
4. 使用真实 Redis/MySQL/**4-validator Besu**
5. Evidence 有真实 Merkle root
6. Anchor 有真实 success receipt + block number + finality
7. Settlement 有生产数据库记录
8. TransitionCoordinator 由生产调用
9. authoritative state 真正变化
10. 下一次 Authorization 能观察到该变化
11. canonical E2E 从生产入口可独立复现
12. AuditBundle 能用 operation_id 重建整个过程
   不满足 → 只能标 PARTIAL / IMPLEMENTED_NOT_WIRED / BLOCKED / 对应真实状态

---

## P0-1 operation_id + Envelope（backend-dev）— 系统闭环主键

**在做什么**：把 `operation_id` 从"测试/库内字段"变成**生产贯穿主键**，并用一个统一签名信封替代三个业务各自拼签名字段。

**为什么**：审计 MAJOR——operation_id 只进 EvidenceRecord/AuditBundle，生产 HTTP/worker 未贯穿；ENVELOPE-01 是 PROPOSED 未接线。没有 operation_id，就无法从一次业务请求重建完整责任链（演示只能给 tx_hash）。

**详细设计**：
1. **operations 表**（新迁移，up77 或 A1 登记）：
   ```sql
   CREATE TABLE operations (
     operation_id   VARCHAR(66) PRIMARY KEY,   -- 不可变
     business_type  VARCHAR(32) NOT NULL,      -- OTA | DIGITAL_KEY | V2X
     subject_id     VARCHAR(128) NOT NULL,
     status         VARCHAR(24) NOT NULL,      -- REQUESTED..COMPLETED 状态机
     created_at     DATETIME NOT NULL DEFAULT NOW(),
     terminal_at    DATETIME NULL
   );
   -- 配套：authorization_decisions.operation_id / evidence_events.operation_id /
   --        settlements.operation_id / state_transitions.operation_id（新增或扩列）
   ```
2. **SignedOperationEnvelope**（Go struct，三业务共用 canonical signing contract）：
   ```go
   type SignedOperationEnvelope struct {
     ProtocolVersion string   // "v1"
     OperationID     string
     ActorIdentityID string
     VehicleID       string
     GatewayID       string
     KeyID           string
     BusinessDomain  string   // OTA/DIGITAL_KEY/V2X
     Action          string
     ResourceID      string
     IssuedAt        int64
     ExpiresAt       int64
     Nonce           string
     PayloadDigest   []byte   // sha256(canonical payload)
     Algorithm       string   // ECDSA_P256
     Signature       []byte   // DER
   }
   ```
3. **GET /operations/{operation_id}**：返回状态机全历程 + 各阶段 ref（evidence/anchor/settlement/transition）。
4. **贯穿**：HTTP handler 解析/生成 Envelope → 传 worker → 写 evidence/settlement/transition 均带同一 operation_id。

**验收**：①operations 表 real-DB 建表 ②一个真实 HTTP 请求产生 operation 并全程可见 ③`GET /operations/{id}` 返回状态机 ④e2e 回归 PASS。

---

## P0-2 Settlement Worker（chain-dev）— 公共治理终局

**在做什么**：建一个**公共生产组件** `settlement-feedback-worker`（daemon），把"证据→结算→反馈"变成生产路径，三业务共用，不再各自造闭环。

**为什么**：审计判 `settlement_provenance_verification` 只有测试驱动写入、无正式生产结算路径——"代码在、测试在、无生产调用方"。

**详细设计**（worker 职责链）：
```
ANCHORED evidence / finalized operation
 → 收集该 operation 的全部证据（evidence_events where operation_id）
 → 验证链上锚定终局（GetTransactionReceipt: success && block>0 && finality）
 → 构造 Settlement（正式对象）
 → 写 settlement_provenance_verification（production 路径，非测试）
 → 调用 TransitionCoordinator（P0-3）
 → 原子更新权威业务状态（P0-4）
 → 生成 transition evidence
 → 发布 terminal operation state（operations.status=COMPLETED）
```
**Settlement 正式对象**：settlement_id / operation_id / business_domain / subject_id / evidence_root / anchor_tx_hash / anchor_block_number / decision / reason_code / previous_state_digest / resulting_transition_type / policy_version / authority_version / created_at。

**锚定硬规则**（禁 fallback）：`tx_hash != success` 不算；必须 `receipt.success==true AND block_number>0 AND finality_confirmed==true AND evidence_root==anchored_root`，否则 `BLOCKED`。

**验收**：①worker 有生产入口（daemon 启动、消费 finalized 事件）②真实 settlement 行写入 production 表 ③无真实 anchor → BLOCKED 测试 ④e2e 回归。

---

## P0-3 Transition 生产接线（chain-dev）— 状态真的变

**在做什么**：让 TransitionCoordinator 被生产调用（P0-2 worker 调用），并把 SATISFIED/新 epoch **真实写入业务状态表**（不是库内对象）。

**为什么**：审计"无生产代码把 SATISFIED/新 epoch 写进业务状态"——最容易产生假闭环的地方（Evidence→Blockchain→Audit log 就称闭环，无反作用）。

**详细设计**（三个业务类型化执行）：
- **OTA**：Evidence 冲突 → SUSPEND_CAPABILITY → 新 DomainCapabilityEpoch（SUSPENDED）→ 旧 SUPERSEDED → Release/Vehicle 状态更新 → operation COMPLETED
- **数字钥匙**：连续异常 unlock → Settlement=MALICIOUS → CapabilityEpoch 18→19 → Lease=FROZEN → 下一次 unlock DENY
- **V2X**：恶意事件 → Settlement → reputation epoch 更新 → sender trust weight 下降 → 下一轮 candidate evaluation 权重真变

**复验**：新状态形成后 re-read（真实 DB 查询）→ TransitionEvidence → Requirement.SATISFIED。executor 由 AuthorityRuntime 绑定（DEG-1 防双轨）。

**验收**：①settlement-feedback-worker 真实调用 TransitionCoordinator（非测试）②至少 OTA Case A 的新 DomainCapabilityEpoch 落 production 表 ③SATISFIED 有 TransitionEvidence ④e2e 回归。

---

## P0-4 State 反馈 Authorization（chain-dev）— 闭环的"反作用"

**在做什么**：证明"已结算的安全事实重新进入身份/密钥/权限/信誉状态机，直接约束下一次操作"——真闭环 vs 假闭环的分界点。

**为什么**：审计"业务结果反向影响下一轮安全决策"无生产实现。这是作品最强的机制主张。

**详细设计**（三业务证明用例，各一条真实 E2E 测试）：
1. OTA：安装异常/compromise evidence → Settlement → **OTA capability SUSPENDED（持久化）** → 下一次 OTA Grant 请求 → AuthorityRuntime 读新状态 → **DENY**
2. 数字钥匙：异常 unlock → Settlement → **Lease FROZEN（持久化）** → 下一次 unlock 请求 → **DENY**
3. V2X：恶意提交 → Settlement → **reputation/trust weight 下降（持久化）** → 下一轮 evaluation → 权重真变 → 拒绝

**验收**：三个用例的"下一次请求真的读到了新状态并改变决策"都有真实测试（HTTP 发起 → DB 断言）。

---

## P0-5 OTA RecheckOnAccept（backend-dev）— 时间窗口复核

**在做什么**：给已有 `RecheckOnAccept` 补**生产调用点**。

**为什么**：Grant 创建（10:00）到 Gateway Accept（10:10）之间状态可能变化（Gateway revoked / Capability changed / Release suspended / Binding changed / Policy upgraded），不能假设不变。代码有但无生产调用方。

**详细设计**：链路改为 `Authorize → Grant issued → Gateway Accept → **RecheckOnAccept** → 真正允许执行`。生产 OTA worker/API 的 Accept 处理必须调用；测试覆盖"Grant 后 revoke → Accept DENY"。

**验收**：①Accept 路径真实调用 RecheckOnAccept（rg 生产调用点）②状态变化场景测试（Grant 后 revoke → DENY）③e2e 回归。

---

## P0-6 low-S 修复（backend-dev）— 签名完整性 MAJOR

**在做什么**：修复现存 MAJOR——当前验签接受 ECDSA high-S。

**为什么**：审计确认 high-S 被接受；公开讲"签名认证完整"前必须修。

**详细设计**：验签实现强制 `ECDSA P-256 / DER canonical / r,s range / low-S（s<=n/2）否则拒绝`。测试 9 项：
`VALID_LOW_S→ALLOW / VALID_HIGH_S→DENY / MALFORMED_DER→DENY / R_ZERO→DENY / S_ZERO→DENY / WRONG_KEY→DENY / BODY_MUTATED→DENY / NONCE_REPLAY→DENY / EXPIRED_TIMESTAMP→DENY`。
生产验签路径（Envelope/网关签名）全部走 low-S。

**验收**：9 项测试全 PASS + 生产验签路径 low-S 强制 + e2e 回归。

---

## P0-7 live Besu 终局（chain-dev）— 去 stub

**在做什么**：live Besu 真实终局链路（去除部署 stub），并做 revoke 演示。

**为什么**：审计 MAJOR——投影/锚定的 live Besu `eth_getLogs + QBFT finality router` 仍是部署 stub，审计环境无 live 终局实证。

**详细设计**：
```
Besu Validator×4（QBFT）→ Contract → eth_getLogs → Chain Event Router → Projection Worker → MySQL Read Model
```
**终局演示**（关键）：链上 `revoke(key)` → Block finalized → event detected → projector applied → **MySQL state changed** → 下一次业务请求 **DENY**。

**验收**：①4 验证者 QBFT 真实跑 ②eth_getLogs→router→projector 真实链路 ③revoke 演示全链（MySQL 变化 + 业务 DENY）④非归档非 stub。

---

## P0-8/9/10 三业务真 E2E（backend-dev / chain-dev）— 完整链实测

**在做什么**：每个业务跑完整生产链（不再是分段的库级/单元）。
- **P0-8 OTA**：`POST campaign → authorization → grant → accept → RecheckOnAccept → manifest → chunk → key grant → decrypt → install → evidence → anchor → settlement → OTA state transition → AuditBundle`；NORMAL + ATTACK（binding 替换）+ FAILURE（回执不符）三路径。
- **P0-9 DigitalKey（SOFTWARE_BOUNDED）**：`unlock request → envelope → identity → binding → capability/lease → nonce → authorization → unlock → evidence → anchor → settlement → capability/trust feedback → next request affected`；NORMAL + clone/double-use。
- **P0-10 V2X**：`signed event → identity → replay → candidate → reputation → trusted/rejected → evidence → anchor → settlement → reputation transition → weight changes`；NORMAL + Replay/越权。

**验收**：每业务 E2E 扩展进 `tools/e2e_no_vehicle_test.py`（或独立 e2e 脚本），real-DB + 真实链/归档 + operation_id 贯穿 + 攻击路径 fail-closed。

---

## P0-11 AuditBundle 重建（chain-dev）— 一键拉全链

**在做什么**：从 `operation_id` 重建完整责任链（授权→执行→证据→锚定→结算→转换→新状态）。

**为什么**：演示时"点一次 OTA 拉出完整链条"比展示 tx_hash 有说服力得多；也是"区块链贯穿审计"作品主线。

**详细设计**：`GET /operations/{operation_id}`（P0-1 已有）扩展为完整 AuditBundle：AuthorizationDecision + ExecutionRequest/Result + EvidenceEvent + AnchorReceipt + Settlement + StateTransition + 新状态 digest。Envelope 规则强制"授权 A 执行 B 证据挂 C"不可能。

**验收**：一次 OTA 操作后，从 operation_id 拉出全链（每阶段 ref 可解析）+ e2e 断言。

---

## FINAL 独立闭环审计（auditor + integrator）

**在做什么**：按**完成定义六条**逐项验收 P0-1..P0-11，输出 `closed-loop-audit-final.md`。
结论状态：`CLOSED / IMPLEMENTED_NOT_WIRED / PARTIAL / NOT_CLOSED`（禁因有代码有测试就写 CLOSED）。
对照完成态描述句逐条验证："业务结果形成链上可信证据 + 已结算安全事实重新进入状态机约束下一次操作"。

---

## 依赖与执行

- 串行链（避免并行 worktree git 提交竞争）：P0-1→P0-2→…→P0-11→FINAL
- 每卡完成后 `tools/e2e_no_vehicle_test.py` 回归必须不降级
- 防断：supervisor cron（主动解决型）+ gateway 看门狗（已恢复）+ 卡 body 防 daemon 挂起
