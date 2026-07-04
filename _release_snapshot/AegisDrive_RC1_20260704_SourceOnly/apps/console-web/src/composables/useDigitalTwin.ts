/**
 * useDigitalTwin - DigitalTwinEngine 的 Vue Composable
 *
 * 职责：
 * - 桥接 DigitalTwinEngine 与 Vue 组件生命周期（onMounted / onUnmounted）
 * - 自动完成引擎初始化、启动渲染循环、释放资源
 * - 提供 engine 引用与 isReady 就绪状态供模板与逻辑层使用
 * - 捕获初始化错误并通过 error ref 暴露给调用方
 *
 * 用法示例：
 * ```vue
 * <script setup lang="ts">
 * const canvasRef = ref<HTMLCanvasElement | null>(null)
 * const containerRef = ref<HTMLElement | null>(null)
 * const { engine, isReady, error } = useDigitalTwin(canvasRef, containerRef)
 * </script>
 *
 * <template>
 *   <div ref="containerRef" class="twin-container">
 *     <canvas ref="canvasRef" />
 *   </div>
 * </template>
 * ```
 */
import { ref, shallowRef, onMounted, onUnmounted, type Ref } from 'vue'
import { DigitalTwinEngine } from '@/three/DigitalTwinEngine'
import { logger } from '@/utils/logger'

/**
 * DigitalTwin Vue Composable
 *
 * @param canvasRef canvas 元素引用（渲染目标）
 * @param containerRef 容器元素引用（CSS2D 标签层挂载点与尺寸测量基准）
 * @returns engine 引用、就绪状态与错误信息
 */
export function useDigitalTwin(
  canvasRef: Ref<HTMLCanvasElement | null>,
  containerRef: Ref<HTMLElement | null>
) {
  /** 引擎实例引用 */
  const engine = shallowRef<DigitalTwinEngine | null>(null)
  /** 引擎是否已初始化并启动渲染循环 */
  const isReady = ref(false)
  /** 初始化错误信息（成功时为 null） */
  const error = ref<Error | null>(null)

  onMounted(async () => {
    // 防御：canvas 或 container 未挂载时跳过初始化
    if (!canvasRef.value || !containerRef.value) {
      logger.warn('useDigitalTwin', 'canvasRef or containerRef is null on mount')
      return
    }

    try {
      engine.value = new DigitalTwinEngine()
      await engine.value.init(canvasRef.value, containerRef.value)
      engine.value.start()
      isReady.value = true
      logger.info('useDigitalTwin', 'Engine ready')
    } catch (err) {
      error.value = err instanceof Error ? err : new Error(String(err))
      logger.error('useDigitalTwin', 'Engine init failed', err)
    }
  })

  onUnmounted(() => {
    engine.value?.dispose()
    engine.value = null
    isReady.value = false
    error.value = null
  })

  return { engine, isReady, error }
}
