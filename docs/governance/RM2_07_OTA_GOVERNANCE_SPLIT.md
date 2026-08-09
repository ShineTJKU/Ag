# RM2-07 OTA GOVERNANCE SPLIT + SEQUENCING DECISION

> 状态: **RATIFIED** | 2026-08-09 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2-D2 §49-57、RM2_P2_SCOPE_DECISIONS（F/G/L）、RM2-ADR-001、RM2-01/02（KERI+Checkpoint）
> 性质: RM2-07 拆卡 + 三边界锁死 + gateway-v2 挂起

## 决策

```text
1. RM2-07 拆成 07A..07G 七张线性卡，严格顺序，不一次大包派发。

2. 三边界锁死：
   B1: Supplier/OEM 是真实不同治理主体（Identity ├── SUPPLIER / └── OEM_APPROVER），
       分别经 Binding/Eligibility/Capability；禁止 admin(role=supplier/oem) 冒充。
   B2: ECU 可模拟执行（SIMULATED_ECU_PROVIDER），但治理对象必须真多 ECU 模型
       （vehicle → gateway → ecu-adas/body/ivi）；Release 必须明确
       target_vehicle/target_ecu/hardware_profile/from_version/to_version。
   B3: RM2-07 必须复用 KERI + KeyStateCheckpoint（RM2-01/02 成果），不另造 OTA 身份检查。
       授权链: KERI ControlState → KeyStateCheckpoint FINALIZED → Identity →
       Supplier/OEM Binding → Eligibility → CapabilityEpoch → Trust/Risk →
       OTA Domain Policy → TypedAuthorization。

3. RM2-07 完成判据（07G 全过才允许 RM2-07 = DONE / OTA GOVERNANCE = PRODUCTION_CLOSED）：
   Supplier ACTIVE → Release Proposal → OEM APPROVED → Target ECU matched →
   Pre-State valid → TypedAuthorization → OTAPermit → Gateway Accept Recheck →
   KeyGrant → First-Step Recheck → SIMULATED_ECU_PROVIDER execute → Evidence →
   Merkle → QBFT → Settlement → Capability/Eligibility Transition →
   下一次 OTA Authorization 读取新状态。
   不是 07A..07F 都有代码就算完成。

4. gateway-v2 / TASK-013 = DEFERRED_BY_RM2-07（挂起）。
   等 RM2-07G 完成后判断哪些需求已被 RM2 OTA Accept/First-Step/Offline-DK 覆盖，避免重复造。

5. C 汇总报告不做正式；保留 CORE checkpoint：
   KERI = DONE / KeyStateCheckpoint = DONE / G3 Feedback = DONE / OTA Governance = NEXT。
   等 RM2-07 完成做阶段审计。

6. 主线顺序锁死：
   CORE ✅ → 07A → 07B → 07C → 07D → 07E → 07F → 07G → OTA GOVERNANCE GATE → RM2-08
```

## 卡拆分明细（tasks/active/ 每张细化）

| 卡 | 范围 | 关键验收 |
|---|---|---|
| RM2-07A | Supplier Identity & Eligibility | 独立 Supplier 主体；REVOKED 时签名有效也不能 proposal；禁止 admin 冒充 |
| RM2-07B | OEM Approval | OEMIdentity + Approver Binding + Release Proposal + OEMApproval；approval 绑定 release_digest+supplier+policy_version；replay/wrong release DENY |
| RM2-07C | Multi-ECU Target Binding | Vehicle→Gateway→ECU；Release→TargetECU；hardware profile/from/to/version/compatibility digest；执行 SIMULATED_ECU_PROVIDER |
| RM2-07D | Pre-State + OTAPermit | VehiclePreState + capability epoch + eligibility version + KERI/Control checkpoint ref + authority snapshot + target ECU + release approval → 不可歧义 OTAPermit |
| RM2-07E | Gateway Accept Recheck | RecheckOnAccept 接真正 production caller；permit 后撤 Supplier/Capability/Binding/Control 任一 → Accept DENY |
| RM2-07F | First Irreversible Step Recheck | 安装前再查；不复用旧 AuthorizationDecision；Accept PASS→随后撤销→install step DENY |
| RM2-07G | Full Governance E2E | 完整链（见决策 3）全过 → RM2-07 DONE |

## 机器可读登记

```yaml
rm2_07:
  split: [07A, 07B, 07C, 07D, 07E, 07F, 07G]
  order: strict linear (07A -> 07B -> ... -> 07G)
  completion: only 07G full-chain E2E PASS => RM2-07 DONE / OTA_GOVERNANCE_PRODUCTION_CLOSED
  boundaries:
    b1_supplier_oem_distinct: true
    b2_multi_ecu_model: true
    b3_reuse_keri_checkpoint: true
  depends_on: [RM2-01, RM2-02, RM2-04P, RM2-06C-B]

gateway_v2:
  status: DEFERRED_BY_RM2-07
  reopen_after: RM2-07G done + coverage review

mainline:
  - CORE (done)
  - RM2-07A..07G
  - OTA_GOVERNANCE_GATE
  - RM2-08
```

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-09
