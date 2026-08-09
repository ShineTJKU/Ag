# audit-FIX-OTA-E2E — GAP-1 关闭复验 Final Report（auditor 独立复验）

## 1. 结论 (Result)
**PASS** — FIX-OTA-E2E-01 GAP-1 (MAJOR) 已关闭，可放行 G-V292-E2E。
FAILURE_RECEIPT_MISMATCH 路径 persisted denied_reason 现在写入真实拒因
(OTA_FLASH_RECEIPT_MISMATCH)，不再是 O24 全检查通过文案。

## 2. 依据
- HEAD: c9bc0c1 (main); 修复 commit adb5e44; 证据 commit c9bc0c1; 基址 d592fd2
- 原审计: evidence/v29/v292-audit-ota-e2e-report.md §5 GAP-1
- FIX 证据: evidence/v29/fix-ota-e2e-01/20260808-084607/ 七件套 + git diff

## 3. 独立复现结果（本审计, -count=1, real MySQL aegisdrive-rm2-mysql:33308）
- gofmt -l 3 源文件: 空 (exit 0)
- go build ./...: exit 0
- go vet -tags=integration ./internal/ota/: exit 0
- go test -tags=integration -count=1 -run TestOTAE2E ./internal/ota/ -v: **3/3 PASS**
  (NORMAL/ATTACK/FAILURE; 输出与 evidence stdout/04 逐字段一致)
- go test -count=1 ./internal/...: 全模块 ok, exit 0
- docker exec 只读 SELECT:
  FAILURE(1b35390af021) verified=0 root_match=0 denied_reason=OTA_FLASH_RECEIPT_MISMATCH (fail-closed)
  ATTACK(2b2fe606)   verified=0 root_match=0 denied_reason=20.3 check 3/7 binding replaced
  NORMAL(89acaaa3)   verified=1 root_match=1 denied_reason=(empty)
- 21/21 checksums 匹配; HEAD blob == evidence artifact (LF 归一); 退出码全 exit=0

## 4. GAP-1 关闭判定
- 代码: buildAndPersist 从 `denied:=res.O24Reason`+fallback 改为 switch，!ReceiptOK 且双门放行时
  写 OTA_FLASH_RECEIPT_MISMATCH -> 根因消除
- 测试: assertSettlementPersisted 双向守卫 (须含 OTA_FLASH_RECEIPT_MISMATCH 且不含
  "all seven checks satisfied") 覆盖 FAILURE 路径
- DB 实证: persisted denied_reason 已是真实拒因

## 5. 安全终态核对
- verified/root_match: FAILURE=0/0, ATTACK=0/0, NORMAL=1/1 —— 未回退
- SETTLED_UNTRUSTED (FAILURE/ATTACK) / SETTLED_TRUSTED (NORMAL) 不变
- SUSPEND 反馈: trust_events OTA_SETTLEMENT_UNTRUSTED -> RESTRICTED x2, TRUSTED -> NORMAL x1
- 修复仅改 denied_reason 计算, 未动 verified/root_match 派生分支

## 6. 非门禁项 (记录待治理)
- GAP-FIX-1 (MINOR): manifest/environment head=d592fd2 标签早于实际 HEAD c9bc0c1
- GAP-FIX-2 (INFO): vendor/aegisdrive/{otaupgrade,trust,canonical} 未跟踪, fresh checkout 构建
  不可复现 (基址即有, 非本 WP 引入; 当前 worktree 构建/测试全通过)

## 7. 审计不变性
- 仅只读核对 + 正式测试复现 + 审计证据/报告写入; 未改代码, 无 git 写, 未启停容器
