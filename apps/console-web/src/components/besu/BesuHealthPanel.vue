<template>
  <section class="besu-health">
    <header class="besu-health__header">
      <div>
        <span class="besu-health__eyebrow">QBFT network overview</span>
        <h2>{{ overview.networkName }}</h2>
      </div>
      <span
        class="health-badge"
        :class="`health-badge--${overview.networkHealth}`"
      >
        {{ healthText }}
      </span>
    </header>

    <div class="besu-health__grid">
      <div class="metric metric--wide">
        <span>共识机制</span>
        <strong>{{ overview.consensus || '--' }}</strong>
        <small>Permissioned validator set</small>
      </div>
      <div class="metric">
        <span>{{ overview.topologyMode === 'cloudchain' ? '本地链节点' : 'Validator 在线' }}</span>
        <strong>{{ validatorMetric }}</strong>
        <small>{{ overview.validatorSetAvailable ? '四节点联盟链' : '当前为单节点演示链' }}</small>
      </div>
      <div class="metric">
        <span>当前区块高度</span>
        <strong>{{ formatMaybeNumber(overview.currentBlockHeight) }}</strong>
        <small>block_number</small>
      </div>
      <div class="metric metric--wide">
        <span>最新锚定证据</span>
        <strong :title="overview.latestAnchorEvidence || ''">
          {{ overview.latestAnchorEvidence || '--' }}
        </strong>
        <small>{{ overview.latestAnchorEvidence ? 'Evidence batch' : '后端未返回锚定批次' }}</small>
      </div>
      <div class="metric metric--hash">
        <span>最新 tx_hash</span>
        <strong :title="overview.latestTxHash || ''">
          {{ shortHash(overview.latestTxHash) }}
        </strong>
        <small>{{ overview.latestTxHash ? '链上回执' : '后端未返回 tx_hash' }}</small>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatNumber } from '@/utils/format'
import type { BesuNetworkOverview } from '@/types/api/besu'

const props = defineProps<{
  overview: BesuNetworkOverview
}>()

const HEALTH_TEXT: Record<BesuNetworkOverview['networkHealth'], string> = {
  healthy: 'healthy',
  degraded: 'degraded',
  offline: 'offline',
  unknown: 'unknown'
}

const healthText = computed(() => HEALTH_TEXT[props.overview.networkHealth])
const validatorMetric = computed(() =>
  props.overview.validatorSetAvailable
    ? `${props.overview.onlineValidators} / ${props.overview.validatorCount}`
    : 'RPC online'
)

function formatMaybeNumber(value?: number): string {
  return typeof value === 'number' ? formatNumber(value) : '--'
}

function shortHash(hash?: string): string {
  if (!hash) return '--'
  if (hash.length <= 18) return hash
  return `${hash.slice(0, 10)}...${hash.slice(-6)}`
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.besu-health {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid rgba(74, 158, 255, 0.2);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(7, 26, 51, 0.9), rgba(7, 13, 32, 0.94)),
    radial-gradient(circle at 20% 0%, rgba(74, 158, 255, 0.16), transparent 35%);
}

.besu-health__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;

  h2 {
    margin: 4px 0 0;
    color: #e8fbff;
    font-size: 22px;
    line-height: 1.15;
  }
}

.besu-health__eyebrow {
  font-family: Consolas, 'SFMono-Regular', monospace;
  color: rgba(74, 158, 255, 0.78);
  font-size: 11px;
  text-transform: uppercase;
}

.health-badge {
  flex-shrink: 0;
  padding: 5px 10px;
  border: 1px solid rgba(146, 162, 185, 0.4);
  border-radius: 999px;
  color: rgba(215, 225, 240, 0.86);
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 11px;
  background: rgba(146, 162, 185, 0.1);

  &--healthy {
    color: #22C55E;
    border-color: rgba(34, 197, 94, 0.42);
    background: rgba(34, 197, 94, 0.08);
  }

  &--degraded {
    color: #F59E0B;
    border-color: rgba(245, 158, 11, 0.42);
    background: rgba(245, 158, 11, 0.08);
  }

  &--offline {
    color: #EF4444;
    border-color: rgba(239, 68, 68, 0.42);
    background: rgba(239, 68, 68, 0.08);
  }
}

.besu-health__grid {
  display: grid;
  grid-template-columns: 1.25fr repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.metric {
  min-width: 0;
  display: grid;
  gap: 5px;
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.16);
  border-radius: 8px;
  background: rgba(11, 15, 20, 0.66);

  span,
  small {
    color: $text-tertiary;
    font-size: 11px;
  }

  strong {
    overflow: hidden;
    color: #e8fbff;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 18px;
    line-height: 1.1;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &--hash {
    grid-column: span 2;
  }
}

@media (max-width: 1280px) {
  .besu-health__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .metric--hash {
    grid-column: span 1;
  }
}
</style>
