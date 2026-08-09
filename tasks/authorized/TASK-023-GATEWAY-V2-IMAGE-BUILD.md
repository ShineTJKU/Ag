# TASK: TASK-023 Gateway V2 镜像构建完整性补强

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 2732a43 |
| cr | CR-004 |
| 能力切片 | gateway-runtime / build-integrity |
| base_commit | 17ee8c9 |
| max_remediation_rounds | 2 |

## 授权来源

CR-004 已批准 Gateway V2 的独立镜像构建与系统验收边界。TASK-020 的构建重放
发现 `modernc.org/memory v1.11.0/go.mod` 校验值与 Go checksum 数据库不一致，
并确认原 Dockerfile 发送整个仓库上下文导致超时。依据用户“继续做到交付”指令，
规划/收敛 Agent 自主释放本补充任务；不关闭 Go 校验、不修改依赖版本、不触碰旧 Gateway。

## 任务目标

在不降低供应链校验的前提下，使 Gateway V2 镜像可独立、可重放地构建，并保留
`authorityprotocol`/`canonical` 本地 replace 模块的明确上下文边界。

## 允许修改

```text
apps/aegistrust-gateway-go/go.sum（仅修正已核实的校验值）
infra/docker/**
evidence/current/TASK-023-GATEWAY-V2-IMAGE-BUILD/**
```

## 禁止修改

依赖版本、协议/API、旧 Gateway、默认放行或 `GOSUMDB=off` 等安全绕过；
`docs/baseline/**`、`docs/governance/policies/**`、`evidence/archive/**`。

## 验收命令

```text
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile gateway-v2 config --quiet
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile gateway-v2 build gateway-v2
```

## 必须产生的证据

构建命令与输出、镜像 digest/user/entrypoint、Go checksum 修正依据、changed-paths、
manifest.sha256；失败时同样归档真实退出码。

## 停止条件

max_remediation_rounds = 2。

## 验收收敛

TASK-023 已在 `2732a43` 提交。证据归档于
`evidence/current/TASK-023-GATEWAY-V2-IMAGE-BUILD/20260809T190000Z/`：Compose
配置、正常 Go checksum 校验、窄上下文镜像构建和运行时非 root 镜像检查均 PASS。
此任务只关闭构建门禁，不替代 TASK-020 的 AAOS 运行时、三域 E2E、崩溃恢复和性能证据。
