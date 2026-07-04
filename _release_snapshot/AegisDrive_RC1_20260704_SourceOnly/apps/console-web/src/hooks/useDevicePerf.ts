import { ref, onMounted } from 'vue'
import { detectWebGPU, evaluateDevicePerf, type PerfScore, type PerfLevel } from '@/utils/perf'
import { getQualityConfig, type QualityConfig } from '@/three/config/quality.config'

/**
 * 设备性能评分 hook
 * 评估设备 GPU 性能并返回对应渲染质量配置
 */
export function useDevicePerf() {
  const perfScore = ref<PerfScore | null>(null)
  const qualityLevel = ref<PerfLevel>('medium')
  const qualityConfig = ref<QualityConfig | null>(null)
  const isWebGPUAvailable = ref(false)
  const isEvaluating = ref(true)

  onMounted(async () => {
    isEvaluating.value = true
    try {
      isWebGPUAvailable.value = await detectWebGPU()
      const score = evaluateDevicePerf()
      perfScore.value = score
      qualityLevel.value = score.level
      qualityConfig.value = getQualityConfig(score.level)
    } catch (err) {
      console.error('[useDevicePerf] Evaluation failed:', err)
      // 降级到中等质量
      qualityLevel.value = 'medium'
      qualityConfig.value = getQualityConfig('medium')
    } finally {
      isEvaluating.value = false
    }
  })

  return {
    perfScore,
    qualityLevel,
    qualityConfig,
    isWebGPUAvailable,
    isEvaluating
  }
}
