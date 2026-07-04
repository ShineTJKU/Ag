/**
 * 流光扫描 TSL 着色器
 * 用于 OTA 升级时的流光扫描效果。
 *
 * 沿 UV 方向流动的光带，time 驱动相位，flowSpeed 控制流速，
 * 亮带后方带渐隐拖尾，营造数据流动的科技感。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 TSL（three/tsl），禁止 RawShaderMaterial。
 */

import { Fn, float, vec4, uv, fract, abs, smoothstep } from 'three/tsl'

/**
 * Fn 类型修正
 * three 0.166 的 three/tsl 类型定义中 Fn 回调签名与实际 tslFn 实现不一致，
 * 此处将其转型为正确的函数类型：回调接收参数数组，返回值可接受任意参数调用。
 */
const tslFn = Fn as unknown as (cb: (args: any[]) => any) => (...args: any[]) => any

/**
 * 流光扫描
 *
 * 沿 UV.x 方向流动的周期性亮带，叠加拖尾衰减。
 * 适用于 OTA 升级可视化中车体/路径上的流光材质。
 *
 * @param timeNode - 时间节点（秒）
 * @param flowSpeedNode - 流动速度（float，建议 0.1~1.0）
 * @param flowColorNode - 流光颜色（vec3）
 * @returns vec4 - RGB 为流光颜色，A 为流光强度
 */
export const flowLight = tslFn(([timeNode, flowSpeedNode, flowColorNode]) => {
  void timeNode
  void flowSpeedNode
  void flowColorNode
  // FLOW_ANIMATION_DISABLED: 以下为原流光扫描 TSL 实现，已按需求注释，后续可恢复。
  /*
  // 沿 U 方向流动，time 驱动相位
  const flowU = uv().x.add(timeNode.mul(flowSpeedNode))
  const phase = fract(flowU) // 周期性 0~1

  // 亮带：以 0.5 为中心，宽度 0.15，软边缘
  const bandWidth = float(0.15)
  const distToBand = abs(phase.sub(float(0.5)))
  const band = smoothstep(bandWidth, float(0.0), distToBand)

  // 拖尾：亮带后方（phase 较小处）渐隐余晖
  const trail = smoothstep(float(1.0), float(0.0), phase).mul(float(0.3))

  const intensity = band.add(trail)
  return vec4(flowColorNode.mul(intensity), intensity)
  */
  return vec4(float(0), float(0), float(0), float(0))
})
