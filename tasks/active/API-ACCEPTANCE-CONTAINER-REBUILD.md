# TASK — API-ACCEPTANCE-CONTAINER-REBUILD — 容器镜像重建（发布就绪）

STATUS          = AUTHORIZED_BY_ACCEPTANCE（AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 发布同步）
BASE_COMMIT     = ca46be65（验收 HEAD，含 F-001..F-048 全部修复）
GENERATED       = 2026-08-16

## 为什么需要

验收修复（16 个提交）已合入源码，但应用容器镜像未构建/发布（验收为原生构建运行）。
发布流程必须以 HEAD 源码重建镜像，否则上线的是不含修复的旧代码。

## 已验证的事实（2026-08-16，离线环境）

- Linux 交叉编译（CGO_ENABLED=0 GOOS=linux go build cmd/cloud-api + cmd/migrate）：PASS（exit 0）
- docker build（--network=host + 主机代理 7890）：
  - builder 阶段（golang:1.24-alpine，go mod download + go build 修复代码）：**PASS**
  - runtime 阶段（alpine:3.21 RUN apk add ca-certificates tzdata curl sed）：**BLOCKED** —
    dl-cdn.alpinelinux.org 不可达（离线环境，apk 无法选择软件包，exit 4）

## 需要在联网环境完成的步骤

```bash
cd <repo>
# 基础镜像已确认本地存在 golang:1.24-alpine
docker build \
  --build-context packages=packages \
  -f apps/cloud-api-go/Dockerfile \
  -t aegisdrive/cloud-api:api-accept-v1-20260816 \
  apps/cloud-api-go
# 同法重建 workers / ingress / keri-verifier 镜像
docker compose -f infra/docker/docker-compose.qbft-final.yml up -d --build
# 运行期契约校验：/health 200 + docs/api-contract/API_CONTRACT_SNAPSHOT_V1.json diff
```

## 完成标准

1. cloud-api / workers / ingress 镜像构建成功（含 F-001..F-048）
2. 运行期 /health 与快照契约一致（无 drift）
3. 部署记录：镜像 tag + digest + 构建提交写入 evidence/current/…/final/（或发布记录）

## 边界

- 不修改 Dockerfile（保持生产构建路径）
- 不绕过 apk（离线 BLOCKED 是环境事实，不是代码问题；联网环境应直接成功）
