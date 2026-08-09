/**
 * AegisDrive Cloud API v12.11 OTA 固件管理 API
 *
 * 对应接口文档第 7 章「OTA 固件管理」。
 * 涵盖固件上传/发布/锚定/撤销、访问授权、OTA 活动管理等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/ota/...`。
 */
import { request } from './http'
import type {
  FirmwareRelease,
  FirmwareChunk,
  AnchorResult,
  AccessGrant,
  OtaCampaign,
  ListCampaignTasksQuery,
  ListCampaignTasksResponse,
  CampaignOpsDetailResponse,
  CampaignActionRequest,
  CampaignActionResponse
} from '@/types/api/ota'

/**
 * 上传固件包
 *
 * 以 multipart/form-data 方式上传固件包及元信息，服务端完成分块、哈希计算与存储。
 * - 接口：POST /ota/releases/upload
 * - 方法：POST（multipart/form-data）
 * - 权限：需 ota:upload 权限
 * @param formData - 包含固件文件与元信息的表单数据
 * @returns 固件发布信息
 */
export async function uploadFirmware(formData: FormData): Promise<FirmwareRelease> {
  const resp = await request<{ release: FirmwareRelease; chunk_count: number; encryption_mode?: string }>({
    method: 'POST',
    url: '/ota/releases/upload',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
  // Backend wraps the release in {release: FirmwareRelease, chunk_count, ...}
  return resp.release
}

/**
 * 获取固件发布列表
 *
 * - 接口：GET /ota/releases
 * - 方法：GET
 * - 权限：需登录
 * @returns 固件发布列表
 */
export function getReleases(): Promise<FirmwareRelease[]> {
  return request<FirmwareRelease[]>({
    method: 'GET',
    url: '/ota/releases'
  })
}

/**
 * 获取固件发布详情
 *
 * - 接口：GET /ota/releases/{releaseId}
 * - 方法：GET
 * - 权限：需登录
 * @param releaseId - 固件发布唯一标识
 * @returns 固件发布信息
 */
export function getReleaseDetail(releaseId: string): Promise<FirmwareRelease> {
  return request<FirmwareRelease>({
    method: 'GET',
    url: `/ota/releases/${releaseId}`
  })
}

/**
 * 发布固件
 *
 * 将已上传的固件置为已发布状态，使其可被分发。
 * - 接口：POST /ota/releases/{releaseId}/publish
 * - 方法：POST
 * - 权限：需 ota:publish 权限
 * @param releaseId - 固件发布唯一标识
 * @returns 更新后的固件发布信息
 */
export function publishRelease(releaseId: string): Promise<FirmwareRelease> {
  return request<FirmwareRelease>({
    method: 'POST',
    url: `/ota/releases/${releaseId}/publish`
  })
}

/**
 * 获取固件 Manifest
 *
 * - 接口：GET /ota/releases/{releaseId}/manifest
 * - 方法：GET
 * - 权限：需登录
 * @param releaseId - 固件发布唯一标识
 * @returns Manifest 原始对象
 */
export function getReleaseManifest(releaseId: string): Promise<Record<string, unknown>> {
  return request<Record<string, unknown>>({
    method: 'GET',
    url: `/ota/releases/${releaseId}/manifest`
  })
}

/**
 * 获取固件分块列表
 *
 * - 接口：GET /ota/releases/{releaseId}/chunks
 * - 方法：GET
 * - 权限：需登录
 * @param releaseId - 固件发布唯一标识
 * @returns 分块信息列表
 */
export function getReleaseChunks(releaseId: string): Promise<FirmwareChunk[]> {
  return request<FirmwareChunk[]>({
    method: 'GET',
    url: `/ota/releases/${releaseId}/chunks`
  })
}

/**
 * 锚定固件到区块链
 *
 * 将固件 Merkle 根写入链上，完成可信锚定。
 * - 接口：POST /ota/releases/{releaseId}/anchor
 * - 方法：POST
 * - 权限：需 ota:anchor 权限
 * @param releaseId - 固件发布唯一标识
 * @returns 锚定结果（含交易哈希、区块号）
 */
export function anchorRelease(releaseId: string): Promise<AnchorResult> {
  return request<AnchorResult>({
    method: 'POST',
    url: `/ota/releases/${releaseId}/anchor`
  })
}

/**
 * 撤销固件发布
 *
 * - 接口：POST /ota/releases/{releaseId}/revoke
 * - 方法：POST
 * - 权限：需 ota:revoke 权限
 * @param releaseId - 固件发布唯一标识
 * @param reason - 撤销原因（可选）
 * @returns 更新后的固件发布信息
 */
export function revokeRelease(releaseId: string, reason?: string): Promise<FirmwareRelease> {
  return request<FirmwareRelease>({
    method: 'POST',
    url: `/ota/releases/${releaseId}/revoke`,
    data: reason ? { reason } : undefined
  })
}

/**
 * 删除固件发布
 *
 * - 接口：DELETE /ota/releases/{releaseId}
 * - 方法：DELETE
 * - 权限：需 ota:revoke 权限
 * @param releaseId - 固件发布唯一标识
 */
export function deleteRelease(releaseId: string): Promise<void> {
  return request<void>({
    method: 'DELETE',
    url: `/ota/releases/${releaseId}`
  })
}

/**
 * 创建车辆访问授权
 *
 * 授权指定车辆访问指定固件。
 * - 接口：POST /ota/access-grants
 * - 方法：POST
 * - 权限：需 ota:publish 权限
 * @param data - 访问授权请求体（firmware_id + vehicle_id）
 * @returns 创建后的访问授权
 */
export function createAccessGrant(data: AccessGrant): Promise<AccessGrant> {
  return request<AccessGrant>({
    method: 'POST',
    url: '/ota/access-grants',
    data
  })
}

/**
 * 获取 OTA 活动列表
 *
 * - 接口：GET /ota/campaigns
 * - 方法：GET
 * - 权限：需登录
 * @returns OTA 活动列表
 */
export function getCampaigns(): Promise<OtaCampaign[]> {
  return request<OtaCampaign[]>({
    method: 'GET',
    url: '/ota/campaigns'
  })
}

/**
 * 创建 OTA 活动
 *
 * - 接口：POST /ota/campaigns
 * - 方法：POST
 * - 权限：需 ota:publish 权限
 * @param data - 活动创建参数
 * @returns 创建后的 OTA 活动
 */
export function createCampaign(data: Partial<OtaCampaign>): Promise<OtaCampaign> {
  return request<OtaCampaign>({
    method: 'POST',
    url: '/ota/campaigns',
    data
  })
}

/**
 * 获取 OTA 活动详情
 *
 * - 接口：GET /ota/campaigns/{campaignId}
 * - 方法：GET
 * - 权限：需登录
 * @param campaignId - 活动唯一标识
 * @returns OTA 活动信息
 */
export function getCampaignDetail(campaignId: string): Promise<OtaCampaign> {
  return request<OtaCampaign>({
    method: 'GET',
    url: `/ota/campaigns/${campaignId}`
  })
}

/**
 * 启动 OTA 活动
 *
 * - 接口：POST /ota/campaigns/{campaignId}/start
 * - 方法：POST
 * - 权限：需 ota:publish 权限
 * @param campaignId - 活动唯一标识
 * @returns 更新后的 OTA 活动
 */
export function startCampaign(campaignId: string): Promise<OtaCampaign> {
  return request<OtaCampaign>({
    method: 'POST',
    url: `/ota/campaigns/${campaignId}/start`
  })
}

/**
 * 暂停 OTA 活动
 *
 * - 接口：POST /ota/campaigns/{campaignId}/pause
 * - 方法：POST
 * - 权限：需 ota:publish 权限
 * @param campaignId - 活动唯一标识
 * @returns 更新后的 OTA 活动
 */
export function pauseCampaign(campaignId: string): Promise<OtaCampaign> {
  return request<OtaCampaign>({
    method: 'POST',
    url: `/ota/campaigns/${campaignId}/pause`
  })
}

/**
 * 撤销 OTA 活动
 *
 * - 接口：POST /ota/campaigns/{campaignId}/revoke
 * - 方法：POST
 * - 权限：需 ota:revoke 权限
 * @param campaignId - 活动唯一标识
 * @returns 更新后的 OTA 活动
 */
export function revokeCampaign(campaignId: string): Promise<OtaCampaign> {
  return request<OtaCampaign>({
    method: 'POST',
    url: `/ota/campaigns/${campaignId}/revoke`
  })
}

// ---------------------------------------------------------------------------
// OTA install task APIs — Campaign Monitor aggregation.
//
// These three endpoints replace the previous 501 stubs and are backed by the
// ota_install_tasks table (migration up46). The Campaign Monitor view calls
// them directly — the frontend no longer self-assembles campaign progress.
//
// Honesty contract:
//   - If the backend returns 501 NOT_IMPLEMENTED (table missing), the caller
//     MUST surface BACKEND_REQUIRED — never fake task data.
//   - ANCHORED is only reported when both tx_hash is non-empty AND
//     block_number > 0; otherwise the server downgrades to PENDING_RECEIPT.
//   - REVOKE requires a non-empty reason. RETRY_FAILED only acts on
//     INSTALL_FAILED tasks. CLOSE requires all tasks to be terminal.
// ---------------------------------------------------------------------------

/**
 * GET /ota/campaigns/{campaignId}/tasks — paged install task list.
 *
 * Returns 501 NOT_IMPLEMENTED when ota_install_tasks table is missing — the
 * caller MUST surface BACKEND_REQUIRED in that case (no fake data).
 */
export function listCampaignTasks(
  campaignId: string,
  query: ListCampaignTasksQuery = {}
): Promise<ListCampaignTasksResponse> {
  return request<ListCampaignTasksResponse>({
    method: 'GET',
    url: `/ota/campaigns/${encodeURIComponent(campaignId)}/tasks`,
    params: query
  })
}

/**
 * GET /ota/campaigns/{campaignId}/ops-detail — aggregated campaign ops view.
 *
 * Returns 501 NOT_IMPLEMENTED when ota_install_tasks table is missing — the
 * caller MUST surface BACKEND_REQUIRED in that case.
 */
export function getCampaignOpsDetail(campaignId: string): Promise<CampaignOpsDetailResponse> {
  return request<CampaignOpsDetailResponse>({
    method: 'GET',
    url: `/ota/campaigns/${encodeURIComponent(campaignId)}/ops-detail`
  })
}

/**
 * POST /ota/campaigns/{campaignId}/actions — START / PAUSE / RESUME /
 * RETRY_FAILED / REVOKE / CLOSE.
 *
 * REVOKE requires a non-empty reason (400 otherwise). RETRY_FAILED only acts
 * on INSTALL_FAILED tasks (409 otherwise). CLOSE requires all tasks to be
 * terminal (409 otherwise).
 */
export function postCampaignAction(
  campaignId: string,
  body: CampaignActionRequest
): Promise<CampaignActionResponse> {
  return request<CampaignActionResponse>({
    method: 'POST',
    url: `/ota/campaigns/${encodeURIComponent(campaignId)}/actions`,
    data: body
  })
}
