<template>
  <DashboardLayout>
    <template #left>
      <div class="logs-page__left">
        <div class="logs-topbar">
          <button
            class="nav-btn"
            @click="router.push('/dashboard')"
          >
            <span class="nav-btn__arrow">‹</span>
            <span>返回总览</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="loading"
            @click="refresh"
          >
            <span :class="['refresh-btn__icon', { 'is-spinning': loading }]">↻</span>
            <span>{{ loading ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <PanelCard
          title="日志与审计中心"
          :extra="loading ? '加载中' : '真实数据'"
        >
          <div class="hero-copy">
            <h2>8 类日志统一归档</h2>
            <p>安全事件、Gateway 判定、Evidence 锚定、治理审计、用户操作、运行状态与接口错误统一归档。</p>
          </div>
          <div class="stat-grid">
            <div class="stat-card">
              <span class="stat-card__label">当前 Tab</span>
              <strong class="stat-card__value">{{ activeTabLabel }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">匹配条数</span>
              <strong class="stat-card__value">{{ filteredRows.length }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">总条数</span>
              <strong class="stat-card__value">{{ activeRows.length }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">最新时间</span>
              <strong class="stat-card__value stat-card__value--mono">{{ latestTimestampLabel }}</strong>
            </div>
          </div>
        </PanelCard>

        <PanelCard title="统一筛选">
          <div class="filter-group">
            <label class="field-label">关键词</label>
            <input
              v-model="keyword"
              class="filter-input"
              placeholder="事件、路径、原因码、主体..."
            >
          </div>
          <div class="filter-group">
            <label class="field-label">业务域</label>
            <select
              v-model="domainFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option
                v-for="value in domainOptions"
                :key="value"
                :value="value"
              >
                {{ value }}
              </option>
            </select>
          </div>
          <div class="filter-group">
            <label class="field-label">状态</label>
            <select
              v-model="statusFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option
                v-for="value in statusOptions"
                :key="value"
                :value="value"
              >
                {{ value }}
              </option>
            </select>
          </div>
          <div class="filter-group">
            <label class="field-label">风险等级</label>
            <select
              v-model="riskFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option
                v-for="value in riskOptions"
                :key="value"
                :value="value"
              >
                {{ value }}
              </option>
            </select>
          </div>
          <div class="filter-group">
            <label class="field-label">vehicle_id</label>
            <input
              v-model="vehicleFilter"
              class="filter-input"
              placeholder="VEHICLE_001"
            >
          </div>
          <div class="filter-group">
            <label class="field-label">gateway_id</label>
            <input
              v-model="gatewayFilter"
              class="filter-input"
              placeholder="GATEWAY_001"
            >
          </div>
          <div class="filter-group">
            <label class="field-label">evidence_id</label>
            <input
              v-model="evidenceFilter"
              class="filter-input"
              placeholder="evd-..."
            >
          </div>
          <div class="filter-group">
            <label class="field-label">reason_code</label>
            <input
              v-model="reasonCodeFilter"
              class="filter-input"
              placeholder="POLICY_DENIED"
            >
          </div>
          <div class="filter-actions">
            <button
              class="secondary-btn"
              @click="resetFilters"
            >
              重置
            </button>
          </div>
        </PanelCard>

        <PanelCard title="来源说明">
          <div class="source-copy">
            <p>{{ activeTabSource }}</p>
            <p v-if="activeTab === 'api-errors'">
              当前为前端本地 runtime 采集，`source = FRONTEND_RUNTIME`，并非服务端 stdout。
            </p>
            <p
              v-if="partialLoadWarning"
              class="warning-text"
            >
              {{ partialLoadWarning }}
            </p>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="logs-page__center">
        <div class="tabs-row">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            class="tab-btn"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            <span>{{ tab.label }}</span>
            <span class="tab-btn__badge">{{ tab.count }}</span>
          </button>
        </div>

        <PanelCard
          :title="activeTabLabel"
          :extra="`${filteredRows.length} / ${activeRows.length}`"
        >
          <div
            v-if="loadError"
            class="error-banner"
          >
            <span>{{ loadError }}</span>
          </div>

          <div class="row-table">
            <div class="row-table__head">
              <span class="col-time">时间</span>
              <span class="col-type">名称</span>
              <span class="col-domain">业务域</span>
              <span class="col-status">状态</span>
              <span class="col-risk">风险</span>
              <span class="col-target">对象</span>
              <span class="col-reason">原因</span>
              <span class="col-source">来源</span>
            </div>
            <button
              v-for="row in filteredRows"
              :key="row.id"
              class="row-table__item"
              :class="{ 'is-selected': selectedRow?.id === row.id }"
              @click="selectedRow = row"
            >
              <span class="col-time">{{ formatTime(row.timestamp) || '--' }}</span>
              <span
                class="col-type"
                :title="row.title"
              >{{ row.title }}</span>
              <span class="col-domain">{{ row.domain || '--' }}</span>
              <span class="col-status"><span
                class="pill"
                :class="statusTone(row.status)"
              >{{ row.status || '--' }}</span></span>
              <span class="col-risk"><span
                class="pill"
                :class="riskTone(row.riskLevel)"
              >{{ row.riskLevel || '--' }}</span></span>
              <span
                class="col-target"
                :title="targetLabel(row)"
              >{{ targetLabel(row) }}</span>
              <span
                class="col-reason"
                :title="row.reasonCode || ''"
              >{{ row.reasonCode || '--' }}</span>
              <span
                class="col-source"
                :title="row.source"
              >{{ row.source }}</span>
            </button>
            <div
              v-if="!filteredRows.length"
              class="empty-state"
            >
              <span>{{ loading ? '正在载入日志...' : '当前筛选下暂无记录' }}</span>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="logs-page__right">
        <PanelCard
          title="详情抽屉"
          :extra="selectedRow ? selectedRow.source : '未选中'"
        >
          <div
            v-if="selectedRow"
            class="detail-list"
          >
            <div class="detail-row">
              <span>时间</span><strong>{{ formatTime(selectedRow.timestamp) || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>名称</span><strong>{{ selectedRow.title }}</strong>
            </div>
            <div class="detail-row">
              <span>分类</span><strong>{{ selectedRow.category }}</strong>
            </div>
            <div class="detail-row">
              <span>状态</span><strong>{{ selectedRow.status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>风险等级</span><strong>{{ selectedRow.riskLevel || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>业务域</span><strong>{{ selectedRow.domain || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>vehicle_id</span><strong class="mono">{{ selectedRow.vehicleId || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_id</span><strong class="mono">{{ selectedRow.gatewayId || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>evidence_id</span><strong class="mono">{{ selectedRow.evidenceId || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>tx_hash</span><strong class="mono">{{ selectedRow.txHash || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>block_number</span><strong class="mono">{{ selectedRow.blockNumber ?? '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>reason_code</span><strong>{{ selectedRow.reasonCode || '--' }}</strong>
            </div>
            <div class="detail-json">
              {{ formatPayload(selectedRow.data) }}
            </div>
          </div>
          <div
            v-else
            class="empty-state empty-state--right"
          >
            <span>点击中间表格的一行查看完整上下文。</span>
          </div>
        </PanelCard>

        <PanelCard title="日志承载现状">
          <div class="coverage-list">
            <div class="coverage-item">
              <span>安全事件</span><strong>已有真实页面</strong>
            </div>
            <div class="coverage-item">
              <span>Gateway 判定</span><strong>{{ gatewayRows.length ? '已接真实接口' : '接口为空' }}</strong>
            </div>
            <div class="coverage-item">
              <span>Evidence / Anchor</span><strong>已接 events / batches / pending</strong>
            </div>
            <div class="coverage-item">
              <span>链上治理</span><strong>已接 governance/audit</strong>
            </div>
            <div class="coverage-item">
              <span>用户操作</span><strong>已接 audit/user-operations</strong>
            </div>
            <div class="coverage-item">
              <span>系统运行</span><strong>已接 runtime / direct health</strong>
            </div>
            <div class="coverage-item">
              <span>接口错误</span><strong>前端本地 runtime</strong>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import * as fleetApi from '@/api/fleet'
import * as evidenceApi from '@/api/evidence'
import * as governanceApi from '@/api/governance'
import * as auditApi from '@/api/audit'
import * as runtimeApi from '@/api/runtime'
import * as dashboardApi from '@/api/dashboard.api'
import * as gatewayApi from '@/api/gateway'
import { useApiErrorLogStore } from '@/stores/apiErrorLog.store'
import { formatTime } from '@/utils/format'

type LogsTabKey =
  | 'security'
  | 'gateway'
  | 'evidence'
  | 'governance'
  | 'user-ops'
  | 'system'
  | 'api-errors'

interface LogRow {
  id: string
  title: string
  category: string
  status: string
  timestamp: string
  source: string
  domain?: string
  riskLevel?: string
  vehicleId?: string
  gatewayId?: string
  evidenceId?: string
  txHash?: string | null
  blockNumber?: number | null
  reasonCode?: string
  data: Record<string, unknown>
}

const router = useRouter()
const apiErrorLogStore = useApiErrorLogStore()

const loading = ref(false)
const loadError = ref<string | null>(null)
const partialLoadWarning = ref<string | null>(null)
const activeTab = ref<LogsTabKey>('security')
const selectedRow = ref<LogRow | null>(null)

const keyword = ref('')
const domainFilter = ref('ALL')
const statusFilter = ref('ALL')
const riskFilter = ref('ALL')
const vehicleFilter = ref('')
const gatewayFilter = ref('')
const evidenceFilter = ref('')
const reasonCodeFilter = ref('')

const securityRows = ref<LogRow[]>([])
const gatewayRows = ref<LogRow[]>([])
const evidenceRows = ref<LogRow[]>([])
const governanceRows = ref<LogRow[]>([])
const userOperationRows = ref<LogRow[]>([])
const systemRows = ref<LogRow[]>([])
const tabs = computed(() => [
  { key: 'security' as const, label: '安全事件', count: securityRows.value.length },
  { key: 'gateway' as const, label: 'Gateway 判定', count: gatewayRows.value.length },
  { key: 'evidence' as const, label: 'Evidence / Anchor', count: evidenceRows.value.length },
  { key: 'governance' as const, label: '链上治理', count: governanceRows.value.length },
  { key: 'user-ops' as const, label: '用户操作', count: userOperationRows.value.length },
  { key: 'system' as const, label: '系统运行', count: systemRows.value.length },
  { key: 'api-errors' as const, label: '接口错误', count: apiErrorLogStore.entries.length }
])

const activeRows = computed<LogRow[]>(() => {
  switch (activeTab.value) {
    case 'security': return securityRows.value
    case 'gateway': return gatewayRows.value
    case 'evidence': return evidenceRows.value
    case 'governance': return governanceRows.value
    case 'user-ops': return userOperationRows.value
    case 'system': return systemRows.value
    case 'api-errors':
      return apiErrorLogStore.entries.map((entry) => ({
        id: entry.id,
        title: entry.code,
        category: entry.category,
        status: entry.status ? String(entry.status) : entry.category,
        timestamp: entry.timestamp,
        source: entry.source,
        domain: 'API',
        reasonCode: entry.code,
        data: {
          path: entry.path,
          method: entry.method,
          page: entry.page,
          message: entry.message,
          request_id: entry.requestId ?? null
        }
      }))
  }
})

const filteredRows = computed(() => activeRows.value.filter((row) => {
  if (domainFilter.value !== 'ALL' && row.domain !== domainFilter.value) return false
  if (statusFilter.value !== 'ALL' && row.status !== statusFilter.value) return false
  if (riskFilter.value !== 'ALL' && row.riskLevel !== riskFilter.value) return false
  if (vehicleFilter.value.trim() && !String(row.vehicleId || '').toLowerCase().includes(vehicleFilter.value.trim().toLowerCase())) return false
  if (gatewayFilter.value.trim() && !String(row.gatewayId || '').toLowerCase().includes(gatewayFilter.value.trim().toLowerCase())) return false
  if (evidenceFilter.value.trim() && !String(row.evidenceId || '').toLowerCase().includes(evidenceFilter.value.trim().toLowerCase())) return false
  if (reasonCodeFilter.value.trim() && !String(row.reasonCode || '').toLowerCase().includes(reasonCodeFilter.value.trim().toLowerCase())) return false
  if (keyword.value.trim()) {
    const haystack = JSON.stringify(row).toLowerCase()
    if (!haystack.includes(keyword.value.trim().toLowerCase())) return false
  }
  return true
}))

const domainOptions = computed(() => [...new Set(activeRows.value.map((row) => row.domain).filter((value): value is string => Boolean(value)))])
const statusOptions = computed(() => [...new Set(activeRows.value.map((row) => row.status).filter(Boolean))])
const riskOptions = computed(() => [...new Set(activeRows.value.map((row) => row.riskLevel).filter((value): value is string => Boolean(value)))])
const activeTabLabel = computed(() => tabs.value.find((tab) => tab.key === activeTab.value)?.label ?? '')
const latestTimestampLabel = computed(() => formatTime(activeRows.value[0]?.timestamp || '') || '--')
const activeTabSource = computed(() => {
  switch (activeTab.value) {
    case 'security': return '来源：/api/v1/fleet/security-stream + /api/v1/evidence/events'
    case 'gateway': return '来源：/api/v1/gateway/risks'
    case 'evidence': return '来源：/api/v1/evidence/events + /api/v1/evidence/batches + /api/v1/evidence/pending'
    case 'governance': return '来源：/api/v1/governance/audit'
    case 'user-ops': return '来源：/api/v1/audit/user-operations'
    case 'system': return '来源：/api/v1/runtime/matrix + direct gateway/simulator health'
    case 'api-errors': return '来源：apps/console-web/src/api/http.ts 统一拦截器'
  }
})

function recordOf(value: unknown): Record<string, unknown> {
  return typeof value === 'object' && value !== null ? value as Record<string, unknown> : {}
}

function truncate(value: string | null | undefined, length = 18): string {
  if (!value) return '--'
  if (value.length <= length) return value
  return `${value.slice(0, length)}...`
}

function targetLabel(row: LogRow): string {
  return [row.vehicleId, row.gatewayId, row.evidenceId].filter(Boolean).join(' / ') || '--'
}

function statusTone(value?: string): string {
  const normalized = (value || '').toUpperCase()
  if (normalized.includes('FAIL') || normalized.includes('ERROR') || normalized.includes('DENY') || normalized.includes('REJECT')) return 'is-danger'
  if (normalized.includes('PENDING') || normalized.includes('WARN') || normalized.includes('PARTIAL')) return 'is-warn'
  if (normalized.includes('OK') || normalized.includes('PASS') || normalized.includes('ALLOW') || normalized.includes('ACTIVE') || normalized.includes('ANCHORED')) return 'is-ok'
  return 'is-neutral'
}

function riskTone(value?: string): string {
  const normalized = (value || '').toUpperCase()
  if (normalized === 'HIGH' || normalized === 'CRITICAL') return 'is-danger'
  if (normalized === 'MEDIUM' || normalized === 'WARN') return 'is-warn'
  if (normalized === 'LOW') return 'is-ok'
  return 'is-neutral'
}

function formatPayload(data: Record<string, unknown>): string {
  return JSON.stringify(data, null, 2)
}

function resetFilters(): void {
  keyword.value = ''
  domainFilter.value = 'ALL'
  statusFilter.value = 'ALL'
  riskFilter.value = 'ALL'
  vehicleFilter.value = ''
  gatewayFilter.value = ''
  evidenceFilter.value = ''
  reasonCodeFilter.value = ''
}

async function refresh(): Promise<void> {
  loading.value = true
  loadError.value = null
  partialLoadWarning.value = null
  const warnings: string[] = []
  try {
    const [
      securityResult,
      evidenceEventsResult,
      evidenceBatchesResult,
      pendingEvidenceResult,
      governanceResult,
      userOpsResult,
      runtimeResult,
      gatewayRisksResult,
      gatewayHealthResult,
      gatewayProfileResult,
      simulatorHealthResult,
      chainStatusResult
    ] = await Promise.allSettled([
      fleetApi.getSecurityStream(),
      evidenceApi.getEvidenceEvents(),
      evidenceApi.getEvidenceBatches(),
      evidenceApi.getPendingEvidence(),
      governanceApi.getAuditLogs(),
      auditApi.getUserOperationAuditLogs(),
      runtimeApi.getRuntimeMatrix(),
      gatewayApi.getGatewayRisks(100),
      gatewayApi.getGatewayDirectHealth(),
      gatewayApi.getGatewayDirectProfile(),
      dashboardApi.getSimulatorHealth(),
      dashboardApi.getChainStatus()
    ])

    securityRows.value = securityResult.status === 'fulfilled'
      ? securityResult.value.map((event, index) => ({
        id: `security-${index}-${event.timestamp}`,
        title: event.event_type,
        category: event.event_type,
        status: event.result,
        timestamp: event.timestamp,
        source: 'FLEET_SECURITY_STREAM',
        domain: inferDomain(event.event_type),
        riskLevel: event.risk_level,
        vehicleId: event.vehicle_id,
        gatewayId: event.gateway_id,
        reasonCode: inferReasonCode(event.event_type, event.result),
        data: recordOf(event)
      }))
      : (warnings.push('安全事件流加载失败'), [])

    evidenceRows.value = []
    if (evidenceEventsResult.status === 'fulfilled') {
      evidenceRows.value.push(...evidenceEventsResult.value.map((event, index) => ({
        id: `evidence-event-${index}-${event.evidence_id}`,
        title: event.event_type,
        category: event.action,
        status: event.anchor_status,
        timestamp: event.created_at,
        source: 'EVIDENCE_EVENTS',
        domain: event.module || 'Evidence',
        evidenceId: event.evidence_id,
        reasonCode: event.result,
        data: recordOf(event)
      })))
    } else {
      warnings.push('Evidence events 加载失败')
    }
    if (pendingEvidenceResult.status === 'fulfilled') {
      evidenceRows.value.push(...pendingEvidenceResult.value.map((event, index) => ({
        id: `evidence-pending-${index}-${event.evidence_id}`,
        title: `Pending ${event.event_type}`,
        category: 'receipt_pending',
        status: event.anchor_status,
        timestamp: event.created_at,
        source: 'EVIDENCE_PENDING',
        domain: event.module || 'Evidence',
        evidenceId: event.evidence_id,
        reasonCode: event.result,
        data: recordOf(event)
      })))
    } else {
      warnings.push('Pending evidence 加载失败')
    }
    if (evidenceBatchesResult.status === 'fulfilled') {
      evidenceRows.value.push(...evidenceBatchesResult.value.map((batch, index) => ({
        id: `evidence-batch-${index}-${batch.batch_id}`,
        title: `Batch ${truncate(batch.batch_id, 12)}`,
        category: 'batch_created',
        status: batch.status,
        timestamp: batch.created_at,
        source: 'EVIDENCE_BATCHES',
        domain: 'Evidence',
        txHash: batch.tx_hash,
        blockNumber: batch.block_number,
        reasonCode: batch.status,
        data: recordOf(batch)
      })))
    } else {
      warnings.push('Evidence batches 加载失败')
    }

    governanceRows.value = governanceResult.status === 'fulfilled'
      ? governanceResult.value.map((item, index) => {
        const record = recordOf(item)
        return {
          id: `governance-${index}-${String(record.id ?? index)}`,
          title: String(record.action ?? 'governance_update'),
          category: String(record.target_type ?? 'governance'),
          status: String(record.status ?? '--'),
          timestamp: String(record.created_at ?? ''),
          source: 'GOVERNANCE_AUDIT',
          domain: 'Governance',
          reasonCode: String(record.reason ?? ''),
          txHash: typeof record.tx_hash === 'string' ? record.tx_hash : null,
          blockNumber: typeof record.block_number === 'number' ? record.block_number : null,
          data: record
        }
      })
      : (warnings.push('治理审计加载失败'), [])

    userOperationRows.value = userOpsResult.status === 'fulfilled'
      ? userOpsResult.value.map((item) => ({
        id: `user-op-${item.id}`,
        title: item.action,
        category: 'user_operation',
        status: item.status,
        timestamp: item.created_at,
        source: 'USER_OPERATION_AUDIT',
        domain: 'User',
        reasonCode: item.reason ?? '',
        data: recordOf(item)
      }))
      : (warnings.push('用户操作审计加载失败'), [])

    gatewayRows.value = gatewayRisksResult.status === 'fulfilled'
      ? gatewayRisksResult.value.map((risk) => ({
        id: risk.risk_id,
        title: risk.risk_type || risk.reason_code,
        category: 'gateway_decision',
        status: risk.anchor_status,
        timestamp: risk.timestamp,
        source: 'GATEWAY_RISKS',
        domain: risk.domain,
        riskLevel: risk.risk_level,
        vehicleId: risk.vehicle_id,
        gatewayId: risk.gateway_id,
        evidenceId: risk.evidence_id,
        reasonCode: risk.reason_code,
        data: recordOf(risk)
      }))
      : (warnings.push('Gateway 风险日志加载失败'), [])

    systemRows.value = []
    if (runtimeResult.status === 'fulfilled') {
      systemRows.value.push(...runtimeResult.value.services.map((service, index) => ({
        id: `runtime-${index}-${service.name}`,
        title: service.name,
        category: 'service_runtime',
        status: service.status,
        timestamp: runtimeResult.value.checked_at,
        source: 'RUNTIME_MATRIX',
        domain: service.kind,
        riskLevel: service.critical ? 'HIGH' : 'LOW',
        reasonCode: service.error || '',
        data: recordOf(service)
      })))
    } else {
      warnings.push('运行时矩阵加载失败')
    }
    if (gatewayHealthResult.status === 'fulfilled' && gatewayHealthResult.value) {
      systemRows.value.push({
        id: 'gateway-health-direct',
        title: 'Gateway health',
        category: 'service_health',
        status: String(gatewayHealthResult.value.status ?? 'UNKNOWN'),
        timestamp: new Date().toISOString(),
        source: 'GATEWAY_DIRECT',
        domain: 'Gateway',
        gatewayId: typeof gatewayHealthResult.value.binding_status === 'string' ? gatewayHealthResult.value.binding_status : undefined,
        data: recordOf(gatewayHealthResult.value)
      })
    } else {
      warnings.push('Gateway health 加载失败')
    }
    if (gatewayProfileResult.status === 'fulfilled' && gatewayProfileResult.value) {
      const profile = gatewayProfileResult.value
      systemRows.value.push({
        id: 'gateway-profile-direct',
        title: 'Gateway profile',
        category: 'profile_source',
        status: String(profile.binding_status ?? 'UNKNOWN'),
        timestamp: new Date().toISOString(),
        source: 'GATEWAY_PROFILE',
        domain: 'Gateway',
        vehicleId: typeof profile.vehicle_id === 'string' ? profile.vehicle_id : undefined,
        gatewayId: typeof profile.gateway_id === 'string' ? profile.gateway_id : undefined,
        reasonCode: typeof profile.profile_source === 'string' ? profile.profile_source : '',
        data: recordOf(profile)
      })
    } else {
      warnings.push('Gateway profile 加载失败')
    }
    if (simulatorHealthResult.status === 'fulfilled') {
      systemRows.value.push({
        id: 'simulator-health',
        title: 'Simulator health',
        category: 'service_health',
        status: simulatorHealthResult.value.healthy ? 'healthy' : 'offline',
        timestamp: new Date().toISOString(),
        source: 'SIMULATOR_HEALTH',
        domain: 'Simulator',
        data: recordOf(simulatorHealthResult.value)
      })
    } else {
      warnings.push('Simulator health 加载失败')
    }
    if (chainStatusResult.status === 'fulfilled') {
      systemRows.value.push({
        id: 'chain-status',
        title: 'Chain status',
        category: 'service_health',
        status: chainStatusResult.value.connected ? 'connected' : 'disconnected',
        timestamp: new Date().toISOString(),
        source: 'CHAIN_STATUS',
        domain: 'Chain',
        reasonCode: `${chainStatusResult.value.mode}/${chainStatusResult.value.consensus}`,
        data: recordOf(chainStatusResult.value)
      })
    } else {
      warnings.push('链状态加载失败')
    }

    partialLoadWarning.value = warnings.length ? `部分数据未完成加载：${warnings.join('；')}` : null
    if (!selectedRow.value) {
      selectedRow.value = filteredRows.value[0] ?? null
    }
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : String(error)
  } finally {
    loading.value = false
  }
}

function inferDomain(eventType: string): string {
  const source = eventType.toUpperCase()
  if (source.includes('OTA')) return 'OTA'
  if (source.includes('DIGITAL') || source.includes('KEY')) return 'Digital Key'
  if (source.includes('V2X')) return 'V2X'
  if (source.includes('SIGNAL')) return 'Signal'
  return 'Security'
}

function inferReasonCode(eventType: string, result: string): string {
  const combined = `${eventType} ${result}`.toUpperCase()
  if (combined.includes('DENY')) return 'POLICY_DENIED'
  if (combined.includes('REJECT')) return 'REJECTED'
  if (combined.includes('FAIL')) return 'FAILED'
  if (combined.includes('PASS')) return 'PASSED'
  return eventType.toUpperCase()
}

onMounted(() => {
  void refresh()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.logs-page__left, .logs-page__center, .logs-page__right {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  @include custom-scrollbar;
}

.logs-topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.nav-btn, .refresh-btn, .secondary-btn, .tab-btn {
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $text-secondary;
  cursor: pointer;
  transition: $transition-base;
}

.nav-btn, .refresh-btn, .secondary-btn {
  padding: $spacing-xs $spacing-md;
}

.nav-btn__arrow, .refresh-btn__icon {
  margin-right: 6px;
}

.refresh-btn__icon.is-spinning {
  display: inline-block;
  animation: spin 0.8s linear infinite;
}

.hero-copy h2, .hero-copy p {
  margin: 0;
}

.hero-copy {
  @include flex(column, flex-start, stretch);
  gap: 6px;
}

.hero-copy h2 {
  font-size: $font-size-lg;
  color: $text-primary;
}

.hero-copy p, .source-copy p {
  font-size: $font-size-xs;
  color: $text-tertiary;
  line-height: 1.6;
}

.warning-text {
  color: $color-warning;
}

.stat-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
  margin-top: $spacing-sm;
}

.stat-card {
  padding: $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba($color-primary, 0.05);
}

.stat-card__label {
  display: block;
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.stat-card__value {
  display: block;
  margin-top: 4px;
  color: $text-primary;
}

.stat-card__value--mono, .mono {
  font-family: $font-family-mono;
}

.filter-group {
  margin-bottom: $spacing-sm;
}

.field-label {
  display: block;
  margin-bottom: 6px;
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.filter-input, .filter-select {
  width: 100%;
  padding: $spacing-xs $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(0, 0, 0, 0.2);
  color: $text-primary;
}

.tabs-row {
  @include flex(row, flex-start, center, $wrap: wrap);
  gap: $spacing-xs;
}

.tab-btn {
  padding: $spacing-xs $spacing-sm;
}

.tab-btn.is-active {
  color: $color-primary;
  border-color: rgba($color-primary, 0.5);
  background: rgba($color-primary, 0.12);
}

.tab-btn__badge {
  margin-left: 8px;
  font-family: $font-family-mono;
  color: $text-tertiary;
}

.row-table {
  @include flex(column, flex-start, stretch);
  gap: 2px;
}

.row-table__head, .row-table__item {
  display: grid;
  grid-template-columns: 140px 1.3fr 0.8fr 0.8fr 0.7fr 1fr 1fr 1fr;
  gap: $spacing-xs;
  align-items: center;
}

.row-table__head {
  padding: $spacing-xs $spacing-sm;
  border-left: 2px solid $color-primary;
  border-radius: $radius-sm;
  background: rgba($color-primary, 0.08);
  font-size: $font-size-xs;
  color: $color-primary;
}

.row-table__item {
  padding: $spacing-xs $spacing-sm;
  border: 1px solid transparent;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  color: $text-secondary;
  text-align: left;
}

.row-table__item.is-selected,
.row-table__item:hover {
  border-color: rgba($color-primary, 0.35);
  background: rgba($color-primary, 0.08);
}

.col-type, .col-target, .col-reason, .col-source {
  @include text-ellipsis(1);
}

.pill {
  display: inline-flex;
  padding: 2px $spacing-sm;
  border-radius: $radius-full;
  border: 1px solid rgba(255, 255, 255, 0.15);
  font-size: $font-size-xs;
}

.pill.is-danger {
  color: $color-danger;
  border-color: rgba($color-danger, 0.35);
}

.pill.is-warn {
  color: $color-warning;
  border-color: rgba($color-warning, 0.35);
}

.pill.is-ok {
  color: $color-success;
  border-color: rgba($color-success, 0.35);
}

.pill.is-neutral {
  color: $text-secondary;
}

.detail-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.detail-row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding-bottom: 6px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
  font-size: $font-size-xs;
}

.detail-json {
  margin-top: $spacing-sm;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(0, 0, 0, 0.25);
  color: $text-secondary;
  font-family: $font-family-mono;
  font-size: 11px;
  white-space: pre-wrap;
  word-break: break-word;
}

.coverage-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.coverage-item {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  font-size: $font-size-xs;
}

.empty-state, .error-banner {
  padding: $spacing-md;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $text-tertiary;
  text-align: center;
}

.empty-state--right {
  padding: $spacing-lg $spacing-sm;
}

@keyframes spin { to { transform: rotate(360deg); } }
</style>
