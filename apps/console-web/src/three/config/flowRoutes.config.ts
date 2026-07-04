import * as THREE from 'three'
import type { TrustFlowPhase } from './demoScene.config'

export interface FlowRouteConfig {
  id: string
  phase: TrustFlowPhase
  fromNodeId: string
  toNodeId: string
  midOffset: THREE.Vector3
  color?: number
  radius?: number
}

export const FLOW_SEMANTIC_COLORS = {
  data: 0x5fd8f4,
  chain: 0xb488ff,
  key: 0xffcc4d,
  install: 0xff9944,
  evidence: 0x23f7a2,
  attack: 0xff2d2d,
  deny: 0xff4f6d,
  candidate: 0xffaa00,
  allow: 0x00ff88,
  v2x: 0x44e4ff
} as const

/**
 * OTA TrustFlow 流光通道配置
 *
 * V2X 说明：
 *   OTA 主线不再经过 V2X 传输通道。V2X 传输在 V2X 攻防模式中独立演示。
 *
 * 坐标系：车辆在原点，节点距离 6~20 单位
 * midOffset 在 3~6 单位确保弧线可见
 */
export const FLOW_ROUTES: readonly FlowRouteConfig[] = [
  // ─────────────────────────────────────────────────
  // 阶段 1: RELEASE_PACKAGE_PREP — Console → Cloud（OTA 固件包准备）
  // ─────────────────────────────────────────────────
  {
    id: 'console-to-cloud-release-prep',
    phase: 'RELEASE_PACKAGE_PREP',
    fromNodeId: 'frontend_console',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-2, 4, -2),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.06
  },

  // ─────────────────────────────────────────────────
  // 阶段 2: FIRMWARE_RELEASE_ONCHAIN — Cloud → Firmware Release Registry（固件发布上链）
  // ─────────────────────────────────────────────────
  {
    id: 'cloud-to-firmware-registry',
    phase: 'FIRMWARE_RELEASE_ONCHAIN',
    fromNodeId: 'cloud_service',
    toNodeId: 'firmware_release_registry',
    midOffset: new THREE.Vector3(0, 6, -4),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.055
  },
  {
    id: 'firmware-registry-to-validator-sync',
    phase: 'FIRMWARE_RELEASE_ONCHAIN',
    fromNodeId: 'firmware_release_registry',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(1, 3, 2),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.038
  },

  // ─────────────────────────────────────────────────
  // 阶段 3: OTA_ACCESS_GRANT_ONCHAIN — Cloud → OTA Access Grant Registry（授权上链）
  // ─────────────────────────────────────────────────
  {
    id: 'cloud-to-grant-registry',
    phase: 'OTA_ACCESS_GRANT_ONCHAIN',
    fromNodeId: 'cloud_service',
    toNodeId: 'ota_access_grant_registry',
    midOffset: new THREE.Vector3(1, 7, -5),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.055
  },
  {
    id: 'grant-registry-to-validator-sync',
    phase: 'OTA_ACCESS_GRANT_ONCHAIN',
    fromNodeId: 'ota_access_grant_registry',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(1, 3, -1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.038
  },

  // ─────────────────────────────────────────────────
  // 阶段 4: RELEASE_PUBLISH_CONFIRMED — Besu → Cloud（链上确认回传）
  // ─────────────────────────────────────────────────
  {
    id: 'besu-to-cloud-publish-confirmed',
    phase: 'RELEASE_PUBLISH_CONFIRMED',
    fromNodeId: 'besu_validator_1',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-2, 8, -6),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 5: MANIFEST_CHUNKS_DOWNLOAD — Cloud → Gateway（分块下载）
  // ─────────────────────────────────────────────────
  {
    id: 'cloud-to-gateway-manifest-download',
    phase: 'MANIFEST_CHUNKS_DOWNLOAD',
    fromNodeId: 'cloud_service',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.055
  },

  // ─────────────────────────────────────────────────
  // 阶段 6: GATEWAY_CHAIN_RELEASE_QUERY — Gateway → Firmware Release Registry（查询链上固件发布）
  // ─────────────────────────────────────────────────
  {
    id: 'gateway-to-firmware-registry-query',
    phase: 'GATEWAY_CHAIN_RELEASE_QUERY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'firmware_release_registry',
    midOffset: new THREE.Vector3(4, 5, -3),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 7: GATEWAY_RELEASE_HASH_VERIFY — Gateway 内部比对（复用 Gateway→Registry 通路，方向反转）
  // ─────────────────────────────────────────────────
  {
    id: 'firmware-registry-to-gateway-hash-verify',
    phase: 'GATEWAY_RELEASE_HASH_VERIFY',
    fromNodeId: 'firmware_release_registry',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(3, 4, -2),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 8: GATEWAY_GRANT_QUERY — Gateway → OTA Access Grant Registry（查询链上授权）
  // ─────────────────────────────────────────────────
  {
    id: 'gateway-to-grant-registry-query',
    phase: 'GATEWAY_GRANT_QUERY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'ota_access_grant_registry',
    midOffset: new THREE.Vector3(5, 5, -4),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 9: GATEWAY_GRANT_VERIFY — Grant Registry → Gateway（返回授权记录，方向反转）
  // ─────────────────────────────────────────────────
  {
    id: 'grant-registry-to-gateway-verify',
    phase: 'GATEWAY_GRANT_VERIFY',
    fromNodeId: 'ota_access_grant_registry',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(4, 4, -3),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 10: KEY_GRANT_DECRYPT_VERIFY — Cloud → Gateway（密钥授权材料下发，链上校验通过后）
  // ─────────────────────────────────────────────────
  {
    id: 'gateway-cloud-key-grant',
    phase: 'KEY_GRANT_DECRYPT_VERIFY',
    fromNodeId: 'cloud_service',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.key,
    radius: 0.055
  },

  // ─────────────────────────────────────────────────
  // 阶段 11: AB_SLOT_STAGE — Gateway → Slot B（槽位写入）
  // ─────────────────────────────────────────────────
  {
    id: 'gateway-to-slot-b',
    phase: 'AB_SLOT_STAGE',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'slot_b_inactive',
    midOffset: new THREE.Vector3(-1.5, 2, -1),
    color: FLOW_SEMANTIC_COLORS.install,
    radius: 0.045
  },
  {
    id: 'slot-b-to-ecu-verify',
    phase: 'AB_SLOT_STAGE',
    fromNodeId: 'slot_b_inactive',
    toNodeId: 'vehicle_tbox',
    midOffset: new THREE.Vector3(0.5, 1.5, 1),
    color: FLOW_SEMANTIC_COLORS.install,
    radius: 0.038
  },

  // ─────────────────────────────────────────────────
  // 阶段 12: BOOT_ACTIVATE_VERIFY — Slot B → Gateway（启动验证）
  // ─────────────────────────────────────────────────
  {
    id: 'slot-b-to-gateway-boot-activate',
    phase: 'BOOT_ACTIVATE_VERIFY',
    fromNodeId: 'slot_b_inactive',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(-1, 2, 0),
    color: FLOW_SEMANTIC_COLORS.install,
    radius: 0.042
  },
  {
    id: 'gateway-to-ecu-boot-health',
    phase: 'BOOT_ACTIVATE_VERIFY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'vehicle_tbox',
    midOffset: new THREE.Vector3(1, 2, 1),
    color: FLOW_SEMANTIC_COLORS.install,
    radius: 0.038
  },

  // ─────────────────────────────────────────────────
  // 阶段 13: INSTALL_REPORT_ATTESTATION — TBOX → Cloud（安装报告上报，单条）
  // ─────────────────────────────────────────────────
  {
    id: 'tbox-to-cloud-install-report',
    phase: 'INSTALL_REPORT_ATTESTATION',
    fromNodeId: 'vehicle_tbox',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-3, 5, 3),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.045
  },

  // ─────────────────────────────────────────────────
  // 阶段 14: EVIDENCE_HASH_CHAIN — Gateway → Evidence Hash Chain（证据上链）
  // ─────────────────────────────────────────────────
  {
    id: 'gateway-to-evidence',
    phase: 'EVIDENCE_HASH_CHAIN',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'evidence_hash_chain',
    midOffset: new THREE.Vector3(5, 5, -2),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.055
  },

  // ─────────────────────────────────────────────────
  // 阶段 15: MERKLE_ROOT_BUILD — Evidence → Merkle Root
  // ─────────────────────────────────────────────────
  {
    id: 'evidence-to-merkle',
    phase: 'MERKLE_ROOT_BUILD',
    fromNodeId: 'evidence_hash_chain',
    toNodeId: 'merkle_root',
    midOffset: new THREE.Vector3(2, 4, 1),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.05
  },

  // ─────────────────────────────────────────────────
  // 阶段 16: BESU_ANCHOR — Merkle → 各验证者
  // ─────────────────────────────────────────────────
  {
    id: 'merkle-to-validator-1',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'merkle_root',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(0, 3, 3),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.04
  },
  {
    id: 'merkle-to-validator-2',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'merkle_root',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(2, 3, 1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.04
  },
  {
    id: 'merkle-to-validator-3',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'merkle_root',
    toNodeId: 'besu_validator_3',
    midOffset: new THREE.Vector3(0, 3, -2),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.04
  },
  {
    id: 'merkle-to-validator-4',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'merkle_root',
    toNodeId: 'besu_validator_4',
    midOffset: new THREE.Vector3(-2, 3, -1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.04
  },

  // ─────────────────────────────────────────────────
  // 阶段 17: AUDIT_TRACE — Validator → Frontend Console（审计回传）
  // ─────────────────────────────────────────────────
  {
    id: 'chain-to-console-status',
    phase: 'AUDIT_TRACE',
    fromNodeId: 'besu_validator_2',
    toNodeId: 'frontend_console',
    midOffset: new THREE.Vector3(-8, 6, 2),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.05
  }
] as const

/**
 * Besu 验证者间 QBFT 共识链接（BESU_ANCHOR 阶段常驻显示）
 */
export const BESU_VALIDATOR_LINKS: readonly FlowRouteConfig[] = [
  {
    id: 'validator-1-2-qbft-link',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'besu_validator_1',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(0, 2, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.025
  },
  {
    id: 'validator-2-3-qbft-link',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'besu_validator_2',
    toNodeId: 'besu_validator_3',
    midOffset: new THREE.Vector3(0, 2, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.025
  },
  {
    id: 'validator-3-4-qbft-link',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'besu_validator_3',
    toNodeId: 'besu_validator_4',
    midOffset: new THREE.Vector3(0, 2, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.025
  },
  {
    id: 'validator-4-1-qbft-link',
    phase: 'BESU_ANCHOR',
    fromNodeId: 'besu_validator_4',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(0, 2, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.025
  }
] as const
/**
 * V2X 攻防演示流光通道
 * 使用 V2X_AD_* 阶段名（与 V2X_ATTACK_DEFENSE_PHASES 匹配）
 */
export interface V2xAdFlowRouteConfig {
  id: string
  phase: string
  fromNodeId: string
  toNodeId: string
  midOffset: THREE.Vector3
  color?: number
  radius?: number
}

export const V2X_AD_FLOW_ROUTES: readonly V2xAdFlowRouteConfig[] = [
  // V2X_AD_NORMAL_BROADCAST：RSU 正常广播安全消息 → Trust Pool
  {
    id: 'v2x-ad-rsu1-to-trustpool',
    phase: 'V2X_AD_NORMAL_BROADCAST',
    fromNodeId: 'rsu_node_1',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(-3, 2, 3),
    color: FLOW_SEMANTIC_COLORS.v2x,
    radius: 0.050
  },
  {
    id: 'v2x-ad-trustpool-to-trust-registry-query',
    phase: 'V2X_AD_NORMAL_BROADCAST',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_trust_registry',
    midOffset: new THREE.Vector3(3, 4, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.040
  },
  {
    id: 'v2x-ad-trust-registry-to-trustpool-result',
    phase: 'V2X_AD_NORMAL_BROADCAST',
    fromNodeId: 'v2x_trust_registry',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(2, 3, 1),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.036
  },
  // V2X_AD_BFT_VOTE：邻近车辆投票 → Trust Pool（扇入同一信任池）
  {
    id: 'v2x-ad-peer1-vote-to-trustpool',
    phase: 'V2X_AD_BFT_VOTE',
    fromNodeId: 'peer_vehicle_1',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(-2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.v2x,
    radius: 0.040
  },
  {
    id: 'v2x-ad-peer2-vote-to-trustpool',
    phase: 'V2X_AD_BFT_VOTE',
    fromNodeId: 'peer_vehicle_2',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.v2x,
    radius: 0.040
  },
  {
    id: 'v2x-ad-candidatepool-to-cloud-audit',
    phase: 'V2X_AD_BFT_VOTE',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -3),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.040
  },
  // V2X_AD_QUORUM_REACHED：Trust Pool → Gateway（绿色 ALLOW）
  {
    id: 'v2x-ad-trustpool-to-gateway-allow',
    phase: 'V2X_AD_QUORUM_REACHED',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(0, 1, 3),
    color: FLOW_SEMANTIC_COLORS.allow,
    radius: 0.055
  },
  {
    id: 'v2x-ad-bft-evidence-anchor',
    phase: 'V2X_AD_QUORUM_REACHED',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_event_evidence_registry',
    midOffset: new THREE.Vector3(3, 5, 1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.050
  },
  {
    id: 'v2x-ad-evidence-to-besu-sync',
    phase: 'V2X_AD_QUORUM_REACHED',
    fromNodeId: 'v2x_event_evidence_registry',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(1, 3, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.034
  },
  // V2X_AD_ATTACK_FORGE：peer_vehicle_1 → Trust Pool（红色，伪造注入）
  {
    id: 'v2x-ad-forge-peer1-to-trustpool',
    phase: 'V2X_AD_ATTACK_FORGE',
    fromNodeId: 'peer_vehicle_1',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(-2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  {
    id: 'v2x-ad-forge-trust-registry-query',
    phase: 'V2X_AD_ATTACK_FORGE',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_trust_registry',
    midOffset: new THREE.Vector3(3, 4, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.040
  },
  // V2X_AD_DEFENSE_UNTRUSTED：Trust Pool → Gateway（红色 denied）
  {
    id: 'v2x-ad-untrusted-trustpool-to-gateway',
    phase: 'V2X_AD_DEFENSE_UNTRUSTED',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(0, 1, 3),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.050
  },
  {
    id: 'v2x-ad-untrusted-deny-evidence',
    phase: 'V2X_AD_DEFENSE_UNTRUSTED',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_event_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, 1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.044
  },
  {
    id: 'v2x-ad-untrusted-evidence-to-besu',
    phase: 'V2X_AD_DEFENSE_UNTRUSTED',
    fromNodeId: 'v2x_event_evidence_registry',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(1, 3, 0),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.032
  },
  {
    id: 'v2x-ad-untrusted-cloud-audit',
    phase: 'V2X_AD_DEFENSE_UNTRUSTED',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.036
  },
  // V2X_AD_ATTACK_VALID_MALICIOUS：链上身份合法，但上报内容恶意/虚假
  {
    id: 'v2x-ad-valid-malicious-peer2-to-trustpool',
    phase: 'V2X_AD_ATTACK_VALID_MALICIOUS',
    fromNodeId: 'peer_vehicle_2',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(2.4, 1.7, 1.5),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  {
    id: 'v2x-ad-valid-malicious-registry-query',
    phase: 'V2X_AD_ATTACK_VALID_MALICIOUS',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_trust_registry',
    midOffset: new THREE.Vector3(3, 4, 0),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.040
  },
  {
    id: 'v2x-ad-valid-malicious-registry-result',
    phase: 'V2X_AD_ATTACK_VALID_MALICIOUS',
    fromNodeId: 'v2x_trust_registry',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(2, 3, 1),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.034
  },
  // V2X_AD_DEFENSE_CONFLICT_DENY：合法身份通过，但周边观测冲突，BFT 未达可信 quorum
  {
    id: 'v2x-ad-conflict-peer1-observation',
    phase: 'V2X_AD_DEFENSE_CONFLICT_DENY',
    fromNodeId: 'peer_vehicle_1',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(-2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.allow,
    radius: 0.038
  },
  {
    id: 'v2x-ad-conflict-trustpool-to-gateway-deny',
    phase: 'V2X_AD_DEFENSE_CONFLICT_DENY',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(0, 1, 3),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.050
  },
  {
    id: 'v2x-ad-conflict-cloud-audit',
    phase: 'V2X_AD_DEFENSE_CONFLICT_DENY',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.036
  },
  {
    id: 'v2x-ad-conflict-evidence-anchor',
    phase: 'V2X_AD_DEFENSE_CONFLICT_DENY',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_event_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, 1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.044
  },
  {
    id: 'v2x-ad-conflict-evidence-to-besu',
    phase: 'V2X_AD_DEFENSE_CONFLICT_DENY',
    fromNodeId: 'v2x_event_evidence_registry',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(1, 3, 0),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.032
  },
  // V2X_AD_ATTACK_SYBIL：peer_vehicle_1/2/3 → Trust Pool（红色攻击态）
  {
    id: 'v2x-ad-sybil-peer1-to-trustpool',
    phase: 'V2X_AD_ATTACK_SYBIL',
    fromNodeId: 'peer_vehicle_1',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(-2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  {
    id: 'v2x-ad-sybil-peer2-to-trustpool',
    phase: 'V2X_AD_ATTACK_SYBIL',
    fromNodeId: 'peer_vehicle_2',
    toNodeId: 'v2x_trust_pool',
    midOffset: new THREE.Vector3(2.5, 1.7, 1.6),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  {
    id: 'v2x-ad-sybil-cloud-audit',
    phase: 'V2X_AD_ATTACK_SYBIL',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -3),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.040
  },
  // V2X_AD_DEFENSE_CANDIDATE：Trust Pool → Gateway（黄色 candidate）
  {
    id: 'v2x-ad-candidate-trustpool-to-gateway',
    phase: 'V2X_AD_DEFENSE_CANDIDATE',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(0, 1, 3),
    color: FLOW_SEMANTIC_COLORS.candidate,
    radius: 0.050
  },
  {
    id: 'v2x-ad-candidate-evidence-anchor',
    phase: 'V2X_AD_DEFENSE_CANDIDATE',
    fromNodeId: 'v2x_trust_pool',
    toNodeId: 'v2x_event_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, 1),
    color: FLOW_SEMANTIC_COLORS.candidate,
    radius: 0.044
  },
  {
    id: 'v2x-ad-candidate-evidence-to-besu',
    phase: 'V2X_AD_DEFENSE_CANDIDATE',
    fromNodeId: 'v2x_event_evidence_registry',
    toNodeId: 'besu_validator_1',
    midOffset: new THREE.Vector3(1, 3, 0),
    color: FLOW_SEMANTIC_COLORS.candidate,
    radius: 0.032
  },
] as const

/**
 * 数字钥匙攻防演示流光通道
 * 使用 DK_AD_* 阶段名（与 DK_ATTACK_DEFENSE_PHASES 匹配）
 */
export interface DkAdFlowRouteConfig {
  id: string
  phase: string
  fromNodeId: string
  toNodeId: string
  midOffset: THREE.Vector3
  color?: number
  radius?: number
}

export const DK_AD_FLOW_ROUTES: readonly DkAdFlowRouteConfig[] = [
  // DK_AD_NORMAL_REQUEST：手机 → TBOX，物理接入请求
  {
    id: 'dk-ad-phone-request',
    phase: 'DK_AD_NORMAL_REQUEST',
    fromNodeId: 'digital_key_applicant',
    toNodeId: 'vehicle_tbox',
    midOffset: new THREE.Vector3(-2, 2, 3),
    color: FLOW_SEMANTIC_COLORS.key,
    radius: 0.050
  },
  // DK_AD_NONCE_CHECK：TBOX → Gateway，请求进入安全边界后做 Nonce 防重放检查
  {
    id: 'dk-ad-nonce-check',
    phase: 'DK_AD_NONCE_CHECK',
    fromNodeId: 'vehicle_tbox',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(0, 2, 0),
    color: FLOW_SEMANTIC_COLORS.key,
    radius: 0.038
  },
  {
    id: 'dk-ad-nonce-cloud-state-check',
    phase: 'DK_AD_NONCE_CHECK',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.data,
    radius: 0.040
  },
  // DK_AD_SIGNATURE_VERIFY：Gateway 内部签名验证（复用 TBOX→Gateway 通路）
  {
    id: 'dk-ad-gateway-verify-sig',
    phase: 'DK_AD_SIGNATURE_VERIFY',
    fromNodeId: 'vehicle_tbox',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(1, 2, 1),
    color: FLOW_SEMANTIC_COLORS.key,
    radius: 0.040
  },
  {
    id: 'dk-ad-signature-key-registry',
    phase: 'DK_AD_SIGNATURE_VERIFY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_registry',
    midOffset: new THREE.Vector3(4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.040
  },
  // DK_AD_GRANT_CHECK：Gateway → Cloud，请求云端授权状态
  {
    id: 'dk-ad-grant-cloud-check',
    phase: 'DK_AD_GRANT_CHECK',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-5, 5, 2),
    color: FLOW_SEMANTIC_COLORS.key,
    radius: 0.055
  },
  {
    id: 'dk-ad-cloud-key-registry-check',
    phase: 'DK_AD_GRANT_CHECK',
    fromNodeId: 'cloud_service',
    toNodeId: 'digital_key_registry',
    midOffset: new THREE.Vector3(3, 6, -2),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.046
  },
  {
    id: 'dk-ad-key-registry-cloud-result',
    phase: 'DK_AD_GRANT_CHECK',
    fromNodeId: 'digital_key_registry',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(2, 5, -2),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.036
  },
  // DK_AD_AUTHORIZED：授权成功
  {
    id: 'dk-ad-authorized-allow',
    phase: 'DK_AD_AUTHORIZED',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_applicant',
    midOffset: new THREE.Vector3(2, 2, 3),
    color: FLOW_SEMANTIC_COLORS.allow,
    radius: 0.050
  },
  {
    id: 'dk-ad-authorized-cloud-audit',
    phase: 'DK_AD_AUTHORIZED',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.evidence,
    radius: 0.036
  },
  {
    id: 'dk-ad-authorized-evidence-anchor',
    phase: 'DK_AD_AUTHORIZED',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_access_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, -1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.044
  },
  {
    id: 'dk-ad-authorized-evidence-to-besu',
    phase: 'DK_AD_AUTHORIZED',
    fromNodeId: 'digital_key_access_evidence_registry',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(1, 3, -1),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.032
  },
  // DK_AD_ATTACK_REPLAY：重放攻击
  {
    id: 'dk-ad-replay-attack',
    phase: 'DK_AD_ATTACK_REPLAY',
    fromNodeId: 'digital_key_applicant',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(-2, 3, 3),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  // DK_AD_DEFENSE_REPLAY_DENY：重放拒绝
  {
    id: 'dk-ad-replay-deny',
    phase: 'DK_AD_DEFENSE_REPLAY_DENY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_applicant',
    midOffset: new THREE.Vector3(2, 2, 3),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-replay-deny-cloud-audit',
    phase: 'DK_AD_DEFENSE_REPLAY_DENY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 5, -2),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.036
  },
  {
    id: 'dk-ad-replay-deny-evidence',
    phase: 'DK_AD_DEFENSE_REPLAY_DENY',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_access_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-replay-deny-evidence-to-besu',
    phase: 'DK_AD_DEFENSE_REPLAY_DENY',
    fromNodeId: 'digital_key_access_evidence_registry',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(1, 3, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.032
  },
  // DK_AD_ATTACK_FORGE_SIG：伪造签名攻击
  {
    id: 'dk-ad-forge-sig-attack',
    phase: 'DK_AD_ATTACK_FORGE_SIG',
    fromNodeId: 'digital_key_applicant',
    toNodeId: 'vehicle_gateway',
    midOffset: new THREE.Vector3(-2, 3, 3),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  // DK_AD_DEFENSE_INVALID_SIG：签名无效拒绝
  {
    id: 'dk-ad-invalid-sig-deny',
    phase: 'DK_AD_DEFENSE_INVALID_SIG',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_applicant',
    midOffset: new THREE.Vector3(2, 2, 3),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-invalid-sig-evidence',
    phase: 'DK_AD_DEFENSE_INVALID_SIG',
    fromNodeId: 'vehicle_gateway',
    toNodeId: 'digital_key_access_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-invalid-sig-evidence-to-besu',
    phase: 'DK_AD_DEFENSE_INVALID_SIG',
    fromNodeId: 'digital_key_access_evidence_registry',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(1, 3, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.032
  },
  // DK_AD_ATTACK_REVOKED：已吊销密钥攻击
  {
    id: 'dk-ad-revoked-attack',
    phase: 'DK_AD_ATTACK_REVOKED',
    fromNodeId: 'digital_key_applicant',
    toNodeId: 'cloud_service',
    midOffset: new THREE.Vector3(-4, 4, -2),
    color: FLOW_SEMANTIC_COLORS.attack,
    radius: 0.050
  },
  {
    id: 'dk-ad-revoked-chain-query',
    phase: 'DK_AD_ATTACK_REVOKED',
    fromNodeId: 'cloud_service',
    toNodeId: 'digital_key_registry',
    midOffset: new THREE.Vector3(3, 6, -2),
    color: FLOW_SEMANTIC_COLORS.chain,
    radius: 0.046
  },
  // DK_AD_DEFENSE_REVOKED_DENY：密钥吊销拒绝
  {
    id: 'dk-ad-revoked-deny',
    phase: 'DK_AD_DEFENSE_REVOKED_DENY',
    fromNodeId: 'cloud_service',
    toNodeId: 'digital_key_applicant',
    midOffset: new THREE.Vector3(4, 4, 2),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-revoked-deny-evidence',
    phase: 'DK_AD_DEFENSE_REVOKED_DENY',
    fromNodeId: 'cloud_service',
    toNodeId: 'digital_key_access_evidence_registry',
    midOffset: new THREE.Vector3(4, 5, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.040
  },
  {
    id: 'dk-ad-revoked-deny-evidence-to-besu',
    phase: 'DK_AD_DEFENSE_REVOKED_DENY',
    fromNodeId: 'digital_key_access_evidence_registry',
    toNodeId: 'besu_validator_2',
    midOffset: new THREE.Vector3(1, 3, -1),
    color: FLOW_SEMANTIC_COLORS.deny,
    radius: 0.032
  },
] as const
