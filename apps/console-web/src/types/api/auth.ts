/**
 * AegisDrive Cloud API v12.11 认证鉴权类型
 *
 * 对应接口文档第 2 章「认证与鉴权」。
 * 涵盖用户、角色、权限、登录登出等接口的数据结构。
 */

/** 用户状态枚举 */
export type UserStatus = 'ACTIVE' | 'DISABLED'

/** 用户信息 */
export interface User {
  /** 用户主键 ID */
  id: number
  /** 登录用户名 */
  username: string
  /** 显示名称 */
  display_name: string
  /** 邮箱地址，可为 null */
  email: string | null
  /** 手机号，可为 null */
  phone: string | null
  /** 用户状态：ACTIVE / DISABLED */
  status: UserStatus
  /** 最近登录时间，ISO 8601 格式，可为 null */
  last_login_at: string | null
  /** 用户拥有的权限码列表 */
  permissions: string[]
}

/** 角色信息 */
export interface Role {
  /** 角色主键 ID */
  id: number
  /** 角色编码，如 "admin"、"operator" */
  role_code: string
  /** 角色名称，如 "系统管理员" */
  role_name: string
  /** 角色状态 */
  status: UserStatus
}

/** 权限信息 */
export interface Permission {
  /** 权限主键 ID */
  id: number
  /** 权限编码，如 "ota:upload" */
  permission_code: string
  /** 权限作用域描述 */
  scope: string
}

/** 登录请求体 */
export interface LoginRequest {
  /** 用户名 */
  username: string
  /** 密码 */
  password: string
}

/** 登录响应数据 */
export interface LoginResponse {
  /** JWT 访问令牌 */
  access_token: string
  /** 令牌类型，固定为 "bearer" */
  token_type: string
  /** 登录用户信息 */
  user: User
}

/** 创建用户请求体 */
export interface CreateUserRequest {
  /** 用户名 */
  username: string
  /** 密码 */
  password: string
  /** 显示名称（可选） */
  display_name?: string
  /** 邮箱（可选） */
  email?: string
}

/** 修改用户状态请求体 */
export interface UpdateUserStatusRequest {
  /** 目标状态：ACTIVE / DISABLED */
  status: UserStatus
}

/**
 * 权限码常量集合
 *
 * 对应接口文档第 14 章「权限码体系」。
 * 前端可通过 `permissions.includes(PERMISSION_CODES.OTA_UPLOAD)` 进行权限判断。
 */
export const PERMISSION_CODES = {
  /** 用户管理 */
  USER_MANAGE: 'user:manage',
  /** OTA 固件上传 */
  OTA_UPLOAD: 'ota:upload',
  /** OTA 固件发布 */
  OTA_PUBLISH: 'ota:publish',
  /** OTA 链上锚定 */
  OTA_ANCHOR: 'ota:anchor',
  /** OTA 固件撤销/删除 */
  OTA_REVOKE: 'ota:revoke',
  /** 系统管理员（拥有所有权限） */
  SYSTEM_ADMIN: 'system:admin',
} as const

/** 权限码字面量类型 */
export type PermissionCode = (typeof PERMISSION_CODES)[keyof typeof PERMISSION_CODES]
