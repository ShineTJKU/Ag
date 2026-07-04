# V2X / 数字钥匙演示重构 + 三模式轮播系统

## 概述

完成了用户要求的全面演示重构：重新设计节点架构、实现三模式攻防轮播、添加步骤文字浮现解释。

## 核心变更

### 1. 节点架构重新设计

| 节点 | 原位置 | 新位置 | 语义 |
|------|--------|--------|------|
| TBOX (原 ECU) | 车内 Y=2.0 | 车内 Y=1.4 | 物理信号生产者 |
| Gateway | 车顶上方 Y=6.5 | **车内** Y=2.8 | 可信执行边界 |
| Signal Broker | 外部 (-6,6,7) | **车内** (-0.8,2.2,0.5) | 异步中枢 |
| Signal Fabric | (不存在) | **新增** 车内 (0.8,2.2,-0.5) | 逻辑神经网 |
| Digital Key Applicant | 云端 (-14,9,4) | **地面** (-6,0,8) 人物模型 | 钥匙申请方 |

### 2. 三模式演示系统

- **OTA 安全升级**：12 阶段循环，包含 V2X_DELIVERY 传输通道
- **V2X 攻防**：9 阶段（正常 BFT 投票 → 伪造消息攻击被拒 → Sybil 攻击降级）
- **数字钥匙攻防**：13 阶段（正常授权 → 重放攻击被拒 → 签名伪造被拒 → 密钥吊销被拒）

### 3. 攻防逻辑来源

- V2X: `trust_policy.py` + `candidate_pool.py` — BFT 投票、未授权来源拒绝、Sybil 降级
- 数字钥匙: `access_policy.py` + `nonce_store.py` + `signature_verifier.py` — Nonce 防重放、签名验证、吊销拒绝

### 4. 视觉效果

- TBOX: 暖绿色，天线阵列 + 5G 信号弧
- Signal Fabric: 薄紫色，IcosahedronGeometry 网络球 + 辐射线
- Digital Key Applicant: 人物剪影 + 手机 + BLE 信号波 + 钥匙光环
- 攻击阶段：进度点变红，描述面板红色边框 + 辉光

### 5. BottomHudBar 重设计

- 新增模式选择器（Shift+1/2/3 快捷键）
- 域按钮随模式动态切换
- 阶段描述浮现面板（底部中央浮动）

## 文件清单

| 文件 | 变更 |
|------|------|
| `securityNodes.config.ts` | 全面重写：新增 tbox/fabric/digital_key_applicant，节点移入车内 |
| `demoScene.config.ts` | 新增 V2xAttackDefensePhase/DkAttackDefensePhase 定义和阶段数组 |
| `DemoModeManager.ts` | **新建** — 三模式管理器，自动轮播，相机焦点映射 |
| `DemoNodeFactory.ts` | 新增 createTboxNode/createFabricNode/createDigitalKeyApplicantNode |
| `CityRoadDemoSceneManager.ts` | 支持新 kind (tbox/fabric)，更新 getNodeScale/getNodeRoot |
| `flowRoutes.config.ts` | vehicle_ecu→vehicle_tbox, digital_key_server→digital_key_applicant |
| `TrustFlowAnimationManager.ts` | vehicle_ecu→vehicle_tbox 引用更新 |
| `BottomHudBar.vue` | **重写** — 新增模式选择器，攻击阶段红点，动态域按钮 |
| `ImmersiveLayout.vue` | **重写** — 集成 DemoModeManager，阶段描述浮现面板 |
| `DigitalTwinEngine.ts` | 集成 DemoModeManager |
