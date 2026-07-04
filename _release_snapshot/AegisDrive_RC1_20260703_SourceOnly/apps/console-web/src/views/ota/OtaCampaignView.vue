<template>
  <DashboardLayout>
    <template #left>
      <div class="ota-campaign__left">
        <button
          class="back-btn"
          @click="goBack"
        >
          <span class="back-btn__arrow">‹</span>
          <span>返回监控中心</span>
        </button>

        <PanelCard
          title="活动信息"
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

        <PanelCard title="活动操作">
          <div class="actions">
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
            <div
              v-if="!canStart && !canPause"
              class="placeholder"
            >
              当前状态无可执行操作
            </div>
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
          <span class="state-box__icon">⚠</span>
          <span class="state-box__text">未找到活动</span>
        </div>
        <template v-else>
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
                  <span class="info-item__label">目标车型</span>
                  <span class="info-item__value">{{ release.target_model || '--' }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">包大小</span>
                  <span class="info-item__value">{{ formatBytes(release.package_size) }}</span>
                </div>
                <div class="info-item info-item--full">
                  <span class="info-item__label">包名</span>
                  <span class="info-item__value info-item__value--mono">{{ release.package_name || '--' }}</span>
                </div>
                <div class="info-item info-item--full">
                  <span class="info-item__label">包哈希</span>
                  <span class="info-item__value info-item__value--mono">{{ release.package_hash || '--' }}</span>
                </div>
                <div class="info-item info-item--full">
                  <span class="info-item__label">Merkle 根</span>
                  <span class="info-item__value info-item__value--mono">{{ release.merkle_root || '--' }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">分块数量</span>
                  <span class="info-item__value">{{ formatNumber(release.chunk_count) }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">存储后端</span>
                  <span class="info-item__value">{{ release.storage_backend || '--' }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">有效期起</span>
                  <span class="info-item__value">{{ formatTime(release.valid_from) || '--' }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">有效期止</span>
                  <span class="info-item__value">{{ formatTime(release.valid_until) || '--' }}</span>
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

          <PanelCard
            title="升级进度"
            :extra="progress ? `${progress.overall_progress}%` : ''"
          >
            <div
              v-if="progress"
              class="upgrade-progress"
            >
              <div class="upgrade-progress__overall">
                <div class="upgrade-progress__overall-header">
                  <span class="upgrade-progress__overall-label">整体进度</span>
                  <span class="upgrade-progress__overall-value">{{ progress.overall_progress }}%</span>
                </div>
                <div class="progress-bar">
                  <div
                    class="progress-bar__fill"
                    :style="{ width: `${progress.overall_progress}%` }"
                  />
                </div>
                <div class="upgrade-progress__stats">
                  <div class="upgrade-progress__stat">
                    <span class="upgrade-progress__stat-label">总数</span>
                    <span class="upgrade-progress__stat-value">{{ formatNumber(progress.total) }}</span>
                  </div>
                  <div class="upgrade-progress__stat">
                    <span class="upgrade-progress__stat-label">已完成</span>
                    <span
                      class="upgrade-progress__stat-value"
                      style="color: #22C55E"
                    >{{ formatNumber(progress.completed) }}</span>
                  </div>
                  <div class="upgrade-progress__stat">
                    <span class="upgrade-progress__stat-label">进行中</span>
                    <span
                      class="upgrade-progress__stat-value"
                      style="color: #4A9EFF"
                    >{{ formatNumber(progress.in_progress) }}</span>
                  </div>
                  <div class="upgrade-progress__stat">
                    <span class="upgrade-progress__stat-label">失败</span>
                    <span
                      class="upgrade-progress__stat-value"
                      style="color: #EF4444"
                    >{{ formatNumber(progress.failed) }}</span>
                  </div>
                </div>
              </div>
              <div class="upgrade-progress__phases">
                <div
                  v-for="phase in phases"
                  :key="phase.key"
                  class="phase"
                >
                  <div class="phase__header">
                    <span
                      class="phase__dot"
                      :style="{ background: phaseColor(phase.status) }"
                    />
                    <span
                      class="phase__label"
                      :style="{ color: phaseColor(phase.status) }"
                    >{{ phase.label }}</span>
                    <span class="phase__percent">{{ phase.progress }}%</span>
                  </div>
                  <div class="progress-bar">
                    <div
                      class="progress-bar__fill"
                      :style="{ width: `${phase.progress}%`, background: phaseColor(phase.status) }"
                    />
                  </div>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无进度数据
            </div>
          </PanelCard>
        </template>
      </div>
    </template>

    <template #right>
      <div class="ota-campaign__right">
        <PanelCard
          title="授权范围"
          :extra="campaign ? `${formatNumber(campaign.target_vehicles.length)} 辆` : '0 辆'"
        >
          <div
            v-if="campaign?.target_vehicles.length"
            class="vehicle-list"
          >
            <div
              v-for="vehicleId in campaign.target_vehicles"
              :key="vehicleId"
              class="vehicle-list__item"
            >
              <div class="vehicle-list__header">
                <span
                  class="vehicle-list__vin"
                  :title="vehicleId"
                >{{ vehicleId }}</span>
                <span
                  class="badge"
                  style="color: #22C55E; border-color: #22C55E;"
                >AUTHORIZED</span>
              </div>
              <div class="vehicle-list__meta">
                <span class="vehicle-list__model">{{ release?.target_model || '--' }}</span>
                <span class="vehicle-list__id">{{ campaign.release_id }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无授权车辆
          </div>
        </PanelCard>

        <PanelCard title="活动状态">
          <div class="closure-box">
            <div class="closure-box__row">
              <span>Campaign</span>
              <strong>{{ statusText }}</strong>
              <code>{{ campaign?.campaign_id || '--' }}</code>
            </div>
            <div class="closure-box__row">
              <span>Release</span>
              <strong>{{ firmwareStatusText }}</strong>
              <code>{{ campaign?.release_id || '--' }}</code>
            </div>
            <div class="closure-box__row">
              <span>整体进度</span>
              <strong>{{ progress ? `${progress.overall_progress}%` : '--' }}</strong>
              <code>{{ progress ? `${formatNumber(progress.completed)}/${formatNumber(progress.total)}` : '--' }}</code>
            </div>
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
import { useOtaStore } from '@/stores/ota.store'
import { formatTime, formatVersion, formatNumber, formatBytes } from '@/utils/format'
import { formatUpgradePhase } from '@/services/ota.service'
import type { CampaignStatus, CampaignStrategy, FirmwareStatus } from '@/types/api/ota'

const route = useRoute()
const router = useRouter()
const otaStore = useOtaStore()

const loading = ref(false)
const actionLoading = ref(false)

const campaignId = computed(() => route.params.campaignId as string)
const campaign = computed(() => otaStore.currentCampaign)
const isLoading = computed(() => loading.value)

const release = computed(() => {
  if (!campaign.value) return null
  return otaStore.releases.find((r) => r.release_id === campaign.value!.release_id) || null
})

const progress = computed(() => campaign.value?.progress || otaStore.upgradeProgress || null)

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

const canStart = computed(() => campaign.value?.status === 'CREATED' || campaign.value?.status === 'PAUSED')
const canPause = computed(() => campaign.value?.status === 'STARTED')

const phases = computed(() => {
  const p = progress.value
  if (!p) return []
  return [
    { key: 'download', progress: p.download_progress, ...formatUpgradePhase('download', p.download_progress) },
    { key: 'install', progress: p.install_progress, ...formatUpgradePhase('install', p.install_progress) },
    { key: 'verify', progress: p.verify_progress, ...formatUpgradePhase('verify', p.verify_progress) },
    { key: 'reboot', progress: p.reboot_progress, ...formatUpgradePhase('reboot', p.reboot_progress) }
  ]
})

function phaseColor(status: 'pending' | 'active' | 'completed' | 'failed'): string {
  const map: Record<string, string> = {
    pending: '#888888', active: '#4A9EFF', completed: '#22C55E', failed: '#EF4444'
  }
  return map[status] ?? '#888888'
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

.actions { @include flex(column, flex-start, stretch); gap: $spacing-sm; }

.action-btn {
  @include panel-bg; padding: $spacing-sm $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  font-size: $font-size-sm; cursor: pointer; transition: $transition-base;
  &--start { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--pause { color: $color-warning; border-color: rgba($color-warning, 0.4); }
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

.upgrade-progress {
  @include flex(column, flex-start, stretch); gap: $spacing-md;
  &__overall {
    @include flex(column, flex-start, stretch); gap: $spacing-sm;
    padding: $spacing-sm; background: rgba($color-primary, 0.06);
    border: 1px solid $border-color; border-radius: $radius-sm;
  }
  &__overall-header { @include flex(row, space-between, center); }
  &__overall-label { font-size: $font-size-sm; color: $text-secondary; }
  &__overall-value { font-family: $font-family-mono; font-size: $font-size-lg; color: $color-primary; }
  &__stats { @include flex(row, space-between, center); gap: $spacing-sm; }
  &__stat { @include flex(column, center, center); gap: 2px; flex: 1; }
  &__stat-label { font-size: $font-size-xs; color: $text-tertiary; }
  &__stat-value { font-family: $font-family-mono; font-size: $font-size-base; color: $text-primary; }
  &__phases { @include flex(column, flex-start, stretch); gap: $spacing-sm; }
}

.progress-bar {
  width: 100%; height: 6px; background: rgba(255, 255, 255, 0.06);
  border-radius: $radius-full; overflow: hidden;
  &__fill {
    height: 100%; background: $color-primary; border-radius: $radius-full;
    transition: width 0.4s ease;
  }
}

.phase {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  &__header { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }
  &__label { font-size: $font-size-sm; font-weight: 600; }
  &__percent { margin-left: auto; font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
}

.vehicle-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs; max-height: 100%; overflow-y: auto; @include custom-scrollbar;
  &__item {
    @include flex(column, flex-start, stretch); gap: $spacing-xs; padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm; border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__vin { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); }
  &__meta { @include flex(row, flex-start, center); gap: $spacing-sm; }
  &__model { font-size: $font-size-xs; color: $text-tertiary; }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
  &__version { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__version-current { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
  &__version-arrow { font-size: $font-size-xs; color: $color-primary; }
  &__version-target { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-success; }
}

.closure-box {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;

  &__row {
    display: grid;
    grid-template-columns: 0.8fr 0.7fr 1.6fr;
    gap: $spacing-xs;
    align-items: center;
    padding: $spacing-xs $spacing-sm;
    border-left: 2px solid rgba($color-success, 0.45);
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.025);

    &.is-planned {
      border-left-color: rgba($color-warning, 0.55);
      background: rgba($color-warning, 0.035);
    }

    span {
      color: $text-secondary;
      font-size: $font-size-xs;
    }

    strong {
      color: $color-primary;
      font-family: $font-family-mono;
      font-size: 10px;
    }

    code {
      color: $text-tertiary;
      font-family: $font-family-mono;
      font-size: 10px;
      @include text-ellipsis(1);
    }
  }
}
</style>
