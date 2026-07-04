import { ref, onMounted, onBeforeUnmount, type Ref } from 'vue'

/**
 * ResizeObserver 封装
 * @param targetRef 目标元素引用
 * @param callback 回调函数
 * @param debounceMs 防抖毫秒，默认 300
 */
export function useResize(
  targetRef: Ref<HTMLElement | null>,
  callback: (entry: ResizeObserverEntry) => void,
  debounceMs = 300
) {
  const width = ref(0)
  const height = ref(0)
  let observer: ResizeObserver | null = null
  let timer: ReturnType<typeof setTimeout> | null = null

  const debouncedCallback = (entries: ResizeObserverEntry[]) => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      const entry = entries[0]
      if (entry) {
        width.value = entry.contentRect.width
        height.value = entry.contentRect.height
        callback(entry)
      }
    }, debounceMs)
  }

  onMounted(() => {
    if (!targetRef.value) return
    observer = new ResizeObserver(debouncedCallback)
    observer.observe(targetRef.value)
    // 初始尺寸
    const rect = targetRef.value.getBoundingClientRect()
    width.value = rect.width
    height.value = rect.height
  })

  onBeforeUnmount(() => {
    if (timer) clearTimeout(timer)
    observer?.disconnect()
    observer = null
  })

  return { width, height }
}
