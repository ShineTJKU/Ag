# RM2-03 PROPOSED 范围分析（待 P1 G3 PASS 后细化冻结）
> PROPOSED / NOT_CANONICAL —— 非受控基线，不据此编码。仅作待冻结草案。
> run-id: evidence/rm2/rm2-03/20260809-180228 @2026-08-09T18:02 (+08:00)
> 依据（全部受控文档引用）: RM2-D2 §15-17/§49/§50/§54/§82/§96/§110/§120；RM2-00B AUTHORITY_MODEL
> §1/§3.3/§4 step5/§5；RM2-00B_migration_plan M3；RM2-ROADMAP 依赖图；代码 ports.go/notwired.go。

## 1. 定位
Eligibility = **Governance authority**（唯一裁决源），AuthorizeTyped 硬门禁 #5，
承接 RM2-04 留下的 `notWiredEligibility{}` 占位（RM2-04 final-report BLOCKED/遗留列出 eligibility=notWired）。
对应工作包（RM2-D2 §96）: **RM2-03A Eligibility model | RM2-03B Eligibility transition**。Gate = **G2**。

## 2. 接口契约（已冻结，不允许改）
代码 ports.go（本任务不允许动接口，仅实现 adapter）：
```go
type EligibilityPort interface {
    Resolve(ctx, subject Subject, domain Domain) (EligibilityState, error)
}
type EligibilityState struct { Status Status; Profile string; Version int64 }
```
- AuthorizeTyped #5（RM2-00B §4 step5）: 任何非 ACTIVE（含 RESTRICTED 且不匹配 domain、PROBATION/
  SUSPENDED/REVOKED/EXPIRED）→ DENY/FREEZE，ReasonCode `ELIGIBILITY_REVOKED`（RM2-D2 §32）。
- 硬门禁顺序固定 CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY；Trust/Risk 不反向覆盖。

## 3. eligibility_profiles 列（RM2-D2 §16）
profile_id / subject_id / subject_type / domain / status / valid_from / valid_until /
restriction_set_json / reason_codes_json / policy_version / source_evidence_root / version /
previous_digest / profile_digest / timestamps
状态机（RM2-00B §3.3）:
```
ACTIVE → RESTRICTED → ACTIVE
ACTIVE → PROBATION → ACTIVE | SUSPENDED
SUSPENDED → ACTIVE（恢复）
ACTIVE|RESTRICTED|PROBATION|SUSPENDED → REVOKED（terminal）
任何 → EXPIRED（valid_until 到期）
```
版本化: previous_digest→profile_digest 链（Eligibility ROW 版本化，供 AuthoritySnapshot eligibility_digest）。

## 4. bindings（统一版本化）— M3 同捆绑
RM2-D2 §18 + RM2-00B §5 表: bindings 替代/对齐 vehicle_gateway_bindings。
binding_id / binding_type / subject_a_type+id / subject_b_type+id / status / epoch /
valid_from / valid_until / source / policy_version / previous_binding_digest / binding_digest / timestamps。
（注意: bindings 还与 RM2-06D ReplaceBinding 生产接线相关，须在卡片细则里界定与 RM2-04 现有 binding
adapter 及 RM2-06 的重复/边界，避免两任务都建 bindings。）

## 5. 迁移号（PROPOSED）
RM2-00B_migration_plan M3 = **82**（eligibility_profiles + bindings 版本化 v1）。
- 状态=PROPOSED；须在 P1 G3 PASS + 任务卡冻结时，于**合并基线**（主仓库 79 vs worktree 67 双线已裁决）上复核无撞号再申报治理批准。
- 60/61/62 预留不可占。一个域一个迁移，禁止一张 migration 建 40 表。
- 迁移实现须 `/go:build` + 真实 MySQL 集成测试 + `upN_integration_test.go`（沿用现网模式，证据 evidence/rm2/rm2-03/<run-id>/）。

## 6. 建议实施拆解（在卡片内细化）—— RM2-03A
1. migration up82（eligibility_profiles + bindings 列约束 + previous_digest/profile_digest 计算辅助）。
2. eligibility 包: EligibilityDomain 判定（ActionType→domain 映射）、restriction_set 解析。
3. 真实 Eligibility adapter 替换 notWiredEligibility: 读 eligibility_profiles 最新版本 → EligibilityState。
4. bindings 版本化 adapter（替换/对齐 RM2-04 所用 binding 路径，需与 06D 对齐）。

## 7. 建议实施拆解 —— RM2-03B（transition）
- Eligibility 状态推进由 settlement→transition（SUSPEND_ELIGIBILITY / RESTORE_ELIGIBILITY 枚举已在
  RM2-D2 §37 transition_types 定义）驱动，写新的 profile 版本（version+1，previous_digest 链）。
- 与 RM2-06 transition 引擎、RM2-06E V2X / 06C OTA / 06D DK 的 Eligibility feedback 端到端接线对齐。

## 8. 验收草案（卡片冻结时的起点；需 team-lead/auditor 复核）
- go build + go test ./internal/eligibility/... ./internal/authorityruntime/... -count=1（新增用例）
- 负向矩阵（每域至少一个）: ELIGIBILITY_REVOKED / expired / restricted-不匹配domain / probation /
  suspended / 版本 CAS 冲突（previous_digest 不符）。
- E2E（RM2-D2 §102-107 相关）: Eligibility ACTIVE→REVOKE→AuthorizeTyped DENY 路径真实。
- 回归: 既有 RM2-04 e2e_typed_authorization + e2e_no_vehicle 全 PASS（不破坏 16 态 operations）。

## 9. BLOCKED 记录（本 run 未编码）
- 无任务卡、无迁移授权、P1 G3 未 PASS、G2 依赖 RM2-05/06 —— fail-closed，不编码。
- 本文件为 PROPOSED 草案，是否回收由 team-lead 决定；一旦 P1 G3 PASS 且卡片冻结，本草案可作细则底稿。

— backend-dev | 2026-08-09
