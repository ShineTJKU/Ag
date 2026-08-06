# TASK: <TASK-ID> <标题>

## 状态（五维分离，语义见 operating-policies.md）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED / IN_PROGRESS / COMPLETED |
| validation_status | UNTESTED / VALIDATED / REJECTED |
| integration_status | NOT_COMMITTED / PENDING_COMMIT / COMMITTED / APPLIED |
| acceptance_status | NOT_REVIEWED / AUDIT_FAILED / AUDIT_PASSED / ACCEPTED |
| final_status | READY_FOR_COMMIT / ACCEPTED |
| commit | <提交哈希，集成后填写> |
| cr | CR-XXX（无则 NONE） |
| 能力切片 | capabilities.yaml 中的 ID |
| base_commit | <完整 sha> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <sha>

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标

（可验收的客观目标。禁止模糊表述，例如禁止"把功能做好"。）

## 允许修改

```text
（精确到文件或目录，示例）
- hosts/xxx/src/xxx.cpp
- tests/xxx/xxx_test.cpp
```

## 禁止修改

```text
- docs/baseline/**
- 公共接口 / ABI
- Provider Contract
- evidence 历史目录
- 依赖关系 / 构建配置
- 其他测试的超时与参数
```

## 验收命令

（可复现原文，含退出码判定条件）

## 必须产生的证据

- 测试输出（含退出码）
- 重复运行统计（如适用）
- 残留检查（进程/端口/临时文件）
- changed-paths 清单
- git diff / commit metadata

## 提交条件

- 全部验收 PASS → 允许提交，validation_status = VALIDATED，
  integration_status = COMMITTED，candidate_commit = <sha>
- 任一验收失败 → validation_status = REJECTED，COMMIT = NONE，
  保留工作区供审计；进入修复轮次（max_remediation_rounds = 2）
- 超过修复轮次上限 → 暂停任务，输出根因报告，必要时新建 CR/ADR

## 审计要求

由审计 Agent 独立重放全部验收命令，核对：
1. 变更路径全部在允许范围内
2. 测试结果与存档一致
3. 无 mock/fallback 掩盖
4. manifest.sha256 完整

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 →
需求/设计/测试/工具判定 → 新 CR/ADR（如需要）。
