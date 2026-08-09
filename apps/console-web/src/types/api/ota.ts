/**
 * AegisDrive Cloud API v12.11 OTA 固件管理类型
 *
 * 对应接口文档第 7 章「OTA 固件管理」。
 * 涵盖固件发布、分块、链上锚定、访问授权、OTA 活动等数据结构。
 */

/** 固件状态枚举 */
export type FirmwareStatus = 'UPLOADED' | 'PUBLISHED' | 'ANCHORED' | 'PARTIAL' | 'REVOKED'

/** OTA 活动状态枚举 */
export type CampaignStatus = 'CREATED' | 'STARTED' | 'PAUSED' | 'COMPLETED' | 'REVOKED' | 'FAILED' | 'UNKNOWN'

/** OTA 活动策略枚举 */
export type CampaignStrategy = 'IMMEDIATE' | 'STAGED' | 'SCHEDULED'

/** 固件分块信息 */
export interface FirmwareChunk {
  /** 分块索引，从 0 开始 */
  chunk_index: number
  /** 分块大小（字节） */
  chunk_size: number
  /** 分块哈希 */
  chunk_hash: string
  /** 存储键，用于定位对象存储中的分块文件 */
  storage_key: string
}

/** 固件发布信息 */
export interface FirmwareRelease {
  /** 发布唯一标识 */
  release_id: string
  /** 语义化版本号，如 "1.2.0" */
  version: string
  /** 发布者名称 */
  publisher: string
  /** 目标车型，如 "AE-100" */
  target_model: string
  /** 目标车辆 ID，不填则为该车型全量 */
  target_vehicle: string | null
  /** 包名 */
  package_name: string
  /** 原始文件名 */
  original_file_name: string
  /** 包大小（字节） */
  package_size: number
  /** 包哈希 */
  package_hash: string
  /** Manifest 哈希 */
  manifest_hash: string
  /** Merkle 根哈希 */
  merkle_root: string
  /** 分块大小（字节） */
  chunk_size: number
  /** 分块数量 */
  chunk_count: number
  /** 存储后端，如 "minio" */
  storage_backend: string
  /** 存储桶名 */
  storage_bucket: string
  /** 固件状态：UPLOADED / PUBLISHED / ANCHORED / PARTIAL / REVOKED */
  status: FirmwareStatus
  /** 有效期起始时间，ISO 8601 格式 */
  valid_from: string
  /** 有效期截止时间，ISO 8601 格式 */
  valid_until: string
  /** 分块列表 */
  chunks: FirmwareChunk[]
}

/** 固件上传请求参数（multipart/form-data 表单字段） */
export interface FirmwareUploadRequest {
  /** 发布唯一标识 */
  release_id: string
  /** 语义化版本号，如 "1.2.0" */
  version: string
  /** 发布者名称 */
  publisher: string
  /** 目标车型，如 "AE-100" */
  target_model: string
  /** 目标车辆 ID（可选），不填则为该车型全量 */
  target_vehicle?: string
  /** 最低可升级版本（可选） */
  min_upgrade_version?: string
  /** 有效期起始时间（可选），ISO 8601 格式，默认 2026-01-01 */
  valid_from?: string
  /** 有效期截止时间（可选），ISO 8601 格式，默认 2036-01-01 */
  valid_until?: string
}

/** 链上锚定结果 */
export interface AnchorResult {
  /** 发布唯一标识 */
  release_id: string
  /** 固件状态 */
  status: FirmwareStatus
  /** 锚定状态：PARTIAL / ANCHORED / NONE */
  anchor_status: 'PARTIAL' | 'ANCHORED' | 'NONE'
  /** 链上交易哈希，带 0x 前缀 */
  tx_hash: string | null
  /** 区块号 */
  block_number: number | null
  /** 错误信息，成功时为 null */
  error: string | null
}

/** 车辆访问授权请求 */
export interface AccessGrant {
  /** 固件发布 ID */
  firmware_id: string
  /** 授权作用域：campaign / model / vehicle */
  scope_type: 'campaign' | 'model' | 'vehicle'
  /** 活动 ID，用于活动批量授权 */
  campaign_id?: string
  /** 目标车型，用于车型批量授权 */
  target_model?: string
  /** 车辆 ID，用于单车例外授权 */
  vehicle_id?: string
}

/** OTA 活动进度 */
export interface CampaignProgress {
  /** 总数 */
  total: number
  /** 已完成数 */
  completed: number
  /** 失败数 */
  failed: number
  /** 进行中数 */
  in_progress: number
  /** 下载阶段进度（0-100） */
  download_progress: number
  /** 安装阶段进度（0-100） */
  install_progress: number
  /** 校验阶段进度（0-100） */
  verify_progress: number
  /** 重启阶段进度（0-100） */
  reboot_progress: number
  /** 整体进度（0-100） */
  overall_progress: number
}

/** OTA 活动信息 */
export interface OtaCampaign {
  /** 活动唯一标识 */
  campaign_id: string
  /** 关联固件发布 ID */
  release_id: string
  /** 活动名称 */
  name?: string
  /** 活动策略：IMMEDIATE / STAGED / SCHEDULED */
  strategy: CampaignStrategy
  /** 目标车辆 ID 列表 */
  target_vehicles: string[]
  /** 活动状态：CREATED / STARTED / PAUSED / COMPLETED / REVOKED */
  status: CampaignStatus
  /** 活动开始时间，ISO 8601 格式 */
  started_at: string | null
  /** 活动完成时间，ISO 8601 格式 */
  completed_at: string | null
  /** 活动进度 */
  progress: CampaignProgress
}

/** 创建 OTA 活动请求体 */
export interface CreateCampaignRequest {
  /** 活动唯一标识 */
  campaign_id: string
  /** 关联固件发布 ID */
  release_id: string
  /** 活动策略 */
  strategy: CampaignStrategy
  /** 目标车辆 ID 列表 */
  target_vehicles: string[]
}

/** 吊销固件请求体（可选） */
export interface RevokeFirmwareRequest {
  /** 吊销原因 */
  reason?: string
}

// ---------------------------------------------------------------------------
// OTA install task types — back GET /ota/campaigns/{id}/tasks,
// GET /ota/campaigns/{id}/ops-detail, POST /ota/campaigns/{id}/actions.
// These are the per-vehicle install lifecycle records persisted in the
// ota_install_tasks table (migration up46). The Campaign Monitor view
// consumes these types directly — the frontend no longer self-assembles
// campaign progress from the legacy /ota/campaigns/{id} response.
// ---------------------------------------------------------------------------

/** Install task status enum (matches cloud-api-go otainstalltaskssvc). */
export type InstallTaskStatus =
  | 'PENDING'
  | 'PRECHECKING'
  | 'READY'
  | 'RUNNING'
  | 'INSTALL_SUCCESS'
  | 'INSTALL_FAILED'
  | 'SKIPPED'
  | 'REVOKED'

/** Install task phase enum. */
export type InstallTaskPhase =
  | 'PENDING'
  | 'PRECHECKING'
  | 'MANIFEST_PULLING'
  | 'CHUNK_DOWNLOADING'
  | 'KEY_GRANT_REQUESTING'
  | 'DECRYPTING'
  | 'HASH_VERIFYING'
  | 'INSTALLING'
  | 'INSTALL_SUCCESS'
  | 'INSTALL_FAILED'
  | 'EVIDENCE_PENDING'
  | 'EVIDENCE_ANCHORED'

/** Campaign action enum. */
export type CampaignAction =
  | 'START'
  | 'PAUSE'
  | 'RESUME'
  | 'RETRY_FAILED'
  | 'REVOKE'
  | 'CLOSE'

/** Single install task row (API projection; ANCHORED honesty already enforced server-side). */
export interface InstallTaskItem {
  task_id: string
  campaign_id: string
  release_id: string
  vehicle_id: string
  gateway_id: string
  current_version: string
  target_version: string
  phase: InstallTaskPhase | string
  status: InstallTaskStatus | string
  progress: number
  reason_code: string | null
  error_message: string | null
  evidence_id: string | null
  batch_id: string | null
  merkle_root: string | null
  /** Anchor status — server-side downgrades ANCHORED with empty tx_hash / block_number<=0 to PENDING_RECEIPT. */
  anchor_status: string | null
  tx_hash: string | null
  block_number: number | null
  updated_at: string
}

/** Task counts by status bucket. */
export interface InstallTaskSummary {
  pending: number
  running: number
  success: number
  failed: number
  skipped: number
  revoked: number
}

/** Query params for ListCampaignTasks. */
export interface ListCampaignTasksQuery {
  status?: string
  phase?: string
  vehicle_id?: string
  gateway_id?: string
  limit?: number
  offset?: number
}

/** GET /ota/campaigns/{id}/tasks response. */
export interface ListCampaignTasksResponse {
  campaign_id: string
  total: number
  limit: number
  offset: number
  summary: InstallTaskSummary
  items: InstallTaskItem[]
}

/** Release info inside ops-detail. */
export interface OpsDetailRelease {
  release_id: string
  version: string
  status: string
  package_hash: string
  manifest_hash: string
}

/** Target eligibility summary. */
export interface OpsDetailTargets {
  total: number
  eligible: number
  blocked: number
}

/** Evidence summary. */
export interface OpsDetailEvidence {
  events: number
  anchored: number
  pending_receipt: number
  latest_batch_id: string
  latest_merkle_root: string
}

/** Failure grouped by reason_code. */
export interface OpsDetailFailure {
  reason_code: string
  count: number
}

/** Timeline event. */
export interface OpsDetailEvent {
  timestamp: string
  action: string
  detail: string
}

/** GET /ota/campaigns/{id}/ops-detail response. */
export interface CampaignOpsDetailResponse {
  campaign_id: string
  status: string
  release: OpsDetailRelease
  targets: OpsDetailTargets
  tasks: InstallTaskSummary
  evidence: OpsDetailEvidence
  failures: OpsDetailFailure[]
  timeline: OpsDetailEvent[]
}

/** POST /ota/campaigns/{id}/actions request body. */
export interface CampaignActionRequest {
  action: CampaignAction
  target_task_ids?: string[]
  reason?: string
}

/** POST /ota/campaigns/{id}/actions response. */
export interface CampaignActionResponse {
  campaign_id: string
  action: CampaignAction
  status: string
  affected: number
  reason?: string
}
