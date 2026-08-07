# AegisTrust V2.9.1 FIX-WP2-01 最终报告（tierAtLeast 排序语义修复）

> 日期：2026-08-07 | 任务：kanban t_19fd9e77da418（FIX-WP2-01）| 角色：backend-dev（实现）
> 分支：main（基线 HEAD cd4f4a4）| 修复目标：G2 信誉治理 Gate MAJOR-1（tierAtLeast 层级排序反转）
> 上游依赖：audit-WP2（t_d0405ee2，done）；G2 gate-approval.md（§4 MAJOR-1 独立复核）
> 授权：任务卡 t_19fd9e77da418 明确列出修复要求/验证/提交步骤，构成本次实现的开发授权。

---

## 0. 修复范围（对照任务卡硬边界）

- 只修改 packages/legitimacy/（纯 Go 模块 aegisdrive/legitimacy，无 DB/链耦合）。
- 未改其他包；未改迁移（无 upNN）；未创建 hermes-verify-* 临时脚本。
- 代码变更 3 文件：snapshot.go（修复）+ sliceb_scenario_test.go（语义修正断言）+ tier_gate_test.go（新增回归测试）。

## 1. 缺陷复述（G2 MAJOR-1，独立重放确认）

packages/legitimacy/snapshot.go 原 tierAtLeast：

    order := map[TrustTier]int{
        TierFrozen: -2, TierUnassessed: 0, TierNormal: 1, TierObserved: 2,
        TierRestricted: 3, TierHighRisk: 4,
    }
    return order[actual] >= r   // r 缺省=1（NORMAL）

数值序把 RESTRICTED(3)/HIGH_RISK(4) 排在 NORMAL(1) 之上。决策层 check #5
tierAtLeast(EffectiveTier, RequiredTierForAllow) 在 RequiredTierForAllow 缺省=NORMAL 时，
TierHighRisk(4>=1)=true、TierRestricted(3>=1)=true，即降级主体可越过“达到 NORMAL”关卡，
在其余 gate（legitimacy/confidence/dim）均满足时可达到 DecAllow / DecAllowWithLimits，
与 V2.9.1 §9.5 阶梯（UNASSESSED -> NORMAL -> OBSERVED -> RESTRICTED -> HIGH_RISK -> FROZEN，
向右损害递增）相悖。HIGH_RISK 语义=“暂停新 Allocation / 不签发新 Lease / 人工复核”。

## 2. 根因与修复

根因：tier 被当作“越高越好”的线性分，但阶梯实际是“损害递增”。修复：将 tier 归一化为
信任度秩（higher = 越有权获得 plain ALLOW），使 RESTRICTED/HIGH_RISK 低于 NORMAL 默认关卡。

    tierRank := map[TrustTier]int{
        TierObserved:   4,
        TierNormal:     3,
        TierUnassessed: 2,
        TierRestricted: 1,
        TierHighRisk:   0,
        TierFrozen:     -1,
    }
    return tierRank[actual] >= requiredRank   // required=="" 时 requiredRank=tierRank[TierNormal]

语义对照（修复后）：
- 默认 RequiredTierForAllow=NORMAL：NORMAL(3>=3)/OBSERVED(4>=3) 通过 -> ALLOW；
  UNASSESSED(2>=3)/RESTRICTED(1>=3)/HIGH_RISK(0>=3) 拒绝 -> DENY。FROZEN 由更早的 check #2 硬冻结。
- 显式 RequiredTierForAllow=OBSERVED：OBSERVED(4>=4) 通过（保住 #22 语义）；
  NORMAL(3>=4)/RESTRICTED/HIGH_RISK 拒绝。HIGH_RISK 不再能自授。

## 3. 变更明细（diff 摘要）

- snapshot.go：tierAtLeast 用归一化 tierRank 替换原 order 映射（+25/-7 行范围内，见 git diff）。
- sliceb_scenario_test.go：TestSliceB_EndToEndScenario 中 HIGH_RISK 主体 + RestrictionSet 受限操作
  的期望决策由 DecAllowWithLimits 修正为 DecDeny（见 §5 语义变更披露）。#22 restriction->ALLOW_WITH_LIMITS
  证明保留在 TestAcceptance22（健康 OBSERVED 主体）。
- tier_gate_test.go（新增）：6 个回归测试——HIGH_RISK/RESTRICTED/UNASSESSED->Deny（默认 NORMAL）、
  NORMAL/OBSERVED->Allow（默认 NORMAL）、OBSERVED@OBSERVED->Allow（#22 语义锁定）。

## 4. 回归测试输出（正式命令 stdout/legitimacy_tests.txt，22/22 PASS）

go build ./...   EXITCODE=0
go vet ./...     EXITCODE=0
go test -v -count=1 ./...  : 22/22 PASS = 16 基线 + 6 新增

新增测试全部 PASS：
- TestTierGate_HighRiskDeniedAtDefaultNormal    PASS（HIGH_RISK -> DENY @ 默认 NORMAL）
- TestTierGate_RestrictedDeniedAtDefaultNormal  PASS（RESTRICTED -> DENY @ 默认 NORMAL）
- TestTierGate_UnassessedDeniedAtDefaultNormal  PASS（UNASSESSED -> DENY @ 默认 NORMAL）
- TestTierGate_NormalAllowedAtDefaultNormal     PASS（NORMAL -> ALLOW @ 默认 NORMAL）
- TestTierGate_ObservedAllowedAtDefaultNormal   PASS（OBSERVED -> ALLOW @ 默认 NORMAL）
- TestTierGate_ObservedPassesObservedRequirement PASS（OBSERVED @ OBSERVED -> ALLOW，#22 保留）

## 5. 语义变更披露（需 team-lead/auditor 复核）

任务卡要求“确保 TierHighRisk/TierRestricted 在默认 RequiredTierForAllow=NORMAL 时被 Deny；
保持其余验收点语义不变”，并新增 HIGH_RISK->Deny / RESTRICTED->Deny / NORMAL->Allow 回归测试。

本修复在满足上述要求的同时，necessarily 改变了 TestSliceB_EndToEndScenario 中一处
既有断言：该场景以 HIGH_RISK 主体（一次 CRITICAL 冲突后）+ RestrictionSet 受限操作 +
RequiredTierForAllow=OBSERVED，原断言为 DecAllowWithLimits；修复后该主体按 §9.5 语义被
tier gate 拒绝为 DecDeny。

理由（fail-closed，与 audit MAJOR-1 / G2 gate 结论一致）：
1. 该场景正是 MAJOR-1 所述“HIGH_RISK 可经决策层获得 ALLOW 类结果”的漏洞载体之一。
2. audit MAJOR-1 明确“当前无测试覆盖 HIGH_RISK -> snapshot 决策路径”，并建议补
   HIGH_RISK -> DENY/REQUIRE_STEP_UP 决策测试；本修复即补足该路径，并使场景测试与之对齐。
3. HIGH_RISK 语义（§9.5）= 暂停新 Allocation / 人工复核，属硬性降级，需 remediation/recovery
   才能重新准入；不能经 bare tier pass 或 blanket allow-with-limits 自动获权。
4. #22 RestrictionSet 真正改变授权 -> ALLOW_WITH_LIMITS 的验收点未被删除：它由
   TestAcceptance22（健康 OBSERVED 主体）完整覆盖并通过。

若 team-lead 认定 HIGH_RISK+restriction 应保持 ALLOW_WITH_LIMITS（而非 DENY），可通过在
决策层将 Restriction 校验置于 tier gate 之前的方式恢复——但那是另行决策的语义重构，超出本卡
“调整 tier 比较”的修复范围，需单独立卡。本卡按 fail-closed + 任务卡字面要求交付。

## 6. 验证证据

- stdout/legitimacy_tests.txt（22/22 PASS，真实执行 go test -v -count=1）
- stdout/legitimacy_build.txt（EXITCODE=0）、stdout/legitimacy_vet.txt（EXITCODE=0）
- commands/test-commands.txt（正式命令原文）
- checksums.sha256（本目录文件完整性校验和，可独立重算）

## 7. 完成标准对照

- [x] 修复 HIGH_RISK/RESTRICTED 在默认 NORMAL 时被 Deny
- [x] 保持其余验收点语义不丧失（#22 由 TestAcceptance22 保留；其余 16 基线测试全 PASS）
- [x] 新增回归测试：HIGH_RISK->Deny、RESTRICTED->Deny、NORMAL->Allow（+ UNASSESSED->Deny、OBSERVED->Allow、OBSERVED@OBSERVED）
- [x] 正式命令验证：go test 22/22 PASS + go vet exit=0，stdout 落盘
- [x] 单独 commit：fix(legitimacy): tierAtLeast ordering semantics per V2.9.1 tier ladder
- [x] 七件套 + final-report.md（evidence/v29/fix-wp2-01/20260807-095919/）
