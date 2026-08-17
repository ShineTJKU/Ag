<template>
  <DashboardLayout>
    <template #left>
      <div class="ua-left">
        <div class="ua-topbar">
          <button
            class="nav-btn"
            @click="router.push('/dashboard')"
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
          <span
            v-if="fallbackMode"
            class="fallback-badge"
            title="后端 /audit/unified 返回 501 NOT_IMPLEMENTED，当前为前端临时聚合视图"
          >
            fallback aggregation
          </span>
        </div>

        <PanelCard title="业务域筛选">
          <div class="domain-chips">
            <button
              v-for="d in domainTabs"
              :key="d.value"
              class="domain-chip"
              :class="[`domain-chip--${d.value}`, { 'is-active': activeDomain === d.value }]"
              @click="activeDomain = d.value"
            >
              <DomainTag
                v-if="d.value !== 'all'"
                :domain="d.value as any"
                size="sm"
              />
              <span>{{ d.label }}</span>
              <span class="domain-chip__count">{{ domainCount(d.value) }}</span>
            </button>
          </div>
        </PanelCard>

        <PanelCard title="时间范围">
          <div class="time-range-btns">
            <button
              v-for="r in timeRanges"
              :key="r.value"
              class="time-btn"
              :class="{ 'is-active': activeTimeRange === r.value }"
              @click="activeTimeRange = r.value"
            >
              {{ r.label }}
            </button>
          </div>
        </PanelCard>

        <PanelCard title="统计">
          <div class="stat-grid">
            <div class="stat-item">
              <span class="stat-item__label">总条数</span>
              <strong class="stat-item__value">{{ totalCount }}</strong>
            </div>
            <div
              v-for="d in perDomainCounts"
              :key="d.domain"
              class="stat-item"
            >
              <DomainTag
                :domain="d.domain"
                size="sm"
              />
              <strong class="stat-item__value">{{ d.count }}</strong>
            </div>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="ua-center">
        <PanelCard
          :title="fallbackMode ? '统一审计日志 (fallback)' : '统一审计日志 (后端聚合)'"
          :extra="`${filteredEntries.length} 条`"
        >
          <div
            v-if="loading"
            class="ua-center__loading"
          >
            加载中...
          </div>
          <div
            v-else-if="unifiedError && !fallbackMode"
            class="ua-center__error"
          >
            <ApiErrorBlock
              :message="unifiedError"
              :on-retry="refresh"
            />
          </div>
          <template v-else-if="filteredEntries.length > 0">
            <TimelineView :entries="filteredEntries" />
          </template>
          <EmptyState
            v-else
            title="无匹配记录"
            :description="allEntries.length === 0
              ? (fallbackMode
                ? '前端聚合 MVP：所有数据源均为空或加载失败'
                : '所有数据源均为空或加载失败')
              : '当前筛选条件下没有匹配的审计记录'"
            :compact="true"
          />
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="ua-right">
        <PanelCard :title="fallbackMode ? '数据源状态 (fallback)' : '数据源状态 (后端权威)'">
          <div class="source-list">
            <div
              v-for="src in sourceStatus"
              :key="src.name"
              class="source-item"
            >
              <span class="source-item__name">{{ src.name }}</span>
              <StatusBadge
                :text="src.status"
                :tone="src.tone"
                :dot="true"
              />
            </div>
          </div>
          <div
            v-if="fallbackMode"
            class="source-note"
          >
            统一审计 API (GET /audit/unified) 未接入 (NOT_IMPLEMENTED)，当前为前端聚合 fallback
          </div>
          <div
            v-else-if="!loading && !unifiedError"
            class="source-note source-note--ok"
          >
            数据源状态由后端 auditunifiedsvc 返回；Merkle 条目仅显示 merkle_root
          </div>
        </PanelCard>

        <div
          v-for="err in sourceErrors"
          :key="err.name"
        >
          <ApiErrorBlock :message="err.message" />
        </div>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import TimelineView from '@/components/common/TimelineView.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import DomainTag from '@/components/common/DomainTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ApiErrorBlock from '@/components/common/ApiErrorBlock.vue'
import * as auditApi from '@/api/audit'
import type {
  UnifiedAuditResponse,
  UnifiedAuditEntry as BackendUnifiedAuditEntry,
  UnifiedAuditSourceState,
} from '@/api/audit'
// Legacy APIs kept only as fallback when backend aggregation returns 501.
import * as evidenceApi from '@/api/evidence'
import type { UserOperationAuditLog } from '@/api/audit'

const router = useRouter()

// --- Types ---
interface TimelineEntry {
  id: string
  timestamp: string
  actor: string
  domain: string
  action: string
  target: string
  status: string
  detail?: string
}

interface SourceStatus {
  name: string
  status: string
  tone: 'success' | 'warning' | 'danger' | 'neutral'
}

// --- Reactive state ---
const loading = ref(false)
const allEntries = ref<TimelineEntry[]>([])
const sourceStatus = ref<SourceStatus[]>([
  { name: 'User Operations', status: 'pending', tone: 'warning' },
  { name: 'Trust Events (PLANNED)', status: 'pending', tone: 'warning' },
  { name: 'Evidence Batches', status: 'pending', tone: 'warning' },
])
const sourceErrors = ref<Array<{ name: string; message: string }>>([])
// Primary-mode error (non-501) — surfaces as ApiErrorBlock in center column.
const unifiedError = ref<string | null>(null)
// fallbackMode is set when the backend returns 501 NOT_IMPLEMENTED; we then
// fall back to the legacy Promise.allSettled aggregation and surface a
// "fallback aggregation" badge.
const fallbackMode = ref(false)

// --- Filters ---
type DomainFilter = 'all' | 'ota' | 'digital_key' | 'v2x' | 'governance' | 'gateway'
type TimeRange = 'today' | '7d' | '30d'

const activeDomain = ref<DomainFilter>('all')
const activeTimeRange = ref<TimeRange>('7d')

const domainTabs: Array<{ label: string; value: DomainFilter }> = [
  { label: '全部', value: 'all' },
  { label: 'OTA', value: 'ota' },
  { label: '数字钥匙', value: 'digital_key' },
  { label: 'V2X', value: 'v2x' },
  { label: '治理', value: 'governance' },
  { label: '网关', value: 'gateway' },
]

const timeRanges: Array<{ label: string; value: TimeRange }> = [
  { label: '今日', value: 'today' },
  { label: '7天', value: '7d' },
  { label: '30天', value: '30d' },
]

// --- Computed ---
const totalCount = computed(() => allEntries.value.length)

const perDomainCounts = computed(() => {
  const counts: Record<string, number> = {}
  for (const e of allEntries.value) {
    counts[e.domain] = (counts[e.domain] || 0) + 1
  }
  return Object.entries(counts)
    .filter(([d]) => d !== 'all')
    .map(([domain, count]) => ({ domain: domain as any, count }))
    .sort((a, b) => b.count - a.count)
})

function domainCount(domain: DomainFilter): number {
  if (domain === 'all') return allEntries.value.length
  return allEntries.value.filter(e => e.domain === domain).length
}

const filteredEntries = computed(() => {
  let entries = allEntries.value

  if (activeDomain.value !== 'all') {
    entries = entries.filter(e => e.domain === activeDomain.value)
  }

  const now = Date.now()
  const rangeMs: Record<TimeRange, number> = {
    today: 24 * 60 * 60 * 1000,
    '7d': 7 * 24 * 60 * 60 * 1000,
    '30d': 30 * 24 * 60 * 60 * 1000,
  }
  const cutoff = now - rangeMs[activeTimeRange.value]
  entries = entries.filter(e => {
    if (!e.timestamp) return true
    try {
      return new Date(e.timestamp).getTime() >= cutoff
    } catch {
      return true
    }
  })

  return entries
})

// --- Source status helpers ---
function sourceTone(status: string): 'success' | 'warning' | 'danger' | 'neutral' {
  if (status === 'OK') return 'success'
  if (status === 'EMPTY' || status === 'PARTIAL') return 'warning'
  if (status === 'ERROR' || status === 'NOT_CONFIGURED') return 'danger'
  return 'neutral'
}

function sourceName(source: string): string {
  switch (source) {
    case 'operator_audit': return 'User Operations'
    case 'evidence_event': return 'Evidence Events'
    case 'trust_event': return 'Trust Events'
    case 'anchor': return 'Anchors'
    default: return source
  }
}

function buildSourceStatusFromBackend(sources: UnifiedAuditSourceState[]): SourceStatus[] {
  return sources.map(s => ({
    name: sourceName(s.source),
    status: s.status,
    tone: sourceTone(s.status),
  }))
}

// --- Backend entry -> TimelineEntry ---
function entryFromBackend(e: BackendUnifiedAuditEntry): TimelineEntry {
  const parts: string[] = []
  if (e.batch_id) parts.push(`batch: ${e.batch_id}`)
  if (e.merkle_root) parts.push(`merkle: ${e.merkle_root.slice(0, 16)}...`)
  if (e.tx_hash) parts.push(`tx: ${e.tx_hash.slice(0, 16)}...`)
  if (e.block_number) parts.push(`block: ${e.block_number}`)
  const detail = parts.length > 0 ? parts.join(' · ') : e.detail

  return {
    id: e.id,
    timestamp: e.timestamp,
    actor: e.actor || '--',
    domain: e.domain,
    action: e.action,
    target: e.target_type ? `${e.target_type} ${e.target_id}` : e.target_id,
    status: e.status,
    detail,
  }
}

// --- Primary path: backend aggregation ---
async function refresh(): Promise<void> {
  loading.value = true
  sourceErrors.value = []
  allEntries.value = []
  unifiedError.value = null
  fallbackMode.value = false

  try {
    const resp: UnifiedAuditResponse = await auditApi.getUnifiedAudit({ limit: 200 })
    allEntries.value = resp.entries
      .map(entryFromBackend)
      .sort((a, b) => {
        if (!a.timestamp && !b.timestamp) return 0
        if (!a.timestamp) return 1
        if (!b.timestamp) return -1
        return new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
      })
    sourceStatus.value = buildSourceStatusFromBackend(resp.sources || [])
  } catch (err) {
    if (auditApi.isUnifiedAuditNotImplemented(err)) {
      // Backend aggregation not wired — fall back to legacy frontend aggregation.
      // UI surfaces a "fallback aggregation" badge.
      fallbackMode.value = true
      await fetchLegacyAggregation()
    } else {
      unifiedError.value = err instanceof Error ? err.message : String(err)
      sourceStatus.value = []
    }
  } finally {
    loading.value = false
  }
}

// --- Legacy fallback: frontend Promise.allSettled aggregation ---
// Used ONLY when the backend returns 501 NOT_IMPLEMENTED. Surfaces a fallback
// badge so the operator knows this is not the authoritative backend view.
async function fetchLegacyAggregation(): Promise<void> {
  sourceErrors.value = []
  allEntries.value = []
  sourceStatus.value = [
    { name: 'User Operations', status: 'pending', tone: 'warning' },
    { name: 'Trust Events (PLANNED)', status: 'pending', tone: 'warning' },
    { name: 'Evidence Batches', status: 'pending', tone: 'warning' },
  ]

  const results = await Promise.allSettled([
    auditApi.getUserOperationAuditLogs(),
    // governanceApi does not export getTrustEvents — PLANNED placeholder
    Promise.resolve([] as unknown[]),
    evidenceApi.getEvidenceBatches(),
  ])

  // 1. User Operations
  if (results[0].status === 'fulfilled') {
    const logs: UserOperationAuditLog[] = results[0].value
    sourceStatus.value[0] = { name: 'User Operations', status: `${logs.length} 条`, tone: 'success' }

    const entries: TimelineEntry[] = logs.map(log => ({
      id: `uop-${log.id}`,
      timestamp: log.created_at || '',
      actor: log.actor_username || '--',
      domain: inferDomainFromAction(log.action),
      action: log.action,
      target: `${log.target_type} ${log.target_id}`,
      status: log.status || '--',
      detail: log.reason || undefined,
    }))
    allEntries.value.push(...entries)
  } else {
    sourceStatus.value[0] = { name: 'User Operations', status: 'ERROR', tone: 'danger' }
    const msg = results[0].reason instanceof Error ? results[0].reason.message : String(results[0].reason)
    sourceErrors.value.push({ name: 'User Operations', message: msg })
  }

  // 2. Trust Events — PLANNED (backend API does not exist)
  sourceStatus.value[1] = { name: 'Trust Events (PLANNED)', status: 'PLANNED', tone: 'warning' }

  // 3. Evidence Batches
  if (results[2].status === 'fulfilled') {
    const batches = results[2].value
    sourceStatus.value[2] = { name: 'Evidence Batches', status: `${batches.length} 条`, tone: 'success' }

    const entries: TimelineEntry[] = batches.map((b, idx) => ({
      id: `evd-batch-${idx}-${b.batch_id}`,
      timestamp: b.created_at || '',
      actor: 'system',
      domain: 'evidence',
      action: `batch.${b.status?.toLowerCase() || 'created'}`,
      target: b.batch_id,
      status: b.status || '--',
      detail: `events: ${b.event_count}${b.block_number ? `, block: ${b.block_number}` : ''}`,
    }))
    allEntries.value.push(...entries)
  } else {
    sourceStatus.value[2] = { name: 'Evidence Batches', status: 'ERROR', tone: 'danger' }
    const msg = results[2].reason instanceof Error ? results[2].reason.message : String(results[2].reason)
    sourceErrors.value.push({ name: 'Evidence Batches', message: msg })
  }

  // Sort all entries by timestamp desc
  allEntries.value.sort((a, b) => {
    if (!a.timestamp && !b.timestamp) return 0
    if (!a.timestamp) return 1
    if (!b.timestamp) return -1
    return new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
  })
}

function inferDomainFromAction(action: string): string {
  const a = (action || '').toLowerCase()
  if (a.includes('release') || a.includes('ota')) return 'ota'
  if (a.includes('digital_key') || a.includes('authorization')) return 'digital_key'
  if (a.includes('v2x') || a.includes('candidate')) return 'v2x'
  if (a.includes('governance') || a.includes('entity') || a.includes('revoke') || a.includes('register')) return 'governance'
  if (a.includes('gateway')) return 'gateway'
  if (a.includes('evidence') || a.includes('anchor')) return 'evidence'
  return 'governance'
}

onMounted(() => {
  void refresh()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ua-left,
.ua-center,
.ua-right {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  @include custom-scrollbar;
}

.ua-topbar {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  flex-wrap: wrap;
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

.fallback-badge {
  padding: 2px 8px;
  border-radius: $radius-sm;
  border: 1px solid rgba($color-warning, 0.4);
  background: $color-warning-muted;
  color: $color-warning;
  font-size: 10px;
  font-family: $font-family-mono;
  letter-spacing: 0.04em;
}

.domain-chips {
  @include flex(row, flex-start, center, $wrap: wrap);
  gap: $spacing-xs;
}

.domain-chip {
  display: inline-flex;
  align-items: center;
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $text-secondary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;

  &:hover:not(.is-active) {
    border-color: rgba($color-primary, 0.3);
  }

  &.is-active {
    border-color: rgba($color-primary, 0.6);
    background: rgba($color-primary, 0.1);
    color: $text-primary;
  }

  &--ota.is-active { border-color: rgba($domain-ota, 0.6); background: rgba($domain-ota, 0.1); }
  &--digital_key.is-active { border-color: rgba($domain-digital-key, 0.6); background: rgba($domain-digital-key, 0.1); }
  &--v2x.is-active { border-color: rgba($domain-v2x, 0.6); background: rgba($domain-v2x, 0.1); }
  &--governance.is-active { border-color: rgba($domain-governance, 0.6); background: rgba($domain-governance, 0.1); }
  &--gateway.is-active { border-color: rgba($domain-gateway, 0.6); background: rgba($domain-gateway, 0.1); }
}

.domain-chip__count {
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  color: $text-muted;
}

.time-range-btns {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
}

.time-btn {
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $text-secondary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;

  &:hover:not(.is-active) {
    border-color: rgba($color-primary, 0.3);
  }

  &.is-active {
    border-color: rgba($color-primary, 0.6);
    background: rgba($color-primary, 0.1);
    color: $text-primary;
  }
}

.stat-grid {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.stat-item {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  font-size: $font-size-xs;
}

.stat-item__label {
  color: $text-tertiary;
}

.stat-item__value {
  color: $text-primary;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
}

.ua-center__loading {
  padding: $spacing-lg;
  text-align: center;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.ua-center__error {
  padding: $spacing-sm;
}

.source-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.source-item {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  font-size: $font-size-xs;
}

.source-item__name {
  flex: 1;
  color: $text-secondary;
  min-width: 0;
}

.source-note {
  margin-top: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-warning, 0.06);
  border: 1px solid rgba($color-warning, 0.15);
  font-size: $font-size-xs;
  color: $color-warning;
  line-height: 1.5;

  &--ok {
    background: rgba($color-success, 0.06);
    border-color: rgba($color-success, 0.15);
    color: $color-success;
  }
}

@keyframes spin { to { transform: rotate(360deg); } }
</style>
