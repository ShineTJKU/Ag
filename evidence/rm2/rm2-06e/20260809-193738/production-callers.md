# RM2-06E production-callers.md — 生产调用点与诚实 scope

## V2X Feedback 闭环生产路径（全是 production wiring，非测试脚本直写）

恶意合法发送者消息（生产 ingress -> v2x worker）-> Evidence -> Merkle -> QBFT Anchor
-> V2X Settlement（domain=V2X, settlement_type=V2X_EVENT）
-> LOWER_TRUST（transitionexec）-> trust epoch N->N+1 -> 下一次评估权重降低/受限

### 1) V2X Settlement 生产产生（settlement_type=V2X_EVENT）
- settlement/verifier.go: settlementTypeOf("V2X") -> evidencev29.SettlementV2XEvent
  （exists since V2.9.2; 本卡让真实 V2X 操作走通到 V2X_EVENT SETTLED_UNTRUSTED）
- settlement worker pipeline: VerifyAndSettleTrusted -> 真实链 finality 复验
  （deposition.RebuildAnchorReceiptFromChain, D2 anchor hard rule; fail-closed to BLOCKED）
- settlement/worker.go: persistSettlement 写 settlement_record（state=SETTLED_UNTRUSTED）

### 2) LOWER_TRUST 由 settlement 驱动（非直接写分）
- authorityruntime/feedback.go: requirementFor(V2X_EVENT + SETTLED_UNTRUSTED) = ReqLowerTrust
  （Case V; RM2 D2 §73）; RunSettlementFeedback 用 settled.SubjectID 作为受影响对象
  （恶意发送者实体），RequireFromSettlement 以 entity 绑定过渡。
- transitionexec/executor.go: LowerTrust() — 唯一被授权降 v2x_reputation 的权威写者：
  FOR UPDATE 锁行 -> score 降到 <70（默认 65, ACTIVE_WITH_MONITORING/MEDIUM）-> 原子 UPDATE
  -> re-read 确认形成（fail-closed; 未离开 ACTIVE 带则报错）。
- coordination: NewTransitionAdapter(coordinator=NewTransitionCoordinator(executor, AllowAuto))
  -> coordinator.Execute -> executeLowerTrust -> executor.LowerTrust -> SATISFIED（带 TransitionEvidence）。

生产 host（cmd/settlement-feedback-worker/main.go）:
  NewWorker(WithChainReader(realChain), WithFeedback(NewTransitionAdapter(transitionexec.New(db))))

### 3) 下一次评估读取新 trust（权重降低/受限）
- v2x/policy.go: CanBeSupportNode(status,score)：仅 ACTIVE 且非 LOW 才可作 support node。
  LOWER_TRUST 后 (ACTIVE_WITH_MONITORING) 不再可作 support node -> 权重下降。
- v2x/policy.go: TrustPolicy.Evaluate：ACTIVE_WITH_MONITORING 半权重，单源绝不 ALLOW/CONFIRMED，
  仍是 CANDIDATE/MONITORING（RM2 D2 §72 单源 MONITORING 不伪造 CONFIRMED）。

## 诚实 scope 披露（fail-closed, 禁止伪完成）
- LOWER_TRUST 需要新增 transition 类型路由：协调器（TransitionCoordinator）与枚举原仅支持
  capability/binding/usekey 三类。本卡按既有反馈流水线先例（commit 32aa442 把 coordinator.go
  直接放 vendor evidencev29）在 vendor evidencev29 内扩展 ReqLowerTrust/ReqRestoreTrust +
  TrustLoweringPlan/Result + executeLowerTrust/executeRestoreTrust + formedState V2X 带。
  packages/evidencev29（canonical module）未包含 coordinator.go（历史不对称已在 32aa442 时存在），
  本卡未在 packages/ 复刻（保持与既有 feedback 流水线一致）。
- 未新建 migration：trust 降级复用既有权威表 v2x_reputation（D2 "trust_states 或等价权威状态"），
  不触碰 RM2 reserved migration 号（80..82 84..89 未消耗；RM2_MIGRATION_LINE_DECISION 不违背）。
- "trust epoch N->N+1" 的证据落在 transition_requirements（up85, LOWER_TRUST + #48 幂等）
  + TransitionEvidence digest + v2x_reputation 分数降档；未额外造 trust_states 表（无治理授权）。
- 生产 HTTP/stream host 接线（Redis vehicle.v2x.decision 生产流触发 v2x worker）不属于本卡；
  本卡证明的是 production worker 反馈管线（settlement worker + transitionexec + feedback adapter）
  在真实 DB + 真实链复验下的闭环。production chain regression e2e_v2x_chain_test.py 因 redis
  (127.0.0.1:6379) 未运行而环境 BLOCKED（如实记录, 不编造 15/0）。
