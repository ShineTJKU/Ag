import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth.store'

/**
 * 权限判断 hook
 * 基于 auth store 的 permissions
 */
export function usePermission() {
  const authStore = useAuthStore()

  const permissions = computed(() => authStore.permissions)

  /** 是否拥有指定权限 */
  const hasPermission = (code: string): boolean => {
    if (permissions.value.includes('system:admin')) return true
    return permissions.value.includes(code)
  }

  /** 是否拥有任意一个权限 */
  const hasAnyPermission = (codes: string[]): boolean => {
    if (permissions.value.includes('system:admin')) return true
    return codes.some((code) => permissions.value.includes(code))
  }

  /** 是否拥有全部权限 */
  const hasAllPermissions = (codes: string[]): boolean => {
    if (permissions.value.includes('system:admin')) return true
    return codes.every((code) => permissions.value.includes(code))
  }

  /** 是否已登录 */
  const isAuthenticated = computed(() => authStore.isAuthenticated)

  return {
    permissions,
    hasPermission,
    hasAnyPermission,
    hasAllPermissions,
    isAuthenticated
  }
}
