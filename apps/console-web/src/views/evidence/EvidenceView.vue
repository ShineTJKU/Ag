<template>
  <DashboardLayout>
    <template #left>
      <div class="evidence__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">‹</span>
            <span>返回监控中心</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="refreshing"
            @click="onRefresh"
          >
            <span
              class="refresh-btn__icon"
              :class="{ 'is-spinning': refreshing }"
            >↻</span>
            <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <!-- 证据状态 -->
        <PanelCard
          title="证据状态"
          :extra="status ? `批次 ${formatNumber(status.batch_count)}` : ''"
        >
          <div
            v-if="status"
            class="status"
          >
            <div class="anchor-rate">
              <svg
                class="anchor-rate__ring"
                viewBox="0 0 120 120"
              >
                <circle
                  class="anchor-rate__track"
                  cx="60"
                  cy="60"
                  :r="CIRCLE_RADIUS"
                />
                <circle
                  class="anchor-rate__fill"
                  cx="60"
                  cy="60"
                  :r="CIRCLE_RADIUS"
                  :stroke-dasharray="CIRCLE_CIRCUMFERENCE"
                  :stroke-dashoffset="circleOffset"
                />
              </svg>
              <div class="anchor-rate__center">
                <div class="anchor-rate__num">
                  <span class="anchor-rate__value">{{ anchorRate }}</span>
                  <span class="anchor-rate__unit">%</span>
                </div>
                <span class="anchor-rate__label">锚定率</span>
              </div>
            </div>
            <div class="status__grid">
              <div class="info-item">
                <span class="info-item__label">事件总数</span>
                <span class="info-item__value info-item__value--mono">{{ formatNumber(status.total_events) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">待锚定</span>
                <span class="info-item__value info-item__value--mono info-item__value--warn">{{ formatNumber(status.pending_count) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">待回执</span>
                <span class="info-item__value info-item__value--mono info-item__value--warn">{{ formatNumber(pendingReceiptBatches.length) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">已锚定</span>
                <span class="info-item__value info-item__value--mono info-item__value--ok">{{ formatNumber(status.anchored_count) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">批次总数</span>
                <span class="info-item__value info-item__value--mono">{{ formatNumber(status.batch_count) }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">最近锚定时间</span>
                <span class="info-item__value">{{ formatTime(status.last_anchor_time) || '--' }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="skeleton-box"
          >
            <div class="skeleton skeleton--circle" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
        </PanelCard>

        <!-- 运维操作 -->
        <PanelCard title="运维操作">
          <div class="ops-grid">
            <button
              class="op-btn op-btn--primary"
              :class="{ 'is-loading': opBusy.batchAnchor }"
              :disabled="anyOpBusy"
              @click="onBatchAnchor"
            >
              <span class="op-btn__icon">⛓</span>
              <span>批量锚定</span>
              <span
                v-if="opBusy.batchAnchor"
                class="op-btn__spinner"
              >↻</span>
            </button>
            <button
              class="op-btn op-btn--warning"
              :class="{ 'is-loading': opBusy.recoverPending }"
              :disabled="anyOpBusy"
              @click="onRecoverPending"
            >
              <span class="op-btn__icon">⚕</span>
              <span>恢复待锚定</span>
              <span
                v-if="opBusy.recoverPending"
                class="op-btn__spinner"
              >↻</span>
            </button>
            <button
              class="op-btn op-btn--info"
              :class="{ 'is-loading': opBusy.verifyChain }"
              :disabled="anyOpBusy"
              @click="onVerifyChain"
            >
              <span class="op-btn__icon">✓</span>
              <span>链完整性校验</span>
              <span
                v-if="opBusy.verifyChain"
                class="op-btn__spinner"
              >↻</span>
            </button>
            <button
              class="op-btn op-btn--danger"
              :class="{ 'is-loading': opBusy.tamperCheck }"
              :disabled="anyOpBusy"
              @click="onTamperCheck"
            >
              <span class="op-btn__icon">⚠</span>
              <span>篡改检测</span>
              <span
                v-if="opBusy.tamperCheck"
                class="op-btn__spinner"
              >↻</span>
            </button>
            <button
              class="op-btn op-btn--secondary op-btn--full"
              :class="{ 'is-loading': opBusy.submitTest }"
              :disabled="anyOpBusy"
              @click="onSubmitTestEvent"
            >
              <span class="op-btn__icon">＋</span>
              <span>提交测试事件</span>
              <span
                v-if="opBusy.submitTest"
                class="op-btn__spinner"
              >↻</span>
            </button>
          </div>

          <!-- 操作结果反馈 -->
          <transition name="op-result-fade">
            <div
              v-if="opResult"
              class="op-result"
              :class="`op-result--${opResult.type}`"
            >
              <span class="op-result__icon">{{ opResult.type === 'success' ? '✓' : opResult.type === 'warning' ? '⚠' : '✕' }}</span>
              <span class="op-result__msg">{{ opResult.msg }}</span>
              <button
                class="op-result__close"
                @click="opResult = null"
              >
                ×
              </button>
            </div>
          </transition>
        </PanelCard>

        <!-- 事件过滤器 -->
        <PanelCard title="筛选">
          <div class="filter-form">
            <div class="filter-field">
              <label class="filter-label">锚定状态</label>
              <div class="filter-pills">
                <button
                  v-for="s in ALL_ANCHOR_STATUS"
                  :key="s"
                  class="filter-pill"
                  :class="{ 'is-active': filterStatus.includes(s) }"
                  @click="toggleFilterStatus(s)"
                >
                  {{ s }}
                </button>
              </div>
            </div>
            <div class="filter-field">
              <label class="filter-label">模块关键词</label>
              <input
                v-model="filterModule"
                class="filter-input"
                placeholder="如 ota, v2x, digital_key..."
                type="text"
              >
            </div>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="evidence__center">
        <PanelCard
          title="证据事件"
          :extra="`${formatNumber(displayEvents.length)} / ${formatNumber(filteredEvents.length)} / ${formatNumber(events.length)}`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="displayEvents.length"
            class="event-timeline"
          >
            <div
              v-for="evt in displayEvents"
              :key="evt.evidence_id"
              class="event-timeline__item"
              :class="{ 'is-expanded': expandedId === evt.evidence_id }"
            >
              <div
                class="event-timeline__dot"
                :class="`event-timeline__dot--${anchorStatusColor(evt.anchor_status)}`"
              />
              <div
                class="event-timeline__card"
                @click="toggleExpand(evt.evidence_id)"
              >
                <div class="event-timeline__header">
                  <span
                    class="event-timeline__type"
                    :title="evt.event_type"
                  >{{ evt.event_type }}</span>
                  <div class="event-timeline__header-right">
                    <span
                      class="badge"
                      :class="`badge--${anchorStatusColor(evt.anchor_status)}`"
                    >{{ evt.anchor_status }}</span>
                    <span
                      class="event-timeline__chevron"
                      :class="{ 'is-open': expandedId === evt.evidence_id }"
                    >›</span>
                  </div>
                </div>
                <div class="event-timeline__body">
                  <div class="event-timeline__row">
                    <span class="event-timeline__tag">模块</span>
                    <span
                      class="event-timeline__text"
                      :title="evt.module"
                    >{{ evt.module || '--' }}</span>
                  </div>
                  <div class="event-timeline__row">
                    <span class="event-timeline__tag">动作</span>
                    <span
                      class="event-timeline__text"
                      :title="evt.action"
                    >{{ evt.action }}</span>
                  </div>
                </div>
                <div class="event-timeline__footer">
                  <span
                    class="event-timeline__hash"
                    :title="evt.event_hash"
                  >{{ truncateHash(evt.event_hash) }}</span>
                  <span class="event-timeline__time">{{ formatTime(evt.created_at) }}</span>
                </div>
                <!-- payload 展开 -->
                <transition name="payload-expand">
                  <div
                    v-if="expandedId === evt.evidence_id"
                    class="event-timeline__payload"
                  >
                    <div class="payload-row">
                      <span class="payload-label">证据 ID</span>
                      <span class="payload-value payload-value--mono">{{ evt.evidence_id }}</span>
                    </div>
                    <div
                      v-if="evt.prev_event_hash"
                      class="payload-row"
                    >
                      <span class="payload-label">上一哈希</span>
                      <span class="payload-value payload-value--mono">{{ truncateHash(evt.prev_event_hash, 16, 8) }}</span>
                    </div>
                    <div
                      v-if="evt.anchored_at"
                      class="payload-row"
                    >
                      <span class="payload-label">锚定时间</span>
                      <span class="payload-value">{{ formatTime(evt.anchored_at) }}</span>
                    </div>
                    <div
                      v-if="evt.payload && Object.keys(evt.payload).length"
                      class="payload-section"
                    >
                      <span class="payload-section__title">Payload</span>
                      <pre class="payload-pre">{{ JSON.stringify(evt.payload, null, 2) }}</pre>
                    </div>
                    <div class="payload-actions">
                      <button
                        class="payload-detail-btn"
                        :disabled="detailLoadingId === evt.evidence_id"
                        @click.stop="onLoadDetail(evt.evidence_id)"
                      >
                        {{ detailLoadingId === evt.evidence_id ? '加载中...' : '加载完整详情' }}
                      </button>
                      <button
                        class="payload-detail-btn payload-detail-btn--merkle"
                        :disabled="!findBatchIdForEvent(evt.evidence_id)"
                        :title="findBatchIdForEvent(evt.evidence_id) ? '' : 'Cannot determine batch_id from event context'"
                        @click.stop="openProofDrawer(findBatchIdForEvent(evt.evidence_id), evt.evidence_id)"
                      >
                        View Proof
                      </button>
                    </div>
                    <div
                      v-if="detailData && detailId === evt.evidence_id"
                      class="payload-section"
                    >
                      <span class="payload-section__title">完整详情 (API)</span>
                      <pre class="payload-pre">{{ JSON.stringify(detailData, null, 2) }}</pre>
                    </div>
                    <div
                      v-if="detailError && detailId === evt.evidence_id"
                      class="payload-error"
                    >
                      {{ detailError }}
                    </div>
                  </div>
                </transition>
              </div>
            </div>

            <!-- 加载更多 -->
            <button
              v-if="filteredEvents.length > PAGE_SIZE * page"
              class="load-more-btn"
              @click="page++"
            >
              加载更多 ({{ filteredEvents.length - PAGE_SIZE * page }} 条剩余)
            </button>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无证据事件
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="evidence__right">
        <!-- 3D 缩略预览：实时链上状态（点睛，不与圆环图打架） -->
        <Mini3DSceneCard
          :status="mini3dStatus"
          :status-text="mini3dStatusText"
          :caption="mini3dCaption"
          :expand-query="{ demoMode: 'ota', phase: 'EVIDENCE_HASH_CHAIN' }"
          @expand="onMini3dExpand"
        />

        <PanelCard
          title="待锚定事件"
          :extra="`${formatNumber(pendingEvents.length)} 条`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="pendingEvents.length"
            class="pending-list"
          >
            <div
              v-for="evt in pendingEvents"
              :key="evt.evidence_id"
              class="pending-list__item"
            >
              <div class="pending-list__header">
                <span
                  class="pending-list__type"
                  :title="evt.event_type"
                >{{ evt.event_type }}</span>
                <span class="pending-list__time">{{ formatTime(evt.created_at) }}</span>
              </div>
              <div
                class="pending-list__id"
                :title="evt.evidence_id"
              >
                {{ truncateHash(evt.evidence_id, 10, 8) }}
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无待锚定事件
          </div>
        </PanelCard>

        <PanelCard
          title="链上回执闭环"
          :extra="`${formatNumber(pendingReceiptBatches.length)} 待回执`"
        >
          <div class="receipt-summary">
            <div class="receipt-summary__item">
              <span>已提交待确认</span>
              <strong>{{ formatNumber(pendingReceiptBatches.length) }}</strong>
            </div>
            <div class="receipt-summary__item">
              <span>异常批次</span>
              <strong>{{ formatNumber(exceptionBatches.length) }}</strong>
            </div>
          </div>
          <div
            v-if="pendingReceiptBatches.length"
            class="receipt-list"
          >
            <div
              v-for="batch in pendingReceiptBatches.slice(0, 6)"
              :key="`${batch.batch_id}-receipt`"
              class="receipt-list__item"
            >
              <span
                class="receipt-list__id"
                :title="batch.batch_id"
              >{{ truncateHash(batch.batch_id, 10, 8) }}</span>
              <span
                class="receipt-list__tx"
                :title="batch.tx_hash || ''"
              >{{ batch.tx_hash ? truncateHash(batch.tx_hash, 10, 8) : 'NO_TX_HASH' }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无待回执批次
          </div>
        </PanelCard>

        <PanelCard
          title="证据批次"
          :extra="`${formatNumber(batches.length)} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="batches.length"
            class="batch-list"
          >
            <div
              v-for="batch in batches"
              :key="batch.batch_id"
              class="batch-list__item"
            >
              <div
                class="batch-list__header"
                style="cursor:pointer"
                @click="toggleBatchExpand(batch.batch_id)"
              >
                <span
                  class="batch-list__id"
                  :title="batch.batch_id"
                >{{ truncateHash(batch.batch_id, 10, 8) }}</span>
                <div class="batch-list__header-badges">
                  <span
                    v-if="isBatchLegacy(batch)"
                    class="batch-list__legacy-tag"
                  >LEGACY</span>
                  <span
                    v-else-if="batch.merkle_root && batch.merkle_root !== batch.batch_root"
                    class="batch-list__merkle-tag"
                  >TRUE MERKLE</span>
                  <span
                    class="badge"
                    :class="`badge--${batchStatusColor(batch.status)}`"
                  >{{ batch.status }}</span>
                  <span
                    class="batch-list__chevron"
                    :class="{ 'is-open': expandedBatchId === batch.batch_id }"
                  >›</span>
                </div>
              </div>
              <div class="batch-list__row">
                <span class="batch-list__label">事件数</span>
                <span class="batch-list__value batch-list__value--mono">{{ formatNumber(batch.event_count) }}</span>
              </div>
              <div class="batch-list__row">
                <span class="batch-list__label">batch_root</span>
                <HashText
                  :value="batch.batch_root"
                  :head="10"
                  :tail="8"
                />
              </div>
              <div
                v-if="batch.merkle_root && batch.merkle_root !== batch.batch_root"
                class="batch-list__row"
              >
                <span class="batch-list__label">merkle_root</span>
                <HashText
                  :value="batch.merkle_root"
                  :head="10"
                  :tail="8"
                />
              </div>
              <div class="batch-list__row">
                <span class="batch-list__label">交易哈希</span>
                <HashText
                  v-if="batch.tx_hash"
                  :value="batch.tx_hash"
                  :head="10"
                  :tail="8"
                />
                <span
                  v-else
                  class="batch-list__value batch-list__value--mono"
                >--</span>
              </div>
              <div class="batch-list__row">
                <span class="batch-list__label">区块号</span>
                <span class="batch-list__value batch-list__value--mono">{{ batch.block_number !== null ? formatNumber(batch.block_number) : '--' }}</span>
              </div>
              <div class="batch-list__footer">
                {{ formatTime(batch.created_at) }}
              </div>

              <!-- Expanded: Integrity Panel -->
              <transition name="payload-expand">
                <div
                  v-if="expandedBatchId === batch.batch_id"
                  class="batch-list__integrity"
                >
                  <EvidenceIntegrityPanel :batch="batch" />
                </div>
              </transition>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无证据批次
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>

  <!-- Merkle Proof Drawer (teleported to body) -->
  <ProofDrawer
    :visible="proofDrawerVisible"
    :batch-id="proofDrawerBatchId"
    :evidence-id="proofDrawerEvidenceId"
    @close="proofDrawerVisible = false"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import Mini3DSceneCard from '@/components/common/Mini3DSceneCard.vue'
import HashText from '@/components/common/HashText.vue'
import ProofDrawer from '@/components/common/ProofDrawer.vue'
import EvidenceIntegrityPanel from '@/components/common/EvidenceIntegrityPanel.vue'
import { useEvidenceStore } from '@/stores/evidence.store'
import { formatTime, formatNumber } from '@/utils/format'
import * as evidenceApi from '@/api/evidence'
import type { EvidenceAnchorStatus, EvidenceBatchStatus } from '@/types/api/evidence'

const router = useRouter()
const evidenceStore = useEvidenceStore()

// ─── Mini 3D 状态派生 ───────────────────────────
const failedCount = computed(
  () => events.value.filter((e) => e.anchor_status === 'FAILED').length,
)
const mini3dStatus = computed<'idle' | 'running' | 'success' | 'warning' | 'danger'>(() => {
  if (!status.value) return 'idle'
  if (failedCount.value > 0) return 'danger'
  if (pendingEvents.value.length > 50) return 'warning'
  if (anchorRate.value >= 95) return 'success'
  return 'running'
})
const mini3dStatusText = computed(() => {
  if (mini3dStatus.value === 'success') return '健康'
  if (mini3dStatus.value === 'warning') return '积压'
  if (mini3dStatus.value === 'danger') return '失败'
  if (mini3dStatus.value === 'running') return '运行中'
  return '空闲'
})
const mini3dCaption = computed(() => {
  if (!status.value) return '加载中…'
  return `锚定率 ${anchorRate.value}% · 批次 ${formatNumber(status.value.batch_count)}`
})
function onMini3dExpand(query?: Record<string, string>) {
  router.push({ path: '/dashboard', query })
}

const loading = ref(true)
const refreshing = ref(false)
const expandedId = ref<string | null>(null)
const detailLoadingId = ref<string | null>(null)
const detailId = ref<string | null>(null)
const detailData = ref<Record<string, unknown> | null>(null)
const detailError = ref<string | null>(null)
const filterModule = ref('')
const filterStatus = ref<EvidenceAnchorStatus[]>([])
const page = ref(1)
const PAGE_SIZE = 20

// ─── Merkle Proof Drawer state ─────────────────────
const proofDrawerVisible = ref(false)
const proofDrawerBatchId = ref('')
const proofDrawerEvidenceId = ref('')

// ─── Batch expansion state (for integrity panel) ─────
const expandedBatchId = ref<string | null>(null)

const ALL_ANCHOR_STATUS: EvidenceAnchorStatus[] = ['LOCAL_ONLY', 'UPLOADED', 'BATCHED', 'PENDING_RECEIPT', 'ANCHORED', 'FAILED', 'CHAIN_UNAVAILABLE']

const status = computed(() => evidenceStore.status)
const events = computed(() => evidenceStore.events)
const batches = computed(() => evidenceStore.batches)
const pendingEvents = computed(() => evidenceStore.pendingEvents)
const anchorRate = computed(() => evidenceStore.anchorRate)
const pendingReceiptBatches = computed(() => batches.value.filter((batch) => batch.status === 'PENDING_RECEIPT'))
const exceptionBatches = computed(() => batches.value.filter((batch) => ['FAILED', 'CHAIN_UNAVAILABLE', 'MOCK_ONLY'].includes(batch.status)))

const filteredEvents = computed(() => {
  let list = events.value
  if (filterStatus.value.length) {
    list = list.filter(e => filterStatus.value.includes(e.anchor_status))
  }
  if (filterModule.value.trim()) {
    const kw = filterModule.value.trim().toLowerCase()
    list = list.filter(e =>
      (e.module || '').toLowerCase().includes(kw) ||
      (e.event_type || '').toLowerCase().includes(kw)
    )
  }
  return list
})
const displayEvents = computed(() => filteredEvents.value.slice(0, PAGE_SIZE * page.value))

const CIRCLE_RADIUS = 54
const CIRCLE_CIRCUMFERENCE = 2 * Math.PI * CIRCLE_RADIUS
const circleOffset = computed(() => CIRCLE_CIRCUMFERENCE * (1 - anchorRate.value / 100))

const ANCHOR_STATUS_COLOR: Record<EvidenceAnchorStatus, string> = {
  LOCAL_ONLY: 'warning',
  UPLOADED: 'primary',
  PENDING: 'warning',
  BATCHED: 'primary',
  PENDING_RECEIPT: 'warning',
  ANCHORED: 'success',
  FAILED: 'danger',
  CHAIN_UNAVAILABLE: 'danger',
  HASH_CHAIN_BROKEN: 'danger',
  MOCK_ONLY: 'warning'
}
const BATCH_STATUS_COLOR: Record<EvidenceBatchStatus, string> = {
  BATCHED: 'primary',
  TX_SUBMITTED: 'warning',
  PENDING_RECEIPT: 'warning',
  ANCHORED: 'success',
  FAILED: 'danger',
  CHAIN_UNAVAILABLE: 'danger',
  MOCK_ONLY: 'warning'
}

function anchorStatusColor(s: EvidenceAnchorStatus): string { return ANCHOR_STATUS_COLOR[s] ?? 'info' }
function batchStatusColor(s: EvidenceBatchStatus): string { return BATCH_STATUS_COLOR[s] ?? 'info' }
function truncateHash(hash: string | null | undefined, head = 10, tail = 6): string {
  if (!hash) return '--'
  if (hash.length <= head + tail) return hash
  return `${hash.slice(0, head)}...${hash.slice(-tail)}`
}
function toggleExpand(id: string) { expandedId.value = expandedId.value === id ? null : id }
function toggleFilterStatus(s: EvidenceAnchorStatus) {
  const idx = filterStatus.value.indexOf(s)
  if (idx >= 0) filterStatus.value.splice(idx, 1)
  else filterStatus.value.push(s)
  page.value = 1
}
function goBack() { router.push('/dashboard') }

function openProofDrawer(batchId: string, evidenceId: string) {
  proofDrawerBatchId.value = batchId
  proofDrawerEvidenceId.value = evidenceId
  proofDrawerVisible.value = true
}

function toggleBatchExpand(batchId: string) {
  expandedBatchId.value = expandedBatchId.value === batchId ? null : batchId
}

function isBatchLegacy(batch: { is_legacy_merkle: boolean; merkle_root: string; batch_root: string }): boolean {
  return batch.is_legacy_merkle || batch.merkle_root === batch.batch_root || !batch.merkle_root
}

/**
 * Find the batch_id for an event by matching anchored_at time proximity.
 * Backend does not include batch_id in the event model.
 * When called from batch context, returns the batch_id directly.
 */
function findBatchIdForEvent(evidenceId: string): string {
  // Events don't have batch_id in the backend model.
  // Proof drawer requires batch_id — operator should use batch expand panel.
  // For now, try to find the most recent ANCHORED batch as fallback.
  const anchoredBatches = batches.value.filter(b => b.status === 'ANCHORED')
  if (anchoredBatches.length === 1) return anchoredBatches[0].batch_id
  // If multiple anchored batches, cannot determine — return empty
  // The integrity panel on each batch handles proof per-batch
  return ''
}

async function onLoadDetail(evidenceId: string): Promise<void> {
  if (detailLoadingId.value) return
  detailLoadingId.value = evidenceId
  detailId.value = evidenceId
  detailData.value = null
  detailError.value = null
  try {
    const result = await evidenceApi.getEvidenceDetail(evidenceId)
    detailData.value = result as unknown as Record<string, unknown>
  } catch (e: any) {
    detailError.value = `加载详情失败: ${e.message || '未知错误'}`
  } finally {
    detailLoadingId.value = null
  }
}

// ─── 运维操作 ───────────────────────────────────────────
interface OpResult { type: 'success' | 'warning' | 'error'; msg: string }
const opResult = ref<OpResult | null>(null)
const opBusy = reactive({
  batchAnchor: false,
  recoverPending: false,
  verifyChain: false,
  tamperCheck: false,
  submitTest: false,
})
const anyOpBusy = computed(() => Object.values(opBusy).some(Boolean))

function setOpResult(type: OpResult['type'], msg: string) {
  opResult.value = { type, msg }
  if (type === 'success') setTimeout(() => { opResult.value = null }, 6000)
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try {
    await Promise.allSettled([
      evidenceStore.refreshStatus(),
      evidenceStore.loadEvents(),
      evidenceStore.loadBatches(),
      evidenceStore.loadPending()
    ])
  } finally { refreshing.value = false }
}

async function onBatchAnchor(): Promise<void> {
  opBusy.batchAnchor = true
  opResult.value = null
  try {
    const batch = await evidenceApi.batchAnchor()
    setOpResult('success', `批量锚定完成：批次 ${batch.batch_id.slice(0, 12)}...，共 ${batch.event_count} 个事件`)
    await Promise.allSettled([evidenceStore.loadStatus(), evidenceStore.loadBatches(), evidenceStore.loadPending()])
  } catch (e: any) {
    setOpResult('error', `批量锚定失败：${e.message}`)
  } finally { opBusy.batchAnchor = false }
}

async function onRecoverPending(): Promise<void> {
  opBusy.recoverPending = true
  opResult.value = null
  try {
    const res = await evidenceApi.recoverPending()
    setOpResult('success', `恢复完成：已恢复 ${res.recovered} 个待锚定事件`)
    await Promise.allSettled([evidenceStore.loadStatus(), evidenceStore.loadPending()])
  } catch (e: any) {
    setOpResult('error', `恢复失败：${e.message}`)
  } finally { opBusy.recoverPending = false }
}

async function onVerifyChain(): Promise<void> {
  opBusy.verifyChain = true
  opResult.value = null
  try {
    const result = await evidenceApi.verifyChain()
    setOpResult(
      result.valid ? 'success' : 'warning',
      result.valid
        ? `链完整性校验通过，不匹配 ${result.mismatches} 处`
        : `链完整性异常：${result.mismatches} 处哈希不匹配`
    )
  } catch (e: any) {
    setOpResult('error', `校验失败：${e.message}`)
  } finally { opBusy.verifyChain = false }
}

async function onTamperCheck(): Promise<void> {
  opBusy.tamperCheck = true
  opResult.value = null
  try {
    const result = await evidenceApi.tamperCheck()
    setOpResult(
      result.tampered ? 'warning' : 'success',
      result.tampered
        ? `⚠ 检测到篡改：${result.events.length} 个事件被篡改`
        : '防篡改检测通过，证据链完整'
    )
  } catch (e: any) {
    setOpResult('error', `篡改检测失败：${e.message}`)
  } finally { opBusy.tamperCheck = false }
}

async function onSubmitTestEvent(): Promise<void> {
  opBusy.submitTest = true
  opResult.value = null
  try {
    const evt = await evidenceApi.submitEvent({
      entity_type: 'test',
      event_type: 'MANUAL_AUDIT',
      data: { source: 'console_operator', note: 'Manual test event from ops panel', ts: Date.now() }
    })
    setOpResult('success', `测试事件已提交：${evt.evidence_id.slice(0, 16)}...`)
    await evidenceStore.loadEvents()
    await evidenceStore.loadStatus()
  } catch (e: any) {
    setOpResult('error', `提交失败：${e.message}`)
  } finally { opBusy.submitTest = false }
}

onMounted(async () => {
  loading.value = true
  try {
    await Promise.allSettled([
      evidenceStore.loadStatus(),
      evidenceStore.loadEvents(),
      evidenceStore.loadBatches(),
      evidenceStore.loadPending()
    ])
  } finally { loading.value = false }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.evidence {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
    height: 100%;
    padding: $spacing-sm;
    overflow-y: auto;
    @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.back-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-primary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); @include box-glow($color-primary, 0.3); }
}

.refresh-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-success;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); @include box-glow($color-success, 0.3); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.status {
  @include flex(column, flex-start, stretch);
  gap: $spacing-md;
}

.anchor-rate {
  position: relative;
  @include flex-center;
  width: 140px;
  height: 140px;
  margin: 0 auto;
  &__ring { width: 100%; height: 100%; transform: rotate(-90deg); }
  &__track { fill: none; stroke: rgba($color-primary, 0.12); stroke-width: 6; }
  &__fill {
    fill: none;
    stroke: $color-primary;
    stroke-width: 6;
    stroke-linecap: round;
    transition: stroke-dashoffset 0.6s ease;
    filter: drop-shadow(0 0 6px rgba($color-primary, 0.6));
  }
  &__center { @include absolute-center; @include flex(column, center, center); gap: 2px; }
  &__num { @include flex(row, baseline, center); gap: 2px; }
  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-2xl;
    font-weight: 700;
    color: $color-primary;
    @include text-glow($color-primary, 0.4);
    line-height: 1;
  }
  &__unit { font-size: $font-size-sm; color: $color-primary; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; letter-spacing: 1px; }
}

.status__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs $spacing-md;
}

.info-item {
  @include flex(column, flex-start, flex-start);
  gap: 2px;
  min-width: 0;
  &--full { grid-column: 1 / -1; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-size: $font-size-sm;
    color: $text-secondary;
    @include text-ellipsis(1);
    max-width: 100%;
    &--mono { font-family: $font-family-mono; }
    &--warn { color: $color-warning; }
    &--ok { color: $color-success; }
  }
}

// ── 运维操作 ──
.ops-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
}

.op-btn {
  @include flex(row, center, center);
  gap: $spacing-xs;
  padding: $spacing-sm $spacing-xs;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;
  border: 1px solid transparent;
  position: relative;
  overflow: hidden;
  &--full { grid-column: 1 / -1; }

  &__icon { font-size: $font-size-sm; }
  &__spinner {
    display: inline-block;
    animation: spin 0.7s linear infinite;
    margin-left: auto;
    font-size: $font-size-sm;
  }

  &--primary {
    background: rgba($color-primary, 0.1);
    border-color: rgba($color-primary, 0.35);
    color: $color-primary;
    &:hover:not(:disabled) { background: rgba($color-primary, 0.2); @include box-glow($color-primary, 0.3); }
  }
  &--warning {
    background: rgba($color-warning, 0.08);
    border-color: rgba($color-warning, 0.35);
    color: $color-warning;
    &:hover:not(:disabled) { background: rgba($color-warning, 0.18); @include box-glow($color-warning, 0.3); }
  }
  &--info {
    background: rgba($color-info, 0.08);
    border-color: rgba($color-info, 0.35);
    color: $color-info;
    &:hover:not(:disabled) { background: rgba($color-info, 0.18); @include box-glow($color-info, 0.3); }
  }
  &--danger {
    background: rgba($color-danger, 0.08);
    border-color: rgba($color-danger, 0.35);
    color: $color-danger;
    &:hover:not(:disabled) { background: rgba($color-danger, 0.18); @include box-glow($color-danger, 0.3); }
  }
  &--secondary {
    background: rgba(255,255,255,0.04);
    border-color: $border-color;
    color: $text-secondary;
    &:hover:not(:disabled) { background: rgba(255,255,255,0.08); }
  }
  &:disabled { opacity: 0.45; cursor: not-allowed; }
  &.is-loading { cursor: wait; }
}

.op-result {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  margin-top: $spacing-xs;
  border: 1px solid;
  &--success { background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); color: $color-success; }
  &--warning { background: rgba($color-warning, 0.08); border-color: rgba($color-warning, 0.3); color: $color-warning; }
  &--error { background: rgba($color-danger, 0.08); border-color: rgba($color-danger, 0.3); color: $color-danger; }
  &__icon { font-size: $font-size-sm; flex-shrink: 0; }
  &__msg { flex: 1; line-height: 1.4; word-break: break-all; font-family: $font-family-mono; }
  &__close { background: none; border: none; color: inherit; cursor: pointer; opacity: 0.6; font-size: $font-size-sm; padding: 0 2px; &:hover { opacity: 1; } }
}

.op-result-fade-enter-active, .op-result-fade-leave-active { transition: opacity 0.25s, transform 0.25s; }
.op-result-fade-enter-from, .op-result-fade-leave-to { opacity: 0; transform: translateY(-6px); }

// ── 过滤器 ──
.filter-form { @include flex(column, flex-start, stretch); gap: $spacing-sm; }
.filter-field { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.filter-label { font-size: $font-size-xs; color: $text-tertiary; }
.filter-pills { @include flex(row, flex-start, center); flex-wrap: wrap; gap: 4px; }
.filter-pill {
  padding: 2px 8px;
  border-radius: $radius-full;
  font-size: 10px;
  cursor: pointer;
  background: rgba(255,255,255,0.04);
  border: 1px solid $border-color;
  color: $text-tertiary;
  transition: $transition-base;
  &.is-active { background: rgba($color-primary, 0.15); border-color: rgba($color-primary, 0.5); color: $color-primary; }
  &:hover:not(.is-active) { background: rgba(255,255,255,0.08); }
}
.filter-input {
  background: rgba(255,255,255,0.03);
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  padding: $spacing-xs $spacing-sm;
  color: $text-secondary;
  font-size: $font-size-xs;
  font-family: $font-family-mono;
  outline: none;
  transition: $transition-base;
  &:focus { border-color: rgba($color-primary, 0.5); background: rgba($color-primary, 0.04); }
  &::placeholder { color: $text-disabled; }
}

// ── 事件时间轴 ──
.event-timeline {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  max-height: 100%;
  overflow-y: auto;
  @include custom-scrollbar;
  &__item {
    @include flex(row, flex-start, flex-start);
    gap: $spacing-sm;
    position: relative;
    padding-bottom: $spacing-sm;
    &::before {
      content: '';
      position: absolute;
      left: 4px;
      top: 18px;
      bottom: 0;
      width: 2px;
      background: linear-gradient(to bottom, $border-color, transparent);
    }
    &:last-child { padding-bottom: 0; &::before { display: none; } }
  }
  &__dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    margin-top: 4px;
    flex-shrink: 0;
    z-index: 1;
    background: $color-primary;
    @include box-glow($color-primary, 0.5);
    &--warning { background: $color-warning; @include box-glow($color-warning, 0.5); }
    &--primary { background: $color-primary; @include box-glow($color-primary, 0.5); }
    &--success { background: $color-success; @include box-glow($color-success, 0.5); }
    &--partial { background: #FFA500; @include box-glow(#FFA500, 0.5); }
    &--danger { background: $color-danger; @include box-glow($color-danger, 0.5); }
  }
  &__card {
    flex: 1;
    min-width: 0;
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
    padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
    transition: $transition-base;
    cursor: pointer;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__header-right { @include flex(row, flex-end, center); gap: $spacing-xs; flex-shrink: 0; }
  &__type { font-size: $font-size-sm; font-weight: 600; color: $color-primary; @include text-ellipsis(1); }
  &__chevron {
    font-size: $font-size-lg;
    color: $text-tertiary;
    transform: rotate(0deg);
    transition: transform 0.2s;
    line-height: 1;
    &.is-open { transform: rotate(90deg); }
  }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; }
  &__row { @include flex(row, flex-start, flex-start); gap: $spacing-xs; min-width: 0; }
  &__tag {
    font-size: 10px;
    color: $text-tertiary;
    padding: 1px 4px;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    flex-shrink: 0;
    line-height: 1.4;
  }
  &__text { font-size: $font-size-xs; color: $text-secondary; @include text-ellipsis(1); min-width: 0; }
  &__footer { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__hash { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; @include text-ellipsis(1); }
  &__time { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; }
  &__payload {
    margin-top: $spacing-xs;
    padding-top: $spacing-xs;
    border-top: 1px solid rgba($color-primary, 0.15);
  }
}

.payload-expand-enter-active, .payload-expand-leave-active { transition: opacity 0.2s, max-height 0.25s ease; max-height: 400px; overflow: hidden; }
.payload-expand-enter-from, .payload-expand-leave-to { opacity: 0; max-height: 0; }

.payload-row {
  @include flex(row, flex-start, flex-start);
  gap: $spacing-xs;
  margin-bottom: 4px;
}
.payload-label { font-size: 10px; color: $text-tertiary; flex-shrink: 0; width: 64px; padding-top: 1px; }
.payload-value {
  font-size: $font-size-xs;
  color: $text-secondary;
  word-break: break-all;
  &--mono { font-family: $font-family-mono; color: $color-primary; }
}
.payload-section {
  margin-top: $spacing-xs;
  &__title { font-size: 10px; color: $text-tertiary; text-transform: uppercase; letter-spacing: 1px; }
}
.payload-actions {
  margin-top: $spacing-xs;
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
}
.payload-detail-btn {
  padding: 3px $spacing-sm;
  font-size: 10px;
  background: rgba($color-primary, 0.08);
  border: 1px solid rgba($color-primary, 0.3);
  border-radius: $radius-sm;
  color: $color-primary;
  cursor: pointer;
  transition: $transition-base;
  &:hover:not(:disabled) { background: rgba($color-primary, 0.18); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
  &--merkle {
    background: rgba($color-success, 0.06);
    border-color: rgba($color-success, 0.3);
    color: $color-success;
    &:hover { background: rgba($color-success, 0.15); }
  }
}
.payload-error {
  margin-top: $spacing-xs;
  padding: $spacing-xs;
  font-size: 10px;
  color: $color-danger;
  background: rgba($color-danger, 0.06);
  border-radius: $radius-sm;
}
.payload-pre {
  margin: 4px 0 0;
  padding: $spacing-xs;
  background: rgba(0,0,0,0.3);
  border-radius: $radius-sm;
  font-family: $font-family-mono;
  font-size: 10px;
  color: $color-primary;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 180px;
  overflow-y: auto;
  @include custom-scrollbar;
}

.load-more-btn {
  width: 100%;
  padding: $spacing-sm;
  background: rgba(255,255,255,0.03);
  border: 1px dashed $border-color;
  border-radius: $radius-sm;
  color: $text-tertiary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &:hover { background: rgba($color-primary, 0.06); border-color: rgba($color-primary, 0.3); color: $color-primary; }
}

.pending-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: 2px;
    padding: $spacing-sm;
    background: rgba($color-warning, 0.04);
    border-radius: $radius-sm;
    border-left: 2px solid rgba($color-warning, 0.4);
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__type { font-size: $font-size-sm; color: $color-warning; font-weight: 600; @include text-ellipsis(1); }
  &__time { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; @include text-ellipsis(1); }
}

.receipt-summary {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
  margin-bottom: $spacing-xs;

  &__item {
    @include flex(column, center, center);
    gap: 3px;
    padding: $spacing-sm;
    border: 1px solid rgba($color-warning, 0.18);
    border-radius: $radius-sm;
    background: rgba($color-warning, 0.035);

    span {
      color: $text-tertiary;
      font-size: $font-size-xs;
    }

    strong {
      color: $color-warning;
      font-family: $font-family-mono;
      font-size: $font-size-lg;
    }
  }
}

.receipt-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;

  &__item {
    @include flex(row, space-between, center);
    gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm;
    border-left: 2px solid rgba($color-warning, 0.45);
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.025);
  }

  &__id,
  &__tx {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    @include text-ellipsis(1);
  }

  &__id {
    color: $text-secondary;
    min-width: 0;
  }

  &__tx {
    color: $color-warning;
    flex-shrink: 0;
  }
}

.batch-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: 2px;
    padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__header-badges { @include flex(row, flex-end, center); gap: $spacing-xs; flex-shrink: 0; }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; @include text-ellipsis(1); min-width: 0; }
  &__chevron {
    font-size: $font-size-lg;
    color: $text-tertiary;
    transform: rotate(0deg);
    transition: transform 0.2s;
    line-height: 1;
    &.is-open { transform: rotate(90deg); }
  }
  &__legacy-tag {
    font-size: 10px;
    font-weight: 700;
    font-family: $font-family-mono;
    color: $color-warning;
    padding: 1px 6px;
    background: rgba($color-warning, 0.1);
    border: 1px solid rgba($color-warning, 0.3);
    border-radius: $radius-xs;
  }
  &__merkle-tag {
    font-size: 10px;
    font-weight: 700;
    font-family: $font-family-mono;
    color: $color-success;
    padding: 1px 6px;
    background: rgba($color-success, 0.08);
    border: 1px solid rgba($color-success, 0.3);
    border-radius: $radius-xs;
  }
  &__row { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; }
  &__value {
    font-size: $font-size-xs;
    color: $text-secondary;
    @include text-ellipsis(1);
    min-width: 0;
    text-align: right;
    &--mono { font-family: $font-family-mono; }
  }
  &__footer { font-size: $font-size-xs; color: $text-tertiary; padding-top: 2px; }
  &__integrity {
    margin-top: $spacing-sm;
    padding-top: $spacing-sm;
    border-top: 1px solid $border-color;
  }
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px $spacing-sm;
  font-size: $font-size-xs;
  border: 1px solid;
  border-radius: $radius-full;
  white-space: nowrap;
  background: rgba(255, 255, 255, 0.03);
  flex-shrink: 0;
  font-family: $font-family-mono;
  &--warning { color: $color-warning; border-color: rgba($color-warning, 0.4); }
  &--primary { color: $color-primary; border-color: rgba($color-primary, 0.4); }
  &--success { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--partial { color: #FFA500; border-color: rgba(#FFA500, 0.4); }
  &--danger { color: $color-danger; border-color: rgba($color-danger, 0.4); }
  &--info { color: $color-info; border-color: rgba($color-info, 0.4); }
}

.placeholder {
  @include flex-center;
  padding: $spacing-lg 0;
  font-size: $font-size-sm;
  color: $text-disabled;
}
.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px;
  border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%;
  animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
  &--circle { width: 140px; height: 140px; border-radius: 50%; align-self: center; }
}

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
