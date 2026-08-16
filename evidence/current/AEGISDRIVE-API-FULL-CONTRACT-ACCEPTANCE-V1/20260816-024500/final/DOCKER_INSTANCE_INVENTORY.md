# Docker 运行实例/镜像标签清单 — 代码版本分类（NEGATIVE CHECK，2026-08-16）

目的：排除"验证跑通但部署/访问的仍是旧代码"（历史教训）。对每一个 cloud-api 形态实例与镜像标签判定 FIXED / OLD / UNKNOWN。

## 1. 存活实例

| 实例 | 端口 | 代码状态 | 判定依据 |
|---|---|---|---|
| 容器 aegisdrive-v1-cloud-api（aegisdrive-cloud-api-go:v1-501fde37） | 127.0.0.1:8100→8000 | **FIXED** | 镜像提交 501fde37 含全部 F-001..F-048（git 祖先链 10/10）；运行行为验证 F-001/010/011/015/004 PASS；.Image==镜像 ID |
| 原生 cloud-api-accept（apps/cloud-api-go/cloud-api-accept.exe） | [::]:8100 | **FIXED** | 验收期多次重建，含全部修复 |
| 容器 aegisdrive-v1-console-web（v1-501fde37） | 127.0.0.1:8080→80 | **FIXED** | VITE_API_BASE_URL=/api/v1 同源，nginx 代理到内部 cloud-api-v1（FIXED 容器） |
| 原生 cloud-api（AegisDrive-CLOUD-CHAIN-RUNTIME-V1-WT/cloud-api.exe, pid 2404） | [::]:8000 | **OLD** | P4-era 旧 worktree 构建，**不含** F-001..F-048 |
| 原生 cloud-api-kb10（%TEMP%/cloud-api-kb10.exe, pid 34044） | 未暴露在 8000-8100 常规端口 | **UNKNOWN** | 来源不明（KB-10 相关），未在常规端口监听 |

## 2. 镜像标签

| 标签 | ID | 构建时间 | 代码状态 |
|---|---|---|---|
| aegisdrive-cloud-api-go:v1-501fde37 | 6fac238e | 5h | **FIXED** |
| aegisdrive-cloud-api-go:latest | 927a8157（重打标前）| 4d | **OLD（已本地重打标为 6fac238e，见下）** |
| aegisdrive-cloud-api-go:rm2-08h / rm2-08h-fix | 09e9a775 / 2db2af44 | 5d | OLD |
| aegisdrive-cloud-api-07d:rm2 | 2488c914 | 6d | OLD |
| aegisdrive-cloud-workers:v1-501fde37 | b6e54a25 | 5h | FIXED（与 cloud-api 同源构建；workers 无验收代码修复） |
| aegisdrive-cloud-workers:rm2-08h-fix | a744e12d | 5d | OLD |

## 3. 已停止的旧容器（重启即旧代码）

aegisdrive-cloud-api（:latest 旧标签，0.0.0.0:8000）、cloud-api-rm2a-08h-final（8002）、cloud-api-rm2a-local（8001）、aegisdrive-cloud-*-worker（rm2-08h-fix）——全部 Exited；任何旧脚本 docker start / docker compose 若引用旧标签都会得到旧代码。

## 4. 处置

- [x] 本地重打标：aegisdrive-cloud-api-go:latest → 6fac238e（FIXED）。本地防护，防止 docker run :latest 拉到旧代码；可逆。
- [ ] 发布时：停止旧原生实例 pid 2404（端口 8000，旧代码）；确认 compose 以 AEGIS_IMAGE_TAG=v1-501fde37 启动（默认 v1-dev 标签本地不存在）；清理旧标签/旧容器。
- [ ] cloud-api-kb10（pid 34044）来源不明，发布前确认其用途或停止。

## 5. 结论

**验证通过/正常访问的入口全部为 FIXED 代码**（127.0.0.1:8100 容器、console-web→内部 cloud-api-v1、IPv6:8100 原生验收实例）。
**旧代码残留确实存在**：端口 8000 旧原生实例、:latest 旧标签（已本地重打标）、旧容器/旧标签。这正是"验证跑通但打开还是旧的"的典型温床——已在本清单中暴露并处置/标注。
