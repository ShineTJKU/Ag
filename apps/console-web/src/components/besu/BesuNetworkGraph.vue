<template>
  <section class="network-graph">
    <header class="network-graph__header">
      <div>
        <span>permissioned topology</span>
        <strong>{{ overview.validatorSetAvailable ? 'Besu QBFT 四节点联盟链' : 'Besu CloudChain 单节点演示链' }}</strong>
      </div>
      <small>{{ validatorSummary }}</small>
    </header>

    <svg
      class="network-graph__canvas"
      viewBox="0 0 980 320"
      role="img"
      aria-label="Besu 四节点联盟链拓扑"
    >

      <line
        v-for="node in nodes"
        :key="`line-${node.id}`"
        class="graph-line"
        :class="`graph-line--${node.status}`"
        x1="490"
        y1="162"
        :x2="node.x"
        :y2="node.y"
      />

      <g class="graph-core">
        <circle
          cx="490"
          cy="162"
          r="54"
        />
        <text
          x="490"
          y="154"
          text-anchor="middle"
        >QBFT</text>
        <text
          x="490"
          y="178"
          text-anchor="middle"
          class="graph-core__sub"
        >consensus</text>
      </g>

      <g
        v-for="node in nodes"
        :key="node.id"
        class="graph-node"
        :class="`graph-node--${node.status}`"
        :transform="`translate(${node.x - 88}, ${node.y - 46})`"
      >
        <rect
          width="176"
          height="92"
          rx="8"
        />
        <circle
          cx="28"
          cy="28"
          r="13"
        />
        <text
          x="52"
          y="30"
          class="graph-node__name"
        >{{ node.name }}</text>
        <text
          x="16"
          y="58"
          class="graph-node__role"
        >{{ node.roleLabel }}</text>
        <text
          x="16"
          y="77"
          class="graph-node__meta"
        >{{ nodeStatusText(node.status) }} · {{ formatMaybeNumber(node.blockNumber) }}</text>
      </g>
    </svg>

    <div class="network-graph__legend">
      <span><i class="legend-dot legend-dot--online" />online</span>
      <span><i class="legend-dot legend-dot--syncing" />syncing</span>
      <span><i class="legend-dot legend-dot--offline" />offline</span>
      <span><i class="legend-dot legend-dot--unknown" />unknown</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatNumber } from '@/utils/format'
import type { BesuNetworkOverview, BesuNodeStatus, BesuValidatorNode } from '@/types/api/besu'

const props = defineProps<{
  validators: BesuValidatorNode[]
  overview: BesuNetworkOverview
}>()

const POSITIONS = [
  { x: 180, y: 84 },
  { x: 800, y: 84 },
  { x: 180, y: 240 },
  { x: 800, y: 240 }
]

const nodes = computed(() =>
  props.validators.map((validator, index) => ({
    ...validator,
    x: POSITIONS[index]?.x ?? 490,
    y: POSITIONS[index]?.y ?? 162
  }))
)

const validatorSummary = computed(() =>
  props.overview.validatorSetAvailable
    ? `${props.overview.onlineValidators} / ${props.overview.validatorCount} validators online`
    : 'RPC online · validator set not enabled in this demo stack'
)

const NODE_STATUS_TEXT: Record<BesuNodeStatus, string> = {
  online: 'online',
  offline: 'offline',
  syncing: 'syncing',
  unknown: 'unknown'
}

function nodeStatusText(status: BesuNodeStatus): string {
  return NODE_STATUS_TEXT[status]
}

function formatMaybeNumber(value?: number): string {
  return typeof value === 'number' ? `#${formatNumber(value)}` : '#--'
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.network-graph {
  display: grid;
  gap: 8px;
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  background:
    radial-gradient(circle at center, rgba(74, 158, 255, 0.1), transparent 36%),
    rgba(5, 12, 27, 0.82);
}

.network-graph__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;

  span,
  small {
    color: $text-tertiary;
    font-size: 11px;
  }

  span {
    display: block;
    font-family: Consolas, 'SFMono-Regular', monospace;
    text-transform: uppercase;
  }

  strong {
    display: block;
    margin-top: 3px;
    color: $text-primary;
    font-size: 15px;
  }
}

.network-graph__canvas {
  width: 100%;
  aspect-ratio: 980 / 320;
  min-height: 250px;
}

.graph-line {
  stroke: rgba(146, 162, 185, 0.36);
  stroke-width: 2;
  stroke-dasharray: 7 7;

  &--online {
    stroke: rgba(34, 197, 94, 0.62);
  }

  &--syncing {
    stroke: rgba(245, 158, 11, 0.62);
  }

  &--offline {
    stroke: rgba(239, 68, 68, 0.58);
  }
}

.graph-core {
  circle {
    fill: rgba(74, 158, 255, 0.13);
    stroke: rgba(74, 158, 255, 0.68);
    stroke-width: 2;
  }

  text {
    fill: #e8fbff;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 20px;
    font-weight: 700;
  }

  .graph-core__sub {
    fill: rgba(215, 245, 255, 0.6);
    font-size: 11px;
    font-weight: 400;
  }
}

.graph-node {
  rect {
    fill: rgba(18, 24, 33, 0.94);
    stroke: rgba(74, 158, 255, 0.32);
    stroke-width: 1.5;
  }

  circle {
    fill: rgba(74, 158, 255, 0.16);
    stroke: rgba(74, 158, 255, 0.72);
  }

  text {
    fill: #e8fbff;
    font-family: Consolas, 'SFMono-Regular', monospace;
  }

  &--online {
    rect,
    circle {
      stroke: rgba(34, 197, 94, 0.58);
    }
  }

  &--syncing {
    rect,
    circle {
      stroke: rgba(245, 158, 11, 0.58);
    }
  }

  &--offline {
    rect,
    circle {
      stroke: rgba(239, 68, 68, 0.58);
    }
  }
}

.graph-node__name {
  font-size: 13px;
  font-weight: 700;
}

.graph-node__role {
  font-size: 12px;
}

.graph-node__meta {
  fill: rgba(215, 245, 255, 0.62) !important;
  font-size: 11px;
}

.network-graph__legend {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  color: $text-tertiary;
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 11px;

  span {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
}

.legend-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: rgba(146, 162, 185, 0.7);

  &--online { background: #22C55E; }
  &--syncing { background: #F59E0B; }
  &--offline { background: #EF4444; }
}
</style>
