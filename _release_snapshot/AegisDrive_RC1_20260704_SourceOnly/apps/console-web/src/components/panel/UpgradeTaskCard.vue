<template>
  <PanelCard title="当前升级任务">
    <template #extra>
      <span
        class="task-status"
        :class="`task-status--${campaignState.tone}`"
      >
        <span class="task-status__dot" />
        {{ campaignState.text }}
      </span>
    </template>

    <div class="task-card">
      <div class="task-card__hero">
        <div class="task-card__hero-main">
          <span class="task-card__label">升级批次</span>
          <span class="task-card__value task-card__value--headline">{{ campaignIdText }}</span>
        </div>
        <div class="task-card__hero-side">
          <span class="task-card__label">升级包名称</span>
          <span
            class="task-card__package"
            :title="packageNameText"
          >{{ packageNameText }}</span>
        </div>
      </div>

      <div class="task-card__grid">
        <div class="metric-item">
          <span class="metric-item__label">当前任务</span>
          <span class="metric-item__value">{{ currentTaskText }}</span>
        </div>
        <div class="metric-item">
          <span class="metric-item__label">升级策略</span>
          <span class="metric-item__value">{{ strategyText }}</span>
        </div>
        <div class="metric-item">
          <span class="metric-item__label">升级车辆数</span>
          <span class="metric-item__value">{{ totalVehiclesText }}</span>
        </div>
        <div class="metric-item">
          <span class="metric-item__label">已完成数</span>
          <span class="metric-item__value metric-item__value--success">{{ completedText }}</span>
        </div>
        <div class="metric-item">
          <span class="metric-item__label">失败数</span>
          <span class="metric-item__value metric-item__value--danger">{{ failedText }}</span>
        </div>
        <div class="metric-item">
          <span class="metric-item__label">执行时间</span>
          <span class="metric-item__value">{{ startedAtText }}</span>
        </div>
        <div class="metric-item metric-item--wide">
          <span class="metric-item__label">预计完成时间</span>
          <span class="metric-item__value">{{ etaText }}</span>
        </div>
        <div class="metric-item metric-item--wide">
          <span class="metric-item__label">版本信息</span>
          <span
            class="metric-item__value"
            :title="versionText"
          >{{ versionText }}</span>
        </div>
      </div>

      <div class="task-card__footer">
        <div class="summary-chip">
          <span class="summary-chip__name">进行中</span>
          <span class="summary-chip__value">{{ inProgressText }}</span>
        </div>
        <div class="summary-chip">
          <span class="summary-chip__name">目标车型</span>
          <span class="summary-chip__value">{{ targetModelText }}</span>
        </div>
      </div>
    </div>
  </PanelCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import { useOtaStore } from '@/stores/ota.store'
import { formatNumber, formatTime, formatVersion } from '@/utils/format'
import type { OtaCampaign, FirmwareRelease } from '@/types/api/ota'

const otaStore = useOtaStore()

const campaign = computed<OtaCampaign | null>(() => {
  return otaStore.currentCampaign ?? otaStore.activeCampaigns[0] ?? otaStore.campaigns[0] ?? null
})

const release = computed<FirmwareRelease | null>(() => {
  if (!campaign.value) return otaStore.releases[0] ?? null
  return otaStore.releases.find((item) => item.release_id === campaign.value?.release_id) ?? otaStore.releases[0] ?? null
})

const progress = computed(() => campaign.value?.progress ?? otaStore.upgradeProgress ?? null)

const STRATEGY_LABELS: Record<string, string> = {
  IMMEDIATE: '立即执行',
  STAGED: '分批灰度',
  SCHEDULED: '定时执行'
}

const STATUS_META: Record<string, { text: string; tone: 'idle' | 'running' | 'warning' | 'success' }> = {
  CREATED: { text: '待启动', tone: 'idle' },
  STARTED: { text: '执行中', tone: 'running' },
  PAUSED: { text: '已暂停', tone: 'warning' },
  COMPLETED: { text: '已完成', tone: 'success' },
  REVOKED: { text: '已撤销', tone: 'warning' }
}

const campaignState = computed(() => {
  if (!campaign.value) return { text: '待下发', tone: 'idle' as const }
  return STATUS_META[campaign.value.status] ?? { text: campaign.value.status, tone: 'idle' as const }
})

const currentTaskText = computed(() => {
  if (!campaign.value && !release.value) return '暂无升级任务'
  return `${release.value?.target_model ?? '目标车型未定义'} OTA 下发`
})

const campaignIdText = computed(() => campaign.value?.campaign_id ?? '--')
const packageNameText = computed(() => release.value?.package_name ?? release.value?.original_file_name ?? '--')
const strategyText = computed(() => {
  const strategy = campaign.value?.strategy
  return strategy ? (STRATEGY_LABELS[strategy] ?? strategy) : '--'
})
const totalVehiclesText = computed(() => formatNumber(progress.value?.total ?? campaign.value?.target_vehicles?.length ?? 0))
const completedText = computed(() => formatNumber(progress.value?.completed ?? 0))
const failedText = computed(() => formatNumber(progress.value?.failed ?? 0))
const inProgressText = computed(() => formatNumber(progress.value?.in_progress ?? 0))
const startedAtText = computed(() => formatTime(campaign.value?.started_at) || '--')
const targetModelText = computed(() => release.value?.target_model ?? '--')
const versionText = computed(() => {
  const version = release.value?.version
  const releaseId = release.value?.release_id
  if (!version && !releaseId) return '--'
  return `${formatVersion(version)} / ${releaseId ?? '--'}`
})

const etaText = computed(() => {
  const activeCampaign = campaign.value
  const activeProgress = progress.value
  if (!activeCampaign?.started_at) return '--'
  if (!activeProgress) return '--'
  if (activeCampaign.completed_at) return formatTime(activeCampaign.completed_at) || '--'
  const total = activeProgress.total ?? 0
  const done = (activeProgress.completed ?? 0) + (activeProgress.failed ?? 0)
  if (total <= 0 || done <= 0) return '--'
  const startedAt = new Date(activeCampaign.started_at).getTime()
  if (Number.isNaN(startedAt)) return '--'
  const elapsed = Date.now() - startedAt
  if (elapsed <= 0) return '--'
  const estimatedTotal = elapsed / (done / total)
  return formatTime(new Date(startedAt + estimatedTotal)) || '--'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.task-status {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: 2px $spacing-sm;
  border-radius: $radius-full;
  border: 1px solid transparent;
  font-size: $font-size-xs;

  &__dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }

  &--idle {
    color: $text-tertiary;
    border-color: rgba(255, 255, 255, 0.12);
    background: rgba(255, 255, 255, 0.05);
  }

  &--running {
    color: $color-primary;
    border-color: rgba($color-primary, 0.35);
    background: rgba($color-primary, 0.1);

    .task-status__dot {
      box-shadow: 0 0 10px currentColor;
      animation: breathing 1.8s infinite;
    }
  }

  &--warning {
    color: $color-warning;
    border-color: rgba($color-warning, 0.35);
    background: rgba($color-warning, 0.1);
  }

  &--success {
    color: $color-success;
    border-color: rgba($color-success, 0.35);
    background: rgba($color-success, 0.1);
  }
}

.task-card {
  display: flex;
  flex-direction: column;
  gap: $spacing-md;
  height: 100%;

  &__hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
    gap: $spacing-sm;
  }

  &__hero-main,
  &__hero-side {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    padding: $spacing-sm $spacing-md;
    border: 1px solid $border-color;
    border-radius: $radius-md;
    background: linear-gradient(135deg, rgba($color-primary, 0.1), rgba(255, 255, 255, 0.02));
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
    letter-spacing: 1px;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;

    &--headline {
      font-size: $font-size-xl;
      color: $color-primary-light;
      @include text-glow($color-primary, 0.32);
    }
  }

  &__package {
    font-size: $font-size-sm;
    color: $text-primary;
    line-height: 1.5;
    @include text-ellipsis(2);
  }

  &__grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: $spacing-sm;
  }

  &__footer {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: $spacing-sm;
  }
}

.metric-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.06);

  &--wide {
    background: rgba($color-primary, 0.05);
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
    @include text-ellipsis(1);

    &--success {
      color: $color-success;
    }

    &--danger {
      color: $color-danger;
    }
  }
}

.summary-chip {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
  min-width: 0;
  padding: $spacing-sm $spacing-md;
  border-radius: $radius-md;
  background: rgba(5, 8, 23, 0.45);
  border: 1px solid $border-color;

  &__name {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
    @include text-ellipsis(1);
  }
}

@keyframes breathing {
  0%,
  100% {
    opacity: 0.75;
    transform: scale(0.95);
  }
  50% {
    opacity: 1;
    transform: scale(1.15);
  }
}
</style>
