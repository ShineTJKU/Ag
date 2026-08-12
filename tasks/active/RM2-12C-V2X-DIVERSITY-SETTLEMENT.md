# TASK: RM2-12C V2X Diversity-aware Settlement（Hard Gates/Soft Evidence + 故障域多样性 + 事件状态扩展）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（ADR-010 v0.3，2026-08-12） |
| implementation_status | REMEDIATION_COMPLETE（RM1: 9ad5fd0 + 91b753a + d6c3a41 修复 TRUE INDEPENDENT AUDIT blockers；canonical BASE=876113c） |
| validation_status | VALIDATED_IMPLEMENTATION（RM1 e2e：12C 驱动 12/0 + production-binary E2E 9/9 + 全链回归绿；**不是终审 PASS 充分条件**） |
| integration_status | COMMITTED（canonical；D1 production composition root 真实接通 + D2 SettleEventV2 唯一 canonical settlement + D3 witness production consumer） |
| acceptance_status | **ACCEPTED（Round-3 TRUE INDEPENDENT FINAL AUDIT = PASS，2026-08-13；独立外部执行链 FINAL VERDICT = PASS，evidence/rm2/rm2-12c/remediation-rm1/20260813T010817-independent-audit-round3/）** |
| final_status | **ACCEPTED（canonical；Round-3 独立终审 PASS 依据：PRODUCTION CODE DIFF dc47ef1..ca2cf17 = ZERO、RM1-R3 CANONICAL MANIFEST = MATCH、HG-RG-1..7 全 PASS、Q19/Q20=YES、全矩阵精确匹配。历史链：Round-2 FAIL（manifest 不可复现）→ RM1-R3 evidence-only erratum → Round-3 PASS，均保留可追溯）** |
| cr | ADR-010 v0.3（RATIFIED）+ 设计文档 v0.3（§2.3 D4/D5/D6/D7/D8/D13/D14、§3.1 up97） |
| 能力切片 | v2x/diversity-settlement（新增，实施时按治理流程登记） |
| 授权 | **开发授权 = YES（ADR-010 v0.3 RATIFIED；RM1 remediation 授权 = 独立终审 blocker 修复）** |
| migration | RM2 reserved 90..99 内 claim：**up97**（2026-08-12 核查 97 空闲；claim 前 grep 确认） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-12A/B COMMITTED 后 HEAD，任务授权时冻结>（RM1 canonical BASE = 876113c）

## 任务目标（ADR-010 v0.2 D4/D5/D6/D7/D8/D13/D14 + 设计 §1.3 FR-7/8/9/10/11/12/13/18 + INV-4/5）

**结论上限: `DIVERSITY-AWARE V2X SETTLEMENT = PRODUCTION`（Hard Gates/Soft Evidence + 故障域多样性 + 事件状态扩展 + 两层指标 + 能力反馈闭环，攻击注入可证）**

范围锁定（用户拍板后执行，禁止扩缩）：
```text
v2x_witness_evidence 表 + v2x_events 状态/风险分级扩展（up97）
Hard Gates / Soft Evidence 决策语义（12A 建表，本卡实现决策路径）：
  硬门（决策前，全部必须通过）：CredentialState / LocationIntegrityState /
    PhysicalIndependenceState（四态，12B 提供解析）/ Freshness-Replay-Revocation
  软证据（决策后加权，不改变硬门结论）：BehavioralReputation / EventConsistency /
    ContextualConfidence
  严格顺序：Credential INVALID → DROP；Location UNTRUSTED → DO_NOT_COUNT；
    root duplicated → COLLAPSE TO ONE SOURCE；硬门全过 → 软加权（INV-4：软证据不能覆盖硬门）
故障域多样性结算（FR-8/INV-5）：六维证据图 {physical_root / admin_domain / credential_root /
  sensor_root / collection_path / derivation_root}；多样性法定人数 = ≥2 个故障域分离的来源
  （同 admin_domain / 同 sensor_root 的两"类"来源不构成多样性——复用 Provenance Independence）
事件状态扩展（FR-9/10）：UNVERIFIED / TENTATIVE / CORROBORATED / CONFIRMED / DISPUTED +
  兼容映射；event_class（R1/R2，12A 提供）参与结算约束（INV-7 在 L9 强制）
impact-bounded 语义表：TENTATIVE 仅微调 cost / CORROBORATED 明显调整 / CONFIRMED 才允许重大绕行 /
  DISPUTED 忽略（消费方契约文档化，导航绕行本期不实现——范围边界）
LocationWitness（FR-11/D8）：RSU_SIGNED_LOCATION_WITNESS / CO_LOCATION_EDGE /
  INFRA_TRAFFIC_STATE 证据类型注册 + 仿真 provider（SIMULATED 标注）；
  witness_id/witness_class/subject_pseudonym/road_segment/observed_at/observation_method/
  uncertainty/confidence/provenance/signature；"自己证明自己位置"的外部锚（非简单第三类源）
数据中心一致性（FR-12/D14）：交通 truth = SUMO 容器化（条件依赖，当前 planned/not-implemented）
  或道路图合成流量生成器（SYNTHETIC 标注，禁止伪装真实交通数据）；5 合法签名报 5km/h vs
  truth 50-60km/h → EventConsistency=LOW → DISPUTED
两层指标体系（FR-18，R-Q3 已冻结）：
  安全层：False Event Confirmation Rate / Sybil Amplification Factor / Independent Root Count Error /
          Time to Corroborate / Time to Dispute / FP / FN
  交通影响层：Route Diversion Rate / Travel Time Increase / Affected Vehicle Count /
          Road Load Redistribution / Attack Amplification Factor
  PDAF = 系统计作独立恶意观察主体的数量 / 真实恶意物理主体数量
  单场景解释（1 攻击者 × 16 Gateway × 16 credential 答辩展示）+ 多轮统计
  （N=1/2/4/8 攻击者 × G=1/2/4/8/16 Gateway/攻击者，mean/median/P95 + FECR）
  **16→1 仅为理论预期（hypothesis），实验数据栏 TBD，禁止先写为结果**
Ablation baseline（FR-19，R-Q4 已冻结）：
  B0 Signature-valid only / B1 Credential-count majority / B2 Reputation-weighted voting /
  B3 Pseudonym-level dedup / B4 Physical-root collapse only / B5 AegisDrive full chain
  ——六档全部可运行并输出对比表（回答"效果来自哪一层"）
链上锚定与能力反馈（FR-13）：根承诺锚定 + V2X 作恶 → settlement（domain=V2X）→ LOWER_TRUST /
  SUSPEND_V2X_EVENT_CONTRIBUTION（复用 06E + up93 有界矩阵）。
  **能力冻结语义（RM1 §7 erratum）：12C 不推进 capability_v2x_epoch；不存在 V2X epoch writer。**
  **Trust/Reputation State ≠ Physical Root State ≠ Domain Capability Epoch（三态隔离）**
```

不做：导航/路由消费方实现；真实路侧设施；区块链参与 GPS 真假判断；PC5 无线层；绑定证明链逻辑。

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/up97.go（新增）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up97，仅此范围）
apps/cloud-workers-go/internal/v2x/**（多样性结算 / 事件状态机 / 见证折叠 / witness production consumer）
apps/cloud-workers-go/internal/settlement/**（V2X domain adapter 扩展）
apps/cloud-workers-go/internal/transitionexec/**（LOWER_TRUST / 根状态接线，只读复用）
apps/cloud-workers-go/cmd/v2x-worker/main.go（RM1 production composition root）
tools/e2e_v2x_diversity_settlement_test.py（新增验收脚本）
tools/e2e_v2x_production_binary_test.py（RM1 R5-B 真实生产二进制验收）
tools/e2e_v2x_chain_test.py（RM1 §10 endpoint contract：默认 8556）
evidence/rm2/rm2-12c/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/DK/Offline 范围（有界传播矩阵 up93 种子行不改，仅消费）、已有 e2e 脚本参数（新增文件除外）
v2x_reputation 表结构（兼容视图，不改）、依赖版本、构建配置、导航消费方
capability_v2x_epoch 推进逻辑（RM1 禁止新增 epoch writer）
历史 evidence（80ebd7d / 876113c / archive/** 一律 append-only，禁止改写/删除）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_v2x_diversity_settlement_test.py   # 全 PASS（RM1 更新后 12/0）：
#   硬门优先：CredentialState=VALID + LocationIntegrityState=UNTRUSTED → DO_NOT_COUNT（INV-4）
#   高信誉(95)不能覆盖硬门失败
#   5 自报 + 1 仿真 RSU 见证（故障域分离）→ ≥2 故障域 → CORROBORATED（RSU SIMULATED 标注断言）
#   同 admin_domain / 同 sensor_root 的两"类"来源 → 不构成多样性（INV-5，T8 组合）
#   5 合法签名报 5km/h vs 交通 truth（SUMO/道路图 SYNTHETIC）50-60km/h → EventConsistency=LOW → DISPUTED
#   单一故障域无法独立确认（INV-5）；UNRESOLVED 仅辅助（INV-6，12B 输入）
#   事件状态兼容映射（CANDIDATE→TENTATIVE 等）+ event_class 结算约束（INV-7）
#   V2X 作恶 → settlement → LOWER_TRUST / SUSPEND_V2X_EVENT_CONTRIBUTION（不推进 capability_v2x_epoch）
#   两层指标输出：安全层 7 项 + 交通影响层 5 项 + PDAF 单场景/多轮统计
#     （1 恶意车 × 16 Gateway × 16 credential：credential-count 基线 vs root-collapse；
#       N=1/2/4/8 × G=1/2/4/8/16，mean/median/P95 + FECR；16→1 为理论预期，数据 TBD）
#   B0-B5 ablation：六档 baseline 全部可运行并输出对比表（FR-19）
#   impact-bounded 语义表存在且状态字段正确
#   RM1 D1: TestRM1_ProductionCompositionRoot（R5-A 真实 main.go 静态接线证明）
#   RM1 D2: TestRM1_SettleEventV2IsSoleSettlement（唯一 canonical settlement）
#   RM1 D3: TestRM1_AssessWitnessRelation / _WitnessDimsCollapseSameDomain / _WitnessDimsTwoTrueDomains
#   RM1 R5-B: python tools/e2e_v2x_production_binary_test.py   # 真实 cmd/v2x-worker 二进制 9/9
# 回归：python tools/e2e_v2x_location_integrity_test.py 全 PASS（12A）
#      python tools/e2e_v2x_physical_root_test.py 全 PASS（12B）
#      python tools/e2e_v2x_chain_test.py 15/0（默认 8556 endpoint contract）、
#      e2e_v2x_pseudonym_test.py、e2e_v2x_feedback_test.py
```

## 必须产生的证据

- evidence/rm2/rm2-12c/<ts>/：git/build/tests/e2e.txt / db.txt（v2x_witness_evidence + 事件状态枚举）/
  negative.txt（硬门拒绝 / INV-5）/ diversity.txt（class 计数 + 收敛后计数 + SIMULATED 标注）/
  data-centric.txt（5km/h vs 50-60km/h 矛盾）/ feedback.txt（settlement→LOWER_TRUST）/
  production-callers.md / migration.txt / final-report.md / manifest.sha256
- evidence/rm2/rm2-12c/remediation-rm1/<ts>/：AUDIT_FINDINGS.md / ERRATUM.md / build.txt / vet.txt /
  unit.txt / production-e2e.txt / six-domain-negative.txt / witness-production.txt /
  regression.txt / manifest.sha256（RM1 append-only）

## 提交条件

- RM1 全 PASS + D1/D2/D3 代码级实证 + production binary E2E 9/9 + 兼容映射回归全绿
  → REMEDIATION_COMPLETE → PENDING_TRUE_INDEPENDENT_FINAL_AUDIT（不自签 ACCEPTED）

## 审计要求

审计 Agent 重放：硬门优先（高信誉不覆盖）；故障域多样性计数（同根 collapse 后 + 六维分离）；SIMULATED/SYNTHETIC 标注强制；
事件状态兼容映射；settlement 驱动反馈（无直写）；up93 矩阵未改；无导航越界；capability_v2x_epoch 无未经授权 writer。

## 停止条件

max_remediation_rounds = 2。
