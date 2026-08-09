# RM2-01 PROPOSED 范围分析 — KERI Verifier 服务（待 P1 G3 PASS + 卡片冻结后细化）
> PROPOSED / NOT_CANONICAL —— 非受控基线，不据此编码。仅作待冻结草案。
> run-id: evidence/rm2/rm2-01/20260809-192025 @2026-08-09T19:20 (+08:00)
> 依据（受控文档）: RM2-ADR-001 DECISION-02（OPTION A = keripy 独立 verifier）；
> 2026-08-09_RM2_D2_baseline §6-13（ControlStatePort/control_states/control_events/KeyStateCheckpoint/合约）、
> §90（verifier 不可用→BLOCKED）、§110 G1、§118/§119/§120；RM2-00B_migration_plan M1=80/M2=81；
> RM2-ROADMAP P2 依赖图。工作包（RM2-D2 §89 拆解）: RM2-01A verifier service skeleton |
> RM2-01B Inception/Rotation/Recovery/Fork validation | RM2-01C Go ControlState adapter。Gate = **G1**。

## 1. 定位
KERI 连续密钥控制 = **Identity / Control authority** 的唯一验证源（Control Plane，D2 Layer A）。
RM2 正式路线 = **OPTION A**（Python + keripy 独立 verifier 服务），Go 不为 RM2 重写 KERI。
硬规则: **KERI VALID ≠ BUSINESS ALLOW** —— 任何硬门禁失败不能被 KERI 有效覆盖（ADR-001 DECISION-02）。

## 2. 边界（写死）
keripy 只负责: KEL 验证 / inception / rotation 语义 / key-state 解析 / next commitment 验证 /
fork 检测 / recovery 验证（protocol truth）。
Go 负责: Identity / Binding / Eligibility / Capability / Trust / Risk / TypedAuthorization /
Evidence → Besu → Settlement → Transition / OTA/DK/V2X governance（业务 truth）。
KERI 业务签名与 Gateway Operation Key (P-256) **绝不混为一套**（D2 §8）。
业务授权 = Operation signature valid AND Operation key binding current AND Control identity healthy。

## 3. 服务契约（services/keri-verifier，Python）
- API1 POST /v1/events/verify —— 校验 KERI event（inception/rotation/interaction/recovery/fork）
- API2 GET  /v1/aids/{aid}/state —— 当前 key-state（current key digest / sequence / next commitment）
- API3 POST /v1/aids/{aid}/recover —— recovery 验证
- Go 通过**稳定接口**消费 VerifiedControlState，不依赖 keripy 内部 API（D2 §6 ControlStatePort）。
- 生产接线纪律（D2 §90）: verifier 不可用 → **BLOCKED**；不得 fallback "cached valid forever"；
  可配短 TTL，超 TTL BLOCKED。此为本卡实现时的硬约束。

## 4. ControlStatePort 接口（D2 §6，冻结不允许改）
```go
type ControlStatePort interface {
    Resolve(ctx context.Context, subjectID string) (ControlState, error)
    VerifyEvent(ctx context.Context, event ControlEvent) (VerifiedControlEvent, error)
}
```

## 5. 数据模型（control_states / control_events —— 归属 RM2-02，本卡只定义口径）
control_states（D2 §9）: subject_id PK / aid / sequence_number / latest_event_digest /
previous_event_digest / current_key_digest / next_key_commitment / witness_state_digest / status /
verified_at / verification_source / version / timestamps。
status: ACTIVE / ROTATING / DISPUTED / FORKED / RECOVERY_REQUIRED / REVOKED / CLOSED。
索引: UNIQUE(aid) / INDEX(status) / INDEX(sequence_number)。
control_events（D2 §10，append-only）: UNIQUE(aid, sequence_number, event_digest；
same aid+seq 不同 digest → CONTROL_FORK + status=FORKED。
**落库迁移归 RM2-02A（M1=80）与本卡 child RM2-02**；本卡 RM2-01 用 service+adapter 验证语义，
不重复建表。

## 6. 迁移规划（PROPOSED，卡片冻结时复核）
RM2-00B_migration_plan: M1=**80**（control_states/control_events，RM2-02A）、M2=**81**
（key_state_checkpoints + KeyStateCheckpointRegistry.sol，RM2-02B/02C）。状态=PROPOSED。
keri-verifier（Python）服务本身不占用 MySQL 迁移号。60/61/62 预留不可占。
迁移实现须沿用现网模式（/go:build + 真实 MySQL 集成测试 + upN_integration_test.go），在 P1 G3 PASS
后的合并基线上复核无撞号再申报治理批准。

## 7. G1 门禁内容（D2 §110，需 RM2-01+RM2-02 联合成立）
Inception / Rotation / Old key DENY / Fork / Recovery 全 PASS。
G1 需验证: current key state 解析正确；old key 签名 DENY；fork 检测生效；recovery 后 key-state 收敛。
RM2-G2 还须含两条边界测试（ADR-001）:
- `KERI ACTIVE + Eligibility REVOKED → DENY`
- `KERI FORKED + 其余全绿 + Trust 100 → FREEZE`

## 8. 验收草案（卡片冻结时的起点；需 team-lead/auditor 复核）
- keri-verifier service: 真实 keripy 校验 inception/rotation/recovery event（非 mock），
  输出 VerifiedControlState 稳定结构。
- Go ControlState adapter: 消费 service 输出 → ControlState{status=ACTIVE/FORKED/...}。
- 负向矩阵: 无效签名 / old key / 顺序错误 / digest 不匹配 / fork / recovery / invalid event 拒绝。
- E2E-01 Control Conflict 前半段（D2 §102）: KERI Inception → ControlState ACTIVE → 接入后续
  Eligibility/Capability/TypedAuthorization 链路（全链 E2E 需 RM2-02/03/04 接线成立）。
- 回归: 既有 RM2-04 e2e_typed_authorization + RM2-06 capability 全 PASS（不破坏 16 态 operations）。

## 9. BLOCKED 记录（本 run 未编码）
- 无任务卡、无迁移授权、P1 G3 未 PASS、G1 依赖 RM2-02（child，未开工）—— fail-closed，不编码。
- 本文件为 PROPOSED 草案，是否回收由 team-lead 决定；一旦 P1 G3 PASS 且卡片冻结，本草案可作细则底稿。

— chain-dev | 2026-08-09
