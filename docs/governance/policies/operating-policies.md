# AegisDrive 操作铁律与状态语义

Last updated: 2026-08-14
权威规则文件。所有 Agent 在动代码前必须阅读本文件 + `boundary-contract.md`。
治理关闭阶段另见 `RM2_GOVERNANCE_CLOSURE_POLICY.md`（CR-2026-0814-RM2-GOVERNANCE-CLOSURE 授权）。

## 一、十条铁律

1. **一个需求只有一个权威来源。** 需求以 `docs/baseline/` 索引的权威文档为准，
   禁止按聊天记录或未受控文档臆测实现。
2. **一个任务只有一个基础提交。** 任务包必须标注 `base_commit`，实现 Agent
   从该提交创建干净 worktree。
3. **一个任务只解决一个工程问题。** 禁止在任务中夹带架构变更、无关重构或文档
   修改。
4. **每个任务都有明确允许和禁止修改范围。** 精确到路径；禁止范围包括
   `docs/baseline/**`、公共接口、证据历史目录、依赖关系等。
5. **实现完成不代表验收完成。** `IMPLEMENTED` 之后必须经过
   `VALIDATED` → `ACCEPTED`（或 `REJECTED`）。
6. **验收必须能由另一个 Agent 独立重放。** 验收包包含命令、环境、起始提交、
   退出码、日志、文件哈希、修改范围、残留检查。
7. **失败也必须保留证据。** 证据目录同时收录失败运行，metadata 记录
   `result: FAIL` 与失败项。
8. **项目状态由证据驱动。** 禁止在没有 dated evidence 的情况下把状态写成 PASS。
9. **公共边界变化必须经过 CR。** 见下方「需要 CR 的变更」清单。
10. **进度按已接受能力统计。** 看板数字来自 `capabilities.yaml`，不来自代码量。

## 一·五、权威源优先级

文档冲突时按以下顺序裁决（高优先级覆盖低优先级）：

```text
1. 受控基线（docs/baseline/）
2. 已批准 CR / ADR
3. 项目治理政策（docs/governance/policies/）
4. 当前授权任务包（tasks/）
5. 接口契约（docs/protocols/、API 注册表）
6. 测试与证据（evidence/、测试输出）
7. README 与普通说明文档
8. Agent 报告
```

**Agent 报告不能覆盖代码和证据事实。** 任何"报告声称通过但证据不存在"的
主张按虚假完成处理。

## 一·六、五维状态分离

CR、ADR、TASK、能力**不能共用一套模糊的 status**。所有受控对象使用五个维度：

```yaml
decision_status:      RATIFIED | NOT_RATIFIED          # 决策是否被批准
implementation_status: NOT_STARTED | IN_PROGRESS | COMPLETED   # 代码是否落地
validation_status:    UNTESTED | VALIDATED | REJECTED  # 验收是否通过
integration_status:   NOT_COMMITTED | PENDING_COMMIT | COMMITTED | APPLIED  # 是否进入受控提交
acceptance_status:    NOT_REVIEWED | AUDIT_FAILED | AUDIT_PASSED | ACCEPTED # 独立审计结论
```

示例（提交前 vs 提交后）：

```yaml
# 集成提交生成前
execution_status: COMPLETED
acceptance_status: PASS
integration_status: NOT_COMMITTED
final_status: READY_FOR_COMMIT

# 治理提交生成并复核后
final_status: ACCEPTED
commit: <治理提交哈希>
```

"CR 已批准"不等于"代码已实现"，"验收 PASS"不等于"已提交"。

## 一·七、治理停止条件

每个任务规定 `max_remediation_rounds`（默认 2）。连续修复超过上限时：

1. 暂停当前任务（不继续打补丁）
2. 输出根因报告（需求 / 设计 / 测试 / 工具，四选一或组合）
3. 判断是需求、设计、测试还是工具本身有问题
4. 必要时创建新的 CR 或 ADR 后再继续

防止项目陷入"为了通过证据工具不断修证据工具"的循环。

## 二、需要 CR 的变更

以下任何一项变化，必须先提交 Change Request，授权后才能编码：

- 公共接口 / API 契约 / 跨进程协议
- 数据模型 / 数据库 schema / 迁移语义
- 时间语义 / 时钟一致性
- 状态机定义
- Provider / Adapter 契约（gateway-cpp input adapter、worker contract 等）
- 网络拓扑模型 / 部署拓扑
- 证据格式（manifest、锚定、Merkle、哈希链）
- 验收条件 / release gate 定义
- 外部依赖版本（Go module、npm、pip、vendor 包）
- 安全边界（签名、加解密、访问控制、密钥处理）

## 三、状态语义

### 3.1 能力切片状态（capabilities.yaml）

能力状态必须从代码/证据事实中得出，禁止"文件存在＝功能实现"：

```text
DISCOVERED             从旧文档/目录推断存在（未读代码）
CLAIMED_IMPLEMENTED    从旧文档或文件存在推断实现（未读代码确认）
IMPLEMENTED_VERIFIED   已读代码并确认主要执行路径存在
VALIDATED              已运行测试并产生有效证据
ACCEPTED               独立审计通过 + 证据完整 + 纳入受控提交
REJECTED               审计失败
SUPERSEDED             被新实现取代
BLOCKED                被命名阻塞项卡住
```

升级路径：`DISCOVERED → CLAIMED_IMPLEMENTED → IMPLEMENTED_VERIFIED →
VALIDATED → ACCEPTED`。任何跳级都必须有注明理由的审计记录。

### 3.2 受控对象五维状态

见第一章·六。CR / ADR / TASK / 能力统一使用五维状态分离。

### 3.2 四维成熟度

每个能力切片独立跟踪四个维度：

```yaml
design:         UNDEFINED | DRAFTED | REVIEWED | APPROVED | BASELINED
implementation: NOT_STARTED | SCAFFOLDED | IMPLEMENTED | INTEGRATED
validation:     UNTESTED | UNIT_TESTED | CONTRACT_TESTED | SCENARIO_TESTED | STRESS_TESTED
acceptance:     NOT_REVIEWED | AUDIT_FAILED | AUDIT_PASSED | ACCEPTED | ARCHIVED
```

### 3.3 验收结果集

```text
PASS       验收命令全部通过，证据完整
FAIL       至少一个验收项失败（保留失败证据）
ERROR      工具/环境崩溃，验收无法完成
BLOCKED    依赖缺失或前置条件不满足
SKIPPED    不适用
DISABLED   明确关闭
```

### 3.4 任务状态机（tasks/）

```text
AUTHORIZED → ACTIVE → (COMPLETED | FAILED | BLOCKED)
任务完成 = 验收全部 PASS + 证据归档 + 提交产生
任务失败 = 任一验收项 FAIL/ERROR → 收敛 Agent 分类根因 → 生成修复任务
```

## 四、角色边界

| 活动 | 规划 | 实现 | 审计 | 收敛 |
|------|:----:|:----:|:----:|:----:|
| 读基线 / 拆能力 | ✅ | | | |
| 生成任务包 | ✅ | | | |
| 写实现代码 | | ✅ | | |
| 写对应测试 | | ✅ | | |
| 批准变更 | | ❌ | | |
| 独立重放验收 | | | ✅ | |
| 检查提交边界 | | | ✅ | |
| 检查证据真实性 | | | ✅ | |
| 根因分类 | | | 报告 | ✅ |
| 生成修复任务 | | | | ✅ |
| 更新项目状态 | | | | ✅ |
