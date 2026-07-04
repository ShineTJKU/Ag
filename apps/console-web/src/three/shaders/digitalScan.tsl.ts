/**
 * 数字扫描线 TSL 着色器
 * 用于首次加载动画的扫描阶段。
 *
 * 水平扫描线从下到上移动，扫描线本体高亮，
 * 扫描过的区域持续发光并随距离衰减，未扫描区域保持暗态。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 TSL（three/tsl），禁止 RawShaderMaterial。
 */

import { Fn, float, vec4, uv, fract, abs, smoothstep, max } from 'three/tsl'

/**
 * Fn 类型修正
 * three 0.166 的 three/tsl 类型定义中 Fn 回调签名与实际 tslFn 实现不一致，
 * 此处将其转型为正确的函数类型：回调接收参数数组，返回值可接受任意参数调用。
 */
const tslFn = Fn as unknown as (cb: (args: any[]) => any) => (...args: any[]) => any

/**
 * 数字扫描线
 *
 * 扫描线沿 UV.y 自下而上周期性移动，线本体高亮，
 * 已扫描区域（线下方）发光并随距离衰减。
 *
 * @param timeNode - 时间节点（秒）
 * @param scanSpeedNode - 扫描速度（float，建议 0.1~0.5）
 * @param scanColorNode - 扫描颜色（vec3）
 * @returns vec4 - RGB 为扫描颜色，A 为扫描强度
 */
export const digitalScan = tslFn(([timeNode, scanSpeedNode, scanColorNode]) => {
  void timeNode
  void scanSpeedNode
  void scanColorNode
  // FLOW_ANIMATION_DISABLED: 以下为原数字扫描线 TSL 实现，已按需求注释，后续可恢复。
  /*
  // 扫描线 Y 位置（0→1 循环，自下而上）
  const scanY = fract(timeNode.mul(scanSpeedNode))
  const uvY = uv().y
  const diff = scanY.sub(uvY) // >0 已扫描（线下方），<0 未扫描

  // 扫描线本体（窄亮带）
  const line = smoothstep(float(0.02), float(0.0), abs(diff))

  // 已扫描区域发光：diff>0 时发光，随 diff 增大衰减
  const scanned = smoothstep(float(0.4), float(0.0), max(diff, float(0.0))).mul(
    float(0.2)
  )

  const intensity = line.add(scanned)
  return vec4(scanColorNode.mul(intensity), intensity)
  */
  return vec4(float(0), float(0), float(0), float(0))
})
