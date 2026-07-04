/**
 * 呼吸光圈 TSL 着色器
 * 用于 HotspotManager 热点标记的呼吸光圈效果。
 *
 * 基于 time + sin 函数实现呼吸动画，发光强度随时间正弦波变化；
 * 结合 UV 径向距离生成柔和的环形光圈边缘。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 TSL（three/tsl），禁止 RawShaderMaterial。
 */

import { Fn, float, vec4, uv, sin, smoothstep, length } from 'three/tsl'

/**
 * Fn 类型修正
 * three 0.166 的 three/tsl 类型定义中 Fn 回调签名与实际 tslFn 实现不一致，
 * 此处将其转型为正确的函数类型：回调接收参数数组，返回值可接受任意参数调用。
 */
const tslFn = Fn as unknown as (cb: (args: any[]) => any) => (...args: any[]) => any

/**
 * 呼吸光圈
 *
 * 发光强度随时间以正弦波呼吸变化，叠加 UV 中心距离的软边缘衰减。
 * 适用于热点标记的环形光圈材质（赋值给 MeshBasicNodeMaterial.colorNode）。
 *
 * @param timeNode - 时间节点（秒），驱动呼吸周期
 * @param colorNode - 光圈颜色（vec3）
 * @param intensityNode - 基础发光强度（float，建议 0~1）
 * @returns vec4 - RGB 为发光颜色，A 为发光透明度
 */
export const breathingGlow = tslFn(([timeNode, colorNode, intensityNode]) => {
  // 呼吸频率 2.0：sin [-1,1] → 归一化 [0,1]
  const pulse = sin(timeNode.mul(float(2.0))).mul(float(0.5)).add(float(0.5))
  // 强度在 0.3 ~ 1.0 之间脉动，避免完全熄灭
  const glowIntensity = pulse.mul(float(0.7)).add(float(0.3)).mul(intensityNode)

  // UV 中心距离，生成环形软边缘
  const centeredUv = uv().sub(float(0.5))
  const dist = length(centeredUv)
  // 中心最亮，向边缘平滑衰减
  const edge = smoothstep(float(0.5), float(0.35), dist)

  const alpha = edge.mul(glowIntensity)
  return vec4(colorNode.mul(glowIntensity), alpha)
})
