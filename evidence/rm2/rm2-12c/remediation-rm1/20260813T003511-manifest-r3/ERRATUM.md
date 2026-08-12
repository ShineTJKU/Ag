# ERRATUM — RM1-R2 evidence manifest 跨 checkout 不可复现（RM1-R3 追加修正）

**RM1-R3 类型**：evidence-only remediation
**日期**：2026-08-13（本地）
**AUDIT CODE CANDIDATE**：`dc47ef1586f8854e3717a522f8c50deb3c88bbbe`（不变）
**被修正对象**：`evidence/rm2/rm2-12c/remediation-rm1/20260812-200101/manifest.sha256`（**不修改**，保持历史原样）
**本 erratum 位置**：`evidence/rm2/rm2-12c/remediation-rm1/<ts>-manifest-r3/`

---

## 1. 承认的缺陷（不覆盖历史）

RM1-R2 manifest（20260812-200101/manifest.sha256）**对跨 checkout 字节复现无效**。

```text
RM1-R2 manifest at 20260812-200101 is INVALID FOR
CROSS-CHECKOUT BYTE-REPRODUCIBILITY.
```

### Cause（根因）

manifest 条目由**混合的工作树 LF/CRLF 字节表示**生成：

- 13 个文件（`HEAD.txt`、`git-status.txt`、`build-workers.txt`、`integration.txt`、
  `production-e2e.txt`、`regression-*.txt`、`timestamp.txt`、`vet-workers.txt`）由
  PowerShell `Out-File`/`Set-Content` 写入 → 工作树字节为 CRLF → manifest 记录 CRLF 哈希。
- 2 个文件（`FIX_REPORT.md`、`anchor-eligibility.txt`）由 `write_file` 写入 → 工作树
  字节为 LF → manifest 记录 LF 哈希。

仓库 `core.autocrlf=true`：Git blob 统一存 LF，checkout 到工作树统一为 CRLF。
因此：

- 原 canonical worktree 中这两个文件仍保持 LF 字节（Git 归一化比较显示"干净"），
  按工作树字节重算恰好 15/15 匹配——但这只在**该特定工作树字节状态**下成立。
- 全新 detached checkout（独立审计 worktree）在 `core.autocrlf=true` 下将全部文件
  展开为 CRLF → 13 个匹配、2 个不匹配（FIX_REPORT.md、anchor-eligibility.txt）。
- 若在 Linux / `core.autocrlf=false` / 不同 Git 配置下 checkout，还会得到第三组字节。

任何单一规则（全 LF 或全 CRLF）都无法逐条复现旧 manifest → 防篡改校验可复现性失效。

### Affected payload contents

```text
NONE
```
两个"不匹配"文件的文本内容经逐字核对与修复事实一致（FIX_REPORT.md 记录
root_governance.go canonical-schema 修复；anchor-eligibility.txt 记录 DB 级
64-hex + UPLOADED 取证）。内容未被篡改。

### Affected production code

```text
NONE
```
RM1-R3 不触碰任何 `apps/`、`packages/`、`tools/`、`migrations/` 代码。

### Affected functional/security verification

```text
NONE
```
独立终审（20260812T234840）确认：HG-RG-1..7 全 PASS、Q19=YES、Q20=YES、
build/vet PASS、integration 166/0、九项 e2e 矩阵精确匹配。FAIL 唯一根因是
manifest 字节可复现性，与功能/安全验证无关。

### Original independent audit verdict

```text
FAIL — retained and not rewritten.
```
TRUE INDEPENDENT FINAL AUDIT（外部独立执行链，20260812T234840）给出
`FINAL VERDICT = FAIL`，原因 `RM1_R2_MANIFEST = MISMATCH`。此结论**保留**，
不因"只是换行符"而降级或改写。

---

## 2. Remediation（RM1-R3 引入显式规范字节域）

```text
RM1-R3 introduces an explicit Git-blob canonical hash domain.
```

- 新 manifest 的哈希域 = `dc47ef1` 提交中对应 evidence 文件的 **Git 对象库 blob 原始字节**
  （`git cat-file blob dc47ef1:<path>` 输出），而非平台相关的工作树 checkout 字节。
- 新 manifest 文件本身**排除自哈希**（MANIFEST_SELF_HASH = EXCLUDED）。
- 新 manifest 与重算明细位于本目录（manifest.sha256 / manifest-recompute.txt）。
- 新 manifest 使用 LF 行末书写（跨平台确定，且自身不参与哈希）。

由此，Linux / Windows / CRLF / LF / core.autocrlf 任意配置下，auditor 对同一
`dc47ef1` 重算得到**同一结果**。

---

## 3. 审计状态衔接

```text
RM1-R2
  ↓
功能修复正确
  ↓
独立审计发现 evidence manifest 不可复现
  ↓
FINAL VERDICT = FAIL
  ↓
不修改历史 evidence（20260812-200101 不可变）
  ↓
RM1-R3 evidence-only erratum
  ↓
显式定义 canonical byte domain（Git blob）
  ↓
重新独立终审（必须重新完整跑，不允许"只是 evidence 快速通过"）
```

---

## 4. 文件清单（本 erratum 目录）

```text
ERRATUM.md                 — 本文（承认缺陷、不覆盖历史）
MANIFEST_POLICY.md         — 规范字节域冻结规则（MANIFEST VERSION=RM1-R3-CANONICAL-BLOB-v1）
SOURCE_EVIDENCE.txt        — 旧 manifest 与 blob 基准哈希逐条对照（为什么 MISMATCH）
old-manifest-diagnosis.txt — 旧 manifest 生成方式诊断（LF/CRLF 混合根因）
manifest.sha256            — 新 canonical manifest（Git blob 字节基准，15 条目）
manifest-recompute.txt     — 独立重算明细（每个文件的 blob 字节数 + SHA-256）
```

---

## 5. 约束声明

- 旧 `evidence/rm2/rm2-12c/remediation-rm1/20260812-200101/**` = **IMMUTABLE**（未修改）。
- 本目录仅**新增**；不删除、不覆盖任何既有文件。
- 生产代码改动 = 0。
