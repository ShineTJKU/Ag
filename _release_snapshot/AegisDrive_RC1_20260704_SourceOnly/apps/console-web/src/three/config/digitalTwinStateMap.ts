import type { TrustFlowPhase } from './demoScene.config'

export type DigitalTwinStateField =
  | 'campaign_id'
  | 'package_object_key'
  | 'manifest_version'
  | 'manifest_hash'
  | 'package_hash'
  | 'release_id'
  | 'grant_id'
  | 'vehicle_id'
  | 'key_grant_id'
  | 'rsu_session_id'
  | 'vote_quorum'
  | 'gateway_policy'
  | 'slot_state'
  | 'evidence_hash'
  | 'merkle_root'
  | 'tx_hash'
  | 'block_number'
  | 'audit_trace_id'

export interface DigitalTwinStateBinding {
  phase: TrustFlowPhase
  requiredFields: readonly DigitalTwinStateField[]
  pendingMessage: string
  readyMessage: string
}

export interface DigitalTwinVisualState {
  color: number
  pulse: 'idle' | 'active' | 'warning' | 'danger' | 'success'
  label: string
}

export const DIGITAL_TWIN_STATE_BINDINGS: readonly DigitalTwinStateBinding[] = [
  {
    phase: 'RELEASE_PACKAGE_PREP',
    requiredFields: ['campaign_id', 'package_object_key'],
    pendingMessage: 'OTA package preparing',
    readyMessage: 'OTA package prepared and encrypted'
  },
  {
    phase: 'FIRMWARE_RELEASE_ONCHAIN',
    requiredFields: ['release_id', 'manifest_hash'],
    pendingMessage: 'Firmware release registering on-chain',
    readyMessage: 'Firmware release registered on-chain'
  },
  {
    phase: 'OTA_ACCESS_GRANT_ONCHAIN',
    requiredFields: ['grant_id', 'vehicle_id'],
    pendingMessage: 'OTA access grant issuing on-chain',
    readyMessage: 'OTA access grant issued on-chain'
  },
  {
    phase: 'RELEASE_PUBLISH_CONFIRMED',
    requiredFields: ['tx_hash', 'block_number'],
    pendingMessage: 'Release publish awaiting confirmation',
    readyMessage: 'Release published and confirmed'
  },
  {
    phase: 'MANIFEST_CHUNKS_DOWNLOAD',
    requiredFields: ['manifest_version'],
    pendingMessage: 'Manifest chunks downloading',
    readyMessage: 'Manifest downloaded'
  },
  {
    phase: 'GATEWAY_CHAIN_RELEASE_QUERY',
    requiredFields: ['release_id', 'manifest_hash'],
    pendingMessage: 'Gateway querying firmware release on-chain',
    readyMessage: 'Chain release record retrieved'
  },
  {
    phase: 'GATEWAY_RELEASE_HASH_VERIFY',
    requiredFields: ['release_id', 'manifest_hash'],
    pendingMessage: 'Gateway verifying release hashes against chain',
    readyMessage: 'Release hashes verified on-chain'
  },
  {
    phase: 'GATEWAY_GRANT_QUERY',
    requiredFields: ['grant_id', 'vehicle_id'],
    pendingMessage: 'Gateway querying access grant on-chain',
    readyMessage: 'Chain grant record retrieved'
  },
  {
    phase: 'GATEWAY_GRANT_VERIFY',
    requiredFields: ['grant_id', 'vehicle_id'],
    pendingMessage: 'Gateway verifying grant validity',
    readyMessage: 'Gateway grant verified'
  },
  {
    phase: 'KEY_GRANT_DECRYPT_VERIFY',
    requiredFields: ['key_grant_id'],
    pendingMessage: 'Key grant pending',
    readyMessage: 'Key grant issued and verified'
  },
  {
    phase: 'AB_SLOT_STAGE',
    requiredFields: ['slot_state'],
    pendingMessage: 'A/B slot staging',
    readyMessage: 'A/B slot staged'
  },
  {
    phase: 'BOOT_ACTIVATE_VERIFY',
    requiredFields: ['slot_state'],
    pendingMessage: 'Boot activation verifying',
    readyMessage: 'Boot activated and verified'
  },
  {
    phase: 'INSTALL_REPORT_ATTESTATION',
    requiredFields: ['audit_trace_id'],
    pendingMessage: 'Install report attesting',
    readyMessage: 'Install report attested'
  },
  {
    phase: 'EVIDENCE_HASH_CHAIN',
    requiredFields: ['evidence_hash'],
    pendingMessage: 'Evidence hash pending',
    readyMessage: 'Evidence hash generated'
  },
  {
    phase: 'MERKLE_ROOT_BUILD',
    requiredFields: ['merkle_root'],
    pendingMessage: 'Merkle root pending',
    readyMessage: 'Merkle root built'
  },
  {
    phase: 'BESU_ANCHOR',
    requiredFields: ['tx_hash', 'block_number'],
    pendingMessage: 'Besu tx awaiting confirmation',
    readyMessage: 'Besu tx confirmed'
  },
  {
    phase: 'AUDIT_TRACE',
    requiredFields: ['audit_trace_id'],
    pendingMessage: 'Audit trace pending',
    readyMessage: 'Audit trace updated'
  }
] as const

export const DIGITAL_TWIN_VISUAL_STATES: Record<string, DigitalTwinVisualState> = {
  IDLE: { color: 0x14394a, pulse: 'idle', label: 'Idle' },
  OTA_UPLOADED: { color: 0x5fd8f4, pulse: 'active', label: 'OTA uploaded' },
  ENCRYPTED: { color: 0x78f6ff, pulse: 'active', label: 'AES-GCM encrypted' },
  METADATA_READY: { color: 0x5fd8f4, pulse: 'active', label: 'Metadata ready' },
  KEY_GRANT_READY: { color: 0x78f6ff, pulse: 'active', label: 'Key grant ready' },
  MANIFEST_REQUESTED: { color: 0x5fd8f4, pulse: 'active', label: 'Manifest requested' },
  KEY_GRANT_REQUESTED: { color: 0x78f6ff, pulse: 'active', label: 'Key grant requested' },
  KEY_GRANT_GRANTED: { color: 0x23f7a2, pulse: 'success', label: 'Key grant granted' },
  DECRYPT_STARTED: { color: 0x5fd8f4, pulse: 'active', label: 'Decrypt started' },
  AUTH_TAG_VERIFIED: { color: 0x23f7a2, pulse: 'success', label: 'Auth tag verified' },
  POLICY_ALLOWED: { color: 0x23f7a2, pulse: 'success', label: 'Policy allowed' },
  SLOT_A_ACTIVE_LOCKED: { color: 0x5fd8f4, pulse: 'idle', label: 'Slot A locked' },
  SLOT_B_WRITING: { color: 0xffcc4d, pulse: 'warning', label: 'Slot B writing' },
  SLOT_B_HASH_VERIFIED: { color: 0x23f7a2, pulse: 'success', label: 'Slot B hash verified' },
  SIGNAL_NORMAL: { color: 0x23f7a2, pulse: 'success', label: 'Signal normal' },
  NETWORK_OFFLINE: { color: 0xffcc4d, pulse: 'warning', label: 'Network offline' },
  V2X_RISK_HIGH: { color: 0xff4f6d, pulse: 'danger', label: 'V2X risk high' },
  GATEWAY_HEARTBEAT_OK: { color: 0x23f7a2, pulse: 'success', label: 'Gateway heartbeat ok' },
  OTA_BLOCKED_BY_CONTEXT: { color: 0xff4f6d, pulse: 'danger', label: 'OTA blocked by context' },
  EVIDENCE_EVENT_POSTED: { color: 0x5fd8f4, pulse: 'active', label: 'Evidence event posted' },
  HASH_CHAIN_UPDATED: { color: 0x5fd8f4, pulse: 'active', label: 'Hash chain updated' },
  MERKLE_ROOT_CREATED: { color: 0x78f6ff, pulse: 'active', label: 'Merkle root created' },
  BESU_TX_SUBMITTED: { color: 0xffcc4d, pulse: 'warning', label: 'Besu tx submitted' },
  ANCHOR_FAILED: { color: 0xff4f6d, pulse: 'danger', label: 'Anchor failed' },
  PENDING_RECOVERY: { color: 0xffcc4d, pulse: 'warning', label: 'Pending recovery' }
}
