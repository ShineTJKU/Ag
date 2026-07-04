/**
 * AegisDrive Cloud API v12.11 认证鉴权 API
 *
 * 对应接口文档第 2 章「认证与鉴权」。
 * 涵盖登录登出、当前用户、用户管理、角色与权限等接口。
 * baseURL 已含 `/api/v1`，故路径写 `/auth/...`。
 */
import { request } from './http'
import type { LoginRequest, LoginResponse, User, Role, Permission, UserStatus } from '@/types/api/auth'

/**
 * 用户登录
 *
 * 提交用户名密码，获取 JWT 访问令牌与当前用户信息。
 * - 接口：POST /auth/login
 * - 方法：POST
 * - 权限：公开接口，无需认证
 * @param data - 登录请求体（用户名 + 密码）
 * @returns 登录响应（含 access_token、token_type、user）
 */
export function login(data: LoginRequest): Promise<LoginResponse> {
  return request<LoginResponse>({
    method: 'POST',
    url: '/auth/login',
    data
  })
}

/**
 * 退出登录
 *
 * 注销当前会话，服务端使令牌失效。
 * - 接口：POST /auth/logout
 * - 方法：POST
 * - 权限：需登录
 * @returns 包含提示消息的对象
 */
export function logout(): Promise<{ message: string }> {
  return request<{ message: string }>({
    method: 'POST',
    url: '/auth/logout'
  })
}

/**
 * 获取当前登录用户信息
 *
 * - 接口：GET /auth/me
 * - 方法：GET
 * - 权限：需登录
 * @returns 当前用户信息
 */
export function getCurrentUser(): Promise<User> {
  return request<User>({
    method: 'GET',
    url: '/auth/me'
  })
}

/**
 * 获取用户列表
 *
 * - 接口：GET /auth/users
 * - 方法：GET
 * - 权限：需 user:manage 权限
 * @returns 用户列表
 */
export function getUsers(): Promise<User[]> {
  return request<User[]>({
    method: 'GET',
    url: '/auth/users'
  })
}

/**
 * 创建用户
 *
 * - 接口：POST /auth/users
 * - 方法：POST
 * - 权限：需 user:manage 权限
 * @param data - 创建用户请求体
 * @returns 新建用户信息
 */
export function createUser(data: {
  username: string
  password: string
  display_name?: string
  email?: string
}): Promise<User> {
  return request<User>({
    method: 'POST',
    url: '/auth/users',
    data
  })
}

/**
 * 修改用户状态（启用 / 禁用）
 *
 * - 接口：PATCH /auth/users/{userId}/status
 * - 方法：PATCH
 * - 权限：需 user:manage 权限
 * @param userId - 用户主键 ID
 * @param status - 目标状态：ACTIVE / DISABLED
 * @returns 更新后的用户信息
 */
export function updateUserStatus(userId: number, status: UserStatus): Promise<User> {
  return request<User>({
    method: 'PATCH',
    url: `/auth/users/${userId}/status`,
    data: { status }
  })
}

/**
 * 删除用户
 *
 * - 接口：DELETE /auth/users/{userId}
 * - 方法：DELETE
 * - 权限：需 user:manage 权限
 * @param userId - 用户主键 ID
 * @returns 删除结果消息
 */
export function deleteUser(userId: number): Promise<{ message: string }> {
  return request<{ message: string }>({
    method: 'DELETE',
    url: `/auth/users/${userId}`
  })
}

/**
 * 获取角色列表
 *
 * - 接口：GET /auth/roles
 * - 方法：GET
 * - 权限：需登录
 * @returns 角色列表
 */
export function getRoles(): Promise<Role[]> {
  return request<Role[]>({
    method: 'GET',
    url: '/auth/roles'
  })
}

/**
 * 获取权限列表
 *
 * - 接口：GET /auth/permissions
 * - 方法：GET
 * - 权限：需登录
 * @returns 权限列表
 */
export function getPermissions(): Promise<Permission[]> {
  return request<Permission[]>({
    method: 'GET',
    url: '/auth/permissions'
  })
}
