<template>
  <PanelCard
    title="OTA 进度中心"
    :extra="overallText"
  >
    <div class="progress-center">
      <div class="progress-center__summary">
        <div class="summary-main">
          <div
            class="summary-main__ring"
            :style="ringStyle"
          >
            <div class="summary-main__ring-core">
              <span class="summary-main__percent">{{ overallText }}</span>
              <span class="summary-main__caption">总进度</span>
            </div>
          </div>
          <div class="summary-main__info">
            <div class="summary-main__row">
              <span class="summary-main__label">活跃升级流</span>
              <span class="summary-main__value">{{ activeFlowCountText }}</span>
            </div>
            <div class="summary-main__row">
              <span class="summary-main__label">完成 / 失败</span>
              <span class="summary-main__value">{{ completedSummaryText }}</span>
            </div>
            <div class="summary-main__row">
              <span class="summary-main__label">当前阶段</span>
              <span class="summary-main__value">{{ leadingPhaseText }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="phase-grid">
        <article
          v-for="phase in phaseCards"
          :key="phase.key"
          class="phase-card"
          :class="[`phase-card--${phase.status}`, { 'phase-card--highlight': phase.highlight }]"
        >
          <div class="phase-card__header">
            <span class="phase-card__name">{{ phase.label }}</span>
            <span class="phase-card__percent">{{ phase.percentText }}</span>
          </div>
          <div class="phase-card__bar">
            <div
              class="phase-card__bar-fill"
              :style="{ width: `${phase.percent}%` }"
            />
          </div>
          <div class="phase-card__meta">
            <span>{{ phase.metaText }}</span>
            <span>{{ phase.statusText }}</span>
          </div>
        </article>
      </div>
    </div>
  </PanelCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import { useOtaStore } from '@/stores/ota.store'
import { useSceneStore } from '@/stores/scene.store'
import { formatUpgradePhase } from '@/services/ota.service'
import type { UpgradePhase, UpgradeFlowState } from '@/types/three'

interface PhaseCard {
  key: UpgradePhase
  label: string
  percent: number
  percentText: string
  status: 'pending' | 'active' | 'completed' | 'failed'
  statusText: string
  metaText: string
  highlight: boolean
}

const otaStore = useOtaStore()
const sceneStore = useSceneStore()

const activeFlows = computed(() => sceneStore.upgradeFlows.filter((flow) => flow.active))
const overallProgress = computed(() => {
  const storeProgress = otaStore.upgradeProgress?.overall_progress ?? otaStore.currentCampaign?.progress?.overall_progress
  if (typeof storeProgress === 'number' && storeProgress > 0) return clamp(storeProgress)
  const fromPhases = phaseProgressMap.value
  const values = Object.values(fromPhases)
  if (!values.length) return 0
  return Math.round(values.reduce((sum, item) => sum + item, 0) / values.length)
})

const phaseFlowMap = computed<Record<UpgradePhase, UpgradeFlowState[]>>(() => ({
  download: activeFlows.value.filter((flow) => flow.phase === 'download'),
  install: activeFlows.value.filter((flow) => flow.phase === 'install'),
  verify: activeFlows.value.filter((flow) => flow.phase === 'verify'),
  reboot: activeFlows.value.filter((flow) => flow.phase === 'reboot')
}))

const phaseProgressMap = computed<Record<UpgradePhase, number>>(() => {
  const progress = otaStore.upgradeProgress
  return {
    download: resolvePhaseProgress('download', progress?.download_progress, phaseFlowMap.value.download),
    install: resolvePhaseProgress('install', progress?.install_progress, phaseFlowMap.value.install),
    verify: resolvePhaseProgress('verify', progress?.verify_progress, phaseFlowMap.value.verify),
    reboot: resolvePhaseProgress('reboot', progress?.reboot_progress, phaseFlowMap.value.reboot)
  }
})

const phaseCards = computed<PhaseCard[]>(() => {
  const leadingPhase = detectLeadingPhase(activeFlows.value)
  const progress = otaStore.upgradeProgress
  const failed = progress?.failed ?? 0

  return (['download', 'install', 'verify', 'reboot'] as UpgradePhase[]).map((key) => {
    const percent = phaseProgressMap.value[key]
    const phaseInfo = formatUpgradePhase(key, percent)
    const flows = phaseFlowMap.value[key]
    let status = phaseInfo.status
    if (key === 'verify' && failed > 0 && percent < 100) {
      status = 'failed'
    }

    return {
      key,
      label: phaseInfo.label,
      percent,
      percentText: `${percent}%`,
      status,
      statusText: buildStatusText(status),
      metaText: flows.length > 0 ? `${flows.length} 路活跃流` : buildIdleMeta(progress, key),
      highlight: leadingPhase === key
    }
  })
})

const overallText = computed(() => `${overallProgress.value}%`)
const activeFlowCountText = computed(() => `${activeFlows.value.length} 路`)
const completedSummaryText = computed(() => {
  const progress = otaStore.upgradeProgress ?? otaStore.currentCampaign?.progress
  return `${progress?.completed ?? 0} / ${progress?.failed ?? 0}`
})
const leadingPhaseText = computed(() => {
  const leading = detectLeadingPhase(activeFlows.value)
  if (!leading) return '待命'
  return phaseCards.value.find((item) => item.key === leading)?.label ?? '待命'
})

const ringStyle = computed(() => ({
  background: `conic-gradient(rgba(74, 158, 255, 0.92) 0deg, rgba(74, 158, 255, 0.95) ${overallProgress.value * 3.6}deg, rgba(255, 255, 255, 0.08) ${overallProgress.value * 3.6}deg, rgba(255, 255, 255, 0.08) 360deg)`
}))

function resolvePhaseProgress(
  phase: UpgradePhase,
  campaignProgress: number | undefined,
  flows: UpgradeFlowState[]
): number {
  if (typeof campaignProgress === 'number' && campaignProgress > 0) return clamp(campaignProgress)
  if (flows.length === 0) return typeof campaignProgress === 'number' ? clamp(campaignProgress) : 0
  const total = flows.reduce((sum, item) => sum + clamp(item.progress), 0)
  const average = Math.round(total / flows.length)
  if (phase === 'download' && average === 0 && flows.some((item) => item.active)) return 1
  return clamp(average)
}

function detectLeadingPhase(flows: UpgradeFlowState[]): UpgradePhase | null {
  const order: UpgradePhase[] = ['reboot', 'verify', 'install', 'download']
  for (const phase of order) {
    if (flows.some((flow) => flow.phase === phase)) return phase
  }
  return null
}

function buildStatusText(status: PhaseCard['status']): string {
  if (status === 'completed') return '已完成'
  if (status === 'active') return '执行中'
  if (status === 'failed') return '异常'
  return '待执行'
}

function buildIdleMeta(progress: typeof otaStore.upgradeProgress, phase: UpgradePhase): string {
  if (!progress) return '暂无数据'
  const total = progress.total ?? 0
  if (total <= 0) return '目标 0 台'
  const phaseLabel = phase === 'download' ? '下发中' : phase === 'install' ? '安装中' : phase === 'verify' ? '校验中' : '重启中'
  return `${phaseLabel} ${progress.in_progress ?? 0} 台`
}

function clamp(value: number): number {
  return Math.max(0, Math.min(100, Math.round(value)))
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.progress-center {
  display: flex;
  flex-direction: column;
  gap: $spacing-md;
  height: 100%;

  &__summary {
    padding: $spacing-sm;
    border-radius: $radius-md;
    border: 1px solid rgba($color-primary, 0.16);
    background: linear-gradient(180deg, rgba($color-primary, 0.08), rgba(255, 255, 255, 0.02));
  }
}

.summary-main {
  display: grid;
  grid-template-columns: 136px minmax(0, 1fr);
  gap: $spacing-md;
  align-items: center;

  &__ring {
    position: relative;
    width: 128px;
    height: 128px;
    padding: 10px;
    border-radius: 50%;
    box-shadow: 0 0 26px rgba($color-primary, 0.14);
    animation: pulseRing 2.8s ease-in-out infinite;
  }

  &__ring-core {
    @include flex(column, center, center);
    width: 100%;
    height: 100%;
    border-radius: 50%;
    background: radial-gradient(circle at center, rgba(26, 32, 80, 0.98), rgba(11, 15, 20, 0.95));
    border: 1px solid rgba($color-primary, 0.16);
  }

  &__percent {
    font-family: $font-family-mono;
    font-size: $font-size-2xl;
    color: $color-primary-light;
  }

  &__caption {
    margin-top: 4px;
    font-size: $font-size-xs;
    color: $text-tertiary;
    letter-spacing: 1px;
  }

  &__info {
    display: grid;
    gap: $spacing-sm;
  }

  &__row {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
    min-width: 0;
    padding: $spacing-sm $spacing-md;
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.03);
    border: 1px solid rgba(255, 255, 255, 0.06);
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
  }
}

.phase-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: $spacing-sm;
}

.phase-card {
  display: flex;
  flex-direction: column;
  gap: $spacing-sm;
  padding: $spacing-sm $spacing-md;
  border-radius: $radius-md;
  border: 1px solid rgba(255, 255, 255, 0.06);
  background: rgba(255, 255, 255, 0.025);
  transition: transform $transition-base, border-color $transition-base, box-shadow $transition-base;

  &--highlight {
    transform: translateY(-1px);
    border-color: rgba($color-primary, 0.28);
    box-shadow: 0 0 18px rgba($color-primary, 0.1);
  }

  &--active {
    .phase-card__percent {
      color: $color-primary-light;
    }

    .phase-card__bar-fill {
      background: linear-gradient(90deg, $color-primary, $color-primary-light);
      box-shadow: 0 0 12px rgba($color-primary, 0.3);
    }
  }

  &--completed {
    .phase-card__percent,
    .phase-card__meta {
      color: $color-success;
    }

    .phase-card__bar-fill {
      background: linear-gradient(90deg, rgba($color-success, 0.82), $color-success);
    }
  }

  &--failed {
    border-color: rgba($color-danger, 0.2);

    .phase-card__percent,
    .phase-card__meta {
      color: $color-danger;
    }

    .phase-card__bar-fill {
      background: linear-gradient(90deg, rgba($color-danger, 0.7), $color-danger);
    }
  }

  &__header {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
  }

  &__name {
    font-size: $font-size-sm;
    color: $text-primary;
  }

  &__percent {
    font-family: $font-family-mono;
    font-size: $font-size-lg;
    color: $text-primary;
  }

  &__bar {
    position: relative;
    height: 8px;
    border-radius: $radius-full;
    background: rgba(255, 255, 255, 0.08);
    overflow: hidden;
  }

  &__bar-fill {
    height: 100%;
    border-radius: inherit;
    background: linear-gradient(90deg, rgba($color-primary, 0.32), rgba($color-primary, 0.65));
    transition: width 0.6s ease;
  }

  &__meta {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
    font-size: $font-size-xs;
    color: $text-tertiary;
  }
}

@keyframes pulseRing {
  0%,
  100% {
    transform: scale(0.98);
    filter: brightness(0.96);
  }
  50% {
    transform: scale(1);
    filter: brightness(1.06);
  }
}
</style>
