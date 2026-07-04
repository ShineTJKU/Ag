# AegisDrive CloudChain Final Release

## 1. 定位

CloudChain 是 AegisDrive 的单节点链后端底座。使用 Hyperledger Besu 24.5.2 + Clique 共识 + Cloud API (FastAPI)。适合开发/测试/小规模部署场景。

## 2. 最终镜像 Tag

| 镜像 | Tag |
|------|-----|
| Besu | `aegisdrive/besu:24.5.2-cloudchain-final` (from `hyperledger/besu:24.5.2`) |
| Cloud API | `aegisdrive/cloud-api:12.10-cloudchain-final` |
| RPC Check Sidecar | `python:3.12-slim` |

## 3. Besu Healthcheck 修复

### 问题
`hyperledger/besu:24.5.2` 镜像内部不含 `curl`，导致 Docker healthcheck 中 `curl` 命令失败：
```
sh: 1: curl: not found
```
Besu 容器显示 `unhealthy`，Cloud API 因 `depends_on besu service_healthy` 卡在 `Created` 状态。

### 修复方案
采用 **besu-rpc-check sidecar** 模式：
- Besu 容器：`healthcheck: disable: true`
- 新增 `besu-rpc-check` 容器：使用 `python:3.12-slim`，通过 `urllib.request` 循环 POST `eth_blockNumber` 直到成功
- Cloud API 依赖链：`besu (service_started)` + `besu-rpc-check (service_completed_successfully)`

### 硬性边界
- 不在 Besu 镜像中 `apt install curl`
- 不维护自定义 Besu 镜像
- 不使用 `echo ok` 冒充 healthcheck

## 4. besu-rpc-check Sidecar

- **镜像**: `python:3.12-slim`
- **逻辑**: 循环 60 次，每次间隔 2 秒，POST `http://besu:8545` 请求 `eth_blockNumber`
- **成功**: exit 0
- **超时**: exit 1
- **restart**: "no"（一次性任务）

## 5. 启动 / 检查 / 停止 / 清理

### Windows (PowerShell)
```powershell
.\scripts\aegis-cloud-chain-up.ps1
.\scripts\aegis-cloud-chain-check.ps1
.\scripts\aegis-cloud-chain-logs.ps1
.\scripts\aegis-cloud-chain-down.ps1
.\scripts\aegis-docker-clean-cloudchain.ps1           # 保留 volumes
.\scripts\aegis-docker-clean-cloudchain.ps1 -WithVolumes  # 删除 volumes
```

### Linux / Mac (Bash)
```bash
./scripts/aegis-cloud-chain-up.sh
./scripts/aegis-cloud-chain-check.sh
./scripts/aegis-cloud-chain-logs.sh
./scripts/aegis-cloud-chain-down.sh
./scripts/aegis-docker-clean-cloudchain.sh            # 保留 volumes
./scripts/aegis-docker-clean-cloudchain.sh -WithVolumes   # 删除 volumes
```

## 6. 离线导入镜像

```bash
docker load -i dist/docker/cloud-chain-final/images/aegisdrive-besu-24.5.2-cloudchain-final.tar
docker load -i dist/docker/cloud-chain-final/images/aegisdrive-cloud-api-12.10-cloudchain-final.tar
docker load -i dist/docker/cloud-chain-final/images/python-3.12-slim.tar
```

## 7. Signer/Contract 缺失时 PARTIAL 说明

CloudChain 在以下配置缺失时仍可正常启动和提供查询功能：
- `EVIDENCE_ANCHOR_CONTRACT` 未配置 → 证据锚定返回 `PARTIAL`
- `ANCHOR_SIGNER_ADDRESS` / `ANCHOR_SIGNER_PRIVATE_KEY` 未配置 → 证据锚定返回 `PENDING`

这不是错误状态，而是明确的设计：签名者和合约是可选的，未配置时系统会诚实地返回 PARTIAL/PENDING，而不是伪造 ANCHORED。

## 8. 安全边界

1. **Cloud API 是唯一的链写接口** — 前端不得直连 Besu
2. **不暴露任意 JSON-RPC 输入框** — 所有链交互经过 Cloud API 业务路由
3. **不依赖 Gateway/SignalHub/VehicleTwin/Console** — CloudChain 独立运行
4. **不在 compose/env example 中包含真实私钥** — 所有示例使用占位值
5. **ANCHORED 必须包含 tx_hash 和 block_number** — 不允许假锚定
6. **healtcheck 使用真实 RPC 调用** — 不使用 echo ok
7. **docker clean 仅清理 AegisDrive 资源** — 不使用 `docker system prune -a`

## 9. 服务端口

| 服务 | 端口 |
|------|------|
| Besu RPC | 8545 |
| Cloud API | 8000 |

## 10. 后续

- CloudChain 作为 AegisDrive 稳定底座，后续前端功能在此基础上构建
- 多节点 QBFT 联盟链请参考 [besu_qbft_final_release.md](besu_qbft_final_release.md)
- 生产多服务器部署请使用 server profile 和 YOUR_SERVER_IP 占位
