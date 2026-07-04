/**
 * AegisDrive Cloud API v12.11 系统与平台类型
 *
 * 对应接口文档第 3 章「系统与平台」。
 * 涵盖健康检查、数据库状态、对象存储状态等数据结构。
 */
import type { ChainMode } from './chain'

/** 服务状态枚举 */
export type ServiceStatus = 'UP' | 'WARN' | 'DOWN'

/** 健康状态 */
export interface HealthStatus {
  /** 服务名称，如 "cloud-api" */
  service: string
  /** 服务状态：UP / WARN / DOWN */
  status: ServiceStatus
  /** 链模式：cloudchain（单节点 Clique）或 qbft-final（多节点 QBFT 联盟链） */
  chain_mode: ChainMode
  /** 服务版本号，如 "12.11" */
  version: string
}

/** 数据库状态 */
export interface DatabaseStatus {
  /** 数据库状态：UP / WARN / DOWN */
  status: ServiceStatus
  /** 数据库引擎，如 "mysql" */
  engine: string
  /** 主机地址 */
  host: string
  /** 数据库名 */
  database: string
  /** 连接用户 */
  user: string
}

/** 对象存储状态 */
export interface StorageStatus {
  /** 存储状态：UP / WARN / DOWN */
  status: ServiceStatus
  /** 存储后端，如 "minio" */
  backend: string
  /** 存储桶名 */
  bucket: string
}
