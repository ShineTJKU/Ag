/**
 * TrustFlowAnimationManager — TrustFlow OTA 安全升级状态机
 *
 * 职责：
 * - 驱动 17 阶段循环动画（IDLE → ... → COMPLETE → IDLE）
 * - 提供 onPhaseEnter 回调机制，阶段切换时通知监听器
 * - 提供 getPhaseFocusPosition() 返回当前阶段的相机焦点配置
 * - 维护 phaseIndex（当前阶段在数组中的索引）
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import type { TrustFlowPhase } from '@/three/config/demoScene.config'
import { TRUST_FLOW_PHASES } from '@/three/config/demoScene.config'
import { logger } from '@/utils/logger'

/**
 * TrustFlow 状态
 */
export interface TrustFlowState {
  /** 当前阶段 */
  phase: TrustFlowPhase
  /** 当前阶段进度 0-1 */
  phaseProgress: number
  /** 当前阶段消息 */
  message: string
  /** 循环内已过毫秒数 */
  elapsedMs: number
  /** 当前阶段在 TRUST_FLOW_PHASES 数组中的索引 */
  phaseIndex: number
  /** 当前阶段所属域 */
  domain: 'vehicle' | 'cloud' | 'blockchain' | 'idle'
}

/**
 * 阶段相机焦点配置
 */
export interface PhaseFocus {
  /** 需要聚焦的节点 ID 列表 */
  focusNodeIds: string[]
  /** 相机距离 */
  distance: number
  /** 相机高度 */
  height: number
}

/**
 * 阶段进入回调类型
 * @param phase 新阶段
 * @param prevPhase 前一个阶段（首次为 null）
 * @param phaseIndex 新阶段索引
 */
export type PhaseEnterCallback = (
  phase: TrustFlowPhase,
  prevPhase: TrustFlowPhase | null,
  phaseIndex: number
) => void

/**
 * 各阶段相机焦点配置
 *
 * 域分组策略：
 *   同一域内相机不飞行（避免频繁跳转）
 *   域切换时触发 flyTo
 *
 * 坐标系：
 *   车辆在原点，targetLength=10
 *   Cloud 节点约 (-10,12,-10) 到 (-14,9,4)
 *   Blockchain 约 (10~16, 8~11, -14~0)
 */
const PHASE_FOCUS_MAP: Record<TrustFlowPhase, PhaseFocus> = {
  // 空闲：全景俯视
  IDLE: {
    focusNodeIds: ['vehicle_gateway'],
    distance: 32,
    height: 18
  },

  // ── 云端域：固件包准备 ──
  RELEASE_PACKAGE_PREP: {
    focusNodeIds: ['cloud_service', 'frontend_console'],
    distance: 24,
    height: 14
  },

  // ── 区块链域：固件发布上链 ──
  FIRMWARE_RELEASE_ONCHAIN: {
    focusNodeIds: ['cloud_service', 'firmware_release_registry'],
    distance: 24,
    height: 14
  },

  // ── 区块链域：OTA 授权上链 ──
  OTA_ACCESS_GRANT_ONCHAIN: {
    focusNodeIds: ['cloud_service', 'ota_access_grant_registry'],
    distance: 24,
    height: 14
  },

  // ── 云端域：发布确认 ──
  RELEASE_PUBLISH_CONFIRMED: {
    focusNodeIds: ['besu_validator_1', 'cloud_service'],
    distance: 26,
    height: 15
  },

  // ── 云端域：分块下载 ──
  MANIFEST_CHUNKS_DOWNLOAD: {
    focusNodeIds: ['cloud_service', 'vehicle_gateway'],
    distance: 26,
    height: 15
  },

  // ── 区块链域：Gateway 查询链上固件发布 ──
  GATEWAY_CHAIN_RELEASE_QUERY: {
    focusNodeIds: ['vehicle_gateway', 'firmware_release_registry'],
    distance: 24,
    height: 14
  },

  // ── 区块链域：Gateway 比对链上固件哈希 ──
  GATEWAY_RELEASE_HASH_VERIFY: {
    focusNodeIds: ['firmware_release_registry', 'vehicle_gateway'],
    distance: 22,
    height: 13
  },

  // ── 区块链域：Gateway 查询链上安装授权 ──
  GATEWAY_GRANT_QUERY: {
    focusNodeIds: ['vehicle_gateway', 'ota_access_grant_registry'],
    distance: 24,
    height: 14
  },

  // ── 区块链域：Gateway 校验安装授权有效性 ──
  GATEWAY_GRANT_VERIFY: {
    focusNodeIds: ['ota_access_grant_registry', 'vehicle_gateway'],
    distance: 22,
    height: 13
  },

  // ── 云端域：密钥与解密 ──
  KEY_GRANT_DECRYPT_VERIFY: {
    focusNodeIds: ['cloud_service', 'vehicle_gateway'],
    distance: 26,
    height: 15
  },

  // ── 车内域 ──
  AB_SLOT_STAGE: {
    focusNodeIds: ['vehicle_gateway', 'slot_b_inactive'],
    distance: 14,
    height: 8
  },
  BOOT_ACTIVATE_VERIFY: {
    focusNodeIds: ['vehicle_gateway', 'vehicle_tbox'],
    distance: 14,
    height: 8
  },
  INSTALL_REPORT_ATTESTATION: {
    focusNodeIds: ['vehicle_tbox', 'cloud_service'],
    distance: 26,
    height: 15
  },

  // ── 区块链域：证据上链 ──
  EVIDENCE_HASH_CHAIN: {
    focusNodeIds: ['evidence_hash_chain', 'merkle_root'],
    distance: 22,
    height: 12
  },
  MERKLE_ROOT_BUILD: {
    focusNodeIds: ['evidence_hash_chain', 'merkle_root'],
    distance: 22,
    height: 12
  },
  BESU_ANCHOR: {
    focusNodeIds: ['merkle_root', 'besu_validator_2'],
    distance: 22,
    height: 12
  },
  AUDIT_TRACE: {
    focusNodeIds: ['besu_validator_2', 'frontend_console'],
    distance: 28,
    height: 14
  },

  // 完成：拉远全景，展示整个已完成的流程
  COMPLETE: {
    focusNodeIds: ['vehicle_gateway'],
    distance: 40,
    height: 22
  }
}

/**
 * TrustFlow OTA 动画状态机
 * 驱动 19 阶段循环，支持阶段进入回调和相机焦点查询
 */
export class TrustFlowAnimationManager {
  private readonly clock = new THREE.Clock()
  private elapsedMs = 0
  private readonly cycleDurationMs = TRUST_FLOW_PHASES.reduce((sum, item) => sum + item.durationMs, 0)
  /** 是否只播放一轮就停（轮播模式下使用） */
  private singleCycle = false
  private state: TrustFlowState = {
    phase: 'IDLE',
    phaseProgress: 0,
    message: TRUST_FLOW_PHASES[0].message,
    elapsedMs: 0,
    phaseIndex: 0,
    domain: 'idle'
  }

  /** 上一帧的阶段（用于检测阶段切换） */
  private prevPhase: TrustFlowPhase | null = null

  /** 阶段进入回调 */
  public onPhaseEnter: PhaseEnterCallback | null = null

  /**
   * 设置是否只播放一轮
   * @param singleCycle true = 播放到 COMPLETE 后停止，false = 无限循环
   */
  public setSingleCycle(singleCycle: boolean): void {
    this.singleCycle = singleCycle
  }

  /**
   * 重置状态机到初始阶段
   */
  public reset(): void {
    this.clock.start()
    this.elapsedMs = 0
    this.prevPhase = null
    this.state = {
      phase: 'IDLE',
      phaseProgress: 0,
      message: TRUST_FLOW_PHASES[0].message,
      elapsedMs: 0,
      phaseIndex: 0,
      domain: 'idle'
    }
    logger.info('TrustFlow', 'State machine reset to IDLE')
  }

  /**
   * 每帧更新状态
   * 驱动阶段循环，检测阶段切换并触发 onPhaseEnter 回调
   *
   * @returns 当前 TrustFlowState
   */
  public update(): TrustFlowState {
    const deltaMs = this.clock.getDelta() * 1000

    // 单轮模式下，到达 COMPLETE 后不再循环
    if (this.singleCycle && this.elapsedMs + deltaMs >= this.cycleDurationMs) {
      this.elapsedMs = this.cycleDurationMs - 1  // 保持在最后一个阶段（COMPLETE）
    } else {
      this.elapsedMs = (this.elapsedMs + deltaMs) % this.cycleDurationMs
    }

    let cursor = 0
    for (let index = 0; index < TRUST_FLOW_PHASES.length; index++) {
      const item = TRUST_FLOW_PHASES[index]
      const phaseEnd = cursor + item.durationMs
      if (this.elapsedMs <= phaseEnd) {
        const newPhase = item.phase
        const newPhaseIndex = index

        // 检测阶段切换
        if (this.prevPhase !== newPhase) {
          const prev = this.prevPhase
          this.prevPhase = newPhase
          if (this.onPhaseEnter) {
            this.onPhaseEnter(newPhase, prev, newPhaseIndex)
          }
        }

        this.state = {
          phase: newPhase,
          phaseProgress: THREE.MathUtils.clamp((this.elapsedMs - cursor) / item.durationMs, 0, 1),
          message: item.message,
          elapsedMs: this.elapsedMs,
          phaseIndex: newPhaseIndex,
          domain: item.domain
        }
        return this.state
      }
      cursor = phaseEnd
    }

    // 安全兜底
    this.state = {
      phase: TRUST_FLOW_PHASES[0].phase,
      phaseProgress: 0,
      message: TRUST_FLOW_PHASES[0].message,
      elapsedMs: this.elapsedMs,
      phaseIndex: 0,
      domain: 'idle'
    }
    return this.state
  }

  /**
   * 获取当前状态
   */
  public getState(): TrustFlowState {
    return this.state
  }

  /**
   * 获取当前阶段的相机焦点配置
   */
  public getPhaseFocusPosition(): PhaseFocus {
    return PHASE_FOCUS_MAP[this.state.phase] ?? PHASE_FOCUS_MAP.IDLE
  }

  /**
   * 获取指定阶段的相机焦点配置
   */
  public getPhaseFocusForPhase(phase: TrustFlowPhase): PhaseFocus {
    return PHASE_FOCUS_MAP[phase] ?? PHASE_FOCUS_MAP.IDLE
  }

  /**
   * 跳转到指定阶段索引
   * 设置 elapsedMs 到目标阶段的起始时间，下一帧 update() 将检测到阶段切换
   *
   * @param phaseIndex 目标阶段索引
   */
  public jumpToPhaseIndex(phaseIndex: number): void {
    const clampedIndex = Math.max(0, Math.min(phaseIndex, TRUST_FLOW_PHASES.length - 1))
    let targetMs = 0
    for (let i = 0; i < clampedIndex; i++) {
      targetMs += TRUST_FLOW_PHASES[i].durationMs
    }
    this.elapsedMs = targetMs
    // 强制下一帧检测阶段切换
    this.prevPhase = null
    logger.info('TrustFlow', `Jump to phase index ${clampedIndex} (${TRUST_FLOW_PHASES[clampedIndex].phase})`)
  }
}
