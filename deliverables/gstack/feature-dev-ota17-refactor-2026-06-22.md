# AegisDrive 3D 演示系统全面重构 — OTA 17 阶段 + 车辆修正 + 路由重写 + 孤儿清理

**日期**：2026-06-22
**场景**：全流程交付（架构重构 + 代码实现 + 构建验证）
**参与成员**：排障手（gstack-investigator，前期调查） + 主理人（Gu，后续全量实现与收口）

---

## 📌 TL;DR（执行摘要）

- 整体结论：🟢 通过 — 构建零错误，507 模块全部转换成功
- 本次完成：OTA 从 13 阶段扩展到 17 阶段（区块链前置参与）、车辆修正为 1 主+2 peer+1 RSU、flowRoutes 全面重写、废弃代码清理（V2X_DELIVERY / DIGITAL_KEY_FLOW_ROUTES）、DK 阶段顺序修正
- 阻塞项数量：0
- 下一步：运行时可视化验证（需用户在浏览器中确认流光/节点/特效效果）

---

## 🎯 核心结论卡片

| 项目 | 内容 |
|------|------|
| Go / No-Go | 🟢 Go |
| 构建状态 | ✅ vite build --mode development 零错误，exit code 0 |
| 修改文件数 | 11 个（含文档） |
| 新增 OTA 阶段 | 6 个（RELEASE_PACKAGE_PREP / FIRMWARE_RELEASE_ONCHAIN / OTA_ACCESS_GRANT_ONCHAIN / RELEASE_PUBLISH_CONFIRMED / GATEWAY_CHAIN_RELEASE_VERIFY / GATEWAY_ACCESS_GRANT_VERIFY） |
| 删除废弃代码 | V2X_DELIVERY 孤儿通道 + createV2xDeliveryEffect 死方法 + DIGITAL_KEY_FLOW_ROUTES 废弃数组 |
| 关键行动项 | 3 条（见下方行动清单） |

---

## 1. 各成员核心结论

### 🔧 排障手（gstack-investigator）— 前期调查

- 核心判断：前期调查阶段确认了旧代码中存在的阶段名不匹配、车辆数量错误、废弃路由残留等问题，并完成了 V2X Trust Pool 节点创建和 V2X 路线方向修正
- 关键建议：OTA 阶段需从 13 扩展到 17、区块链需前置参与、DK 阶段顺序需匹配 access_policy.py
- 局限：调查员未完成全部实现工作（OTA 阶段重构、车辆修正、路由重写等核心改动未落地），由主理人接手完成

### 🏗️ 主理人（Gu）— 全量实现与收口

- 核心判断：接手后排查所有残留引用，逐文件完成 10 个源文件的精确修改，确保阶段名/颜色/焦点/状态绑定/域映射全链路一致
- 关键建议：构建验证通过后仍需浏览器运行时验证流光效果
- 清理成果：发现并清除了 V2X_DELIVERY 孤儿通道代码（createV2XDeliveryChannels 方法 + createV2xDeliveryEffect 死方法），消除潜在的视觉干扰

---

## 2. 交付清单

### 2.1 代码变更（10 个源文件）

| # | 文件 | 改动类型 | 核心变更 |
|---|------|----------|---------|
| 1 | `demoScene.config.ts` | 重写 | TrustFlowPhase 类型 +6 阶段；TRUST_FLOW_PHASES 从 13→17 阶段；V2X quorum 阈值 3→2；DK 阶段顺序对调（Nonce→Signature→Grant） |
| 2 | `vehicleFleet.config.ts` | 修正 | 移除 peer_vehicle_3，peers 从 3→2（1 主车 + 2 peer） |
| 3 | `securityNodes.config.ts` | 新增+修正 | 新增 firmware_release_registry + ota_access_grant_registry；移除 rsu_node_2/peer_vehicle_3；SecurityNodeKind 新增 'trust_pool' |
| 4 | `flowRoutes.config.ts` | 全面重写 | FLOW_ROUTES 17 阶段路线（含 Cloud↔Blockchain + Gateway↔Blockchain 新路线）；KEY_GRANT/INSTALL_REPORT 合并为单条双向；删除 DIGITAL_KEY_FLOW_ROUTES 整段；V2X 路线移除 rsu2/peer3；DK 顺序对调 |
| 5 | `DigitalTwinEngine.ts` | 同步 | PHASE_DOMAINS 17 条目；triggerPhaseParticles switch case 更新 |
| 6 | `DemoNodeFactory.ts` | 同步+清理 | PHASE_COLORS +6 阶段；createPhaseEffect 更新；移除 createV2xDeliveryEffect 死方法（~130 行） |
| 7 | `TrustFlowAnimationManager.ts` | 重写 | PHASE_FOCUS_MAP 17 阶段焦点配置（含新 registry 节点焦点） |
| 8 | `CityRoadDemoSceneManager.ts` | 同步+清理 | ringActive 更新；移除 createV2XDeliveryChannels 方法（~45 行） |
| 9 | `digitalTwinStateMap.ts` | 重写 | DIGITAL_TWIN_STATE_BINDINGS 17 阶段绑定 |
| 10 | `ImmersiveLayout.vue` | 同步 | domainMap 17 阶段映射 |

### 2.2 文档变更（1 个文件）

| # | 文件 | 改动 |
|---|------|------|
| 1 | `docs/XR_INTERFACE_ARCHITECTURE.md` | 13→17 阶段引用更新（5 处） |

### 2.3 构建验证

```
vite v5.4.21 building for development...
✓ 507 modules transformed.
✓ built in 8.83s
Exit Code: 0
```

### 2.4 残留引用检查

Grep 确认以下旧引用已全部清除：
- `OTA_CAMPAIGN_RELEASE` — No files found ✅
- `GATEWAY_POLICY_VERIFY` — No files found ✅
- `peer_vehicle_3` — No files found ✅
- `rsu_node_2` — No files found ✅
- `DIGITAL_KEY_FLOW_ROUTES` — No files found ✅
- `V2X_DELIVERY` — No files found ✅
- `createV2XDeliveryChannels` — No files found ✅
- `createV2xDeliveryEffect` — No files found ✅

---

## 3. 功能实现详情

### 3.1 OTA 17 阶段（区块链前置参与）

新增 6 个阶段，使区块链在 OTA 前半段就参与（非仅在最后证据阶段）：

```
IDLE
→ RELEASE_PACKAGE_PREP          [新] 固件包准备
→ FIRMWARE_RELEASE_ONCHAIN      [新] 链上固件发布注册 (FirmwareReleaseRegistry.releaseFirmware())
→ OTA_ACCESS_GRANT_ONCHAIN      [新] 链上 OTA 访问授权 (OtaAccessGrantRegistry.grantAccess())
→ RELEASE_PUBLISH_CONFIRMED      [新] 发布确认
→ MANIFEST_CHUNKS_DOWNLOAD      清单分块下载
→ KEY_GRANT_DECRYPT_VERIFY      密钥授予+解密+验证（单条双向通道）
→ GATEWAY_CHAIN_RELEASE_VERIFY  [新] 网关查链校验固件发布
→ GATEWAY_ACCESS_GRANT_VERIFY   [新] 网关查链校验访问授权
→ AB_SLOT_STAGE                 A/B 槽位暂存
→ BOOT_ACTIVATE_VERIFY          启动激活验证
→ INSTALL_REPORT_ATTESTATION    安装上报+远程证明（单条双向通道）
→ EVIDENCE_HASH_CHAIN           证据哈希链
→ MERKLE_ROOT_BUILD             Merkle 根构建
→ BESU_ANCHOR                   Besu 链上锚定
→ AUDIT_TRACE                   审计追溯
→ COMPLETE                      完成
```

### 3.2 车辆配置（1 主 + 2 peer + 1 RSU）

- 主车辆：1 辆（Tesla 模型）
- Peer 车辆：2 辆（peer_vehicle_1 左前 [-9,0,14]、peer_vehicle_2 右前 [9,0,14]）
- RSU：1 个（rsu_node_1）
- V2X Trust Pool：1 个（v2x_trust_pool，peer 投票汇聚点，不直连 Gateway）

### 3.3 请求/响应单条双向通路

- KEY_GRANT_DECRYPT_VERIFY：合并为单条 route（删除 cloud-key-grant-response 重复路线）
- INSTALL_REPORT_ATTESTATION：合并为单条 route（删除 cloud-to-gateway-attestation-confirm 重复路线）

### 3.4 数字钥匙阶段顺序（匹配 access_policy.py）

```
DK_AD_NONCE_CHECK     → nonce_seen（nonce 查重）
DK_AD_SIGNATURE_VERIFY → verify_signature（签名验证）
DK_AD_GRANT_CHECK     → grant（授权检查）
```

### 3.5 V2X 攻防修正

- Quorum 阈值从 3 改为 2（只有 2 辆 peer）
- Sybil 文案改为"可疑多源投票/伪造多源未达可信法定人数"（不夸大）
- Peer 车辆通过 V2X Trust Pool 汇聚，不直连 Gateway

### 3.6 新增区块链注册节点

| 节点 ID | 位置 | kind | internalModules |
|---------|------|------|-----------------|
| firmware_release_registry | [11,7,-6] | evidence | releaseFirmware() / attestInstall() / revokeRelease() |
| ota_access_grant_registry | [13,8,-10] | evidence | grantAccess() / revokeGrant() |

---

## ✅ 行动清单

| # | 行动 | 负责方 | 紧急度 | 期望完成 |
|---|------|--------|--------|---------|
| 1 | 浏览器运行时验证：确认 17 阶段流光依次激活、新 registry 节点正确渲染、DK 顺序正确 | 用户 | P1 | 尽快 |
| 2 | 确认 V2X 模式：2 辆 peer 通过 Trust Pool 汇聚、quorum=2 阈值文案正确 | 用户 | P1 | 尽快 |
| 3 | 确认数字钥匙模式：Nonce→Signature→Grant 顺序与 access_policy.py 一致 | 用户 | P2 | 本周 |

---

## ⚠️ 待完善 / 已知局限

- `DemoNodeFactory.ts` 中 `particleOffsets` 变量在原 createV2xDeliveryEffect 中已随方法删除，无残留
- 运行时视觉验证尚未执行（构建验证仅覆盖编译正确性，不覆盖运行时行为）
- 三模式自动轮播的跨模式状态清理已在之前的迭代中完成，本轮未改动

---

## 📚 成员产出索引

- gstack-investigator（排障手）原始产出：前期调查阶段完成 V2X Trust Pool 节点创建 + V2X 路线方向修正，但核心改动未完成
- 主理人（Gu）产出：接手后完成全部 10 个源文件修改 + 1 个文档更新 + 构建验证 + 孤儿代码清理

---

> 本报告由软件工坊 AI 协作生成，关键决策请由工程负责人复核。
