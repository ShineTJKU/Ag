# WP-CLEAN-01 僵尸代码清理（packages/identity）— Final Report

**任务 ID**: t_d61a6f34
**执行者**: backend-dev
**时间戳**: 2026-08-07 09:43:56Z
**分支/HEAD**: main @ 65b6bd2

## 1. 执行总结
删除僵尸 Python 包 packages/identity（aegisdrive_identity）。该包在全仓 0 业务引用，
概念位置已由 Go 实现 packages/identityfoundation 取代（V2.9.1 公共身份底座）。

## 2. 删除文件清单（6 个，git rm）
- packages/identity/README.md
- packages/identity/aegisdrive_identity/__init__.py
- packages/identity/aegisdrive_identity/entity_model.py
- packages/identity/aegisdrive_identity/entity_registry.py
- packages/identity/aegisdrive_identity/identity_cache.py
- packages/identity/aegisdrive_identity/identity_status.py

（完整清单见 changed-paths.txt，index 提交状态见 git_staged_changes.txt）

## 3. 复核命令输出
### 3.1 前置独立复核（删除前）
- git grep -l aegisdrive_identity（排除 evidence/docs/references）→ **0 引用**
- git grep -n "import aegisdrive_identity|from aegisdrive_identity" → **无任何 Python import**
- 唯一 packages/identity 子串命中 = packages/legitimacy/types.go:15/160 注释，
  实际写的是 packages/identityfoundation（子串误报，非真引用）

### 3.2 残留复核（删除后）—— residual_scan.txt
- git grep -n "aegisdrive_identity|packages/identity"（排除 evidence/docs/references）
  → 仅剩 2 处 identityfoundation 注释误报，**无真残留**
- 死符号 identity_cache/entity_registry 全仓源码 0 引用

### 3.3 编译验证（删除后）—— go_build_all_modules.txt
11 个 Go 模块全部 go build ./... exit=0：
canonical/contractmigration/digitalkey/identityfoundation/legitimacy/lifecycle/
otaupgrade/taplus/trust/v2xlight/workloadbinding —— **全部 PASS**

## 4. 保留边界说明（硬边界遵守）
- **保留 packages/workloadbinding**：§70 API mTLS 的 CURRENT 契约实现
  （mtls.go VerifyMTLSCertificate，WP7 接线）—— 未碰，index 中无其变更
- **保留所有迁移表**（workload_*/entity_reputation 由 up58 等管理）—— 未碰任何迁移文件
- **migrations.go 未修改**：删除后无悬空注释，无需最小修正
- **未创建 hermes-verify-\* 临时脚本**
- **未删除 packages/identityfoundation**（V2.9.1 取代方，保留）

## 5. 提交范围纪律
- index 仅含 packages/identity 6 个删除文件；工作树其余 9k+ 变更（并行 WP3/4/5 环）未被卷入
  （git diff --cached 确认，见 git_staged_changes.txt）

## 6. 完成标准对照
- evidence/v29/wp-clean-01/<ts>/ 七件套齐全：✓
  changed-paths / environment / go_build_all_modules / residual_scan /
  preverify_python_imports / verification_summary / manifest.sha256 + git_* 辅助
- final-report.md ✓
- 提交：见 git log（本报告上一提交修复）。

## 7. 结论
**PASS** —— 删除范围精确、边界遵守、全部验收命令 exit=0、证据完整。
