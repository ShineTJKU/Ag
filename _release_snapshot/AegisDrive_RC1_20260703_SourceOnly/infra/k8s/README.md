# AegisDrive Kubernetes 部署指南

## 1. 部署范围

本目录提供 Kustomize 交付清单，覆盖 `cloud-api-go`、`gateway-cpp`、`signal-hub`、`vehicle-digital-twin`、`console-web`、MySQL、MinIO 与四节点 Besu/QBFT 占位部署。Secret 使用 `secret.example.yaml`，不得提交真实密钥。

## 2. 快速部署

```bash
kubectl apply -k infra/k8s
kubectl -n aegisdrive get pods,svc,ingress
```

PowerShell:

```powershell
.\scripts\k8s-up.ps1
.\scripts\k8s-check.ps1 -DryRun
```

## 3. 配置说明

- 镜像 tag 默认使用 `0.1.0`，可通过编辑 `kustomization.yaml` 或 CI 注入覆盖。
- MySQL、MinIO、Besu 使用 PVC 保存数据。
- Console 通过 Ingress `/` 暴露，Cloud API 通过 `/api` 暴露。
- Gateway、Signal Hub、Vehicle Twin 默认集群内服务访问。

## 4. 验收边界

本清单可用于 dry-run 与本地集群部署。Besu QBFT 的生产级 key、genesis、permissioning 与安全组策略需要按目标环境重新生成；本轮不提交真实私钥。
