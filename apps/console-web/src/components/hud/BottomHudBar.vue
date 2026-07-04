<template>
  <footer class="bottom-hud">
    <!-- 左：模式 -->
    <div class="bottom-hud__left">
      <div class="mode-pills">
        <button
          v-for="mode in modes"
          :key="mode.key"
          class="mode-pill"
          :class="{ 'is-active': currentMode === mode.key }"
          type="button"
          @click="$emit('modeChange', mode.key)"
        >
          <span
            class="mode-pill__icon"
            v-html="mode.icon"
          />
          <span class="mode-pill__label">{{ mode.label }}</span>
        </button>
      </div>
    </div>

    <!-- 中：域 -->
    <div class="bottom-hud__center">
      <div class="domain-pills">
        <button
          v-for="(domain, idx) in currentDomains"
          :key="domain.key"
          class="domain-pill"
          :class="{
            'is-active': currentDomain === domain.key,
            'is-past': idx < currentDomainIdx,
            'is-future': idx > currentDomainIdx
          }"
          type="button"
          @click="$emit('domainJump', domain.key)"
        >
          <span class="domain-pill__index">{{ String(idx + 1).padStart(2, '0') }}</span>
          <span class="domain-pill__name">{{ domain.label }}</span>
        </button>
      </div>
    </div>

    <!-- 右：进度 + 控制 -->
    <div class="bottom-hud__right">
      <div
        class="phase-progress"
        :title="`阶段 ${phaseIndex + 1} / ${totalPhases}`"
      >
        <span
          v-for="i in totalPhases"
          :key="i"
          class="phase-progress__seg"
          :class="{
            'is-done': i < phaseIndex + 1,
            'is-current': i === phaseIndex + 1,
            'is-attack': isAttackPhase && i === phaseIndex + 1
          }"
        />
      </div>
      <div class="control-group">
        <button
          class="ctrl"
          :class="{ 'is-paused': playbackState === 'paused' }"
          :title="playbackState === 'playing' ? '暂停 (Space)' : '播放 (Space)'"
          @click="$emit('playPause')"
        >
          <svg
            v-if="playbackState === 'playing'"
            viewBox="0 0 12 12"
            width="10"
            height="10"
            fill="currentColor"
          ><rect
            x="3"
            y="2"
            width="2"
            height="8"
            rx="0.5"
          /><rect
            x="7"
            y="2"
            width="2"
            height="8"
            rx="0.5"
          /></svg>
          <svg
            v-else
            viewBox="0 0 12 12"
            width="10"
            height="10"
            fill="currentColor"
          ><path d="M4 2.5v7l6-3.5z" /></svg>
        </button>
        <button
          class="ctrl"
          title="上一步 (←)"
          @click="$emit('stepBackward')"
        >
          <svg
            viewBox="0 0 12 12"
            width="10"
            height="10"
            fill="currentColor"
          ><path d="M9 2.5v7L4 6z" /></svg>
        </button>
        <button
          class="ctrl"
          title="下一步 (→)"
          @click="$emit('stepForward')"
        >
          <svg
            viewBox="0 0 12 12"
            width="10"
            height="10"
            fill="currentColor"
          ><path d="M3 2.5v7l6-3.5z" /></svg>
        </button>
        <button
          class="ctrl ctrl--speed"
          :title="`速度 ${flowSpeed}x`"
          @click="$emit('speedChange')"
        >
          {{ flowSpeed }}x
        </button>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { DemoMode } from '@/three/modules/DemoModeManager'
import { DEMO_MODE_LABELS } from '@/three/modules/DemoModeManager'

const props = defineProps<{
  currentMode: DemoMode
  currentDomain: string
  playbackState: 'playing' | 'paused' | 'stepping'
  flowSpeed: 0.5 | 1 | 2 | 4
  phaseIndex: number
  totalPhases: number
  isAttackPhase: boolean
}>()

defineEmits<{
  modeChange: [mode: DemoMode]
  domainJump: [domain: string]
  playPause: []
  stepForward: []
  stepBackward: []
  speedChange: []
}>()

const modeIcons: Record<DemoMode, string> = {
  ota: '<svg viewBox="0 0 12 12" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M6 1.5v7M4 6l2 2 2-2M2 10h8"/></svg>',
  v2x_attack_defense: '<svg viewBox="0 0 12 12" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="6" r="1.5"/><path d="M6 1.5v1.5M6 9v1.5M1.5 6h1.5M9 6h1.5"/></svg>',
  dk_attack_defense: '<svg viewBox="0 0 12 12" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="3.5" cy="8" r="2"/><path d="M5 7l3-3 1.5 1.5-3 3"/></svg>',
}

const modes = [
  { key: 'ota' as DemoMode, icon: modeIcons.ota, label: DEMO_MODE_LABELS.ota },
  { key: 'v2x_attack_defense' as DemoMode, icon: modeIcons.v2x_attack_defense, label: DEMO_MODE_LABELS.v2x_attack_defense },
  { key: 'dk_attack_defense' as DemoMode, icon: modeIcons.dk_attack_defense, label: DEMO_MODE_LABELS.dk_attack_defense },
]

const otaDomains = [
  { key: 'idle', label: '空闲' },
  { key: 'cloud', label: '云端' },
  { key: 'vehicle', label: '车内' },
  { key: 'blockchain', label: '链上' },
]
const v2xAdDomains = [
  { key: 'idle', label: '空闲' },
  { key: 'v2x', label: 'V2X' },
  { key: 'vehicle', label: '车内' },
]
const dkAdDomains = [
  { key: 'idle', label: '空闲' },
  { key: 'vehicle', label: '车内' },
  { key: 'cloud', label: '云端' },
]

const currentDomains = computed(() => {
  switch (props.currentMode) {
    case 'v2x_attack_defense': return v2xAdDomains
    case 'dk_attack_defense': return dkAdDomains
    default: return otaDomains
  }
})

const currentDomainIdx = computed(() => {
  const idx = currentDomains.value.findIndex((d) => d.key === props.currentDomain)
  return idx === -1 ? 0 : idx
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.bottom-hud {
  position: fixed;
  bottom: 0; left: 0; right: 0;
  height: 48px;
  z-index: 50;
  @include flex(row, space-between, center);
  padding: 0 $spacing-base;
  background: rgba(11, 15, 20, 0.82);
  -webkit-backdrop-filter: blur(20px);
  backdrop-filter: blur(20px);
  border-top: 1px solid $border-color;
  gap: $spacing-base;
  font-family: $font-family;

  &__left, &__right {
    @include flex(row, flex-start, center);
    flex-shrink: 0;
  }
  &__center {
    flex: 1;
    @include flex(row, center, center);
    min-width: 0;
  }
}

.mode-pills,
.domain-pills {
  @include flex(row, flex-start, center);
  gap: 2px;
  padding: 2px;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-md;
}

.mode-pill {
  @include flex(row, flex-start, center);
  gap: 5px;
  height: 24px;
  padding: 0 10px;
  background: transparent;
  border: none;
  border-radius: $radius-sm;
  color: $text-tertiary;
  font-size: 11px;
  font-weight: 500;
  font-family: $font-family;
  cursor: pointer;
  transition: all $transition-fast;
  white-space: nowrap;

  &:hover { color: $text-secondary; background: $bg-hover; }
  &.is-active {
    color: $text-primary;
    background: $bg-overlay;
    box-shadow: $shadow-xs;
  }
}

.domain-pill {
  @include flex(row, flex-start, center);
  gap: 4px;
  height: 24px;
  padding: 0 10px;
  background: transparent;
  border: none;
  border-radius: $radius-sm;
  color: $text-muted;
  font-size: 11px;
  font-weight: 500;
  font-family: $font-family;
  cursor: pointer;
  transition: all $transition-fast;
  white-space: nowrap;

  &:hover { color: $text-secondary; background: $bg-hover; }

  &.is-past { color: $text-tertiary; }
  &.is-future { color: $text-disabled; }
  &.is-active {
    color: $color-primary;
    background: $color-primary-muted;
    box-shadow: inset 0 0 0 1px rgba(74, 158, 255, 0.3);
    .domain-pill__index { color: $color-primary; }
  }

  &__index {
    font-family: $font-family-mono;
    font-size: 9px;
    font-weight: 600;
    color: $text-disabled;
    letter-spacing: 0.04em;
  }
}

.phase-progress {
  @include flex(row, flex-start, center);
  gap: 2px;
  padding: 0 $spacing-sm;

  &__seg {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: rgba(148, 163, 184, 0.18);
    transition: all 250ms cubic-bezier(0.4, 0, 0.2, 1);
    &.is-done { background: rgba(74, 158, 255, 0.55); }
    &.is-current {
      background: $color-primary;
      box-shadow: 0 0 0 2px rgba(74, 158, 255, 0.2);
      transform: scale(1.5);
    }
    &.is-attack {
      background: $color-danger;
      box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.25);
    }
  }
}

.control-group {
  @include flex(row, flex-start, center);
  gap: 3px;
}

.ctrl {
  @include flex-center;
  width: 26px;
  height: 26px;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition-fast;
  font-family: $font-family;
  font-size: 10px;
  font-weight: 600;

  &:hover {
    border-color: $border-color-active;
    color: $color-primary;
  }
  &.is-paused {
    border-color: rgba(245, 158, 11, 0.3);
    color: $color-warning;
    background: $color-warning-muted;
  }
  &--speed {
    width: auto;
    padding: 0 7px;
    font-family: $font-family-mono;
    color: $text-tertiary;
    &:hover { color: $color-primary; }
  }
}
</style>
