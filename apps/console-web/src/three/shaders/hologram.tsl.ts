/**
 * 全息投影 TSL 着色器
 * 用于部件悬浮标签的全息投影效果。
 *
 * 叠加水平扫描线、移动扫描带、UV 边缘发光与时间闪烁，
 * 营造科技感全息投影材质。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 TSL（three/tsl），禁止 RawShaderMaterial。
 */

import { Fn, float, vec4, uv, sin, fract, abs, smoothstep, max } from 'three/tsl'

/**
 * Fn 类型修正
 * three 0.166 的 three/tsl 类型定义中 Fn 回调签名与实际 tslFn 实现不一致，
 * 此处将其转型为正确的函数类型：回调接收参数数组，返回值可接受任意参数调用。
 */
const tslFn = Fn as unknown as (cb: (args: any[]) => any) => (...args: any[]) => any

/**
 * 全息投影
 *
 * 组合四种全息特征：密水平扫描线、上下移动的亮带、UV 边缘发光、时间闪烁。
 * 适用于部件悬浮标签的平面材质（赋值给 MeshBasicNodeMaterial.colorNode）。
 *
 * @param timeNode - 时间节点（秒）
 * @param baseColorNode - 全息基色（vec3）
 * @returns vec4 - RGB 为全息颜色，A 为全息透明度
 */
export const hologram = tslFn(([timeNode, baseColorNode]) => {
  void timeNode
  void baseColorNode
  // FLOW_ANIMATION_DISABLED: 以下为原全息扫描线/移动扫描带 TSL 实现，已按需求注释，后续可恢复。
  /*
  const vUv = uv()

  // 1. 水平扫描线（细密横线）
  const lines = sin(vUv.y.mul(float(100.0))).mul(float(0.5)).add(float(0.5))
  const scanlines = lines.mul(float(0.12))

  // 2. 移动扫描带（缓慢上下移动的亮带）
  const bandY = fract(timeNode.mul(float(0.2)))
  const bandDist = abs(vUv.y.sub(bandY))
  const scanBand = smoothstep(float(0.03), float(0.0), bandDist).mul(float(0.4))

  // 3. 闪烁（多频叠加，模拟全息信号不稳）
  const f1 = sin(timeNode.mul(float(12.0))).mul(float(0.04))
  const f2 = sin(timeNode.mul(float(23.0)).add(vUv.x.mul(float(20.0)))).mul(float(0.03))
  const flicker = f1.add(f2).add(float(0.93))

  // 4. 边缘发光（UV 边缘高亮）
  const edgeDist = max(abs(vUv.x.sub(float(0.5))), abs(vUv.y.sub(float(0.5))))
  const edge = smoothstep(float(0.42), float(0.5), edgeDist).mul(float(0.5))

  const intensity = scanlines.add(scanBand).add(edge).mul(flicker)
  return vec4(baseColorNode.mul(intensity), intensity.add(float(0.1)))
  */
  return vec4(float(0), float(0), float(0), float(0))
})
