/**
 * 粒子聚合 TSL 着色器
 * 用于首次加载时的粒子聚合动画。
 *
 * 粒子从随机球面位置聚合到目标位置（几何体原始位置），
 * progress 控制聚合进度，基于索引错峰聚合形成波浪式汇聚，
 * 聚合过程中叠加随时间衰减的轻微抖动。
 *
 * 严格遵循 Three.js 官方 LLM 规范：使用 TSL（three/tsl），禁止 RawShaderMaterial。
 */

import {
  Fn,
  float,
  vec3,
  sin,
  cos,
  mix,
  clamp,
  smoothstep,
  oneMinus,
  vertexIndex,
  positionLocal
} from 'three/tsl'

/**
 * Fn 类型修正
 * three 0.166 的 three/tsl 类型定义中 Fn 回调签名与实际 tslFn 实现不一致，
 * 此处将其转型为正确的函数类型：回调接收参数数组，返回值可接受任意参数调用。
 */
const tslFn = Fn as unknown as (cb: (args: any[]) => any) => (...args: any[]) => any

/**
 * 一维伪随机哈希（0~1）
 * @param n 种子节点
 */
const hash = tslFn(([n]) => {
  return sin(n.mul(float(12.9898))).mul(float(43758.5453)).fract()
})

/**
 * 粒子聚合
 *
 * 顶点位置从随机球面位置插值到目标位置，按索引/总数错峰聚合。
 * 返回值用作顶点位置节点（NodeMaterial.positionNode）。
 *
 * @param timeNode - 时间节点（秒），驱动聚合中的轻微抖动
 * @param progressNode - 聚合进度（float，0~1）
 * @param countNode - 粒子总数（float），用于错峰相位
 * @returns vec3 - 当前帧粒子位置
 */
export const particleAggregate = tslFn(
  ([timeNode, progressNode, countNode]) => {
    void timeNode
    void progressNode
    void countNode
    // FLOW_ANIMATION_DISABLED: 以下为原粒子聚合 TSL 实现，已按需求注释，后续可恢复。
    /*
    const idx = vertexIndex

    // 基于索引生成随机球面起始位置
    const seedR = hash(idx)
    const seedT = hash(idx.add(float(1.0)))
    const seedP = hash(idx.add(float(2.0)))

    const radius = seedR.mul(float(4.0)).add(float(4.0)) // 4~8
    const theta = seedT.mul(float(6.28318))
    const phi = seedP.mul(float(3.14159))

    const randomPos = vec3(
      radius.mul(sin(phi)).mul(cos(theta)),
      radius.mul(cos(phi)),
      radius.mul(sin(phi)).mul(sin(theta))
    )

    // 目标位置 = 几何体原始位置
    const targetPos = positionLocal

    // 错峰聚合：按索引/总数偏移相位，形成波浪式汇聚
    const particlePhase = idx.div(countNode)
    const staggered = clamp(
      progressNode.mul(float(2.0)).sub(particlePhase),
      float(0.0),
      float(1.0)
    )
    const t = smoothstep(float(0.0), float(1.0), staggered)

    // 聚合过程中的轻微抖动，随 t 衰减
    const wobble = sin(timeNode.mul(float(3.0)).add(idx)).mul(float(0.05))
    const wobbleAmount = wobble.mul(oneMinus(t))

    return mix(randomPos, targetPos, t).add(
      vec3(wobbleAmount, wobbleAmount, wobbleAmount)
    )
    */
    return positionLocal
  }
)
