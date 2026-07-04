import * as THREE from 'three'

/**
 * 相机通用配置
 *
 * 场景坐标参考（targetLength=10 车辆在原点）：
 *   车辆：长10，宽4，高3.5，中心(0,0,0)
 *   Gateway：(0, 6.5, 0)
 *   Signal：(-8~8, 7, 8)
 *   Cloud：(-10~-14, 8~12, -6~-10)
 *   Blockchain：(10~16, 8~11, -4~-14)
 *   场景整体 AABB 约 ±18 x ±15 x ±16
 *
 * 初始相机位置：从右前上方俯视，能同时看到车辆和两侧节点区
 */
export const CAMERA_CONFIG = {
  fov: 50,
  near: 0.1,
  far: 500,
  // 相机从右前方斜上方俯视，能看到车辆全景和两侧节点
  initialPosition: new THREE.Vector3(28, 20, 32),
  initialLookAt: new THREE.Vector3(0, 4, -2),
  flyToDuration: 1200,
  autoRotate: {
    enabled: false,
    speed: 0.5
  },
  orbit: {
    enableDamping: true,
    dampingFactor: 0.08,
    minDistance: 5,
    maxDistance: 120,
    maxPolarAngle: Math.PI * 0.52,
    minPolarAngle: Math.PI * 0.05,
    enablePan: false
  }
} as const

/**
 * 根据节点位置计算特写视角
 */
export function getComponentView(componentPosition: THREE.Vector3): {
  position: THREE.Vector3
  lookAt: THREE.Vector3
  duration: number
} {
  const offset = new THREE.Vector3(4, 3, 4)
  return {
    position: componentPosition.clone().add(offset),
    lookAt: componentPosition.clone(),
    duration: 1200
  }
}
