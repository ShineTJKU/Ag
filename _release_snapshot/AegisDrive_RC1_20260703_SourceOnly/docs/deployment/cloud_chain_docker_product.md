# AegisDrive CloudChain Docker 产品包

> **版本**: 0.1.0
> **定位**: 独立、稳定、可一键运行的 Besu + Cloud API Docker 产品包
> **不包含**: Console Web / Gateway C++ / Signal Hub / Vehicle Digital Twin / Testbench

---

## 产品包定位

CloudChain 是 AegisDrive 的链+云核心产品包，提供：

- **Hyperledger Besu** 许可链节点（dev-clique 共识）
- **AegisDrive Cloud API** 链数据查询与写操作代理
- 一键启停脚本
- 健康检查脚本

区别于完整 AegisDrive 本地开发栈（`docker-compose.yml`），CloudChain 只包含链和云服务，适合：

- 云服务器独立部署
- 前后端分离架构中的后端层
- 链数据 API 服务

---

## 服务组成

| 服务 | 端口 | 说明 |
|------|------|------|
| **Besu** | 8545 | Hyperledger Besu 24.5.2，dev-clique，chainId 20261209 |
| **Cloud API** | 8000 | FastAPI 服务，提供 chain/evidence/governance/trust-view 等接口 |
| **cloud-chain-init** | - | 初始化容器，检查 Besu RPC、合约地址、签名者配置（运行后退出） |

---

## 本地启动步骤

### 前置条件

- Docker 已安装
- `docker compose` (推荐) 或 `docker-compose` 可用

### 方式一：使用启动脚本（推荐）

**Windows (PowerShell)**:
```powershell
.\scripts\aegis-cloud-chain-up.ps1
```

**Linux/macOS**:
```bash
./scripts/aegis-cloud-chain-up.sh
```

脚本会自动：
1. 检查 Docker 和 docker compose 是否可用
2. 如 `cloud-chain.local.env` 不存在，从 example 复制
3. 提示用户配置签名者（可选）
4. 执行 `docker compose up --build -d`

### 方式二：手动启动

1. 创建环境文件：
```bash
cp configs/env/cloud-chain.local.example.env configs/env/cloud-chain.local.env
```

2. 编辑 `cloud-chain.local.env`，如需证据锚定功能，配置：
```
EVIDENCE_ANCHOR_CONTRACT=<合约地址>
ANCHOR_SIGNER_ADDRESS=<签名者地址>
ANCHOR_SIGNER_PRIVATE_KEY=<签名者私钥>
```

3. 启动：
```bash
docker compose -f infra/docker/docker-compose.cloud-chain.yml --env-file configs/env/cloud-chain.local.env up --build -d
```

---

## 停止

**Windows**:
```powershell
.\scripts\aegis-cloud-chain-down.ps1
```

**Linux/macOS**:
```bash
./scripts/aegis-cloud-chain-down.sh
```

---

## 查看日志

**Windows**:
```powershell
.\scripts\aegis-cloud-chain-logs.ps1
```

**Linux/macOS**:
```bash
./scripts/aegis-cloud-chain-logs.sh
```

或直接使用 docker compose：
```bash
docker compose -f infra/docker/docker-compose.cloud-chain.yml logs -f
```

---

## 健康检查

**Windows**:
```powershell
.\scripts\aegis-cloud-chain-check.ps1
```

**Linux/macOS**:
```bash
./scripts/aegis-cloud-chain-check.sh
```

检查项：
1. Docker 容器运行状态
2. Besu RPC eth_blockNumber
3. Cloud API /health
4. Cloud API /api/v1/chain/status
5. Cloud API /api/v1/evidence/status
6. Cloud API /api/v1/governance/identities
7. Cloud API /api/v1/governance/trust-view
8. Evidence Anchor 合约地址是否加载
9. 签名者配置状态
10. Demo 证据锚定（如签名者已配置）

---

## 证据锚定验证

### 签名者未配置

如果未设置 `ANCHOR_SIGNER_PRIVATE_KEY`，证据锚定将返回 `PENDING`（而非 `ANCHORED`）：
```json
{
  "success": true,
  "data": {
    "anchor_status": "PENDING",
    ...
  }
}
```

### 签名者已配置

编辑 `configs/env/cloud-chain.local.env`，设置：
```
EVIDENCE_ANCHOR_CONTRACT=0xYourContractAddress
ANCHOR_SIGNER_ADDRESS=0xYourSignerAddress
ANCHOR_SIGNER_PRIVATE_KEY=YourPrivateKeyHex
```

然后重启 CloudChain。成功锚定返回：
```json
{
  "success": true,
  "data": {
    "anchor_status": "ANCHORED",
    "tx_hash": "0x...",
    "block_number": 12345,
    ...
  }
}
```

---

## Governance / Trust-View 验证

```bash
# 查询链上身份
curl http://127.0.0.1:8000/api/v1/governance/identities

# 查询信任视图
curl http://127.0.0.1:8000/api/v1/governance/trust-view

# 查询证据状态
curl http://127.0.0.1:8000/api/v1/evidence/status
```

---

## 签名者私钥配置方式

1. **环境变量方式**（推荐）：在 `cloud-chain.local.env` 中设置
2. **不在代码/镜像中硬编码私钥**
3. **不将 `.env` 文件提交到版本控制**（`.gitignore` 已配置排除）

---

## 不要提交 .env

- `cloud-chain.local.env` 已在 `.gitignore` 中排除
- `cloud-chain.server.env` 已在 `.gitignore` 中排除
- 仅 `.example.env` 模板可提交
- `.example.env` 中仅包含占位值，不含真实私钥

---

## 云服务器迁移说明

1. 将项目上传到服务器
2. 从 `cloud-chain.server.example.env` 复制并编辑环境变量：
```bash
cp configs/env/cloud-chain.server.example.env configs/env/cloud-chain.server.env
```
3. 编辑 `cloud-chain.server.env`，替换占位符为真实值
4. 启动时指定 server 配置：
```bash
AEGIS_PROFILE=cloud-chain-server docker compose -f infra/docker/docker-compose.cloud-chain.yml --env-file configs/env/cloud-chain.server.env up --build -d
```

---

## Besu RPC 安全边界

- **本地开发**: 8545 映射到 localhost，仅开发者可访问
- **服务器部署**: 8545 仅监听内网接口；Cloud API 通过 `aegis-net` 桥接网络访问
- **不公开**: 不将 Besu RPC 暴露到公网
- **Cloud API 白名单代理**: 所有链写操作走 Cloud API，不直连 Besu
- 详见 `docs/security/cloud_api_chain_write_boundary.md`

---

## 常见问题

### Besu 8545 不通

- 检查 Docker 容器运行状态：`docker ps | grep cloudchain`
- 查看 Besu 日志：`docker logs aegisdrive-cloudchain-besu`
- 确认 genesis.json 和 config.toml 正确挂载

### Cloud API 连接 Besu 失败

- 确认 `AEGIS_CHAIN_RPC_URL=http://besu:8545`
- 确认两个容器在同一 Docker 网络 `cloud-chain-net`
- 查看 Cloud API 日志：`docker logs aegisdrive-cloudchain-api`

### EVIDENCE_ANCHOR_CONTRACT 缺失

- 默认为空，证据锚定将返回 PENDING
- 需先在 Besu 上部署合约，然后填入合约地址

### 签名者未配置

- `ANCHOR_SIGNER_PRIVATE_KEY` 为空时，证据锚定返回 PENDING（非 ANCHORED）
- 这是**正确行为**，不是错误

### PENDING 不等于 ANCHORED

- PENDING 表示证据已记录但未上链
- ANCHORED 必须有真实的 tx_hash 和 block_number
- 不存在"假 ANCHORED"

### tx_hash 查询不到 receipt

- 检查 Besu 是否正在出块（dev-clique 模式下，signer 必须运行）
- 检查签名者账户是否有足够 gas

### 合约写函数 permissionless

- 当前所有合约写函数无访问控制
- CloudChain 通过限制 RPC 暴露做第一层保护
- 后续必须加合约级访问控制
- 详见 `docs/security/contract_access_control_audit.md`
