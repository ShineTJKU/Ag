<template>
  <div class="immersive-layout">
    <!-- Layer 1: 全视口 3D 场景 -->
    <div class="immersive-layout__canvas">
      <slot name="scene" />
    </div>

    <!-- Layer 2: 顶部 HUD -->
    <TopHudBar
      class="immersive-layout__top-hud"
      :online-vehicles="onlineVehicles"
      :active-tasks="activeTasks"
      :chain-status="chainStatus"
      :current-phase="currentPhase"
      :phase-message="phaseMessage"
      :phase-index="phaseIndex"
      :total-phases="totalPhases"
      :current-mode="currentMode"
      :is-attack-phase="isAttackPhase"
      @open-command="$emit('openCommand')"
    />

    <!-- 阶段描述浮现面板 -->
    <Transition name="fade-slide">
      <div
        v-if="phaseDescription"
        class="immersive-layout__phase-caption"
        :class="captionToneClass"
      >
        <div class="phase-caption__meta">
          <span class="phase-caption__mode">{{ currentModeLabel }}</span>
          <span class="phase-caption__step">{{ phaseOrdinal }}</span>
          <span class="phase-caption__status">{{ captionStatus }}</span>
        </div>
        <div class="phase-caption__body">
          <span class="phase-caption__title">{{ phaseTitle }}</span>
          <span class="phase-caption__text">{{ phaseDescription }}</span>
        </div>
        <div
          v-if="attackAlertText"
          class="phase-caption__alert"
        >
          {{ attackAlertText }}
        </div>
      </div>
    </Transition>

    <!-- Layer 2: 底部 HUD -->
    <BottomHudBar
      class="immersive-layout__bottom-hud"
      :current-mode="currentMode"
      :current-domain="currentDomain"
      :playback-state="playbackState"
      :flow-speed="flowSpeed"
      :phase-index="phaseIndex"
      :total-phases="totalPhases"
      :is-attack-phase="isAttackPhase"
      @mode-change="onModeChange"
      @domain-jump="onDomainJump"
      @play-pause="onPlayPause"
      @step-forward="onStepForward"
      @step-backward="onStepBackward"
      @speed-change="onSpeedChange"
    />

    <!-- 左侧边栏 -->
    <aside
      class="immersive-layout__left-sidebar"
      :class="{ 'is-open': leftSidebarOpen }"
      @mouseenter="leftSidebarOpen = true"
      @mouseleave="leftSidebarOpen = false"
    >
      <div class="sidebar-peek">
        <span class="peek-glow" />
        <span class="peek-label">DOMAINS</span>
      </div>
      <div class="sidebar-content">
        <slot name="left" />
      </div>
    </aside>

    <!-- 空间详情面板 -->
    <SpatialDetailPanel
      v-if="selectedNodeId"
      :node-id="selectedNodeId"
      :panel-position="detailPanelPosition"
      @close="onCloseDetail"
    />

    <!-- 右侧边栏 -->
    <aside
      class="immersive-layout__right-sidebar"
      :class="{ 'is-open': rightSidebarOpen }"
      @mouseenter="rightSidebarOpen = true"
      @mouseleave="rightSidebarOpen = false"
    >
      <div class="sidebar-peek">
        <span class="peek-glow" />
        <span class="peek-label">RUNTIME</span>
      </div>
      <div class="sidebar-content">
        <slot name="right" />
      </div>
    </aside>

    <!-- Command Palette slot (⌘K) -->
    <slot name="command" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import TopHudBar from '@/components/hud/TopHudBar.vue'
import BottomHudBar from '@/components/hud/BottomHudBar.vue'
import SpatialDetailPanel from '@/components/hud/SpatialDetailPanel.vue'
import { useSceneStore } from '@/stores/scene.store'
import {
  TRUST_FLOW_PHASES,
  V2X_ATTACK_DEFENSE_PHASES,
  DK_ATTACK_DEFENSE_PHASES,
  type TrustFlowPhase,
  type V2xAttackDefensePhase,
  type DkAttackDefensePhase
} from '@/three/config/demoScene.config'
import { DEMO_MODE_LABELS, type DemoMode } from '@/three/modules/DemoModeManager'

defineEmits<{ openCommand: [] }>()

const sceneStore = useSceneStore()

const leftSidebarOpen = ref(false)
const rightSidebarOpen = ref(false)

const onlineVehicles = ref(0)
const activeTasks = ref(0)
const chainStatus = ref(false)

const currentMode = computed(() => sceneStore.demoMode)
const playbackState = computed(() => sceneStore.flowPlaybackState)
const flowSpeed = computed(() => sceneStore.flowSpeed)
const selectedNodeId = ref<string | null>(null)
const detailPanelPosition = ref({ x: 0, y: 0 })
const phaseDescription = computed(() => sceneStore.demoPhaseState?.description ?? '')

const currentPhase = computed(() => sceneStore.demoPhaseState?.phase ?? sceneStore.trustFlowPhase)
const phaseMessage = computed(() => sceneStore.demoPhaseState?.message ?? sceneStore.trustFlowMessage)
const phaseTitle = computed(() => phaseMessage.value)

const isAttackPhase = computed(() => sceneStore.demoPhaseState?.isAttackPhase ?? false)
const currentModeLabel = computed(() => DEMO_MODE_LABELS[currentMode.value])
const phaseOrdinal = computed(() => `${Math.max(phaseIndex.value + 1, 1)} / ${totalPhases.value}`)
const captionStatus = computed(() => {
  // Demo 模式字幕状态：仅用于 3D 场景可视化标注，不推导业务成功状态。
  // 实际业务状态（ACCESS_ALLOWED / DENIED 等）由各模块后端 + statusMapper 决定。
  if (isAttackPhase.value) return 'ALARM'
  return 'LIVE'
})
const captionToneClass = computed(() => ({
  'is-attack': isAttackPhase.value,
}))
const attackAlertText = computed(() => {
  if (!isAttackPhase.value) return ''
  const mode = sceneStore.demoPhaseState?.mode
  if (mode === 'v2x_attack_defense') return '攻击已检测：主车网关触发风险告警，红色护盾接管，等待 Trust Pool 判定'
  if (mode === 'dk_attack_defense') return '攻击已检测：主车网关触发访问告警，安全策略进入强校验'
  return '攻击已检测：车辆安全域进入告警状态'
})

const totalPhases = computed(() => {
  switch (currentMode.value) {
    case 'ota': return TRUST_FLOW_PHASES.length
    case 'v2x_attack_defense': return V2X_ATTACK_DEFENSE_PHASES.length
    case 'dk_attack_defense': return DK_ATTACK_DEFENSE_PHASES.length
  }
})

const phaseIndex = computed(() => {
  if (sceneStore.demoPhaseState) return sceneStore.demoPhaseState.phaseIndex
  if (!currentPhase.value) return 0
  return TRUST_FLOW_PHASES.findIndex(p => p.phase === currentPhase.value)
})

const currentDomain = computed(() => {
  const state = sceneStore.demoPhaseState
  if (state) return state.domain
  if (!currentPhase.value) return 'idle'
  const domainMap: Record<string, string> = {
    IDLE: 'idle',
    RELEASE_PACKAGE_PREP: 'cloud', FIRMWARE_RELEASE_ONCHAIN: 'blockchain',
    OTA_ACCESS_GRANT_ONCHAIN: 'blockchain', RELEASE_PUBLISH_CONFIRMED: 'cloud',
    MANIFEST_CHUNKS_DOWNLOAD: 'cloud',
    GATEWAY_CHAIN_RELEASE_QUERY: 'blockchain', GATEWAY_RELEASE_HASH_VERIFY: 'blockchain',
    GATEWAY_GRANT_QUERY: 'blockchain', GATEWAY_GRANT_VERIFY: 'blockchain',
    KEY_GRANT_DECRYPT_VERIFY: 'cloud',
    AB_SLOT_STAGE: 'vehicle', BOOT_ACTIVATE_VERIFY: 'vehicle', INSTALL_REPORT_ATTESTATION: 'vehicle',
    EVIDENCE_HASH_CHAIN: 'blockchain', MERKLE_ROOT_BUILD: 'blockchain', BESU_ANCHOR: 'blockchain',
    AUDIT_TRACE: 'blockchain', COMPLETE: 'idle'
  }
  return domainMap[currentPhase.value] ?? 'idle'
})

function onModeChange(mode: DemoMode) { sceneStore.setDemoMode(mode) }
function onDomainJump(domain: string) { sceneStore.triggerDomainJump(domain) }
function onPlayPause() {
  const current = sceneStore.flowPlaybackState
  sceneStore.setFlowPlaybackState(current === 'playing' ? 'paused' : 'playing')
}
function onStepForward() {
  sceneStore.setFlowPlaybackState('stepping')
  sceneStore.triggerStepForward()
}
function onStepBackward() {
  sceneStore.setFlowPlaybackState('stepping')
  sceneStore.triggerStepBackward()
}
function onSpeedChange() {
  const speeds: Array<0.5 | 1 | 2 | 4> = [0.5, 1, 2, 4]
  const idx = speeds.indexOf(sceneStore.flowSpeed)
  sceneStore.setFlowSpeed(speeds[(idx + 1) % speeds.length])
}
function onCloseDetail() { selectedNodeId.value = null }

function onKeyDown(e: KeyboardEvent) {
  if (e.shiftKey && e.key === '1') { onModeChange('ota'); return }
  if (e.shiftKey && e.key === '2') { onModeChange('v2x_attack_defense'); return }
  if (e.shiftKey && e.key === '3') { onModeChange('dk_attack_defense'); return }
  const keyMap: Record<string, string> = { '1': 'idle', '2': 'cloud', '3': 'vehicle', '4': 'blockchain' }
  if (keyMap[e.key]) { onDomainJump(keyMap[e.key]); return }
  if (e.key === ' ' || e.code === 'Space') { e.preventDefault(); onPlayPause() }
  if (e.key === 'ArrowRight') onStepForward()
  if (e.key === 'ArrowLeft') onStepBackward()
}

onMounted(() => { window.addEventListener('keydown', onKeyDown) })
onBeforeUnmount(() => { window.removeEventListener('keydown', onKeyDown) })
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.immersive-layout {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: $bg-base;

  // ========== Layer 1: 3D 场景 ==========
  &__canvas {
    position: absolute;
    inset: 0;
    z-index: 1;
  }

  // ========== 阶段字幕 ==========
  &__phase-caption {
    position: fixed;
    bottom: 60px;
    left: calc(56px + (100vw - 56px) / 2);
    transform: translateX(-50%);
    z-index: 45;
    width: min(640px, calc(100vw - 96px));
    padding: $spacing-base $spacing-lg;
    display: grid;
    grid-template-columns: 110px minmax(0, 1fr);
    gap: $spacing-sm $spacing-base;
    align-items: center;
    background: rgba(18, 24, 33, 0.92);
    -webkit-backdrop-filter: blur(16px);
    backdrop-filter: blur(16px);
    border: 1px solid $border-color;
    border-left: 3px solid $color-primary;
    border-radius: $radius-md;
    box-shadow: $shadow-lg;
    pointer-events: none;

    &.is-attack {
      border-left-color: $color-danger;
      border-color: rgba(239, 68, 68, 0.3);
    }
    &.is-defense {
      border-left-color: $color-warning;
    }
    &.is-success {
      border-left-color: $color-success;
    }

    .phase-caption__meta {
      display: flex;
      flex-direction: column;
      gap: 4px;
      min-width: 0;
    }

    .phase-caption__mode,
    .phase-caption__step {
      font-family: $font-family-mono;
      font-size: $font-size-xs;
      line-height: 1.2;
      color: $text-tertiary;
      white-space: nowrap;
    }

    .phase-caption__status {
      width: fit-content;
      padding: 2px 8px;
      font-family: $font-family-mono;
      font-size: $font-size-xs;
      color: $color-primary;
      background: $color-primary-muted;
      border: 1px solid rgba(74, 158, 255, 0.2);
      border-radius: $radius-sm;
    }

    &.is-attack .phase-caption__status {
      color: $color-danger;
      background: $color-danger-muted;
      border-color: rgba(239, 68, 68, 0.25);
    }
    &.is-defense .phase-caption__status {
      color: $color-warning;
      background: $color-warning-muted;
      border-color: rgba(245, 158, 11, 0.25);
    }
    &.is-success .phase-caption__status {
      color: $color-success;
      background: $color-success-muted;
      border-color: rgba(34, 197, 94, 0.25);
    }

    .phase-caption__body {
      min-width: 0;
      display: flex;
      flex-direction: column;
      gap: 3px;
    }

    .phase-caption__title {
      font-size: $font-size-md;
      font-weight: 600;
      line-height: 1.3;
      color: $text-primary;
      @include text-ellipsis(1);
    }

    .phase-caption__text {
      font-size: $font-size-sm;
      line-height: 1.5;
      color: $text-tertiary;
    }

    .phase-caption__alert {
      grid-column: 2;
      font-size: $font-size-sm;
      line-height: 1.45;
      color: lighten($color-danger, 15%);
    }
  }

  // ========== 顶部 HUD ==========
  &__top-hud {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 50;
    height: 48px;
  }

  // ========== 底部 HUD ==========
  &__bottom-hud {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    z-index: 50;
    height: 48px;
  }

  // ========== 左侧边栏 ==========
  &__left-sidebar {
    position: fixed;
    top: 56px;
    bottom: 56px;
    left: 56px;
    width: 280px;
    z-index: 40;
    transform: translateX(-240px);
    transition: transform 350ms cubic-bezier(0.4, 0, 0.2, 1);
    display: flex;
    pointer-events: auto;

    .sidebar-peek {
      width: 40px;
      height: 100%;
      @include flex(column, center, center);
      gap: $spacing-sm;
      background: rgba(11, 15, 20, 0.8);
      -webkit-backdrop-filter: blur(10px);
      backdrop-filter: blur(10px);
      border-right: 1px solid $border-color;
      cursor: pointer;

      .peek-glow {
        width: 3px;
        height: 48px;
        border-radius: 2px;
        background: $color-primary;
        opacity: 0.5;
        transition: opacity $transition-base;
      }

      .peek-label {
        font-family: $font-family-mono;
        font-size: $font-size-xs;
        letter-spacing: 2px;
        color: $text-muted;
        text-transform: uppercase;
        writing-mode: vertical-lr;
        text-orientation: mixed;
      }
    }

    .sidebar-content {
      width: 260px;
      height: 100%;
      overflow-y: auto;
      @include custom-scrollbar;
      background: rgba(18, 24, 33, 0.95);
      -webkit-backdrop-filter: blur(14px);
      backdrop-filter: blur(14px);
      border-right: 1px solid $border-color;
      padding: $spacing-base;
    }

    &.is-open {
      transform: translateX(0);
      .sidebar-peek .peek-glow { opacity: 1; }
    }
  }

  // ========== 右侧边栏 ==========
  &__right-sidebar {
    position: fixed;
    top: 56px;
    bottom: 56px;
    right: 0;
    width: 280px;
    z-index: 40;
    transform: translateX(240px);
    transition: transform 350ms cubic-bezier(0.4, 0, 0.2, 1);
    display: flex;
    flex-direction: row-reverse;
    pointer-events: auto;

    .sidebar-peek {
      width: 40px;
      height: 100%;
      @include flex(column, center, center);
      gap: $spacing-sm;
      background: rgba(11, 15, 20, 0.8);
      -webkit-backdrop-filter: blur(10px);
      backdrop-filter: blur(10px);
      border-left: 1px solid $border-color;
      cursor: pointer;

      .peek-glow {
        width: 3px;
        height: 48px;
        border-radius: 2px;
        background: $color-primary;
        opacity: 0.5;
        transition: opacity $transition-base;
      }

      .peek-label {
        font-family: $font-family-mono;
        font-size: $font-size-xs;
        letter-spacing: 2px;
        color: $text-muted;
        text-transform: uppercase;
        writing-mode: vertical-lr;
        text-orientation: mixed;
      }
    }

    .sidebar-content {
      width: 260px;
      height: 100%;
      overflow-y: auto;
      @include custom-scrollbar;
      background: rgba(18, 24, 33, 0.95);
      -webkit-backdrop-filter: blur(14px);
      backdrop-filter: blur(14px);
      border-left: 1px solid $border-color;
      padding: $spacing-base;
    }

    &.is-open {
      transform: translateX(0);
      .sidebar-peek .peek-glow { opacity: 1; }
    }
  }
}

@media (max-width: 760px) {
  .immersive-layout {
    &__phase-caption {
      width: calc(100vw - 24px);
      bottom: 68px;
      grid-template-columns: 1fr;
      gap: $spacing-sm;
      padding: $spacing-sm $spacing-base;

      .phase-caption__meta {
        flex-direction: row;
        align-items: center;
        gap: $spacing-sm;
      }
      .phase-caption__title { white-space: normal; }
      .phase-caption__alert { grid-column: 1; }
    }
  }
}

// 阶段描述浮现动画
.fade-slide-enter-active { transition: opacity 0.35s cubic-bezier(0.16, 1, 0.3, 1), transform 0.35s cubic-bezier(0.16, 1, 0.3, 1); }
.fade-slide-leave-active { transition: opacity 0.2s ease-in, transform 0.2s ease-in; }
.fade-slide-enter-from { opacity: 0; transform: translateX(-50%) translateY(10px); }
.fade-slide-leave-to { opacity: 0; transform: translateX(-50%) translateY(-6px); }
</style>
