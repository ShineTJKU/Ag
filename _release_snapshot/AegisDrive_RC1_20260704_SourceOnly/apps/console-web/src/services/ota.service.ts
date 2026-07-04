/**
 * AegisDrive 3D 数字孪生前端 - OTA 服务
 *
 * 封装 OTA 固件管理相关 API 调用、表单数据转换、活动管理与升级进度计算。
 */
import * as otaApi from '@/api/ota'
import type {
  FirmwareRelease,
  FirmwareUploadRequest,
  AnchorResult,
  OtaCampaign,
  AccessGrant
} from '@/types/api/ota'

/**
 * 上传固件（multipart）
 *
 * 将文件与元信息组装为 FormData 后调用上传接口。
 * @param file - 固件文件
 * @param metadata - 固件元信息
 * @returns 固件发布信息
 */
export async function uploadFirmware(file: File, metadata: FirmwareUploadRequest): Promise<FirmwareRelease> {
  const formData = new FormData()
  formData.append('file', file)
  Object.entries(metadata).forEach(([key, value]) => {
    if (value !== undefined && value !== null) formData.append(key, String(value))
  })
  return otaApi.uploadFirmware(formData)
}

/**
 * 固件列表
 * @returns 固件发布列表
 */
export async function getReleases(): Promise<FirmwareRelease[]> {
  return otaApi.getReleases()
}

/**
 * 固件详情
 * @param releaseId - 固件发布唯一标识
 * @returns 固件发布信息
 */
export async function getReleaseDetail(releaseId: string): Promise<FirmwareRelease> {
  return otaApi.getReleaseDetail(releaseId)
}

/**
 * 发布固件
 *
 * 将已上传的固件置为已发布状态，使其可被分发。
 * @param releaseId - 固件发布唯一标识
 * @returns 更新后的固件发布信息
 */
export async function publishRelease(releaseId: string): Promise<FirmwareRelease> {
  return otaApi.publishRelease(releaseId)
}

/**
 * 锚定固件
 *
 * 将固件 Merkle 根写入链上，完成可信锚定。
 * @param releaseId - 固件发布唯一标识
 * @returns 锚定结果（含交易哈希、区块号）
 */
export async function anchorRelease(releaseId: string): Promise<AnchorResult> {
  return otaApi.anchorRelease(releaseId)
}

/**
 * 吊销固件
 * @param releaseId - 固件发布唯一标识
 * @param reason - 撤销原因（可选）
 * @returns 更新后的固件发布信息
 */
export async function revokeRelease(releaseId: string, reason?: string): Promise<FirmwareRelease> {
  return otaApi.revokeRelease(releaseId, reason)
}

/**
 * 删除固件
 * @param releaseId - 固件发布唯一标识
 */
export async function deleteRelease(releaseId: string): Promise<void> {
  return otaApi.deleteRelease(releaseId)
}

/**
 * 创建访问授权
 *
 * 创建 OTA 访问授权。
 * @param grant - 批量或单车例外授权请求体
 * @returns 创建后的访问授权
 */
export async function createAccessGrant(grant: AccessGrant): Promise<AccessGrant> {
  return otaApi.createAccessGrant(grant)
}

/**
 * Campaign 管理
 *
 * 提供活动列表、详情、创建、启动、暂停、撤销等操作。
 */
export const campaignService = {
  /** 获取 OTA 活动列表 */
  list: () => otaApi.getCampaigns(),
  /** 获取 OTA 活动详情 */
  detail: (id: string) => otaApi.getCampaignDetail(id),
  /** 创建 OTA 活动 */
  create: (data: Partial<OtaCampaign>) => otaApi.createCampaign(data),
  /** 启动 OTA 活动 */
  start: (id: string) => otaApi.startCampaign(id),
  /** 暂停 OTA 活动 */
  pause: (id: string) => otaApi.pauseCampaign(id),
  /** 撤销 OTA 活动 */
  revoke: (id: string) => otaApi.revokeCampaign(id)
}

/**
 * 计算升级进度（基于 CampaignProgress）
 *
 * 以已完成与失败数之和占总数的比例计算整体进度百分比。
 * @param progress - 活动进度对象
 * @returns 整体进度百分比（0-100）
 */
export function calculateOverallProgress(progress: {
  total: number
  completed: number
  failed: number
  in_progress: number
}): number {
  if (progress.total === 0) return 0
  return Math.round(((progress.completed + progress.failed) / progress.total) * 100)
}

/**
 * 格式化升级阶段状态
 *
 * 根据阶段进度值映射为展示用标签与状态标识。
 * @param phase - 升级阶段：download / install / verify / reboot
 * @param progress - 阶段进度（0-100）
 * @returns 阶段标签与状态
 */
export function formatUpgradePhase(phase: 'download' | 'install' | 'verify' | 'reboot', progress: number): {
  label: string
  status: 'pending' | 'active' | 'completed' | 'failed'
} {
  const labels = { download: '下载', install: '安装', verify: '校验', reboot: '重启' }
  let status: 'pending' | 'active' | 'completed' | 'failed'
  if (progress >= 100) status = 'completed'
  else if (progress > 0) status = 'active'
  else status = 'pending'
  return { label: labels[phase], status }
}
