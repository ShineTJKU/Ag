import * as THREE from 'three'

export const CITY_ROAD_MODEL_URL = '/models/city-road/city_road_aegisdrive.glb'

export const DEMO_SCENE_CONFIG = {
  environmentRootName: 'cityRoadDemoRoot',
  vehicleDisplayOffset: new THREE.Vector3(0, 0.48, 0),
  estimatedSingleLaneWidth: 3.4,
  targetVehicleLaneWidthRatio: 0.43,
  vehicleLaneFitScaleRange: [0.3, 0.72] as const,
  vehicleDecisionHeight: 1.35,
  nodeColor: 0x59d9f6,
  nodeColorDim: 0x14394a,
  flowColor: 0x5fd8f4,
  roadShadowOpacity: 0.22,
  labelScale: 2.2,
  pulseSpeed: 1.8
} as const

export const DEMO_ANCHOR_NAMES = {
  vehicle: 'VehiclePlacementAnchor',
  rsu: ['RSU_Anchor_01', 'RSU_Anchor_02', 'RSU_Anchor_03'],
  v2xVehicles: [
    'V2XVehicleAnchor_02',
    'V2XVehicleAnchor_03',
    'V2XVehicleAnchor_04',
    'V2XVehicleAnchor_05'
  ]
} as const

/**
 * TrustFlow OTA 安全升级流程阶段定义
 *
 * 流程说明：
 * ┌──────────────────────────────────────────────────────────────────────┐
 * │  OTA 安全升级流水线（主流程，19 个阶段循环）                            │
 * │                                                                      │
 * │  IDLE → 固件包准备 → 固件发布上链 → 授权上链 → 发布确认                │
 * │       → Manifest 下载 → Gateway 查链(Release) → Gateway 比对哈希      │
 * │       → Gateway 查链(Grant) → Gateway 校验授权 → 密钥下发解密         │
 * │       → A/B 槽位烧录 → 启动激活验证 → 安装报告远程证明                │
 * │       → 证据哈希链 → Merkle 聚合 → Besu 锚定 → 审计追踪 → 完成       │
 * └──────────────────────────────────────────────────────────────────────┘
 *
 * V2X 说明：
 *   V2X 传输演示在 V2X 攻防模式中独立展示，OTA 主线不再经过 V2X 传输通道。
 *
 * 数字钥匙说明：
 *   Digital Key 演示是独立的场景（通过底部 HUD 切换），
 *   涉及手机请求 → 车内 Nonce/签名校验 → 云端授权状态检查 → 授权/拒绝回传。
 */
export type TrustFlowPhase =
  | 'IDLE'
  | 'RELEASE_PACKAGE_PREP'
  | 'FIRMWARE_RELEASE_ONCHAIN'
  | 'OTA_ACCESS_GRANT_ONCHAIN'
  | 'RELEASE_PUBLISH_CONFIRMED'
  | 'MANIFEST_CHUNKS_DOWNLOAD'
  | 'GATEWAY_CHAIN_RELEASE_QUERY'
  | 'GATEWAY_RELEASE_HASH_VERIFY'
  | 'GATEWAY_GRANT_QUERY'
  | 'GATEWAY_GRANT_VERIFY'
  | 'KEY_GRANT_DECRYPT_VERIFY'
  | 'AB_SLOT_STAGE'
  | 'BOOT_ACTIVATE_VERIFY'
  | 'INSTALL_REPORT_ATTESTATION'
  | 'EVIDENCE_HASH_CHAIN'
  | 'MERKLE_ROOT_BUILD'
  | 'BESU_ANCHOR'
  | 'AUDIT_TRACE'
  | 'COMPLETE'

export interface TrustFlowPhaseDefinition {
  phase: TrustFlowPhase
  durationMs: number
  message: string
  /** 阶段所属域（用于底部 HUD 高亮对应域按钮） */
  domain: 'vehicle' | 'cloud' | 'blockchain' | 'idle'
  /** 阶段详细解释文字（用于 3D 场景浮现） */
  description?: string
}

export const TRUST_FLOW_PHASES: readonly TrustFlowPhaseDefinition[] = [
  { phase: 'IDLE',                          durationMs: 3000,  message: 'AegisDrive TrustFlow Ready',          domain: 'idle',       description: '系统就绪，等待启动 OTA 安全升级流程' },
  // ── 阶段 1-4：云端准备 + 区块链可信发布根 ──
  { phase: 'RELEASE_PACKAGE_PREP',          durationMs: 3500,  message: 'OTA 固件包准备',                       domain: 'cloud',      description: 'Cloud OTA Service 对固件包计算 hash、生成 AES-256-GCM 加密包与 manifest，上传至 MinIO' },
  { phase: 'FIRMWARE_RELEASE_ONCHAIN',      durationMs: 4000,  message: '固件发布上链 — Release On-chain Sync',  domain: 'blockchain', description: 'Cloud 调用 FirmwareReleaseRegistry.releaseFirmware()，Registry 写入 firmwareId/manifestHash/packageHash/merkleRoot，并同步进入 Besu QBFT 共识' },
  { phase: 'OTA_ACCESS_GRANT_ONCHAIN',      durationMs: 3500,  message: '车辆 OTA 授权上链 — Grant On-chain Sync', domain: 'blockchain', description: 'Cloud 调用 OtaAccessGrantRegistry.grantAccess()，为目标车辆授予 OTA 访问权限，Grant Registry 写入 grantId/vehicleId/validUntil/revoked=false，并进入 Besu 共识' },
  { phase: 'RELEASE_PUBLISH_CONFIRMED',     durationMs: 3000,  message: '发布确认 — 状态进入 published',         domain: 'cloud',      description: 'Besu 验证者返回 tx_hash/block_number，Cloud 获得链上确认回执，固件状态从 draft 进入 published/anchored 可安装状态' },
  // ── 阶段 5：下载 ──
  { phase: 'MANIFEST_CHUNKS_DOWNLOAD',      durationMs: 3000,  message: 'Manifest 分块下载',                    domain: 'cloud',      description: 'Gateway 请求 manifest 和 chunks，Cloud 返回分块固件与校验和 — Gateway 不盲目信任下载内容，后续查链校验' },
  // ── 阶段 6-9：Gateway 查链校验（4 个核心动作） ──
  { phase: 'GATEWAY_CHAIN_RELEASE_QUERY',   durationMs: 3000,  message: 'Gateway 查询链上固件发布',              domain: 'blockchain', description: 'Gateway 沿同一条链上查询通路请求 FirmwareReleaseRegistry.getRelease()，获取 packageHash/manifestHash/merkleRoot/publisherId/revoked' },
  { phase: 'GATEWAY_RELEASE_HASH_VERIFY',   durationMs: 3500,  message: 'Gateway 比对链上固件哈希',              domain: 'blockchain', description: 'Firmware Release Registry 沿查询通路回传链上记录，Gateway 比对下载内容：manifestHash/packageHash/merkleRoot 三项一致后放行' },
  { phase: 'GATEWAY_GRANT_QUERY',           durationMs: 3000,  message: 'Gateway 查询链上安装授权',              domain: 'blockchain', description: 'Gateway 沿同一条授权查询通路请求 OtaAccessGrantRegistry.getGrant()，获取 vehicleId/firmwareId/validUntil/revoked' },
  { phase: 'GATEWAY_GRANT_VERIFY',          durationMs: 3000,  message: 'Gateway 校验安装授权有效性',            domain: 'blockchain', description: 'OTA Access Grant Registry 沿查询通路回传授权记录，Gateway 校验 vehicleId、firmwareId、validUntil、revoked=false' },
  // ── 阶段 10：密钥与解密（链上校验通过后才进入） ──
  { phase: 'KEY_GRANT_DECRYPT_VERIFY',      durationMs: 3500,  message: '密钥授权与 AES-GCM 解密验证',           domain: 'cloud',      description: '链上 release/grant 校验通过后，Cloud 向 Gateway 下发密钥授权材料，Gateway 执行 AES-256-GCM 解密与 Auth Tag 验证 — 不展示 raw key' },
  // ── 阶段 11-13：车内安装闭环 ──
  { phase: 'AB_SLOT_STAGE',                 durationMs: 3500,  message: 'A/B 双槽位灰度部署',                    domain: 'vehicle',    description: '固件写入 inactive Slot B，Slot A 保持当前版本和回滚能力，ECU 执行 staging' },
  { phase: 'BOOT_ACTIVATE_VERIFY',          durationMs: 3500,  message: '启动激活验证',                         domain: 'vehicle',    description: '车辆从 Slot B 引导启动，ECU 健康检查与版本签名验证通过则激活 Slot B，失败则回滚 Slot A' },
  { phase: 'INSTALL_REPORT_ATTESTATION',    durationMs: 3500,  message: '安装报告与远程证明',                   domain: 'vehicle',    description: '生成 install report/attestation（vehicleId/firmwareId/installedVersion/packageHash/result），回传 Cloud' },
  // ── 阶段 14-18：证据上链与审计 ──
  { phase: 'EVIDENCE_HASH_CHAIN',           durationMs: 3500,  message: '证据哈希链构建',                        domain: 'blockchain', description: 'Gateway/Evidence Agent 生成证据事件，写入证据哈希链 — 只上链摘要，不上链敏感原始数据' },
  { phase: 'MERKLE_ROOT_BUILD',             durationMs: 3500,  message: 'Merkle 树根聚合',                      domain: 'blockchain', description: '多条证据哈希链聚合为 Merkle Root，支持批量完整性校验' },
  { phase: 'BESU_ANCHOR',                   durationMs: 4000,  message: 'Hyperledger Besu 联盟链锚定',            domain: 'blockchain', description: 'Merkle Root 经 QBFT 共识锚定至 Besu 联盟链，返回 tx_hash/block_number' },
  { phase: 'AUDIT_TRACE',                   durationMs: 3000,  message: '审计追踪回传',                          domain: 'blockchain', description: '链上确认和安装报告回传 Frontend Console，运维人员可追溯完整审计链：Release Registered → Grant Issued → Package Verified → Installed → Evidence Anchored' },
  { phase: 'COMPLETE',                      durationMs: 3500,  message: 'OTA TrustFlow 完成 — 安全升级已验证',     domain: 'idle',       description: 'OTA 安全升级全流程完成：Release on-chain verified, Grant valid, Package verified, Slot B active, Evidence anchored, Audit trace available' },
] as const

/**
 * ═══════════════════════════════════════════════════
 * V2X 攻防演示流程阶段定义
 *
 * 基于 trust_policy.py + candidate_pool.py 的 BFT 投票机制
 * 正常流程：V2X 事件 → BFT 投票 → 法定人数达成 → ALLOW
 * 攻击流程：伪造消息/未授权来源/Sybil → DENY/CANDIDATE
 * ═══════════════════════════════════════════════════
 */
export type V2xAttackDefensePhase =
  | 'V2X_AD_IDLE'
  | 'V2X_AD_NORMAL_BROADCAST'      // V2X 消息正常广播
  | 'V2X_AD_BFT_VOTE'              // BFT 投票确认中
  | 'V2X_AD_QUORUM_REACHED'        // 法定人数达成 → ALLOW
  | 'V2X_AD_ATTACK_FORGE'          // 攻击：伪造 V2X 消息注入
  | 'V2X_AD_DEFENSE_UNTRUSTED'     // 防御：来源不可信 → DENY
  | 'V2X_AD_ATTACK_VALID_MALICIOUS' // 攻击：合法身份车辆恶意上报
  | 'V2X_AD_DEFENSE_CONFLICT_DENY' // 防御：BFT/一致性冲突 → DENY
  | 'V2X_AD_ATTACK_SYBIL'          // 攻击：Sybil 女巫攻击
  | 'V2X_AD_DEFENSE_CANDIDATE'     // 防御：票数不足 → CANDIDATE 等待
  | 'V2X_AD_COMPLETE'

export interface V2xAttackDefensePhaseDefinition {
  phase: V2xAttackDefensePhase
  durationMs: number
  message: string
  /** 是否为攻击阶段（用于红色警告视觉） */
  isAttackPhase: boolean
  /** 阶段所属域 */
  domain: 'v2x' | 'vehicle' | 'idle'
  /** 详细解释文字 */
  description: string
}

export const V2X_ATTACK_DEFENSE_PHASES: readonly V2xAttackDefensePhaseDefinition[] = [
  { phase: 'V2X_AD_IDLE',               durationMs: 2500, message: 'V2X 攻防演示就绪',                  isAttackPhase: false, domain: 'idle',    description: 'V2X 安全演示就绪：将展示链上实体信任、CandidatePool 投票、Cloud API 状态留存与 Besu 证据锚定闭环' },
  { phase: 'V2X_AD_NORMAL_BROADCAST',    durationMs: 3500, message: 'RSU 事件 + 链上信任查询',          isAttackPhase: false, domain: 'v2x',    description: 'RSU 上报安全事件后，Trust Pool 查询 V2XTrustRegistry.getEntity()，校验公钥、reputation 与 revoked 状态' },
  { phase: 'V2X_AD_BFT_VOTE',           durationMs: 4000, message: 'CandidatePool 投票同步 Cloud',      isAttackPhase: false, domain: 'v2x',    description: '3 辆邻近车辆提交独立 source_id，CandidatePool 聚合同一 event_id，并将候选投票状态同步到 Cloud API 内部状态与审计' },
  { phase: 'V2X_AD_QUORUM_REACHED',     durationMs: 3500, message: '✓ BFT 结果上链 — ALLOW',           isAttackPhase: false, domain: 'v2x',    description: '达到 quorum=3 后，Trust Pool 向主车网关输出 ALLOW，并调用 V2XEventEvidenceRegistry.recordBftConfirmation() 锚定证据' },
  { phase: 'V2X_AD_ATTACK_FORGE',       durationMs: 3500, message: '⚠ 未授权 V2X 注入 + 查链',          isAttackPhase: true,  domain: 'v2x',    description: '攻击源注入伪造事件，Trust Pool 查询链上 V2XTrustRegistry 后发现实体未授权/已吊销，主车只触发红色护盾告警' },
  { phase: 'V2X_AD_DEFENSE_UNTRUSTED',  durationMs: 4000, message: '✗ DENY + 证据锚定',                isAttackPhase: false, domain: 'v2x',    description: 'trust_policy 在进入候选池前返回 DENY，同时将拒绝原因同步到 Cloud API 审计，并向 V2XEventEvidenceRegistry 锚定攻击证据' },
  { phase: 'V2X_AD_ATTACK_VALID_MALICIOUS', durationMs: 3500, message: '⚠ 合法身份车辆恶意上报',        isAttackPhase: true,  domain: 'v2x',    description: '攻击车辆链上身份、公钥和签名均合法，但上报虚假危险事件；Trust Pool 不能仅凭身份放行，必须进入 CandidatePool 做事件一致性校验' },
  { phase: 'V2X_AD_DEFENSE_CONFLICT_DENY', durationMs: 4000, message: '✗ BFT 冲突检测 — DENY + 上链',  isAttackPhase: false, domain: 'v2x',    description: '邻近车辆对同一 event_id 的观测不一致，CandidatePool 未达可信 quorum，Gateway 拒绝动作，Cloud API 审计并向 V2XEventEvidenceRegistry 锚定冲突证据' },
  { phase: 'V2X_AD_ATTACK_SYBIL',       durationMs: 3500, message: '⚠ Sybil 多身份投票 + 云端审计',      isAttackPhase: true,  domain: 'v2x',    description: '攻击者伪造多个 source_id 操纵投票，Sybil 攻击车辆变红；CandidatePool 将异常来源集合同步给 Cloud API 审计' },
  { phase: 'V2X_AD_DEFENSE_CANDIDATE',  durationMs: 4000, message: '✗ CANDIDATE + 链上留痕',           isAttackPhase: false, domain: 'v2x',    description: '可信独立来源未达 quorum=3，事件保持 CANDIDATE，不触发车辆动作，并把候选状态锚定到 V2XEventEvidenceRegistry' },
  { phase: 'V2X_AD_COMPLETE',           durationMs: 3000, message: 'V2X 攻防演示完成',                   isAttackPhase: false, domain: 'idle',   description: 'V2X 演示完成：正常事件完成链上信任校验、Cloud API 状态留存与 Besu 证据锚定，攻击事件被拒绝或降级' },
] as const

/**
 * ═══════════════════════════════════════════════════
 * 数字钥匙攻防演示流程阶段定义
 *
 * 基于 access_policy.py + nonce_store.py + signature_verifier.py 的防御机制
 * 正常流程：请求 → Nonce 检查 → 签名验证 → 授权检查 → ALLOW
 * 攻击流程：重放/伪造签名/已吊销 → DENY
 * ═══════════════════════════════════════════════════
 */
export type DkAttackDefensePhase =
  | 'DK_AD_IDLE'
  | 'DK_AD_NORMAL_REQUEST'         // 正常密钥请求
  | 'DK_AD_NONCE_CHECK'            // Nonce 防重放检查
  | 'DK_AD_SIGNATURE_VERIFY'       // 签名验证
  | 'DK_AD_GRANT_CHECK'            // 授权状态检查
  | 'DK_AD_AUTHORIZED'             // 授权成功
  | 'DK_AD_ATTACK_REPLAY'          // 攻击：重放攻击
  | 'DK_AD_DEFENSE_REPLAY_DENY'    // 防御：Nonce 重复 → DENY
  | 'DK_AD_ATTACK_FORGE_SIG'       // 攻击：伪造签名
  | 'DK_AD_DEFENSE_INVALID_SIG'    // 防御：签名无效 → DENY
  | 'DK_AD_ATTACK_REVOKED'         // 攻击：使用已吊销密钥
  | 'DK_AD_DEFENSE_REVOKED_DENY'   // 防御：密钥已吊销 → DENY
  | 'DK_AD_COMPLETE'

export interface DkAttackDefensePhaseDefinition {
  phase: DkAttackDefensePhase
  durationMs: number
  message: string
  /** 是否为攻击阶段 */
  isAttackPhase: boolean
  /** 阶段所属域 */
  domain: 'vehicle' | 'v2x' | 'cloud' | 'idle'
  /** 详细解释文字 */
  description: string
}

export const DK_ATTACK_DEFENSE_PHASES: readonly DkAttackDefensePhaseDefinition[] = [
  { phase: 'DK_AD_IDLE',               durationMs: 2500, message: '数字钥匙攻防演示就绪',                isAttackPhase: false, domain: 'idle',    description: '数字钥匙安全演示就绪：将展示手机请求、Cloud API nonce 防重放、DigitalKeyRegistry 查链与访问证据锚定' },
  { phase: 'DK_AD_NORMAL_REQUEST',      durationMs: 3000, message: '手机端发起数字钥匙请求',              isAttackPhase: false, domain: 'vehicle', description: '车主手机通过 BLE/UWB 向车辆 TBOX 发起数字钥匙解锁请求，TBOX 作为物理接入点接收请求' },
  { phase: 'DK_AD_NONCE_CHECK',        durationMs: 3000, message: 'Nonce 云端防重放检查',               isAttackPhase: false, domain: 'vehicle', description: 'TBOX 将请求送入 Gateway 安全边界，Gateway 通过 Cloud API 校验 nonce 使用状态，确认随机数未被重复使用' },
  { phase: 'DK_AD_SIGNATURE_VERIFY',    durationMs: 3500, message: '签名验证 + 链上公钥查询',            isAttackPhase: false, domain: 'vehicle', description: 'Gateway 使用请求签名并查询 DigitalKeyRegistry.getKey() 的链上公钥/有效期，确认请求来源真实性' },
  { phase: 'DK_AD_GRANT_CHECK',        durationMs: 3000, message: 'Cloud 查询 DigitalKeyRegistry',       isAttackPhase: false, domain: 'cloud',   description: 'Gateway 向 Cloud 查询授权状态，Cloud 读取 DigitalKeyRegistry 的 revoked/validUntil/permission 后返回授权结果' },
  { phase: 'DK_AD_AUTHORIZED',         durationMs: 3500, message: '✓ ALLOW + 访问证据上链',             isAttackPhase: false, domain: 'vehicle', description: '所有安全校验通过，Gateway 解锁车辆，同时同步 Cloud API 审计并调用 DigitalKeyAccessEvidenceRegistry.recordUnlockSuccess()' },
  { phase: 'DK_AD_ATTACK_REPLAY',      durationMs: 3000, message: '⚠ 攻击：重放攻击',                   isAttackPhase: true,  domain: 'vehicle', description: '攻击者截获先前合法请求，尝试重复发送同一请求以获取未授权访问' },
  { phase: 'DK_AD_DEFENSE_REPLAY_DENY', durationMs: 3500, message: '✗ 重复 Nonce — DENY + 留痕',       isAttackPhase: false, domain: 'vehicle', description: 'Cloud API 判定 nonce 已使用，Gateway 拒绝请求，并向 DigitalKeyAccessEvidenceRegistry.recordAccessDenied() 锚定证据' },
  { phase: 'DK_AD_ATTACK_FORGE_SIG',   durationMs: 3000, message: '⚠ 攻击：伪造 Ed25519 签名',          isAttackPhase: true,  domain: 'vehicle', description: '攻击者尝试伪造数字钥匙的 Ed25519 签名，冒充合法授权方' },
  { phase: 'DK_AD_DEFENSE_INVALID_SIG', durationMs: 3500, message: '✗ 签名无效 — DENY + 上链',          isAttackPhase: false, domain: 'vehicle', description: 'signature_verifier 验证失败，签名与链上公钥不匹配，拒绝请求并锚定拒绝证据' },
  { phase: 'DK_AD_ATTACK_REVOKED',     durationMs: 3000, message: '⚠ 已吊销密钥尝试 + 查链',             isAttackPhase: true,  domain: 'cloud',   description: '攻击者使用已吊销数字钥匙尝试解锁，Cloud 查询 DigitalKeyRegistry 发现 revoked=true' },
  { phase: 'DK_AD_DEFENSE_REVOKED_DENY', durationMs: 3500, message: '✗ 密钥已吊销 — DENY + 上链',       isAttackPhase: false, domain: 'cloud',   description: 'access_policy 检测到链上 revoked=true，拒绝访问并向 DigitalKeyAccessEvidenceRegistry 记录拒绝原因' },
  { phase: 'DK_AD_COMPLETE',           durationMs: 3000, message: '数字钥匙攻防演示完成',                 isAttackPhase: false, domain: 'idle',    description: '数字钥匙演示完成：请求经过 Cloud API nonce 防重放、防伪签名、链上授权状态和访问证据锚定，攻击被多层防御拦截' },
] as const

export const DEMO_NODE_POSITIONS = {
  cloud: new THREE.Vector3(-12, 7.8, -18),
  rsu: [
    new THREE.Vector3(-11.4, 1.8, -12),
    new THREE.Vector3(11.4, 1.8, -1.5),
    new THREE.Vector3(-11.4, 1.8, 11)
  ],
  gateway: new THREE.Vector3(0, 2.15, 0.75),
  evidence: new THREE.Vector3(8.9, 1.8, 8.4),
  blockchain: [
    new THREE.Vector3(12, 2.2, -16),
    new THREE.Vector3(13.4, 2.8, -14.4),
    new THREE.Vector3(14.8, 2.2, -12.8),
    new THREE.Vector3(16.2, 2.8, -11.2)
  ],
  label: {
    cloud: new THREE.Vector3(0, 1.4, 0),
    rsu: new THREE.Vector3(0, 0.9, 0),
    gateway: new THREE.Vector3(0, 0.95, 0),
    evidence: new THREE.Vector3(0, 0.8, 0),
    blockchain: new THREE.Vector3(0, 1.1, 0)
  },
  trustLabel: new THREE.Vector3(0, 5.8, 0)
} as const
