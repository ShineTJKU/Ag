import * as THREE from 'three'

export type CityMaterialKey =
  | 'roadAsphalt'
  | 'curtainWall'
  | 'smartConcrete'
  | 'anodizedPanel'
  | 'brushedMetal'
  | 'enterpriseGlass'

export interface CityMaterialProfile {
  key: CityMaterialKey
  match: readonly string[]
  textureAsset?: string
  color: number
  repeat: readonly [number, number]
  roughness: number
  metalness: number
  normalScale: number
}

export const CITY_TEXTURE_ROOT = '/models/city-road/textures/polyhaven'

export const CITY_MATERIAL_PROFILES: readonly CityMaterialProfile[] = [
  {
    key: 'roadAsphalt',
    match: ['aerial_asphalt', 'asphalt', 'road'],
    textureAsset: 'aerial_asphalt_01',
    color: 0x34373a,
    repeat: [4.8, 4.8],
    roughness: 0.88,
    metalness: 0,
    normalScale: 0.32
  },
  {
    key: 'curtainWall',
    match: ['modern_brick', 'aegis_pbr_modern_brick', 'brick', 'concrete', 'wall', 'building'],
    textureAsset: 'blue_metal_plate',
    color: 0x6f8793,
    repeat: [2.4, 2.4],
    roughness: 0.26,
    metalness: 0.38,
    normalScale: 0.16
  },
  {
    key: 'smartConcrete',
    match: ['curb', 'sidewalk', 'foundation', 'base'],
    textureAsset: 'brushed_concrete_03',
    color: 0x6f7679,
    repeat: [2.2, 2.2],
    roughness: 0.68,
    metalness: 0.04,
    normalScale: 0.16
  },
  {
    key: 'anodizedPanel',
    match: ['blue_grey_metal', 'blue_metal', 'facade', 'panel'],
    textureAsset: 'blue_metal_plate',
    color: 0x354957,
    repeat: [2.8, 2.8],
    roughness: 0.46,
    metalness: 0.52,
    normalScale: 0.28
  },
  {
    key: 'brushedMetal',
    match: ['box_profile_metal', 'ribbed', 'trim'],
    textureAsset: 'box_profile_metal',
    color: 0x70777b,
    repeat: [3.4, 3.4],
    roughness: 0.52,
    metalness: 0.62,
    normalScale: 0.24
  },
  {
    key: 'enterpriseGlass',
    match: ['cool_glass', 'glass', 'window'],
    color: 0x1d5265,
    repeat: [1, 1],
    roughness: 0.18,
    metalness: 0.18,
    normalScale: 0
  }
] as const

export const SCENE_NODE_MATERIALS = {
  active: new THREE.Color(0x5fd8f4),
  dim: new THREE.Color(0x123748),
  success: new THREE.Color(0x23f7a2),
  warning: new THREE.Color(0xffcc4d),
  danger: new THREE.Color(0xff4f6d)
} as const
