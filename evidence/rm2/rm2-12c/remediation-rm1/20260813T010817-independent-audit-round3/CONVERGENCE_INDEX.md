# 收敛侧索引 — RM2-12C RM1-R3 TRUE INDEPENDENT FINAL AUDIT (Round-3) evidence

**来源**：仓库外 auditor 输出目录
`C:\Users\29170\Desktop\AegisDrive-RM2-12C-RM1-R2-INDEPENDENT-AUDIT-EVIDENCE\20260813T003901\`
**复制时间**：2026-08-13T01:08（本地）
**复制方式**：逐文件原样复制，复制后逐文件 SHA-256 比对 diff-count=0（见下方）。

---

## 1. 本目录内容（10 个 auditor 原始文件，未改写）

| 文件 | 内容 |
|------|------|
| 00-entry-gate.txt | 入口门禁：worktree/HEAD=dc47ef1/porcelain=0/环境版本 |
| 01-commit-chain.txt | 提交链单父线性核验 |
| 02-production-code-diff.txt | `git diff --name-only dc47ef1 ca2cf17` 全量输出（仅 evidence 路径） |
| 03-manifest-recompute.txt | RM1-R3 canonical manifest 重算（Git blob 字节域）15/15 MATCH；OLD manifest MISMATCH 取证 |
| 04-db-replay-verify.txt | 真实 MySQL DB 重放取证（2 行、64-hex、UPLOADED、batching-eligible=2） |
| 05-build-vet.txt | workers/api build+vet exit 0 |
| 06-integration.txt | 隔离→全包 166/0→再隔离 顺序独立 |
| 07-e2e-matrix.txt | 九项 e2e 矩阵全部精确匹配 |
| 08-old-manifest-worktree-rule.txt | 旧 manifest 在不同字节规则下的复现取证 |
| FINAL_AUDIT_REPORT.md | Round-3 审计报告（FINAL VERDICT = PASS） |

## 2. 收敛侧来源说明（auditor 原始文件之外唯一新增）

- 上述 10 个文件由 **TRUE INDEPENDENT READ-ONLY AUDITOR**（外部独立执行链，
  全新会话，未参与 RM1/RM1-R2/RM1-R3 任何编写）在 2026-08-13T00:39 生成，
  输出到仓库外部目录（审计期间审计 worktree `git status --porcelain` 保持为空）。
- 复制校验：复制后对每个文件执行 SHA-256，与源目录逐一比对，**diff-count=0**，
  即本目录内容与 auditor 原始输出逐字节一致。
- 本索引文件（CONVERGENCE_INDEX.md）是收敛侧为正式归档增加的说明，**不是
  auditor 输出的一部分**，不改变任何 auditor 文件内容。
- Round-2 FAIL、旧 manifest MISMATCH、RM1-R3 修复、Round-3 PASS 的完整
  可追溯链见 `evidence/rm2/rm2-12c/remediation-rm1/` 下各目录与 ERRATUM.md。

## 3. 冻结记录（ACCEPTED CANONICAL FREEZE）

```text
CODE CANDIDATE          = dc47ef1
RM1-R3 EVIDENCE HEAD    = ca2cf17
ROUND-3 AUDIT           = PASS
ACCEPTED CANONICAL HEAD = 2881e9a7a4f1616d41a92ccf715a98749dfdfb36
```

（ACCEPTED CANONICAL HEAD = 2881e9a，即 Round-3 audit evidence commit
 84af1b7 之后、12C 卡 ACCEPTED governance commit 2881e9a 的 HEAD。
 链：dc47ef1 → 4b77bb1 → ca2cf17 → 84af1b7 → 2881e9a，全部单父线性，
 dc47ef1..HEAD 生产代码 diff = 0，worktree clean。）
