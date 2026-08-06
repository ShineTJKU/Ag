# Evidence 层（证据目录）

Last updated: 2026-08-06

本目录存放验收运行的机器可读证据。规范见
`docs/governance/policies/acceptance-evidence.md`。

## 目录

| 路径 | 用途 |
|------|------|
| `evidence/current/<TASK-ID>/<时间戳>/` | 未归档的当前验收运行 |
| `evidence/archive/<CR-ID>/<时间戳>/` | 已接受/已归档运行（不可改写） |
| `evidence/templates/evidence-manifest.json` | manifest 模板 |

## 规则速记

1. result 只能是 PASS/FAIL/ERROR/BLOCKED/SKIPPED/DISABLED
2. 失败运行与成功运行同等归档
3. 每个证据目录必须有 manifest.sha256
4. 归档后不可改写
5. 人读索引在 `docs/project-management/EVIDENCE_INDEX.md`
