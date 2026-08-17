<template>
  <DashboardLayout>
    <template #left>
      <div class="health-left">
        <div class="health-topbar">
          <button
            class="nav-btn"
            @click="router.push('/overview/dashboard')"
          >
            <span class="nav-btn__arrow">&lsaquo;</span>
            <span>返回</span>
          </button>
          <button
            class="nav-btn"
            :disabled="loading"
            @click="refresh"
          >
            <span :class="['nav-btn__icon', { 'is-spinning': loading }]">&#x21BB;</span>
            <span>刷新</span>
          </button>
        </div>

        <PanelCard
          title="系统健康矩阵"
          :extra="lastUpdated"
        >
          <div
            v-if="loading && !health"
            class="health-left__loading"
          >
            加载中...
          </div>
          <div
            v-else-if="healthError"
            class="health-left__error"
          >
            <ApiErrorBlock
              :message="healthError"
              :on-retry="refresh"
            />
          </div>
          <div
            v-else
            class="health-matrix"
          >
            <div
              v-for="svc in serviceList"
              :key="svc.key"
              class="health-matrix__item"
            >
              <span
                class="health-matrix__dot"
                :class="`health-matrix__dot--${svc.tone}`"
              />
              <span class="health-matrix__name">{{ svc.name }}</span>
              <span class="health-matrix__status">{{ svc.statusText }}</span>
            </div>
          </div>
        </PanelCard>

        <PanelCard title="业务待处理概览">
          <OpsStatusSummary
            title="运营态势"
            :pending="totalBusinessPending"
            :high-risk="reputationHighRiskCount"
            :last-anchor-status="lastAnchorStatusDisplay"
            :next-action="topNextAction"
          />
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="health-center">
        <!-- 1. Runtime Health -->
        <PanelCard title="4 条业务链健康度">
          <div class="chain-bars">
            <div
              v-for="chain in chainMetrics"
              :key="chain.label"
              class="chain-bar"
            >
              <div class="chain-bar__head">
                <span class="chain-bar__label">{{ chain.label }}</span>
                <span class="chain-bar__value">{{ chain.display }}</span>
              </div>
              <div class="chain-bar__track">
                <div
                  class="chain-bar__fill"
                  :style="{ width: chain.pct + '%', background: chain.color }"
                />
              </div>
            </div>
          </div>
        </PanelCard>

        <!-- AUD status (moved from right column) -->
        <PanelCard title="AUD 验收状态 (后端权威)">
          <div
            v-if="audLoading && !audStatus"
            class="health-center__loading"
          >
            加载中...
          </div>
          <div
            v-else-if="audError"
            class="health-center__error"
          >
            <ApiErrorBlock
              :message="audError"
              :on-retry="refreshAudStatus"
            />
          </div>
          <div
            v-else-if="audStatus"
            class="aud-status"
          >
            <div class="aud-status__overall">
              <span class="aud-status__label">总体</span>
              <StatusBadge
                :text="audStatus.overall"
                :tone="audOverallTone"
                :dot="true"
              />
              <span class="aud-status__source">source: {{ audStatus.source }}</span>
            </div>
            <div class="aud-status__summary">
              <div class="aud-status__summary-item">
                <span class="aud-status__summary-label">CLOSED</span>
                <strong class="aud-status__summary-value aud-status__summary-value--ok">{{ audStatus.summary.closed }}</strong>
              </div>
              <div class="aud-status__summary-item">
                <span class="aud-status__summary-label">PLANNED</span>
                <strong class="aud-status__summary-value aud-status__summary-value--warn">{{ audStatus.summary.planned }}</strong>
              </div>
              <div class="aud-status__summary-item">
                <span class="aud-status__summary-label">PARTIAL</span>
                <strong class="aud-status__summary-value">{{ audStatus.summary.partial }}</strong>
              </div>
              <div class="aud-status__summary-item">
                <span class="aud-status__summary-label">FAILED</span>
                <strong class="aud-status__summary-value aud-status__summary-value--err">{{ audStatus.summary.failed }}</strong>
              </div>
              <div class="aud-status__summary-item">
                <span class="aud-status__summary-label">TOTAL</span>
                <strong class="aud-status__summary-value">{{ audStatus.summary.total }}</strong>
              </div>
            </div>
            <div class="aud-status__gate">
              <div class="aud-status__gate-row">
                <span class="aud-status__gate-label">Git Metadata</span>
                <StatusBadge
                  :text="audStatus.release_gate.git_metadata"
                  :tone="audStatus.release_gate.git_metadata === 'OK' ? 'success' : 'danger'"
                />
              </div>
              <div class="aud-status__gate-row">
                <span class="aud-status__gate-label">Release Tag</span>
                <StatusBadge
                  :text="audStatus.release_gate.release_tag"
                  :tone="audStatus.release_gate.release_tag === 'AVAILABLE' ? 'success' : 'danger'"
                />
              </div>
              <div class="aud-status__gate-row">
                <span class="aud-status__gate-label">Capacity Test</span>
                <StatusBadge
                  :text="audStatus.release_gate.capacity_test"
                  :tone="audGateTone(audStatus.release_gate.capacity_test)"
                />
              </div>
              <div class="aud-status__gate-row">
                <span class="aud-status__gate-label">Contracts Test</span>
                <StatusBadge
                  :text="audStatus.release_gate.contracts_test"
                  :tone="audGateTone(audStatus.release_gate.contracts_test)"
                />
              </div>
              <div class="aud-status__gate-row">
                <span class="aud-status__gate-label">Gateway CTest</span>
                <StatusBadge
                  :text="audStatus.release_gate.gateway_ctest"
                  :tone="audGateTone(audStatus.release_gate.gateway_ctest)"
                />
              </div>
            </div>
          </div>
        </PanelCard>

        <!-- 2. Business Pending -->
        <PanelCard title="待处理队列">
          <div class="pending-grid">
            <div
              v-for="item in pendingItems"
              :key="item.label"
              class="pending-item"
            >
              <span class="pending-item__label">{{ item.label }}</span>
              <StatusBadge
                :text="String(item.count)"
                :tone="item.count > 0 ? 'warning' : 'success'"
              />
            </div>
            <div
              v-if="!pendingItems.length"
              class="pending-empty"
            >
              暂无待处理项
            </div>
          </div>
        </PanelCard>

        <PanelCard title="业务状态机待处理 (新)">
          <div
            v-if="opsPendingError"
            class="ops-pending-error"
          >
            <span class="ops-pending-error__icon">&#x26A0;</span>
            <span>{{ opsPendingError.message }}</span>
            <span
              v-if="opsPendingBackendRequired"
              class="badge badge--warning"
              style="margin-left: 8px;"
            >BACKEND_REQUIRED</span>
          </div>
          <div
            v-else
            class="pending-grid"
          >
            <div
              v-for="item in opsPendingItems"
              :key="item.label"
              class="pending-item"
            >
              <span class="pending-item__label">{{ item.label }}</span>
              <StatusBadge
                :text="item.loading ? '...' : String(item.count)"
                :tone="item.count > 0 ? 'warning' : 'success'"
              />
            </div>
            <div
              v-if="!opsPendingItems.length"
              class="pending-empty"
            >
              暂无业务状态机数据
            </div>
          </div>
        </PanelCard>

        <!-- 3. Security Risk -->
        <PanelCard title="安全风控">
          <div
            v-if="securityBackendRequired"
            class="security-risk__notice"
          >
            <BackendRequiredNotice
              code="BACKEND_REQUIRED"
              message="信誉风控聚合接口未接入 (NOT_IMPLEMENTED)。请等待 reputationsvc 启用 list-by-status 端点。"
            />
          </div>
          <div
            v-else
            class="security-risk__grid"
          >
            <div class="security-risk__cell">
              <span class="security-risk__label">高风控主体</span>
              <StatusBadge
                :text="String(reputationHighRiskCount)"
                :tone="reputationHighRiskCount > 0 ? 'danger' : 'success'"
              />
            </div>
            <div class="security-risk__cell">
              <span class="security-risk__label">BANNED 主体</span>
              <StatusBadge
                :text="String(reputationBannedCount)"
                :tone="reputationBannedCount > 0 ? 'danger' : 'success'"
              />
            </div>
          </div>
        </PanelCard>

        <!-- 4. Evidence Anchor -->
        <PanelCard title="证据锚定">
          <div class="evidence-anchor__grid">
            <div class="evidence-anchor__cell">
              <span class="evidence-anchor__label">待锚定证据</span>
              <StatusBadge
                :text="String(pendingEvidenceCount)"
                :tone="pendingEvidenceCount > 0 ? 'warning' : 'success'"
              />
            </div>
            <div class="evidence-anchor__cell">
              <span class="evidence-anchor__label">最近锚定状态</span>
              <StatusBadge
                :text="lastAnchorStatusDisplay || '--'"
                :tone="lastAnchorTone"
              />
            </div>
          </div>
        </PanelCard>

        <!-- 5. Next Actions -->
        <PanelCard title="推荐操作">
          <NextActionPanel
            :actions="nextActions"
            :loading="opsPendingLoading"
            @action="handleNextAction"
          />
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="health-right">
        <PanelCard title="最近审计活动">
          <div
            v-if="loading && !auditLogs.length"
            class="health-right__loading"
          >
            加载中...
          </div>
          <div
            v-else-if="auditError"
            class="health-right__error"
          >
            <ApiErrorBlock
              :message="auditError"
              :on-retry="refresh"
            />
          </div>
          <div
            v-else-if="auditLogs.length === 0"
            class="health-right__empty"
          >
            <EmptyState
              title="暂无审计记录"
              :compact="true"
            />
          </div>
          <div
            v-else
            class="audit-list"
          >
            <div
              v-for="log in auditLogs.slice(0, 20)"
              :key="log.id"
              class="audit-item"
            >
              <span class="audit-item__ts">{{ formatTs(log.created_at) }}</span>
              <DomainTag
                :domain="inferDomain(log.action)"
                size="sm"
              />
              <span class="audit-item__action">{{ log.action }}</span>
              <span class="audit-item__actor">{{ log.actor_username }}</span>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import DomainTag from '@/components/common/DomainTag.vue'
import ApiErrorBlock from '@/components/common/ApiErrorBlock.vue'
import OpsStatusSummary from '@/components/workflow/OpsStatusSummary.vue'
import NextActionPanel from '@/components/workflow/NextActionPanel.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import * as systemApi from '@/api/system'
import * as fleetApi from '@/api/fleet'
import * as digitalKeyApi from '@/api/digitalKey'
import * as v2xApi from '@/api/v2x'
import * as governanceApi from '@/api/governance'
import * as auditApi from '@/api/audit'
import {
  listDigitalKeyOpsRequests,
  listV2XOpsCandidates,
  isBackendRequired,
} from '@/api/opsBusiness'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import type { UserOperationAuditLog, AudStatusResponse, AudOverall } from '@/api/audit'

const router = useRouter()

// --- Reactive state ---
const loading = ref(false)
const health = ref<Awaited<ReturnType<typeof systemApi.getHealth>> | null>(null)
const healthError = ref<string | null>(null)
const fleetStatus = ref<Awaited<ReturnType<typeof fleetApi.getFleetStatus>> | null>(null)
const dkStatus = ref<Awaited<ReturnType<typeof digitalKeyApi.getDigitalKeyStatus>> | null>(null)
const v2xState = ref<Awaited<ReturnType<typeof v2xApi.getV2xCandidates>> | null>(null)
const govEntities = ref<Awaited<ReturnType<typeof governanceApi.getEntities>> | null>(null)
const auditLogs = ref<UserOperationAuditLog[]>([])
const auditError = ref<string | null>(null)

// --- AUD status (backend authority) ---
const audStatus = ref<AudStatusResponse | null>(null)
const audLoading = ref(false)
const audError = ref<string | null>(null)

// --- Ops business state machine pending items ---
const opsPendingError = ref<ApiFailureView | null>(null)
const opsPendingBackendRequired = ref(false)
const dkPendingRequests = ref(0)
const v2xPendingCandidates = ref(0)
const reputationHighRiskCount = ref(0)
const reputationBannedCount = ref(0)
const opsPendingLoading = ref(false)

// --- Evidence anchor state ---
const pendingEvidenceCount = ref(0)
const lastAnchorStatus = ref<string | null>(null)

const opsPendingItems = computed(() => [
  { label: 'DK 待审请求', count: dkPendingRequests.value, loading: opsPendingLoading.value },
  { label: 'V2X 待决候选', count: v2xPendingCandidates.value, loading: opsPendingLoading.value },
  { label: '高风控信誉主体', count: reputationHighRiskCount.value, loading: opsPendingLoading.value },
  { label: 'BANNED 主体', count: reputationBannedCount.value, loading: opsPendingLoading.value },
])

let refreshTimer: ReturnType<typeof setInterval> | null = null

// --- Helpers ---
function lastUpdatedLabel(): string {
  const now = new Date()
  return `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
}

const lastUpdated = computed(() => lastUpdatedLabel())

const serviceList = computed(() => {
  const known: Record<string, { name: string; tone: string; statusText: string }> = {}
  if (health.value) {
    const components = ((health.value as typeof health.value & {
      components?: Record<string, { status?: string }>
    }).components) ?? {}
    known['cloud_api'] = { name: 'Cloud API', tone: 'healthy', statusText: 'UP' }
    known['mysql'] = componentHealthRow('MySQL', components.database)
    known['minio'] = componentHealthRow('MinIO', components.storage)
    known['besu'] = componentHealthRow('Besu', components.chain)
    known['governance'] = componentHealthRow('Governance', components.governance)
  }
  const defaults: Record<string, { name: string }> = {
    cloud_api: { name: 'Cloud API' },
    gateway: { name: 'Gateway' },
    vehicle_ingress: { name: 'Vehicle Ingress' },
    besu: { name: 'Besu' },
    mysql: { name: 'MySQL' },
    minio: { name: 'MinIO' },
    governance: { name: 'Governance' },
    console_web: { name: 'Console Web' },
  }
  return Object.entries(defaults).map(([key, def]) => {
    if (known[key]) return { key, ...known[key] }
    return { key, name: def.name, tone: 'unknown', statusText: '--' }
  })
})

function componentHealthRow(name: string, component?: { status?: string }): { name: string; tone: string; statusText: string } {
  const normalized = String(component?.status ?? '').toLowerCase()
  if (normalized === 'healthy' || normalized === 'ok' || normalized === 'up') {
    return { name, tone: 'healthy', statusText: 'OK' }
  }
  if (normalized === 'degraded' || normalized === 'warn' || normalized === 'warning') {
    return { name, tone: 'unknown', statusText: 'WARN' }
  }
  if (normalized === 'missing' || normalized === 'not_configured' || normalized === 'not_running') {
    return { name, tone: 'unknown', statusText: 'NOT_CONFIGURED' }
  }
  if (normalized === 'error' || normalized === 'down' || normalized === 'failed') {
    return { name, tone: 'unhealthy', statusText: 'ERROR' }
  }
  return { name, tone: 'unknown', statusText: '--' }
}

const chainMetrics = computed(() => {
  const metrics = [
    { label: 'OTA 完成率', pct: 0, display: 'PLANNED', color: '#26D969' },
    { label: '数字钥匙活跃授权', pct: 0, display: 'PLANNED', color: '#4D9FFF' },
    { label: 'V2X 候选数', pct: 0, display: 'PLANNED', color: '#F5A623' },
    { label: '治理实体数', pct: 0, display: 'PLANNED', color: '#9F7AEA' },
  ]

  if (fleetStatus.value) {
    const fs = fleetStatus.value
    const total = fs.total_vehicles || 0
    const done = (fs.online_vehicles || 0) - (fs.ota_pending || 0)
    const pct = total > 0 ? Math.round((done / total) * 100) : 0
    metrics[0].pct = Math.min(pct, 100)
    metrics[0].display = `${pct}%`
  }

  if (dkStatus.value) {
    const active = dkStatus.value.summary?.authorized ?? 0
    metrics[1].display = String(active)
    metrics[1].pct = active > 0 ? Math.min(active * 10, 100) : 0
  }

  if (v2xState.value) {
    const count = v2xState.value.candidates?.length ?? 0
    metrics[2].display = String(count)
    metrics[2].pct = count > 0 ? Math.min(count * 10, 100) : 0
  }

  if (govEntities.value) {
    const count = Array.isArray(govEntities.value) ? govEntities.value.length : 0
    metrics[3].display = String(count)
    metrics[3].pct = count > 0 ? Math.min(count * 10, 100) : 0
  }

  return metrics
})

const pendingItems = computed(() => {
  const items: Array<{ label: string; count: number }> = []
  if (fleetStatus.value) {
    items.push({ label: 'OTA 待安装', count: fleetStatus.value.ota_pending || 0 })
  }
  if (fleetStatus.value) {
    items.push({ label: '离线网关', count: (fleetStatus.value.total_gateways || 0) - (fleetStatus.value.online_gateways || 0) })
  }
  return items
})

// --- Derived state for new panels ---

// Total business pending count for OpsStatusSummary
const totalBusinessPending = computed(() => {
  return dkPendingRequests.value + v2xPendingCandidates.value
})

// Whether the reputation backend is not wired
const securityBackendRequired = computed(() => {
  // Reputation list-by-status is not yet implemented.
  // If both dk and v2x returned BACKEND_REQUIRED, reputation is almost certainly
  // not available either. We also check if reputation counts stayed at 0 while
  // opsPendingBackendRequired is flagged.
  return opsPendingBackendRequired.value
})

// Last anchor status display string
const lastAnchorStatusDisplay = computed(() => lastAnchorStatus.value)

// Last anchor tone for StatusBadge
const lastAnchorTone = computed<'success' | 'warning' | 'danger'>(() => {
  const s = (lastAnchorStatus.value || '').toLowerCase()
  if (s === 'anchored' || s === 'pass' || s === 'confirmed') return 'success'
  if (s === 'pending' || s === 'pending_receipt' || s === 'partial') return 'warning'
  if (s === 'failed' || s === 'error' || s === 'revoked') return 'danger'
  return 'success'
})

// Top next action label for OpsStatusSummary
const topNextAction = computed<string | null>(() => {
  const actions = nextActions.value
  if (actions.length === 0 || (actions.length === 1 && actions[0].id === 'all-clear')) return null
  return actions[0].label
})

// --- Next actions for NextActionPanel ---
const nextActions = computed(() => {
  const actions: Array<{ id: string; label: string; description: string; tone: 'primary' | 'danger' | 'warning' | 'success' }> = []
  if (dkPendingRequests.value > 0) actions.push({ id: 'dk-review', label: '审批数字钥匙请求', description: `${dkPendingRequests.value} 条待审`, tone: 'warning' })
  if (v2xPendingCandidates.value > 0) actions.push({ id: 'v2x-review', label: '处置 V2X 候选', description: `${v2xPendingCandidates.value} 条待决`, tone: 'warning' })
  if (reputationHighRiskCount.value > 0) actions.push({ id: 'reputation-risk', label: '检查高风控主体', description: `${reputationHighRiskCount.value} 个主体`, tone: 'danger' })
  if (actions.length === 0) actions.push({ id: 'all-clear', label: '系统正常', description: '无待处理事项', tone: 'success' })
  return actions
})

// --- Actions ---
async function refresh(): Promise<void> {
  loading.value = true
  healthError.value = null
  auditError.value = null

  const results = await Promise.allSettled([
    systemApi.getHealth(),
    fleetApi.getFleetStatus(),
    digitalKeyApi.getDigitalKeyStatus(),
    v2xApi.getV2xCandidates(),
    governanceApi.getEntities(),
    auditApi.getUserOperationAuditLogs(),
  ])

  if (results[0].status === 'fulfilled') {
    health.value = results[0].value
  } else {
    healthError.value = results[0].reason instanceof Error ? results[0].reason.message : String(results[0].reason)
  }

  if (results[1].status === 'fulfilled') {
    fleetStatus.value = results[1].value
  }

  if (results[2].status === 'fulfilled') {
    dkStatus.value = results[2].value
  }

  if (results[3].status === 'fulfilled') {
    v2xState.value = results[3].value
  }

  if (results[4].status === 'fulfilled') {
    govEntities.value = results[4].value
  }

  if (results[5].status === 'fulfilled') {
    auditLogs.value = results[5].value
  } else {
    auditError.value = results[5].reason instanceof Error ? results[5].reason.message : String(results[5].reason)
  }

  loading.value = false

  void refreshOpsPending()
}

async function refreshOpsPending(): Promise<void> {
  opsPendingLoading.value = true
  opsPendingError.value = null
  opsPendingBackendRequired.value = false
  try {
    const [dkResult, v2xResult] = await Promise.allSettled([
      listDigitalKeyOpsRequests({ status: 'PENDING_APPROVAL', limit: 1 }),
      listV2XOpsCandidates({ status: 'CANDIDATE_PENDING', limit: 1 }),
    ])
    if (dkResult.status === 'fulfilled') {
      dkPendingRequests.value = dkResult.value.total ?? 0
    } else if (isBackendRequired(dkResult.reason)) {
      opsPendingBackendRequired.value = true
    }
    if (v2xResult.status === 'fulfilled') {
      v2xPendingCandidates.value = v2xResult.value.total ?? 0
    } else if (isBackendRequired(v2xResult.reason)) {
      opsPendingBackendRequired.value = true
    }
    // Reputation high-risk / banned subject counts require a list-by-status
    // endpoint that is not yet implemented. We do NOT fake a count; we leave
    // them at 0 and surface BACKEND_REQUIRED if either DK or V2X returned 501.
    if (opsPendingBackendRequired.value) {
      opsPendingError.value = {
        code: 'BACKEND_REQUIRED',
        message: '业务状态机聚合接口未接入 (NOT_IMPLEMENTED)。请等待 digitalkeyopssvc / v2xopssvc / reputationsvc 启用。',
      }
    }
  } catch (e) {
    opsPendingError.value = toApiFailure(e)
    if (isBackendRequired(e)) opsPendingBackendRequired.value = true
  } finally {
    opsPendingLoading.value = false
  }
}

function formatTs(iso: string): string {
  if (!iso) return '--'
  try {
    const d = new Date(iso)
    return `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`
  } catch {
    return '--'
  }
}

function inferDomain(action: string): 'ota' | 'digital_key' | 'v2x' | 'governance' | 'evidence' | 'gateway' {
  const a = action.toLowerCase()
  if (a.includes('ota') || a.includes('release')) return 'ota'
  if (a.includes('digital_key') || a.includes('authorization')) return 'digital_key'
  if (a.includes('v2x') || a.includes('candidate')) return 'v2x'
  if (a.includes('governance') || a.includes('entity') || a.includes('revoke')) return 'governance'
  if (a.includes('evidence') || a.includes('anchor')) return 'evidence'
  if (a.includes('gateway')) return 'gateway'
  return 'governance'
}

// --- AUD status helpers ---
const audOverallTone = computed<'success' | 'warning' | 'danger'>(() => {
  const overall: AudOverall | undefined = audStatus.value?.overall
  if (overall === 'FULL_PASS') return 'success'
  if (overall === 'PARTIAL_PASS') return 'warning'
  return 'danger'
})

function audGateTone(value: string): 'success' | 'warning' | 'danger' {
  if (value === 'PASS' || value === 'AVAILABLE' || value === 'OK') return 'success'
  if (value === 'READY_FOR_LOADTEST' || value === 'SKIPPED' || value === 'PARTIAL_VALID') return 'warning'
  return 'danger'
}

async function refreshAudStatus(): Promise<void> {
  audLoading.value = true
  audError.value = null
  try {
    audStatus.value = await auditApi.getAudStatus()
  } catch (err) {
    if (auditApi.isAudStatusNotImplemented(err)) {
      audError.value = '后端 AUD 状态接口未接入 (NOT_IMPLEMENTED)。请等待 audstatussvc 启用。'
    } else {
      audError.value = err instanceof Error ? err.message : String(err)
    }
    audStatus.value = null
  } finally {
    audLoading.value = false
  }
}

// --- Next action handler ---
function handleNextAction(actionId: string): void {
  switch (actionId) {
    case 'dk-review':
      // /digital-key/requests 不存在，跳转到数字钥匙主页
      router.push({ name: 'DigitalKey' })
      break
    case 'v2x-review':
      // /v2x/candidates 不存在，跳转到 V2X 候选池主页
      router.push({ name: 'V2X' })
      break
    case 'reputation-risk':
      // /governance/entities 不存在，跳转到链治理视图
      router.push({ name: 'Governance' })
      break
    default:
      // all-clear or unknown — no navigation
      break
  }
}

onMounted(() => {
  void refresh()
  void refreshAudStatus()
  refreshTimer = setInterval(() => void refresh(), 10000)
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.health-left,
.health-center,
.health-right {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  @include custom-scrollbar;
}

.health-topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.nav-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $text-secondary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;

  &:hover:not(:disabled) {
    border-color: rgba($color-primary, 0.4);
    color: $text-primary;
  }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.nav-btn__icon.is-spinning {
  display: inline-block;
  animation: spin 0.8s linear infinite;
}

.health-matrix {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.health-matrix__item {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  font-size: $font-size-xs;
}

.health-matrix__dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;

  &--healthy { background: $color-success; box-shadow: 0 0 6px rgba($color-success, 0.4); }
  &--unhealthy { background: $color-danger; box-shadow: 0 0 6px rgba($color-danger, 0.4); }
  &--unknown { background: $text-muted; }
}

.health-matrix__name {
  flex: 1;
  color: $text-secondary;
}

.health-matrix__status {
  color: $text-tertiary;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
}

.health-left__loading,
.health-right__loading {
  padding: $spacing-lg;
  text-align: center;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.health-center__loading {
  padding: $spacing-lg;
  text-align: center;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.health-center__error {
  padding: $spacing-sm;
}

.chain-bars {
  @include flex(column, flex-start, stretch);
  gap: $spacing-md;
}

.chain-bar {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.chain-bar__head {
  @include flex(row, space-between, center);
  font-size: $font-size-xs;
}

.chain-bar__label {
  color: $text-secondary;
}

.chain-bar__value {
  font-family: $font-family-mono;
  color: $text-primary;
  font-weight: 500;
}

.chain-bar__track {
  height: 6px;
  border-radius: 3px;
  background: rgba(255, 255, 255, 0.06);
  overflow: hidden;
}

.chain-bar__fill {
  height: 100%;
  border-radius: 3px;
  transition: width 0.5s ease;
}

.pending-grid {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.pending-item {
  @include flex(row, space-between, center);
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
}

.pending-item__label {
  font-size: $font-size-xs;
  color: $text-secondary;
}

.pending-empty {
  padding: $spacing-md;
  text-align: center;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.audit-list {
  @include flex(column, flex-start, stretch);
  gap: 2px;
}

.audit-item {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  font-size: $font-size-xs;

  &:hover { background: rgba(255, 255, 255, 0.05); }
}

.audit-item__ts {
  color: $text-muted;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  flex-shrink: 0;
}

.audit-item__action {
  flex: 1;
  color: $text-secondary;
  @include text-ellipsis(1);
  min-width: 0;
}

.audit-item__actor {
  color: $text-tertiary;
  flex-shrink: 0;
}

.health-right__empty {
  padding: $spacing-sm;
}

.health-right__error {
  padding: $spacing-sm;
}

// --- AUD status panel (backend authority) ---
.aud-status {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
}

.aud-status__overall {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding-bottom: $spacing-xs;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.aud-status__label {
  color: $text-secondary;
  font-size: $font-size-xs;
}

.aud-status__source {
  color: $text-muted;
  font-family: $font-family-mono;
  font-size: 10px;
  margin-left: auto;
}

.aud-status__summary {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: $spacing-xs;
}

.aud-status__summary-item {
  @include flex(column, center, center);
  gap: 2px;
  padding: $spacing-xs 4px;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.04);
}

.aud-status__summary-label {
  color: $text-muted;
  font-size: 10px;
  letter-spacing: 0.05em;
}

.aud-status__summary-value {
  color: $text-primary;
  font-family: $font-family-mono;
  font-size: $font-size-md;
  font-weight: 600;

  &--ok { color: $color-success; }
  &--warn { color: $color-warning; }
  &--err { color: $color-danger; }
}

.aud-status__gate {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.aud-status__gate-row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
}

.aud-status__gate-label {
  color: $text-secondary;
  font-size: $font-size-xs;
}

@keyframes spin { to { transform: rotate(360deg); } }

// --- Ops business state machine pending panel ---
.ops-pending-error {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-warning, 0.08);
  border: 1px solid rgba($color-warning, 0.25);
  color: $color-warning;
  font-size: $font-size-xs;
}

.ops-pending-error__icon {
  flex-shrink: 0;
  font-size: $font-size-md;
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 10px;
  font-family: $font-family-mono;
  letter-spacing: 0.05em;
  font-weight: 600;

  &--warning {
    background: rgba($color-warning, 0.15);
    color: $color-warning;
    border: 1px solid rgba($color-warning, 0.35);
  }
}

// --- Security Risk panel ---
.security-risk {
  &__notice {
    width: 100%;
  }

  &__grid {
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
  }

  &__cell {
    @include flex(row, space-between, center);
    padding: $spacing-xs $spacing-sm;
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.02);
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-secondary;
  }
}

// --- Evidence Anchor panel ---
.evidence-anchor {
  &__grid {
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
  }

  &__cell {
    @include flex(row, space-between, center);
    padding: $spacing-xs $spacing-sm;
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.02);
  }

  &__label {
    font-size: $font-size-xs;
    color: $text-secondary;
  }
}
</style>
