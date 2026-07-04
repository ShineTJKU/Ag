import * as THREE from 'three'
import { projectBranding } from '@/config/projectBranding.config'

export type SecurityNodeKind =
  | 'frontend'
  | 'cloud'
  | 'gateway'
  | 'tbox'         // TBOX 车载通信终端（物理信号生产者）
  | 'slot'
  | 'signal'       // Signal Broker（异步中枢）
  | 'fabric'       // Signal Fabric（逻辑神经网）
  | 'rsu'          // 路侧单元 RSU
  | 'peer_vehicle' // 对等车辆（V2X 车队成员，由 Tesla 模型克隆替代）
  | 'trust_pool'   // V2X 信任池（BFT 投票聚合器）
  | 'digital_key'  // 数字钥匙申请方（人物模型）
  | 'evidence'
  | 'merkle'
  | 'validator'

export interface SecurityNodeConfig {
  id: string
  label: string
  kind: SecurityNodeKind
  anchorName?: string
  fallbackPosition: THREE.Vector3
  vehicleRelativeOffset?: THREE.Vector3
  apiBinding?: string
  statusBinding?: string
  internalModules?: readonly string[]
  /** 仅在特定演示模式下显示（'ota' | 'v2x_ad' | 'dk_ad' | 'both'） */
  demoMode?: 'ota' | 'v2x_ad' | 'dk_ad' | 'both'
  /** 是否位于车内（车内节点会有不同的渲染策略） */
  inVehicle?: boolean
  /** 详细描述，用于阶段文字浮现解释 */
  description?: string
}

/**
 * 安全节点空间布局说明（基于 targetLength=10 的车辆，中心在原点）
 *
 * 车辆尺寸参考（归一化后）：
 *   - 长度：~10 单位（Z 轴，车头朝 +Z）
 *   - 宽度：~4 单位（X 轴）
 *   - 高度：~3.5 单位（Y 轴）
 *   - 车底贴地（Y≈0），车顶约 Y≈3.5
 *
 * 节点语义（用户明确定义）：
 *   TBOX    = 物理信号生产者（Producer）    → 车内
 *   Gateway = 可信执行边界（Trusted Boundary）→ 车内上方
 *   Broker  = 异步中枢（Asynchronous Hub）   → 车内
 *   Fabric  = 逻辑神经网（Logical Neural Network）→ 车内
 *
 * 布局策略（俯视图）：
 *
 *              [Cloud]       [Frontend]
 *         [-10,12,-10]   [-14,8,-6]
 *
 *   [RSU_1]                              [Evidence]
 *  [-9,4,10]   ←——V2X——→  [Gateway]     [12,9,-8]
 *                          [0,2.8,0]
 *   [RSU_2]      [DK申请人]  [Merkle]
 *  [9,4,10]    [-6,0,8]     [15,11,-4]
 *
 *   车内: [TBOX] [Broker] [Fabric] [SlotA] [SlotB]
 *         [0.8,1.4,2] [-0.8,2.2,0.5] [0.8,2.2,-0.5]
 *
 *   [PeerCar1] [PeerCar3] [PeerCar2] [Validator 1-4]
 *  [-10,0,16] [0,0,22]  [10,0,16]  (右后方扇形)
 */
export const SECURITY_NODES: readonly SecurityNodeConfig[] = [
  // ═══════════════════════════════════════════════════
  // 车内域（Vehicle Interior）— 车内节点，Y 在 1.0~3.5 之间
  // 车辆尺寸约 10×4×3.5，原点在车中心
  // ═══════════════════════════════════════════════════

  /**
   * Gateway — 可信执行边界（Trusted Boundary）
   * 悬于车顶上方（Y=6.0），作为核心安全枢纽。不放入车内，而是作为可视的"守护穹顶"
   */
  {
    id: 'vehicle_gateway',
    label: 'Security Gateway',
    kind: 'gateway',
    fallbackPosition: new THREE.Vector3(0, 6.0, 0),
    vehicleRelativeOffset: new THREE.Vector3(0, 6.0, 0),
    apiBinding: 'vehicle.gateway',
    statusBinding: 'gateway_policy',
    internalModules: [
      projectBranding.gatewayName,
      'AES-256-GCM Decrypt',
      'Auth Tag Verification',
      'OTA Policy Guard',
      'V2X Protocol Stack',
      'Evidence Agent'
    ],
    demoMode: 'both',
    inVehicle: false,
    description: '可信执行边界 — 悬于车顶上方，保障通信安全的网关，负责加解密与安全策略校验'
  },

  /**
   * TBOX — 物理信号生产者（Producer）
   * 前排驾驶舱位置，代表车载通信终端
   */
  {
    id: 'vehicle_tbox',
    label: 'TBOX',
    kind: 'tbox',
    fallbackPosition: new THREE.Vector3(0.8, 1.4, 2.0),
    vehicleRelativeOffset: new THREE.Vector3(0.8, 1.4, 2.0),
    apiBinding: 'vehicle.tbox',
    statusBinding: 'tbox_state',
    internalModules: [
      'CAN / LIN / Ethernet Bus',
      'GNSS Receiver',
      '5G Module',
      'Sensor Fusion'
    ],
    demoMode: 'both',
    inVehicle: true,
    description: '物理信号生产者 — 车载通信终端，负责传感器数据融合与 5G/GNSS 通信'
  },

  /**
   * Signal Broker — 异步中枢（Asynchronous Hub）
   * 车内左侧偏前，流量削峰与多播分发
   */
  {
    id: 'signal_broker',
    label: 'Signal Broker',
    kind: 'signal',
    fallbackPosition: new THREE.Vector3(-0.8, 2.2, 0.5),
    vehicleRelativeOffset: new THREE.Vector3(-0.8, 2.2, 0.5),
    apiBinding: 'signal.broker',
    statusBinding: 'signal_status',
    demoMode: 'both',
    inVehicle: true,
    description: '异步中枢 — 负责流量削峰与多播分发的消息中间件'
  },

  /**
   * Signal Fabric — 逻辑神经网（Logical Neural Network）
   * 车内右侧偏后，贯穿全链路的数据定义一致性保障
   */
  {
    id: 'signal_fabric',
    label: 'Signal Fabric',
    kind: 'fabric',
    fallbackPosition: new THREE.Vector3(0.8, 2.2, -0.5),
    vehicleRelativeOffset: new THREE.Vector3(0.8, 2.2, -0.5),
    apiBinding: 'signal.fabric',
    statusBinding: 'fabric_status',
    internalModules: [
      'DDS Data Bus',
      'SOME/IP Service Discovery',
      'Signal Registry',
      'Type-Safe Marshalling'
    ],
    demoMode: 'both',
    inVehicle: true,
    description: '逻辑神经网 — 贯穿全链路，保障数据定义一致性的信号注册与分发网络'
  },

  /**
   * Slot A — A/B 双槽位（活跃固件槽）
   */
  {
    id: 'slot_a_active',
    label: 'Slot A Active',
    kind: 'slot',
    fallbackPosition: new THREE.Vector3(-1.2, 1.2, 1.2),
    vehicleRelativeOffset: new THREE.Vector3(-1.2, 1.2, 1.2),
    apiBinding: 'vehicle.slot_a',
    statusBinding: 'slot_a_state',
    demoMode: 'ota',
    inVehicle: true,
    description: 'A/B 灰度部署 — 当前活跃固件槽位'
  },

  /**
   * Slot B — A/B 双槽位（目标烧录槽）
   */
  {
    id: 'slot_b_inactive',
    label: 'Slot B Target',
    kind: 'slot',
    fallbackPosition: new THREE.Vector3(-1.2, 1.2, -1.0),
    vehicleRelativeOffset: new THREE.Vector3(-1.2, 1.2, -1.0),
    apiBinding: 'vehicle.slot_b',
    statusBinding: 'slot_b_state',
    demoMode: 'ota',
    inVehicle: true,
    description: 'A/B 灰度部署 — OTA 目标烧录槽位'
  },

  // ═══════════════════════════════════════════════════
  // V2X / 路侧域 — 地面节点，在车外
  // ═══════════════════════════════════════════════════

  /**
   * RSU — 路侧单元（左前方道路边缘）
   * 代表路侧通信基础设施，C-V2X/DSRC 协议栈
   */
  {
    id: 'rsu_node_1',
    label: 'RSU 路侧单元',
    kind: 'rsu',
    fallbackPosition: new THREE.Vector3(-9, 4, 10),
    vehicleRelativeOffset: new THREE.Vector3(-9, 4, 10),
    apiBinding: 'rsu.node_1',
    statusBinding: 'rsu_1_status',
    internalModules: [
      'C-V2X / DSRC Stack',
      'WAVE 1609.2',
      'Geo-Networking',
      'Edge Computing Unit'
    ],
    demoMode: 'v2x_ad',
    description: '路侧通信基础设施 — V2X 信号中继与边缘计算单元'
  },

  /**
   * Peer Vehicle 1 — 左侧同行车辆（V2X 车队成员）
   * 使用 Tesla 模型克隆渲染，不使用程序化节点
   */
  {
    id: 'peer_vehicle_1',
    label: 'Peer Vehicle A',
    kind: 'peer_vehicle',
    fallbackPosition: new THREE.Vector3(-10, 0.5, 16),
    vehicleRelativeOffset: new THREE.Vector3(-10, 0.5, 16),
    apiBinding: 'v2x.peer_1',
    statusBinding: 'peer_1_online',
    demoMode: 'v2x_ad',
    description: 'V2X 车队成员 — 参与消息广播与 BFT 投票共识'
  },

  /**
   * Peer Vehicle 2 — 右侧同行车辆（V2X 车队成员）
   */
  {
    id: 'peer_vehicle_2',
    label: 'Peer Vehicle B',
    kind: 'peer_vehicle',
    fallbackPosition: new THREE.Vector3(10, 0.5, 16),
    vehicleRelativeOffset: new THREE.Vector3(10, 0.5, 16),
    apiBinding: 'v2x.peer_2',
    statusBinding: 'peer_2_online',
    demoMode: 'v2x_ad',
    description: 'V2X 车队成员 — 参与消息广播与 BFT 投票共识'
  },

  /**
   * V2X Trust Pool — V2X 信任池
   * 聚合 peer vehicle 投票，输出 ALLOW/CANDIDATE/DENY 决策
   * 位于 RSU 与 Gateway 之间，作为 BFT 共识中枢
   */
  {
    id: 'v2x_trust_pool',
    label: 'V2X Trust Pool',
    kind: 'trust_pool',
    fallbackPosition: new THREE.Vector3(0, 4.5, 13),
    vehicleRelativeOffset: new THREE.Vector3(0, 4.5, 13),
    apiBinding: 'v2x.trust_pool',
    statusBinding: 'trust_pool_state',
    internalModules: ['BFT Vote Aggregator', 'Candidate Pool', 'Trust Policy Engine'],
    demoMode: 'v2x_ad',
    description: 'V2X 信任池 — 聚合 peer vehicle 投票，输出 ALLOW/CANDIDATE/DENY 决策'
  },

  /**
   * Digital Key Applicant — 数字钥匙申请方（人物模型）
   * 站在车辆附近的人物，代表持有手机的车主申请数字钥匙
   */
  {
    id: 'digital_key_applicant',
    label: 'Digital Key Applicant',
    kind: 'digital_key',
    fallbackPosition: new THREE.Vector3(-6, 0, 8),
    vehicleRelativeOffset: new THREE.Vector3(-6, 0, 8),
    apiBinding: 'cloud.digital_key',
    statusBinding: 'dk_applicant_state',
    internalModules: [
      'ISO 18013-5 Digital ID',
      'BLE / NFC / UWB Stack',
      'Token Signing (Ed25519)'
    ],
    demoMode: 'dk_ad',
    description: '数字钥匙申请方 — 通过手机 BLE/UWB 向车辆申请数字钥匙授权'
  },

  // ═══════════════════════════════════════════════════
  // 云域（Cloud）
  // ═══════════════════════════════════════════════════
  {
    id: 'frontend_console',
    label: 'Frontend Console',
    kind: 'frontend',
    fallbackPosition: new THREE.Vector3(-14, 8, -6),
    vehicleRelativeOffset: new THREE.Vector3(-14, 8, -6),
    apiBinding: 'console.operation',
    statusBinding: 'console_online',
    demoMode: 'ota',
    description: '前端控制台 — 运维人员操作入口与审计追踪回显'
  },
  {
    id: 'cloud_service',
    label: 'Cloud Service',
    kind: 'cloud',
    fallbackPosition: new THREE.Vector3(-10, 12, -10),
    vehicleRelativeOffset: new THREE.Vector3(-10, 12, -10),
    apiBinding: 'cloud.service',
    statusBinding: 'cloud_state',
    internalModules: [
      projectBranding.cloudApiName,
      'OTA Service',
      'Key Grant Service',
      'MinIO Object Storage',
      'Cloud State Metadata DB',
      'Audit Service'
    ],
    demoMode: 'both',
    description: '云端服务 — OTA 固件包管理、密钥签发与审计日志存储'
  },
  // ═══════════════════════════════════════════════════
  // 区块链域（Blockchain）
  // 右后方弧形扇面，与 Cloud 域对称，距离 15~20 单位，高度 8~12
  // 包含：固件发布注册表、OTA 授权注册表、证据哈希链、Merkle Root、Besu 验证者
  // ═══════════════════════════════════════════════════

  /**
   * Firmware Release Registry — 固件发布注册表（链上可信发布根）
   * OTA 流程前半段即参与：releaseFirmware() 记录 manifestHash/packageHash/merkleRoot
   */
  {
    id: 'firmware_release_registry',
    label: 'Firmware Release Registry',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(11, 7, -6),
    vehicleRelativeOffset: new THREE.Vector3(11, 7, -6),
    apiBinding: 'chain.firmware_release_registry',
    statusBinding: 'release_registry_state',
    internalModules: [
      'releaseFirmware()',
      'attestInstall()',
      'revokeRelease()',
      'manifestHash / packageHash / merkleRoot'
    ],
    demoMode: 'ota',
    description: '固件发布注册表 — 链上可信发布根，OTA 前半段即参与，记录固件 hash 与发布者签名'
  },

  /**
   * OTA Access Grant Registry — OTA 授权注册表（链上安装授权根）
   * grantAccess() 为目标车辆授予 OTA 安装权限
   */
  {
    id: 'ota_access_grant_registry',
    label: 'OTA Access Grant Registry',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(13, 8, -10),
    vehicleRelativeOffset: new THREE.Vector3(13, 8, -10),
    apiBinding: 'chain.ota_access_grant_registry',
    statusBinding: 'grant_registry_state',
    internalModules: [
      'grantAccess()',
      'revokeGrant()',
      'grantId / vehicleId / validUntil / revoked'
    ],
    demoMode: 'ota',
    description: 'OTA 授权注册表 — 链上安装授权根，Gateway 安装前查链校验 grant 有效性'
  },

  {
    id: 'v2x_trust_registry',
    label: 'V2X Trust Registry',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(9, 7, 2),
    vehicleRelativeOffset: new THREE.Vector3(9, 7, 2),
    apiBinding: 'chain.v2x_trust_registry',
    statusBinding: 'v2x_trust_registry_state',
    internalModules: [
      'getEntity(entityId)',
      'registerEntity()',
      'updateReputation()',
      'revoked / reputation'
    ],
    demoMode: 'v2x_ad',
    description: 'V2X 信任注册表 — 链上保存可信 RSU/车辆实体、公钥、声誉与吊销状态'
  },
  {
    id: 'v2x_event_evidence_registry',
    label: 'V2X Event Evidence Registry',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(13, 8, 2),
    vehicleRelativeOffset: new THREE.Vector3(13, 8, 2),
    apiBinding: 'chain.v2x_event_evidence_registry',
    statusBinding: 'v2x_event_evidence_state',
    internalModules: [
      'recordEventEvidence()',
      'recordBftConfirmation()',
      'sourceCount / quorumThreshold',
      'voteResult / evidenceHash'
    ],
    demoMode: 'v2x_ad',
    description: 'V2X 事件证据注册表 — 将 BFT 投票结果、证据哈希与确认状态锚定到 Besu'
  },
  {
    id: 'digital_key_registry',
    label: 'Digital Key Registry',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(9, 7, -3),
    vehicleRelativeOffset: new THREE.Vector3(9, 7, -3),
    apiBinding: 'chain.digital_key_registry',
    statusBinding: 'digital_key_registry_state',
    internalModules: [
      'getKey(keyId)',
      'issueKey()',
      'revokeKey()',
      'validUntil / revoked'
    ],
    demoMode: 'dk_ad',
    description: '数字钥匙注册表 — 链上保存 keyId、车辆、授权人、公钥、有效期与吊销状态'
  },
  {
    id: 'digital_key_access_evidence_registry',
    label: 'Digital Key Access Evidence',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(13, 8, -3),
    vehicleRelativeOffset: new THREE.Vector3(13, 8, -3),
    apiBinding: 'chain.digital_key_access_evidence',
    statusBinding: 'digital_key_access_evidence_state',
    internalModules: [
      'recordAccessAttempt()',
      'recordUnlockSuccess()',
      'recordAccessDenied()',
      'challengeHash / evidenceHash'
    ],
    demoMode: 'dk_ad',
    description: '数字钥匙访问证据注册表 — 将解锁成功、拒绝原因与挑战哈希锚定到 Besu'
  },

  {
    id: 'evidence_hash_chain',
    label: 'Evidence Hash Chain',
    kind: 'evidence',
    fallbackPosition: new THREE.Vector3(12, 9, -8),
    vehicleRelativeOffset: new THREE.Vector3(12, 9, -8),
    apiBinding: 'evidence.hash_chain',
    statusBinding: 'hash_chain_valid',
    demoMode: 'ota',
    description: '证据哈希链 — OTA 升级全过程证据的链式哈希存储'
  },
  {
    id: 'merkle_root',
    label: 'Merkle Root',
    kind: 'merkle',
    fallbackPosition: new THREE.Vector3(15, 11, -4),
    vehicleRelativeOffset: new THREE.Vector3(15, 11, -4),
    apiBinding: 'evidence.merkle_root',
    statusBinding: 'merkle_root',
    demoMode: 'ota',
    description: 'Merkle 树根 — 证据批量聚合与完整性校验'
  },
  {
    id: 'besu_validator_1',
    label: projectBranding.validators[0],
    kind: 'validator',
    fallbackPosition: new THREE.Vector3(14, 8, 0),
    vehicleRelativeOffset: new THREE.Vector3(14, 8, 0),
    apiBinding: 'chain.validator_1',
    statusBinding: 'block_number',
    demoMode: 'both'
  },
  {
    id: 'besu_validator_2',
    label: projectBranding.validators[1],
    kind: 'validator',
    fallbackPosition: new THREE.Vector3(16, 10, -6),
    vehicleRelativeOffset: new THREE.Vector3(16, 10, -6),
    apiBinding: 'chain.validator_2',
    statusBinding: 'tx_hash',
    demoMode: 'both'
  },
  {
    id: 'besu_validator_3',
    label: projectBranding.validators[2],
    kind: 'validator',
    fallbackPosition: new THREE.Vector3(14, 9, -12),
    vehicleRelativeOffset: new THREE.Vector3(14, 9, -12),
    apiBinding: 'chain.validator_3',
    statusBinding: 'anchor_status',
    demoMode: 'both'
  },
  {
    id: 'besu_validator_4',
    label: projectBranding.validators[3],
    kind: 'validator',
    fallbackPosition: new THREE.Vector3(10, 11, -14),
    vehicleRelativeOffset: new THREE.Vector3(10, 11, -14),
    apiBinding: 'chain.validator_4',
    statusBinding: 'hash_chain_valid',
    demoMode: 'both'
  }
] as const

// 阶段标签浮在 Gateway 节点上方
export const TRUST_STAGE_LABEL_OFFSET = new THREE.Vector3(0, 16, 0)
