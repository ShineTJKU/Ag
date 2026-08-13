# RM2-01B G10-B — B0 Port/Routing Normalization

**日期**：2026-08-13
**决策**：B2（用户拍板：端口问题在 rehearsal 前解决，统一 CONTAINER_PORT）

## 7 项 listener 核查

```text
1. Python Dockerfile EXPOSE     = 8600
2. Python Falcon/waitress 绑定  = 8600（__main__.py --port default 8600）
3. Go verifier 绑定             = 8700（旧默认）→ 已改 8600（本 B0）
4. compose keri-verifier ports  = "127.0.0.1:8600:8600"（容器内 8600 ✓）
5. gateway AEGIS_KERI_VERIFIER_URL 默认 = http://keri-verifier:8080 ← 漂移
6. healthcheck URL              = http://127.0.0.1:8600/v1/aids/...（容器内 8600 ✓）
7. G8 test host URL             = http://127.0.0.1:8600（宿主映射 ✓）
```

## 漂移根因

```text
AEGIS_KERI_VERIFIER_URL 默认值 8080 是配置错误：
  keri-verifier 容器始终监听 8600（EXPOSE/CMD/healthcheck 一致）
  8080 是 gateway 自身端口（AEGIS_GATEWAY_LISTEN_ADDR 0.0.0.0:8080）
  → 默认配置下 gateway 指向自身端口（死循环），从未正确连上 verifier
  → 生产 compose 必须显式设置 AEGIS_KERI_VERIFIER_URL 才能工作
```

## 冻结（HG-6 目标）

```text
CONTAINER_PORT = 8600（Python 与 Go 统一监听 8600 容器内）
HOST_TEST_PORT = 8600（宿主映射 8600:8600 测试）

Go 服务：LISTEN_ADDR 默认改为 :8600（main.go）
compose：AEGIS_KERI_VERIFIER_URL 默认改为 http://keri-verifier:8600

不保留 8080 双 listener；8080 仅属 gateway 自身。
```

## 变更文件

```text
apps/cloud-workers-go/cmd/keri-verifier-go/main.go    :8700 → :8600
infra/docker/docker-compose.aegisdrive-final.yml      :8080 → :8600（gateway env 默认）
```

## 验证（不跑 KERI 测试，仅 build）

```text
go build ./cmd/keri-verifier-go/... → 确认编译
```
