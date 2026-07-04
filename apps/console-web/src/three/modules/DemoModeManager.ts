/**
 * DemoModeManager — 三模式演示管理器
 *
 * 职责：
 * - 管理三大演示模式：OTA 安全升级 / V2X 攻防 / 数字钥匙攻防
 * - 自动轮播：模式完成后自动切换到下一个模式
 * - 手动模式切换与步骤前进/后退
 * - 为每个阶段提供 description 字段用于 3D 文字浮现
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import {
  TRUST_FLOW_PHASES,
  V2X_ATTACK_DEFENSE_PHASES,
  DK_ATTACK_DEFENSE_PHASES,
  type TrustFlowPhase,
  type V2xAttackDefensePhase,
  type DkAttackDefensePhase
} from '@/three/config/demoScene.config'
import { TrustFlowAnimationManager, type PhaseFocus } from './TrustFlowAnimationManager'
import { logger } from '@/utils/logger'

/** 三大演示模式 */
export type DemoMode = 'ota' | 'v2x_attack_defense' | 'dk_attack_defense'

/** 模式显示标签 */
export const DEMO_MODE_LABELS: Record<DemoMode, string> = {
  ota: 'OTA 安全升级',
  v2x_attack_defense: 'V2X 攻防',
  dk_attack_defense: '数字钥匙攻防'
}

/** 模式轮播顺序 */
export const DEMO_MODE_ORDER: readonly DemoMode[] = [
  'ota',
  'v2x_attack_defense',
  'dk_attack_defense'
] as const

/** 统一的阶段状态接口 */
export interface DemoPhaseState {
  mode: DemoMode
  phaseIndex: number
  totalPhases: number
  phase: string          // 阶段标识符（如 'IDLE', 'V2X_AD_BFT_VOTE', 'DK_AD_GRANT_CHECK'）
  message: string         // 人类可读显示文字
  description: string
  isAttackPhase: boolean
  domain: string
  phaseProgress: number
}

/**
 * V2X 攻防阶段相机焦点配置
 */
const V2X_AD_FOCUS_MAP: Record<V2xAttackDefensePhase, PhaseFocus> = {
  V2X_AD_IDLE:               { focusNodeIds: ['vehicle_gateway'], distance: 32, height: 18 },
  V2X_AD_NORMAL_BROADCAST:   { focusNodeIds: ['rsu_node_1', 'v2x_trust_pool', 'v2x_trust_registry'], distance: 25, height: 14 },
  V2X_AD_BFT_VOTE:           { focusNodeIds: ['peer_vehicle_1', 'peer_vehicle_2', 'v2x_trust_pool', 'cloud_service'], distance: 26, height: 14 },
  V2X_AD_QUORUM_REACHED:     { focusNodeIds: ['v2x_trust_pool', 'vehicle_gateway', 'v2x_event_evidence_registry'], distance: 23, height: 12 },
  V2X_AD_ATTACK_FORGE:       { focusNodeIds: ['peer_vehicle_1', 'v2x_trust_pool', 'v2x_trust_registry'], distance: 22, height: 12 },
  V2X_AD_DEFENSE_UNTRUSTED:  { focusNodeIds: ['v2x_trust_pool', 'vehicle_gateway', 'v2x_event_evidence_registry'], distance: 22, height: 12 },
  V2X_AD_ATTACK_VALID_MALICIOUS: { focusNodeIds: ['peer_vehicle_2', 'v2x_trust_pool', 'v2x_trust_registry'], distance: 22, height: 12 },
  V2X_AD_DEFENSE_CONFLICT_DENY: { focusNodeIds: ['peer_vehicle_1', 'peer_vehicle_2', 'v2x_trust_pool', 'vehicle_gateway', 'v2x_event_evidence_registry'], distance: 25, height: 13 },
  V2X_AD_ATTACK_SYBIL:       { focusNodeIds: ['peer_vehicle_1', 'peer_vehicle_2', 'v2x_trust_pool'], distance: 24, height: 13 },
  V2X_AD_DEFENSE_CANDIDATE:  { focusNodeIds: ['v2x_trust_pool', 'vehicle_gateway', 'v2x_event_evidence_registry'], distance: 22, height: 12 },
  V2X_AD_COMPLETE:           { focusNodeIds: ['vehicle_gateway'], distance: 32, height: 18 }
}

/**
 * 数字钥匙攻防阶段相机焦点配置
 */
const DK_AD_FOCUS_MAP: Record<DkAttackDefensePhase, PhaseFocus> = {
  DK_AD_IDLE:               { focusNodeIds: ['vehicle_gateway'], distance: 32, height: 18 },
  DK_AD_NORMAL_REQUEST:      { focusNodeIds: ['digital_key_applicant', 'vehicle_tbox'], distance: 16, height: 9 },
  DK_AD_SIGNATURE_VERIFY:    { focusNodeIds: ['vehicle_tbox', 'vehicle_gateway', 'digital_key_registry'], distance: 22, height: 12 },
  DK_AD_NONCE_CHECK:        { focusNodeIds: ['vehicle_tbox', 'vehicle_gateway', 'cloud_service'], distance: 22, height: 12 },
  DK_AD_GRANT_CHECK:        { focusNodeIds: ['cloud_service', 'vehicle_gateway', 'digital_key_registry'], distance: 28, height: 15 },
  DK_AD_AUTHORIZED:         { focusNodeIds: ['digital_key_applicant', 'vehicle_gateway', 'digital_key_access_evidence_registry'], distance: 23, height: 12 },
  DK_AD_ATTACK_REPLAY:      { focusNodeIds: ['digital_key_applicant', 'vehicle_tbox'], distance: 16, height: 9 },
  DK_AD_DEFENSE_REPLAY_DENY: { focusNodeIds: ['vehicle_gateway', 'cloud_service', 'digital_key_access_evidence_registry'], distance: 24, height: 13 },
  DK_AD_ATTACK_FORGE_SIG:   { focusNodeIds: ['digital_key_applicant', 'vehicle_tbox'], distance: 16, height: 9 },
  DK_AD_DEFENSE_INVALID_SIG: { focusNodeIds: ['vehicle_gateway', 'digital_key_registry', 'digital_key_access_evidence_registry'], distance: 24, height: 13 },
  DK_AD_ATTACK_REVOKED:     { focusNodeIds: ['cloud_service', 'digital_key_registry', 'digital_key_applicant'], distance: 28, height: 15 },
  DK_AD_DEFENSE_REVOKED_DENY: { focusNodeIds: ['cloud_service', 'digital_key_registry', 'digital_key_access_evidence_registry'], distance: 26, height: 14 },
  DK_AD_COMPLETE:           { focusNodeIds: ['vehicle_gateway'], distance: 32, height: 18 }
}

/**
 * 三模式演示管理器
 */
export class DemoModeManager {
  // ============ 当前模式 ============
  private currentMode: DemoMode = 'ota'
  private carouselEnabled = true
  private carouselPauseMs = 2000  // 模式间暂停 2 秒
  private carouselPauseTimer: number | null = null
  /** OTA 模式轮播：当达到 COMPLETE 阶段时触发，而不是无限循环 */
  private otaCycleCompleted = false

  // ============ OTA 模式 ============
  private trustFlowManager: TrustFlowAnimationManager

  // ============ V2X 攻防模式 ============
  private v2xAdClock = new THREE.Clock()
  private v2xAdElapsedMs = 0
  private v2xAdPhaseIndex = 0
  private v2xAdPrevPhase: V2xAttackDefensePhase | null = null

  // ============ 数字钥匙攻防模式 ============
  private dkAdClock = new THREE.Clock()
  private dkAdElapsedMs = 0
  private dkAdPhaseIndex = 0
  private dkAdPrevPhase: DkAttackDefensePhase | null = null

  // ============ 公共速度倍率 ============
  private speedMultiplier: number = 1

  // ============ 暂停 ============
  private paused = false

  // ============ 回调 ============
  public onModeChange: ((newMode: DemoMode, prevMode: DemoMode) => void) | null = null
  public onPhaseChange: ((state: DemoPhaseState) => void) | null = null

  constructor() {
    this.trustFlowManager = new TrustFlowAnimationManager()
    this.trustFlowManager.reset()
    this.trustFlowManager.onPhaseEnter = (phase: TrustFlowPhase): void => {
      if (this.currentMode === 'ota') {
        this.emitPhaseState()
      }
    }
  }

  // ============ 公共 API ============

  public getMode(): DemoMode { return this.currentMode }

  public getAvailableModes(): DemoMode[] { return [...DEMO_MODE_ORDER] }

  public getTrustFlowManager(): TrustFlowAnimationManager { return this.trustFlowManager }

  public isPaused(): boolean { return this.paused }

  public setPaused(paused: boolean): void { this.paused = paused }

  public getSpeedMultiplier(): number { return this.speedMultiplier }

  public setSpeedMultiplier(speed: number): void {
    this.speedMultiplier = speed
  }

  /**
   * 切换演示模式
   */
  public setMode(mode: DemoMode): void {
    if (mode === this.currentMode) return
    const prev = this.currentMode
    this.currentMode = mode
    this.otaCycleCompleted = false

    // 清除轮播暂停定时器
    if (this.carouselPauseTimer) {
      window.clearTimeout(this.carouselPauseTimer)
      this.carouselPauseTimer = null
    }

    // 重置新模式的状态
    if (mode === 'v2x_attack_defense') {
      this.resetV2xAd()
    } else if (mode === 'dk_attack_defense') {
      this.resetDkAd()
    } else if (mode === 'ota') {
      this.trustFlowManager.reset()
    }

    this.onModeChange?.(mode, prev)
    this.emitPhaseState()
    logger.info('DemoMode', `Mode changed: ${prev} → ${mode}`)
  }

  /**
   * 每帧更新
   */
  public update(): DemoPhaseState {
    if (this.paused) return this.getCurrentState()

    switch (this.currentMode) {
      case 'ota':
        // 轮播模式：OTA 只播放一轮（从 IDLE 到 COMPLETE），然后自动切换
        if (this.carouselEnabled && this.otaCycleCompleted) {
          // 等待轮播暂停时间后自动切换
          return this.getCurrentState()
        }
        // 设置 singleCycle 在轮播模式下为 true，手动模式下为 false
        this.trustFlowManager.setSingleCycle(this.carouselEnabled)
        this.trustFlowManager.update()
        // 检测 OTA 是否完成一轮循环
        if (this.trustFlowManager.getState().phase === 'COMPLETE' && !this.otaCycleCompleted) {
          this.otaCycleCompleted = true
          this.autoAdvanceMode()
        }
        break
      case 'v2x_attack_defense':
        this.updateV2xAd()
        break
      case 'dk_attack_defense':
        this.updateDkAd()
        break
    }

    return this.getCurrentState()
  }

  /**
   * 步骤前进
   */
  public stepForward(): void {
    switch (this.currentMode) {
      case 'ota': {
        const currentIdx = this.trustFlowManager.getState().phaseIndex
        const nextIdx = Math.min(currentIdx + 1, TRUST_FLOW_PHASES.length - 1)
        this.trustFlowManager.jumpToPhaseIndex(nextIdx)
        this.emitPhaseState()
        break
      }
      case 'v2x_attack_defense':
        this.v2xAdPhaseIndex = Math.min(this.v2xAdPhaseIndex + 1, V2X_ATTACK_DEFENSE_PHASES.length - 1)
        this.v2xAdElapsedMs = this.getPhaseStartMs(V2X_ATTACK_DEFENSE_PHASES, this.v2xAdPhaseIndex)
        this.emitPhaseState()
        break
      case 'dk_attack_defense':
        this.dkAdPhaseIndex = Math.min(this.dkAdPhaseIndex + 1, DK_ATTACK_DEFENSE_PHASES.length - 1)
        this.dkAdElapsedMs = this.getPhaseStartMs(DK_ATTACK_DEFENSE_PHASES, this.dkAdPhaseIndex)
        this.emitPhaseState()
        break
    }
  }

  /**
   * 步骤后退
   */
  public stepBackward(): void {
    switch (this.currentMode) {
      case 'ota': {
        const currentIdx = this.trustFlowManager.getState().phaseIndex
        const prevIdx = Math.max(currentIdx - 1, 0)
        this.trustFlowManager.jumpToPhaseIndex(prevIdx)
        this.emitPhaseState()
        break
      }
      case 'v2x_attack_defense':
        this.v2xAdPhaseIndex = Math.max(this.v2xAdPhaseIndex - 1, 0)
        this.v2xAdElapsedMs = this.getPhaseStartMs(V2X_ATTACK_DEFENSE_PHASES, this.v2xAdPhaseIndex)
        this.emitPhaseState()
        break
      case 'dk_attack_defense':
        this.dkAdPhaseIndex = Math.max(this.dkAdPhaseIndex - 1, 0)
        this.dkAdElapsedMs = this.getPhaseStartMs(DK_ATTACK_DEFENSE_PHASES, this.dkAdPhaseIndex)
        this.emitPhaseState()
        break
    }
  }

  /**
   * 获取当前阶段的相机焦点
   */
  public getPhaseFocus(): PhaseFocus {
    switch (this.currentMode) {
      case 'ota':
        return this.trustFlowManager.getPhaseFocusPosition()
      case 'v2x_attack_defense': {
        const phase = V2X_ATTACK_DEFENSE_PHASES[this.v2xAdPhaseIndex]?.phase ?? 'V2X_AD_IDLE'
        return V2X_AD_FOCUS_MAP[phase] ?? V2X_AD_FOCUS_MAP.V2X_AD_IDLE
      }
      case 'dk_attack_defense': {
        const phase = DK_ATTACK_DEFENSE_PHASES[this.dkAdPhaseIndex]?.phase ?? 'DK_AD_IDLE'
        return DK_AD_FOCUS_MAP[phase] ?? DK_AD_FOCUS_MAP.DK_AD_IDLE
      }
    }
  }

  /**
   * 获取当前模式的阶段总数
   */
  public getTotalPhases(): number {
    switch (this.currentMode) {
      case 'ota': return TRUST_FLOW_PHASES.length
      case 'v2x_attack_defense': return V2X_ATTACK_DEFENSE_PHASES.length
      case 'dk_attack_defense': return DK_ATTACK_DEFENSE_PHASES.length
    }
  }

  /**
   * 获取当前阶段索引
   */
  public getCurrentPhaseIndex(): number {
    switch (this.currentMode) {
      case 'ota': return this.trustFlowManager.getState().phaseIndex
      case 'v2x_attack_defense': return this.v2xAdPhaseIndex
      case 'dk_attack_defense': return this.dkAdPhaseIndex
    }
  }

  /**
   * 是否为攻击阶段
   */
  public isAttackPhase(): boolean {
    switch (this.currentMode) {
      case 'ota': return false
      case 'v2x_attack_defense':
        return V2X_ATTACK_DEFENSE_PHASES[this.v2xAdPhaseIndex]?.isAttackPhase ?? false
      case 'dk_attack_defense':
        return DK_ATTACK_DEFENSE_PHASES[this.dkAdPhaseIndex]?.isAttackPhase ?? false
    }
  }

  public isCarouselEnabled(): boolean { return this.carouselEnabled }

  public setCarouselEnabled(enabled: boolean): void { this.carouselEnabled = enabled }

  /**
   * 跳转到指定域的第一个阶段
   * @param domain 目标域名称（如 'cloud', 'vehicle', 'blockchain', 'idle'）
   */
  public jumpToDomain(domain: string): void {
    switch (this.currentMode) {
      case 'ota': {
        const phaseIndex = TRUST_FLOW_PHASES.findIndex(p => p.domain === domain)
        if (phaseIndex >= 0) {
          this.trustFlowManager.jumpToPhaseIndex(phaseIndex)
        }
        break
      }
      case 'v2x_attack_defense': {
        const phaseIndex = V2X_ATTACK_DEFENSE_PHASES.findIndex(p => p.domain === domain)
        if (phaseIndex >= 0) {
          this.v2xAdPhaseIndex = phaseIndex
          this.v2xAdElapsedMs = this.getPhaseStartMs(V2X_ATTACK_DEFENSE_PHASES, phaseIndex)
        }
        break
      }
      case 'dk_attack_defense': {
        const phaseIndex = DK_ATTACK_DEFENSE_PHASES.findIndex(p => p.domain === domain)
        if (phaseIndex >= 0) {
          this.dkAdPhaseIndex = phaseIndex
          this.dkAdElapsedMs = this.getPhaseStartMs(DK_ATTACK_DEFENSE_PHASES, phaseIndex)
        }
        break
      }
    }
    this.emitPhaseState()
    logger.info('DemoMode', `Domain jump to: ${domain}`)
  }

  /**
   * 跳转到指定阶段索引
   * @param phaseIndex 目标阶段索引
   */
  public jumpToPhase(phaseIndex: number): void {
    switch (this.currentMode) {
      case 'ota':
        this.trustFlowManager.jumpToPhaseIndex(phaseIndex)
        break
      case 'v2x_attack_defense':
        this.v2xAdPhaseIndex = Math.max(0, Math.min(phaseIndex, V2X_ATTACK_DEFENSE_PHASES.length - 1))
        this.v2xAdElapsedMs = this.getPhaseStartMs(V2X_ATTACK_DEFENSE_PHASES, this.v2xAdPhaseIndex)
        break
      case 'dk_attack_defense':
        this.dkAdPhaseIndex = Math.max(0, Math.min(phaseIndex, DK_ATTACK_DEFENSE_PHASES.length - 1))
        this.dkAdElapsedMs = this.getPhaseStartMs(DK_ATTACK_DEFENSE_PHASES, this.dkAdPhaseIndex)
        break
    }
    this.emitPhaseState()
  }

  // ============ 私有方法 ============

  private getCurrentState(): DemoPhaseState {
    switch (this.currentMode) {
      case 'ota': {
        const tfState = this.trustFlowManager.getState()
        const phaseDef = TRUST_FLOW_PHASES[tfState.phaseIndex]
        return {
          mode: 'ota',
          phaseIndex: tfState.phaseIndex,
          totalPhases: TRUST_FLOW_PHASES.length,
          phase: phaseDef?.phase ?? 'IDLE',
          message: tfState.message,
          description: phaseDef?.description ?? '',
          isAttackPhase: false,
          domain: tfState.domain,
          phaseProgress: tfState.phaseProgress
        }
      }
      case 'v2x_attack_defense': {
        const phaseDef = V2X_ATTACK_DEFENSE_PHASES[this.v2xAdPhaseIndex]
        return {
          mode: 'v2x_attack_defense',
          phaseIndex: this.v2xAdPhaseIndex,
          totalPhases: V2X_ATTACK_DEFENSE_PHASES.length,
          phase: phaseDef?.phase ?? 'V2X_AD_IDLE',
          message: phaseDef?.message ?? '',
          description: phaseDef?.description ?? '',
          isAttackPhase: phaseDef?.isAttackPhase ?? false,
          domain: phaseDef?.domain ?? 'idle',
          phaseProgress: this.getV2xAdPhaseProgress()
        }
      }
      case 'dk_attack_defense': {
        const phaseDef = DK_ATTACK_DEFENSE_PHASES[this.dkAdPhaseIndex]
        return {
          mode: 'dk_attack_defense',
          phaseIndex: this.dkAdPhaseIndex,
          totalPhases: DK_ATTACK_DEFENSE_PHASES.length,
          phase: phaseDef?.phase ?? 'DK_AD_IDLE',
          message: phaseDef?.message ?? '',
          description: phaseDef?.description ?? '',
          isAttackPhase: phaseDef?.isAttackPhase ?? false,
          domain: phaseDef?.domain ?? 'idle',
          phaseProgress: this.getDkAdPhaseProgress()
        }
      }
    }
  }

  private emitPhaseState(): void {
    this.onPhaseChange?.(this.getCurrentState())
  }

  // ─── V2X 攻防模式 ───

  private resetV2xAd(): void {
    this.v2xAdClock.start()
    this.v2xAdElapsedMs = 0
    this.v2xAdPhaseIndex = 0
    this.v2xAdPrevPhase = null
  }

  private updateV2xAd(): void {
    const delta = this.v2xAdClock.getDelta() * 1000 * this.speedMultiplier
    this.v2xAdElapsedMs += delta

    const totalDuration = V2X_ATTACK_DEFENSE_PHASES.reduce((s, p) => s + p.durationMs, 0)
    if (this.v2xAdElapsedMs >= totalDuration) {
      // 模式完成，轮播到下一个模式
      this.v2xAdElapsedMs = totalDuration
      this.v2xAdPhaseIndex = V2X_ATTACK_DEFENSE_PHASES.length - 1
      this.autoAdvanceMode()
      return
    }

    // 查找当前阶段
    let cursor = 0
    for (let i = 0; i < V2X_ATTACK_DEFENSE_PHASES.length; i++) {
      const phase = V2X_ATTACK_DEFENSE_PHASES[i]
      const phaseEnd = cursor + phase.durationMs
      if (this.v2xAdElapsedMs <= phaseEnd) {
        if (this.v2xAdPhaseIndex !== i) {
          this.v2xAdPhaseIndex = i
          this.emitPhaseState()
        }
        break
      }
      cursor = phaseEnd
    }
  }

  private getV2xAdPhaseProgress(): number {
    let cursor = 0
    for (let i = 0; i < V2X_ATTACK_DEFENSE_PHASES.length; i++) {
      const phase = V2X_ATTACK_DEFENSE_PHASES[i]
      const phaseEnd = cursor + phase.durationMs
      if (i === this.v2xAdPhaseIndex) {
        return THREE.MathUtils.clamp((this.v2xAdElapsedMs - cursor) / phase.durationMs, 0, 1)
      }
      cursor = phaseEnd
    }
    return 1
  }

  // ─── 数字钥匙攻防模式 ───

  private resetDkAd(): void {
    this.dkAdClock.start()
    this.dkAdElapsedMs = 0
    this.dkAdPhaseIndex = 0
    this.dkAdPrevPhase = null
  }

  private updateDkAd(): void {
    const delta = this.dkAdClock.getDelta() * 1000 * this.speedMultiplier
    this.dkAdElapsedMs += delta

    const totalDuration = DK_ATTACK_DEFENSE_PHASES.reduce((s, p) => s + p.durationMs, 0)
    if (this.dkAdElapsedMs >= totalDuration) {
      this.dkAdElapsedMs = totalDuration
      this.dkAdPhaseIndex = DK_ATTACK_DEFENSE_PHASES.length - 1
      this.autoAdvanceMode()
      return
    }

    let cursor = 0
    for (let i = 0; i < DK_ATTACK_DEFENSE_PHASES.length; i++) {
      const phase = DK_ATTACK_DEFENSE_PHASES[i]
      const phaseEnd = cursor + phase.durationMs
      if (this.dkAdElapsedMs <= phaseEnd) {
        if (this.dkAdPhaseIndex !== i) {
          this.dkAdPhaseIndex = i
          this.emitPhaseState()
        }
        break
      }
      cursor = phaseEnd
    }
  }

  private getDkAdPhaseProgress(): number {
    let cursor = 0
    for (let i = 0; i < DK_ATTACK_DEFENSE_PHASES.length; i++) {
      const phase = DK_ATTACK_DEFENSE_PHASES[i]
      const phaseEnd = cursor + phase.durationMs
      if (i === this.dkAdPhaseIndex) {
        return THREE.MathUtils.clamp((this.dkAdElapsedMs - cursor) / phase.durationMs, 0, 1)
      }
      cursor = phaseEnd
    }
    return 1
  }

  // ─── 辅助 ───

  private getPhaseStartMs(phases: readonly { durationMs: number }[], targetIndex: number): number {
    let ms = 0
    for (let i = 0; i < targetIndex; i++) {
      ms += phases[i].durationMs
    }
    return ms
  }

  private autoAdvanceMode(): void {
    if (!this.carouselEnabled) return
    if (this.carouselPauseTimer) return  // 已在暂停中

    this.carouselPauseTimer = window.setTimeout(() => {
      this.carouselPauseTimer = null
      const currentIdx = DEMO_MODE_ORDER.indexOf(this.currentMode)
      const nextIdx = (currentIdx + 1) % DEMO_MODE_ORDER.length
      this.setMode(DEMO_MODE_ORDER[nextIdx])
    }, this.carouselPauseMs)
  }

  /**
   * 重置所有模式状态
   */
  public reset(): void {
    this.trustFlowManager.reset()
    this.resetV2xAd()
    this.resetDkAd()
    this.currentMode = 'ota'
    this.paused = false
    if (this.carouselPauseTimer) {
      window.clearTimeout(this.carouselPauseTimer)
      this.carouselPauseTimer = null
    }
  }
}
