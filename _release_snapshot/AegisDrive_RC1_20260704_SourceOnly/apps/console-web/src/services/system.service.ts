/**
 * AegisDrive 3D 数字孪生前端 - 系统服务
 *
 * 封装系统与平台相关 API 调用及综合健康检查编排。
 */
import * as systemApi from '@/api/system'
import type { HealthStatus, DatabaseStatus, StorageStatus } from '@/types/api/system'

/**
 * 获取系统健康状态
 *
 * 返回服务名称、状态、链模式与版本号。
 * @returns 健康状态
 */
export async function getHealth(): Promise<HealthStatus> {
  return systemApi.getHealth()
}

/**
 * 获取数据库状态
 * @returns 数据库状态
 */
export async function getDatabaseStatus(): Promise<DatabaseStatus> {
  return systemApi.getDatabaseStatus()
}

/**
 * 获取对象存储状态
 * @returns 对象存储状态
 */
export async function getStorageStatus(): Promise<StorageStatus> {
  return systemApi.getStorageStatus()
}

/**
 * 获取系统拓扑
 * @returns 系统拓扑信息
 */
export async function getSystemTopology(): Promise<unknown> {
  return systemApi.getSystemTopology()
}

/**
 * 综合健康检查（并行查询）
 *
 * 并行调用服务健康、数据库状态与对象存储状态接口，减少串行等待时间。
 * @returns 服务、数据库与存储的健康状态
 */
export async function getOverallHealth(): Promise<{
  service: HealthStatus
  database: DatabaseStatus
  storage: StorageStatus
}> {
  const [serviceResult, databaseResult, storageResult] = await Promise.allSettled([
    systemApi.getHealth(),
    systemApi.getDatabaseStatus(),
    systemApi.getStorageStatus()
  ])
  const service = serviceResult.status === 'fulfilled'
    ? serviceResult.value
    : { service: 'unknown', status: 'DOWN' as const, chain_mode: 'cloudchain' as const, version: '0.0.0' }
  const database = databaseResult.status === 'fulfilled'
    ? databaseResult.value
    : { status: 'DOWN' as const, engine: 'unknown', host: 'unknown', database: 'unknown', user: 'unknown' }
  const storage = storageResult.status === 'fulfilled'
    ? storageResult.value
    : { status: 'DOWN' as const, backend: 'unknown', bucket: 'unknown' }
  return { service, database, storage }
}
