# TASK: RM2-FINAL 最终验收（四层闭环 + 双轨报告）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§5 四层 + §9 安全矩阵 + §10 双轨） |
| 能力切片 | final-acceptance |
| 授权 | **开发授权 = YES（auditor 独立验收卡）** |
| migration | 无新迁移 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-INT-GWV2 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §5/§9/§10）

**结论上限: `RM2 FINAL = PASS`（四层闭环 + 全部 CURRENT 能力安全测试 + 双轨报告 + WOULD YOU SIGN）**

### 四层全量闭环（§5，全 PASS 才算）
1. **三域治理闭环**：OTA/DK/V2X 各自 Operation N → Authorization → Execute → Evidence → Merkle → QBFT → Settlement → Transition → State N+1 → Operation N+1 reads N+1（三条全 PASS，无手工 SQL）
2. **Gateway-v2 集成**：Gateway-v2 → AegisTrust → TypedAuthorization → execution → evidence → settlement → feedback（真实生产接口）
3. **Offline DK**：online issue → disconnect → C++ Gateway local verification → offline use → replay rejection → budget exhaustion → reconnect → dual receipt reconciliation → Evidence → Settlement
4. **控制与治理冲突**：KERI VALID+Governance REVOKED → DENY / Governance ACTIVE+KERI FORKED → FREEZE / Checkpoint DISPUTED → FREEZE / Recovered+finalized new checkpoint → re-evaluate

### 安全测试矩阵（§9，全部 CURRENT 能力）
至少：KERI fork / old key after rotation / stale key-sequence / checkpoint mismatch / checkpoint dispute /
binding clone / eligibility revoked / capability stale epoch / capability suspended / high trust cannot override /
high contextual risk / JWT forgery / nonce replay / high-S / operation replay / OTA stale permit / accept-time revoke /
first-step revoke / wrong ECU target / DK lease replay / slot replay / counter rollback / double consume / offline expiry /
device clone / dual-receipt mismatch / V2X pseudonym expiry / allocation replay / counter rollback / quota exhaustion /
malicious legitimate sender / wrong chain / wrong genesis / wrong runtime hash / wrong Merkle root / failed receipt /
duplicate settlement / duplicate transition / worker crash after commit / Redis redelivery / concurrent epoch transition。
未实现的 TARGET 不伪造 PASS。

### 双轨报告（§10）
```text
CUSTOMER DELIVERY ACCEPTANCE = ACCEPTED / REJECTED / BLOCKED
AEGISTRUST DESIGN CONFORMANCE = PASS / PARTIAL / FAIL / BLOCKED
RESEARCH CLAIM SUPPORT = SUPPORTED / PARTIALLY_SUPPORTED / UNSUPPORTED
WOULD YOU SIGN TODAY? YES / NO / BLOCKED
```

## 允许修改

```text
evidence/rm2/rm2-final/**
tools/e2e_final_full_closure_test.py（新增，四层 + 安全矩阵验收脚本）
scripts/verification/final_full_closure.ps1（可选）
最终报告（evidence 内，不修改受控文档）
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
产品代码（只读验收；发现缺陷→回对应卡修复）
伪造未实现 TARGET 的 PASS
```

## 验收命令

```text
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_final_full_closure_test.py  # 全 PASS：
#   四层闭环逐层断言 + 安全矩阵全 CURRENT 能力 + 无手工 SQL grep
python tools/e2e_no_vehicle_test.py 19/0  # 回归
# 产出 evidence/rm2/rm2-final/<ts>/final-report.md（双轨 + WOULD YOU SIGN）
```

## 必须产生的证据

- evidence/rm2/rm2-final/<ts>/：git/tests/e2e.txt（四层 + 安全矩阵）/ layer1-4.txt（逐层）/
  security-matrix.txt（全 CURRENT）/ no-manual-sql.txt / dual-track-report.md（双轨 +
  WOULD YOU SIGN）/ manifest.sha256

## 提交条件

- 四层全 PASS + 安全矩阵全 CURRENT + 双轨报告 → RM2-FINAL = PASS → COMMITTED

## 审计要求

独立 auditor 重放四层 + 安全矩阵；无伪造 PASS；双轨结论与证据一致。

## 停止条件

max_remediation_rounds = 2。
