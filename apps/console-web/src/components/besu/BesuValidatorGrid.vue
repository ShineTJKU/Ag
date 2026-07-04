<template>
  <section class="validator-grid">
    <article
      v-for="validator in validators"
      :key="validator.id"
      class="validator-card"
      :class="`validator-card--${validator.status}`"
    >
      <header class="validator-card__header">
        <div class="validator-card__icon">
          V
        </div>
        <div>
          <h3>{{ validator.name }}</h3>
          <span>{{ validator.roleLabel }}</span>
        </div>
        <span
          class="status-pill"
          :class="`status-pill--${validator.status}`"
        >
          {{ statusText(validator.status) }}
        </span>
      </header>

      <dl class="validator-card__facts">
        <div>
          <dt>区块高度</dt>
          <dd>{{ formatMaybeNumber(validator.blockNumber) }}</dd>
        </div>
        <div>
          <dt>peer 数量</dt>
          <dd>{{ formatMaybeNumber(validator.peerCount) }}</dd>
        </div>
        <div>
          <dt>RPC 状态</dt>
          <dd :class="`fact-state fact-state--${validator.rpcStatus}`">
            {{ rpcText(validator.rpcStatus) }}
          </dd>
        </div>
        <div>
          <dt>共识角色</dt>
          <dd>{{ validator.consensusRole }}</dd>
        </div>
        <div>
          <dt>最近出块时间</dt>
          <dd>{{ formatTime(validator.latestBlockTime) || '--' }}</dd>
        </div>
        <div>
          <dt>最近 evidence batch</dt>
          <dd :title="validator.latestEvidenceBatch || ''">
            {{ validator.latestEvidenceBatch || '--' }}
          </dd>
        </div>
        <div class="validator-card__fact-wide">
          <dt>最近锚定 tx_hash</dt>
          <dd :title="validator.latestAnchorTxHash || ''">
            {{ shortHash(validator.latestAnchorTxHash) }}
          </dd>
        </div>
        <div class="validator-card__fact-wide">
          <dt>容器 / 服务名</dt>
          <dd :title="`${validator.containerName} / ${validator.serviceName}`">
            {{ validator.containerName }} / {{ validator.serviceName }}
          </dd>
        </div>
      </dl>
    </article>
  </section>
</template>

<script setup lang="ts">
import { formatNumber, formatTime } from '@/utils/format'
import type { BesuNodeStatus, BesuRpcStatus, BesuValidatorNode } from '@/types/api/besu'

defineProps<{
  validators: BesuValidatorNode[]
}>()

const STATUS_TEXT: Record<BesuNodeStatus, string> = {
  online: 'online',
  offline: 'offline',
  syncing: 'syncing',
  unknown: 'unknown'
}

const RPC_TEXT: Record<BesuRpcStatus, string> = {
  healthy: 'healthy',
  unhealthy: 'unhealthy',
  unknown: 'unknown'
}

function statusText(status: BesuNodeStatus): string {
  return STATUS_TEXT[status]
}

function rpcText(status: BesuRpcStatus): string {
  return RPC_TEXT[status]
}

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

.validator-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.validator-card {
  min-width: 0;
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  background: rgba(18, 24, 33, 0.78);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.3);

  &--online {
    border-color: rgba(34, 197, 94, 0.34);
  }

  &--offline {
    border-color: rgba(239, 68, 68, 0.34);
  }

  &--syncing {
    border-color: rgba(245, 158, 11, 0.34);
  }
}

.validator-card__header {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  align-items: center;
  gap: 9px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(74, 158, 255, 0.14);

  h3,
  span {
    display: block;
    overflow: hidden;
    margin: 0;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  h3 {
    color: #effcff;
    font-size: 14px;
  }

  span {
    margin-top: 3px;
    color: $text-tertiary;
    font-size: 11px;
  }
}

.validator-card__icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid rgba(74, 158, 255, 0.36);
  border-radius: 8px;
  color: #4A9EFF;
  font-family: Consolas, 'SFMono-Regular', monospace;
  background: rgba(74, 158, 255, 0.1);
}

.status-pill {
  padding: 3px 8px;
  border: 1px solid rgba(146, 162, 185, 0.32);
  border-radius: 999px;
  color: $text-tertiary;
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 10px;

  &--online {
    color: #22C55E;
    border-color: rgba(34, 197, 94, 0.4);
  }

  &--offline {
    color: #EF4444;
    border-color: rgba(239, 68, 68, 0.4);
  }

  &--syncing {
    color: #F59E0B;
    border-color: rgba(245, 158, 11, 0.4);
  }
}

.validator-card__facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 10px;
  margin: 10px 0 0;

  div {
    min-width: 0;
  }

  dt {
    color: $text-tertiary;
    font-size: 11px;
  }

  dd {
    overflow: hidden;
    margin: 3px 0 0;
    color: $text-secondary;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.validator-card__fact-wide {
  grid-column: 1 / -1;
}

.fact-state--healthy {
  color: #22C55E !important;
}

.fact-state--unhealthy {
  color: #EF4444 !important;
}

@media (max-width: 1440px) {
  .validator-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
