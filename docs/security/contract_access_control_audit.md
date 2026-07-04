# AegisDrive Smart Contract Access Control Audit

> **审计日期**: 2026-06-14
> **审计范围**: `contracts/contracts/*.sol`（全部 10 个合约）
> **审计结论**: 所有写函数均为 **permissionless**，未实施任何合约级访问控制

---

## 审计摘要

AegisDrive 当前 10 个 Solidity 智能合约（全部基于 Solidity ^0.8.24，MIT License）均**没有任何访问控制机制**：

- **0 个 modifier** 定义（无 `onlyOwner`、`onlyOperator`、`onlyRole` 等）
- **0 个 `require(msg.sender == ...)`** 检查
- **0 个 OpenZeppelin Ownable/AccessControl** 继承
- 所有公开函数为 `public`，任何人可调用

虽然 Cloud API 可以作为链写操作的白名单代理层（见 `cloud_api_chain_write_boundary.md`），但**合约层仍必须实施访问控制**，否则：
1. 任何人可通过 Besu RPC 直连绕过 Cloud API 调用写函数
2. 合约权限不能被前端/API 层保护替代
3. 缺少合约级防御纵深

---

## 逐合约审计

### 1. GatewayEvidenceAnchorRegistry

**文件**: `contracts/contracts/GatewayEvidenceAnchorRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `registerBatch(...)` | 是 | 无 | 是 | **高** | `onlyOperator` |

**分析**: 证据批次锚定是核心信任锚点。任何人可伪造锚定记录写入链上，导致审计轨迹不可信。

---

### 2. EntityIdentityRegistry

**文件**: `contracts/contracts/EntityIdentityRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `registerEntity(...)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `revokeEntity(entityId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `rotateKey(...)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `updateTrustScore(entityId, trustScore)` | 是 | 无 | 是 | **中** | `onlyOperator` |

**分析**: 实体身份注册表。任何人可注册/撤销实体身份、轮换密钥、修改信任分。这是整个系统的身份根基。

---

### 3. FirmwareReleaseRegistry

**文件**: `contracts/contracts/FirmwareReleaseRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `releaseFirmware(...)` | 是 | 无 | 是 | **高** | `onlyOperator` / `onlyPublisher` |
| `revokeRelease(firmwareId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` / `onlyPublisher` |
| `attestInstall(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |

**分析**: 固件发布注册表。任何人可发布固件、撤销发布。如被滥用可导致车辆安装恶意固件。

**注意**: 唯一有 `require()` 检查的合约——`releaseFirmware` 检查 `bytes(firmwareId).length > 0`，`revokeRelease` 检查固件存在。但这些是输入验证，不是访问控制。

---

### 4. V2XTrustRegistry

**文件**: `contracts/contracts/V2XTrustRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `registerEntity(entityId, entityType, publicKey)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `revokeEntity(entityId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `updateReputation(entityId, reputation)` | 是 | 无 | 是 | **中** | `onlyOperator` |

**分析**: V2X 信任注册表。V2X 车路协同信任依赖此注册表。

---

### 5. DigitalKeyRegistry

**文件**: `contracts/contracts/DigitalKeyRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `issueKey(...)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `revokeKey(keyId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` |

**分析**: 数字钥匙签发。任何人可签发车辆数字钥匙。

---

### 6. OtaAccessGrantRegistry

**文件**: `contracts/contracts/OtaAccessGrantRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `grantAccess(...)` | 是 | 无 | 是 | **高** | `onlyOperator` |
| `revokeAccess(grantId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` |

**分析**: OTA 访问授权。任何人可授予/撤销车辆固件升级权限。

---

### 7. V2XEventEvidenceRegistry

**文件**: `contracts/contracts/V2XEventEvidenceRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `recordEventEvidence(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |
| `recordBftConfirmation(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |
| `invalidateEvidence(eventId, reason)` | 是 | 无 | 是 | **高** | `onlyOperator` |

**分析**: V2X 事件证据记录。在 V2X 场景中，虚假事件报告可能导致交通事故。

---

### 8. DigitalKeyAccessEvidenceRegistry

**文件**: `contracts/contracts/DigitalKeyAccessEvidenceRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `recordAccessAttempt(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |
| `recordUnlockSuccess(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |
| `recordAccessDenied(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |

**分析**: 数字钥匙访问记录。虚假访问日志影响安全审计。

---

### 9. AuthorizationAuditRegistry

**文件**: `contracts/contracts/AuthorizationAuditRegistry.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `recordAuthorizationAudit(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |

---

### 10. EventAuditLog

**文件**: `contracts/contracts/EventAuditLog.sol`

**写函数**:

| 函数 | 修改状态 | 访问控制 | Permissionless | 风险等级 | 建议权限 |
|------|---------|---------|---------------|---------|---------|
| `recordAudit(...)` | 是 | 无 | 是 | **中** | `onlyOperator` |

---

## 风险汇总

| 风险等级 | 合约数 | 写函数数 |
|---------|-------|---------|
| **高** | 7 | 16 |
| **中** | 3 | 6 |
| **低** | 0 | 0 |
| **总计** | **10** | **22** |

**所有 10 个合约、全部 22 个写函数均为 permissionless。**

---

## 建议访问控制模式

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

address public owner;
mapping(address => bool) public operators;

constructor() {
    owner = msg.sender;
    operators[msg.sender] = true;
}

modifier onlyOwner() {
    require(msg.sender == owner, "NOT_OWNER");
    _;
}

modifier onlyOperator() {
    require(operators[msg.sender], "NOT_OPERATOR");
    _;
}

function setOperator(address operator, bool enabled) external onlyOwner {
    operators[operator] = enabled;
}
```

**优先修复合约**（按影响力排序）：

1. **GatewayEvidenceAnchorRegistry** — 证据锚定核心
2. **EntityIdentityRegistry** — 身份根基
3. **FirmwareReleaseRegistry** — 固件供应链
4. **DigitalKeyRegistry** — 车辆访问安全
5. **OtaAccessGrantRegistry** — OTA 权限
6. **V2XTrustRegistry** — V2X 信任
7. **V2XEventEvidenceRegistry** — V2X 证据
8. **AuthorizationAuditRegistry** — 审计追踪
9. **DigitalKeyAccessEvidenceRegistry** — 钥匙访问记录
10. **EventAuditLog** — 事件日志

---

## 对现有测试的影响

当前 Hardhat 部署脚本（`scripts/deploy_besu.js`）使用单一 deployer 签名部署所有合约，初始化脚本（`init_entities.js`、`init_authorizations.js`、`init_ota_releases.js`）也使用相同签名者。

**如果添加访问控制**：
- 部署者自动成为 `owner` 和 `operator`
- Cloud API signer 必须在部署后被设为 `operator`
- 部署者 signer 可以与 Cloud API signer 相同
- 现有部署和初始化脚本无需修改即可运行（deployer 默认是 operator）

---

## 本轮修复状态

**本轮未做合约级修复**。原因：
1. 合约权限修改涉及重新部署和状态迁移
2. 需先完成 CloudChain 产品包稳定，再统一做合约升级
3. CloudChain 产品包阶段已通过限制 Besu RPC 公网暴露降低风险

**后续计划**：
- CloudChain 产品包交付后，在下一轮迭代中给优先合约加 `onlyOperator` 访问控制
- 修订部署脚本：自动将 Cloud API signer 地址设为 operator
- 测试验证：permissionless 调用被拒绝，operator 调用正常
