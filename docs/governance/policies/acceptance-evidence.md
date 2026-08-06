# AegisDrive 验收与证据规范

Last updated: 2026-08-06
权威规则文件。定义验收包结构、证据存放与真实性要求。

## 一、验收包结构

一次验收运行产生一个证据目录：

```text
evidence/current/<CR-OR-TASK-ID>/<YYYYMMDDTHHMMSSZ>/
├── metadata.json        # 机器可读验收结果
├── git-status.txt       # 验收时工作树状态
├── commit-range.txt     # base_commit → candidate_commit
├── changed-paths.txt    # 实际变更路径清单
├── build-command.txt    # 复现命令原文
├── build-output.txt     # 构建输出
├── test-command.txt     # 测试命令原文
├── test-output.txt      # 测试输出
├── stress-results.json  # 压力/重复运行统计（如适用）
├── residue-check.txt    # 残留进程/产物检查
├── manifest.sha256      # 全部文件的哈希清单
└── final-report.md      # 人类可读总结
```

## 二、metadata.json 模板

```json
{
  "task": "TASK-XXX",
  "cr": "CR-XXX",
  "base_commit": "<sha>",
  "candidate_commit": "<sha|null>",
  "result": "PASS|FAIL|ERROR|BLOCKED|SKIPPED|DISABLED",
  "started_at": "2026-08-06T20:00:00+08:00",
  "completed_at": "2026-08-06T20:42:00+08:00",
  "changed_paths": [],
  "failed_checks": [],
  "environment": {
    "os": "",
    "toolchain": "",
    "python": "",
    "node": "",
    "go": ""
  }
}
```

## 三、证据存放规则

| 内容 | 位置 |
|------|------|
| 当前验收运行（未归档） | `evidence/current/<TASK-ID>/<时间戳>/` |
| 已接受/已归档验收运行 | `evidence/archive/<CR-ID>/<时间戳>/` |
| 构建产物 / 运行时状态 / 截图 | `artifacts/`（按现有规则） |
| 日志 | `artifacts/logs/` |
| 测试运行报告 | `artifacts/reports/test-runs/` |
| release 快照 | `archive/release-snapshots/` |
| 证据索引（人读） | `docs/project-management/EVIDENCE_INDEX.md` |

规则：

- 证据目录一旦归档不可改写（内容哈希固定，追加新版本而非修改）。
- 每个证据目录必须有 `manifest.sha256`。
- `result` 只有六种取值，禁止自由文本。
- 失败运行与成功运行同样归档，`failed_checks` 必须非空并描述现象。
- 归档前审计 Agent 必须核对：命令可复现、退出码一致、路径清单与任务包一致。

## 四、证据真实性检查清单（审计 Agent 使用）

1. metadata.json 的 base_commit 与任务包一致？
2. changed-paths 全部在任务包允许范围内？
3. 测试命令可在当前环境重放？重放结果与存档一致？
4. test-output 与 exit code 是否自洽（不允许"失败却写 PASS"）？
5. manifest.sha256 覆盖目录内全部文件？
6. 是否存在 mock/fallback 掩盖未实现能力？
7. 残留检查是否执行（进程、临时文件、端口）？

## 五、状态驱动规则

- `capabilities.yaml` 中任何 `ACCEPTED` 必须能通过 EVIDENCE_INDEX 或
  evidence 目录追溯到 dated 验收记录。
- 证据缺失时状态只能为 `IMPLEMENTED_VERIFIED` 或更低，禁止写 ACCEPTED。
- 状态更新（chore 提交）必须在证据归档之后。
- 能力状态升级路径：`DISCOVERED → CLAIMED_IMPLEMENTED →
  IMPLEMENTED_VERIFIED → VALIDATED → ACCEPTED`，跳级必须有注明理由的
  审计记录。

## 六、能力验收八问（每个能力进入 VALIDATED 前必须回答）

1. 入口在哪里（CLI / API / worker / 合约函数）？
2. 真实执行路径是什么（从入口到副作用的关键代码路径）？
3. 使用什么数据库、链、缓存和密钥材料？
4. 失败时是否 fail-closed（默认拒绝而非默认放行）？
5. 是否存在 mock、默认放行或伪造成功路径？
6. 测试如何触发成功路径与失败路径？
7. 证据如何证明真实成功（非模拟）？
8. 是否可由另一个 Agent 独立重放？

## 七、链上能力验收最低要求（示例：链上锚定）

仅存在 `tx_hash` 不构成验收。至少确认：

```text
receipt.status == success
block_number > 0
transaction_hash 与本地记录匹配
chain_id 匹配
contract_address 匹配
event/log 或链上状态可查询
本地记录摘要与链上记录摘要一致
```

## 八、验证器 fail-closed 语义

自动门禁（tools/governance/）结果判定：

```text
validator crash    → ERROR（退出码 2，不得视为通过）
missing dependency → BLOCKED（退出码 3）
missing evidence   → FAIL（退出码 1）
全部通过           → PASS（退出码 0）
```

工具异常永远不能当成通过。
