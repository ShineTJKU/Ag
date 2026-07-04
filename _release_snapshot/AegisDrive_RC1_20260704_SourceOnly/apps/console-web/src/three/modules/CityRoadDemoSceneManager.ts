/**
 * CityRoadDemoSceneManager — 演示场景管理器
 *
 * 职责：
 * - 使用全息节点工厂创建安全节点（active/dim 两态）
 * - 创建流光通道（tube + orb + 粒子流），粒子沿 curve 运动，颜色按阶段区分
 * - 阶段化视觉叙事：为每个阶段创建独特视觉元素（阶段特效系统）
 * - 全息地面网格 + 相机焦点提示
 * - 每帧更新节点浮动、脉冲盘呼吸、流光 orb 位置、粒子运动、阶段特效动画
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules import，禁止 window.THREE
 */
import * as THREE from 'three'
import {
  DEMO_SCENE_CONFIG,
  TRUST_FLOW_PHASES,
  V2X_ATTACK_DEFENSE_PHASES,
  DK_ATTACK_DEFENSE_PHASES,
  type TrustFlowPhase
} from '@/three/config/demoScene.config'
import { BESU_VALIDATOR_LINKS, FLOW_ROUTES, V2X_AD_FLOW_ROUTES, DK_AD_FLOW_ROUTES } from '@/three/config/flowRoutes.config'
import {
  SECURITY_NODES,
  TRUST_STAGE_LABEL_OFFSET,
  type SecurityNodeConfig
} from '@/three/config/securityNodes.config'
import { VEHICLE_FLEET_CONFIG, type VehiclePlacementConfig } from '@/three/config/vehicleFleet.config'
import {
  DemoNodeFactory,
  PHASE_COLORS,
  type DemoNodeBundle,
  type HologramGrid,
  type PhaseEffect,
  type PhaseEffectContext
} from './DemoNodeFactory'
import type { DemoPhaseState } from './DemoModeManager'
import { logger } from '@/utils/logger'

/**
 * 流光通道 — 包含管道、球体、曲线和粒子流
 */
interface FlowChannel {
  id: string
  phases: string[]            // TrustFlowPhase | V2xAttackDefensePhase | DkAttackDefensePhase
  fromNodeId: string
  toNodeId: string
  tube: THREE.Mesh
  orb: THREE.Mesh
  curve: THREE.CatmullRomCurve3
  particles: THREE.Points
  particleCount: number
  particleSpeeds: Float32Array
  color: number
  colorByPhase: Map<string, number>
  directionByPhase: Map<string, 1 | -1>
}

type FlowRouteLike = {
  id: string
  phase: string
  fromNodeId: string
  toNodeId: string
  midOffset: THREE.Vector3
  color?: number
  radius?: number
}

type V2xVoteIndicatorStatus =
  | 'voting_green'
  | 'voting_red'
  | 'hostile_red'
  | 'legitimate'
  | 'idle'

/**
 * TrustFlow 可视化状态（公共接口，保持兼容）
 */
export interface TrustFlowVisualState {
  phase: TrustFlowPhase
  phaseProgress: number
  message: string
}

/**
 * 城市道路演示场景管理器
 * 管理 13 阶段循环的 3D 视觉叙事
 */
export class CityRoadDemoSceneManager {
  // ============ 场景层级 ============
  private readonly root = new THREE.Group()
  private readonly roadEnvironmentRoot = new THREE.Group()
  private readonly roadsideUnitRoot = new THREE.Group()
  private readonly cloudServiceNodeRoot = new THREE.Group()
  private readonly gatewayNodeRoot = new THREE.Group()
  private readonly evidenceAnchorRoot = new THREE.Group()
  private readonly blockchainNodeRoot = new THREE.Group()
  private readonly dataFlowRoot = new THREE.Group()
  private readonly helperLabelRoot = new THREE.Group()
  private readonly v2xVehicleRoot = new THREE.Group()
  private readonly phaseEffectRoot = new THREE.Group()
  private readonly domainZoneRoot = new THREE.Group()

  // ============ 场景对象 ============
  private environmentModel: THREE.Object3D | null = null
  private stageLabel: THREE.Sprite | null = null
  private vehicleDecisionRing: THREE.Mesh | null = null
  private vehicleGroup: THREE.Object3D | null = null
  private hologramGrid: HologramGrid | null = null

  // ============ 流光与节点 ============
  private flowChannels: FlowChannel[] = []
  private v2xVehicleGroups: THREE.Object3D[] = []
  /** V2X 投票状态指示器（peerId → THREE.Group） */
  private v2xVoteIndicators = new Map<string, THREE.Group>()
  /** V2X 投票状态缓存，避免每帧重建标签/纹理 */
  private v2xVoteIndicatorStatuses = new Map<string, V2xVoteIndicatorStatus>()
  private readonly nodeBundles = new Map<string, DemoNodeBundle>()
  private readonly nodeConfigs = new Map<string, SecurityNodeConfig>()
  private readonly nodePositions = new Map<string, THREE.Vector3>()
  private readonly v2xVehiclePositions = new Map<string, THREE.Vector3>()

  // ============ 阶段特效 ============
  private currentPhaseEffect: PhaseEffect | null = null
  /** 主车辆护盾特效（攻击阶段并行运行） */
  private vehicleShieldEffect: PhaseEffect | null = null
  /** 当前可视化阶段（字符串，兼容所有模式） */
  private currentVisualPhase: string | null = null
  /** 当前可视化模式（用于检测模式切换并做安全清理） */
  private currentVisualMode: string | null = null

  // ============ 临时变量 ============
  private readonly temp = new THREE.Vector3()
  private readonly activeColor = new THREE.Color(DEMO_SCENE_CONFIG.nodeColor)
  private readonly dimColor = new THREE.Color(DEMO_SCENE_CONFIG.nodeColorDim)
  private readonly vehicleAnchorPosition = new THREE.Vector3()
  private readonly cityScale = 3

  constructor() {
    this.root.name = DEMO_SCENE_CONFIG.environmentRootName
    this.roadEnvironmentRoot.name = 'roadEnvironmentRoot'
    this.roadEnvironmentRoot.scale.setScalar(this.cityScale)
    this.roadsideUnitRoot.name = 'roadsideUnitRoot'
    this.cloudServiceNodeRoot.name = 'cloudServiceNodeRoot'
    this.gatewayNodeRoot.name = 'gatewayNodeRoot'
    this.evidenceAnchorRoot.name = 'evidenceAnchorRoot'
    this.blockchainNodeRoot.name = 'blockchainNodeRoot'
    this.dataFlowRoot.name = 'dataFlowRoot'
    this.helperLabelRoot.name = 'helperLabelRoot'
    this.v2xVehicleRoot.name = 'v2xVehicleRoot'
    this.phaseEffectRoot.name = 'phaseEffectRoot'
    this.domainZoneRoot.name = 'domainZoneRoot'

    this.root.add(
      this.roadEnvironmentRoot,
      this.v2xVehicleRoot,
      this.domainZoneRoot,
      this.roadsideUnitRoot,
      this.cloudServiceNodeRoot,
      this.gatewayNodeRoot,
      this.evidenceAnchorRoot,
      this.blockchainNodeRoot,
      this.dataFlowRoot,
      this.helperLabelRoot,
      this.phaseEffectRoot
    )
  }

  // ============ 公共 API ============

  /**
   * 获取演示场景根 Group
   */
  public getRoot(): THREE.Group {
    return this.root
  }

  /**
   * 设置城市道路环境模型
   */
  public setEnvironmentModel(model: THREE.Object3D): void {
    this.roadEnvironmentRoot.clear()
    this.environmentModel = model
    model.name = 'roadEnvironmentAsset'
    this.roadEnvironmentRoot.add(model)
    this.syncLayoutToEnvironment()
    this.positionVehicle()
    this.createV2XVehicleModels()
  }

  /**
   * 挂载车辆 Group
   */
  public attachVehicle(vehicleGroup: THREE.Object3D): void {
    this.vehicleGroup = vehicleGroup
    this.fitVehicleToLaneWidth(vehicleGroup)
    if (!this.vehicleDecisionRing) {
      this.vehicleDecisionRing = DemoNodeFactory.createVehicleDecisionRing(DEMO_SCENE_CONFIG.nodeColor)
      vehicleGroup.add(this.vehicleDecisionRing)
    }
    this.positionVehicle()
    this.createV2XVehicleModels()
  }

  /**
   * 构建演示节点、流光通道、全息网格
   */
  public buildDemoNodes(): void {
    // 确保节点位置已初始化（无环境模型时使用 fallback 位置）
    // 如果 nodePositions 为空，调用 syncLayoutToEnvironment() 来用 fallback 位置填充。
    // 即使没有环境模型，syncLayoutToEnvironment() 也能正常工作
    // （findAnchorPosition() 检测到 environmentModel 为 null 后直接返回 fallback 位置）
    if (this.nodePositions.size === 0) {
      this.syncLayoutToEnvironment()
    }

    // 确保对等车辆位置已填充后创建 V2X 车辆模型（Tesla 克隆缩小）
    this.createV2XVehicleModels()

    this.roadsideUnitRoot.clear()
    this.cloudServiceNodeRoot.clear()
    this.gatewayNodeRoot.clear()
    this.evidenceAnchorRoot.clear()
    this.blockchainNodeRoot.clear()
    this.dataFlowRoot.clear()
    this.helperLabelRoot.clear()
    this.phaseEffectRoot.clear()
    this.domainZoneRoot.clear()
    this.clearPhaseEffect()
    this.flowChannels = []
    this.nodeBundles.clear()

    // 创建全息地面网格
    this.createHologramGrid()

    // 创建域分区地面标记与域标签
    this.createDomainZoneMarkers()

    // 创建安全节点（跳过对等车辆——由 Tesla 模型克隆 createV2XVehicleModels 处理）
    SECURITY_NODES.forEach((node) => {
      if (node.kind === 'peer_vehicle') return
      const bundle = this.createNodeBundle(node)
      const position = this.nodePositions.get(node.id) ?? node.fallbackPosition
      bundle.root.position.copy(position)
      bundle.root.scale.setScalar(this.getNodeScale(node))
      bundle.root.userData.securityNode = node
      this.attachInternalModules(bundle.root, node)
      this.getNodeRoot(node).add(bundle.root)
      this.nodeBundles.set(node.id, bundle)
      this.nodeConfigs.set(node.id, node)
    })

    // 创建阶段标签
    this.stageLabel = DemoNodeFactory.createStageLabel('AegisDrive Twin Ready')
    this.stageLabel.userData.message = 'AegisDrive Twin Ready'
    this.stageLabel.position.copy(this.vehicleAnchorPosition).add(TRUST_STAGE_LABEL_OFFSET)
    this.helperLabelRoot.add(this.stageLabel)

    // 创建流光通道
    this.createFlowChannels()

    // 应用初始视觉状态
    this.applyVisualState({
      mode: 'ota',
      phaseIndex: 0,
      totalPhases: TRUST_FLOW_PHASES.length,
      phase: 'IDLE',
      message: 'AegisDrive TrustFlow Ready',
      description: 'AegisDrive Twin Ready',
      isAttackPhase: false,
      domain: 'idle',
      phaseProgress: 0
    }, 0)

    logger.info('DemoScene', `Built ${this.nodeBundles.size} nodes, ${this.flowChannels.length} flow channels`)
  }

  /**
   * 每帧更新
   * @param timeSeconds 当前时间（秒）
   * @param state TrustFlow 可视化状态
   */
  public update(timeSeconds: number, state: DemoPhaseState | null): void {
    const pulseBase = 1 + Math.sin(timeSeconds * DEMO_SCENE_CONFIG.pulseSpeed) * 0.06

    // 更新节点浮动与旋转
    let nodeIndex = 0
    this.nodeBundles.forEach((bundle) => {
      bundle.pulse.scale.setScalar(pulseBase + nodeIndex * 0.004)
      bundle.root.rotation.y = Math.sin(timeSeconds * 0.12 + nodeIndex) * 0.035

      // 旋转装饰网格
      if (bundle.spinMeshes) {
        bundle.spinMeshes.forEach((mesh) => {
          const speed = (mesh.userData.spinSpeed as number | undefined) ?? 0.3
          if (mesh.rotation) {
            mesh.rotation.y += speed * 0.016
          }
        })
      }

      // 浮动装饰网格（周期性浮动，基于初始 Y 偏移）
      if (bundle.floatMeshes) {
        bundle.floatMeshes.forEach((mesh, floatIndex) => {
          // 首次记录基础 Y 位置
          if (mesh.userData.baseY === undefined) {
            mesh.userData.baseY = mesh.position.y
          }
          mesh.position.y = mesh.userData.baseY + Math.sin(timeSeconds * 1.5 + nodeIndex + floatIndex) * 0.08
        })
      }

      // 更新云节点上升粒子
      this.updateCloudParticles(bundle, timeSeconds)

      nodeIndex++
    })

    // 更新全息地面网格
    if (this.hologramGrid) {
      this.hologramGrid.material.uniforms.uTime.value = timeSeconds
      if (state) {
        const gridPhaseKey = state.phase || 'IDLE'
        const phaseColor = new THREE.Color(PHASE_COLORS[gridPhaseKey as any] ?? DEMO_SCENE_CONFIG.nodeColor)
        this.hologramGrid.material.uniforms.uColor.value.lerp(phaseColor, 0.05)
      }
    }

    // 应用可视化状态（包括流光、节点状态、阶段特效）
    if (state) {
      this.applyVisualState(state, timeSeconds)
    }
  }

  /**
   * 应用可视化状态
   * 控制节点亮灭、流光通道激活、阶段特效创建与更新
   */
  public applyVisualState(state: DemoPhaseState, elapsedSeconds: number): void {
    // 使用 phase 标识符做流光通道匹配（而非 message 显示文字）
    const phaseKey = state.phase || 'IDLE'
    this.applyModeVisibility(state.mode)

    // 模式切换检测——重置所有特效和车辆状态
    if (this.currentVisualMode !== state.mode) {
      this.clearPhaseEffect()
      this.clearPeerVehicleHostile()
      // 重置所有投票指示器为 idle
      this.v2xVoteIndicators.forEach((indicator, peerId) => {
        this.setVoteIndicatorStatus(indicator, peerId, 'idle')
      })
      this.currentVisualPhase = null
      this.currentVisualMode = state.mode
      logger.info('DemoScene', `Mode changed: ${this.currentVisualMode} → ${state.mode}, all effects cleared`)
    }

    // 阶段切换检测
    if (this.currentVisualPhase !== phaseKey) {
      this.clearPhaseEffect()
      this.spawnPhaseEffect(phaseKey as TrustFlowPhase, state.isAttackPhase)
      this.currentVisualPhase = phaseKey
    }

    // 确定激活的节点
    const activeNodeIds = new Set<string>()
    this.flowChannels.forEach((channel) => {
      const participates = channel.phases.some((channelPhase) => channelPhase === phaseKey || this.isPhaseComplete(channelPhase, phaseKey))
      if (participates) {
        if (this.isNodeIdVisibleInMode(channel.fromNodeId, state.mode)) activeNodeIds.add(channel.fromNodeId)
        if (this.isNodeIdVisibleInMode(channel.toNodeId, state.mode)) activeNodeIds.add(channel.toNodeId)
      }
    })

    // 阶段颜色（攻击阶段用红色）
    const phaseColorHex = PHASE_COLORS[phaseKey as any] ?? (state.isAttackPhase ? 0xff2222 : DEMO_SCENE_CONFIG.nodeColor)
    const phaseColor = phaseKey === 'COMPLETE' || phaseKey === 'DK_AD_COMPLETE' || phaseKey === 'V2X_AD_COMPLETE'
      ? new THREE.Color(0x00ff88)
      : new THREE.Color(phaseColorHex)

    // 更新节点状态
    this.nodeBundles.forEach((bundle, id) => {
      const nodeVisible = this.isNodeIdVisibleInMode(id, state.mode)
      bundle.root.visible = nodeVisible
      if (!nodeVisible) return

      const active = activeNodeIds.has(id) || phaseKey === 'COMPLETE' || phaseKey === 'DK_AD_COMPLETE' || phaseKey === 'V2X_AD_COMPLETE'
      this.setBundleState(bundle, active, phaseColor)

      // 单独处理标签精灵透明度：活跃节点标签高亮，非活跃节点标签暗淡
      bundle.root.children.forEach((child) => {
        if (child instanceof THREE.Sprite && child.name !== 'trustStageLabel') {
          const mat = child.material as THREE.SpriteMaterial
          mat.opacity = active ? 0.95 : 0.15
        }
      })
    })

    // 更新车辆决策环（攻击阶段变红）
    if (this.vehicleDecisionRing) {
      const material = this.vehicleDecisionRing.material as THREE.MeshBasicMaterial
      if (state.isAttackPhase) {
        material.color.set(0xff2222)
        material.opacity = 0.15 + Math.sin(elapsedSeconds * 3.4) * 0.06
      } else {
        material.color.set(phaseColor)
        const ringActive = ['GATEWAY_CHAIN_RELEASE_QUERY', 'GATEWAY_RELEASE_HASH_VERIFY', 'GATEWAY_GRANT_QUERY', 'GATEWAY_GRANT_VERIFY', 'KEY_GRANT_DECRYPT_VERIFY', 'AB_SLOT_STAGE', 'BOOT_ACTIVATE_VERIFY', 'INSTALL_REPORT_ATTESTATION', 'V2X_AD_BFT_VOTE', 'V2X_AD_QUORUM_REACHED', 'DK_AD_AUTHORIZED'].includes(state.phase)
        material.opacity = ringActive ? 0.15 + Math.sin(elapsedSeconds * 3.4) * 0.06 : 0.06
      }
    }

    // 仅 Sybil 阶段改变攻击车辆车身颜色；主车受攻击时只显示红色决策环/护盾。
    if (phaseKey !== 'V2X_AD_ATTACK_SYBIL') {
      this.clearPeerVehicleHostile()
    }

    // V2X 投票状态指示器更新
    this.updateV2xVoteIndicators(phaseKey)

    // 更新流光通道
    this.flowChannels.forEach((channel) => {
      const tubeMaterial = channel.tube.material as THREE.MeshBasicMaterial
      const channelVisible = this.isFlowChannelVisibleInMode(channel, state.mode)
      const isActive = channel.phases.includes(phaseKey)
      const isComplete = channel.phases.some((channelPhase) => this.isPhaseComplete(channelPhase, phaseKey))
      const radius = Number(channel.tube.userData.flowRadius ?? 0.04)
      const mainFlowBoost = radius >= 0.048 ? 1.12 : radius <= 0.026 ? 0.62 : 1
      const activeColor = channel.colorByPhase.get(phaseKey) ?? channel.color

      tubeMaterial.opacity = channelVisible
        ? (isActive ? 0.34 : isComplete ? 0.035 : 0) * mainFlowBoost
        : 0
      tubeMaterial.color.copy(new THREE.Color(activeColor))

      // Orb 位置与缩放
      channel.orb.visible = channelVisible && isActive
      channel.particles.visible = channelVisible
      if (channelVisible && isActive) {
        const direction = channel.directionByPhase.get(phaseKey) ?? 1
        const progress = direction === 1 ? state.phaseProgress : 1 - state.phaseProgress
        const point = channel.curve.getPointAt(Math.max(0.01, Math.min(0.99, progress)))
        channel.orb.position.copy(point)
        channel.orb.scale.setScalar(1 + Math.sin(elapsedSeconds * 6.2) * 0.18)
        const orbMaterial = channel.orb.material as THREE.MeshBasicMaterial
        orbMaterial.color.set(activeColor)
        orbMaterial.opacity = 0.55 + Math.sin(elapsedSeconds * 5.1) * 0.08
      } else {
        channel.orb.scale.setScalar(1)
      }

      // 粒子流
      this.updateFlowParticles(channel, channelVisible && isActive, elapsedSeconds, channel.directionByPhase.get(phaseKey) ?? 1, activeColor)
    })

    // 更新阶段特效
    if (this.currentPhaseEffect) {
      this.currentPhaseEffect.update(elapsedSeconds, state.phaseProgress)
    }

    // 更新主车辆护盾特效
    if (this.vehicleShieldEffect) {
      this.vehicleShieldEffect.update(elapsedSeconds, state.phaseProgress)
    }

    // 更新阶段标签
    this.updateStageLabel(state.message)
  }

  /**
   * 获取指定节点的世界坐标
   * @param nodeId 节点 ID
   * @returns 世界坐标或 null
   */
  public getNodeWorldPosition(nodeId: string): THREE.Vector3 | null {
    const bundle = this.nodeBundles.get(nodeId)
    if (!bundle) {
      // 尝试从位置映射获取
      const pos = this.nodePositions.get(nodeId)
      return pos ? pos.clone() : null
    }
    const pos = new THREE.Vector3()
    bundle.root.getWorldPosition(pos)
    return pos
  }

  private applyModeVisibility(mode: DemoPhaseState['mode']): void {
    this.nodeBundles.forEach((bundle, nodeId) => {
      bundle.root.visible = this.isNodeIdVisibleInMode(nodeId, mode)
    })
    const showV2xFleet = mode === 'v2x_attack_defense'
    this.v2xVehicleRoot.visible = showV2xFleet
    if (!showV2xFleet) {
      this.clearPeerVehicleHostile()
      this.v2xVoteIndicators.forEach((indicator, peerId) => {
        this.setVoteIndicatorStatus(indicator, peerId, 'idle')
      })
    }
  }

  private isNodeVisibleInMode(node: SecurityNodeConfig, mode: DemoPhaseState['mode']): boolean {
    if (!node.demoMode || node.demoMode === 'both') return true
    if (node.demoMode === 'ota') return mode === 'ota'
    if (node.demoMode === 'v2x_ad') return mode === 'v2x_attack_defense'
    if (node.demoMode === 'dk_ad') return mode === 'dk_attack_defense'
    return true
  }

  private isNodeIdVisibleInMode(nodeId: string, mode: DemoPhaseState['mode']): boolean {
    const node = this.nodeConfigs.get(nodeId)
    return node ? this.isNodeVisibleInMode(node, mode) : true
  }

  private isFlowChannelVisibleInMode(channel: FlowChannel, mode: DemoPhaseState['mode']): boolean {
    const isV2x = channel.phases.some((phase) => phase.startsWith('V2X_AD_'))
    const isDk = channel.phases.some((phase) => phase.startsWith('DK_AD_'))
    const endpointsVisible =
      this.isNodeIdVisibleInMode(channel.fromNodeId, mode) &&
      this.isNodeIdVisibleInMode(channel.toNodeId, mode)
    if (!endpointsVisible) return false
    if (mode === 'v2x_attack_defense') return isV2x
    if (mode === 'dk_attack_defense') return isDk
    return !isV2x && !isDk
  }

  /**
   * 释放所有资源
   */
  public dispose(): void {
    this.clearPhaseEffect()
    this.root.traverse((obj) => {
      if (obj instanceof THREE.Mesh) {
        obj.geometry.dispose()
        const materials = Array.isArray(obj.material) ? obj.material : [obj.material]
        materials.forEach((material) => material.dispose())
      } else if (obj instanceof THREE.Sprite) {
        const material = obj.material
        material.map?.dispose()
        material.dispose()
      } else if (obj instanceof THREE.Points) {
        obj.geometry.dispose()
        const pMat = obj.material as THREE.PointsMaterial
        pMat.map?.dispose()
        pMat.dispose()
      } else if (obj instanceof THREE.Line) {
        obj.geometry.dispose()
        ;(obj.material as THREE.Material).dispose()
      }
    })

    // 释放全息网格
    if (this.hologramGrid) {
      this.hologramGrid.mesh.geometry.dispose()
      this.hologramGrid.material.dispose()
      this.hologramGrid = null
    }

    this.root.clear()
    this.nodeBundles.clear()
    this.nodeConfigs.clear()
    this.nodePositions.clear()
    this.v2xVehiclePositions.clear()
    this.v2xVoteIndicators.clear()
    this.v2xVoteIndicatorStatuses.clear()
    this.peerVehicleMaterials.clear()
    this.flowChannels = []
    this.currentVisualPhase = null
  }

  // ============ 私有方法 ============

  /**
   * 创建全息地面网格
   */
  private createHologramGrid(): void {
    if (this.hologramGrid) {
      this.root.remove(this.hologramGrid.mesh)
      this.hologramGrid.mesh.geometry.dispose()
      this.hologramGrid.material.dispose()
    }
    this.hologramGrid = DemoNodeFactory.createHologramGrid(80, 40, DEMO_SCENE_CONFIG.nodeColor)
    this.hologramGrid.mesh.position.y = -0.05
    this.root.add(this.hologramGrid.mesh)
  }

  /**
   * 创建域分区地面标记与域标签
   * 4 个半透明域区域平面 + 4 个大字域标签精灵
   * 坐标系：车辆在原点(0,0,0)，targetLength=10
   *   VEHICLE 区：车辆周围 (-6~6, 0, -6~6)
   *   CLOUD 区：左后方 (-15~-5, 0, -14~2)
   *   BLOCKCHAIN 区：右后方 (5~18, 0, -16~2)
   *   V2X 区：正前方 (-13~13, 0, 4~16) — RSU + 对等车辆区域
   */
  private createDomainZoneMarkers(): void {
    // 域区域平面配置
    const zoneConfigs: { center: THREE.Vector3; size: { x: number; z: number }; color: number; label: string; labelPos: THREE.Vector3 }[] = [
      {
        center: new THREE.Vector3(-12, 0, -8),
        size: { x: 14, z: 16 },
        color: 0x1a4a6a,
        label: 'CLOUD',
        labelPos: new THREE.Vector3(-12, 0.1, -15)
      },
      {
        center: new THREE.Vector3(0, 0, 0),
        size: { x: 14, z: 14 },
        color: 0x1a4a3a,
        label: 'VEHICLE',
        labelPos: new THREE.Vector3(0, 0.1, 8)
      },
      {
        center: new THREE.Vector3(0, 0, 10),
        size: { x: 26, z: 14 },
        color: 0x1a4a5a,
        label: 'V2X',
        labelPos: new THREE.Vector3(0, 0.1, 17)
      },
      {
        center: new THREE.Vector3(13, 0, -7),
        size: { x: 14, z: 18 },
        color: 0x2a1a4a,
        label: 'BLOCKCHAIN',
        labelPos: new THREE.Vector3(13, 0.1, -15)
      }
    ]

    zoneConfigs.forEach((cfg) => {
      // 域区域平面
      const planeGeo = new THREE.PlaneGeometry(cfg.size.x, cfg.size.z)
      const planeMat = new THREE.MeshBasicMaterial({
        color: cfg.color,
        transparent: true,
        opacity: 0.06,
        side: THREE.DoubleSide,
        depthWrite: false
      })
      const plane = new THREE.Mesh(planeGeo, planeMat)
      plane.rotation.x = -Math.PI / 2
      plane.position.copy(cfg.center)
      plane.name = `zonePlane_${cfg.label}`
      this.domainZoneRoot.add(plane)

      // 域标签精灵（大字）
      const zoneLabel = DemoNodeFactory.createZoneLabel(cfg.label, 3.0, 0.4)
      zoneLabel.position.copy(cfg.labelPos)
      zoneLabel.name = `zoneLabel_${cfg.label}`
      this.domainZoneRoot.add(zoneLabel)
    })
  }

  /**
   * 根据节点类型创建对应的全息节点包
   * 每种节点类型使用独特的工厂方法，确保视觉区分度
   */
  private createNodeBundle(node: SecurityNodeConfig): DemoNodeBundle {
    const color = DEMO_SCENE_CONFIG.nodeColor
    switch (node.kind) {
      case 'frontend':
        return DemoNodeFactory.createFrontendNode(node.label, color)
      case 'cloud':
        return DemoNodeFactory.createCloudNode(node.label, color)
      case 'signal':
        return DemoNodeFactory.createSignalNode(node.label, color)
      case 'gateway':
        return DemoNodeFactory.createGatewayNode(node.label, color)
      case 'tbox':
        // TBOX 车载通信终端 — 暖绿色
        return DemoNodeFactory.createTboxNode(node.label, 0x44ffaa)
      case 'fabric':
        // Signal Fabric 逻辑神经网 — 薄紫色
        return DemoNodeFactory.createFabricNode(node.label, 0xcc88ff)
      case 'trust_pool':
        // V2X Trust Pool — 复用 Signal 风格，但使用绿色强调其投票聚合语义
        return DemoNodeFactory.createSignalNode(node.label, 0x23f7a2)
      case 'slot':
        return DemoNodeFactory.createSlotNode(node.label, color)
      case 'evidence':
        return DemoNodeFactory.createEvidenceNode(node.label, color)
      case 'merkle':
        return DemoNodeFactory.createMerkleNode(node.label, color)
      case 'validator':
        return DemoNodeFactory.createBlockchainNode(node.label, color)
      case 'rsu':
        return DemoNodeFactory.createRsuBaseNode(node.label, 0x44e4ff)
      case 'digital_key':
        // 数字钥匙申请方 — 人物模型，金色系
        return DemoNodeFactory.createDigitalKeyApplicantNode(node.label, 0xffcc44)
      default:
        return DemoNodeFactory.createCloudNode(node.label, color)
    }
  }

  /**
   * 获取节点缩放比例
   */
  private getNodeScale(node: SecurityNodeConfig): number {
    // 车内节点稍小（避免遮挡车体），外部节点大（远距离可见）
    if (node.kind === 'slot') return 0.45
    if (node.kind === 'tbox') return 0.48
    if (node.kind === 'gateway') return 0.95
    if (node.kind === 'signal') return 0.50
    if (node.kind === 'fabric') return 0.48
    if (node.kind === 'rsu') return 0.70           // RSU 路侧设施，中等大小
    if (node.kind === 'peer_vehicle') return 0.75  // 对等车辆，稍大便于识别
    if (node.kind === 'trust_pool') return 0.62     // V2X 投票聚合节点
    if (node.kind === 'digital_key') return 0.68   // 数字钥匙服务
    if (node.kind === 'validator') return 0.65
    if (node.kind === 'evidence' || node.kind === 'merkle') return 0.68
    if (node.kind === 'frontend') return 0.65
    if (node.kind === 'cloud') return 0.68
    return 0.72
  }

  /**
   * 获取节点所属的根 Group
   */
  private getNodeRoot(node: SecurityNodeConfig): THREE.Group {
    if (node.kind === 'slot' || node.kind === 'signal' || node.kind === 'tbox' || node.kind === 'fabric') {
      return this.gatewayNodeRoot
    }
    if (node.kind === 'rsu' || node.kind === 'trust_pool') {
      return this.roadsideUnitRoot
    }
    if (node.kind === 'evidence' || node.kind === 'merkle') {
      return this.evidenceAnchorRoot
    }
    if (node.kind === 'validator') {
      return this.blockchainNodeRoot
    }
    return this.cloudServiceNodeRoot
  }

  /**
   * 挂载内部模块标签
   */
  private attachInternalModules(root: THREE.Group, node: SecurityNodeConfig): void {
    if (!node.internalModules?.length) return
    node.internalModules.forEach((moduleName, index) => {
      const label = DemoNodeFactory.createModuleLabel(moduleName)
      const row = Math.floor(index / 2)
      const col = index % 2 === 0 ? -1 : 1
      label.position.set(col * 1.45, 2.25 + row * 0.34, 0)
      root.add(label)
    })
  }

  /**
   * 创建流光通道
   */
  private createFlowChannels(): void {
    const allRoutes = [
      ...FLOW_ROUTES,
      ...BESU_VALIDATOR_LINKS,
      ...V2X_AD_FLOW_ROUTES,
      ...DK_AD_FLOW_ROUTES
    ] as readonly FlowRouteLike[]

    allRoutes.forEach((route) => {
      this.addFlowChannel(route)
    })
  }

  /**
   * 添加单条流光通道
   */
  private addFlowChannel(route: FlowRouteLike): void {
    const from = this.nodePositions.get(route.fromNodeId) ?? this.v2xVehiclePositions.get(route.fromNodeId)
    const to = this.nodePositions.get(route.toNodeId) ?? this.v2xVehiclePositions.get(route.toNodeId)
    if (!from || !to) return

    const corridorKey = this.getFlowCorridorKey(route)
    const existing = this.flowChannels.find((channel) => channel.id === corridorKey)
    if (existing) {
      const routeColor = route.color ?? DEMO_SCENE_CONFIG.flowColor
      if (!existing.phases.includes(route.phase)) {
        existing.phases.push(route.phase)
      }
      existing.colorByPhase.set(route.phase, routeColor)
      existing.directionByPhase.set(
        route.phase,
        route.fromNodeId === existing.fromNodeId && route.toNodeId === existing.toNodeId ? 1 : -1
      )
      return
    }

    const sameNode = route.fromNodeId === route.toNodeId
    const points = sameNode
      ? [
          from.clone().add(new THREE.Vector3(-0.9, 0, 0)),
          from.clone().add(route.midOffset),
          from.clone().add(new THREE.Vector3(0.9, 0, 0))
        ]
      : [from.clone(), from.clone().lerp(to, 0.5).add(route.midOffset), to.clone()]

    const color = route.color ?? DEMO_SCENE_CONFIG.flowColor
    const tube = DemoNodeFactory.createFlowTube(points, color, route.radius ?? 0.06)
    const orb = DemoNodeFactory.createFlowOrb(color)
    orb.visible = false
    const curve = new THREE.CatmullRomCurve3(points)

    // 创建粒子流
    const particleCount = 8
    const particles = this.createFlowParticles(curve, color, particleCount)

    this.flowChannels.push({
      id: corridorKey,
      phases: [route.phase],
      fromNodeId: route.fromNodeId,
      toNodeId: route.toNodeId,
      tube,
      orb,
      curve,
      particles,
      particleCount,
      particleSpeeds: new Float32Array(particleCount).map(() => 0.1 + Math.random() * 0.15),
      color,
      colorByPhase: new Map([[route.phase, color]]),
      directionByPhase: new Map([[route.phase, 1]])
    })
    this.dataFlowRoot.add(tube, orb, particles)
  }

  private getFlowCorridorKey(route: FlowRouteLike): string {
    const [a, b] = [route.fromNodeId, route.toNodeId].sort()
    return `corridor:${a}<->${b}`
  }

  /**
   * 创建流光粒子
   */
  private createFlowParticles(
    curve: THREE.CatmullRomCurve3,
    color: number,
    count: number
  ): THREE.Points {
    const geometry = new THREE.BufferGeometry()
    const positions = new Float32Array(count * 3)
    for (let i = 0; i < count; i++) {
      const t = i / count
      const point = curve.getPointAt(t)
      positions[i * 3] = point.x
      positions[i * 3 + 1] = point.y
      positions[i * 3 + 2] = point.z
    }
    geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))
    const material = new THREE.PointsMaterial({
      color,
      size: 0.08,
      transparent: true,
      opacity: 0,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      sizeAttenuation: true
    })
    const points = new THREE.Points(geometry, material)
    points.frustumCulled = false
    points.visible = false
    points.name = 'flowParticles'
    return points
  }

  /**
   * 更新流光粒子位置
   */
  private updateFlowParticles(
    channel: FlowChannel,
    isActive: boolean,
    elapsed: number,
    direction: 1 | -1,
    color: number
  ): void {
    channel.particles.visible = isActive
    const material = channel.particles.material as THREE.PointsMaterial
    material.color.set(color)
    material.opacity = isActive ? 0.7 : 0

    if (!isActive) return

    const positions = channel.particles.geometry.attributes.position.array as Float32Array
    for (let i = 0; i < channel.particleCount; i++) {
      let t = (i / channel.particleCount + elapsed * channel.particleSpeeds[i]) % 1
      if (direction === -1) t = 1 - t
      if (t < 0) t += 1
      t = Math.max(0.01, Math.min(0.99, t))
      const point = channel.curve.getPointAt(t)
      positions[i * 3] = point.x
      positions[i * 3 + 1] = point.y
      positions[i * 3 + 2] = point.z
    }
    channel.particles.geometry.attributes.position.needsUpdate = true
  }

  /**
   * 更新云节点上升粒子
   */
  private updateCloudParticles(bundle: DemoNodeBundle, timeSeconds: number): void {
    const particles = bundle.root.getObjectByName('cloud_particles') as THREE.Points | null
    if (!particles) return

    const offsets = particles.userData.particleOffsets as Float32Array | undefined
    const count = particles.userData.particleCount as number | undefined
    if (!offsets || !count) return

    const positions = particles.geometry.attributes.position.array as Float32Array
    const cloudPos = bundle.root.position
    for (let i = 0; i < count; i++) {
      const offset = offsets[i]
      const yOffset = ((timeSeconds * 0.3 + offset) % 1) * 1.8
      const angle = offset * Math.PI * 2 + timeSeconds * 0.2
      const radius = 0.6 + offset * 0.4
      positions[i * 3] = cloudPos.x + Math.cos(angle) * radius
      positions[i * 3 + 1] = cloudPos.y + yOffset
      positions[i * 3 + 2] = cloudPos.z + Math.sin(angle) * radius
    }
    particles.geometry.attributes.position.needsUpdate = true
  }

  /**
   * 设置节点包状态（active/dim）
   */
  private setBundleState(bundle: DemoNodeBundle, active: boolean, phaseColor: THREE.Color): void {
    const targetColor = active ? phaseColor : this.dimColor
    const targetEmissive = active ? 0.22 : 0.04
    const targetOpacity = active ? 0.55 : 0.2

    ;[bundle.pulse, ...bundle.accentMeshes].forEach((mesh) => {
      const material = mesh.material as
        | THREE.MeshBasicMaterial
        | THREE.MeshStandardMaterial
        | THREE.MeshPhysicalMaterial
      if ('emissiveIntensity' in material) {
        material.emissiveIntensity = targetEmissive
      }
      if ('opacity' in material && material.transparent) {
        material.opacity = targetOpacity
      }
      if ('color' in material) {
        material.color.copy(targetColor)
      }
      if ('emissive' in material) {
        material.emissive.copy(targetColor)
      }
    })
  }

  /**
   * 判断指定阶段是否已完成（在当前阶段之前）
   * 仅在同一模式内判断，跨模式不互相影响
   */
  private isPhaseComplete(testPhase: string, currentPhase: string): boolean {
    // OTA 阶段
    const otaPhases = TRUST_FLOW_PHASES.map(item => item.phase) as readonly string[]
    if (otaPhases.includes(testPhase) && otaPhases.includes(currentPhase)) {
      return otaPhases.indexOf(testPhase) < otaPhases.indexOf(currentPhase)
    }
    // V2X 攻防阶段
    const v2xPhases = V2X_ATTACK_DEFENSE_PHASES.map(item => item.phase) as readonly string[]
    if (v2xPhases.includes(testPhase) && v2xPhases.includes(currentPhase)) {
      return v2xPhases.indexOf(testPhase) < v2xPhases.indexOf(currentPhase)
    }
    // DK 攻防阶段
    const dkPhases = DK_ATTACK_DEFENSE_PHASES.map(item => item.phase) as readonly string[]
    if (dkPhases.includes(testPhase) && dkPhases.includes(currentPhase)) {
      return dkPhases.indexOf(testPhase) < dkPhases.indexOf(currentPhase)
    }
    // 跨模式不激活——防止 OTA 阶段在 V2X 模式中被误判为已完成
    return false
  }

  /**
   * 更新阶段标签
   * 带淡入效果：新标签创建时 opacity 设为 0，逐帧 lerp 到 0.9
   */
  private updateStageLabel(message: string): void {
    if (!this.stageLabel) return
    const material = this.stageLabel.material as THREE.SpriteMaterial
    const texture = material.map
    if (texture && this.stageLabel.userData.message !== message) {
      this.helperLabelRoot.remove(this.stageLabel)
      material.dispose()
      texture.dispose()
      this.stageLabel = DemoNodeFactory.createStageLabel(message)
      this.stageLabel.position.copy(this.vehicleAnchorPosition).add(TRUST_STAGE_LABEL_OFFSET)
      this.stageLabel.userData.message = message
      // 淡入起始：opacity 设为 0
      ;(this.stageLabel.material as THREE.SpriteMaterial).opacity = 0
      this.helperLabelRoot.add(this.stageLabel)
    }
    // 逐帧 lerp 到 0.9（淡入效果）
    const mat = this.stageLabel.material as THREE.SpriteMaterial
    mat.opacity = THREE.MathUtils.lerp(mat.opacity, 0.9, 0.08)
  }

  /**
   * 生成阶段特效
   */
  private spawnPhaseEffect(phase: string, isAttackPhase: boolean): void {
    const phaseColor = PHASE_COLORS[phase as TrustFlowPhase] ?? (isAttackPhase ? 0xff2222 : DEMO_SCENE_CONFIG.nodeColor)
    const context: PhaseEffectContext = {
      nodePositions: this.nodePositions,
      vehiclePosition: this.vehicleAnchorPosition,
      phaseColor
    }

    let effect: PhaseEffect | null = null
    if (phase === 'COMPLETE' || phase === 'DK_AD_COMPLETE' || phase === 'V2X_AD_COMPLETE') {
      effect = DemoNodeFactory.createSuccessRing(0x00ff88, 10)
      effect.root.position.copy(this.vehicleAnchorPosition)
    } else if (isAttackPhase) {
      // 攻击阶段：红色警告特效 + 主车辆护盾
      effect = DemoNodeFactory.createAttackWarningEffect(context)
      effect.root.position.copy(this.vehicleAnchorPosition)

      // 护盾效果（主车辆防御可视化）
      this.clearVehicleShieldEffect()
      const shieldEffect = DemoNodeFactory.createVehicleShieldEffect(context)
      shieldEffect.root.position.copy(this.vehicleAnchorPosition)
      this.phaseEffectRoot.add(shieldEffect.root)
      this.vehicleShieldEffect = shieldEffect
    } else {
      effect = DemoNodeFactory.createPhaseEffect(phase as TrustFlowPhase, context)
      // 非攻击阶段清除护盾
      this.clearVehicleShieldEffect()
    }

    if (effect) {
      this.phaseEffectRoot.add(effect.root)
      this.currentPhaseEffect = effect
      logger.debug('DemoScene', `Phase effect spawned: ${phase}`)
    }
  }

  /**
   * 清除当前阶段特效
   */
  private clearPhaseEffect(): void {
    if (this.currentPhaseEffect) {
      this.currentPhaseEffect.dispose()
      this.phaseEffectRoot.remove(this.currentPhaseEffect.root)
      this.currentPhaseEffect = null
    }
    this.clearVehicleShieldEffect()
  }

  /**
   * 清除主车辆护盾特效
   */
  private clearVehicleShieldEffect(): void {
    if (this.vehicleShieldEffect) {
      this.vehicleShieldEffect.dispose()
      this.phaseEffectRoot.remove(this.vehicleShieldEffect.root)
      this.vehicleShieldEffect = null
    }
  }

  /**
   * 定位车辆
   */
  private positionVehicle(): void {
    if (!this.vehicleGroup) return
    this.vehicleGroup.position
      .copy(this.vehicleAnchorPosition)
      .add(VEHICLE_FLEET_CONFIG.primary.displayOffset)
    this.vehicleGroup.rotation.y = VEHICLE_FLEET_CONFIG.primary.rotationY
  }

  /**
   * 创建 V2X 车辆模型
   */
  private createV2XVehicleModels(): void {
    if (!this.vehicleGroup || this.v2xVehiclePositions.size === 0) return

    this.v2xVehicleRoot.clear()
    this.v2xVehicleGroups = []
    this.v2xVoteIndicators.clear()
    this.v2xVoteIndicatorStatuses.clear()
    this.peerVehicleMaterials.clear()
    const sourceVehicle =
      this.vehicleGroup.getObjectByName('vehicle_model_glb') ??
      this.vehicleGroup.getObjectByName('vehicle_model_fallback')
    if (!sourceVehicle) return

    VEHICLE_FLEET_CONFIG.peers.forEach((peer) => {
      const position = this.v2xVehiclePositions.get(peer.id)
      if (!position) return
      const peerGroup = new THREE.Group()
      peerGroup.name = peer.id
      peerGroup.position.copy(position).add(peer.displayOffset)
      peerGroup.scale.copy(this.vehicleGroup!.scale).multiplyScalar(peer.scaleMultiplier)
      peerGroup.rotation.y = peer.rotationY

      const peerVehicle = sourceVehicle.clone(true)
      peerVehicle.name = `model_${peer.id}`
      peerVehicle.traverse((child) => {
        child.frustumCulled = false
        if (child instanceof THREE.Mesh && child.material) {
          child.material = Array.isArray(child.material)
            ? child.material.map((material) => material.clone())
            : child.material.clone()
        }
      })
      peerGroup.add(peerVehicle)
      this.v2xVehicleRoot.add(peerGroup)
      this.v2xVehicleGroups.push(peerGroup)

      // 创建投票状态指示器
      const indicator = DemoNodeFactory.createV2xVoteIndicator(peer.id, 'idle')
      indicator.position.copy(position).add(peer.displayOffset).add(new THREE.Vector3(0, 0, 0))
      this.v2xVehicleRoot.add(indicator)
      this.v2xVoteIndicators.set(peer.id, indicator)
    })
  }

  /** 存储的对等车辆原始材质（用于恢复） */
  private peerVehicleMaterials = new Map<string, {
    mat: THREE.Material
    origColor: THREE.Color
    origOpacity: number
    origTransparent: boolean
    origEmissive: THREE.Color
  }>()

  /**
   * 将对等车辆切换为恶意攻击模式（红色半透明）
   * @param peerId 对等车辆 id，不传则对所有对等车辆生效
   * @param hostile 是否进入恶意模式
   */
  public setPeerVehicleHostile(peerId?: string, hostile = true): void {
    const groups = peerId
      ? this.v2xVehicleGroups.filter(g => g.name === peerId)
      : this.v2xVehicleGroups
    groups.forEach((group) => {
      group.traverse((child) => {
        if (child instanceof THREE.Mesh && child.material) {
          const materials = Array.isArray(child.material) ? child.material : [child.material]
          materials.forEach((mat) => {
            const materialKey = mat.uuid
            if (hostile) {
              // 保存原始颜色
              if (!this.peerVehicleMaterials.has(materialKey)) {
                this.peerVehicleMaterials.set(materialKey, {
                  mat,
                  origColor: (mat as THREE.MeshStandardMaterial).color?.clone() ?? new THREE.Color(0xffffff),
                  origOpacity: mat.opacity,
                  origTransparent: mat.transparent,
                  origEmissive: (mat as THREE.MeshStandardMaterial).emissive?.clone() ?? new THREE.Color(0)
                })
              }
              if ('color' in mat) (mat as THREE.MeshStandardMaterial).color.set(0xff1a1a)
              if ('emissive' in mat) (mat as THREE.MeshStandardMaterial).emissive?.set(0x660000)
              mat.transparent = true
              mat.opacity = 0.45
              mat.needsUpdate = true
            } else {
              // 恢复原始材质
              const saved = this.peerVehicleMaterials.get(materialKey)
              if (saved) {
                if ('color' in mat) (mat as THREE.MeshStandardMaterial).color.copy(saved.origColor)
                if ('emissive' in mat) (mat as THREE.MeshStandardMaterial).emissive?.copy(saved.origEmissive)
                mat.opacity = saved.origOpacity
                mat.transparent = saved.origTransparent
                mat.needsUpdate = true
                this.peerVehicleMaterials.delete(materialKey)
              }
            }
          })
        }
      })
    })
  }

  /** 清除所有恶意车辆状态 */
  public clearPeerVehicleHostile(): void {
    this.setPeerVehicleHostile(undefined, false)
  }

  /**
   * 更新 V2X 投票状态指示器
   * 根据 V2X 攻防阶段切换每辆对等车辆的投票/合法性状态标记
   */
  private updateV2xVoteIndicators(phaseKey: string): void {
    // 非 V2X 模式时，所有指示器设为 idle
    if (!phaseKey.startsWith('V2X_AD_')) {
      this.v2xVoteIndicators.forEach((indicator, peerId) => {
        this.setVoteIndicatorStatus(indicator, peerId, 'idle')
      })
      return
    }

    // V2X 攻防阶段的状态映射
    // peer_vehicle_1: 左侧车辆（在某些攻击中扮演攻击者）
    // peer_vehicle_2: 右侧车辆
    const stateMap: Record<string, Record<string, V2xVoteIndicatorStatus>> = {
      V2X_AD_IDLE: {
        peer_vehicle_1: 'idle',
        peer_vehicle_2: 'idle'
      },
      V2X_AD_NORMAL_BROADCAST: {
        peer_vehicle_1: 'idle',
        peer_vehicle_2: 'idle'
      },
      V2X_AD_BFT_VOTE: {
        peer_vehicle_1: 'voting_green',
        peer_vehicle_2: 'voting_green'
      },
      V2X_AD_QUORUM_REACHED: {
        peer_vehicle_1: 'legitimate',
        peer_vehicle_2: 'legitimate'
      },
      V2X_AD_ATTACK_FORGE: {
        peer_vehicle_1: 'voting_red',
        peer_vehicle_2: 'idle'
      },
      V2X_AD_DEFENSE_UNTRUSTED: {
        peer_vehicle_1: 'voting_red',
        peer_vehicle_2: 'legitimate'
      },
      V2X_AD_ATTACK_VALID_MALICIOUS: {
        peer_vehicle_1: 'legitimate',
        peer_vehicle_2: 'voting_red'
      },
      V2X_AD_DEFENSE_CONFLICT_DENY: {
        peer_vehicle_1: 'voting_green',
        peer_vehicle_2: 'voting_red'
      },
      V2X_AD_ATTACK_SYBIL: {
        peer_vehicle_1: 'hostile_red',
        peer_vehicle_2: 'hostile_red'
      },
      V2X_AD_DEFENSE_CANDIDATE: {
        peer_vehicle_1: 'voting_red',
        peer_vehicle_2: 'voting_red'
      },
      V2X_AD_COMPLETE: {
        peer_vehicle_1: 'legitimate',
        peer_vehicle_2: 'legitimate'
      },
    }

    const phaseState = stateMap[phaseKey]
    if (!phaseState) return

    // 更新每辆车的指示器
    this.v2xVoteIndicators.forEach((indicator, peerId) => {
      const status = phaseState[peerId] ?? 'idle'
      this.setVoteIndicatorStatus(indicator, peerId, status)
    })

    // 只有 Sybil 攻击车辆变红；伪造注入只显示红色投票/告警标记，不污染车身材质。
    if (phaseKey === 'V2X_AD_ATTACK_SYBIL') {
      this.setPeerVehicleHostile(undefined, true)
    }
  }

  /**
   * 设置投票指示器状态（更新颜色和标签）
   */
  private setVoteIndicatorStatus(indicator: THREE.Group, peerId: string, status: V2xVoteIndicatorStatus): void {
    if (this.v2xVoteIndicatorStatuses.get(peerId) === status) return
    this.v2xVoteIndicatorStatuses.set(peerId, status)

    const colorMap: Record<string, number> = {
      voting_green: 0x00ff88,
      voting_red: 0xff3333,
      hostile_red: 0xff1a1a,
      legitimate: 0x44e4ff,
      idle: 0x88ccdd
    }
    const newColor = colorMap[status]

    // 更新 beacon 球颜色和可见性
    const beacon = indicator.getObjectByName('voteBeacon') as THREE.Mesh | null
    if (beacon) {
      const mat = beacon.material as THREE.MeshBasicMaterial
      mat.color.set(newColor)
      beacon.visible = status !== 'idle'
    }

    // 更新投票环颜色和透明度
    const ring = indicator.getObjectByName('voteRing') as THREE.Mesh | null
    if (ring) {
      const mat = ring.material as THREE.MeshBasicMaterial
      mat.color.set(newColor)
      mat.opacity = status === 'idle' ? 0.15 : 0.45
    }

    // 更新/重建标签精灵
    const labelMap: Record<string, string> = {
      voting_green: '✓ VOTE',
      voting_red: '✗ VOTE',
      hostile_red: '⚠ MALICIOUS',
      legitimate: '✓ LEGITIMATE',
      idle: ''
    }
    const labelText = labelMap[status]
    // 移除旧标签
    indicator.children.forEach((child) => {
      if (child instanceof THREE.Sprite && child.name?.startsWith('voteLabel')) {
        indicator.remove(child)
        child.material.map?.dispose()
        child.material.dispose()
      }
    })
    // 创建新标签（仅在有文字时）
    if (labelText) {
      const labelSprite = DemoNodeFactory.createLabelSprite(labelText, 0.8)
      labelSprite.position.set(0, 3.6, 0)
      labelSprite.name = 'voteLabel'
      indicator.add(labelSprite)
    }
  }

  /**
   * 适配车辆到车道宽度
   * 注：车辆已在 ModelManager.normalizeVehicleModel() 中被缩放到 targetLength=10.0。
   * fitVehicleToLaneWidth 原本用于城市道路场景的自适应缩放，但现在节点坐标系已按
   * targetLength=10 的车辆设计，因此这里跳过 fit，保持归一化后的尺寸不变。
   */
  private fitVehicleToLaneWidth(vehicleGroup: THREE.Object3D): void {
    // 车辆已被 normalizeVehicleModel 缩放到 10 个单位，此处不做任何改动
    vehicleGroup.userData.aegisDriveLaneFitApplied = true
    logger.debug('DemoScene', 'fitVehicleToLaneWidth: skipped (vehicle already normalized to targetLength=10)')
  }

  /**
   * 同步布局到环境模型
   */
  private syncLayoutToEnvironment(): void {
    const primaryVehicle = VEHICLE_FLEET_CONFIG.primary
    const vehicleAnchor = this.findPlacementPosition(primaryVehicle)
    this.vehicleAnchorPosition.copy(vehicleAnchor)
    this.nodePositions.clear()
    this.v2xVehiclePositions.clear()

    SECURITY_NODES.forEach((node) => {
      const anchoredPosition = node.anchorName
        ? this.findAnchorPosition(node.anchorName, node.fallbackPosition)
        : node.vehicleRelativeOffset
          ? vehicleAnchor.clone().add(node.vehicleRelativeOffset)
          : node.fallbackPosition.clone()
      this.nodePositions.set(node.id, anchoredPosition)
    })

    VEHICLE_FLEET_CONFIG.peers.forEach((peer) => {
      this.v2xVehiclePositions.set(peer.id, this.findPlacementPosition(peer))
    })
  }

  /**
   * 查找放置位置
   */
  private findPlacementPosition(config: VehiclePlacementConfig): THREE.Vector3 {
    return this.findAnchorPosition(config.anchorName, config.fallbackPosition)
  }

  /**
   * 查找锚点位置
   */
  private findAnchorPosition(name: string, fallback: THREE.Vector3): THREE.Vector3 {
    const anchor = this.environmentModel?.getObjectByName(name)
    if (!anchor) return fallback.clone()
    anchor.getWorldPosition(this.temp)
    this.root.worldToLocal(this.temp)
    return this.temp.clone()
  }
}
