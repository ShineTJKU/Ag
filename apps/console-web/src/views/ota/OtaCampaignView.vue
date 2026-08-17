<template>
  <DashboardLayout>
    <template #left>
      <div class="ota-campaign__left">
        <button
          class="back-btn"
          @click="goBack"
        >
          <span class="back-btn__arrow">&#8249;</span>
          <span>返回监控中心</span>
        </button>

        <BackendRequiredNotice
          v-if="opsBackendRequired"
          code="BACKEND_REQUIRED"
          message="OTA campaign ops-detail / tasks 返回 501，后端表未配置。执行 migration up46 后重试。"
        />

        <PanelCard
          title="Campaign 信息"
          :extra="campaign?.campaign_id"
        >
          <div
            v-if="campaign"
            class="campaign-info"
          >
            <div class="campaign-info__id">
              <span class="campaign-info__id-label">活动 ID</span>
              <span
                class="campaign-info__id-value"
                :title="campaign.campaign_id"
              >{{ campaign.campaign_id }}</span>
            </div>
            <div class="campaign-info__badges">
              <span
                class="badge"
                :style="{ color: statusColor, borderColor: statusColor }"
              >{{ statusText }}</span>
              <span
                class="badge"
                :style="{ color: strategyColor, borderColor: strategyColor }"
              >{{ strategyText }}</span>
            </div>
            <div class="campaign-info__grid">
              <div class="info-item">
                <span class="info-item__label">目标车辆数</span>
                <span class="info-item__value">{{ formatNumber(campaign.target_vehicles.length) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">活动策略</span>
                <span class="info-item__value">{{ strategyText }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">开始时间</span>
                <span class="info-item__value">{{ formatTime(campaign.started_at) || '--' }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">完成时间</span>
                <span class="info-item__value">{{ formatTime(campaign.completed_at) || '--' }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">关联固件</span>
                <span class="info-item__value info-item__value--mono">{{ campaign.release_id }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            --
          </div>
        </PanelCard>

        <!-- Operations -->
        <PanelCard title="Operations">
          <div class="ops-actions">
            <button
              v-if="canStart"
              class="action-btn action-btn--start"
              :disabled="actionLoading"
              @click="onStart"
            >
              {{ actionLoading ? '处理中...' : '启动活动' }}
            </button>
            <button
              v-if="canPause"
              class="action-btn action-btn--pause"
              :disabled="actionLoading"
              @click="onPause"
            >
              {{ actionLoading ? '处理中...' : '暂停活动' }}
            </button>
            <button
              v-if="canResume"
              class="action-btn action-btn--start"
              :disabled="actionLoading"
              @click="onResume"
            >
              恢复活动
            </button>
            <button
              v-if="canRetryFailed"
              class="action-btn action-btn--retry"
              :disabled="actionLoading"
              @click="onRetryFailed"
            >
              重试失败
            </button>
            <button
              v-if="canRevoke"
              class="action-btn action-btn--revoke"
              :disabled="actionLoading"
              @click="onRevoke"
            >
              撤销活动
            </button>
            <button
              v-if="canClose"
              class="action-btn action-btn--close"
              :disabled="actionLoading"
              @click="onClose"
            >
              关闭活动
            </button>
            <button
              class="action-btn action-btn--export"
              :disabled="!opsDetail"
              @click="onExportReport"
            >
              导出报告
            </button>
            <button
              v-if="opsDetail?.evidence?.latest_batch_id"
              class="action-btn action-btn--evidence"
              @click="onViewEvidence"
            >
              查看 Evidence
            </button>
          </div>
          <div
            v-if="!canStart && !canPause && !canResume && !canRevoke && !canClose"
            class="placeholder placeholder--compact"
          >
            当前状态无可执行操作
          </div>
        </PanelCard>

        <!-- Task Summary (from ops-detail) -->
        <PanelCard
          v-if="opsDetail"
          title="任务汇总"
        >
          <div class="ops-detail__grid">
            <div class="ops-stat">
              <span class="ops-stat__label">Total</span>
              <span class="ops-stat__value">{{ opsDetail.tasks.pending + opsDetail.tasks.running + opsDetail.tasks.success + opsDetail.tasks.failed + opsDetail.tasks.skipped + opsDetail.tasks.revoked }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Running</span>
              <span class="ops-stat__value ops-stat__value--info">{{ opsDetail.tasks.running }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Success</span>
              <span class="ops-stat__value ops-stat__value--success">{{ opsDetail.tasks.success }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Failed</span>
              <span class="ops-stat__value ops-stat__value--danger">{{ opsDetail.tasks.failed }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Pending</span>
              <span class="ops-stat__value">{{ opsDetail.tasks.pending }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Skipped</span>
              <span class="ops-stat__value">{{ opsDetail.tasks.skipped }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Revoked</span>
              <span class="ops-stat__value">{{ opsDetail.tasks.revoked }}</span>
            </div>
          </div>
        </PanelCard>

        <!-- Failure Summary -->
        <PanelCard
          v-if="opsDetail?.failures?.length"
          title="失败原因汇总"
        >
          <div class="ops-detail__failures">
            <div
              v-for="f in opsDetail.failures"
              :key="f.reason_code"
              class="ops-failure"
            >
              <ReasonCodeTag :code="f.reason_code" />
              <span class="ops-failure__count">x {{ f.count }}</span>
            </div>
          </div>
        </PanelCard>

        <!-- Evidence Summary -->
        <PanelCard
          v-if="opsDetail"
          title="证据汇总"
        >
          <div class="ops-detail__grid">
            <div class="ops-stat">
              <span class="ops-stat__label">Events</span>
              <span class="ops-stat__value">{{ opsDetail.evidence.events }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Anchored</span>
              <span class="ops-stat__value ops-stat__value--success">{{ opsDetail.evidence.anchored }}</span>
            </div>
            <div class="ops-stat">
              <span class="ops-stat__label">Pending</span>
              <span class="ops-stat__value ops-stat__value--warning">{{ opsDetail.evidence.pending_receipt }}</span>
            </div>
          </div>
          <div
            v-if="opsDetail.evidence.latest_batch_id"
            class="ops-detail__kv"
          >
            <span class="ops-detail__kv-label">Batch ID</span>
            <span class="ops-detail__kv-value ops-detail__kv-value--mono">{{ opsDetail.evidence.latest_batch_id }}</span>
          </div>
          <div
            v-if="opsDetail.evidence.latest_merkle_root"
            class="ops-detail__kv"
          >
            <span class="ops-detail__kv-label">Merkle Root</span>
            <span class="ops-detail__kv-value ops-detail__kv-value--mono">{{ opsDetail.evidence.latest_merkle_root }}</span>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="ota-campaign__center">
        <div
          v-if="isLoading && !campaign"
          class="state-box"
        >
          <div class="loader" />
          <span class="state-box__text">数据加载中...</span>
        </div>
        <div
          v-else-if="!campaign"
          class="state-box"
        >
          <span class="state-box__icon">&#9888;</span>
          <span class="state-box__text">未找到活动</span>
        </div>
        <template v-else>
          <BackendRequiredNotice
            v-if="opsBackendRequired"
            code="BACKEND_REQUIRED"
            message="安装任务表未配置，请执行 migration up46 后重试。"
          />

          <!-- Task Table with ALL required columns -->
          <PanelCard
            title="安装任务列表"
            :extra="tasksResp ? `${tasksResp.total} 条${isLegacyData ? ' (legacy / fallback)' : ''}` : ''"
          >
            <div
              v-if="opsBackendRequired"
              class="placeholder"
            >
              BACKEND_REQUIRED — 安装任务表未配置
            </div>
            <div
              v-else-if="tasksResp && tasksResp.items.length"
              class="task-list"
            >
              <div class="task-list__header">
                <span class="task-list__col task-list__col--vehicle">Vehicle / Gateway</span>
                <span class="task-list__col task-list__col--phase">Phase</span>
                <span class="task-list__col task-list__col--status">Status</span>
                <span class="task-list__col task-list__col--progress">Progress</span>
                <span class="task-list__col task-list__col--reason">Reason</span>
                <span class="task-list__col task-list__col--evidence">Evidence</span>
                <span class="task-list__col task-list__col--merkle">Merkle</span>
                <span class="task-list__col task-list__col--tx">Tx Hash</span>
                <span class="task-list__col task-list__col--blk">Block</span>
                <span class="task-list__col task-list__col--anchor">Anchor</span>
                <span class="task-list__col task-list__col--updated">Updated</span>
              </div>
              <div
                v-for="t in tasksResp.items"
                :key="t.task_id"
                class="task-list__row"
                :class="{ 'is-selected': selectedTaskId === t.task_id }"
                @click="selectedTaskId = t.task_id"
              >
                <div class="task-list__col task-list__col--vehicle">
                  <span class="task-list__vin">{{ t.vehicle_id }}</span>
                  <span class="task-list__gw">{{ t.gateway_id }}</span>
                </div>
                <span class="task-list__col task-list__col--phase">{{ t.phase }}</span>
                <span
                  class="task-list__col task-list__col--status"
                  :style="{ color: taskStatusColor(t) }"
                >{{ t.status }}</span>
                <span class="task-list__col task-list__col--progress">
                  <TaskProgressCell
                    :progress="t.progress"
                    :status="t.status"
                    :reason-code="t.reason_code"
                  />
                </span>
                <span class="task-list__col task-list__col--reason">
                  <ReasonCodeTag :code="t.reason_code" />
                  <span
                    v-if="t.error_message"
                    class="task-list__err"
                    :title="t.error_message"
                  >{{ t.error_message }}</span>
                </span>
                <span class="task-list__col task-list__col--evidence">
                  <EvidenceLink
                    v-if="t.evidence_id"
                    :evidence-id="t.evidence_id"
                  />
                  <span
                    v-else
                    class="task-list__ev task-list__ev--empty"
                  >--</span>
                </span>
                <span class="task-list__col task-list__col--merkle">
                  <span
                    v-if="t.merkle_root"
                    class="task-list__ev task-list__ev--mono"
                    :title="t.merkle_root"
                  >{{ truncateHash(t.merkle_root) }}</span>
                  <span
                    v-else
                    class="task-list__ev task-list__ev--empty"
                  >--</span>
                </span>
                <span class="task-list__col task-list__col--tx">
                  <span
                    v-if="t.tx_hash"
                    class="task-list__ev task-list__ev--mono"
                    :title="t.tx_hash"
                  >{{ truncateHash(t.tx_hash) }}</span>
                  <span
                    v-else
                    class="task-list__ev task-list__ev--empty"
                  >--</span>
                </span>
                <span class="task-list__col task-list__col--blk">
                  <span v-if="t.block_number != null && t.block_number > 0">
                    {{ t.block_number }}
                  </span>
                  <span
                    v-else
                    class="task-list__ev task-list__ev--empty"
                  >--</span>
                </span>
                <span class="task-list__col task-list__col--anchor">
                  <!-- Use AnchorStatusCell with honest display — evidence insert != ANCHORED -->
                  <AnchorStatusCell
                    :anchor-status="t.anchor_status"
                    :tx-hash="t.tx_hash"
                    :block-number="t.block_number"
                    :evidence-id="t.evidence_id"
                  />
                </span>
                <span class="task-list__col task-list__col--updated">
                  <span class="task-list__ev">{{ t.updated_at ? formatTimeShort(t.updated_at) : '--' }}</span>
                </span>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无安装任务
            </div>
          </PanelCard>

          <!-- Firmware Release Detail (kept for reference) -->
          <PanelCard
            title="固件发布详情"
            :extra="release ? formatVersion(release.version) : ''"
          >
            <div
              v-if="release"
              class="release-detail"
            >
              <div class="release-detail__badges">
                <span
                  class="badge"
                  :style="{ color: firmwareStatusColor, borderColor: firmwareStatusColor }"
                >{{ firmwareStatusText }}</span>
                <span
                  class="badge"
                  :style="{ color: '#4A9EFF', borderColor: '#4A9EFF' }"
                >{{ release.target_model || '--' }}</span>
              </div>
              <div class="release-detail__grid">
                <div class="info-item info-item--full">
                  <span class="info-item__label">发布标识</span>
                  <span class="info-item__value info-item__value--mono">{{ release.release_id }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">版本号</span>
                  <span class="info-item__value info-item__value--mono">{{ formatVersion(release.version) }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">发布者</span>
                  <span class="info-item__value">{{ release.publisher || '--' }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">包大小</span>
                  <span class="info-item__value">{{ formatBytes(release.package_size) }}</span>
                </div>
                <div class="info-item info-item--full">
                  <span class="info-item__label">Merkle 根</span>
                  <span class="info-item__value info-item__value--mono">{{ release.merkle_root || '--' }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无固件发布信息
            </div>
          </PanelCard>
        </template>
      </div>
    </template>

    <template #right>
      <div class="ota-campaign__right">
        <!-- Selected Task Detail -->
        <PanelCard
          title="任务详情"
          :extra="selectedTask ? selectedTask.task_id : '未选择'"
        >
          <div
            v-if="selectedTask"
            class="detail-list"
          >
            <div class="detail-row">
              <span>task_id</span><strong class="mono">{{ selectedTask.task_id }}</strong>
            </div>
            <div class="detail-row">
              <span>vehicle_id</span><strong class="mono">{{ selectedTask.vehicle_id }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_id</span><strong class="mono">{{ selectedTask.gateway_id }}</strong>
            </div>
            <div class="detail-row">
              <span>phase</span><strong>{{ selectedTask.phase }}</strong>
            </div>
            <div class="detail-row">
              <span>status</span><strong :style="{ color: taskStatusColor(selectedTask) }">{{ selectedTask.status }}</strong>
            </div>
            <div class="detail-row">
              <span>progress</span><strong>{{ selectedTask.progress }}%</strong>
            </div>
            <div class="detail-row">
              <span>reason_code</span>
              <strong><ReasonCodeTag :code="selectedTask.reason_code" /></strong>
            </div>
            <div
              v-if="selectedTask.error_message"
              class="detail-row"
            >
              <span>error</span><strong>{{ selectedTask.error_message }}</strong>
            </div>
            <div class="detail-row">
              <span>current_ver</span><strong class="mono">{{ selectedTask.current_version || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>target_ver</span><strong class="mono">{{ selectedTask.target_version || '--' }}</strong>
            </div>
          </div>
          <div
            v-else
            class="placeholder placeholder--compact"
          >
            从任务列表选择一条记录
          </div>
        </PanelCard>

        <!-- Evidence Detail for Selected Task -->
        <PanelCard
          title="证据详情"
          :extra="selectedTask ? (selectedTask.evidence_id || '无') : '未选择'"
        >
          <div
            v-if="selectedTask"
            class="detail-list"
          >
            <div class="detail-row">
              <span>evidence_id</span>
              <strong>
                <EvidenceLink
                  v-if="selectedTask.evidence_id"
                  :evidence-id="selectedTask.evidence_id"
                />
                <span v-else>--</span>
              </strong>
            </div>
            <div class="detail-row">
              <span>merkle_root</span><strong class="mono">{{ selectedTask.merkle_root || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>tx_hash</span><strong class="mono">{{ selectedTask.tx_hash || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>block_number</span><strong class="mono">{{ selectedTask.block_number ?? '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>anchor_status</span>
              <strong>
                <!-- AnchorStatusCell with honest display — evidence insert != ANCHORED -->
                <AnchorStatusCell
                  :anchor-status="selectedTask.anchor_status"
                  :tx-hash="selectedTask.tx_hash"
                  :block-number="selectedTask.block_number"
                  :evidence-id="selectedTask.evidence_id"
                  size="md"
                />
              </strong>
            </div>
          </div>
          <div
            v-else
            class="placeholder placeholder--compact"
          >
            选择任务后查看证据详情
          </div>
        </PanelCard>

        <!-- Audit Log for Selected Task -->
        <PanelCard
          title="审计日志"
          :extra="selectedTask ? selectedTask.task_id : '未选择'"
        >
          <div
            v-if="selectedTask"
            class="detail-list"
          >
            <div class="detail-row">
              <span>updated_at</span><strong class="mono">{{ selectedTask.updated_at || '--' }}</strong>
            </div>
          </div>
          <div
            v-else
            class="placeholder placeholder--compact"
          >
            选择任务后查看审计日志
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import ReasonCodeTag from '@/components/workflow/ReasonCodeTag.vue'
import TaskProgressCell from '@/components/workflow/TaskProgressCell.vue'
import OpsStatusSummary from '@/components/workflow/OpsStatusSummary.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import { useOtaStore } from '@/stores/ota.store'
import { formatTime, formatVersion, formatNumber, formatBytes } from '@/utils/format'
import { ApiError } from '@/api/http'
import { getCampaignOpsDetail, listCampaignTasks } from '@/api/ota'
import type {
  CampaignStatus,
  CampaignStrategy,
  FirmwareStatus,
  CampaignOpsDetailResponse,
  ListCampaignTasksResponse,
  InstallTaskItem
} from '@/types/api/ota'

const route = useRoute()
const router = useRouter()
const otaStore = useOtaStore()

const loading = ref(false)
const actionLoading = ref(false)

// --- Campaign Monitor aggregation state ---
const opsDetail = ref<CampaignOpsDetailResponse | null>(null)
const tasksResp = ref<ListCampaignTasksResponse | null>(null)
const opsBackendRequired = ref(false)
const selectedTaskId = ref<string | null>(null)

const campaignId = computed(() => route.params.campaignId as string)
const campaign = computed(() => otaStore.currentCampaign)
const isLoading = computed(() => loading.value)

const release = computed(() => {
  if (!campaign.value) return null
  return otaStore.releases.find((r) => r.release_id === campaign.value!.release_id) || null
})

const selectedTask = computed(() => {
  if (!selectedTaskId.value || !tasksResp.value) return null
  return tasksResp.value.items.find(t => t.task_id === selectedTaskId.value) ?? null
})

// isLegacyData: true when ops data comes from a fallback (non-ops primary) source
const isLegacyData = computed(() => !opsDetail.value && tasksResp.value !== null)

const CAMPAIGN_STATUS_LABELS: Record<CampaignStatus, string> = {
  CREATED: '已创建', STARTED: '进行中', PAUSED: '已暂停', COMPLETED: '已完成', REVOKED: '已撤销', FAILED: '失败', UNKNOWN: '未知'
}
const CAMPAIGN_STATUS_COLORS: Record<CampaignStatus, string> = {
  CREATED: '#F59E0B', STARTED: '#4A9EFF', PAUSED: '#F59E0B', COMPLETED: '#22C55E', REVOKED: '#EF4444', FAILED: '#EF4444', UNKNOWN: '#78909C'
}
const STRATEGY_LABELS: Record<CampaignStrategy, string> = {
  IMMEDIATE: '立即升级', STAGED: '分批升级', SCHEDULED: '定时升级'
}
const STRATEGY_COLORS: Record<CampaignStrategy, string> = {
  IMMEDIATE: '#EF4444', STAGED: '#F59E0B', SCHEDULED: '#4A9EFF'
}
const FIRMWARE_STATUS_LABELS: Record<FirmwareStatus, string> = {
  UPLOADED: '已上传', PUBLISHED: '已发布', ANCHORED: '已锚定', PARTIAL: '部分锚定', REVOKED: '已撤销'
}
const FIRMWARE_STATUS_COLORS: Record<FirmwareStatus, string> = {
  UPLOADED: '#F59E0B', PUBLISHED: '#4A9EFF', ANCHORED: '#22C55E', PARTIAL: '#F59E0B', REVOKED: '#EF4444'
}

const statusText = computed(() =>
  campaign.value ? CAMPAIGN_STATUS_LABELS[campaign.value.status] ?? campaign.value.status : '--'
)
const statusColor = computed(() =>
  campaign.value ? CAMPAIGN_STATUS_COLORS[campaign.value.status] ?? '#888888' : '#888888'
)
const strategyText = computed(() =>
  campaign.value ? STRATEGY_LABELS[campaign.value.strategy] ?? campaign.value.strategy : '--'
)
const strategyColor = computed(() =>
  campaign.value ? STRATEGY_COLORS[campaign.value.strategy] ?? '#888888' : '#888888'
)
const firmwareStatusText = computed(() =>
  release.value ? FIRMWARE_STATUS_LABELS[release.value.status] ?? release.value.status : '--'
)
const firmwareStatusColor = computed(() =>
  release.value ? FIRMWARE_STATUS_COLORS[release.value.status] ?? '#888888' : '#888888'
)

const canStart = computed(() => campaign.value?.status === 'CREATED')
const canPause = computed(() => campaign.value?.status === 'STARTED')
const canResume = computed(() => campaign.value?.status === 'PAUSED')
const canRevoke = computed(() =>
  campaign.value &&
  campaign.value.status !== 'REVOKED' &&
  campaign.value.status !== 'COMPLETED'
)
const canClose = computed(() =>
  campaign.value?.status === 'COMPLETED' || campaign.value?.status === 'FAILED'
)
const canRetryFailed = computed(() =>
  campaign.value?.status === 'STARTED' && (opsDetail.value?.tasks.failed ?? 0) > 0
)

function taskStatusColor(t: InstallTaskItem): string {
  // 只有 INSTALL_SUCCESS + 证据闭环 ANCHORED 才算真正成功（绿色）。
  // 安装成功但证据未闭环 → 琥珀色，提示等待锚定。
  if (t.status === 'INSTALL_SUCCESS') {
    if (t.anchor_status === 'ANCHORED' && t.tx_hash && (t.block_number ?? 0) > 0) {
      return '#22C55E'
    }
    return '#F59E0B'
  }
  switch (t.status) {
    case 'INSTALL_FAILED':
    case 'REVOKED': return '#EF4444'
    case 'RUNNING': return '#4A9EFF'
    case 'READY':
    case 'PRECHECKING': return '#F59E0B'
    case 'SKIPPED': return '#78909C'
    default: return '#888888'
  }
}

function formatTimeShort(iso: string): string {
  if (!iso) return '--'
  const d = new Date(iso)
  return `${d.getMonth() + 1}/${d.getDate()} ${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`
}

function truncateHash(hash: string): string {
  if (hash.length <= 16) return hash
  return hash.slice(0, 8) + '...' + hash.slice(-8)
}

function isNotImplemented(err: unknown): boolean {
  return err instanceof ApiError && (err.code === 'NOT_IMPLEMENTED' || err.status === 501)
}

/**
 * 统一展示操作失败信息（reason_code + message）
 *
 * 优先从 ApiError 取 code/message；兼容原始 axios 错误的 response.data 结构。
 */
function showError(err: unknown): void {
  console.error('操作失败:', err)
  if (err instanceof ApiError) {
    alert(`操作失败 [${err.code}]: ${err.message}`)
    return
  }
  const anyErr = err as { code?: string; message?: string; response?: { data?: { code?: string; message?: string } } }
  const reasonCode = anyErr?.code || anyErr?.response?.data?.code || 'UNKNOWN'
  const message = anyErr?.message || anyErr?.response?.data?.message || '操作失败'
  alert(`操作失败 [${reasonCode}]: ${message}`)
}

function goBack(): void {
  router.push('/dashboard')
}

async function onStart(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  actionLoading.value = true
  try {
    await otaStore.startCampaign(campaign.value.campaign_id)
  } finally {
    actionLoading.value = false
  }
}

async function onPause(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  actionLoading.value = true
  try {
    await otaStore.pauseCampaign(campaign.value.campaign_id)
  } finally {
    actionLoading.value = false
  }
}

async function onResume(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  actionLoading.value = true
  try {
    await otaStore.resumeCampaign(campaign.value.campaign_id)
  } catch (err) {
    showError(err)
  } finally {
    actionLoading.value = false
  }
}

async function onRevoke(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  // 撤销为不可逆操作，需输入撤销原因做二次确认
  const reason = window.prompt('确认撤销此活动？请输入撤销原因：', '')
  if (!reason || !reason.trim()) return
  actionLoading.value = true
  try {
    await otaStore.revokeCampaign(campaign.value.campaign_id, reason.trim())
  } catch (err) {
    showError(err)
  } finally {
    actionLoading.value = false
  }
}

async function onRetryFailed(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  // 重试所有失败任务为关键操作，需二次确认
  if (!window.confirm('确认重试所有失败任务？')) return
  actionLoading.value = true
  try {
    await otaStore.retryFailedTasks(campaign.value.campaign_id)
  } catch (err) {
    showError(err)
  } finally {
    actionLoading.value = false
  }
}

async function onClose(): Promise<void> {
  if (!campaign.value || actionLoading.value) return
  // 关闭活动要求所有任务已终态，需二次确认
  if (!window.confirm('确认关闭此活动？所有任务必须已终态。')) return
  actionLoading.value = true
  try {
    await otaStore.closeCampaign(campaign.value.campaign_id)
  } catch (err) {
    showError(err)
  } finally {
    actionLoading.value = false
  }
}

function onExportReport(): void {
  if (!opsDetail.value) return
  const data = JSON.stringify(opsDetail.value, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `campaign-${campaignId.value}-report.json`
  a.click()
  URL.revokeObjectURL(url)
}

function onViewEvidence(): void {
  if (!opsDetail.value?.evidence?.latest_batch_id) return
  // 跳转到证据链视图，并通过 query 传递 batch_id（路由 /audit/evidence 不带 :id 段）
  router.push({
    name: 'AuditEvidence',
    query: { batch_id: opsDetail.value.evidence.latest_batch_id }
  })
}

async function loadOpsAggregation(id: string): Promise<void> {
  const [opsResult, tasksResult] = await Promise.allSettled([
    getCampaignOpsDetail(id),
    listCampaignTasks(id, { limit: 100, offset: 0 })
  ])

  if (opsResult.status === 'fulfilled') {
    opsDetail.value = opsResult.value
  } else {
    if (isNotImplemented(opsResult.reason)) {
      opsBackendRequired.value = true
    }
    opsDetail.value = null
  }

  if (tasksResult.status === 'fulfilled') {
    tasksResp.value = tasksResult.value
  } else {
    if (isNotImplemented(tasksResult.reason)) {
      opsBackendRequired.value = true
    }
    tasksResp.value = null
  }
}

onMounted(async () => {
  loading.value = true
  const id = campaignId.value
  try {
    if (otaStore.campaigns.length === 0) {
      await otaStore.loadCampaigns().catch(() => {})
    }
    await Promise.allSettled([
      otaStore.loadCampaignDetail(id),
      otaStore.loadReleases()
    ])
    // Load backend aggregation in parallel — non-fatal on 501.
    await loadOpsAggregation(id)
  } finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ota-campaign {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-primary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base; align-self: flex-start;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); }
}

.campaign-info {
  @include flex(column, flex-start, stretch); gap: $spacing-sm;
  &__id {
    @include flex(row, flex-start, center); gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
  }
  &__id-label { font-size: $font-size-xs; color: $color-primary; font-weight: 600; letter-spacing: 1px; }
  &__id-value { font-family: $font-family-mono; font-size: $font-size-sm; color: $text-primary; @include text-ellipsis(1); }
  &__badges { @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs; }
  &__grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-xs $spacing-md; }
}

.ops-actions {
  @include flex(row, flex-start, center, $wrap: wrap);
  gap: $spacing-xs;
}

.action-btn {
  @include panel-bg; padding: $spacing-sm $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  font-size: $font-size-xs; cursor: pointer; transition: $transition-base;
  &--start { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--pause { color: $color-warning; border-color: rgba($color-warning, 0.4); }
  &--revoke { color: $color-danger; border-color: rgba($color-danger, 0.4); }
  &--close { color: $text-tertiary; border-color: rgba(136,136,136,0.4); }
  &--retry { color: #F59E0B; border-color: rgba(245,158,11,0.4); }
  &--export { color: $color-primary; border-color: rgba($color-primary, 0.3); }
  &--evidence { color: #B388FF; border-color: rgba(179,136,255,0.4); }
  &:hover:not(:disabled) { background: rgba($color-primary, 0.12); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.badge {
  display: inline-flex; align-items: center; padding: 2px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.info-item {
  @include flex(column, flex-start, flex-start); gap: 2px; min-width: 0;
  &--full { grid-column: 1 / -1; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-size: $font-size-sm; color: $text-secondary; @include text-ellipsis(1); max-width: 100%;
    &--mono { font-family: $font-family-mono; }
  }
}

.placeholder { @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled; }
.placeholder--compact { padding: $spacing-md 0; font-size: $font-size-xs; }

.state-box {
  @include flex-center; flex-direction: column; gap: $spacing-md; flex: 1;
  @include panel-bg; @include tech-corners($color-primary, 10px); border-radius: $radius-md;
  &__icon { font-size: 48px; color: $color-warning; }
  &__text { font-size: $font-size-base; color: $text-secondary; }
}

.loader {
  width: 36px; height: 36px; border: 2px solid rgba($color-primary, 0.2);
  border-top-color: $color-primary; border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

.release-detail {
  @include flex(column, flex-start, stretch); gap: $spacing-sm;
  &__badges { @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs; }
  &__grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-xs $spacing-md; }
}

.detail-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.detail-row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding: $spacing-xs 0;

  span {
    font-size: $font-size-xs;
    color: $text-tertiary;
    white-space: nowrap;
  }

  strong {
    font-size: $font-size-xs;
    color: $text-secondary;
    text-align: right;
    word-break: break-all;
  }
}

.mono { font-family: $font-family-mono; }

// --- Campaign Monitor aggregation styles ---
.ops-detail {
  &__grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(80px, 1fr));
    gap: $spacing-xs $spacing-sm;
  }

  &__kv {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
    padding: $spacing-xs 0;
    border-top: 1px dashed $border-color;
  }

  &__kv-label {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__kv-value {
    font-size: $font-size-xs;
    color: $text-secondary;
    @include text-ellipsis(1);

    &--mono {
      font-family: $font-family-mono;
    }
  }

  &__failures {
    @include flex(row, flex-start, center, $wrap: wrap);
    gap: $spacing-xs;
  }
}

.ops-stat {
  @include flex(column, center, center);
  gap: 2px;
  padding: $spacing-xs;
  background: rgba(255, 255, 255, 0.025);
  border-radius: $radius-sm;

  &__label {
    font-size: 10px;
    color: $text-tertiary;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-lg;
    color: $text-primary;

    &--success { color: $color-success; }
    &--danger  { color: $color-danger; }
    &--warning { color: $color-warning; }
    &--info    { color: $color-primary; }
  }
}

.ops-failure {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: 2px $spacing-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  border-radius: $radius-full;
  font-size: $font-size-xs;

  &__count {
    color: $text-tertiary;
  }
}

.task-list {
  @include flex(column, flex-start, stretch);
  gap: 0;

  &__header {
    display: grid;
    grid-template-columns: 1.2fr 0.7fr 0.7fr 1fr 0.8fr 0.9fr 0.9fr 0.8fr 0.5fr 1fr 0.8fr;
    gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-primary, 0.06);
    border-bottom: 1px solid $border-color;
    font-size: 10px;
    color: $text-tertiary;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  &__row {
    display: grid;
    grid-template-columns: 1.2fr 0.7fr 0.7fr 1fr 0.8fr 0.9fr 0.9fr 0.8fr 0.5fr 1fr 0.8fr;
    gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm;
    border-bottom: 1px dashed $border-color;
    align-items: center;
    font-size: $font-size-xs;
    cursor: pointer;
    transition: $transition-base;

    &:hover {
      background: rgba($color-primary, 0.04);
    }

    &.is-selected {
      background: rgba($color-primary, 0.09);
      box-shadow: inset 0 0 0 1px rgba($color-primary, 0.16);
    }
  }

  &__col {
    @include flex(column, flex-start, flex-start);
    gap: 2px;
    min-width: 0;
  }

  &__vin {
    font-family: $font-family-mono;
    color: $text-primary;
    @include text-ellipsis(1);
  }

  &__gw {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-tertiary;
    @include text-ellipsis(1);
  }

  &__err {
    font-size: 10px;
    color: $text-tertiary;
    @include text-ellipsis(1);
  }

  &__ev {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-secondary;
    @include text-ellipsis(1);

    &--empty { color: $text-disabled; }
    &--mono  { font-family: $font-family-mono; }
  }
}
</style>
