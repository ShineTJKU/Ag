import type { ComponentConfig } from '@/types/three/components'

/**
 * 车辆部件 3D 配置表 — XR 架构扩展版
 * 从 3 个热点扩展到 8+，覆盖安全流程主要交互点
 * 坐标系：车辆朝向 +Z，右侧 +X，上方 +Y
 * 车辆尺寸：长 7m（Z）、宽 2.5m（X）、高 1.4m（Y） — 已放大 targetLength=7.0
 */
export const COMPONENT_CONFIGS: ComponentConfig[] = [
  {
    type: 'gateway',
    name: '安全网关',
    position: [0, 0.3, 0],
    rotation: [0, 0, 0],
    scale: [0.2, 0.1, 0.15],
    labelOffset: [0.3, 0.3, 0],
    defaultColor: '#4A9EFF',
    description: '车载安全网关，负责 OTA 策略验证与证据采集'
  },
  {
    type: 'tbox',
    name: 'TBOX 通信终端',
    position: [0.6, 0.4, -0.8],
    rotation: [0, 0, 0],
    scale: [0.15, 0.08, 0.12],
    labelOffset: [0.3, 0.3, 0],
    defaultColor: '#4A9EFF',
    description: '车载远程通信终端，与云端通信'
  },
  {
    type: 'adas',
    name: 'ECU 目标单元',
    position: [0, 0.8, 1.8],
    rotation: [0, 0, 0],
    scale: [0.3, 0.1, 0.1],
    labelOffset: [0, 0.4, 0],
    defaultColor: '#4A9EFF',
    description: 'OTA 升级目标 ECU 单元'
  },
  // ===== 新增热点（XR架构扩展） =====
  {
    type: 'ecu',
    name: '车辆 ECU',
    position: [-0.4, 0.2, -0.5],
    rotation: [0, 0, 0],
    scale: [0.15, 0.08, 0.12],
    labelOffset: [0.3, 0.3, 0],
    defaultColor: '#FFB800',
    description: '车载电子控制单元，执行固件安装与验证'
  },
  {
    type: 'slot_a',
    name: 'Slot A (Active)',
    position: [-1.2, 0.15, 0.3],
    rotation: [0, 0, 0],
    scale: [0.12, 0.06, 0.1],
    labelOffset: [0.3, 0.2, 0],
    defaultColor: '#22C55E',
    description: 'A/B 分区活跃槽位，当前运行固件所在分区'
  },
  {
    type: 'slot_b',
    name: 'Slot B (Inactive)',
    position: [1.2, 0.15, 0.3],
    rotation: [0, 0, 0],
    scale: [0.12, 0.06, 0.1],
    labelOffset: [0.3, 0.2, 0],
    defaultColor: '#F59E0B',
    description: 'A/B 分区备用槽位，新固件写入目标分区'
  },
  {
    type: 'cloud_node',
    name: 'Cloud API 服务',
    position: [0, 2.5, -3],
    rotation: [0, 0, 0],
    scale: [0.3, 0.15, 0.2],
    labelOffset: [0, 0.4, 0],
    defaultColor: '#78F6FF',
    description: '云端 OTA API 服务与密钥授予'
  },
  {
    type: 'besu_validator',
    name: 'Besu 验证者',
    position: [3, 1.5, -2],
    rotation: [0, 0, 0],
    scale: [0.2, 0.12, 0.15],
    labelOffset: [0, 0.3, 0],
    defaultColor: '#23F7A2',
    description: 'Besu QBFT 共识验证者节点'
  }
]

/** 按类型获取部件配置 */
export function getComponentConfig(type: string): ComponentConfig | undefined {
  return COMPONENT_CONFIGS.find((c) => c.type === type)
}

/** 部件类型 → 中文名映射 */
export const COMPONENT_NAME_MAP: Record<string, string> = COMPONENT_CONFIGS.reduce(
  (map, c) => ({ ...map, [c.type]: c.name }),
  {}
)
