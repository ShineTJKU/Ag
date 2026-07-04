# AegisDrive Besu QBFT Final Release

## 1. 定位

QBFT Final 是 AegisDrive 的多节点联盟链本地预览。使用 Hyperledger Besu 24.5.2 + QBFT 共识 + Cloud API。

**重要声明：这是本地单机多容器预览，不宣称生产级多机构联盟链。**

## 2. 架构

```
┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│ qbft-val-1   │ │ qbft-val-2   │ │ qbft-val-3   │ │ qbft-val-4   │
│ (validator)  │ │ (validator)  │ │ (validator)  │ │ (validator)  │
│ P2P:30303    │ │ P2P:30303    │ │ P2P:30303    │ │ P2P:30303    │
│ no host RPC  │ │ no host RPC  │ │ no host RPC  │ │ no host RPC  │
└──────┬───────┘ └──────┬───────┘ └──────┬───────┘ └──────┬───────┘
       │                │                │                │
       └────────────────┴────────┬───────┴────────────────┘
                                 │
                      ┌──────────┴──────────┐
                      │    qbft-rpc-node    │
                      │    (full node)      │
                      │    P2P:30303        │
                      │    RPC:8545:8545    │
                      └──────────┬──────────┘
                                 │
                      ┌──────────┴──────────┐
                      │    qbft-cloud-api   │
                      │    FastAPI :8001    │
                      └─────────────────────┘
```

- **4 个 Validator 节点**: QBFT 共识出块，不向宿主机暴露 HTTP RPC
- **1 个 RPC 节点**: 连接所有 validator，暴露 `:8545` 供 Cloud API 查询
- **1 个 Cloud API**: FastAPI 服务，端口 `:8001`

## 3. 为什么本地单机多容器不等于生产多机构联盟链

1. **所有节点在同一台机器上** — 没有网络隔离，没有独立运维
2. **共享 Docker 网络** — 没有真实的 P2P 跨网络通信
3. **使用 demo nodekey** — 标记为 LOCAL_DEMO_ONLY，不可用于生产
4. **没有共识层面的拜占庭容错测试** — 本地节点不会出现网络分区

## 4. 生产部署如何拆分到多服务器

生产部署需要每个 validator 运行在独立服务器上：

1. 为每台服务器生成独立的 nodekey（使用 `besu public-key export`）
2. 修改 `static-nodes.json`，将 enode 指向真实 IP
3. 修改 genesis.json 中的 extraData 包含所有 validator 的公钥
4. 启动时使用 `--p2p-host=<YOUR_SERVER_IP>` 指定公网地址
5. 配置防火墙，仅开放 P2P 端口 (30303)
6. RPC 节点部署在内网，仅 Cloud API 可访问

参考配置见 `configs/env/qbft-final.server.example.env`。

## 5. 启动 / 检查 / 停止 / 清理

### 前置条件
```bash
# 生成 QBFT 配置（仅需运行一次）
./scripts/aegis-qbft-generate.sh -Force
```

### Windows (PowerShell)
```powershell
.\scripts\aegis-qbft-final-up.ps1
.\scripts\aegis-qbft-final-check.ps1
.\scripts\aegis-qbft-final-logs.ps1
.\scripts\aegis-qbft-final-down.ps1
.\scripts\aegis-docker-clean-qbft.ps1              # 保留 volumes
.\scripts\aegis-docker-clean-qbft.ps1 -WithVolumes    # 删除 volumes
```

### Linux / Mac (Bash)
```bash
./scripts/aegis-qbft-final-up.sh
./scripts/aegis-qbft-final-check.sh
./scripts/aegis-qbft-final-logs.sh
./scripts/aegis-qbft-final-down.sh
./scripts/aegis-docker-clean-qbft.sh               # 保留 volumes
./scripts/aegis-docker-clean-qbft.sh -WithVolumes      # 删除 volumes
```

## 6. 离线导入镜像

```bash
docker load -i dist/docker/consortium-qbft-final/images/aegisdrive-besu-24.5.2-qbft-final.tar
docker load -i dist/docker/consortium-qbft-final/images/aegisdrive-cloud-api-12.10-qbft-final.tar
docker load -i dist/docker/consortium-qbft-final/images/python-3.12-slim.tar
```

## 7. Validator nodekey / genesis / static-nodes 说明

- `infra/besu/qbft-final/validator-{1..4}/nodekey` — 每个 validator 的私钥，由 `aegis-qbft-generate` 脚本生成
- `infra/besu/qbft-final/genesis.json` — QBFT 创世配置，chainId=20261209，所有节点共享
- `infra/besu/qbft-final/static-nodes.json` — 节点发现列表，RPC 节点通过此文件连接 validators

所有文件标记为 `LOCAL_DEMO_ONLY`，不可用于生产环境。

## 8. 安全边界

1. **Validator 不暴露 RPC** — validator 节点仅开放 P2P 端口，不向宿主机映射 HTTP RPC
2. **RPC 节点内网优先** — 生产环境中 RPC 节点应部署在内网，仅 Cloud API 可访问
3. **Cloud API 是链写代理** — 所有合约写入操作经过 Cloud API，不直接暴露 Besu RPC 写入
4. **合约访问控制需后续增强** — 当前合约缺少细粒度的调用者访问控制
5. **Nodekey 标记为 LOCAL_DEMO_ONLY** — 所有本地 demo key 不得用于生产
6. **不在 compose/env example 中包含真实私钥**
7. **不依赖 Gateway/SignalHub/VehicleTwin/Console**
8. **ANCHORED 必须包含 tx_hash 和 block_number**

## 9. 服务端口

| 服务 | 容器端口 | 宿主机端口 |
|------|---------|-----------|
| Validator 1-4 P2P | 30303 | 63001-63004 |
| RPC Node P2P | 30303 | 63010 |
| RPC Node HTTP | 8545 | 8545 |
| Cloud API | 8000 | 8001 |

## 10. 已知限制

- QBFT API (`qbft_getValidatorsByBlockNumber`) 可能需要额外配置才能启用，未启用时检查脚本返回 PARTIAL
- 本地单机 4 validator + RPC + API 共 7 个容器，需要至少 8GB 内存
- 首次启动需要 2-3 分钟等待 validator 同步和出块

## 11. 后续

- CloudChain 和 QBFT Final 共同构成 AegisDrive 的稳定链底座
- 后续前端仅通过 Cloud API 访问链，不直接触碰 Besu
- 合约访问控制（如基于角色的写入权限）需在后续迭代中增强
