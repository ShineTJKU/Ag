/** 权限码常量 */
export const PERMISSION_CODES = {
  USER_MANAGE: 'user:manage',
  OTA_UPLOAD: 'ota:upload',
  OTA_PUBLISH: 'ota:publish',
  OTA_ANCHOR: 'ota:anchor',
  OTA_REVOKE: 'ota:revoke',
  SYSTEM_ADMIN: 'system:admin'
} as const

/** 路由所需权限映射 */
export const ROUTE_PERMISSIONS: Record<string, string[]> = {
  '/dashboard': [],
  '/fleet': [],
  '/gateways': [],
  '/ota': [PERMISSION_CODES.OTA_UPLOAD],
  '/ota/releases': [],
  '/ota/upload': [PERMISSION_CODES.OTA_UPLOAD],
  '/ota/publish': [PERMISSION_CODES.OTA_PUBLISH],
  '/ota/anchor': [PERMISSION_CODES.OTA_ANCHOR],
  '/blockchain': [],
  '/besu': [],
  '/governance': [],
  '/evidence': [],
  '/v2x': [],
  '/digital-key': [],
  '/logs': [],
  '/reports': [],
  '/deployment': [],
  '/admin/users': [PERMISSION_CODES.USER_MANAGE]
}

/** 按钮权限映射 */
export const BUTTON_PERMISSIONS = {
  'button:upload': PERMISSION_CODES.OTA_UPLOAD,
  'button:publish': PERMISSION_CODES.OTA_PUBLISH,
  'button:anchor': PERMISSION_CODES.OTA_ANCHOR,
  'button:revoke': PERMISSION_CODES.OTA_REVOKE,
  'button:user:create': PERMISSION_CODES.USER_MANAGE,
  'button:user:disable': PERMISSION_CODES.USER_MANAGE
} as const

/**
 * 检查路由是否需要权限
 */
export function routeRequiresPermission(path: string): boolean {
  const perms = ROUTE_PERMISSIONS[path]
  return Array.isArray(perms) && perms.length > 0
}

/**
 * 获取路由所需权限
 */
export function getRoutePermissions(path: string): string[] {
  return ROUTE_PERMISSIONS[path] || []
}

/**
 * 检查用户权限是否满足路由要求
 */
export function hasRoutePermission(userPermissions: string[], path: string): boolean {
  const required = getRoutePermissions(path)
  if (required.length === 0) return true
  if (userPermissions.includes(PERMISSION_CODES.SYSTEM_ADMIN)) return true
  return required.every((p) => userPermissions.includes(p))
}
