/**
 * AegisDrive 3D 数字孪生前端 - 车队 Store
 *
 * 管理车辆列表、网关列表、车队状态摘要、拓扑、OTA 分发矩阵与
 * 安全事件流，提供初始化、实时状态刷新、拓扑/分发/安全流加载等能力。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as fleetService from '@/services/fleet.service'
import type { Vehicle, Gateway, FleetStatus, FleetTopology, OtaDistribution, SecurityEvent } from '@/types/api/fleet'

export const useFleetStore = defineStore('fleet', () => {
  const vehicles = ref<Vehicle[]>([])
  const gateways = ref<Gateway[]>([])
  const fleetStatus = ref<FleetStatus | null>(null)
  const topology = ref<FleetTopology | null>(null)
  const otaDistribution = ref<OtaDistribution[]>([])
  const securityStream = ref<SecurityEvent[]>([])
  const selectedVehicleVin = ref<string | null>(null)
  const isLoading = ref(false)
  const error = ref<Error | null>(null)
  const warning = ref<string | null>(null)
  const partialData = ref(false)

  const selectedVehicle = computed(() =>
    vehicles.value.find((v) => v.vin === selectedVehicleVin.value) || null
  )
  const onlineVehicleCount = computed(() =>
    vehicles.value.filter((v) => v.status === 'ACTIVE').length
  )

  /** 初始化：加载车辆、网关、状态 */
  async function initialize() {
    isLoading.value = true
    error.value = null
    warning.value = null
    partialData.value = false
    try {
      const overview = await fleetService.getFleetOverview()
      vehicles.value = overview.vehicles
      gateways.value = overview.gateways
      fleetStatus.value = overview.status
      partialData.value = overview.partial
      if (overview.partial) {
        warning.value = `PARTIAL_DATA: ${overview.errors.join('; ')}`
      }
    } catch (err) {
      error.value = err as Error
      partialData.value = true
      warning.value = 'PARTIAL_DATA: fleet overview unavailable'
      fleetStatus.value = {
        total_vehicles: vehicles.value.length,
        online_vehicles: vehicles.value.filter((vehicle) => vehicle.status === 'ACTIVE').length,
        offline_vehicles: Math.max(0, vehicles.value.length - vehicles.value.filter((vehicle) => vehicle.status === 'ACTIVE').length),
        total_gateways: gateways.value.length,
        online_gateways: gateways.value.filter((gateway) => gateway.online_status === 'ONLINE').length,
        high_risk_vehicles: vehicles.value.filter((vehicle) => vehicle.risk_level === 'HIGH').length,
        ota_pending: vehicles.value.filter((vehicle) => vehicle.ota_status === 'PENDING').length,
        ota_received: vehicles.value.filter((vehicle) => vehicle.ota_status === 'RECEIVED').length,
        ota_success_rate: vehicles.value.length > 0
          ? Math.round((vehicles.value.filter((vehicle) => vehicle.ota_status === 'INSTALLED' || vehicle.ota_status === 'UP_TO_DATE').length / vehicles.value.length) * 100)
          : 0,
        // SEMANTIC-CONTROL-R1: 数据不可达 → UNKNOWN（不编造 CRITICAL 运营状态）
        status: 'UNKNOWN'
      }
    } finally {
      isLoading.value = false
    }
  }

  /** 刷新实时状态（轮询用） */
  async function refreshLiveStatus() {
    try {
      fleetStatus.value = await fleetService.getLiveStatus()
      error.value = null
    } catch (err) {
      error.value = err as Error
      // SEMANTIC-CONTROL-R1: API 失败 → UNKNOWN（不得沿用旧数据推导健康/严重度）
      if (fleetStatus.value) {
        fleetStatus.value = { ...fleetStatus.value, status: 'UNKNOWN' as const }
      }
    }
  }

  /** 加载拓扑 */
  async function loadTopology() {
    topology.value = await fleetService.getFleetTopology()
  }

  /** 加载 OTA 分发 */
  async function loadOtaDistribution() {
    otaDistribution.value = await fleetService.getOtaDistribution()
  }

  /** 加载安全事件流 */
  async function loadSecurityStream() {
    securityStream.value = await fleetService.getSecurityStream()
  }

  /** 选中车辆 */
  function selectVehicle(vin: string | null) {
    selectedVehicleVin.value = vin
  }

  return {
    vehicles, gateways, fleetStatus, topology, otaDistribution, securityStream,
    selectedVehicleVin, selectedVehicle, onlineVehicleCount, isLoading, error, warning, partialData,
    initialize, refreshLiveStatus, loadTopology, loadOtaDistribution, loadSecurityStream, selectVehicle
  }
})
