import * as THREE from 'three'
import { COMPONENT_CONFIGS } from '@/three/config/components.config'
import type { HotspotManager } from './HotspotManager'
import type { ParticleManager } from './ParticleManager'
import type { SceneManager } from './SceneManager'
import type { ComponentType, ComponentStatus, UpgradeFlowState } from '@/types/three'
import { logger } from '@/utils/logger'

/**
 * 云端节点位置（流光粒子起点，位于车辆上方）
 * 模拟 OTA 升级数据从云端流向车辆部件
 */
const CLOUD_NODE_POSITION = new THREE.Vector3(0, 6, 0)

/**
 * 流光粒子默认数量
 */
const FLOW_PARTICLE_COUNT = 100

/**
 * 数据映射器
 * 负责：接口数据 → 3D 节点映射、状态变化 → Hotspot 颜色更新、升级状态 → 流光粒子触发
 *
 * 实现说明：
 * - 从 COMPONENT_CONFIGS 读取 9 大部件的 3D 位置，构建部件类型 → 世界坐标映射
 * - mapComponentStates() 将 API 返回的部件状态批量映射到 3D 场景：
 *   调用 HotspotManager.updateStatus() 更新热点颜色与呼吸频率
 * - 当部件状态进入 upgrading 时，调用 ParticleManager.createFlowParticles()
 *   创建从云端节点流向部件位置的 OTA 升级流光粒子
 * - 当部件状态离开 upgrading 时，调用 ParticleManager.removeSystem() 停止流光
 * - mapUpgradeFlows() 处理详细升级流数据，确保活动升级流的粒子运行并记录进度
 * - 严格遵循 Three.js 官方 LLM 规范：使用 ES Modules，禁止 window.THREE
 */
export class DataMapper {
  private hotspotManager: HotspotManager
  private particleManager: ParticleManager
  private sceneManager: SceneManager | null

  /** 当前所有部件状态（部件类型 → 状态） */
  private componentStates: Map<ComponentType, ComponentStatus> = new Map()
  /** 部件类型 → 3D 世界坐标（来自 COMPONENT_CONFIGS） */
  private componentPositions: Map<ComponentType, THREE.Vector3> = new Map()
  /** 当前正在运行流光粒子的部件类型集合 */
  private activeFlowComponents: Set<ComponentType> = new Set()
  /** 是否已释放 */
  private disposed = false

  /**
   * @param hotspotManager 热点管理器（提供状态更新能力）
   * @param particleManager 粒子管理器（提供流光粒子能力）
   */
  constructor(hotspotManager: HotspotManager, particleManager: ParticleManager, sceneManager?: SceneManager) {
    this.hotspotManager = hotspotManager
    this.particleManager = particleManager
    this.sceneManager = sceneManager ?? null
    this.initComponentPositions()
    logger.info('DataMapper', `Initialized with ${COMPONENT_CONFIGS.length} components`)
  }

  /**
   * 初始化部件位置映射与默认状态
   * 从 COMPONENT_CONFIGS 读取 9 大部件的 3D 坐标
   */
  private initComponentPositions(): void {
    COMPONENT_CONFIGS.forEach((config) => {
      this.componentPositions.set(config.type, new THREE.Vector3(...config.position))
      this.componentStates.set(config.type, 'normal')
    })
  }

  /**
   * 将 API 返回的部件状态数据批量映射到 3D 场景
   * @param states 部件状态字典，键为部件类型字符串，值为部件状态
   */
  public mapComponentStates(states: Record<string, ComponentStatus>): void {
    if (this.disposed) return
    if (!states || typeof states !== 'object') {
      logger.warn('DataMapper', 'Invalid states payload')
      return
    }

    let mapped = 0
    Object.entries(states).forEach(([key, status]) => {
      const type = key as ComponentType
      if (!this.componentPositions.has(type)) {
        logger.warn('DataMapper', `Unknown component type: ${key}`)
        return
      }
      this.mapComponentState(type, status)
      mapped++
    })

    logger.info('DataMapper', `Mapped ${mapped}/${Object.keys(states).length} component states`)
  }

  /**
   * 映射单个部件状态
   * 状态变化时更新热点颜色，并在 upgrading 状态下启停流光粒子
   * @param type 部件类型
   * @param status 部件状态
   */
  public mapComponentState(type: ComponentType, status: ComponentStatus): void {
    if (this.disposed) return

    const position = this.componentPositions.get(type)
    if (!position) {
      logger.warn('DataMapper', `Unknown component type: ${type}`)
      return
    }

    const prevStatus = this.componentStates.get(type) ?? 'normal'

    // 状态未变化则跳过
    if (prevStatus === status) return

    // 更新热点颜色与呼吸频率
    this.hotspotManager.updateStatus(type, status)
    this.componentStates.set(type, status)

    // 处理流光粒子：进入 upgrading 启动，离开 upgrading 停止
    // FLOW_ANIMATION_DISABLED: 以下为原状态驱动流光粒子启停逻辑，已按需求注释，后续可恢复。
    /*
    if (status === 'upgrading') {
      this.startFlowParticles(type, position)
    } else if (prevStatus === 'upgrading') {
      this.stopFlowParticles(type)
    }
    */

    logger.info('DataMapper', `${type}: ${prevStatus} → ${status}`)
  }

  /**
   * 启动部件的 OTA 升级流光粒子
   * 从云端节点流向部件位置
   * @param type 部件类型
   * @param position 部件 3D 世界坐标
   */
  private startFlowParticles(type: ComponentType, position: THREE.Vector3): void {
    void type
    void position
    // FLOW_ANIMATION_DISABLED: 以下为原 OTA 升级流光粒子启动逻辑，已按需求注释，后续可恢复。
    /*
    const id = this.getFlowId(type)
    this.particleManager.createFlowParticles(
      id,
      CLOUD_NODE_POSITION,
      position.clone(),
      FLOW_PARTICLE_COUNT
    )
    this.activeFlowComponents.add(type)
    logger.info('DataMapper', `Started flow particles for ${type}`)
    */
  }

  /**
   * 停止部件的流光粒子
   * @param type 部件类型
   */
  private stopFlowParticles(type: ComponentType): void {
    // FLOW_ANIMATION_DISABLED: 以下为原 OTA 升级流光粒子停止逻辑，已按需求注释，后续可恢复。
    /*
    if (!this.activeFlowComponents.has(type)) return
    const id = this.getFlowId(type)
    this.particleManager.removeSystem(id)
    this.activeFlowComponents.delete(type)
    logger.info('DataMapper', `Stopped flow particles for ${type}`)
    */
  }

  /**
   * 生成流光粒子系统标识
   * @param type 部件类型
   * @returns 粒子系统 id
   */
  private getFlowId(type: ComponentType): string {
    return `flow_${type}`
  }

  /**
   * 映射升级流状态，触发/维护粒子动画
   * 处理详细升级流数据（download/install/verify/reboot 阶段与进度）
   * @param flows 升级流状态数组
   */
  public mapUpgradeFlows(flows: UpgradeFlowState[]): void {
    if (this.disposed) return
    if (!Array.isArray(flows)) {
      logger.warn('DataMapper', 'Invalid upgrade flows payload')
      return
    }

    // 收集本次处于活动状态的部件类型
    const activeTypes = new Set<ComponentType>()

    flows.forEach((flow) => {
      const type = flow.componentId as ComponentType
      const position = this.componentPositions.get(type)

      if (!position) {
        logger.warn('DataMapper', `Unknown component in upgrade flow: ${flow.componentId}`)
        return
      }

      if (flow.active) {
        activeTypes.add(type)
        // 确保部件状态为 upgrading（若未设置则同步更新）
        if (this.componentStates.get(type) !== 'upgrading') {
          this.hotspotManager.updateStatus(type, 'upgrading')
          this.componentStates.set(type, 'upgrading')
        }
        // 确保流光粒子运行
        // FLOW_ANIMATION_DISABLED: 以下为原升级流触发/更新流光粒子逻辑，已按需求注释，后续可恢复。
        /*
        if (!this.activeFlowComponents.has(type)) {
          this.startFlowParticles(type, position)
        }
        this.particleManager.updateFlowProgress(this.getFlowId(type), flow.progress)
        */
        logger.debug(
          'DataMapper',
          `Upgrade flow ${type}: ${flow.phase} ${flow.progress}%${
            flow.speed ? ` @ ${flow.speed}KB/s` : ''
          }`
        )
      }
    })

    if (activeTypes.size > 0) {
      // FLOW_ANIMATION_DISABLED: 以下为原 OTA 总进度环可视化更新逻辑，已按需求注释，后续可恢复。
      /*
      const activeFlows = flows.filter((flow) => flow.active)
      const avgProgress = activeFlows.reduce((sum, flow) => sum + flow.progress, 0) / activeFlows.length
      this.sceneManager?.setOtaProgress(avgProgress)
      */
    } else {
      // FLOW_ANIMATION_DISABLED: 以下为原 OTA 总进度环隐藏逻辑，已按需求注释，后续可恢复。
      /*
      this.sceneManager?.setOtaProgress(null)
      */
    }

    // 停止本次未出现在活动流中、但当前仍在运行的 upgrading 部件流光
    // 仅清理粒子，不改变部件基础状态（由 mapComponentStates 统一管理）
    this.activeFlowComponents.forEach((type) => {
      if (!activeTypes.has(type)) {
        // 部件状态已非 upgrading 时才停止粒子，避免与状态映射竞争
        // FLOW_ANIMATION_DISABLED: 以下为原升级流清理流光粒子逻辑，已按需求注释，后续可恢复。
        /*
        if (this.componentStates.get(type) !== 'upgrading') {
          this.stopFlowParticles(type)
        }
        */
      }
    })

    logger.debug('DataMapper', `Processed ${flows.length} upgrade flows (${activeTypes.size} active)`)
  }

  /**
   * 获取当前所有部件状态
   * @returns 部件类型 → 状态的 Map 副本
   */
  public getComponentStates(): Map<ComponentType, ComponentStatus> {
    return new Map(this.componentStates)
  }

  /**
   * 释放资源：停止所有流光粒子并清空状态
   */
  public dispose(): void {
    if (this.disposed) return
    this.disposed = true

    // 停止所有运行中的流光粒子
    // FLOW_ANIMATION_DISABLED: 以下为原 dispose 阶段停止所有流光粒子逻辑，已按需求注释，后续可恢复。
    /*
    this.activeFlowComponents.forEach((type) => {
      this.particleManager.removeSystem(this.getFlowId(type))
    })
    */
    this.activeFlowComponents.clear()
    this.componentStates.clear()
    this.componentPositions.clear()
    this.sceneManager?.setOtaProgress(null)
    this.sceneManager = null

    logger.debug('DataMapper', 'Disposed')
  }
}
