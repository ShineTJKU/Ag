/**
 * AegisDrive 3D 数字孪生前端 - 认证 Store
 *
 * 管理用户登录态、JWT token、当前用户信息与权限码列表，
 * 提供登录、登出、刷新当前用户、权限校验等能力。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as authService from '@/services/auth.service'
import type { User } from '@/types/api/auth'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('aegisdrive_3d_token'))
  const user = ref<User | null>(null)
  const permissions = ref<string[]>([])
  const isLoading = ref(false)

  const isAuthenticated = computed(() => !!token.value)
  const username = computed(() => user.value?.username || '')
  const displayName = computed(() => user.value?.display_name || '')

  /** 登录 */
  async function login(username: string, password: string) {
    isLoading.value = true
    try {
      const data = await authService.login(username, password)
      token.value = data.access_token
      user.value = data.user
      permissions.value = data.user.permissions || []
    } finally {
      isLoading.value = false
    }
  }

  /** 登出 */
  async function logout() {
    await authService.logout()
    token.value = null
    user.value = null
    permissions.value = []
  }

  /** 获取当前用户（用于刷新页面后恢复状态） */
  async function fetchCurrentUser() {
    if (!token.value) return
    try {
      const currentUser = await authService.getCurrentUser()
      user.value = currentUser
      permissions.value = currentUser.permissions || []
    } catch {
      // token 失效
      await logout()
    }
  }

  /** 检查权限 */
  function hasPermission(code: string): boolean {
    if (permissions.value.includes('system:admin')) return true
    return permissions.value.includes(code)
  }

  return {
    token, user, permissions, isLoading,
    isAuthenticated, username, displayName,
    login, logout, fetchCurrentUser, hasPermission
  }
})
