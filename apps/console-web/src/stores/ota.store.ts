/**
 * AegisDrive 3D 数字孪生前端 - OTA Store
 *
 * 管理固件发布列表、OTA 活动列表、当前活动详情与升级进度，
 * 提供固件/活动加载、进度刷新（轮询）、活动启停等能力。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as otaService from '@/services/ota.service'
import { campaignService } from '@/services/ota.service'
import { postCampaignAction, getCampaignOpsDetail } from '@/api/ota'
import type {
  FirmwareRelease,
  OtaCampaign,
  CampaignProgress,
  CampaignActionResponse,
  CampaignOpsDetailResponse
} from '@/types/api/ota'

export const useOtaStore = defineStore('ota', () => {
  const releases = ref<FirmwareRelease[]>([])
  const campaigns = ref<OtaCampaign[]>([])
  const currentCampaign = ref<OtaCampaign | null>(null)
  const upgradeProgress = ref<CampaignProgress | null>(null)
  const isLoading = ref(false)
  const error = ref<Error | null>(null)

  const activeCampaigns = computed(() =>
    campaigns.value.filter((c) => c.status === 'STARTED')
  )
  const overallProgress = computed(() => {
    if (!upgradeProgress.value) return 0
    return otaService.calculateOverallProgress(upgradeProgress.value)
  })

  /** 加载固件列表 */
  async function loadReleases() {
    releases.value = await otaService.getReleases()
  }

  /** 加载 Campaign 列表 */
  async function loadCampaigns() {
    campaigns.value = await campaignService.list()
  }

  /** 加载当前 Campaign 详情 */
  async function loadCampaignDetail(campaignId: string) {
    currentCampaign.value = await campaignService.detail(campaignId)
    if (currentCampaign.value?.progress) {
      upgradeProgress.value = currentCampaign.value.progress
    }
  }

  /** 刷新升级进度（轮询用） */
  async function refreshProgress(campaignId: string) {
    try {
      const campaign = await campaignService.detail(campaignId)
      error.value = null
      if (campaign.progress) {
        upgradeProgress.value = campaign.progress
        currentCampaign.value = campaign
      }
    } catch (err) {
      error.value = err as Error
      // API 失败 → 标记进度不可用，不沿用旧数据推导安装成功
      if (currentCampaign.value) {
        currentCampaign.value = { ...currentCampaign.value, status: 'UNKNOWN' as const }
      }
      // 清除旧进度数据，避免基于旧 progress=100 推导 INSTALLED
      upgradeProgress.value = null
    }
  }

  /** 启动 Campaign */
  async function startCampaign(campaignId: string) {
    currentCampaign.value = await campaignService.start(campaignId)
  }

  /** 暂停 Campaign */
  async function pauseCampaign(campaignId: string) {
    currentCampaign.value = await campaignService.pause(campaignId)
  }

  /**
   * 恢复 Campaign（RESUME）
   *
   * 仅对 PAUSED 状态的活动有效。成功后刷新 currentCampaign。
   * 失败时抛出 ApiError，由调用方处理 reason_code。
   */
  async function resumeCampaign(campaignId: string): Promise<CampaignActionResponse> {
    const resp = await postCampaignAction(campaignId, { action: 'RESUME' })
    await loadCampaignDetail(campaignId)
    return resp
  }

  /**
   * 撤销 Campaign（REVOKE）
   *
   * 必须提供非空 reason（后端 400 校验）。成功后刷新 currentCampaign。
   * 失败时抛出 ApiError，由调用方处理 reason_code。
   */
  async function revokeCampaign(campaignId: string, reason: string): Promise<CampaignActionResponse> {
    const resp = await postCampaignAction(campaignId, { action: 'REVOKE', reason })
    await loadCampaignDetail(campaignId)
    return resp
  }

  /**
   * 重试所有失败任务（RETRY_FAILED）
   *
   * 仅对存在 INSTALL_FAILED 任务的活动有效（后端 409 校验）。成功后刷新 currentCampaign。
   * 失败时抛出 ApiError，由调用方处理 reason_code。
   */
  async function retryFailedTasks(campaignId: string): Promise<CampaignActionResponse> {
    const resp = await postCampaignAction(campaignId, { action: 'RETRY_FAILED' })
    await loadCampaignDetail(campaignId)
    return resp
  }

  /**
   * 关闭 Campaign（CLOSE）
   *
   * 要求所有任务已处于终态（后端 409 校验）。成功后刷新 currentCampaign。
   * 失败时抛出 ApiError，由调用方处理 reason_code。
   */
  async function closeCampaign(campaignId: string): Promise<CampaignActionResponse> {
    const resp = await postCampaignAction(campaignId, { action: 'CLOSE' })
    await loadCampaignDetail(campaignId)
    return resp
  }

  /**
   * 导出 Campaign 报告
   *
   * 拉取 ops-detail 聚合数据并以 JSON 形式返回，调用方可将其转为 Blob 下载。
   * 失败时抛出 ApiError，由调用方处理 reason_code。
   */
  async function exportCampaignReport(campaignId: string): Promise<CampaignOpsDetailResponse> {
    return await getCampaignOpsDetail(campaignId)
  }

  return {
    releases, campaigns, currentCampaign, upgradeProgress, isLoading, error,
    activeCampaigns, overallProgress,
    loadReleases, loadCampaigns, loadCampaignDetail, refreshProgress,
    startCampaign, pauseCampaign,
    resumeCampaign, revokeCampaign, retryFailedTasks, closeCampaign, exportCampaignReport
  }
})
