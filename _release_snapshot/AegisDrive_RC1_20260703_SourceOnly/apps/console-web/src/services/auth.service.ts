/**
 * AegisDrive 3D 数字孪生前端 - 认证服务
 *
 * 封装认证鉴权相关 API 调用、权限缓存与用户/角色管理业务编排。
 */
import * as authApi from '@/api/auth'
import type { User, LoginResponse } from '@/types/api/auth'
import { logger } from '@/utils/logger'

/** 权限缓存（内存） */
let cachedPermissions: string[] | null = null

/**
 * 登录
 *
 * 调用登录接口，缓存 token 到 localStorage，并缓存当前用户权限。
 * @param username - 用户名
 * @param password - 密码
 * @returns 登录响应（含 access_token、token_type、user）
 */
export async function login(username: string, password: string): Promise<LoginResponse> {
  const data = await authApi.login({ username, password })
  // 缓存 token
  if (data.access_token) {
    localStorage.setItem('aegisdrive_3d_token', data.access_token)
  }
  cachedPermissions = data.user.permissions || []
  logger.info('AuthService', `User ${username} logged in`)
  return data
}

/**
 * 登出
 *
 * 调用登出接口使服务端令牌失效，无论成功与否都清理本地 token 与权限缓存。
 */
export async function logout(): Promise<void> {
  try {
    await authApi.logout()
  } finally {
    localStorage.removeItem('aegisdrive_3d_token')
    cachedPermissions = null
  }
}

/**
 * 获取当前用户（含权限缓存）
 *
 * 拉取当前登录用户信息，并同步更新内存中的权限缓存。
 * @returns 当前用户信息
 */
export async function getCurrentUser(): Promise<User> {
  const user = await authApi.getCurrentUser()
  cachedPermissions = user.permissions || []
  return user
}

/**
 * 获取缓存的权限列表
 *
 * 返回最近一次登录或获取用户时缓存的权限码列表，未缓存时返回空数组。
 * @returns 权限码列表
 */
export function getCachedPermissions(): string[] {
  return cachedPermissions || []
}

/**
 * 检查是否拥有权限
 *
 * 拥有 `system:admin` 权限码视为超级管理员，直接通过；否则精确匹配指定权限码。
 * @param code - 权限码，如 "ota:upload"
 * @returns 是否拥有该权限
 */
export function hasPermission(code: string): boolean {
  if (!cachedPermissions) return false
  if (cachedPermissions.includes('system:admin')) return true
  return cachedPermissions.includes(code)
}

/**
 * 用户管理
 *
 * 提供用户列表查询、创建用户、修改用户状态等操作。
 */
export const userService = {
  /** 获取用户列表 */
  list: () => authApi.getUsers(),
  /** 创建用户 */
  create: (data: { username: string; password: string; display_name?: string; email?: string }) => authApi.createUser(data),
  /** 修改用户状态（启用 / 禁用） */
  updateStatus: (userId: number, status: 'ACTIVE' | 'DISABLED') => authApi.updateUserStatus(userId, status)
}

/**
 * 角色与权限
 *
 * 提供角色列表与权限列表查询。
 */
export const roleService = {
  /** 获取角色列表 */
  list: () => authApi.getRoles(),
  /** 获取权限列表 */
  permissions: () => authApi.getPermissions()
}
