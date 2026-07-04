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
