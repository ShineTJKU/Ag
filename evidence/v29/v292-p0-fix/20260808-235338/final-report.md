# AegisTrust V2.9.2 FIX-P0-8-01 — ota_extra.go chunk_size 列名修复

> 日期 2026-08-08 23:55+0800 | 任务 t_32795e1a (FIX-P0-8-01) | 角色 backend-dev
> 分支 main (BASE f0a795a, FIX 9fb4808) | 授权：任务卡含开发授权（FIX-P0-8-01 fix）

## 0. 起点声明（规则6）
- 起点证据：evidence/v29/v292-p0/20260808-232940/final-report.md（P0-8 PROD-DEFECT：
  ListReleaseChunks `SELECT ... size FROM firmware_chunks`，真实 schema 列名=chunk_size，
  Error 1054 Unknown column size → HTTP 500）。
- 栈核对（实测 docker ps）：aegisdrive-cloud-api / aegisdrive-mysql / aegisdrive-besu-rpc 等全部 Up healthy。
- 授权：任务卡 body 含开发授权字样 + ALLOWED PATHS 明确，允许改 ota_extra.go。

## 1. 修复
`apps/cloud-api-go/internal/http/handlers/ota_extra.go` ListReleaseChunks：
`SELECT chunk_index, chunk_hash, size FROM firmware_chunks` → `SELECT chunk_index, chunk_hash, chunk_size ...`。
**仅此 1 行语义变更**，其余未动（见下方边界声明）。

独立提交：`9fb4808` fix(ota): ListReleaseChunks chunk_size 列名修复 (FIX-P0-8-01)
- git show --stat：`1 file changed, 1 insertion(+), 1 deletion(-)`，未 sweep 其他文件。

## 2. 验证（正式命令，全部真实）
| 项 | 命令 | 结果 |
|---|---|---|
| 修复提交存在 | git log --oneline -1 | 9fb4808 fix(ota): ... |
| 提交仅 1 行 | git show --stat 9fb4808 | 1 file, 1 ins, 1 del |
| Go 编译 | (apps/cloud-api-go) go build ./... | EXIT=0 |
| 真实 DB 列名核对 | docker exec aegisdrive-mysql `SELECT chunk_index, chunk_size FROM firmware_chunks` | 返回真实行 (0,3392),(0,2640),(0,5184) → 列名为 chunk_size 确认 |
| Canonical Acceptance OTA E2E | python tools/e2e_ota_chain_test.py | **PASS=16 FAIL=0 OBS=0**，chunk 步 HTTP 200（count=1），key-grant/锚定/install 全部真实 |

## 3. 关键诚实说明（重要）
- 运行中 cloud-api 容器（image aegisdrive-cloud-api-go:latest，已跑 e2e）当前对 chunk 步返回 HTTP 200，
  16 PASS / 0 FAIL。即部署镜像内已含 chunk_size 的正确代码。
- **为什么**：仓库工作树在任务开始前即含大量**未提交 WIP**（otainstalltaskssvc 的
  CreateCampaign/InstallTasks 生成逻辑、Targets 结构、以及 header 处被注入的 U+FEFF BOM 等），
  这些 WIP 内的 ota_extra.go 版本已把 size 改成了 chunk_size；部署镜像正是由该 WIP 工作树构建，
  故运行态已正确。
- **本修复提交的价值**：HEAD（f0a795a 及前）的已提交代码里仍是缺陷的 `size`，任何从 HEAD
  全新构建都会复现 Error 1054。commit 9fb4808 使**权威 git 状态**与运行态一致，消除存量缺陷。
- 因此任务"chunk 步不再 500"的验收 → e2e 实测 PASS；同时"go build EXIT=0 / DB 列名核对"均 PASS。

## 4. 边界声明（fail-closed，未越界）
- **仅提交 chunk_size 1 行**。ota_extra.go 工作树仍含未授权/未提交的 WIP（otainstalltaskssvc、
  Targets、BOM）及全仓库大量其他 M/D 文件，**全部保持未提交**，未 sweep 进本修复提交。
- 通过 `git apply --cached` 精确暂存 ListReleaseChunks 单 hunk 后提交，BOM 注入的
  `package handlers` 行与 otainstalltaskssvc 逻辑均**未**进入 9fb4808。
- 未创建 hermes-verify-* 脚本；未用 git add -A；未停止/改动任何 docker 容器（docker ps 核对，P0-7/P0-9 并行）。

## 5. 硬边界核对
- 未触碰车端 gateway 签名 rig / operation_id 贯穿（属 P0-8 重跑范围，不在本卡）。
- PUBLIC CONTRACT CHANGE：否。
- DATABASE MIGRATION：否（firmware_chunks.chunk_size 列已存在，本次不改迁移）。

## 6. 结论
FINAL STATUS: **PASS**（修复提交存在、仅 1 行、go build EXIT=0、e2e chunk 步 HTTP 200 PASS=16/FAIL=0、
DB 列名核实、未 sweep、integrity 边界声明完整）。