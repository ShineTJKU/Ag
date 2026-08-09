# AegisDrive audit-FIX-V292-TOOLS-04 安全审计报告 — produce 重路由真锚路径
> 日期: 2026-08-09 | 任务: kanban t_3444bdae (auditor 独立复验·只读)
> 角色: auditor | 分支 main | HEAD=104f92c | BASE=75f752c | 模式: 只读+正式测试重放

## 0. 核对起点声明
- 受控起点: evidence/v29/v292-fix-tools-03-audit/20260809-062836/audit-report.md
  (audit-FIX-V292-TOOLS-03, t_0c886e58, run 131 AUDIT FAIL — GAP-AUD-2 阻塞性未消除,
  下游 REAUDIT2-V292 保持 LOCKED)。本卡即复验 FIX-V292-TOOLS-04 后 GAP-AUD-2 是否消除。
- 授权状态: 本审计卡 task 明确授权 TEST COMMANDS 1-5 独立重跑 + docker inspect + 只读,
  禁止源码/DB/容器写操作。已遵守。
- FIX 卡 final-report: evidence/v29/v292-fix-tools-04/20260809-064954/final-report.md。

## 1. 分支/HEAD/提交链/工作区
- 分支 main, HEAD=104f92c44f72566a33aeaae2bb934b12559c551c
  (FIX-V292-TOOLS-04 commit), BASE 直接父提交=75f752c (FIX-V292-TOOLS-03 evidence commit)。
- 提交链路: ...75f752c -> 104f92c, 父子连续, HEAD=104f92c 即本整改提交。git log 确认存在。
- git diff 75f752c..104f92c 变更清单 = 仅 FIX 卡 ALLOWED PATHS (见 §4)。
- 工作区: 存在大量开工前既有未审阅变更 (G1 仓库卫生未过, 9471 modified 属既有,
  FIX 卡 final-report §7 已声明不含); 本审计不改动任何工作树文件。

## 2. FIX 卡七件套证据重算 (checksums.sha256)
- 对 evidence/v29/v292-fix-tools-04/20260809-064954/ 下 10 个受检文件逐一用
  Get-FileHash -Algorithm SHA256 重算, 与 checksums.sha256 记录值比对。
- 结果: 10/10 match, 0 mismatch (commands.txt / docker_ps_workers.txt / environment.json /
  final-report.md / grep_persistSettlementRecord.txt / ota_full.txt / p11_exit.txt /
  p11_final.txt / p11_full.txt / v2x_full.txt 全部一致)。

## 3. 独立重跑 (auditor commit 104f92c 之上, 全真链生产栈)
- TEST 1 (produce, 真锚 worker 路径):
  AEGIS_P11_MYSQL_DSN=<prod 3307> python tools/e2e_p11_auditbundle_test.py
  => PASS=35 FAIL=0 OBS=0 (audit_p11_run.txt)。produce 生成全新 3 scenario ops
  (NORMAL=852d6340f93fc091, ATTACK=06e4376c584f2732, FAILURE=9b3e3f48b572edf1),
  均经部署 worker 流水线 EXECUTED->(evidence->anchor->settle)->COMPLETED;
  REBUILD 全链 (authorization->execution->evidence->anchor->settlement->new_state
  ->transition) 全解析, Envelope rule 全部 stage->同一 operation_id, NORMAL trans=0,
  adverse trans=1。exit 0。
- TEST 2 (源码检索 internal/ota persistSettlementRecord):
  git grep => 0 hits (grep_persistSettlementRecord.txt 已验证)。无 go 测试直写 SETTLED。
- TEST 3 (worker 运行 + batch->anchor->settle 日志):
  docker ps 确认 settlement-feedback-worker Up3h / anchor-worker Up3h /
  evidence-worker Up4h; docker logs 显示真链批次 ANCHORED (real tx+block) + settlement
  worker 真链 finality 校验后 SETTLED->terminal COMPLETED。
- TEST 4 (v2x 回归): python tools/e2e_v2x_chain_test.py (默认 8555)
  => PASS=15 FAIL=0 OBS=1 (audit_v2x_run.txt)。check16 V2X evidence ANCHORED on live
  Besu, tx 非空 block=0x3805 real receipt + finality。
- TEST 5 (ota 回归): AEGIS_BESU_RPC=http://127.0.0.1:8555
  AEGIS_OTA_GRANT_RPC=http://127.0.0.1:8555 python tools/e2e_ota_chain_test.py
  => PASS=16 FAIL=0 OBS=0 (audit_ota_run.txt)。check7 grant anchored on live Besu
  tx=0x63d1c515... block=0x3802 非 null (8555 生产链)。
  (卡上 TEST COMMAND 写端口 8555, 脚本契约需完整 URL; 按真实契约用完整 URL 重跑,
  与 FIX 卡 final-report §3 TEST5 一致, 如实记录差异。)
- 编译回归 (补充): go build ./... exit=0; go vet ./internal/ota/ exit=0;
  go test ./internal/ota/ ok (cached)。

## 4. 独立验证 GAP-AUD-2 消除 (源+真链三方交叉)
- 源码: internal/ota/e2e_opid.go 已无 persistSettlementRecord / allowsEmpty /
  transitionTypeFor; e2e.go buildAndPersist 终止于 advanceOperation(EVIDENCED)
  (e2e.go:590), 不再 advance EVIDENCED->ANCHORED->SETTLED, 不直写 settlement_record;
  Run 不再调度 TRANSITIONED/COMPLETED (留给 worker)。
- 测试断言: e2e_integration_test.go assertOperationChainProduced 断言 op 停在
  EVIDENCED 且 settlement_record 直写行数=0 (up79/D2 违规路径已移除)。
- 真链: 本次独立 produce 的 3 个 fresh ops 在部署 worker 日志中可溯:
  evidence-worker 22:52:52 batched (含 produce evidence 37688faeb9.. / ac71bd0106..);
  anchor-worker 22:52:54 同批 ANCHORED real tx=0x284f8d6e.. block=0x373d;
  settlement-worker 22:52:56 三 ops SETTLED_TRUSTED/UNTRUSTED -> COMPLETED。
- 读/写锚一致性: produce 仅做 evidence_anchors.evidence_id=event_id 的 KEY 回填
  (tools/e2e_p11_auditbundle_test.py:249, WHERE evidence_id IS NULL), 不伪造 tx/block;
  tx/block 全来自 anchor-worker 真链。

## 5. 接口/边界核对
- git diff 75f752c..104f92c 仅改: internal/ota/{e2e.go,e2e_opid.go,
  e2e_integration_test.go}, tools/e2e_p11_auditbundle_test.py,
  evidence/v29/v292-fix-tools-04/20260809-064954/**。无接口/协议/迁移/依赖改动。
- 迁移链未触碰 (本卡不涉及 migration)。
- worker.go:286 INSERT settlement_record 为部署 settlement-feedback-worker 生产路径
  (带真锚 block/tx + up79 触发器), 非测试注入, 属预期。

## 6. 缺口列表 (GAP)
无 GAP-AUD-2 级缺口。仅记录非阻塞观察:
- [INFO] v2x 回归含 OBS=1 为良性观察 (单 CAM 保持 ACTIVE_WITH_MONITORING 不产生证据,
  属正确行为), 非失败。
- [INFO] 工作区大量既有未审阅变更 (G1 仓库卫生) 属开工前既有, 与 FIX 卡无关。

## 7. 结论
**PASS** — FIX-V292-TOOLS-04 有效消除 GAP-AUD-2 (produce 直接吃 up79 拒绝/go 测试直写
SETTLED/真锚 worker 路径未接通)。独立重跑 produce PASS=35/0/0 + v2x 15/0 + ota 16/0 +
worker 真锚日志三方交叉可证, 无 go 测试直写 SETTLED。bundle 由部署 worker 生产路径产出
(非测试注入)。下游 REAUDIT2-V292 (t_7c3a3484) 可解锁。

## 8. 审计不变性声明
- 本审计未修改任何源码/配置/DB/容器; 未创建 hermes-verify-*; 未启/停容器;
  未做 git 写操作 (无 commit/add/checkout/reset)。
- 唯一落盘: evidence/v29/v292-fix-tools-04-audit/20260809-065654/** (审计证据)。
- 唯一环境副作用: 在审计证据目录创建独立 .audit-venv (py3.14+pymysql) 用于重跑,
  不触碰项目 .venv / 源码 / 依赖清单。
