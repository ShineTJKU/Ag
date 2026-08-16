# TASK — API-ACCEPTANCE-CONTAINER-REBUILD — 容器镜像重建与发布验收（Owner 收口）

STATUS          = ACTIVE（发布同步节点；Owner 2026-08-16 收口确认）
BASE_COMMIT     = ca46be65 及之后（验收 HEAD 含 F-001..F-048 全部修复）
GENERATED       = 2026-08-16
MAX_REMEDIATION = 2

## 状态链（正式治理口径，禁止混级）

```text
SOURCE FIX                        = PASS          （F-001..F-048，独立审计 881/881）
LINUX TARGET BUILD                = PASS          （CGO_ENABLED=0 GOOS=linux go build，exit 0）
CONTAINER BUILDER STAGE           = PASS          （docker build builder 阶段编译修复源码成功）
CONTAINER RUNTIME IMAGE BUILD     = BLOCKED       （reason = external package repository unreachable: dl-cdn.alpinelinux.org）
DEPLOYMENT IMAGE ACCEPTANCE       = BLOCKED       （dependency = 本任务）
PRODUCTION RELEASE READINESS      = NOT YET ACCEPTED
```

> 约束：当前能证明的是"修复代码具备进入镜像的能力"；**尚未证明**最终镜像已重建、真实启动并包含该修复。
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

### 8. FINAL EVIDENCE
build log / image metadata / container metadata / health response / contract diff / 运行期抽样语义结果，
归档到 `evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/`（或发布记录），并更新本任务为 CLOSED。

## 完成标准与关闭条件

- [ ] 第 1..8 步证据齐全且 PASS
- [ ] DEPLOYMENT IMAGE ACCEPTANCE = PASS（镜像 ID 校验 + 真实运行 + /health + contract diff + 语义抽样）
- [ ] PRODUCTION RELEASE READINESS 更新为 ACCEPTED（由发布方确认）

## 保守措辞（正式记录用）

> 当前已知唯一阻塞点为 runtime stage 无法访问 Alpine package repository；恢复联网后仍须完成最终镜像构建及运行期验收，方可关闭任务。联网恢复不自动等于 PASS——以第 1..8 步证据为准。

## 边界

- 不修改生产代码与 Dockerfile（保持生产构建路径）
- 不绕过 apk / 不换临时基础镜像 / 不伪造镜像验证
- 本任务只解决"修复进镜像 + 镜像可运行 + 契约一致"，不做功能扩展
