/**
 * AegisDrive 3D 数字孪生前端 - 告警中心 Store
 *
 * 管理告警事件列表，提供告警新增、确认、清除与自动滚动配置能力。
 * 告警来源于升级失败、网络异常、安装错误、校验失败、设备离线等场景。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export type AlarmLevel = 'critical' | 'warning' | 'info'
export type AlarmType = 'upgrade_failed' | 'network_error' | 'install_error' | 'verify_failed' | 'device_offline'

export interface AlarmItem {
  id: string
  type: AlarmType
  level: AlarmLevel
  title: string
  message: string
  vehicleId?: string
  componentType?: string
  timestamp: string
  acknowledged: boolean
}

export const useAlarmStore = defineStore('alarm', () => {
  const alarms = ref<AlarmItem[]>([])
  const maxItems = ref(100)
  const autoScroll = ref(true)

  const unacknowledgedCount = computed(() =>
    alarms.value.filter((a) => !a.acknowledged).length
  )
  const criticalAlarms = computed(() =>
    alarms.value.filter((a) => a.level === 'critical')
  )

  /** 添加告警 */
  function addAlarm(alarm: Omit<AlarmItem, 'id' | 'timestamp' | 'acknowledged'>) {
    const item: AlarmItem = {
      ...alarm,
      id: `alarm_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
      timestamp: new Date().toISOString(),
      acknowledged: false
    }
    alarms.value.unshift(item)
    // 限制最大数量
    if (alarms.value.length > maxItems.value) {
      alarms.value = alarms.value.slice(0, maxItems.value)
    }
  }

  /** 确认告警 */
  function acknowledgeAlarm(id: string) {
    const alarm = alarms.value.find((a) => a.id === id)
    if (alarm) alarm.acknowledged = true
  }

  /** 清除已确认告警 */
  function clearAcknowledged() {
    alarms.value = alarms.value.filter((a) => !a.acknowledged)
  }

  /** 清空所有告警 */
  function clearAll() {
    alarms.value = []
  }

  /** 设置自动滚动 */
  function setAutoScroll(value: boolean) {
    autoScroll.value = value
  }

  return {
    alarms, maxItems, autoScroll,
    unacknowledgedCount, criticalAlarms,
    addAlarm, acknowledgeAlarm, clearAcknowledged, clearAll, setAutoScroll
  }
})
