# TASK: RM2-12A V2X Location Integrity（位置完整性声明 + 轨迹合理性门）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（ADR-010 v0.3，2026-08-12） |
| implementation_status | COMPLETED（4 commits：eede2b9 + 06dfe78 + 30e35df + 4c45562 @ feature/rm2-12a-v2x-location-integrity） |
| validation_status | VALIDATED_IMPLEMENTATION（e2e 9/0 真实 DB = 有效实现证据；**不是终审 PASS 充分条件**） |
| integration_status | COMMITTED（实现 + evidence 1d0aca7） |
| acceptance_status | **ACCEPTED（2026-08-12 FINAL AUDIT PASS 13/13；独立 golden oracle + A1-A9 重审全过）** |
| final_status | **ACCEPTED（canonical commit 59b1eb8）** |
| cr | ADR-010 v0.3（RATIFIED）+ 设计文档 v0.3（§2.3 D2/D3/D10/D11、§3.1 up96） |
| 能力切片 | v2x/location-integrity（新增，实施时按治理流程登记） |
| 授权 | **开发授权 = YES（ADR-010 v0.3 RATIFIED）** |
| migration | RM2 reserved 90..99 内 claim：**up96**（2026-08-12 核查 96 空闲；claim 前 grep 确认） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = **32487e4**（feature/rm2-12b-v2x-physical-root HEAD，12B ACCEPTED head；含 RM2-11 closure 链 + 12B phase-1/2）
**BASE 冻结记录（2026-08-12，12B ACCEPTED 后）**：
- 候选 = 12B 分支 HEAD `32487e4`（12B canonical accepted head）
- NEXT_FREE_MIGRATION = 96（up96 空闲已复查；claim 前 grep 确认）
- WORKTREE_CLEAN = YES（建 worktree 时验证）

## 任务目标（ADR-010 v0.2 D2/D3/D10/D11 + 设计 §1.3 FR-1/2/3/15/16 + INV-3/7）

**结论上限: `LOCATION INTEGRITY & TRAJECTORY PLAUSIBILITY = PRODUCTION`（摘要生成 + Sensor Provenance + 风险分级门，攻击注入可证）**

范围锁定（用户拍板后执行，禁止扩缩）：
```text
v2x_observation_locations / v2x_trust_factors 表（up96）
LocationIntegrityState 状态机：TRUSTED / DEGRADED / SUSPECT / UNTRUSTED（命名枚举，禁止数值比较）
Sensor Provenance（FR-15）：source / collection_time / freshness / quality / trust_domain /
  attestation_state（A0..A3 命名分级，软件环境封顶 A2）/ sensor_consistency_digest
  语义：同 sensor_root 的"独立传感器"不构成交叉验证（伪多源检测）
车端（aegistrust-gateway-go v2x）签发前多源一致性检查：GNSS↔IMU↔轮速↔转向↔地图匹配
sensor_consistency_digest：只出摘要（域分隔 commitment），绝不携带原始传感器数值出站
trajectory_digest：P(t-n..t) 摘要链（哈希链证明连续性，不证明内容真伪——边界明示）
云端 L3 门：UNTRUSTED → 权重=0（INV-3）；SUSPECT → 仅辅助权重；DEGRADED → 按事件风险分级
云端 L4 门：运动学连续性（瞬移/速度/方向突变）+ 地图拓扑 + 历史轨迹对比
事件风险分级（FR-16/INV-7）：event_class = R1_NORMAL / R2_HIGH_IMPACT
  R1：DEGRADED 减权参与；R2（重大事故/道路封闭/紧急制动/大规模重规划）：DEGRADED/SUSPECT
  → 可广播（UNVERIFIED/TENTATIVE）≠ 可进入 EVENT_CONFIRMED 法定人数
  （原则冻结："允许表达 ≠ 允许影响全局事实"）
金标向量：多源一致性算法独立实现对照（参考 Broumandan & Lachapelle 思路）
```

传感器数据源（Q2 已拍板）：Signal Hub / 场景编排器生成 + 金标向量双轨，证据标注 SIMULATED/SYNTHETIC。
欺骗剖面（R-Q2 已冻结，预注册四类）：
```text
S1 仅 GNSS 被欺骗      → 可检测（IMU/轮速/转向/地图交叉，金标向量断言）
S2 GNSS + map 被欺骗   → 可降级（SUSPECT/TENTATIVE 上限）
S3 GNSS + IMU 同源伪造 → 明显降级，不声称检测（轨迹门仍可拦截极端瞬移）
S4 整个 sensor provider 被控 → 诚实承认无法独立确定，依赖外部 Witness（12C）
论文锚点：sensor consistency ≠ sensor independence
```
不做：RSU 见证（12C）；物理根（12B）；导航消费方；硬件传感器接入；绑定证明链。

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/up96.go（新增）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up96，仅此范围）
apps/aegistrust-gateway-go/internal/v2x/**（摘要生成 + 状态机，仅新增文件/函数，不破坏现有 Evaluate）
apps/cloud-workers-go/internal/v2x/**（L2/L3 门 + 因子表读写）
tools/e2e_v2x_location_integrity_test.py（新增验收脚本）
tools/golden_vectors/（新增金标向量数据集，若目录不存在则新建）
evidence/rm2/rm2-12a/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
消息信封现有字段语义（新增字段需协议 CR——本卡只在内部结构增加，不改变已上线协议字段）
OTA/DK/Offline 范围、已有 e2e 脚本参数（新增文件除外）、v2x_reputation 表结构、依赖版本、构建配置
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd apps/aegistrust-gateway-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_v2x_location_integrity_test.py   # 全 PASS：
#   GNSS spoof 金标向量 → UNTRUSTED → DO_NOT_COUNT（INV-3）
#   500m/1s 瞬移 → TRAJECTORY_PLAUSIBLE=FALSE → DO_NOT_COUNT
#   R1 事件无 IMU（DEGRADED）→ 减权参与，不达 CONFIRMED（除非多样性补齐）
#   R2 高影响事件（重大事故）DEGRADED/SUSPECT → 可广播（UNVERIFIED/TENTATIVE）≠ 可进 quorum（INV-7）
#   SUSPECT → 仅辅助权重
#   Sensor Provenance：同 sensor_root 伪多源不构成交叉验证（FR-15）；provenance 字段结构断言
#   摘要不可逆性：出站消息无原始 IMU/轮速/转向数值字段（结构断言）
#   金标向量对照：一致性算法独立实现输出一致
# 回归：python tools/e2e_v2x_physical_root_test.py 全 PASS（12B）
#      python tools/e2e_v2x_chain_test.py 15/0、e2e_v2x_pseudonym_test.py、e2e_v2x_feedback_test.py
```

## 必须产生的证据

- evidence/rm2/rm2-12a/<ts>/：git/build/tests/e2e.txt / db.txt（v2x_observation_locations + v2x_trust_factors）/
  negative.txt（UNTRUSTED 拒绝 / 瞬移拒绝）/ golden.txt（金标向量对照）/ privacy.txt（摘要不可逆结构断言）/
  production-callers.md / migration.txt / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + INV-3 实证 + 金标向量对照一致 + 隐私断言通过 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：金标向量独立运行；出站结构断言（无原始传感器字段）；UNTRUSTED/SUSPECT/DEGRADED 三态行为；
缺传感器 fail-degraded 语义；迁移号 claim 正确。

## 停止条件

max_remediation_rounds = 2。
