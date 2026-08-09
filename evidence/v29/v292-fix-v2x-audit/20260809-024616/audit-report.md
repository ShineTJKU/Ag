# AegisDrive FIX-V292-V2X-01 安全审计报告（独立复验）
> 日期   : 2026-08-09
> 任务卡 : t_9a8225f4 「audit-FIX-V292-V2X 复验」（auditor，只读复验）
> 父卡   : t_487f1835（FIX-V292-V2X-01 实现卡，backend-dev）
> 模式   : 只读核对 + 正式测试独立重放（本任务卡明确授权 auditor 独立重跑正式命令）
> 审计证据: evidence/v29/v292-fix-v2x-audit/20260809-024616/

## 0. 核对起点声明
- 范围唯一来源：evidence/v29/v292-final-closedloop/closed-loop-audit-final.md 的 GAP-3 / GAP-6 定义
  + t_9a8225f4 任务卡（本卡）的审计标准 + FIX-V292-V2X-01 证据七件套
  （evidence/v29/v292-fix-v2x/20260809-023719/）。
- 授权状态：NEXT DEVELOPMENT AUTHORIZATION=NONE；本卡为只读复验，未新增任何实现改动。
- 本审计不修代码、不建 hermes-verify-* 临时脚本、不写 git、不启停容器、不改 DB/配置。
- 正式测试重跑依据本卡 TEST COMMANDS 明确授权（go test / python e2e / real-DB 只读 / live RPC 只读）。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支：main，HEAD=7233c708699016d0d82f331c0f587ff41ea09c0a（分支与 evidence 提交一致）。
- 提交链（核对 origin 库内）：2d2ff73(P0-11 base) → cca23e9(workers GAP-3) → e4b8f69(chain-e2e) → 7233c70(证据文档)。
  - cca23e9 改动文件 = apps/cloud-workers-go/internal/evidence/worker.go + worker_test.go（git show --stat 实证）
  - e4b8f69 改动文件 = tools/e2e_v2x_chain_test.py（git show --stat 实证）
  - 7233c70 改动文件 = evidence/v29/v292-fix-v2x/20260809-023719/ 七件套（git show --stat 实证）
- 工作区：git status 显示 main ahead origin 102 + 大量未审阅变更（仓库卫生 G1 门禁已知未过，既有状态，非本卡引入）。

## 2. 证据文档清单（七件套，FIX-V292-V2X-01）
| 文件 | 角色 | 置信度 |
|---|---|---|
| final-report.md | 实现方根因+修复说明 | 高（内部交叉一致） |
| manifest.txt | 文件清单+sha256 | 核对用 |
| stdout/v2x-e2e-canonical.txt | E2E 输出 | 已三方核对 |
| stdout/evidence-gounit.txt | go 单测 | 已重跑一致 |
| stdout/evidence-worker.txt | worker 日志 | 已核对 |
| stdout/anchor-worker.txt | anchor 日志 | 已核对 |
| db/readback.txt | real-DB+RPC | 已独立复现一致 |

## 3. 逐项核对（每条附文件:行号或命令输出）

### GAP-3（MAJOR）—— 新证据 UPLOADED→ANCHORED 可靠自驱 + 等待链终局
3.1 checksums：manifest.txt 列 7 项 sha256 与本地 Get-FileHash 逐字节一致（6 文件全对上；evidence-gounit.txt 3AEF1E65… 等，大小写不敏感匹配）。证据文件未被篡改。
3.2 根因修复逻辑（源码级）：worker.go normalizeEventHash 实际实现（worker.go:58-76）：
    strips 单 0x/0X 前缀→校验恰 64 hex→hex.DecodeString 恰 32 byte→失败 ok=false 调用方 skip+log 而非整批失败。
    ClaimBatch 扫描循环（worker.go:206-234）：非法行 skippedInvalid++ 并 continue，合法行入批；全非法返回 nil 不阻塞队列。
    与 final-report §3 描述一致；非 mock/fallback（真实归一+跳过逻辑）。
3.3 单元测试独立重跑：go test -count=1 ./internal/evidence/... -v → exit=0，27 项全 PASS（含 TestNormalizeEventHash），
    1.131s 非缓存实跑。证据 stdout/audit-gounit-fresh.txt。
3.4 E2E 独立重跑（本卡核心）：python tools/e2e_v2x_chain_test.py → **PASS=15 FAIL=0 OBS=1 exit=0**。
    - 生成「全新」证据 EVID-V2X-VEH-P10-T-ecadf665-TE-58f7cf355fc2ac1c（transaction 前缀 ecadf665，区别于原 run 的 57637b84）。
    - check#16 = 「V2X evidence ANCHORED on live Besu (real receipt + finality) tx=0x2db7b1a51c4ac131f3... block=0x3052 db_block=12370 head=0x3053 finality_depth=1」
      → 真实 receipt + 证据块(12370) 在头(12371) 之前 ≥ finality_depth=1，链终局语义成立。
    - 输出 stdout/audit-v2x-e2e-canonical.txt，exit=0 记录 stdout/audit-v2x-e2e-exit.txt。
    ⇒ 全新证据在合理窗口内自驱 ANCHORED，GAP-3 真实可复现。
3.5 real-DB 只读核对：全表 anchor_status 分布 = ANCHORED(27)，UNBATCHED(PENDING/UPLOADED 且 batch_id IS NULL)=0 管道完全排空。
    新 run 的 3 条 ecadf665-TE-* 证据全部 ANCHORED，带独立 tx_hash+block(12370/12372/12374)+batch_id。
    ⇒ 修复后队列不再 head-of-line 阻塞（原始 5220 行 claim_error=build merkle tree 未再出现，仅受 transient mysql 重启 connection refused，恢复后正常批量）。
3.6 live RPC 只读核对：eth_getTransactionByHash 对原 run 3 tx（0xd27421/0x7004d0/0xef7534）与新 run 新锚 tx（0x2db7b1a5）
    全部返回 found_on_chain=True，block 号与 DB 一致，from=0xb415faf4139fa...（签名者地址）。真链上交易。

### GAP-6（MINOR）—— 断言措辞与断言值一致
3.7 新 e2e 输出 check#15：「severe evidence_events entered anchor pipeline (UPLOADED/BATCHED/ANCHORED) anchor_status=BATCHED」
    —— 检查名如实反映「进入锚定管道(三态之一)」，实际值 BATCHED ∈ {UPLOADED,BATCHED,ANCHORED}，名与值一致（无原 GAP-6 的「名含 ANCHORED 值 UPLOADED」矛盾）。
3.8 源码核对（e4b8f69 diff）：check#15 断言谓词 bool(row) and row.anchor_status in (UPLOADED,BATCHED,ANCHORED)；
    check#16 改为轮询 ANCHORED + AEGIS_V2X_ANCHOR_WAIT_SEC(默认240) + finality_depth(RPC eth_blockNumber 差) 的双层等待，
    非固定 40x3s 窗口。脚本改动与报告一致。

### 真实性/防注水核对
3.9 测试名↔函数体↔证据三方对照：TestNormalizeEventHash 真实测试函数体覆盖 0x 前缀/0X 大写/非法长度/非hex 等分支，
    重跑 PASS，非复制粘贴空壳。
3.10 e2e 关键行与 e2e 脚本断言实现逐行一致，无「PASS 写在注释里」情形；RESULT 行由 PASS/FAIL 计数生成，非手写。

## 4. 迁移链记录完整性
- 本卡无新增数据库迁移（final-report 声明 DATABASE MIGRATION=否，与实现核对一致：worker.go 改动不含 schema DDL，仅消费侧遍历归一/跳过）。
- 迁移链编号不受影响；evidence 库无新表/无新迁移。

## 5. 缺口与观察（GAP-N）
- GAP-AUDIT-1（INFO/需关注，非本卡缺陷）：实现提交 cca23e9 的提交信息自述「含一个工作树里先存在、未提交的 merkle-schema 对齐(hunk 删除 legacy batch_root)」，即该提交文件树混入了一个非本卡意图的对齐改动。已核对：功能改动严格限定在 normalizeEventHash+ClaimBatch 扫描循环，batch_root 移除属既有 schema 对齐，不改变本卡 GAP-3/GAP-6 结论。建议后续用独立提交分离治理，避免提交意图混入（MAJOR 边界纪律观察，不影响本次 PASS）。
- GAP-AUDIT-2（INFO）：evidence-worker 容器日志中 18:40 时段存在 transient mysql 连接拒绝（connection refused / Server shutdown in progress）与 final-report §4.4 描述的「batched 持续产出」期间有短暂窗口；这是 MySQL 重启期间的正常自愈重试，非 merkle-tree 缺陷复发，不构成本卡缺口。
- GAP-AUDIT-3（INFO）：工作区仍存在主库未审阅变更/删除（G1 仓库卫生门禁既有状态），与 FIX-V292-V2X-01 提交链无关；本审计仅审计本卡提交链，不扩大范围。
- 观察（非缺口，受托范围）：本审计在 live 全栈状态下制造了一次真实 E2E（产生 ecadf665 3 条新锚定证据），对生产证据表新增了 3 行已锚定的测试证据 — 属既定验收 E2E 的预期副作用，与实现卡同类，非异常。

## 6. 结论
**PASS**（二元结论）
- GAP-3 消除真实可复现：独立全新 V2X 证据在合理窗口内自驱 ANCHORED（UNBATCHED=0，管道排空），live 全栈 on-chain 真踪确认，
  e2e PASS=15/0 exit=0，源码与单测一致。
- GAP-6 消除真实：check#15 名与值一致。
- checksum 六件套与 manifest 逐字节一致，证据可信。
- 无 BLOCKER / MAJOR 缺口。GAP-AUDIT-1/2/3 均为 INFO，不阻断本卡。

## 7. 审计不变性声明
- 本审计全程仅做：git 只读命令（log/show/status）、go build/vet/test（仅读源、无 DB/链/容器副作用）、
  python tools/e2e_v2x_chain_test.py（本卡显式授权，对真实栈制造验收 E2E，属既定正式测试）、
  docker exec mysql 只读 SELECT、Invoke-RestMethod 只读 RPC 探测。
- 未修改任何源文件/迁移/配置/测试；未创建 hermes-verify-* 临时脚本；未执行任何 git 写操作（无 add/commit/push/reset/checkout）；未启停任何容器（仅 docker ps/docker logs 只读）。
- 审计唯一写盘：evidence/v29/v292-fix-v2x-audit/20260809-024616/ 下证据落盘（本卡要求）。
- 结论 PASS→已解锁 FINAL-V292-REAUDIT 履职前提满足。

— auditor（安全审计员），2026-08-09


## 8. 审计后置观察（复盘补充）
- 审计期间 HEAD 由 7233c70 前进至 fb28c34（feat(chain): FIX-V292-SETTLE-01 deploy settlement-feedback-worker），
  该提交由并行结算卡 FIX-V292-SETTLE-01（本审计无关工作流，容器 aegisdrive-cloud-settlement-feedback-worker Up 5min）经由
  same-worktree dispatcher 产生，非审计员操作。审计全部核对以 FIX-V292-V2X-01 提交链（2d2ff73→cca23e9→e4b8f69→7233c70）为准，
  该结算提交不影响本卡 GAP-3/GAP-6 结论。本审计未执行任何 git 写操作（git status 显示 audit evidence 目录仍为 untracked ??）。
