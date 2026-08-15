/**
 * AegisDrive Console Web — 接口注册表
 *
 * 所有接口在此统一登记生命周期、归属、Dashboard 使用权限。
 * 前端组件不得到处硬编码 URL，必须引用此注册表。
 *
 * 生命周期: ACTIVE | DEPRECATED | INTERNAL | PLANNED
 *
 * FRONTEND-F1: CPDL /console/* 是产品页面的唯一产品数据入口。
 * 凡 CPDL 已覆盖的产品查询（车辆列表/详情/Activity），页面必须走 /console/*，
 * 不得直连 domain API；未覆盖的 domain 接口仅用于 CPDL 尚不支持的能力。
 */
export type ApiLifecycle = 'ACTIVE' | 'DEPRECATED' | 'INTERNAL' | 'PLANNED'

export type ApiDomain = 'cloud_api' | 'gateway' | 'simulator' | 'evidence' | 'governance' | 'besu' | 'internal'

export interface ApiRegistryEntry {
  id: string
  domain: ApiDomain
  name: string
  method: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH' | 'RPC'
  path: string
  lifecycle: ApiLifecycle
  owner: 'dashboard' | 'vehicle' | 'gateway' | 'ota' | 'digital-key' | 'v2x' | 'evidence' | 'governance' | 'debug' | 'settings' | 'system' | 'logs'
  description: string
  usedByDashboard: boolean
  safeToCallFromUi: boolean
  notes?: string
}

export const API_REGISTRY: ApiRegistryEntry[] = [
  // =============================================================
  // CPDL — /console/* 产品数据入口（FRONTEND-F1）
  // =============================================================
  { id: 'console-vehicles', domain: 'cloud_api', name: '产品车辆列表', method: 'GET', path: '/console/vehicles', lifecycle: 'ACTIVE', owner: 'vehicle', description: 'CPDL 车辆列表（cursor 分页, authority/freshness 标注）', usedByDashboard: false, safeToCallFromUi: true, notes: 'F1 产品数据源；替代 fleet-vehicles 直连' },
  { id: 'console-vehicle-detail', domain: 'cloud_api', name: '产品车辆详情(Vehicle360)', method: 'GET', path: '/console/vehicles/{id}', lifecycle: 'ACTIVE', owner: 'vehicle', description: 'CPDL Vehicle360（identity/binding/governance/ops 块）', usedByDashboard: false, safeToCallFromUi: true, notes: 'identity 无真实映射时 authority=UNKNOWN' },
  { id: 'console-vehicle-activity', domain: 'cloud_api', name: '产品车辆活动', method: 'GET', path: '/console/vehicles/{id}/activity', lifecycle: 'ACTIVE', owner: 'vehicle', description: 'CPDL Activity（operation_id 主轴）', usedByDashboard: false, safeToCallFromUi: true, notes: '禁止改用 trust_events 统一事件源' },
  // =============================================================
  // Cloud API — 系统
  // =============================================================
  { id: 'cloud-health', domain: 'cloud_api', name: '系统健康检查', method: 'GET', path: '/health', lifecycle: 'ACTIVE', owner: 'system', description: 'Cloud API 自检', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'cloud-governance-health', domain: 'cloud_api', name: '治理健康检查', method: 'GET', path: '/health/governance', lifecycle: 'ACTIVE', owner: 'governance', description: '治理服务健康检查', usedByDashboard: false, safeToCallFromUi: true, notes: '治理专用' },
  { id: 'system-health', domain: 'cloud_api', name: '系统健康详情', method: 'GET', path: '/api/v1/system/health', lifecycle: 'ACTIVE', owner: 'system', description: '系统健康状态详情', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'database-status', domain: 'cloud_api', name: '数据库状态', method: 'GET', path: '/api/v1/database/status', lifecycle: 'ACTIVE', owner: 'system', description: 'MySQL 连接状态', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'storage-status', domain: 'cloud_api', name: '存储状态', method: 'GET', path: '/api/v1/storage/status', lifecycle: 'ACTIVE', owner: 'system', description: 'MinIO 存储状态', usedByDashboard: true, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — 区块链
  // =============================================================
  { id: 'chain-status', domain: 'cloud_api', name: '链状态', method: 'GET', path: '/api/v1/chain/status', lifecycle: 'ACTIVE', owner: 'governance', description: '链连接状态摘要', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'chain-contracts', domain: 'cloud_api', name: '合约地址', method: 'GET', path: '/api/v1/chain/contracts', lifecycle: 'ACTIVE', owner: 'governance', description: '已部署合约地址', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'chain-block-latest', domain: 'cloud_api', name: '最新区块', method: 'GET', path: '/api/v1/chain/block/latest', lifecycle: 'ACTIVE', owner: 'governance', description: '最新区块信息', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'chain-tx', domain: 'cloud_api', name: '交易查询', method: 'GET', path: '/api/v1/chain/tx/{txHash}', lifecycle: 'ACTIVE', owner: 'governance', description: '按哈希查询交易', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'chain-peers', domain: 'cloud_api', name: '节点列表', method: 'GET', path: '/api/v1/chain/peers', lifecycle: 'ACTIVE', owner: 'governance', description: '链节点列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'chain-metrics', domain: 'cloud_api', name: '链指标', method: 'GET', path: '/api/v1/chain/metrics/summary', lifecycle: 'ACTIVE', owner: 'governance', description: '链核心指标摘要', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'system-topology', domain: 'cloud_api', name: '系统拓扑', method: 'GET', path: '/api/v1/system/topology', lifecycle: 'ACTIVE', owner: 'system', description: '系统拓扑结构', usedByDashboard: false, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — Besu 节点管理
  // =============================================================
  { id: 'besu-client-version', domain: 'besu', name: 'Besu 客户端版本', method: 'GET', path: '/api/v1/besu/client-version', lifecycle: 'ACTIVE', owner: 'governance', description: 'Besu 节点版本', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-network', domain: 'besu', name: 'Besu 网络信息', method: 'GET', path: '/api/v1/besu/network', lifecycle: 'ACTIVE', owner: 'governance', description: 'Besu 网络配置', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-block-latest', domain: 'besu', name: 'Besu 最新区块', method: 'GET', path: '/api/v1/besu/block/latest', lifecycle: 'ACTIVE', owner: 'governance', description: 'Besu 最新区块信息', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'besu-peers', domain: 'besu', name: 'Besu 节点', method: 'GET', path: '/api/v1/besu/peers', lifecycle: 'ACTIVE', owner: 'governance', description: 'Besu 对等节点', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-validators', domain: 'besu', name: 'Besu 验证者', method: 'GET', path: '/api/v1/besu/validators', lifecycle: 'ACTIVE', owner: 'governance', description: 'QBFT 验证者列表', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'besu-pending-votes', domain: 'besu', name: '待投票', method: 'GET', path: '/api/v1/besu/pending-votes', lifecycle: 'ACTIVE', owner: 'governance', description: '待定投票列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-perm-nodes', domain: 'besu', name: '许可节点', method: 'GET', path: '/api/v1/besu/permissioning/nodes', lifecycle: 'ACTIVE', owner: 'governance', description: '节点许可列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-perm-accounts', domain: 'besu', name: '许可账户', method: 'GET', path: '/api/v1/besu/permissioning/accounts', lifecycle: 'ACTIVE', owner: 'governance', description: '账户许可列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-metrics', domain: 'besu', name: 'Besu 指标', method: 'GET', path: '/api/v1/besu/metrics/summary', lifecycle: 'ACTIVE', owner: 'governance', description: 'Besu 核心指标摘要', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'besu-propose-add-node', domain: 'besu', name: '提议添加节点', method: 'POST', path: '/api/v1/besu/permissioning/nodes/propose-add', lifecycle: 'ACTIVE', owner: 'governance', description: '提议添加许可节点', usedByDashboard: false, safeToCallFromUi: false, notes: '链操作，需确认' },
  { id: 'besu-propose-remove-node', domain: 'besu', name: '提议移除节点', method: 'POST', path: '/api/v1/besu/permissioning/nodes/propose-remove', lifecycle: 'ACTIVE', owner: 'governance', description: '提议移除许可节点', usedByDashboard: false, safeToCallFromUi: false, notes: '链操作，需确认' },

  // =============================================================
  // Cloud API — Gateway 专用
  // =============================================================
  { id: 'ota-manifest', domain: 'cloud_api', name: 'OTA 清单', method: 'GET', path: '/api/v1/ota/releases/{id}/manifest', lifecycle: 'ACTIVE', owner: 'gateway', description: 'OTA 分片清单（Gateway 专用）', usedByDashboard: false, safeToCallFromUi: true, notes: 'Gateway 鉴权' },
  { id: 'ota-chunk', domain: 'cloud_api', name: 'OTA 分块', method: 'GET', path: '/api/v1/ota/releases/{id}/chunks/{index}', lifecycle: 'ACTIVE', owner: 'gateway', description: 'OTA 分块下载（Gateway 专用）', usedByDashboard: false, safeToCallFromUi: true, notes: 'Gateway 鉴权' },
  { id: 'ota-key-grant', domain: 'cloud_api', name: 'OTA Key Grant', method: 'POST', path: '/api/v1/ota/releases/{id}/key-grant', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Key Grant 获取（Gateway 专用）', usedByDashboard: false, safeToCallFromUi: false, notes: 'Gateway 鉴权' },
  { id: 'evidence-event-post', domain: 'cloud_api', name: '证据上报', method: 'POST', path: '/api/v1/evidence/events', lifecycle: 'ACTIVE', owner: 'gateway', description: '证据事件上报（Gateway 专用）', usedByDashboard: false, safeToCallFromUi: false, notes: 'Gateway 鉴权' },
  { id: 'gateway-enroll', domain: 'cloud_api', name: 'Gateway 注册', method: 'POST', path: '/api/v1/gateways/enroll', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Gateway 注册入网', usedByDashboard: false, safeToCallFromUi: false, notes: 'Gateway 鉴权' },
  { id: 'gateway-heartbeat', domain: 'cloud_api', name: 'Gateway 心跳', method: 'POST', path: '/api/v1/gateways/heartbeat', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Gateway 心跳上报', usedByDashboard: false, safeToCallFromUi: false, notes: 'Gateway 鉴权' },
  { id: 'gateway-profile', domain: 'cloud_api', name: 'Gateway Profile', method: 'GET', path: '/api/v1/gateways/{id}/profile', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Gateway Profile 查询', usedByDashboard: false, safeToCallFromUi: true, notes: 'Gateway 鉴权' },

  // =============================================================
  // Cloud API — 认证
  // =============================================================
  { id: 'auth-login', domain: 'cloud_api', name: '登录', method: 'POST', path: '/api/v1/auth/login', lifecycle: 'ACTIVE', owner: 'system', description: '用户登录', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'auth-logout', domain: 'cloud_api', name: '登出', method: 'POST', path: '/api/v1/auth/logout', lifecycle: 'ACTIVE', owner: 'system', description: '用户登出', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'auth-me', domain: 'cloud_api', name: '当前用户', method: 'GET', path: '/api/v1/auth/me', lifecycle: 'ACTIVE', owner: 'system', description: '当前用户信息', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'auth-roles', domain: 'cloud_api', name: '角色列表', method: 'GET', path: '/api/v1/auth/roles', lifecycle: 'ACTIVE', owner: 'settings', description: '角色列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'auth-users', domain: 'cloud_api', name: '用户列表', method: 'GET', path: '/api/v1/auth/users', lifecycle: 'ACTIVE', owner: 'settings', description: '用户列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'auth-user-delete', domain: 'cloud_api', name: '删除用户', method: 'DELETE', path: '/api/v1/auth/users/{id}', lifecycle: 'ACTIVE', owner: 'settings', description: '删除指定用户', usedByDashboard: false, safeToCallFromUi: false, notes: '危险操作，需确认' },
  { id: 'audit-user-operations', domain: 'cloud_api', name: '用户操作审计', method: 'GET', path: '/api/v1/audit/user-operations', lifecycle: 'ACTIVE', owner: 'logs', description: '用户操作审计日志', usedByDashboard: false, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — 车队
  // =============================================================
  { id: 'vehicles-register', domain: 'cloud_api', name: '注册车辆', method: 'POST', path: '/api/v1/vehicles/register', lifecycle: 'ACTIVE', owner: 'vehicle', description: '注册新车辆', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'fleet-vehicles', domain: 'cloud_api', name: '车辆列表(domain)', method: 'GET', path: '/api/v1/fleet/vehicles', lifecycle: 'DEPRECATED', owner: 'vehicle', description: 'domain 全量车辆列表；产品页已迁移到 /console/vehicles（分页）', usedByDashboard: false, safeToCallFromUi: true, notes: 'MIGRATE_TO_CONSOLE: 产品数据源已切 /console/vehicles' },
  { id: 'fleet-gateways', domain: 'cloud_api', name: '网关列表', method: 'GET', path: '/api/v1/fleet/gateways', lifecycle: 'ACTIVE', owner: 'vehicle', description: '网关列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'fleet-topology', domain: 'cloud_api', name: '车队拓扑', method: 'GET', path: '/api/v1/fleet/topology', lifecycle: 'ACTIVE', owner: 'vehicle', description: '车队拓扑结构', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'fleet-live-status', domain: 'cloud_api', name: '实时状态', method: 'GET', path: '/api/v1/fleet/live-status', lifecycle: 'ACTIVE', owner: 'vehicle', description: '车队实时状态', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'fleet-gateway-bindings', domain: 'cloud_api', name: '绑定列表', method: 'GET', path: '/api/v1/fleet/gateway-bindings', lifecycle: 'ACTIVE', owner: 'vehicle', description: '车辆-网关绑定关系', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'fleet-status', domain: 'cloud_api', name: '车队状态', method: 'GET', path: '/api/v1/fleet/status', lifecycle: 'ACTIVE', owner: 'vehicle', description: '车队聚合状态', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'fleet-ota-distribution', domain: 'cloud_api', name: 'OTA 分发', method: 'GET', path: '/api/v1/fleet/ota-distribution', lifecycle: 'ACTIVE', owner: 'ota', description: 'OTA 分发矩阵', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'fleet-security-stream', domain: 'cloud_api', name: '安全事件流', method: 'GET', path: '/api/v1/fleet/security-stream', lifecycle: 'ACTIVE', owner: 'dashboard', description: '安全事件流', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'gateway-runtime', domain: 'cloud_api', name: 'Gateway 运行时', method: 'GET', path: '/api/v1/gateways/{id}/runtime', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Gateway 运行时状态', usedByDashboard: false, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — 运行时
  // =============================================================
  { id: 'runtime-matrix', domain: 'cloud_api', name: '运行时矩阵', method: 'GET', path: '/api/v1/runtime/matrix', lifecycle: 'ACTIVE', owner: 'dashboard', description: '所有服务运行时状态矩阵', usedByDashboard: true, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — V2X
  // =============================================================
  { id: 'v2x-candidates', domain: 'cloud_api', name: 'V2X 候选池', method: 'GET', path: '/api/v1/v2x/candidates', lifecycle: 'ACTIVE', owner: 'v2x', description: 'V2X 信任候选池', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'v2x-candidates-clear', domain: 'cloud_api', name: '清空候选池', method: 'POST', path: '/api/v1/v2x/candidates/clear', lifecycle: 'ACTIVE', owner: 'v2x', description: '清空 V2X 候选池', usedByDashboard: false, safeToCallFromUi: false, notes: '危险操作，需确认' },

  // =============================================================
  // Cloud API — 数字钥匙
  // =============================================================
  { id: 'digital-key-status', domain: 'cloud_api', name: '数字钥匙状态', method: 'GET', path: '/api/v1/digital-key/status', lifecycle: 'ACTIVE', owner: 'digital-key', description: '数字钥匙状态摘要', usedByDashboard: true, safeToCallFromUi: true },

  // =============================================================
  // Cloud API — 部署/报告
  // =============================================================
  { id: 'deployment-status', domain: 'cloud_api', name: '部署状态', method: 'GET', path: '/api/v1/deployment/status', lifecycle: 'INTERNAL', owner: 'debug', description: '部署状态检查', usedByDashboard: false, safeToCallFromUi: true, notes: '开发者工具' },
  { id: 'reports-runs', domain: 'cloud_api', name: '测试运行列表', method: 'GET', path: '/api/v1/reports/runs', lifecycle: 'INTERNAL', owner: 'debug', description: '测试运行列表', usedByDashboard: false, safeToCallFromUi: true, notes: '测试报告' },
  { id: 'reports-latest', domain: 'cloud_api', name: '最新报告', method: 'GET', path: '/api/v1/reports/latest', lifecycle: 'INTERNAL', owner: 'debug', description: '最新测试报告', usedByDashboard: false, safeToCallFromUi: true, notes: '测试报告' },
  { id: 'reports-file', domain: 'cloud_api', name: '报告文件', method: 'GET', path: '/api/v1/reports/files/{name}', lifecycle: 'INTERNAL', owner: 'debug', description: '报告文件下载', usedByDashboard: false, safeToCallFromUi: true, notes: '测试报告' },

  // =============================================================
  // Cloud API — OTA
  // =============================================================
  { id: 'ota-upload', domain: 'cloud_api', name: '上传固件', method: 'POST', path: '/api/v1/ota/releases/upload', lifecycle: 'ACTIVE', owner: 'ota', description: '上传 OTA 固件包', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-releases', domain: 'cloud_api', name: '固件列表', method: 'GET', path: '/api/v1/ota/releases', lifecycle: 'ACTIVE', owner: 'ota', description: 'OTA 固件列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-release-detail', domain: 'cloud_api', name: '固件详情', method: 'GET', path: '/api/v1/ota/releases/{id}', lifecycle: 'ACTIVE', owner: 'ota', description: '固件详情', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-release-chunks', domain: 'cloud_api', name: '分块列表', method: 'GET', path: '/api/v1/ota/releases/{id}/chunks', lifecycle: 'ACTIVE', owner: 'ota', description: '固件分块列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-publish', domain: 'cloud_api', name: '发布固件', method: 'POST', path: '/api/v1/ota/releases/{id}/publish', lifecycle: 'ACTIVE', owner: 'ota', description: '发布固件到车队', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'ota-revoke', domain: 'cloud_api', name: '撤销固件', method: 'POST', path: '/api/v1/ota/releases/{id}/revoke', lifecycle: 'ACTIVE', owner: 'ota', description: '撤销已发布固件', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'ota-anchor', domain: 'cloud_api', name: '锚定固件', method: 'POST', path: '/api/v1/ota/releases/{id}/anchor', lifecycle: 'ACTIVE', owner: 'ota', description: '固件上链锚定', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'ota-delete', domain: 'cloud_api', name: '删除固件', method: 'DELETE', path: '/api/v1/ota/releases/{id}', lifecycle: 'ACTIVE', owner: 'ota', description: '删除固件', usedByDashboard: false, safeToCallFromUi: false, notes: '危险操作' },
  { id: 'ota-access-grants', domain: 'cloud_api', name: '创建访问授权', method: 'POST', path: '/api/v1/ota/access-grants', lifecycle: 'ACTIVE', owner: 'ota', description: '创建 OTA 访问授权', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-campaigns', domain: 'cloud_api', name: '活动列表', method: 'GET', path: '/api/v1/ota/campaigns', lifecycle: 'ACTIVE', owner: 'ota', description: 'OTA 活动列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-campaign-create', domain: 'cloud_api', name: '创建活动', method: 'POST', path: '/api/v1/ota/campaigns', lifecycle: 'ACTIVE', owner: 'ota', description: '创建 OTA 活动', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-campaign-detail', domain: 'cloud_api', name: '活动详情', method: 'GET', path: '/api/v1/ota/campaigns/{id}', lifecycle: 'ACTIVE', owner: 'ota', description: '活动详情', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'ota-campaign-start', domain: 'cloud_api', name: '启动活动', method: 'POST', path: '/api/v1/ota/campaigns/{id}/start', lifecycle: 'ACTIVE', owner: 'ota', description: '启动 OTA 活动', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'ota-tasks', domain: 'cloud_api', name: 'OTA 任务列表', method: 'GET', path: '/api/v1/ota/tasks', lifecycle: 'PLANNED', owner: 'ota', description: 'OTA 安装任务与结果追踪', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },

  // =============================================================
  // Cloud API — 证据
  // =============================================================
  { id: 'evidence-status', domain: 'evidence', name: '证据状态', method: 'GET', path: '/api/v1/evidence/status', lifecycle: 'ACTIVE', owner: 'dashboard', description: '证据状态摘要', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'evidence-events', domain: 'evidence', name: '证据事件列表', method: 'GET', path: '/api/v1/evidence/events', lifecycle: 'ACTIVE', owner: 'evidence', description: '证据事件列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'evidence-event-detail', domain: 'evidence', name: '事件详情', method: 'GET', path: '/api/v1/evidence/events/{eid}', lifecycle: 'ACTIVE', owner: 'evidence', description: '证据事件详情', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'evidence-batches', domain: 'evidence', name: '批次列表', method: 'GET', path: '/api/v1/evidence/batches', lifecycle: 'ACTIVE', owner: 'evidence', description: '证据批次列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'evidence-pending', domain: 'evidence', name: '待锚定', method: 'GET', path: '/api/v1/evidence/pending', lifecycle: 'ACTIVE', owner: 'evidence', description: '待锚定证据列表', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'evidence-verify-chain', domain: 'evidence', name: '验证证据链', method: 'POST', path: '/api/v1/evidence/verify-chain', lifecycle: 'INTERNAL', owner: 'debug', description: '验证证据链完整性', usedByDashboard: false, safeToCallFromUi: false, notes: '调试工具' },
  { id: 'evidence-anchor', domain: 'evidence', name: '锚定证据', method: 'POST', path: '/api/v1/evidence/anchor', lifecycle: 'ACTIVE', owner: 'evidence', description: '单条证据锚定', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'evidence-batch-anchor', domain: 'evidence', name: '批量锚定', method: 'POST', path: '/api/v1/evidence/batch-anchor', lifecycle: 'ACTIVE', owner: 'evidence', description: '批量证据锚定', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'evidence-recover', domain: 'evidence', name: '恢复待锚定', method: 'POST', path: '/api/v1/evidence/recover-pending', lifecycle: 'ACTIVE', owner: 'evidence', description: '恢复待锚定证据', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'evidence-tamper-check', domain: 'evidence', name: '篡改检测', method: 'POST', path: '/api/v1/evidence/tamper-check', lifecycle: 'INTERNAL', owner: 'debug', description: '证据篡改检测', usedByDashboard: false, safeToCallFromUi: false, notes: '调试工具' },

  // =============================================================
  // Cloud API — 治理
  // =============================================================
  { id: 'governance-audit', domain: 'governance', name: '审计日志', method: 'GET', path: '/api/v1/governance/audit', lifecycle: 'ACTIVE', owner: 'governance', description: '治理审计日志', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-entities', domain: 'governance', name: '实体列表', method: 'GET', path: '/api/v1/governance/entities', lifecycle: 'ACTIVE', owner: 'governance', description: '治理实体列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-register-entity', domain: 'governance', name: '注册实体', method: 'POST', path: '/api/v1/governance/entities/register', lifecycle: 'ACTIVE', owner: 'governance', description: '注册治理实体', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'governance-revoke-entity', domain: 'governance', name: '撤销实体', method: 'POST', path: '/api/v1/governance/entities/{id}/revoke', lifecycle: 'ACTIVE', owner: 'governance', description: '撤销治理实体', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'governance-identities', domain: 'governance', name: '身份列表', method: 'GET', path: '/api/v1/governance/identities', lifecycle: 'ACTIVE', owner: 'governance', description: '链上身份列表', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'governance-identity', domain: 'governance', name: '身份详情', method: 'GET', path: '/api/v1/governance/identities/{eid}', lifecycle: 'ACTIVE', owner: 'governance', description: '身份详情', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-trusted-nodes', domain: 'governance', name: '可信节点', method: 'GET', path: '/api/v1/governance/trusted-nodes', lifecycle: 'ACTIVE', owner: 'governance', description: '可信节点列表', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-authorizations', domain: 'governance', name: '授权列表', method: 'GET', path: '/api/v1/governance/authorizations', lifecycle: 'ACTIVE', owner: 'governance', description: '授权列表', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'governance-authorizations-expiring', domain: 'governance', name: '即将过期授权', method: 'GET', path: '/api/v1/governance/authorizations/expiring', lifecycle: 'ACTIVE', owner: 'governance', description: '即将过期授权', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-authorization', domain: 'governance', name: '授权详情', method: 'GET', path: '/api/v1/governance/authorizations/{gid}', lifecycle: 'ACTIVE', owner: 'governance', description: '授权详情', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-revoke-auth', domain: 'governance', name: '撤销授权', method: 'POST', path: '/api/v1/governance/authorizations/{id}/revoke', lifecycle: 'ACTIVE', owner: 'governance', description: '撤销授权', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'governance-revocations', domain: 'governance', name: '撤销列表', method: 'GET', path: '/api/v1/governance/revocations', lifecycle: 'ACTIVE', owner: 'governance', description: '撤销记录列表', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'governance-trust-view', domain: 'governance', name: '信任视图', method: 'GET', path: '/api/v1/governance/trust-view', lifecycle: 'ACTIVE', owner: 'governance', description: '信任关系视图', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'governance-authorize-publisher', domain: 'governance', name: '授权发布者', method: 'POST', path: '/api/v1/governance/publishers/authorize', lifecycle: 'ACTIVE', owner: 'governance', description: '授权固件发布者', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'governance-authorize-vehicle', domain: 'governance', name: '授权车辆', method: 'POST', path: '/api/v1/governance/vehicles/authorize', lifecycle: 'ACTIVE', owner: 'governance', description: '授权车辆', usedByDashboard: false, safeToCallFromUi: false },

  // =============================================================
  // Gateway API
  // =============================================================
  { id: 'gateway-health', domain: 'gateway', name: 'Gateway 健康', method: 'GET', path: '/gateway/health', lifecycle: 'ACTIVE', owner: 'dashboard', description: 'Gateway 健康检查', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'gateway-profile-get', domain: 'gateway', name: 'Gateway Profile', method: 'GET', path: '/gateway/profile', lifecycle: 'ACTIVE', owner: 'dashboard', description: 'Gateway Profile 查询', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'gateway-dk-evaluate', domain: 'gateway', name: 'DK 评估（简化）', method: 'POST', path: '/gateway/digital-key/evaluate', lifecycle: 'INTERNAL', owner: 'debug', description: '数字钥匙简化评估', usedByDashboard: false, safeToCallFromUi: false, notes: 'Simulator 调用' },
  { id: 'gateway-ota-install-simple', domain: 'gateway', name: 'OTA 安装（简化）', method: 'POST', path: '/gateway/ota/install', lifecycle: 'INTERNAL', owner: 'debug', description: 'OTA 简化安装', usedByDashboard: false, safeToCallFromUi: false, notes: 'Simulator 调用' },
  { id: 'gateway-v2x-evaluate-simple', domain: 'gateway', name: 'V2X 评估（简化）', method: 'POST', path: '/gateway/v2x/evaluate', lifecycle: 'INTERNAL', owner: 'debug', description: 'V2X 简化评估', usedByDashboard: false, safeToCallFromUi: false, notes: 'Simulator 调用' },
  { id: 'gateway-ota-verify-install', domain: 'gateway', name: 'OTA 验证安装', method: 'POST', path: '/api/v1/gateway/ota/verify-install', lifecycle: 'ACTIVE', owner: 'gateway', description: 'OTA 验证安装', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-ota-install', domain: 'gateway', name: 'OTA 安装', method: 'POST', path: '/api/v1/gateway/ota/install', lifecycle: 'ACTIVE', owner: 'gateway', description: 'OTA 完整安装流程', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-signals-evaluate', domain: 'gateway', name: '信号评估', method: 'POST', path: '/api/v1/gateway/signals/evaluate', lifecycle: 'ACTIVE', owner: 'gateway', description: '车辆信号评估', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-context-evaluate', domain: 'gateway', name: '上下文评估', method: 'POST', path: '/api/v1/gateway/context/evaluate', lifecycle: 'ACTIVE', owner: 'gateway', description: '运行上下文评估', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-dk-request', domain: 'gateway', name: 'DK 请求', method: 'POST', path: '/api/v1/gateway/digital-key/request', lifecycle: 'ACTIVE', owner: 'gateway', description: '数字钥匙请求处理', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-v2x-evaluate', domain: 'gateway', name: 'V2X 评估', method: 'POST', path: '/api/v1/gateway/v2x/evaluate', lifecycle: 'ACTIVE', owner: 'gateway', description: 'V2X 消息评估', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-evidence-events', domain: 'gateway', name: '证据上报', method: 'POST', path: '/api/v1/gateway/evidence/events', lifecycle: 'ACTIVE', owner: 'gateway', description: '证据事件上报', usedByDashboard: false, safeToCallFromUi: false },
  { id: 'gateway-context-latest', domain: 'gateway', name: '最新上下文', method: 'GET', path: '/api/v1/gateway/context/latest', lifecycle: 'INTERNAL', owner: 'debug', description: '最新运行上下文', usedByDashboard: false, safeToCallFromUi: true },
  { id: 'gateway-risks', domain: 'gateway', name: '风险列表', method: 'GET', path: '/api/v1/gateway/risks', lifecycle: 'ACTIVE', owner: 'gateway', description: 'Gateway 判定与风险列表', usedByDashboard: false, safeToCallFromUi: true },

  // =============================================================
  // Simulator API
  // =============================================================
  { id: 'simulator-health', domain: 'simulator', name: 'Simulator 健康', method: 'GET', path: '/simulator/health', lifecycle: 'ACTIVE', owner: 'dashboard', description: 'Simulator 健康检查', usedByDashboard: true, safeToCallFromUi: true },
  { id: 'simulator-state', domain: 'simulator', name: '完整状态', method: 'GET', path: '/simulator/state', lifecycle: 'ACTIVE', owner: 'vehicle', description: '完整模拟状态（含单车 telemetry）', usedByDashboard: false, safeToCallFromUi: true, notes: 'Qt Cockpit 专用' },
  { id: 'simulator-signals', domain: 'simulator', name: '写入信号', method: 'POST', path: '/simulator/signals', lifecycle: 'ACTIVE', owner: 'debug', description: '写入车辆信号', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-dk-request', domain: 'simulator', name: 'DK 请求', method: 'POST', path: '/simulator/digital-key/request', lifecycle: 'ACTIVE', owner: 'debug', description: '发起 DK 请求', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-ota-install', domain: 'simulator', name: 'OTA 安装', method: 'POST', path: '/simulator/ota/install', lifecycle: 'ACTIVE', owner: 'debug', description: '发起 OTA 安装', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-ota-rollback', domain: 'simulator', name: 'OTA 回滚', method: 'POST', path: '/simulator/ota/rollback', lifecycle: 'ACTIVE', owner: 'debug', description: 'OTA 回滚', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-v2x-message', domain: 'simulator', name: 'V2X 消息', method: 'POST', path: '/simulator/v2x/message', lifecycle: 'ACTIVE', owner: 'debug', description: '发送 V2X 消息', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-events', domain: 'simulator', name: '事件列表', method: 'GET', path: '/simulator/events', lifecycle: 'ACTIVE', owner: 'vehicle', description: '模拟事件列表', usedByDashboard: false, safeToCallFromUi: true, notes: 'Qt Cockpit/调试用' },
  { id: 'simulator-scenarios', domain: 'simulator', name: '应用场景', method: 'POST', path: '/simulator/scenarios/apply', lifecycle: 'ACTIVE', owner: 'debug', description: '应用测试场景', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-cockpit-state', domain: 'simulator', name: '座舱状态', method: 'GET', path: '/simulator/cockpit/state', lifecycle: 'ACTIVE', owner: 'vehicle', description: '座舱状态（含车速/电量/档位/车门/刹车/方向盘，单车 telemetry）', usedByDashboard: false, safeToCallFromUi: true, notes: '⚠️ 仅 Qt Cockpit/单车详情使用，Dashboard 禁止轮询' },
  { id: 'simulator-events-clear', domain: 'simulator', name: '清空事件', method: 'POST', path: '/simulator/events/clear', lifecycle: 'ACTIVE', owner: 'debug', description: '清空事件列表', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'simulator-reset', domain: 'simulator', name: '重置状态', method: 'POST', path: '/simulator/state/reset', lifecycle: 'ACTIVE', owner: 'debug', description: '重置 Simulator 状态', usedByDashboard: false, safeToCallFromUi: false, notes: 'Test Console 专用' },
  { id: 'digital-key-grants', domain: 'cloud_api', name: '数字钥匙授权列表', method: 'GET', path: '/api/v1/digital-key/grants', lifecycle: 'PLANNED', owner: 'digital-key', description: '数字钥匙 grants 专用列表', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },
  { id: 'digital-key-requests', domain: 'cloud_api', name: '数字钥匙请求列表', method: 'GET', path: '/api/v1/digital-key/requests', lifecycle: 'PLANNED', owner: 'digital-key', description: '数字钥匙访问请求', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },
  { id: 'digital-key-decisions', domain: 'cloud_api', name: '数字钥匙判定列表', method: 'GET', path: '/api/v1/digital-key/decisions', lifecycle: 'PLANNED', owner: 'digital-key', description: '数字钥匙访问判定', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },
  { id: 'v2x-events', domain: 'cloud_api', name: 'V2X 事件列表', method: 'GET', path: '/api/v1/v2x/events', lifecycle: 'PLANNED', owner: 'v2x', description: 'V2X 事件明细', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },
  { id: 'v2x-decisions', domain: 'cloud_api', name: 'V2X 判定列表', method: 'GET', path: '/api/v1/v2x/decisions', lifecycle: 'PLANNED', owner: 'v2x', description: 'V2X 判定结果', usedByDashboard: false, safeToCallFromUi: true, notes: '接口未实现，页面需显示 PLANNED' },
  { id: 'logs-api-errors', domain: 'internal', name: '接口错误日志', method: 'GET', path: '/api/v1/logs/api-errors', lifecycle: 'PLANNED', owner: 'logs', description: '服务端接口错误日志', usedByDashboard: false, safeToCallFromUi: true, notes: '当前前端仅展示 FRONTEND_RUNTIME 本地错误采集' },
]

/** 按 domain 分组 */
export function getApisByDomain(): Record<ApiDomain, ApiRegistryEntry[]> {
  const grouped: Record<string, ApiRegistryEntry[]> = {}
  for (const entry of API_REGISTRY) {
    if (!grouped[entry.domain]) grouped[entry.domain] = []
    grouped[entry.domain].push(entry)
  }
  return grouped as Record<ApiDomain, ApiRegistryEntry[]>
}

/** 按 lifecycle 筛选 */
export function getApisByLifecycle(lifecycle: ApiLifecycle): ApiRegistryEntry[] {
  return API_REGISTRY.filter(e => e.lifecycle === lifecycle)
}

/** Dashboard 使用的接口 */
export function getDashboardApis(): ApiRegistryEntry[] {
  return API_REGISTRY.filter(e => e.usedByDashboard)
}
