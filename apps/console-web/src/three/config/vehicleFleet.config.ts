import * as THREE from 'three'

export interface VehiclePlacementConfig {
  id: string
  anchorName: string
  fallbackPosition: THREE.Vector3
  rotationY: number
  scaleMultiplier: number
  displayOffset: THREE.Vector3
}

export const VEHICLE_FLEET_CONFIG = {
  // targetModelLength 由 ModelManager.normalizeVehicleModel() 中的 targetLength=10.0 控制
  // laneFit 仅作保险兜底：车辆已经被归一化到 10 个单位长，这里的 fit 不应再缩小它
  // scaleMultiplier=1, scaleRange 上限 = 2.0 确保不会 clamp 缩小已归一化车辆
  targetModelLength: 10.0,
  laneFit: {
    estimatedSingleLaneWidth: 10.0,
    targetVehicleLaneWidthRatio: 1.0,
    scaleRange: [0.8, 2.0] as const
  },
  primary: {
    id: 'primary-aegis-suv',
    anchorName: 'VehiclePlacementAnchor',
    // 车辆放在场景原点 (0,0,0)，节点坐标都相对于 vehicleAnchorPosition=(0,0,0) 计算
    fallbackPosition: new THREE.Vector3(0, 0, 0),
    rotationY: 0,
    scaleMultiplier: 1,
    displayOffset: new THREE.Vector3(0, 0, 0)
  } satisfies VehiclePlacementConfig,
  peers: [
    {
      id: 'peer_vehicle_1',
      anchorName: 'V2XVehicleAnchor_02',
      fallbackPosition: new THREE.Vector3(-10, 0, 16),
      rotationY: 0,
      scaleMultiplier: 0.85,
      displayOffset: new THREE.Vector3(0, 0.48, 0)
    },
    {
      id: 'peer_vehicle_2',
      anchorName: 'V2XVehicleAnchor_03',
      fallbackPosition: new THREE.Vector3(10, 0, 16),
      rotationY: 0,
      scaleMultiplier: 0.85,
      displayOffset: new THREE.Vector3(0, 0.48, 0)
    }
  ] as readonly VehiclePlacementConfig[]
} as const
