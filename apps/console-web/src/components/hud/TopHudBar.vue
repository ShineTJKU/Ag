<template>
  <header
    class="top-hud"
    :class="{ 'is-pulse': pulse }"
  >
    <!-- 左侧：品牌 + 核心指标 -->
    <div class="top-hud__left">
      <div class="top-hud__brand">
        <div class="top-hud__logo">
          <svg
            viewBox="0 0 24 24"
            width="16"
            height="16"
          >
            <path
              d="M12 2 L21 7 L21 17 L12 22 L3 17 L3 7 Z"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
              stroke-linejoin="round"
            />
            <circle
              cx="12"
              cy="12"
              r="2.4"
              fill="currentColor"
            />
          </svg>
        </div>
        <div class="top-hud__brand-text">
          <span class="top-hud__logo-text">AegisDrive</span>
          <span class="top-hud__sub-text">{{ projectBranding.consoleTitle }}</span>
        </div>
      </div>

      <span class="top-hud__divider" />

      <div class="top-hud__metrics">
        <div
          class="metric-chip"
          :class="`metric-chip--${chainStatus ? 'success' : 'danger'}`"
          :title="chainStatus ? 'Besu QBFT connected' : 'Besu offline'"
        >
          <span class="metric-chip__dot" />
          <span class="metric-chip__label">Besu</span>
          <span class="metric-chip__value">{{ chainStatus ? 'ON' : 'OFF' }}</span>
        </div>
        <div
          class="metric-chip"
          :title="`在线车辆 ${onlineVehicles}`"
        >
          <AppIcon
            name="car"
            :size="12"
            class="metric-chip__icon"
          />
          <span class="metric-chip__label">在线</span>
          <span class="metric-chip__value">{{ animatedVehicles }}</span>
        </div>
        <div
          class="metric-chip"
          :title="`活跃任务 ${activeTasks}`"
        >
          <AppIcon
            name="activity"
            :size="12"
            class="metric-chip__icon"
          />
          <span class="metric-chip__label">任务</span>
          <span class="metric-chip__value">{{ animatedTasks }}</span>
        </div>
      </div>
    </div>

    <!-- 中间：阶段时间线（紧凑） -->
    <div class="top-hud__center">
      <div class="flow-bar">
        <span class="flow-bar__mode">{{ currentModeLabel }}</span>
        <span
          class="flow-bar__phase"
          :title="phaseMessage"
        >
          <span
            class="flow-bar__phase-dot"
            :class="{ 'is-attack': isAttackPhase }"
          />
          <span class="flow-bar__phase-text">{{ phaseMessage }}</span>
        </span>
        <div class="flow-bar__track">
          <div
            class="flow-bar__fill"
            :style="{ width: `${progress}%` }"
          />
        </div>
        <span class="flow-bar__index">{{ phaseIndex + 1 }} / {{ totalPhases }}</span>
      </div>
    </div>

    <!-- 右侧：⌘K + 用户 -->
    <div class="top-hud__right">
      <button
        class="cmd-trigger"
        type="button"
        @click="$emit('openCommand')"
      >
        <AppIcon
          name="search"
          :size="13"
        />
        <span class="cmd-trigger__label">搜索命令、节点…</span>
        <span class="cmd-trigger__shortcut">
          <kbd>⌘</kbd><kbd>K</kbd>
        </span>
      </button>

      <div
        v-if="authStore.isAuthenticated"
        class="user-pill"
      >
        <span class="user-pill__avatar">{{ initial }}</span>
        <span class="user-pill__name">{{ authStore.displayName }}</span>
        <button
          class="user-pill__logout"
          title="退出登录"
          @click="handleLogout"
        >
          <AppIcon
            name="x"
            :size="11"
          />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth.store'
import { projectBranding } from '@/config/projectBranding.config'
import AppIcon from '@/components/common/AppIcon.vue'
import { useAnimatedNumber } from '@/composables/useAnimatedNumber'
import { DEMO_MODE_LABELS, type DemoMode } from '@/three/modules/DemoModeManager'

const props = defineProps<{
  onlineVehicles: number
  activeTasks: number
  chainStatus: boolean
  currentPhase: string | null
  phaseMessage: string
  phaseIndex: number
  totalPhases: number
  currentMode: DemoMode
  isAttackPhase: boolean
}>()

defineEmits<{ openCommand: [] }>()

const authStore = useAuthStore()
const router = useRouter()
const initial = computed(() => (authStore.displayName || 'A').charAt(0).toUpperCase())
const currentModeLabel = computed(() => DEMO_MODE_LABELS[props.currentMode])

// 数字平滑滚动
const animatedVehicles = useAnimatedNumber(() => props.onlineVehicles, { duration: 700 })
const animatedTasks = useAnimatedNumber(() => props.activeTasks, { duration: 700 })

// 数字 pulse（变化时高亮一次）
const pulse = ref(false)
let pulseTimer: number | null = null
watch([animatedVehicles, animatedTasks], () => {
  pulse.value = true
  if (pulseTimer) clearTimeout(pulseTimer)
  pulseTimer = window.setTimeout(() => { pulse.value = false }, 600)
})

const progress = computed(() => {
  return Math.max(0, Math.min(100, ((props.phaseIndex + 1) / Math.max(props.totalPhases, 1)) * 100))
})

async function handleLogout() {
  await authStore.logout()
  router.push('/login')
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.top-hud {
  position: fixed;
  top: 0; left: 0; right: 0;
  height: 48px;
  z-index: 50;
  @include flex(row, space-between, center);
  padding: 0 $spacing-base;
  background: rgba(11, 15, 20, 0.82);
  -webkit-backdrop-filter: blur(20px);
  backdrop-filter: blur(20px);
  border-bottom: 1px solid $border-color;
  gap: $spacing-base;
  font-family: $font-family;

  &.is-pulse { box-shadow: inset 0 -1px 0 rgba(74, 158, 255, 0.35); }

  &__left {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    flex-shrink: 0;
    min-width: 0;
  }
  &__center {
    flex: 1;
    @include flex(row, center, center);
    min-width: 0;
    padding: 0 $spacing-sm;
  }
  &__right {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
    flex-shrink: 0;
  }

  &__brand {
    @include flex(row, flex-start, center);
    gap: 6px;
  }
  &__logo {
    @include flex-center;
    width: 24px;
    height: 24px;
    color: $color-primary;
    background: $color-primary-muted;
    border: 1px solid rgba(74, 158, 255, 0.2);
    border-radius: $radius-sm;
  }
  &__brand-text {
    @include flex(column, center, flex-start);
    gap: 0;
  }
  &__logo-text {
    font-size: 13px;
    font-weight: 700;
    color: $text-primary;
    letter-spacing: -0.1px;
    line-height: 1.1;
  }
  &__sub-text {
    font-size: 10px;
    color: $text-muted;
    letter-spacing: 0.2px;
    line-height: 1;
  }
  &__divider {
    width: 1px;
    height: 20px;
    background: $border-color;
  }
  &__metrics {
    @include flex(row, flex-start, center);
    gap: 4px;
  }
}

.metric-chip {
  @include flex(row, flex-start, center);
  gap: 4px;
  height: 24px;
  padding: 0 8px;
  font-size: 11px;
  color: $text-tertiary;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-full;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  transition: border-color 200ms ease;

  &__icon { color: currentColor; }
  &__dot {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: currentColor;
  }
  &__label { font-weight: 500; }
  &__value {
    font-family: $font-family-mono;
    font-weight: 600;
    color: $text-primary;
  }

  &--success {
    color: $color-success;
    border-color: rgba(34, 197, 94, 0.2);
    .metric-chip__dot {
      box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.18);
      animation: pulse-dot 2s ease-in-out infinite;
    }
  }
  &--danger {
    color: $color-danger;
    border-color: rgba(239, 68, 68, 0.25);
  }
}

.flow-bar {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  width: 100%;
  max-width: 560px;
  height: 24px;

  &__mode {
    font-family: $font-family-mono;
    font-size: 10px;
    font-weight: 600;
    color: $text-muted;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }
  &__phase {
    @include flex(row, flex-start, center);
    gap: 5px;
    min-width: 0;
    flex-shrink: 1;
  }
  &__phase-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: $color-primary;
    flex-shrink: 0;
    &.is-attack { background: $color-danger; box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.2); }
  }
  &__phase-text {
    font-size: 11px;
    font-weight: 500;
    color: $text-secondary;
    @include text-ellipsis(1);
    max-width: 200px;
  }
  &__track {
    flex: 1;
    height: 3px;
    background: rgba(148, 163, 184, 0.1);
    border-radius: $radius-full;
    overflow: hidden;
    min-width: 60px;
  }
  &__fill {
    height: 100%;
    background: linear-gradient(90deg, $color-primary, $color-primary-hover);
    border-radius: inherit;
    transition: width 350ms cubic-bezier(0.4, 0, 0.2, 1);
  }
  &__index {
    font-family: $font-family-mono;
    font-size: 10px;
    font-weight: 500;
    color: $text-muted;
    flex-shrink: 0;
  }
}

.cmd-trigger {
  @include flex(row, flex-start, center);
  gap: 6px;
  height: 28px;
  padding: 0 6px 0 10px;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-md;
  color: $text-muted;
  cursor: pointer;
  transition: all $transition-fast;
  font-family: $font-family;
  font-size: 12px;
  min-width: 200px;

  &:hover {
    color: $text-secondary;
    border-color: $border-strong;
    background: $bg-overlay;
  }

  &__label {
    flex: 1;
    text-align: left;
    @include text-ellipsis(1);
  }
  &__shortcut {
    @include flex(row, flex-start, center);
    gap: 1px;
    flex-shrink: 0;

    kbd {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      min-width: 16px;
      height: 16px;
      padding: 0 3px;
      font-family: $font-family-mono;
      font-size: 9px;
      color: $text-secondary;
      background: $bg-base;
      border: 1px solid $border-color;
      border-radius: 3px;
    }
  }
}

.user-pill {
  @include flex(row, flex-start, center);
  gap: 6px;
  height: 28px;
  padding: 0 2px 0 2px;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-full;

  &__avatar {
    @include flex-center;
    width: 22px;
    height: 22px;
    color: $color-primary;
    background: $color-primary-muted;
    border-radius: 50%;
    font-size: 10px;
    font-weight: 600;
  }
  &__name {
    font-size: 11px;
    font-weight: 500;
    color: $text-secondary;
    max-width: 80px;
    @include text-ellipsis(1);
  }
  &__logout {
    @include flex-center;
    width: 22px;
    height: 22px;
    color: $text-muted;
    background: transparent;
    border: none;
    border-radius: 50%;
    cursor: pointer;
    transition: all $transition-fast;
    margin-right: 3px;
    &:hover {
      color: $color-danger;
      background: $color-danger-muted;
    }
  }
}

@keyframes pulse-dot {
  0%, 100% { box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.18); }
  50%      { box-shadow: 0 0 0 4px rgba(34, 197, 94, 0.05); }
}
</style>
