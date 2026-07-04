/**
 * AegisDrive Cloud API v12.11 系统与平台 API
 *
 * 对应接口文档第 3 章「系统与平台」。
 * 涵盖健康检查、数据库状态、对象存储状态、系统拓扑等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/system/...`、`/database/...`、`/storage/...`。
 */
import { request, requestWithRetry } from './http'
import type { HealthStatus, DatabaseStatus, StorageStatus } from '@/types/api/system'

/**
 * 获取系统健康状态
 *
 * 返回服务名称、状态、链模式与版本号，常用于大屏轮询。
 * - 接口：GET /system/health（另有顶层 /health 路径）
 * - 方法：GET
 * - 权限：公开接口，无需认证
 * @returns 健康状态
 */
export function getHealth(): Promise<HealthStatus> {
  return requestWithRetry<HealthStatus>({
    method: 'GET',
    url: '/system/health'
  })
}

/**
 * 获取数据库状态
 *
 * - 接口：GET /database/status
 * - 方法：GET
 * - 权限：需登录
 * @returns 数据库状态
 */
export function getDatabaseStatus(): Promise<DatabaseStatus> {
  return request<DatabaseStatus>({
    method: 'GET',
    url: '/database/status'
  })
}

/**
 * 获取对象存储状态
 *
 * - 接口：GET /storage/status
 * - 方法：GET
 * - 权限：需登录
 * @returns 对象存储状态
 */
export function getStorageStatus(): Promise<StorageStatus> {
  return request<StorageStatus>({
    method: 'GET',
    url: '/storage/status'
  })
}

/**
 * 获取系统拓扑
 *
 * - 接口：GET /system/topology
 * - 方法：GET
 * - 权限：需登录
 * @returns 系统拓扑信息
 */
export function getSystemTopology(): Promise<unknown> {
  return request<unknown>({
    method: 'GET',
    url: '/system/topology'
  })
}
