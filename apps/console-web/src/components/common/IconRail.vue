<template>
  <aside class="icon-rail">
    <div class="icon-rail__brand">
      <svg
        viewBox="0 0 24 24"
        width="20"
        height="20"
      >
        <path
          d="M12 2 L21 7 L21 17 L12 22 L3 17 L3 7 Z"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linejoin="round"
        />
        <path
          d="M12 7 L17 9.5 L17 14.5 L12 17 L7 14.5 L7 9.5 Z"
          fill="currentColor"
          opacity="0.18"
        />
        <circle
          cx="12"
          cy="12"
          r="2.2"
          fill="currentColor"
        />
      </svg>
    </div>

    <div class="icon-rail__divider" />

    <nav class="icon-rail__nav">
      <button
        v-for="item in items"
        :key="item.id"
        class="rail-item"
        :class="[
          { 'is-active': activeId === item.id, 'is-disabled': item.disabled },
          `rail-item--${item.tone || 'neutral'}`
        ]"
        :title="item.label"
        :aria-label="item.label"
        :disabled="item.disabled"
        type="button"
        @click="onClick(item)"
        @mouseenter="hoverId = item.id"
        @mouseleave="hoverId = null"
      >
        <span class="rail-item__icon">
          <AppIcon
            :name="item.icon"
            :size="18"
          />
        </span>
        <span
          v-if="item.dot"
          class="rail-item__dot"
        />
        <span
          v-if="item.badge"
          class="rail-item__badge"
        >{{ item.badge }}</span>
      </button>
    </nav>

    <div class="icon-rail__spacer" />

    <button
      class="rail-item rail-item--command"
      :class="{ 'is-open': commandOpen }"
      title="Command Palette (⌘K)"
      type="button"
      @click="$emit('openCommand')"
    >
      <AppIcon
        name="search"
        :size="16"
      />
      <span class="rail-item__kbd">⌘K</span>
    </button>

    <div
      class="icon-rail__user"
      :title="userName"
    >
      <span>{{ initial }}</span>
    </div>

    <Transition name="rail-tooltip">
      <div
        v-if="hoveredItem"
        class="rail-tooltip"
        :style="{ top: `${tooltipTop}px` }"
      >
        <div class="rail-tooltip__label">
          {{ hoveredItem.label }}
        </div>
        <div
          v-if="hoveredItem.hint"
          class="rail-tooltip__hint"
        >
          {{ hoveredItem.hint }}
        </div>
      </div>
    </Transition>
  </aside>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'

export interface RailItem {
  id: string
  icon: string
  label: string
  hint?: string
  tone?: 'primary' | 'success' | 'warning' | 'danger' | 'neutral'
  badge?: string
  dot?: boolean
  disabled?: boolean
  action: () => void
}

const props = withDefaults(
  defineProps<{
    items: RailItem[]
    activeId?: string
    userName?: string
    commandOpen?: boolean
  }>(),
  { userName: 'Admin' }
)

const emit = defineEmits<{
  openCommand: []
  navigate: [id: string]
}>()

const hoverId = ref<string | null>(null)
const hoveredItem = computed(() => props.items.find((i) => i.id === hoverId.value) ?? null)
const tooltipTop = computed(() => {
  const idx = props.items.findIndex((i) => i.id === hoverId.value)
  return idx < 0 ? 0 : 56 + idx * 48 + 14
})
const initial = computed(() => (props.userName || 'A').charAt(0).toUpperCase())

function onClick(item: RailItem) {
  if (item.disabled) return
  emit('navigate', item.id)
  item.action()
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.icon-rail {
  position: fixed;
  top: 56px;
  bottom: 56px;
  left: 0;
  width: 56px;
  z-index: 45;
  @include flex(column, flex-start, center);
  gap: 2px;
  padding: 6px 0;
  background: rgba(11, 15, 20, 0.88);
  -webkit-backdrop-filter: blur(18px);
  backdrop-filter: blur(18px);
  border-right: 1px solid $border-color;
  font-family: $font-family;

  &__brand {
    @include flex-center;
    width: 36px;
    height: 36px;
    color: $color-primary;
    background: $color-primary-muted;
    border: 1px solid rgba(74, 158, 255, 0.2);
    border-radius: $radius-md;
    margin-bottom: 4px;
  }
  &__divider {
    width: 24px;
    height: 1px;
    background: $border-color;
    margin: 4px 0 6px;
  }
  &__nav {
    @include flex(column, flex-start, center);
    gap: 2px;
    flex: 0 0 auto;
  }
  &__spacer { flex: 1; }
  &__user {
    @include flex-center;
    width: 32px;
    height: 32px;
    color: $color-primary;
    background: $color-primary-muted;
    border: 1px solid rgba(74, 158, 255, 0.18);
    border-radius: 50%;
    font-size: 12px;
    font-weight: 600;
    margin-top: 6px;
    cursor: pointer;
  }
}

.rail-item {
  position: relative;
  @include flex-center;
  width: 36px;
  height: 36px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: $radius-md;
  color: $text-tertiary;
  cursor: pointer;
  transition:
    background-color 200ms ease,
    border-color 200ms ease,
    color 200ms ease,
    transform 200ms cubic-bezier(0.4, 0, 0.2, 1);

  &:not(.is-disabled):hover {
    color: $text-primary;
    background: $bg-hover;
  }

  &.is-active {
    color: $color-primary;
    background: $color-primary-muted;
    border-color: rgba(74, 158, 255, 0.3);
  }

  &.is-disabled {
    opacity: 0.35;
    cursor: not-allowed;
  }

  &--primary.is-active { color: $color-primary; }
  &--success.is-active { color: $color-success; background: $color-success-muted; border-color: rgba(34, 197, 94, 0.3); }
  &--warning.is-active { color: $color-warning; background: $color-warning-muted; border-color: rgba(245, 158, 11, 0.3); }
  &--danger.is-active  { color: $color-danger;  background: $color-danger-muted;  border-color: rgba(239, 68, 68, 0.3); }

  &__icon {
    @include flex-center;
  }

  &__dot {
    position: absolute;
    top: 8px;
    right: 8px;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: $color-danger;
    box-shadow: 0 0 0 2px $bg-base;
    animation: rail-dot-pulse 1.6s ease-in-out infinite;
  }

  &__badge {
    position: absolute;
    top: 4px;
    right: 4px;
    min-width: 14px;
    height: 14px;
    padding: 0 4px;
    @include flex-center;
    background: $color-danger;
    color: #fff;
    font-size: 9px;
    font-weight: 600;
    border-radius: 7px;
    line-height: 1;
  }

  &__kbd {
    position: absolute;
    bottom: 2px;
    right: 2px;
    font-family: $font-family-mono;
    font-size: 8px;
    color: $text-muted;
    letter-spacing: 0.04em;
  }

  &--command {
    width: 36px;
    height: 36px;
    color: $text-tertiary;
    background: $bg-raised;
    border: 1px solid $border-color;
    &.is-open {
      color: $color-primary;
      border-color: rgba(74, 158, 255, 0.4);
      background: $color-primary-muted;
    }
    &:hover {
      color: $color-primary;
      border-color: $border-color-active;
    }
  }
}

.rail-tooltip {
  position: fixed;
  left: 64px;
  z-index: 50;
  @include flex(column, center, flex-start);
  gap: 2px;
  padding: 6px 10px;
  background: $bg-overlay;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  box-shadow: $shadow-md;
  pointer-events: none;
  white-space: nowrap;
  min-width: 120px;

  &__label {
    font-size: 12px;
    font-weight: 500;
    color: $text-primary;
    line-height: 1.2;
  }
  &__hint {
    font-size: 10px;
    color: $text-muted;
    line-height: 1.2;
  }
}

.rail-tooltip-enter-active, .rail-tooltip-leave-active {
  transition: opacity 120ms ease, transform 120ms ease;
}
.rail-tooltip-enter-from, .rail-tooltip-leave-to {
  opacity: 0;
  transform: translateX(-4px);
}

@keyframes rail-dot-pulse {
  0%, 100% { box-shadow: 0 0 0 2px $bg-base, 0 0 0 0 rgba(239, 68, 68, 0.5); }
  50%      { box-shadow: 0 0 0 2px $bg-base, 0 0 0 4px rgba(239, 68, 68, 0); }
}
</style>
