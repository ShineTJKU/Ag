<template>
  <DashboardLayout>
    <template #left>
      <div class="ep-left">
        <div class="ep-topbar">
          <button
            class="nav-btn"
            @click="router.push('/audit/logs')"
          >
            <span class="nav-btn__arrow">&lsaquo;</span>
            <span>返回审计</span>
          </button>
          <span
            v-if="fallbackMode"
            class="fallback-badge"
            title="后端 /ops/entities/{id}/panorama 返回 501 NOT_IMPLEMENTED，当前为前端临时聚合视图"
          >
            fallback aggregation
          </span>
        </div>

        <!-- Entity ID search -->
        <PanelCard title="实体查询">
          <div class="entity-search">
            <input
              v-model="searchInput"
              class="entity-search__input"
              type="text"
              placeholder="输入 Entity ID..."
              @keyup.enter="handleSearch"
            >
            <button
              class="entity-search__btn"
              :disabled="!searchInput.trim()"
              @click="handleSearch"
            >
              <span class="entity-search__btn-icon">&#x1F50D;</span>
            </button>
          </div>
        </PanelCard>

        <!-- Entity identity panel -->
        <PanelCard title="实体标识">
          <div class="entity-id-row">
            <span class="entity-id-label">ID</span>
            <HashText
              :value="entityId"
              :head="12"
              :tail="8"
            />
          </div>
          <div
            v-if="panorama"
            class="entity-meta"
          >
            <span class="entity-meta__type">type: {{ panorama.entity_type }}</span>
            <span class="entity-meta__risk">risk: {{ panorama.summary.risk_level }}</span>
            <span class="entity-meta__status">status: {{ panorama.summary.overall_status }}</span>
          </div>
        </PanelCard>

        <!-- Cross-chain status summary -->
        <PanelCard title="跨链状态摘要">
          <div
            v-if="entityNotFound"
            class="ep-not-found"
          >
            <EmptyState
              variant="planned"
              title="实体未找到"
              :description="notFoundMessage"
            />
          </div>
          <div
            v-else
            class="ep-cards"
          >
            <EntityPanoramaCard
              v-for="card in chainCards"
              :key="card.title"
              :title="card.title"
              :domain="card.domain"
              :status="card.status"
              :items="card.items"
            />
          </div>
        
          <PanelCard title="Governance (API v2)">
            <div
              v-if="governanceV2Error && !governanceV2"
              class="gv2-err"
            >
              {{ governanceV2Error }}
            </div>
            <template v-else-if="governanceV2">
              <div class="gv2-grid">
                <span class="gv2-label">control</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.control_status)"
                >{{ governanceV2.governance.control_status }}</span>
                <span class="gv2-label">checkpoint</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.checkpoint_status)"
                >{{ governanceV2.governance.checkpoint_status }}</span>
                <span class="gv2-label">identity</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.identity_status)"
                >{{ governanceV2.governance.identity_status }}</span>
                <span class="gv2-label">binding</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.binding_status)"
                >{{ governanceV2.governance.binding_status }}</span>
                <span class="gv2-label">eligibility</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.eligibility_status)"
                >{{ governanceV2.governance.eligibility_status }}</span>
                <span class="gv2-label">capability</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.capability_status)"
                >{{ governanceV2.governance.capability_status }} (ota={{ governanceV2.governance.capability_ota_epoch }}/dk={{ governanceV2.governance.capability_dk_epoch }}/v2x={{ governanceV2.governance.capability_v2x_epoch }})</span>
                <span class="gv2-label">trust</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.trust_tier)"
                >{{ governanceV2.governance.trust_tier }}</span>
                <span class="gv2-label">risk</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.risk_level)"
                >{{ governanceV2.governance.risk_level }}</span>
                <span class="gv2-label">settlement</span><span
                  class="gv2-val gv2-status"
                  :class="statusTone(governanceV2.governance.settlement_state)"
                >{{ governanceV2.governance.settlement_state }}</span>
              </div>
              <div
                v-if="governanceV2.operations.length"
                class="gv2-ops-title"
              >
                operation timeline
              </div>
              <div
                v-for="op in governanceV2.operations"
                :key="op.operation_id"
                class="gv2-op"
              >
                <span class="gv2-op-id">{{ op.operation_id }}</span>
                <span
                  class="gv2-val gv2-status"
                  :class="statusTone(op.status)"
                >{{ op.status }}</span>
              </div>
            </template>
            <div
              v-else
              class="gv2-empty"
            >
              no v2 governance projection
            </div>
          </PanelCard>
        </panelcard>
      </div>
    </template>

    <template #center>
      <div class="ep-center">
        <!-- 无 Entity ID 时显示搜索入口页 -->
        <PanelCard
          v-if="!hasEntityId"
          title="实体全景"
        >
          <div class="ep-entry">
            <div class="ep-entry__icon">
              &#x1F50D;
            </div>
            <h2 class="ep-entry__title">
              实体全景查询
            </h2>
            <p class="ep-entry__desc">
              输入 Entity ID（vehicle / gateway / digital key / firmware publisher / V2X source 等）
              以查看该实体在 OTA、Digital Key、V2X、Evidence、Governance 五条业务链上的
              跨链状态、锚定情况、信誉分与审计事件。
            </p>
            <div class="ep-entry__examples">
              <span class="ep-entry__examples-label">示例实体：</span>
              <button
                v-for="ex in entityExamples"
                :key="ex"
                class="ep-entry__example-btn"
                @click="searchInput = ex; handleSearch()"
              >
                {{ ex }}
              </button>
            </div>
            <div class="ep-entry__hint">
              提示：也可在左栏"实体查询"输入框中输入 Entity ID 后回车。
            </div>
          </div>
        </PanelCard>

        <!-- Backend 501 notice -->
        <BackendRequiredNotice
          v-else-if="panorama501"
          code="NOT_IMPLEMENTED"
          message="后端 /ops/entities/{id}/panorama 返回 501，当前为前端临时聚合视图"
        />

        <!-- Per-chain detail panels -->
        <template v-else-if="panorama">
          <PanelCard
            v-for="detail in chainDetailPanels"
            :key="detail.domain"
            :title="detail.title"
          >
            <div class="chain-detail">
              <!-- Anchor status via AnchorStatusCell (never raw) -->
              <div class="chain-detail__row chain-detail__row--anchor">
                <span class="chain-detail__label">锚定状态</span>
                <AnchorStatusCell
                  :anchor-status="detail.anchor_status"
                  :tx-hash="detail.tx_hash"
                  :block-number="detail.block_number"
                  :evidence-id="detail.evidence_id"
                  size="md"
                />
              </div>

              <!-- Status -->
              <div class="chain-detail__row">
                <span class="chain-detail__label">状态</span>
                <StatusBadge
                  :text="detail.status"
                  :tone="detail.statusTone"
                  :dot="true"
                />
              </div>

              <!-- Last event -->
              <div
                v-if="detail.last_event_at"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">最近事件</span>
                <span class="chain-detail__value chain-detail__value--mono">{{ formatTimestamp(detail.last_event_at) }}</span>
              </div>

              <!-- Evidence link -->
              <div
                v-if="detail.evidence_id"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">Evidence</span>
                <EvidenceLink
                  :evidence-id="detail.evidence_id"
                  @click="navigateToEvidence"
                />
              </div>

              <!-- Merkle root (evidence chain only) -->
              <div
                v-if="detail.merkle_root"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">Merkle Root</span>
                <HashText
                  :value="detail.merkle_root"
                  :head="10"
                  :tail="6"
                />
              </div>

              <!-- Tx hash (anchored only, never show empty) -->
              <div
                v-if="detail.tx_hash && detail.block_number != null && detail.block_number > 0"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">Tx Hash</span>
                <HashText
                  :value="detail.tx_hash"
                  :head="10"
                  :tail="6"
                />
              </div>

              <!-- Block number (anchored only) -->
              <div
                v-if="detail.block_number != null && detail.block_number > 0"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">Block</span>
                <span class="chain-detail__value chain-detail__value--mono">{{ detail.block_number }}</span>
              </div>

              <!-- Blockers from status_reason -->
              <div
                v-if="detail.status_reason"
                class="chain-detail__row"
              >
                <span class="chain-detail__label">阻塞原因</span>
                <ReasonCodeTag :code="detail.status_reason" />
              </div>

              <!-- Next action -->
              <div
                v-if="detail.next_action"
                class="chain-detail__row chain-detail__row--action"
              >
                <span class="chain-detail__label">下一步</span>
                <span class="chain-detail__action">{{ detail.next_action }}</span>
              </div>
            </div>
          </PanelCard>

          <!-- Loading for center -->
          <div
            v-if="loading"
            class="ep-center__loading"
          >
            加载中...
          </div>
        </template>

        <!-- Empty state when no panorama data -->
        <PanelCard
          v-else-if="!loading"
          title="链详情"
        >
          <EmptyState
            variant="planned"
            title="暂无链数据"
            :description="fallbackMode
              ? '前端聚合 MVP：链详情需后端 /ops/entities/{id}/panorama 接口支持'
              : '查询实体以查看链详情'"
          />
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="ep-right">
        <!-- 无 Entity ID 时右栏也显示提示 -->
        <PanelCard
          v-if="!hasEntityId"
          title="业务信誉"
        >
          <EmptyState
            variant="planned"
            title="请先选择实体"
            description="输入或选择一个 Entity ID 后，将显示该实体的业务信誉、审计时间线和后端聚合状态。"
          />
        </PanelCard>
        <template v-else>
          <!-- Business Reputation (independent of Besu consensus) -->
          <PanelCard title="业务信誉 (Business Reputation)">
            <div class="rep-hint">
              <span class="rep-hint__tag">非 Besu validator 节点评分</span>
              <span class="rep-hint__text">vehicle / gateway / source 业务信誉</span>
            </div>
            <div
              v-if="repLoading"
              class="ep-center__loading"
            >
              加载中...
            </div>
            <BackendRequiredNotice
              v-else-if="repBackendRequired"
              code="BACKEND_REQUIRED"
              message="reputationsvc 未接入"
            />
            <div
              v-else-if="repError"
              class="ep-right__error"
            >
              <ApiErrorBlock :message="repError" />
            </div>
            <div
              v-else-if="repState"
              class="rep-summary"
            >
              <!-- ReputationScoreBar replaces the manual score layout -->
              <ReputationScoreBar
                :score="repState.score"
                :trust-level="repState.trust_level || undefined"
                :risk-level="repState.risk_level || undefined"
                :positive-count="repState.positive_count"
                :negative-count="repState.negative_count"
              />

              <div class="rep-summary__row">
                <span class="rep-summary__label">Service Status</span>
                <StatusBadge
                  :text="repState.service_status"
                  :tone="repServiceTone"
                  :dot="true"
                />
              </div>

              <div
                v-if="repState.last_reason_code"
                class="rep-summary__row"
              >
                <span class="rep-summary__label">Last Reason</span>
                <ReasonCodeTag :code="repState.last_reason_code" />
              </div>

              <!-- Recent reputation events table -->
              <div
                v-if="repRecentEvents.length > 0"
                class="rep-events"
              >
                <div class="rep-events__header">
                  近期信誉事件
                </div>
                <table class="rep-events__table">
                  <thead>
                    <tr>
                      <th>时间</th>
                      <th>原因</th>
                      <th>分数变化</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="evt in repRecentEvents"
                      :key="evt.id"
                    >
                      <td class="rep-events__td--mono">
                        {{ formatTimestamp(evt.timestamp) }}
                      </td>
                      <td>
                        <ReasonCodeTag :code="evt.reason_code" />
                      </td>
                      <td
                        class="rep-events__td--mono"
                        :class="evt.score_delta >= 0 ? 'rep-events__td--pos' : 'rep-events__td--neg'"
                      >
                        {{ evt.score_delta >= 0 ? '+' : '' }}{{ evt.score_delta.toFixed(2) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div class="rep-summary__checkpoint">
                <span class="rep-summary__label">Chain Checkpoint</span>
                <StatusBadge
                  text="NOT_CONFIGURED"
                  tone="warning"
                />
              </div>
            </div>
            <EmptyState
              v-else
              variant="planned"
              title="暂无信誉分"
              description="该实体尚未产生信誉事件"
            />
          </PanelCard>

          <!-- Audit Timeline -->
          <PanelCard title="审计时间线">
            <div
              v-if="loading"
              class="ep-center__loading"
            >
              加载中...
            </div>
            <template v-else-if="auditTimeline.length > 0">
              <div class="audit-timeline">
                <div
                  v-for="evt in auditTimeline"
                  :key="evt.id"
                  class="audit-event"
                >
                  <div class="audit-event__header">
                    <span class="audit-event__ts">{{ formatTimestamp(evt.timestamp) }}</span>
                    <StatusBadge
                      :text="evt.status"
                      :tone="eventStatusTone(evt.status)"
                      :dot="true"
                    />
                  </div>
                  <div class="audit-event__body">
                    <span
                      v-if="evt.source"
                      class="audit-event__source"
                    >{{ evt.source }}</span>
                    <span class="audit-event__action">{{ evt.action }}</span>
                  </div>
                  <div class="audit-event__meta">
                    <span
                      v-if="evt.actor"
                      class="audit-event__actor"
                    >{{ evt.actor }}</span>
                    <span
                      v-if="evt.domain"
                      class="audit-event__domain"
                    >{{ evt.domain }}</span>
                    <EvidenceLink
                      v-if="evt.evidence_id"
                      :evidence-id="evt.evidence_id"
                      @click="navigateToEvidence"
                    />
                  </div>
                </div>
              </div>
            </template>
            <EmptyState
              v-else
              variant="planned"
              title="暂无审计事件"
              :description="fallbackMode
                ? '前端聚合 MVP：审计时间线需后端 /ops/entities/{id}/panorama 接口支持'
                : '该实体暂无审计事件记录'"
            />
          </PanelCard>

          <!-- API status diagnostics -->
          <PanelCard :title="fallbackMode ? 'API 状态 (fallback)' : '后端聚合状态'">
            <div
              v-if="panoramaError && !fallbackMode"
              class="ep-right__error"
            >
              <ApiErrorBlock
                :message="panoramaError"
                :on-retry="fetchPanorama"
              />
            </div>
            <div
              v-else
              class="api-status-list"
            >
              <div
                v-for="api in apiStatusList"
                :key="api.name"
                class="api-status-item"
              >
                <span class="api-status-name">{{ api.name }}</span>
                <StatusBadge
                  :text="api.ok ? 'OK' : 'ERROR'"
                  :tone="api.ok ? 'success' : 'danger'"
                  :dot="true"
                />
                <span
                  v-if="api.elapsed"
                  class="api-status-time"
                >{{ api.elapsed }}ms</span>
              </div>
            </div>
            <div
              v-if="panorama"
              class="ep-diagnostics"
            >
              <div
                v-for="d in panorama.diagnostics"
                :key="d.chain"
                class="ep-diagnostic"
              >
                <span class="ep-diagnostic__chain">{{ d.chain }}</span>
                <span class="ep-diagnostic__error">{{ d.error }}</span>
              </div>
            </div>
          </PanelCard>

          <div
            v-for="err in apiErrors"
            :key="err.name"
          >
            <ApiErrorBlock
              :message="err.message"
              :http-status="err.httpStatus"
            />
          </div>
        </template>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import EntityPanoramaCard from '@/components/common/EntityPanoramaCard.vue'
import HashText from '@/components/common/HashText.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ApiErrorBlock from '@/components/common/ApiErrorBlock.vue'
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import ReasonCodeTag from '@/components/workflow/ReasonCodeTag.vue'
import ReputationScoreBar from '@/components/workflow/ReputationScoreBar.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import * as opsApi from '@/api/ops'
import type {
  EntityPanoramaResponse,
  EntityPanoramaChainCommon,
} from '@/api/ops'
// Legacy APIs kept only as fallback when backend aggregation returns 501.
import * as fleetApi from '@/api/fleet'
import * as digitalKeyApi from '@/api/digitalKey'
import * as v2xApi from '@/api/v2x'
import * as evidenceApi from '@/api/evidence'
// New business reputation API (independent of Besu consensus).
import {
  getGovernanceReputation,
  isBackendRequired,
  isReputationNotFound,
  type EntityReputationState,
} from '@/api/opsBusiness'
import { getGovernanceV2, type GovernanceV2Response } from '@/api/governance'

const route = useRoute()
const router = useRouter()
const entityId = computed(() => String(route.params.id || ''))
const hasEntityId = computed(() => entityId.value.length > 0)
const searchInput = ref('')
const panorama501 = ref(false)
const governanceV2 = ref<GovernanceV2Response | null>(null)
const governanceV2Error = ref('')
async function fetchGovernanceV2(): Promise<void> {
  if (!entityId.value) return
  try {
    governanceV2.value = await getGovernanceV2(entityId.value)
    governanceV2Error.value = ''
  } catch (e) {
    governanceV2.value = null
    governanceV2Error.value = 'API v2 governance read-model unavailable: ' + String((e as Error)?.message ?? e)
  }
}

function statusTone(status: string): string {
  const s = (status || "").toUpperCase()
  if (s === 'FINALIZED' || s === 'SETTLED' || s === 'COMPLETED' || s === 'ACTIVE') return 'gv2-tone-ok'
  if (s === 'DISPUTED' || s === 'FORKED' || s === 'REVOKED' || s === 'BLOCKED' || s === 'CRITICAL' || s === 'SUSPENDED') return 'gv2-tone-bad'
  if (s === 'PENDING') return 'gv2-tone-pending'
  return 'gv2-tone-neutral'
}

// 示例实体 —— 优先用数据库里真实存在的实体，方便用户一键进入
const entityExamples = ref<string[]>([
  'VEHICLE_ATTACK_TEST_001', // 本会话攻击测试注册的 V2X 主体
  'GATEWAY_TEST_001',
])

// --- Types for chain detail panels ---
interface ChainDetailPanel {
  title: string
  domain: string
  status: string
  statusTone: 'success' | 'warning' | 'danger' | 'info'
  last_event_at: string | null
  evidence_id: string | null
  merkle_root: string | null
  tx_hash: string | null
  block_number: number | null
  anchor_status: string | null
  status_reason: string
  next_action: string
}

interface RepRecentEvent {
  id: string
  timestamp: string
  reason_code: string | null
  score_delta: number
}

// --- Legacy types ---
interface ChainCard {
  title: string
  domain: string
  status: 'ok' | 'warning' | 'error' | 'unknown'
  items: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }>
}

interface ApiStatusEntry {
  name: string
  ok: boolean
  elapsed?: number
}

interface ApiErrorEntry {
  name: string
  message: string
  httpStatus?: number
}

// --- Primary state (backend aggregation) ---
const loading = ref(false)
const panorama = ref<EntityPanoramaResponse | null>(null)
const panoramaError = ref<string | null>(null)
const entityNotFound = ref(false)
const notFoundMessage = ref('')
const fallbackMode = ref(false)

// --- Legacy fallback state ---
const chainCards = ref<ChainCard[]>([
  { title: 'OTA Chain', domain: 'ota', status: 'unknown', items: [] },
  { title: 'Digital Key Chain', domain: 'digital_key', status: 'unknown', items: [] },
  { title: 'V2X Chain', domain: 'v2x', status: 'unknown', items: [] },
  { title: 'Evidence Chain', domain: 'evidence', status: 'unknown', items: [] },
])
const apiStatusList = ref<ApiStatusEntry[]>([])
const apiErrors = ref<ApiErrorEntry[]>([])

// --- Business Reputation state ---
const repState = ref<EntityReputationState | null>(null)
const repLoading = ref(false)
const repError = ref<string | null>(null)
const repBackendRequired = ref(false)
const repRecentEvents = ref<RepRecentEvent[]>([])

const repServiceTone = computed<'success' | 'warning' | 'danger'>(() => {
  const s = repState.value?.service_status
  if (s === 'ACTIVE') return 'success'
  if (s === 'ACTIVE_WITH_MONITORING') return 'success'
  if (s === 'LIMITED') return 'warning'
  if (s === 'ISOLATED' || s === 'BANNED') return 'danger'
  return 'warning'
})

// --- Audit timeline from panorama recent_events ---
const auditTimeline = computed(() => {
  if (!panorama.value) return []
  return [...panorama.value.recent_events]
    .sort((a, b) => {
      if (!a.timestamp && !b.timestamp) return 0
      if (!a.timestamp) return 1
      if (!b.timestamp) return -1
      return new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
    })
})

// --- Per-chain detail panels ---
const chainDetailPanels = computed<ChainDetailPanel[]>(() => {
  if (!panorama.value) return []
  const c = panorama.value.chains

  function buildPanel(
    title: string,
    domain: string,
    chain: EntityPanoramaChainCommon,
    merkleRoot?: string | null,
  ): ChainDetailPanel {
    // Do NOT display as ANCHORED when tx_hash is empty or block_number <= 0
    const trulyAnchored =
      chain.anchor_status === 'ANCHORED' &&
      !!chain.tx_hash &&
      chain.block_number != null &&
      chain.block_number > 0

    return {
      title,
      domain,
      status: chain.status,
      statusTone: mapStatusTone(chain.status),
      last_event_at: chain.last_event_at,
      evidence_id: chain.evidence_id,
      merkle_root: merkleRoot ?? null,
      tx_hash: trulyAnchored ? chain.tx_hash : null,
      block_number: trulyAnchored ? chain.block_number : null,
      anchor_status: trulyAnchored ? chain.anchor_status : null,
      status_reason: chain.status_reason || '',
      next_action: computeNextAction(domain, chain),
    }
  }

  return [
    buildPanel('OTA Chain', 'ota', c.ota),
    buildPanel('Digital Key Chain', 'digital_key', c.digital_key),
    buildPanel('V2X Chain', 'v2x', c.v2x),
    buildPanel('Evidence Chain', 'evidence', c.evidence, c.evidence.latest_merkle_root || null),
    buildPanel('Governance', 'governance', c.governance),
  ]
})

// --- Helpers ---
function mapChainStatus(s: EntityPanoramaChainCommon['status']): 'ok' | 'warning' | 'error' | 'unknown' {
  if (s === 'OK') return 'ok'
  if (s === 'WARNING') return 'warning'
  if (s === 'ERROR') return 'error'
  return 'unknown'
}

function mapStatusTone(s: EntityPanoramaChainCommon['status']): 'success' | 'warning' | 'danger' | 'info' {
  if (s === 'OK') return 'success'
  if (s === 'WARNING') return 'warning'
  if (s === 'ERROR') return 'danger'
  return 'info'
}

function eventStatusTone(status: string): 'success' | 'warning' | 'danger' | 'info' {
  const s = (status || '').toUpperCase()
  if (s === 'OK' || s === 'SUCCESS' || s === 'CONFIRMED') return 'success'
  if (s === 'WARNING' || s === 'PENDING' || s === 'PENDING_RECEIPT') return 'warning'
  if (s === 'ERROR' || s === 'FAILED' || s === 'REJECTED') return 'danger'
  return 'info'
}

function computeNextAction(domain: string, chain: EntityPanoramaChainCommon): string {
  if (chain.status === 'OK') return '正常，无需操作'
  if (chain.status === 'ERROR') {
    return chain.status_reason
      ? `需要处理: ${chain.status_reason}`
      : '需要人工介入排查'
  }
  if (chain.status === 'WARNING') {
    return chain.status_reason
      ? `关注: ${chain.status_reason}`
      : '监控中，暂无需操作'
  }
  if (chain.status === 'NOT_CONFIGURED' || chain.status === 'NOT_APPLICABLE') {
    return '该链未配置或不适用'
  }
  return '等待数据...'
}

function formatTimestamp(ts: string | null): string {
  if (!ts) return '--'
  try {
    const d = new Date(ts)
    if (isNaN(d.getTime())) return ts
    return d.toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    })
  } catch {
    return ts
  }
}

function itemStatusFromChain(s: EntityPanoramaChainCommon['status']): 'ok' | 'warning' | 'error' | undefined {
  if (s === 'OK') return 'ok'
  if (s === 'WARNING') return 'warning'
  if (s === 'ERROR') return 'error'
  return undefined
}

function buildChainCardsFromPanorama(p: EntityPanoramaResponse): ChainCard[] {
  const c = p.chains
  const otaItems: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }> = [
    { label: '当前版本', value: c.ota.current_version || '--' },
    { label: '目标版本', value: c.ota.target_version || '--' },
    { label: '安装状态', value: c.ota.install_status || '--', status: itemStatusFromChain(c.ota.status) },
  ]
  if (c.ota.install_error) {
    otaItems.push({ label: '安装错误', value: c.ota.install_error, status: 'error' })
  }
  if (c.ota.latest_release_id) {
    otaItems.push({ label: '最新 Release', value: c.ota.latest_release_id })
  }
  if (c.ota.latest_campaign_id) {
    otaItems.push({ label: '最新 Campaign', value: c.ota.latest_campaign_id })
  }

  const dkItems: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }> = [
    { label: '活跃授权', value: String(c.digital_key.active_authorizations), status: c.digital_key.active_authorizations > 0 ? 'ok' : 'warning' },
    { label: '已吊销', value: String(c.digital_key.revoked_authorizations) },
    { label: '已过期', value: String(c.digital_key.expired_authorizations) },
  ]
  if (c.digital_key.latest_grant_id) {
    dkItems.push({ label: '最近授权', value: c.digital_key.latest_grant_id })
  }

  const v2xItems: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }> = [
    { label: '信誉分', value: c.v2x.reputation_score.toFixed(2), status: c.v2x.reputation_score >= 50 ? 'ok' : 'warning' },
    { label: '候选数', value: String(c.v2x.candidate_count) },
    { label: '已确认', value: String(c.v2x.confirmed_count) },
    { label: '已拒绝', value: String(c.v2x.rejected_count) },
  ]
  if (c.v2x.latest_reason_code) {
    v2xItems.push({ label: '最近原因', value: c.v2x.latest_reason_code })
  }

  const ev = c.evidence
  const evItems: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }> = [
    { label: '总事件', value: String(ev.total_events) },
    { label: '已锚定', value: String(ev.anchored_events), status: ev.anchored_events > 0 ? 'ok' : 'warning' },
    { label: '待处理', value: String(ev.pending_events), status: ev.pending_events > 0 ? 'warning' : 'ok' },
    { label: '失败', value: String(ev.failed_events), status: ev.failed_events > 0 ? 'error' : 'ok' },
    { label: 'Merkle 校验', value: ev.off_chain_merkle_ok ? 'OK' : 'FAIL', status: ev.off_chain_merkle_ok ? 'ok' : 'error' },
    { label: '链上校验', value: ev.on_chain_checked ? (ev.on_chain_root_match ? 'MATCH' : 'MISMATCH') : 'NOT_CHECKED', status: ev.on_chain_checked ? (ev.on_chain_root_match ? 'ok' : 'error') : 'warning' },
  ]
  if (ev.latest_batch_id) {
    evItems.push({ label: '最新批次', value: ev.latest_batch_id })
  }
  if (ev.latest_merkle_root) {
    evItems.push({ label: 'Merkle Root', value: ev.latest_merkle_root.slice(0, 16) + '...' })
  }

  const govItems: Array<{ label: string; value: string; status?: 'ok' | 'warning' | 'error' }> = [
    { label: '身份状态', value: c.governance.identity_status || '--', status: c.governance.identity_status === 'ACTIVE' ? 'ok' : 'warning' },
    { label: '信任状态', value: c.governance.trust_status || '--', status: c.governance.trust_status === 'VERIFIED' ? 'ok' : 'warning' },
    { label: '授权状态', value: c.governance.authorization_status || '--' },
    { label: '已吊销', value: c.governance.revoked ? 'YES' : 'NO', status: c.governance.revoked ? 'error' : 'ok' },
    { label: 'PENDING_RECEIPT', value: String(c.governance.pending_receipt_count), status: c.governance.pending_receipt_count > 0 ? 'warning' : 'ok' },
  ]

  return [
    { title: 'OTA Chain', domain: 'ota', status: mapChainStatus(c.ota.status), items: otaItems },
    { title: 'Digital Key Chain', domain: 'digital_key', status: mapChainStatus(c.digital_key.status), items: dkItems },
    { title: 'V2X Chain', domain: 'v2x', status: mapChainStatus(c.v2x.status), items: v2xItems },
    { title: 'Evidence Chain', domain: 'evidence', status: mapChainStatus(c.evidence.status), items: evItems },
    { title: 'Governance', domain: 'governance', status: mapChainStatus(c.governance.status), items: govItems },
  ]
}

function buildApiStatusFromPanorama(p: EntityPanoramaResponse): ApiStatusEntry[] {
  const entries: ApiStatusEntry[] = []
  const chains: Array<{ name: string; chain: EntityPanoramaChainCommon }> = [
    { name: 'OTA', chain: p.chains.ota },
    { name: 'Digital Key', chain: p.chains.digital_key },
    { name: 'V2X', chain: p.chains.v2x },
    { name: 'Evidence', chain: p.chains.evidence },
    { name: 'Governance', chain: p.chains.governance },
  ]
  for (const c of chains) {
    const failed = p.diagnostics.some(d => d.chain.toLowerCase().includes(c.name.toLowerCase()))
    entries.push({
      name: c.name,
      ok: !failed && c.chain.status !== 'ERROR' && c.chain.status !== 'UNKNOWN',
    })
  }
  return entries
}

// --- Entity search ---
function handleSearch(): void {
  const id = searchInput.value.trim()
  if (!id) return
  router.push({ path: `/audit/entity/${encodeURIComponent(id)}` })
}

function navigateToEvidence(evidenceId: string): void {
  // /audit/evidence 路由不带 :id 段，改用 query 传递 evidenceId，避免 404
  router.push({ name: 'AuditEvidence', query: { id: evidenceId } })
}

// --- Primary path: backend aggregation ---
async function fetchPanorama(): Promise<void> {
  if (!entityId.value) return
  loading.value = true
  panoramaError.value = null
  entityNotFound.value = false
  notFoundMessage.value = ''
  fallbackMode.value = false
  panorama501.value = false

  try {
    const resp = await opsApi.getEntityPanorama(entityId.value)
    panorama.value = resp
    chainCards.value = buildChainCardsFromPanorama(resp)
    apiStatusList.value = buildApiStatusFromPanorama(resp)
    apiErrors.value = []
  } catch (err) {
    if (opsApi.isEntityNotFound(err)) {
      entityNotFound.value = true
      notFoundMessage.value = err instanceof Error ? err.message : 'ENTITY_NOT_FOUND'
      panorama.value = null
      chainCards.value = []
      apiStatusList.value = []
    } else if (opsApi.isEntityPanoramaNotImplemented(err)) {
      panorama.value = null
      fallbackMode.value = true
      panorama501.value = true
      await fetchLegacyAggregation()
    } else {
      panoramaError.value = err instanceof Error ? err.message : String(err)
      panorama.value = null
      chainCards.value = []
      apiStatusList.value = []
    }
  } finally {
    loading.value = false
  }
}

// --- Legacy fallback: frontend Promise.allSettled aggregation ---
async function fetchLegacyAggregation(): Promise<void> {
  const start = Date.now()
  apiErrors.value = []
  apiStatusList.value = []
  chainCards.value = [
    { title: 'OTA Chain', domain: 'ota', status: 'unknown', items: [] },
    { title: 'Digital Key Chain', domain: 'digital_key', status: 'unknown', items: [] },
    { title: 'V2X Chain', domain: 'v2x', status: 'unknown', items: [] },
    { title: 'Evidence Chain', domain: 'evidence', status: 'unknown', items: [] },
  ]

  const results = await Promise.allSettled([
    fleetApi.getFleetStatus(),
    digitalKeyApi.getDigitalKeyStatus(),
    v2xApi.getV2xCandidates(),
    evidenceApi.getEvidenceEvents(),
  ])

  const names = ['Fleet API', 'Digital Key API', 'V2X API', 'Evidence API']

  // 1. OTA Chain
  if (results[0].status === 'fulfilled') {
    const fleet = results[0].value
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[0], ok: true, elapsed })
    const otaRate = fleet.ota_success_rate ?? 0
    chainCards.value[0] = {
      title: 'OTA Chain',
      domain: 'ota',
      status: otaRate >= 80 ? 'ok' : otaRate > 0 ? 'warning' : 'error',
      items: [
        { label: 'OTA 成功率', value: `${otaRate}%`, status: otaRate >= 80 ? 'ok' : 'warning' },
        { label: '待安装车辆', value: String(fleet.ota_pending ?? 0) },
        { label: '车队状态', value: fleet.status || '--' },
      ],
    }
  } else {
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[0], ok: false, elapsed })
    chainCards.value[0].status = 'error'
    const msg = results[0].reason instanceof Error ? results[0].reason.message : String(results[0].reason)
    apiErrors.value.push({ name: names[0], message: msg })
  }

  // 2. Digital Key Chain
  if (results[1].status === 'fulfilled') {
    const dk = results[1].value
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[1], ok: true, elapsed })
    const authorized = dk.summary?.authorized ?? 0
    chainCards.value[1] = {
      title: 'Digital Key Chain',
      domain: 'digital_key',
      status: authorized > 0 ? 'ok' : 'warning',
      items: [
        { label: '活跃授权', value: String(authorized), status: authorized > 0 ? 'ok' : 'warning' },
        { label: '已吊销', value: String(dk.summary?.revoked ?? 0) },
        { label: '已过期', value: String(dk.summary?.expired ?? 0) },
      ],
    }
  } else {
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[1], ok: false, elapsed })
    chainCards.value[1].status = 'error'
    const msg = results[1].reason instanceof Error ? results[1].reason.message : String(results[1].reason)
    apiErrors.value.push({ name: names[1], message: msg })
  }

  // 3. V2X Chain
  if (results[2].status === 'fulfilled') {
    const v2x = results[2].value
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[2], ok: true, elapsed })
    const count = v2x.candidates?.length ?? 0
    chainCards.value[2] = {
      title: 'V2X Chain',
      domain: 'v2x',
      status: count > 0 ? 'ok' : 'warning',
      items: [
        { label: '候选数', value: String(count), status: count > 0 ? 'ok' : 'warning' },
        { label: '节点数', value: String(v2x.node_count ?? 0) },
        { label: '状态', value: v2x.status || '--' },
      ],
    }
  } else {
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[2], ok: false, elapsed })
    chainCards.value[2].status = 'error'
    const msg = results[2].reason instanceof Error ? results[2].reason.message : String(results[2].reason)
    apiErrors.value.push({ name: names[2], message: msg })
  }

  // 4. Evidence Chain
  if (results[3].status === 'fulfilled') {
    const events = results[3].value
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[3], ok: true, elapsed })

    chainCards.value[3] = {
      title: 'Evidence Chain',
      domain: 'evidence',
      status: events.length > 0 ? 'ok' : 'warning',
      items: [
        { label: '事件总数', value: String(events.length), status: events.length > 0 ? 'ok' : 'warning' },
      ],
    }
  } else {
    const elapsed = Date.now() - start
    apiStatusList.value.push({ name: names[3], ok: false, elapsed })
    chainCards.value[3].status = 'error'
    const msg = results[3].reason instanceof Error ? results[3].reason.message : String(results[3].reason)
    apiErrors.value.push({ name: names[3], message: msg })
  }
}

// --- Business Reputation ---
async function fetchReputation(): Promise<void> {
  if (!entityId.value) return
  repLoading.value = true
  repError.value = null
  repBackendRequired.value = false
  repRecentEvents.value = []
  try {
    const resp = await getGovernanceReputation(entityId.value, { event_limit: 5 })
    repState.value = {
      subject_id: resp.subject_id,
      subject_type: resp.subject_type,
      score: resp.score,
      trust_level: resp.trust_level,
      service_status: resp.service_status,
      risk_level: resp.risk_level,
      positive_count: resp.positive_count,
      negative_count: resp.negative_count,
      last_event_id: resp.last_event_id,
      last_reason_code: resp.last_reason_code,
      last_updated_at: resp.last_updated_at,
      version: resp.version,
    }
    // Populate recent events if the response includes them.
    // The backend returns Go-exported field names (ReputationEventID, ScoreDelta,
    // CreatedAt, ReasonCode) — accept both snake_case and PascalCase to be
    // robust to serialization changes.
    if ('recent_events' in resp && Array.isArray((resp as unknown as Record<string, unknown>).recent_events)) {
      repRecentEvents.value = ((resp as unknown as Record<string, unknown>).recent_events as Array<Record<string, unknown>>).map(
        (evt) => ({
          id: String(evt.reputation_event_id || evt.ReputationEventID || evt.id || ''),
          timestamp: String(evt.created_at || evt.CreatedAt || evt.timestamp || ''),
          reason_code: (evt.reason_code as string) || (evt.ReasonCode as string) || null,
          score_delta: typeof evt.score_delta === 'number'
            ? evt.score_delta
            : typeof evt.ScoreDelta === 'number'
              ? evt.ScoreDelta
              : 0,
        }),
      )
    }
  } catch (err) {
    if (isBackendRequired(err)) {
      repBackendRequired.value = true
      repState.value = null
    } else if (isReputationNotFound(err)) {
      // 404 NOT_FOUND is the legitimate cold-start state: the entity_reputation
      // row is only created lazily by ApplyReputationEvent. Render the default
      // EmptyState ("暂无信誉分 / 该实体尚未产生信誉事件") instead of an
      // ApiErrorBlock — this is NOT a backend error.
      repState.value = null
      repError.value = null
    } else {
      repError.value = err instanceof Error ? err.message : String(err)
      repState.value = null
    }
  } finally {
    repLoading.value = false
  }
}

onMounted(() => {
  // 路由 :id 可选 —— 无 ID 时不发请求，显示搜索入口页
  if (!entityId.value) return
  void fetchPanorama()
    void fetchGovernanceV2()
  void fetchReputation()
})

// 监听路由参数变化（从搜索入口跳到具体实体时触发）
watch(entityId, (newId) => {
  if (newId) {
    void fetchPanorama()
    void fetchGovernanceV2()
    void fetchReputation()
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.ep-left,
.ep-center,
.ep-right {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  @include custom-scrollbar;
}

// --- 搜索入口页（无 Entity ID 时） ---
.ep-entry {
  @include flex(column, center, center);
  gap: $spacing-md;
  padding: $spacing-xl $spacing-lg;
  text-align: center;
  min-height: 320px;
}

.ep-entry__icon {
  font-size: 48px;
  opacity: 0.8;
}

.ep-entry__title {
  margin: 0;
  font-size: $font-size-lg;
  font-weight: 600;
  color: $text-primary;
}

.ep-entry__desc {
  margin: 0;
  max-width: 560px;
  font-size: $font-size-sm;
  color: $text-secondary;
  line-height: 1.6;
}

.ep-entry__examples {
  @include flex(row, center, center);
  gap: $spacing-xs;
  flex-wrap: wrap;
  margin-top: $spacing-sm;
}

.ep-entry__examples-label {
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.ep-entry__example-btn {
  padding: 4px 10px;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  color: $color-primary;
  font-size: $font-size-xs;
  font-family: $font-family-mono;
  cursor: pointer;
  transition: $transition-base;

  &:hover {
    border-color: rgba($color-primary, 0.5);
    background: rgba($color-primary, 0.08);
  }
}

.ep-entry__hint {
  margin-top: $spacing-sm;
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.ep-topbar {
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

// --- Entity search ---
.entity-search {
  @include flex(row, stretch, center);
  gap: 0;
}

.entity-search__input {
  flex: 1;
  padding: $spacing-xs $spacing-sm;
  border: 1px solid $border-color;
  border-right: none;
  border-radius: $radius-sm 0 0 $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  color: $text-primary;
  font-size: $font-size-xs;
  font-family: $font-family-mono;
  outline: none;
  transition: border-color $transition-fast;

  &:focus {
    border-color: rgba($color-primary, 0.5);
  }

  &::placeholder {
    color: $text-muted;
  }
}

.entity-search__btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: $spacing-xs $spacing-sm;
  border: 1px solid rgba($color-primary, 0.3);
  border-radius: 0 $radius-sm $radius-sm 0;
  background: rgba($color-primary, 0.08);
  color: $color-primary;
  cursor: pointer;
  transition: $transition-fast;

  &:hover:not(:disabled) {
    background: rgba($color-primary, 0.15);
    border-color: rgba($color-primary, 0.5);
  }

  &:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
}

.entity-search__btn-icon {
  font-size: $font-size-sm;
  line-height: 1;
}

.entity-id-row {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
}

.entity-id-label {
  font-size: $font-size-xs;
  color: $text-tertiary;
  flex-shrink: 0;
}

.entity-meta {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  margin-top: $spacing-xs;
  padding-top: $spacing-xs;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  font-size: 10px;
  font-family: $font-family-mono;
  color: $text-muted;
}

.ep-cards {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
}

.ep-not-found {
  padding: $spacing-md;
}

.ep-center__loading {
  padding: $spacing-lg;
  text-align: center;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.ep-right__error {
  padding: $spacing-sm;
}

// --- Chain detail panels ---
.chain-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.chain-detail__row {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: 4px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);

  &:last-child {
    border-bottom: none;
  }
}

.chain-detail__row--anchor {
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.chain-detail__row--action {
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding-top: $spacing-xs;
  margin-top: 2px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  border-bottom: none;
}

.chain-detail__label {
  color: $text-tertiary;
  font-size: 10px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  flex-shrink: 0;
  min-width: 60px;
}

.chain-detail__value {
  color: $text-secondary;
  font-size: $font-size-xs;
  font-family: $font-family-mono;

  &--mono {
    font-size: 11px;
    color: $text-muted;
  }
}

.chain-detail__action {
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-info, 0.06);
  border: 1px solid rgba($color-info, 0.15);
  color: $color-info;
  font-size: $font-size-xs;
  line-height: 1.4;
}

// --- API status ---
.api-status-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.api-status-item {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  font-size: $font-size-xs;
}

.api-status-name {
  flex: 1;
  color: $text-secondary;
  min-width: 0;
}

.api-status-time {
  color: $text-muted;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  flex-shrink: 0;
}

.ep-diagnostics {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  margin-top: $spacing-sm;
  padding-top: $spacing-sm;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.ep-diagnostic {
  @include flex(column, flex-start, stretch);
  gap: 2px;
  padding: $spacing-xs $spacing-sm;
  border-left: 2px solid $color-danger;
  background: $color-danger-muted;
  border-radius: $radius-sm;
}

.ep-diagnostic__chain {
  color: $color-danger;
  font-size: 10px;
  font-family: $font-family-mono;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.ep-diagnostic__error {
  color: $text-secondary;
  font-size: 11px;
  word-break: break-all;
}

// --- Business Reputation panel ---
.rep-hint {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  margin-bottom: $spacing-sm;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-info, 0.06);
  border: 1px solid rgba($color-info, 0.18);
  font-size: 10px;
}

.rep-hint__tag {
  padding: 2px 6px;
  border-radius: $radius-sm;
  background: rgba($color-info, 0.15);
  color: $color-info;
  font-family: $font-family-mono;
  letter-spacing: 0.04em;
  flex-shrink: 0;
}

.rep-hint__text {
  color: $text-tertiary;
}

.rep-summary {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.rep-summary__row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding: 2px 0;
  font-size: $font-size-xs;
}

.rep-summary__label {
  color: $text-tertiary;
  font-size: 10px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  flex-shrink: 0;
}

.rep-summary__checkpoint {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding-top: $spacing-xs;
  margin-top: $spacing-xs;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  font-size: $font-size-xs;
}

// --- Recent reputation events ---
.rep-events {
  @include flex(column, flex-start, stretch);
  gap: 0;
  margin-top: $spacing-sm;
  padding-top: $spacing-sm;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.rep-events__header {
  font-size: 10px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: $text-tertiary;
  margin-bottom: $spacing-xs;
}

.rep-events__table {
  width: 100%;
  border-collapse: collapse;
  font-size: $font-size-xs;

  th {
    text-align: left;
    padding: $spacing-xs $spacing-sm;
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: $text-tertiary;
    border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  }

  td {
    padding: $spacing-xs $spacing-sm;
    border-bottom: 1px solid rgba(255, 255, 255, 0.03);
    color: $text-secondary;
  }
}

.rep-events__td--mono {
  font-family: $font-family-mono;
  font-size: 10px;
  color: $text-muted;
}

.rep-events__td--pos {
  color: $color-success;
}

.rep-events__td--neg {
  color: $color-danger;
}

// --- Audit timeline ---
.audit-timeline {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.audit-event {
  @include flex(column, flex-start, stretch);
  gap: 4px;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.04);

  &:hover {
    border-color: rgba(255, 255, 255, 0.08);
    background: rgba(255, 255, 255, 0.03);
  }
}

.audit-event__header {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
}

.audit-event__ts {
  font-family: $font-family-mono;
  font-size: 10px;
  color: $text-muted;
}

.audit-event__body {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  flex-wrap: wrap;
}

.audit-event__source {
  padding: 1px 6px;
  border-radius: $radius-sm;
  background: rgba($color-primary, 0.08);
  color: $color-primary;
  font-size: 10px;
  font-family: $font-family-mono;
  letter-spacing: 0.02em;
}

.audit-event__action {
  font-size: $font-size-xs;
  color: $text-secondary;
}

.audit-event__meta {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  flex-wrap: wrap;
}

.audit-event__actor,
.audit-event__domain {
  font-size: 10px;
  color: $text-muted;
  font-family: $font-family-mono;
}


.gv2-grid {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: $spacing-xs $spacing-sm;
  align-items: baseline;
}
.gv2-label {
  font-size: 10px;
  color: $text-muted;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.gv2-val {
  font-size: 11px;
  color: $text-primary;
  word-break: break-all;
}
.gv2-status {
  font-weight: 600;
}
.gv2-tone-ok   { color: #2fbf71; }
.gv2-tone-bad  { color: #e5484d; }
.gv2-tone-pending { color: #f5a524; }
.gv2-tone-neutral { color: $text-secondary; }
.gv2-err, .gv2-empty {
  font-size: 11px;
  color: $text-muted;
}
.gv2-ops-title {
  margin-top: $spacing-sm;
  font-size: 10px;
  color: $text-muted;
  text-transform: uppercase;
}
.gv2-op {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
  margin-top: $spacing-xs;
}
.gv2-op-id {
  font-size: 10px;
  color: $text-secondary;
  font-family: $font-family-mono;
}
</style>
