/**
 * AegisDrive 3D 数字孪生前端 - 3D 场景 Store
 *
 * 管理 3D 场景初始化状态、开机加载进度、部件选中/悬浮、预设视角、
 * 自动旋转、部件运行状态、升级流与画质等级等纯前端 UI 状态。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { ComponentType, ComponentStatus, UpgradeFlowState } from '@/types/three'
import type { TrustFlowPhase } from '@/three/config/demoScene.config'
import type { DemoMode, DemoPhaseState } from '@/three/modules/DemoModeManager'

export const useSceneStore = defineStore('scene', () => {
  const isInitialized = ref(false)
  const isBootLoading = ref(true)
  const bootProgress = ref(0)
  const bootStage = ref<'scan' | 'aggregate' | 'appear' | 'logo' | 'done'>('scan')
  const selectedComponentType = ref<ComponentType | null>(null)
  const hoveredComponentType = ref<ComponentType | null>(null)
  const componentStates = ref<Record<string, ComponentStatus>>({})
  const upgradeFlows = ref<UpgradeFlowState[]>([])
  const qualityLevel = ref<'high' | 'medium' | 'low'>('medium')

  /** TrustFlow 当前阶段（由 DigitalTwinEngine 同步） */
  const trustFlowPhase = ref<TrustFlowPhase | null>(null)
  /** TrustFlow 当前阶段中文描述 */
  const trustFlowMessage = ref<string>('')

  /** 当前演示模式（由 BottomHudBar 触发，DigitalTwinEngine 执行） */
  const demoMode = ref<DemoMode>('ota')
  /** 当前演示阶段状态（由 DigitalTwinEngine 同步） */
  const demoPhaseState = ref<DemoPhaseState | null>(null)
  /** TrustFlow 流程控制 */
  const flowPlaybackState = ref<'playing' | 'paused' | 'stepping'>('playing')
  const flowSpeed = ref<0.5 | 1 | 2 | 4>(1)
  const currentDomainIndex = ref(0)
  const currentPhaseIndex = ref(0)

  /** 步进命令（nonce 递增触发 DigitalTwinEngine 执行单步） */
  const flowStepDirection = ref<'forward' | 'backward'>('forward')
  const flowStepNonce = ref(0)

  /** 域跳转命令（nonce 递增触发 DigitalTwinEngine 执行域跳转） */
  const domainJumpTarget = ref<string | null>(null)
  const domainJumpNonce = ref(0)

  /** 选中安全节点 ID（替代 componentType 选中，用于空间详情面板） */
  const selectedNodeId = ref<string | null>(null)
  /** 空间详情面板的屏幕位置（锚定到3D节点投影） */
  const detailPanelScreenPos = ref<{ x: number; y: number }>({ x: 0, y: 0 })

  /** 近距聚焦：节点详情层级映射 (nodeId → 'none'|'label'|'summary'|'full') */
  const nodeDetailLevels = ref<Record<string, 'none' | 'label' | 'summary' | 'full'>>({})

  const selectedComponent = computed(() => selectedComponentType.value)
  const hasActiveUpgrade = computed(() =>
    upgradeFlows.value.some((f) => f.active)
  )

  function setInitialized(value: boolean) { isInitialized.value = value }
  function setBootLoading(value: boolean) { isBootLoading.value = value }
  function setBootProgress(value: number) { bootProgress.value = value }
  function setBootStage(stage: 'scan' | 'aggregate' | 'appear' | 'logo' | 'done') {
    bootStage.value = stage
  }
  function selectComponent(type: ComponentType | null) { selectedComponentType.value = type }
  function hoverComponent(type: ComponentType | null) { hoveredComponentType.value = type }
  function setComponentStatus(type: string, status: ComponentStatus) {
    componentStates.value[type] = status
  }
  function setUpgradeFlows(flows: UpgradeFlowState[]) { upgradeFlows.value = flows }
  function setQualityLevel(level: 'high' | 'medium' | 'low') { qualityLevel.value = level }
  function setTrustFlowPhase(phase: TrustFlowPhase | null) { trustFlowPhase.value = phase }
  function setTrustFlowMessage(message: string) { trustFlowMessage.value = message }
  function setFlowPlaybackState(state: 'playing' | 'paused' | 'stepping') { flowPlaybackState.value = state }
  function setFlowSpeed(speed: 0.5 | 1 | 2 | 4) { flowSpeed.value = speed }
  function triggerStepForward() { flowStepDirection.value = 'forward'; flowStepNonce.value++ }
  function triggerStepBackward() { flowStepDirection.value = 'backward'; flowStepNonce.value++ }
  function triggerDomainJump(domain: string) { domainJumpTarget.value = domain; domainJumpNonce.value++ }
  function setDemoMode(mode: DemoMode) { demoMode.value = mode }
  function setDemoPhaseState(state: DemoPhaseState | null) { demoPhaseState.value = state }
  function setCurrentDomainIndex(idx: number) { currentDomainIndex.value = idx }
  function setCurrentPhaseIndex(idx: number) { currentPhaseIndex.value = idx }
  function selectNodeId(id: string | null) { selectedNodeId.value = id }
  function setDetailPanelScreenPos(pos: { x: number; y: number }) { detailPanelScreenPos.value = pos }
  function setNodeDetailLevel(nodeId: string, level: 'none' | 'label' | 'summary' | 'full') { nodeDetailLevels.value[nodeId] = level }
  function setNodeDetailLevels(levels: Record<string, 'none' | 'label' | 'summary' | 'full'>) { nodeDetailLevels.value = levels }

  return {
    isInitialized, isBootLoading, bootProgress, bootStage,
    selectedComponentType, hoveredComponentType,
    componentStates, upgradeFlows, qualityLevel,
    trustFlowPhase, trustFlowMessage,
    flowPlaybackState, flowSpeed, currentDomainIndex, currentPhaseIndex,
    flowStepDirection, flowStepNonce,
    domainJumpTarget, domainJumpNonce,
    demoMode, demoPhaseState,
    selectedNodeId, detailPanelScreenPos,
    nodeDetailLevels,
    selectedComponent, hasActiveUpgrade,
    setInitialized, setBootLoading, setBootProgress, setBootStage,
    selectComponent, hoverComponent,
    setComponentStatus, setUpgradeFlows, setQualityLevel,
    setTrustFlowPhase, setTrustFlowMessage,
    setFlowPlaybackState, setFlowSpeed, setCurrentDomainIndex, setCurrentPhaseIndex,
    triggerStepForward, triggerStepBackward, triggerDomainJump,
    setDemoMode, setDemoPhaseState,
    selectNodeId, setDetailPanelScreenPos,
    setNodeDetailLevel, setNodeDetailLevels
  }
})
