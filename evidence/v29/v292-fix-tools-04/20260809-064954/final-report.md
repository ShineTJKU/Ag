# AegisDrive FIX-V292-TOOLS-04 — GAP-AUD-2 消除：produce 重路由真锚 worker 路径

> 日期: 2026-08-09 | 任务: kanban t_d9eadc73 (chain-dev 实现·整改卡, 授权开发)
> 角色: chain-dev (联盟链开发工程师) | 分支 main | BASE COMMIT: 75f752c
> 治理依据: governance-preapprovals.md A12 (supervisor, audit-FIX-V292-TOOLS-03 FAIL → 本卡扩权)

## 1. 起点声明
- 已读受控起点: audit-FIX-V292-TOOLS-03 (t_0c886e58, run 131 AUDIT FAIL)
  evidence/v29/v292-fix-tools-03-audit/20260809-062836/audit-report.md (GAP-AUD-2 阻塞性未消除)。
- HEAD=75f752c (BASE COMMIT, 已核验), 分支 main。
- 开工前 docker ps: settlement-feedback-worker / anchor-worker / evidence-worker
  均已部署运行 (Up 2-4h), 生产 DB=127.0.0.1:3307 (aegisdrive)。

## 2. 根因与整改
GAP-AUD-2 阻塞性: produce 驱动 tools/e2e_p11_auditbundle_test.py:78 运行
`go test -tags=integration -run TestOTAE2E`, 用 archivedChainReader (测试内伪造链读器,
block=1_234_567+…, txHash=hexID(…)) 而非 live Besu 真锚; E2EOrchestrator.buildAndPersist
→ persistSettlementRecord (内联 INSERT settlement_record state=SETTLED) + advanceOperation(SETTLED)
将 settlement 直写 SETTLED; 伪造锚不在 evidence_batches(status=ANCHORED+真 tx+block) 中
=> 生产 up79 触发器 trg_settlement_require_anchor_* 以 Error 1644 拒绝。

整改 (A12 预授权路径):
1. **tools/e2e_p11_auditbundle_test.py** produce 驱动重写: 不再运行任何 go test。
   改为逐 op 建 operation (status=EXECUTED) + 一条 batch-eligible evidence_events
   (anchor_status='UPLOADED', operation_id 贯穿, 有效 64-hex current_hash, 按 scenario
   风险语义 MEDIUM/HIGH + event_type) + audit_reconstruction_bundle (授权/执行信封),
   然后 **await 部署的 worker 流水线** (evidence-worker → anchor-worker 真 Besu 锚 →
   settlement-feedback-worker 真链 finality 校验 → settlement_record SETTLED → COMPLETED)。
   produce await operations.status=COMPLETED 后 REBUILD。失败超时则 fail-closed 报告
   settlement_outbox/evidence_batches 状态 (不绿)。
   源码 grep 确认 produce 不再调用 TestOTAE2E / 无直写 SETTLED。
   读/写锚点一致性: evidence_anchors 由 anchor-worker 以 event_id 写入、GET /operations
   (operationssvc.loadAnchors) 以 evidence_id 读取 —— produce 在 worker 结算完成后做
   evidence_id = event_id 的读模型对齐 (仅填 KEY, 不伪造 tx/block; tx/block 来自真链)。
2. **apps/cloud-workers-go/internal/ota/** 去掉 go 测试/编排器同步 persist SETTLED 直写:
   - e2e_opid.go: 删除 `persistSettlementRecord` (内联直写 state=SETTLED) 及其仅被它使用的
     辅助 `allowsEmpty` / `transitionTypeFor`。
   - e2e.go: buildAndPersist 不再调用 persistSettlementRecord, 不再 advance EVIDENCED→ANCHORED→
     SETTLED; 仅 advance 到 EVIDENCED (证据已记录), settlement 交给部署 worker。
     Run step 9 不再 advance TRANSITIONED/COMPLETED (留给 worker SETTLED→TRANSITIONED→COMPLETED)。
   - e2e_integration_test.go: assertOperationChainRebuilt → assertOperationChainProduced,
     断言编排器将 operation 停在 EVIDENCED 且 **不直写 settlement_record** (证明 up79 违规路径已移除),
     evidence/bundle/transition(adverse) 仍按 operation_id 贯穿。
   (生产 OTA worker cmd/ota-worker 不用 E2EOrchestrator; 改动仅影响 E2E 测试编排器与其测试。)

## 3. 验收证据 (独立重跑)
- TEST 1: AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py
  => **PASS=35 FAIL=0 OBS=0** (exit 0)。读侧 0/1/2/3 全 PASS; produce 走部署 worker
  真锚路径 (NORMAL/ATTACK/FAILURE 三 scenario 全 COMPLETED); REBUILD 全链
  (evidence→anchor→settlement→authorization→execution→new_state→transition) 全解析,
  Envelope rule 全部 stage→同一 operation_id; NORMAL transition=0, adverse transition=1。
  详见 p11_full.txt / p11_exit.txt。
- TEST 2: 源码检索 internal/ota `grep persistSettlementRecord` => **0 hits**
  (见 grep_persistSettlementRecord.txt)。无 go 测试直写 SETTLED。
- TEST 3: docker ps => settlement-feedback-worker/anchor-worker/evidence-worker 运行中
  (docker_ps_workers.txt); 日志显示 batch→anchor→settle:
  anchor-worker 批次 ANCHORED (真 tx_hash+block, 如 op ce7328e0… 批次 …2002 block=0x3670,
  见 docker_anchor_worker.log); settlement-feedback-worker 三 scenario 全 COMPLETED
  (NORMAL=SETTLED_TRUSTED/NONE, adverse=SETTLED_UNTRUSTED/SUSPEND_CAPABILITY,
  见 docker_settlement_worker.log)。
- TEST 4: python tools/e2e_v2x_chain_test.py => **PASS=15 FAIL=0** (exit 0, v2x_full.txt)。
- TEST 5: AEGIS_BESU_RPC=http://127.0.0.1:8555 AEGIS_OTA_GRANT_RPC=http://127.0.0.1:8555
  python tools/e2e_ota_chain_test.py => **PASS=16 FAIL=0**, check7 grant anchored on live
  Besu block=0x36ff (ota_full.txt)。
  ⚠ 命令差异记录: 卡上 TEST COMMAND 写 `AEGIS_BESU_RPC=8555` (仅端口), 而脚本契约是完整 base
  URL (默认 http://127.0.0.1:8545)。按真实契约用 `AEGIS_BESU_RPC=http://127.0.0.1:8555`
  (与 audit-FIX-V292-TOOLS-03 ota-audit.txt 一致) 重跑, 如实记录差异, 不掩盖。
- TEST 6: git diff 自我审查 = 仅 ALLOWED PATHS (见 §4)。

## 4. Changed paths (本卡)
- tools/e2e_p11_auditbundle_test.py                    (produce 驱动重写)
- apps/cloud-workers-go/internal/ota/e2e.go            (去直写 SETTLED, 停 EVIDENCED)
- apps/cloud-workers-go/internal/ota/e2e_opid.go       (删 persistSettlementRecord + 辅助)
- apps/cloud-workers-go/internal/ota/e2e_integration_test.go (断言新 deferred 契约)
- evidence/v29/v292-fix-tools-04/20260809-064954/**      (七件套证据)

## 5. 回归 & 编译
- go build ./... / go vet ./... (cloud-workers-go) => 0 错 (编译通过)
- go test ./... (单元) => 全 ok (含 internal/ota)
- go test -tags=integration ./internal/ota/ TestOTAE2E => PASS (new deferred 契约)
- go test -tags=integration ./internal/settlement/ => PASS
- ⚠ 已知(前置)隔离限制: `go test -tags=integration ./internal/ota/ ./internal/settlement/`
  同跑时因 settlement 测试 resetSettlementSchema 会 DELETE FROM operations/evidence_events
  等共享表, 与 ota 集成测试并发写冲突 (跨包共享 RM2 测试库, 开工前既有, 非本卡引入;
  验收命令从不将两包同跑)。

## 6. 完成判定
- p11 produce 全绿 (真锚 worker 路径) ✅
- 无 go 测试直写 SETTLED (internal/ota grep 0 hits) ✅
- v2x 15/0 ✅ ; ota 16/0 check7 block 非 null ✅
- 七件套证据落盘 ✅ ; git 提交 (提交信息声明本卡范围) 见 §7。

**判定: PASS**

## 7. 提交
- 提交信息: `fix(chain): FIX-V292-TOOLS-04 eliminate GAP-AUD-2 — produce re-routed through deployed settlement-feedback-worker real-anchor pipeline; remove internal/ota direct persistSettlementRecord(SETTLED)`
- 提交范围: 仅 §4 列出的本卡路径 (不含工作树内开工前既有未审阅变更, 如 _release_snapshot/ 删除)
