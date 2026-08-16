# TASK — API-ACCEPTANCE-CONTAINER-REBUILD — 容器镜像重建与发布验收（Owner 收口）

STATUS          = IN_PROGRESS（2026-08-16 更新：runtime-v1 栈镜像已构建并运行，cloud-api 容器行为级验证 PASS；剩余 keri/projection 健康 + contract diff 归档）
BASE_COMMIT     = ca46be65 及之后（验收 HEAD 含 F-001..F-048 全部修复）
GENERATED       = 2026-08-16
MAX_REMEDIATION = 2

## 状态链（正式治理口径，禁止混级）

```text
SOURCE FIX                        = PASS          （F-001..F-048，独立审计 881/881）
LINUX TARGET BUILD                = PASS          （CGO_ENABLED=0 GOOS=linux go build，exit 0）
CONTAINER BUILDER STAGE           = PASS          （docker build builder 阶段编译修复源码成功）
CONTAINER RUNTIME IMAGE BUILD     = PASS          （runtime-v1 栈构建 aegisdrive-cloud-api-go:v1-501fde37，提交 501fde37 含全部修复；容器 .Image=6fac238e.. 与镜像 ID 一致）
DEPLOYMENT IMAGE ACCEPTANCE       = IN_PROGRESS   （cloud-api 容器行为验证 PASS：F-001/010/011/015/004；剩余 keri/projection 健康 + contract diff + 证据归档）
PRODUCTION RELEASE READINESS      = NOT YET ACCEPTED
```

> 2026-08-16 更新：最终镜像**已构建并真实运行**（runtime-v1 栈，v1-501fde37），且运行容器行为级验证 F-001/010/011/015/004 全部 PASS；镜像身份校验（容器 .Image == 镜像 ID）通过。剩余事项见下方清单。
> 禁止：为让本机 PASS 修改 Dockerfile、移除 apk add、换临时基础镜像、伪造镜像验证。
> 禁止：因 builder PASS 而把 DEPLOYMENT IMAGE ACCEPTANCE 写作 PASS。

## 已验证事实（2026-08-16，离线环境）

1. Linux 交叉编译（Dockerfile 同款参数）cmd/cloud-api + cmd/migrate：exit 0
2. docker build（--network=host + 主机代理）：
   - builder 阶段（golang:1.24-alpine，go mod download + go build 修复代码）：PASS
   - runtime 阶段（alpine:3.21 RUN apk add ca-certificates tzdata curl sed）：BLOCKED（apk exit 4，软件源不可达）
3. 本机不存在 cloud-api/workers/ingress 应用镜像（验收为原生构建运行）——无旧镜像需比对

## 联网构建机验收闭环（全部完成后本任务方可 CLOSED）

### 1. SOURCE COMMIT
确认镜像构建使用的源码 HEAD 包含 `e32fddcb` 及其后的 rebuild-task 提交（`git rev-parse HEAD`；构建上下文来自该 checkout）。

### 2. IMAGE BUILD（全部 exit 0）
```bash
docker build --build-context packages=packages -f apps/cloud-api-go/Dockerfile -t aegisdrive/cloud-api:api-accept-v1-<date> apps/cloud-api-go
# 同法重建 workers / ingress（apps/cloud-workers-go/Dockerfile、apps/vehicle-ingress-go/Dockerfile）
```

### 3. IMAGE ID / DIGEST（防"tag 存在但部署旧镜像"）
```bash
docker image inspect aegisdrive/cloud-api:api-accept-v1-<date> --format '{{.Id}} {{json .RepoDigests}}'
```
记录最终 image ID 与 repo digest。

### 4. RUNTIME BOOT（真实启动，不接受只 build 不 run）
```bash
docker compose -f infra/docker/docker-compose.qbft-final.yml up -d --build
# 或对单个镜像 docker run（挂接验收 DB/依赖）
```

### 5. /health
HTTP 状态 200 且响应结构与验收实例一致（chain/database/storage 组件状态如实）。

### 6. API CONTRACT（运行中镜像的契约 diff）
由运行中的新镜像获取/生成 contract，与 `docs/api-contract/API_CONTRACT_SNAPSHOT_V1.json` 严格 diff。
**运行期必须包含修复语义**：logout 后 token 401、DISABLED 登录 403、OTA revoke→CANCELLED 等抽样验证 ≥3 项。

### 7. NEGATIVE CHECK（确认不是旧容器/旧 tag/旧 binary）
```bash
docker inspect <container> --format '{{.Image}}'
```
运行容器的 `.Image` 必须等于第 3 步刚构建的 image ID；同时确认 `docker ps` 中无旧容器名残留。

### 8. FINAL EVIDENCE（2026-08-16 已部分完成）

已核验（记录于 2026-08-16）：
- 镜像 = aegisdrive-cloud-api-go:v1-501fde37（sha256:6fac238edf737194f0f810eca12513a30871574a755ecd818870ea947ff6f92e），构建提交 501fde37 含全部 F-001..F-048（git 祖先链 10/10）
- 运行容器 aegisdrive-v1-cloud-api .Image = 6fac238e.. == 镜像 ID（无旧容器/旧 tag）
- 容器行为级：F-001 create user 200 / F-010 logout→401 / F-011 DISABLED→403 / F-015 campaign DRAFT / F-004 revoke DRAFT→409（原 500）全部 PASS；/health healthy

剩余待办：
- aegisdrive-v1-keri-verifier（unhealthy）、aegisdrive-v1-projection-worker（Exited 1）——栈内组件健康
- 运行中容器契约 vs API_CONTRACT_SNAPSHOT_V1.json 的正式 diff + 证据归档
- workers / ingress / console-web 容器运行核验（同镜像构建源）

build log / image metadata / container metadata / health response / contract diff / 运行期抽样语义结果，
归档到 `evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/`（或发布记录），并更新本任务为 CLOSED。

## 完成标准与关闭条件

- [ ] 第 1..8 步证据齐全且 PASS
- [ ] DEPLOYMENT IMAGE ACCEPTANCE = PASS（镜像 ID 校验 + 真实运行 + /health + contract diff + 语义抽样）
- [ ] PRODUCTION RELEASE READINESS 更新为 ACCEPTED（由发布方确认）

## 保守措辞（正式记录用）

> 当前已知唯一阻塞点为 runtime stage 无法访问 Alpine package repository；恢复联网后仍须完成最终镜像构建及运行期验收，方可关闭任务。联网恢复不自动等于 PASS——以第 1..8 步证据为准。


### NEGATIVE CHECK（旧实例/旧标签排查，2026-08-16）— 详见 final/DOCKER_INSTANCE_INVENTORY.md

- FIXED 入口：127.0.0.1:8100 容器（行为验证 PASS）、console-web→内部 cloud-api-v1、IPv6:8100 原生验收实例
- OLD 残留（已暴露）：端口 8000 旧原生实例（P4 worktree，pid 2404）；:latest 旧标签（已本地重打标为 FIXED 镜像 6fac238e）；旧容器 aegisdrive-cloud-api / cloud-api-rm2a-*（Exited，重启即旧代码）；:rm2-08h* / cloud-api-07d:rm2 旧标签
- UNKNOWN：cloud-api-kb10（%TEMP%，pid 34044，未在常规端口监听）
- 发布动作：停止 pid 2404；compose 以 AEGIS_IMAGE_TAG=v1-501fde37 启动（默认 v1-dev 本地不存在）；清理旧标签/旧容器；确认 kb10 用途

## 边界

- 不修改生产代码与 Dockerfile（保持生产构建路径）
- 不绕过 apk / 不换临时基础镜像 / 不伪造镜像验证
- 本任务只解决"修复进镜像 + 镜像可运行 + 契约一致"，不做功能扩展
