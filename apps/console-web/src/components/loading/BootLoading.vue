<template>
  <div
    class="boot-loading"
    :class="[`stage-${currentStage}`, { 'is-fading': isFadingOut }]"
  >
    <!-- 深色背景层（防白屏） -->
    <div class="boot-loading__bg" />
    <div class="boot-loading__grid" />

    <!-- 中心舞台 -->
    <div class="boot-loading__stage">
      <!-- 车辆轮廓 -->
      <svg
        class="boot-loading__vehicle"
        viewBox="0 0 440 170"
        fill="none"
        aria-hidden="true"
      >
        <g class="vehicle-body">
          <path
            d="M30 125 L48 82 Q58 64 82 64 L150 64 Q166 38 198 38 L256 38 Q290 38 306 64 L372 64 Q396 64 406 82 L424 125"
            stroke="currentColor"
            stroke-width="2"
            stroke-linejoin="round"
          />
          <path
            d="M30 125 L424 125"
            stroke="currentColor"
            stroke-width="2"
          />
          <path
            d="M84 64 L150 64 Q166 42 198 42 L256 42 Q288 42 304 64 L370 64"
            stroke="currentColor"
            stroke-width="1.4"
            opacity="0.55"
          />
        </g>
        <g class="vehicle-wheels">
          <circle
            cx="112"
            cy="128"
            r="22"
            stroke="currentColor"
            stroke-width="2"
          />
          <circle
            cx="112"
            cy="128"
            r="8"
            stroke="currentColor"
            stroke-width="1.4"
          />
          <circle
            cx="332"
            cy="128"
            r="22"
            stroke="currentColor"
            stroke-width="2"
          />
          <circle
            cx="332"
            cy="128"
            r="8"
            stroke="currentColor"
            stroke-width="1.4"
          />
        </g>
      </svg>

      <!-- FLOW_ANIMATION_DISABLED: 原扫描线 DOM 已按需求注释，后续可恢复。
      扫描线
      <div class="boot-loading__scan-line" />
      -->

      <!-- FLOW_ANIMATION_DISABLED: 原粒子层 DOM 已按需求注释，后续可恢复。
      粒子层
      <div class="boot-loading__particles">
        <span
          v-for="p in particles"
          :key="p.id"
          class="particle"
          :style="{
            '--start-x': p.startX + 'px',
            '--start-y': p.startY + 'px',
            animationDelay: p.delay + 's'
          }"
        />
      </div>
      -->

      <!-- Logo -->
      <div class="boot-loading__logo">
        <span class="logo-text">AegisDrive</span>
        <span class="logo-sub">{{ projectBranding.consoleTitle }}</span>
      </div>
    </div>

    <!-- 进度条 -->
    <div class="boot-loading__progress">
      <div class="progress-track">
        <div
          class="progress-fill"
          :style="{ width: `${progress}%` }"
        />
      </div>
      <div class="progress-info">
        <span class="progress-stage">{{ stageLabel }}</span>
        <span class="progress-value">{{ progress }}%</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useSceneStore } from '@/stores/scene.store'
import { projectBranding } from '@/config/projectBranding.config'

type BootStage = 'scan' | 'aggregate' | 'appear' | 'logo' | 'done'

const sceneStore = useSceneStore()

const progress = ref(0)
const currentStage = ref<BootStage>('scan')
const isFadingOut = ref(false)

/** 总时长（ms） */
const TOTAL_DURATION = 4500

const STAGE_LABELS: Record<BootStage, string> = {
  scan: '数字扫描中',
  aggregate: '粒子聚合中',
  appear: '模型显现中',
  logo: '系统就绪',
  done: '进入主界面'
}

const stageLabel = computed(() => STAGE_LABELS[currentStage.value])

/* FLOW_ANIMATION_DISABLED: 原粒子分布数据已按需求注释，后续可恢复。
 粒子分布：围绕中心椭圆边缘生成
const particles = Array.from({ length: 28 }, (_, i) => {
  const angle = (i / 28) * Math.PI * 2
  const radius = 170 + (i % 3) * 18
  return {
    id: i,
    startX: Math.cos(angle) * radius,
    startY: Math.sin(angle) * radius * 0.42,
    delay: (i % 7) * 0.04
  }
})
*/

let rafId: number | null = null
let startTime = 0

function resolveStage(p: number): BootStage {
  if (p < 20) return 'scan'
  if (p < 45) return 'aggregate'
  if (p < 70) return 'appear'
  if (p < 95) return 'logo'
  return 'done'
}

function tick(now: number): void {
  if (!startTime) startTime = now
  const elapsed = now - startTime
  const p = Math.min((elapsed / TOTAL_DURATION) * 100, 100)
  progress.value = Math.floor(p)

  const stage = resolveStage(p)
  if (stage !== currentStage.value) {
    currentStage.value = stage
    sceneStore.setBootStage(stage)
  }
  sceneStore.setBootProgress(progress.value)

  if (p >= 100) {
    isFadingOut.value = true
    window.setTimeout(() => {
      sceneStore.setBootLoading(false)
    }, 600)
    return
  }
  rafId = requestAnimationFrame(tick)
}

onMounted(() => {
  sceneStore.setBootStage('scan')
  sceneStore.setBootProgress(0)
  rafId = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  if (rafId !== null) cancelAnimationFrame(rafId)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.boot-loading {
  position: fixed;
  inset: 0;
  z-index: $z-loading;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: $bg-dark;
  color: $color-primary;
  transition: opacity 0.6s ease;

  &.is-fading {
    opacity: 0;
    pointer-events: none;
  }

  &__bg {
    position: absolute;
    inset: 0;
    background: radial-gradient(
      ellipse at center,
      rgba(74, 158, 255, 0.08) 0%,
      $bg-dark 60%
    );
  }

  &__grid {
    position: absolute;
    inset: 0;
    background-image: linear-gradient(rgba(74, 158, 255, 0.05) 1px, transparent 1px),
      linear-gradient(90deg, rgba(74, 158, 255, 0.05) 1px, transparent 1px);
    background-size: 40px 40px;
    mask-image: radial-gradient(ellipse at center, #000 30%, transparent 75%);
  }

  &__stage {
    position: relative;
    width: 440px;
    height: 220px;
    @include flex-center;
  }

  &__vehicle {
    position: absolute;
    top: 50%;
    left: 50%;
    width: 360px;
    height: auto;
    transform: translate(-50%, -50%);
    opacity: 0;
    transition: opacity 0.8s ease;
    filter: drop-shadow(0 0 8px rgba(74, 158, 255, 0.4));
  }

  /* FLOW_ANIMATION_DISABLED: 原扫描线样式已按需求注释，后续可恢复。
  &__scan-line {
    position: absolute;
    left: 0;
    right: 0;
    top: 100%;
    height: 2px;
    background: linear-gradient(
      90deg,
      transparent,
      $color-primary 20%,
      $color-primary-light 50%,
      $color-primary 80%,
      transparent
    );
    box-shadow: 0 0 14px $color-primary, 0 0 28px rgba(74, 158, 255, 0.4);
    opacity: 0;
  }
  */

  /* FLOW_ANIMATION_DISABLED: 原粒子层样式已按需求注释，后续可恢复。
  &__particles {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }
  */

  &__logo {
    position: absolute;
    @include flex(column, center, center);
    gap: $spacing-xs;
    opacity: 0;
    transform: scale(0.6);
    transition: opacity 0.6s ease, transform 0.6s cubic-bezier(0.2, 0.8, 0.2, 1);

    .logo-text {
      font-size: $font-size-3xl;
      font-weight: bold;
      letter-spacing: 2px;
      color: $color-primary;
      @include text-glow($color-primary, 0.7);
    }

    .logo-sub {
      font-size: $font-size-sm;
      letter-spacing: 4px;
      color: $text-tertiary;
    }
  }

  &__progress {
    position: absolute;
    bottom: 18%;
    width: 360px;
    @include flex(column, center, center);
    gap: $spacing-sm;
  }
}

// ============ 阶段控制 ============

// 1. 数字扫描
.stage-scan {
  .boot-loading__vehicle {
    opacity: 0.12;
  }
  /* FLOW_ANIMATION_DISABLED: 原扫描线阶段动画绑定已按需求注释，后续可恢复。
  .boot-loading__scan-line {
    animation: scanSweep 0.9s ease-in-out;
  }
  */
}

// 2. 粒子聚合
.stage-aggregate {
  .boot-loading__vehicle {
    opacity: 0.22;
  }
  /* FLOW_ANIMATION_DISABLED: 原粒子聚合阶段动画绑定已按需求注释，后续可恢复。
  .particle {
    animation: particleAggregate 1s ease-out forwards;
  }
  */
}

// 3. 模型显现
.stage-appear {
  .boot-loading__vehicle {
    opacity: 1;
  }
}

// 4. Logo 浮现
.stage-logo,
.stage-done {
  .boot-loading__vehicle {
    opacity: 1;
  }
  .boot-loading__logo {
    opacity: 1;
    transform: scale(1);
  }
}

/* FLOW_ANIMATION_DISABLED: 原粒子样式已按需求注释，后续可恢复。
// ============ 粒子 ============
.particle {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 4px;
  height: 4px;
  margin: -2px 0 0 -2px;
  border-radius: 50%;
  background: $color-primary;
  box-shadow: 0 0 8px $color-primary;
  opacity: 0;
  transform: translate(var(--start-x), var(--start-y));
}
*/

/* FLOW_ANIMATION_DISABLED: 原扫描线 keyframes 已按需求注释，后续可恢复。
@keyframes scanSweep {
  0% {
    top: 100%;
    opacity: 0;
  }
  12% {
    opacity: 1;
  }
  88% {
    opacity: 1;
  }
  100% {
    top: 0%;
    opacity: 0;
  }
}
*/

/* FLOW_ANIMATION_DISABLED: 原粒子聚合 keyframes 已按需求注释，后续可恢复。
@keyframes particleAggregate {
  0% {
    opacity: 0;
    transform: translate(var(--start-x), var(--start-y)) scale(1);
  }
  30% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translate(0, 0) scale(0.3);
  }
}
*/

// ============ 进度条 ============
.progress-track {
  width: 100%;
  height: 4px;
  background: rgba(74, 158, 255, 0.12);
  border-radius: $radius-full;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, $color-primary-dark, $color-primary, $color-primary-light);
  box-shadow: 0 0 10px $color-primary;
  border-radius: $radius-full;
  transition: width 0.1s linear;
}

.progress-info {
  width: 100%;
  @include flex(space-between, center);
  font-family: $font-family-mono;
  font-size: $font-size-xs;

  .progress-stage {
    color: $text-tertiary;
    letter-spacing: 1px;
  }

  .progress-value {
    color: $color-primary;
    @include text-glow($color-primary, 0.4);
  }
}
</style>
