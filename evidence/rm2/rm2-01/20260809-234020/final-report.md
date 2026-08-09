# RM2-01 KERI Verifier + ControlStatePort — final accept report

> evidence/rm2/rm2-01/20260809-234020 | 2026-08-09T23:40 (+08:00)
> 角色: chain-dev | 卡: tasks/active/RM2-01-KERI.md (decision RATIFIED, implementation=NOT_STARTED)
> 上游: RM2-G3 done (PASS, 6ed4057)；team-lead kanban 22:21 UNLOCKED (CORE DESIGN WORK)；
> DISPATCH: kanban RM2-01 status=running (run #23)
> 结论上限: **KERI CONTROL STATE = PRODUCTION VERIFIED**（真实 Inception/Rotation/Fork/Recovery
> + 本地 witness/receipt profile，非 verify demo）

## 0. 范围与授权声明（fail-closed）

- 授权依据（非字面"开发授权"字样，故记录判定依据供审计复核）：
  ① 细化卡已由 team-lead RATIFIED（tasks/active/RM2-01-KERI.md，含 base_commit/允许路径/验收命令）；
  ② 前置 RM2-G3 已完成（PASS）；③ team-lead kanban 22:21 显式 "UNLOCKED (CORE DESIGN WORK) …
  Dispatcher may run. Only RM2-01 is unlocked"；④ 卡状态 running 由 dispatcher 派发（run #23）。
  本卡在当前 run 内按已授权实现；运行 #22（此前 timed_out）已先行开发出主体框架，本 run 只读核验 +
  修复缺陷 + 补齐 witness/receipt + 证据 + 提交。
- 范围严格执行卡"允许修改"：
  services/keri-verifier/**（新增：src/tests/requirements.lock/Dockerfile/fixtures/gen/live_smoke）
  apps/cloud-workers-go/internal/controlstate/**（新增 adapter + port + client + store + tests）
  apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（加 up80）
  apps/cloud-api-go/internal/infrastructure/migrations/up80.go + up80_integration_test.go（新增）
  infra/docker/docker-compose.aegisdrive-final.yml（keri-verifier 服务）
  tools/e2e_keri_control_test.py（新增）
  evidence/rm2/rm2-01/**（本证据）
- 未触碰：authorityruntime（AuthorizeTyped 接线属 RM2-02）、其他迁移号、已有 e2e 参数、依赖版本、
  构建配置（keri-verifier 服务除外）、docs/baseline、governance/policies、evidence/archive。

## 1. 迁移 up80（control_states / control_events）
- 迁移号：80 = RM2-00B M1 域号（卡"按 RM2 预留 80..82∪84..89 中 claim"；90 未占 → 0/80 reserved 不冲突；
  Checkpoint 另号属 RM2-02）。注册表 79→80→82。
- control_states：subject_id PK / aid UNIQUE / seq / latest+previous_event_digest / current_key_digest /
  next_key_commitment / witness_state_digest / status(CHECK ACTIVE|ROTATING|DISPUTED|FORKED|
  RECOVERY_REQUIRED|REVOKED|CLOSED) / verified_at / verification_source / version / timestamps。
- control_events：append-only，UNIQUE(aid, sequence_number, event_digest)；同 (aid,seq) 不同 digest 并存为
  fork 记录，由应用层将 control_states 置 FORKED（§10）。
- 权限：TestUp80RealDB（真实 MySQL 1..85 全链 + 状态 CHECK 拒 INVALID_STATUS + UNIQUE 幂等 +
  fork 双记录 + 重跑幂等）== PASS（44s）。

## 2. KERI verifier（services/keri-verifier，keripy 1.3.6 容器，Decision A）
- 版本锁定 requirements.lock（keri==1.3.6，falcon/waitress）；Dockerfile python:3.12-slim + libsodium23。
- API：POST /v1/events/verify、GET /v1/aids/{aid}/state、POST /v1/aids/{aid}/recover。
- 引擎（kel_engine）真实语义：SerderKERI(verify) SAID 校验 + eventing.validateSigs(Ed25519, kt) +
  序列链（prior 摘要）+ next-commitment(n) 校验 + fork 检测 + recovery + 本地 witness/receipt profile。
- pytest 15/15（含 4× witness/receipt）；live_smoke 17/17（真实 HTTP 全生命周期）。

## 3. Go ControlStatePort + 生产链（apps/cloud-workers-go/internal/controlstate）
- Ports：Resolve(ctx,subjectID)→ControlState；VerifyEvent(ctx,event)→VerifiedControlEvent（§6.1 契约一致）。
- 生产链（run #22 实现 + 本 run 修复/补齐，非 test-only）：Gateway→ControlEvent→Adapter.VerifyEvent→
  VerifierClient(HTTP)→keri-verifier→SQLControlStateStore(UpsertEvents)→Resolve。
- 忠实持久化修复：原 sql_store 把 control_events 的 ilk/key_digest/keys/next 写成空占位；本 run 打通
  密钥材料（Keys/KeyDigest/NextKeyCommitment/WitnessStateDigest/Ilk）全链路持久化（adapter 实测断言行
  icp/rot ilk + 非空 key_digest + keys）。
- 权威验收：go unit 3/3；TestControlStateSQLStore（真实 MySQL，idempotent replay 不再插行 +
  ErrControlForked + MarkForked→FORKED + 未知 subject fail-closed）；TestControlStateAdapter
  （真实生产链 HTTP→keripy→MySQL→Resolve，inception ACTIVE/seq0、rotation seq1、2 事件持久化、
  未知 subject fail-closed）。

## 4. Witness / receipt profile（Decision C）— 本 run 新增
- 引擎 _validate_receipts：receipt 必须为真实 `rct` 消息（eventing.receipt(pre,sn,said))，指定 witness
  公钥 Ed25519 签名（eventing.validateSigs），digest 必须=事件 SAID；witness_state_digest=Blake3(canonical
  witness keys) 记录进 control_state。无公网 witness 网络。
- pytest 4×（valid accepted+tampered digest rejected+wrong witness rejected+malformed rejected）；
  e2e witness/receipt http profile：valid receipt→200 valid=true+witness_state_digest；
  tampered→400 valid=false。

## 5. E2E + 回归
- tools/e2e_keri_control_test.py：PASS=12 FAIL=0（含 pytest、live_smoke 17、fixture 生成、up80、
  sqlstore、adapter、witness/receipt、keri-vector）。
- 回归 tools/e2e_no_vehicle_test.py：PASS=19 FAIL=0（既有回归未破坏）。

## 6. 证据文件
  git.txt / build.txt / tests_python.txt / tests_gounit.txt / tests_adapter.txt / tests_sqlstore.txt /
  tests_up80.txt / keri-vectors.txt / db.txt / e2e.txt / production-callers.md / final-report.md /
  manifest.sha256 / timestamp.txt

## 7. 诚实限制（recorded limitations，供 RM2-FINAL 审计）
- RM2-01 交付 verifier + ControlStatePort + persistence；**将 ControlStatePort 接入 AuthorizeTyped
  第 2 步硬门禁属 RM2-02**（卡边界明确），本卡不冒充接线完成。
- witness/receipt 为本地可验证 profile（Decision C 要求），非公网 witness 网络/多 witness 阈值场外；\
   engine 对 receipts 作为可选增强（控制器签名仍强制），符合"测试 profile 必须能验证 witness/receipt 语义"。
- recovery 语义 = 旋转回已前序提交过的 key 状态（RD2 §7/ADR 描述；无公网 witness），live_smoke 实证 RECOVERY→seq2 ACTIVE。

— chain-dev | 2026-08-09

## 8. 后续修复（healthcheck 缺陷，提交后追加，审计可复核）
- 运行 #23 提交 c0693db 后复核发现：compose 里 keri-verifier healthcheck 用
  `urllib.urlopen(".../v1/aids/EBv").status`，但 (a) 路径缺 `/state` 段 → 404；
  (b) urllib 对 HTTPError 直接抛异常，`.status` 永不执行 → healthcheck 恒失败，容器报 unhealthy
  （服务本身正常：logs 显示 listening，HTTP 手测 404 AID_UNKNOWN 正确）。
- 修复：healthcheck 改为对 `GET /v1/aids/{43-char-attempt}/state` 把 400(INVALID_AID)/404(AID_UNKNOWN)
  视为健康（API 可达 + 路由正确），其余状态/网络错视为 unhealthy。定点：错误路径改为完整 `/state`、
  AID 改为合法长度、用 try/except 捕获 HTTPError。
- 验证：docker compose up -d --force-recreate keri-verifier → 容器 20s 后 health=healthy；
  随后 e2e_keri_control_test.py 仍 PASS=12 FAIL=0。提交 fix(rm2-01)。
