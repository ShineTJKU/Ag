<template>
  <section
    class="demo-island-zone"
    aria-label="演示动画控制"
    @pointerenter="showIsland"
    @pointerleave="hideIsland"
    @pointermove="showIsland"
  >
    <div
      class="demo-island"
      :class="{ 'is-visible': isVisible }"
    >
      <button
        v-for="mode in modes"
        :key="mode.key"
        type="button"
        class="demo-island__mode"
        :class="{ 'is-active': currentMode === mode.key }"
        :aria-label="mode.label"
        :title="mode.label"
        @click="$emit('modeChange', mode.key)"
      >
        <AppIcon
          :name="mode.icon"
          :size="15"
        />
      </button>

      <div class="demo-island__divider" />

      <div
        class="demo-island__progress"
        :aria-label="`阶段 ${phaseIndex + 1} / ${totalPhases}`"
      >
        <span
          v-for="i in safeTotalPhases"
          :key="i"
          class="demo-island__dot"
          :class="{
            'is-done': i < phaseIndex + 1,
            'is-active': i === phaseIndex + 1,
            'is-attack': isAttackPhase && i === phaseIndex + 1,
          }"
        />
      </div>

      <div class="demo-island__divider" />

      <button
        type="button"
        class="demo-island__play"
        :class="{ 'is-paused': playbackState !== 'playing' }"
        :aria-label="playbackState === 'playing' ? '暂停动画' : '继续动画'"
        :title="playbackState === 'playing' ? '暂停动画' : '继续动画'"
        @click="$emit('togglePlayback')"
      >
        <AppIcon
          :name="playbackState === 'playing' ? 'pause' : 'play'"
          :size="14"
        />
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { DemoMode } from '@/three/modules/DemoModeManager'

defineEmits<{
  modeChange: [mode: DemoMode]
  togglePlayback: []
}>()

const props = defineProps<{
  currentMode: DemoMode
  playbackState: 'playing' | 'paused' | 'stepping'
  phaseIndex: number
  totalPhases: number
  isAttackPhase: boolean
}>()

const modes: Array<{ key: DemoMode; icon: string; label: string }> = [
  { key: 'ota', icon: 'cloud-download', label: 'OTA 动画' },
  { key: 'v2x_attack_defense', icon: 'activity', label: 'V2X 动画' },
  { key: 'dk_attack_defense', icon: 'key', label: '钥匙动画' },
]

const safeTotalPhases = computed(() => Math.max(1, Math.min(props.totalPhases, 24)))
const isVisible = ref(false)

function showIsland() {
  isVisible.value = true
}

function hideIsland() {
  isVisible.value = false
}

function onWindowPointerMove(event: PointerEvent) {
  isVisible.value = window.innerHeight - event.clientY <= 116
}

onMounted(() => {
  window.addEventListener('pointermove', onWindowPointerMove, { passive: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('pointermove', onWindowPointerMove)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.demo-island-zone {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 116px;
  z-index: 22;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  padding-bottom: 14px;
  pointer-events: auto;

  &:hover .demo-island,
  &:focus-within .demo-island {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.demo-island {
  height: 44px;
  min-width: 248px;
  padding: 5px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.09);
  background: rgba(5, 7, 10, 0.88);
  box-shadow:
    0 22px 58px rgba(0, 0, 0, 0.36),
    inset 0 1px 0 rgba(255, 255, 255, 0.08);
  -webkit-backdrop-filter: blur(24px) saturate(150%);
  backdrop-filter: blur(24px) saturate(150%);
  opacity: 0;
  transform: translateY(18px) scale(0.92);
  pointer-events: auto;
  transition: opacity 0.24s ease, transform 0.24s cubic-bezier(0.16, 1, 0.3, 1);

  &.is-visible {
    opacity: 1;
    transform: translateY(0) scale(1);
  }

  &__mode,
  &__play {
    width: 34px;
    height: 34px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: rgba(217, 226, 238, 0.66);
    cursor: pointer;
    transition: background 0.18s ease, color 0.18s ease, transform 0.18s ease;

    &:hover {
      color: #ffffff;
      background: rgba(255, 255, 255, 0.1);
      transform: translateY(-1px);
    }

    &:focus-visible {
      outline: 2px solid rgba(77, 159, 255, 0.7);
      outline-offset: 2px;
    }
  }

  &__mode.is-active {
    color: #081018;
    background: linear-gradient(135deg, #e7f7ff, #72f0c4);
    box-shadow: 0 0 22px rgba(114, 240, 196, 0.22);
  }

  &__play.is-paused {
    color: #ffbf5f;
    background: rgba(255, 191, 95, 0.12);
  }

  &__divider {
    width: 1px;
    height: 20px;
    background: rgba(255, 255, 255, 0.12);
  }

  &__progress {
    width: 82px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 3px;
  }

  &__dot {
    width: 4px;
    height: 4px;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.25);
    transition: width 0.2s ease, background 0.2s ease, box-shadow 0.2s ease;

    &.is-done {
      background: rgba(114, 240, 196, 0.44);
    }

    &.is-active {
      width: 14px;
      background: #72f0c4;
      box-shadow: 0 0 14px rgba(114, 240, 196, 0.45);
    }

    &.is-attack {
      background: #ff4d64;
      box-shadow: 0 0 16px rgba(255, 77, 100, 0.46);
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .demo-island {
    transition: none;
  }
}
</style>
