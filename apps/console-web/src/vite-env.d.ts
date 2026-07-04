/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, never>, Record<string, never>, unknown>
  export default component
}

interface ImportMap {
  imports?: Record<string, string>
  scopes?: Record<string, Record<string, string>>
}

/**
 * WebGPURenderer 模块声明
 * three 0.166 中 WebGPURenderer 位于 addons 且类型定义尚不完整，
 * 此处提供最小化类型声明，避免动态导入时 TypeScript 报错。
 * 实际 API 与 WebGLRenderer 相似但存在差异（如 render 异步），
 * 生产环境需通过适配层处理，本工程以 WebGLRenderer 为主。
 */
declare module 'three/addons/renderers/webgpu/WebGPURenderer.js' {
  import type { Camera, Scene } from 'three'

  export interface WebGPURendererOptions {
    canvas?: HTMLCanvasElement
    antialias?: boolean
    alpha?: boolean
    powerPreference?: 'default' | 'high-performance' | 'low-power'
    [key: string]: unknown
  }

  export class WebGPURenderer {
    constructor(options?: WebGPURendererOptions)
    render(scene: Scene, camera: Camera): void
    setSize(width: number, height: number, updateStyle?: boolean): void
    setPixelRatio(value: number): void
    dispose(): void
    forceContextLoss?(): void
    [key: string]: unknown
  }
}

/**
 * three/nodes 模块声明
 * three 0.166 的 examples/jsm/nodes/Nodes.js 无配套 .d.ts 类型声明文件，
 * vue-tsc 在 strict 模式下会报 TS7016（VS Code 语言服务器可通过其他机制解析真实类型）。
 * 此处提供 Node 基类的最小化声明，覆盖 TSL Shader 中使用的链式运算方法，
 * 索引签名兜底其余属性访问，避免 vue-tsc 类型检查失败。
 */
declare module 'three/nodes' {
  export class Node {
    add(n: unknown): Node
    sub(n: unknown): Node
    mul(n: unknown): Node
    div(n: unknown): Node
    [key: string]: any
  }
}
