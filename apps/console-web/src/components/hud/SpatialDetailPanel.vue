<template>
  <Transition name="panel-slide">
    <div
      v-if="visible"
      class="spatial-detail"
      :style="panelStyle"
    >
      <header class="spatial-detail__header">
        <span class="spatial-detail__name">{{ nodeLabel }}</span>
        <button
          class="spatial-detail__close"
          @click="$emit('close')"
        >
          ×
        </button>
      </header>

      <div class="spatial-detail__body">
        <div class="detail-status">
          <span
            class="status-dot"
            :class="`status-${nodeStatus}`"
          />
          <span class="status-label">{{ nodeStatusLabel }}</span>
        </div>

        <div
          v-if="nodeModules.length"
          class="detail-modules"
        >
          <span class="detail-modules__title">内部模块</span>
          <div class="module-list">
            <span
              v-for="mod in nodeModules"
              :key="mod"
              class="module-tag"
            >{{ mod }}</span>
          </div>
        </div>

        <div class="detail-api">
          <span class="detail-api__label">API Binding</span>
          <code class="detail-api__value">{{ nodeApiBinding }}</code>
        </div>

        <div class="detail-status-binding">
          <span class="detail-status-binding__label">Status Binding</span>
          <code class="detail-status-binding__value">{{ nodeStatusBinding }}</code>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { SECURITY_NODES } from '@/three/config/securityNodes.config'

const props = defineProps<{
  nodeId: string
  panelPosition: { x: number; y: number }
}>()

defineEmits<{
  close: []
}>()

const visible = computed(() => props.nodeId !== null)

const nodeConfig = computed(() =>
  SECURITY_NODES.find(n => n.id === props.nodeId)
)

const nodeLabel = computed(() => nodeConfig.value?.label ?? props.nodeId)
const nodeStatus = computed(() => 'normal') // TODO: wire to store
const nodeStatusLabel = computed(() => '运行正常')
const nodeModules = computed(() => nodeConfig.value?.internalModules ?? [])
const nodeApiBinding = computed(() => nodeConfig.value?.apiBinding ?? '--')
const nodeStatusBinding = computed(() => nodeConfig.value?.statusBinding ?? '--')

const panelStyle = computed(() => {
  // Position panel near the 3D node's screen projection
  // Clamp to viewport bounds
  const x = Math.min(Math.max(props.panelPosition.x, 20), window.innerWidth - 340)
  const y = Math.min(Math.max(props.panelPosition.y, 100), window.innerHeight - 300)
  return {
    left: `${x}px`,
    top: `${y}px`
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.spatial-detail {
  position: fixed;
  z-index: 45;
  width: 320px;
  max-height: 400px;
  display: flex;
  flex-direction: column;
  background: rgba(5, 10, 20, 0.88);
  -webkit-backdrop-filter: blur(12px);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(74, 158, 255, 0.4);
  border-radius: $radius-md;
  box-shadow: 0 0 24px rgba(74, 158, 255, 0.15), 0 8px 32px rgba(0, 0, 0, 0.4);
  overflow: hidden;

  // Tech corners decoration
  &::before,
  &::after {
    content: '';
    position: absolute;
    width: 14px;
    height: 14px;
    border-color: rgba(74, 158, 255, 0.6);
    border-style: solid;
  }

  &::before {
    top: -1px;
    left: -1px;
    border-width: 2px 0 0 2px;
    border-radius: $radius-md 0 0 0;
  }

  &::after {
    bottom: -1px;
    right: -1px;
    border-width: 0 2px 2px 0;
    border-radius: 0 0 $radius-md 0;
  }

  &__header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    border-bottom: 1px solid rgba(74, 158, 255, 0.15);
    background: linear-gradient(90deg, rgba(74, 158, 255, 0.08), transparent);
  }

  &__name {
    font-size: 15px;
    font-weight: bold;
    color: $color-primary;
    text-shadow: 0 0 8px rgba(74, 158, 255, 0.4);
  }

  &__close {
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 18px;
    color: $text-tertiary;
    background: transparent;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    cursor: pointer;
    transition: all 0.2s ease;

    &:hover {
      color: $color-danger;
      border-color: $color-danger;
    }
  }

  &__body {
    padding: 12px 16px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    overflow-y: auto;
  }
}

.detail-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: $color-success;
  box-shadow: 0 0 8px $color-success;

  &.status-upgrading { background: $color-warning; animation: alarmBlink 1.5s infinite; }
  &.status-abnormal { background: $color-danger; animation: alarmBlink 1s infinite; }
  &.status-offline { background: $color-info; }
}

.status-label {
  font-size: 13px;
  color: $text-secondary;
}

.detail-modules {
  &__title {
    display: block;
    font-size: 11px;
    color: $text-tertiary;
    margin-bottom: 6px;
    letter-spacing: 1px;
  }
}

.module-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.module-tag {
  padding: 3px 8px;
  font-size: 11px;
  color: rgba(74, 158, 255, 0.9);
  background: rgba(74, 158, 255, 0.08);
  border: 1px solid rgba(74, 158, 255, 0.2);
  border-radius: 4px;
}

.detail-api, .detail-status-binding {
  &__label {
    display: block;
    font-size: 11px;
    color: $text-tertiary;
    letter-spacing: 1px;
    margin-bottom: 4px;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: 12px;
    color: rgba(74, 158, 255, 0.8);
    background: rgba(74, 158, 255, 0.06);
    padding: 4px 8px;
    border-radius: 4px;
    display: inline-block;
  }
}

.panel-slide-enter-active,
.panel-slide-leave-active {
  transition: opacity 0.25s ease, transform 0.25s ease;
}

.panel-slide-enter-from,
.panel-slide-leave-to {
  opacity: 0;
  transform: translateY(8px) scale(0.95);
}
</style>
