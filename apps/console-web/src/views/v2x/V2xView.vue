<template>
  <DashboardLayout>
    <template #left>
      <section class="rail">
        <button
          class="nav-btn"
          @click="router.push('/dashboard')"
        >
          ‹ 返回总览
        </button>

        <!-- OpsStatusSummary: V2X pending candidates, trusted/rejected counts, anchor status, next action -->
        <PanelCard title="V2X Trust 状态">
          <div
            v-if="opsLoading && !opsError"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div v-else-if="opsError && opsBackendRequired">
            <BackendRequiredNotice
              :message="opsError.message"
              code="BACKEND_REQUIRED"
            />
          </div>
          <OpsStatusSummary
            v-else
            title="V2X Ops"
            :pending="pendingCount"
            :high-risk="riskCount"
            :last-anchor-status="lastAnchorStatus"
            :next-action="nextAction"
          />
        </PanelCard>

        <!-- Operations panel -->
        <PanelCard title="操作">
          <div class="ops-actions">
            <button
              class="action-btn action-btn--success"
              :disabled="!selectedCandidate || actionLoading"
              @click="onAction('MARK_TRUSTED')"
            >
              Mark Trusted
            </button>
            <button
              class="action-btn action-btn--danger"
              :disabled="!selectedCandidate || actionLoading"
              @click="onAction('MARK_REJECTED')"
            >
              Mark Rejected
            </button>
            <button
              class="action-btn action-btn--warning"
              :disabled="actionLoading"
              @click="onClearExpired"
            >
              {{ clearing ? '清空中...' : 'Clear Expired' }}
            </button>
            <button
              class="action-btn action-btn--risk"
              :disabled="!selectedCandidate || actionLoading"
              @click="onAction('MARK_RISK')"
            >
              Mark Risk
            </button>
            <button
              class="action-btn"
              :disabled="!selectedCandidate"
              @click="onViewEvidence"
            >
              View Evidence
            </button>
          </div>
          <p
            v-if="actionText"
            class="action-result"
          >
            {{ actionText }}
          </p>
          <div class="action-hint">
            <p>support_count 是 V2X 业务支持票，<strong>不等于</strong> Besu 链共识投票。</p>
            <p>V2X reputation 是业务实体信誉，<strong>不是</strong> 区块链节点信誉。</p>
          </div>
        </PanelCard>
      </section>
    </template>

    <template #center>
      <section class="surface">
        <header class="surface__header">
          <span>V2X trust disposal workflow</span>
          <h1>Candidate / Trust Events / Reputation / Evidence</h1>
        </header>

        <!-- Tab bar: 5 workflow tabs -->
        <div class="tab-bar">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            class="tab-btn"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            {{ tab.label }}
            <span
              v-if="tab.count !== undefined"
              class="tab-btn__badge"
            >{{ tab.count }}</span>
          </button>
        </div>

        <!-- BackendRequired notice (shown per-tab if applicable) -->
        <BackendRequiredNotice
          v-if="opsBackendRequired && opsError"
          :message="opsError.message"
          code="BACKEND_REQUIRED"
        />

        <!-- ===== Tab: candidates ===== -->
        <template v-if="activeTab === 'candidates'">
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">V2X 业务</span>
            <span class="lifecycle-hint__text">
              数据来自 <code>v2x_candidates</code> / <code>v2x_candidate_supports</code>。
              support_count <strong>不是</strong> 链共识投票，仅为 V2X 业务候选支持票。
            </span>
          </div>

          <div
            v-if="opsLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 4"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="opsCandidates.length"
            class="table"
          >
            <div class="table__head">
              <span>candidate</span>
              <span>subject</span>
              <span>vehicle/gw</span>
              <span>event</span>
              <span>support/thr</span>
              <span>status</span>
              <span>decision</span>
              <span>anchor</span>
              <span>evidence</span>
              <span>expires</span>
              <span>updated</span>
              <span />
            </div>
            <div
              v-for="item in opsCandidates"
              :key="item.candidate_id"
              class="table__row"
              :class="{
                'is-trusted': item.status === 'TRUSTED',
                'is-rejected': item.status === 'REJECTED',
                'is-expired': item.status === 'EXPIRED',
                'is-selected': selectedCandidateId === item.candidate_id,
              }"
              @click="onSelectCandidate(item)"
            >
              <span
                class="cell-mono"
                :title="item.candidate_id"
              >{{ truncateId(item.candidate_id, 12) }}</span>
              <span
                class="cell-mono"
                :title="item.subject_id"
              >{{ truncateId(item.subject_id, 10) }}</span>
              <span>
                {{ item.vehicle_id || item.gateway_id || '--' }}
              </span>
              <span>{{ item.event_type }}</span>
              <span class="cell-mono">{{ item.support_count }}/{{ item.threshold }}</span>
              <StatusPill :status="item.status" />
              <span>
                <template v-if="item.decision">
                  {{ item.decision }}
                  <ReasonCodeTag
                    v-if="item.decision_reason"
                    :code="item.decision_reason"
                  />
                </template>
                <template v-else>--</template>
              </span>
              <span>
                <AnchorStatusCell
                  :anchor-status="item.anchor_status"
                  :tx-hash="item.tx_hash"
                  :block-number="item.block_number"
                  :evidence-id="item.evidence_id"
                  size="sm"
                />
              </span>
              <span>
                <EvidenceLink
                  v-if="item.evidence_id"
                  :evidence-id="item.evidence_id"
                  @click="onViewEvidenceById"
                />
                <template v-else>--</template>
              </span>
              <span class="cell-mono">{{ formatTime(item.expires_at) || '--' }}</span>
              <span class="cell-mono">{{ formatTime(item.updated_at) || '--' }}</span>
              <span class="table__row-actions">
                <button
                  class="action-btn action-btn--xs"
                  title="查看详情"
                  @click.stop="onSelectCandidate(item); activeTab = 'detail'"
                >
                  &#x1F50D;
                </button>
              </span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            候选池为空。等待 V2X 事件触发 candidate 入池。
          </div>
        </template>

        <!-- ===== Tab: detail ===== -->
        <template v-else-if="activeTab === 'detail'">
          <div
            v-if="detailLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 6"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="detailError"
            class="error-notice"
          >
            <span class="error-notice__icon">!</span>
            <span>{{ detailError.message }}</span>
          </div>
          <div
            v-else-if="detailCandidate"
            class="detail-panel"
          >
            <div class="detail-panel__header">
              <h3>Candidate Detail</h3>
              <StatusPill :status="detailCandidate.status" />
            </div>

            <div class="detail-grid">
              <div class="detail-grid__item">
                <span class="detail-grid__label">candidate_id</span>
                <span class="detail-grid__value cell-mono">{{ detailCandidate.candidate_id }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">subject_id</span>
                <span class="detail-grid__value cell-mono">{{ detailCandidate.subject_id }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">vehicle_id</span>
                <span class="detail-grid__value cell-mono">{{ detailCandidate.vehicle_id || '--' }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">gateway_id</span>
                <span class="detail-grid__value cell-mono">{{ detailCandidate.gateway_id || '--' }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">event_type</span>
                <span class="detail-grid__value">{{ detailCandidate.event_type }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">support_count / threshold</span>
                <span class="detail-grid__value cell-mono">{{ detailCandidate.support_count }} / {{ detailCandidate.threshold }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">status</span>
                <span class="detail-grid__value">
                  <StatusPill :status="detailCandidate.status" />
                </span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">decision</span>
                <span class="detail-grid__value">
                  {{ detailCandidate.decision || '--' }}
                  <ReasonCodeTag
                    v-if="detailCandidate.decision_reason"
                    :code="detailCandidate.decision_reason"
                  />
                </span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">evidence_id</span>
                <span class="detail-grid__value">
                  <EvidenceLink
                    v-if="detailCandidate.evidence_id"
                    :evidence-id="detailCandidate.evidence_id"
                    @click="onViewEvidenceById"
                  />
                  <template v-else>--</template>
                </span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">anchor_status</span>
                <span class="detail-grid__value">
                  <AnchorStatusCell
                    :anchor-status="detailCandidate.anchor_status"
                    :tx-hash="detailCandidate.tx_hash"
                    :block-number="detailCandidate.block_number"
                    :evidence-id="detailCandidate.evidence_id"
                    size="md"
                  />
                </span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">expires_at</span>
                <span class="detail-grid__value cell-mono">{{ formatTime(detailCandidate.expires_at) || '--' }}</span>
              </div>
              <div class="detail-grid__item">
                <span class="detail-grid__label">updated_at</span>
                <span class="detail-grid__value cell-mono">{{ formatTime(detailCandidate.updated_at) || '--' }}</span>
              </div>
            </div>

            <!-- Supports list -->
            <div class="detail-panel__section">
              <h4>Supports (V2X 业务支持票)</h4>
              <div
                v-if="detailSupports.length"
                class="supports-list"
              >
                <div
                  v-for="sup in detailSupports"
                  :key="sup.support_id"
                  class="supports-list__item"
                >
                  <div class="supports-list__row">
                    <span class="cell-mono">{{ sup.support_id }}</span>
                    <span>{{ sup.support_type }}</span>
                    <span>{{ sup.source_id }}</span>
                    <span>sig: {{ sup.signature_status }}</span>
                    <span class="cell-mono">rep: {{ sup.reputation_snapshot }}</span>
                  </div>
                </div>
              </div>
              <div
                v-else
                class="placeholder"
              >
                暂无支持票
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            请在候选池中选择一个 candidate 查看详情
          </div>
        </template>

        <!-- ===== Tab: events ===== -->
        <template v-else-if="activeTab === 'events'">
          <div
            v-if="eventsLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 4"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="eventsError"
            class="error-notice"
          >
            <span class="error-notice__icon">!</span>
            <span>{{ eventsError.message }}</span>
          </div>
          <div
            v-else-if="opsEvents.length"
            class="table events-table"
          >
            <div class="table__head">
              <span>event_id</span>
              <span>subject</span>
              <span>domain</span>
              <span>event_type</span>
              <span>reason_code</span>
              <span>score</span>
              <span>service_status</span>
              <span>evidence</span>
              <span>created_at</span>
            </div>
            <div
              v-for="ev in opsEvents"
              :key="ev.trust_event_id"
              class="table__row"
            >
              <span
                class="cell-mono"
                :title="ev.trust_event_id"
              >{{ truncateId(ev.trust_event_id, 12) }}</span>
              <span
                class="cell-mono"
                :title="ev.subject_id"
              >{{ truncateId(ev.subject_id, 10) }}</span>
              <span>{{ ev.domain || '--' }}</span>
              <span>{{ ev.event_type }}</span>
              <span>
                <ReasonCodeTag :code="ev.reason_code" />
              </span>
              <span class="cell-mono">
                {{ ev.score_before ?? '?' }} &rarr; {{ ev.score_after ?? '?' }}
              </span>
              <span>
                {{ ev.service_status_before || '?' }} &rarr; {{ ev.service_status_after || '?' }}
              </span>
              <span>
                <EvidenceLink
                  v-if="ev.evidence_id"
                  :evidence-id="ev.evidence_id"
                  @click="onViewEvidenceById"
                />
                <template v-else>--</template>
              </span>
              <span class="cell-mono">{{ formatTime(ev.created_at) || '--' }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 V2X 信任事件。
          </div>
        </template>

        <!-- ===== Tab: reputation ===== -->
        <template v-else-if="activeTab === 'reputation'">
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">业务信誉</span>
            <span class="lifecycle-hint__text">
              此为 <strong>V2X 业务信誉（非区块链节点信誉）</strong>。
              <code>chain_node_reputation</code> 始终为 <code>false</code>。
            </span>
          </div>

          <div class="reputation-search">
            <input
              v-model="reputationSubjectInput"
              class="form-input"
              placeholder="输入 subject_id 查询 V2X 信誉"
              @keyup.enter="onLoadReputation"
            >
            <button
              class="action-btn"
              :disabled="reputationLoading"
              @click="onLoadReputation"
            >
              {{ reputationLoading ? '查询中' : '查询' }}
            </button>
          </div>

          <div
            v-if="reputationError"
            class="error-notice"
          >
            <span class="error-notice__icon">!</span>
            <span>{{ reputationError.message }}</span>
          </div>

          <div
            v-else-if="reputation"
            class="reputation-panel"
          >
            <ReputationScoreBar
              :score="reputation.score"
              :trust-level="reputation.trust_level"
              :risk-level="reputation.risk_level"
              :positive-count="reputation.positive_count"
              :negative-count="reputation.negative_count"
            />

            <div class="reputation-detail">
              <div class="reputation-detail__row">
                <span>subject_id</span>
                <strong class="cell-mono">{{ reputation.subject_id }}</strong>
              </div>
              <div class="reputation-detail__row">
                <span>service_status</span>
                <StatusPill
                  :status="reputation.service_status"
                  size="sm"
                />
              </div>
              <div class="reputation-detail__row">
                <span>数据来源</span>
                <strong>{{ reputation.source }}</strong>
              </div>
              <div class="reputation-detail__row">
                <span>事件统计</span>
                <span>
                  总: {{ reputation.event_count ?? 0 }} /
                  正向: {{ reputation.positive_count ?? 0 }} /
                  负向: {{ reputation.negative_count ?? 0 }}
                </span>
              </div>
              <div
                v-if="reputation.last_event_id"
                class="reputation-detail__row"
              >
                <span>最近事件</span>
                <span class="cell-mono">
                  {{ reputation.last_event_id }}
                  <ReasonCodeTag
                    v-if="reputation.last_reason_code"
                    :code="reputation.last_reason_code"
                  />
                </span>
              </div>
            </div>

            <div class="chain-node-notice">
              <span class="chain-node-notice__label">chain_node_reputation</span>
              <span class="badge badge--neutral">{{ reputation.chain_node_reputation }}</span>
              <span class="chain-node-notice__hint">
                V2X 业务信誉（非区块链节点信誉）
              </span>
            </div>
          </div>

          <div
            v-else
            class="placeholder"
          >
            输入 subject_id 查询 V2X 业务信誉
          </div>
        </template>

        <!-- ===== Tab: evidence ===== -->
        <template v-else-if="activeTab === 'evidence'">
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">Evidence</span>
            <span class="lifecycle-hint__text">
              聚合显示所有候选关联的 evidence 记录。
            </span>
          </div>

          <div
            v-if="evidenceCandidates.length"
            class="evidence-aggregate"
          >
            <div
              v-for="item in evidenceCandidates"
              :key="item.candidate_id"
              class="evidence-aggregate__item"
            >
              <div class="evidence-aggregate__header">
                <span class="cell-mono">{{ truncateId(item.candidate_id, 12) }}</span>
                <StatusPill :status="item.status" />
                <EvidenceLink
                  v-if="item.evidence_id"
                  :evidence-id="item.evidence_id"
                  @click="onViewEvidenceById"
                />
                <span
                  v-else
                  class="badge badge--muted"
                >NO_EVIDENCE</span>
              </div>
              <div class="evidence-aggregate__meta">
                <span>subject: {{ item.subject_id }}</span>
                <span>event: {{ item.event_type }}</span>
                <AnchorStatusCell
                  :anchor-status="item.anchor_status"
                  :tx-hash="item.tx_hash"
                  :block-number="item.block_number"
                  :evidence-id="item.evidence_id"
                  size="sm"
                />
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 evidence 记录
          </div>
        </template>
      </section>
    </template>

    <template #right>
      <section class="rail">
        <!-- Selected candidate detail -->
        <PanelCard
          v-if="selectedCandidate"
          title="Selected Candidate"
        >
          <div class="selected-detail">
            <div class="selected-detail__row">
              <span>candidate_id</span>
              <strong class="cell-mono">{{ truncateId(selectedCandidate.candidate_id, 16) }}</strong>
            </div>
            <div class="selected-detail__row">
              <span>subject_id</span>
              <strong class="cell-mono">{{ selectedCandidate.subject_id }}</strong>
            </div>
            <div class="selected-detail__row">
              <span>status</span>
              <StatusPill
                :status="selectedCandidate.status"
                size="sm"
              />
            </div>
            <div class="selected-detail__row">
              <span>support_count</span>
              <strong class="cell-mono">{{ selectedCandidate.support_count }}</strong>
            </div>
            <div class="selected-detail__row">
              <span>decision</span>
              <strong>{{ selectedCandidate.decision || '--' }}</strong>
            </div>
            <div class="selected-detail__row">
              <span>anchor</span>
              <AnchorStatusCell
                :anchor-status="selectedCandidate.anchor_status"
                :tx-hash="selectedCandidate.tx_hash"
                :block-number="selectedCandidate.block_number"
                :evidence-id="selectedCandidate.evidence_id"
                size="sm"
              />
            </div>
          </div>
        </PanelCard>
        <PanelCard
          v-else
          title="Selected Candidate"
        >
          <div class="placeholder">
            点击候选池中的行以选中
          </div>
        </PanelCard>

        <!-- Support entries list -->
        <PanelCard
          title="Support Entries"
          :extra="`${detailSupports.length} 条`"
        >
          <div
            v-if="detailSupports.length"
            class="support-entries"
          >
            <div
              v-for="sup in detailSupports"
              :key="sup.support_id"
              class="support-entries__item"
            >
              <div class="support-entries__row">
                <span class="cell-mono">{{ truncateId(sup.support_id, 10) }}</span>
                <span>{{ sup.support_type }}</span>
              </div>
              <div class="support-entries__sub">
                <span>src: {{ sup.source_id }}</span>
                <span>sig: {{ sup.signature_status }}</span>
                <span>rep: {{ sup.reputation_snapshot }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            选中 candidate 后显示 support 列表
          </div>
        </PanelCard>

        <!-- Reputation snapshot -->
        <PanelCard title="Reputation Snapshot">
          <div
            v-if="reputation"
            class="reputation-snapshot"
          >
            <ReputationScoreBar
              :score="reputation.score"
              :trust-level="reputation.trust_level"
              :risk-level="reputation.risk_level"
              :positive-count="reputation.positive_count"
              :negative-count="reputation.negative_count"
            />
            <div class="chain-node-notice chain-node-notice--compact">
              <span class="chain-node-notice__label">chain_node_reputation</span>
              <span class="badge badge--neutral">{{ reputation.chain_node_reputation }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            在 Reputation 标签页查询 subject 信誉后显示
          </div>
        </PanelCard>

        <!-- Info panel -->
        <PanelCard title="说明">
          <ul class="info-list">
            <li><strong>support_count</strong>：V2X 业务候选支持票，<em>不等于</em> 链共识投票。</li>
            <li><strong>TRUSTED</strong>：候选已通过阈值并触发 trust_event，<em>不是</em> 区块链 validator 准入。</li>
            <li><strong>reputation</strong>：业务实体信誉分，<em>不是</em> Besu 节点评分。</li>
            <li><strong>chain_node_reputation</strong>：始终为 <code>false</code>，V2X 信誉不反映链节点状态。</li>
            <li>ANCHORED 仅在 <code>tx_hash</code> 非空且 <code>block_number &gt; 0</code> 时显示。</li>
          </ul>
        </PanelCard>
      </section>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import StatusPill from '@/components/runtime/StatusPill.vue'
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import ReasonCodeTag from '@/components/workflow/ReasonCodeTag.vue'
import ReputationScoreBar from '@/components/workflow/ReputationScoreBar.vue'
import OpsStatusSummary from '@/components/workflow/OpsStatusSummary.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import {
  listV2XOpsCandidates,
  listV2XOpsEvents,
  getV2XOpsReputation,
  postV2XOpsCandidateAction,
  getV2XOpsCandidate,
  isBackendRequired,
  type V2XCandidateDetail,
  type V2XEventEntry,
  type V2XReputationDetail,
  type V2XSupportEntry,
} from '@/api/opsBusiness'
import { formatTime } from '@/utils/format'

// --- Tab type ---
type V2xTab = 'candidates' | 'detail' | 'events' | 'reputation' | 'evidence'
const activeTab = ref<V2xTab>('candidates')

const router = useRouter()

// --- Ops lifecycle state ---
const opsLoading = ref(false)
const opsError = ref<ApiFailureView | null>(null)
const opsBackendRequired = ref(false)
const opsCandidates = ref<V2XCandidateDetail[]>([])

const eventsLoading = ref(false)
const eventsError = ref<ApiFailureView | null>(null)
const opsEvents = ref<V2XEventEntry[]>([])

const reputationSubjectInput = ref('')
const reputationLoading = ref(false)
const reputationError = ref<ApiFailureView | null>(null)
const reputation = ref<V2XReputationDetail | null>(null)

// --- Candidate detail state ---
const selectedCandidateId = ref<string | null>(null)
const detailLoading = ref(false)
const detailError = ref<ApiFailureView | null>(null)
const detailCandidate = ref<V2XCandidateDetail | null>(null)
const detailSupports = ref<V2XSupportEntry[]>([])

// --- Action state ---
const actionLoading = ref(false)
const clearing = ref(false)
const actionText = ref('')

// --- Computed ---
const selectedCandidate = computed(() =>
  opsCandidates.value.find(c => c.candidate_id === selectedCandidateId.value) ?? null,
)

const trustedCount = computed(() => opsCandidates.value.filter(c => c.status === 'TRUSTED').length)
const rejectedCount = computed(() => opsCandidates.value.filter(c => c.status === 'REJECTED').length)
const pendingCount = computed(() => opsCandidates.value.filter(
  c => c.status === 'CANDIDATE_PENDING' || c.status === 'THRESHOLD_REACHED',
).length)
const riskCount = computed(() => opsCandidates.value.filter(c => c.risk_level === 'HIGH' || c.status === 'MARK_RISK').length)

const lastAnchorStatus = computed(() => {
  if (opsCandidates.value.length === 0) return null
  // Find the most recent candidate with an anchored status
  const anchored = opsCandidates.value.find(
    c => c.anchor_status && c.anchor_status !== 'NOT_CONFIGURED',
  )
  return anchored?.anchor_status ?? null
})

const nextAction = computed(() => {
  const hasPending = pendingCount.value > 0
  const hasExpired = opsCandidates.value.some(c => c.status === 'EXPIRED')
  if (hasPending && hasExpired) return 'Clear expired + review pending'
  if (hasPending) return 'Review pending candidates'
  if (hasExpired) return 'Clear expired candidates'
  return null
})

const evidenceCandidates = computed(() =>
  opsCandidates.value.filter(c => c.evidence_id),
)

const tabs = computed(() => [
  { key: 'candidates' as const, label: 'Candidate Pool', count: opsCandidates.value.length },
  { key: 'detail' as const, label: 'Candidate Detail' },
  { key: 'events' as const, label: 'Trust Events', count: opsEvents.value.length },
  { key: 'reputation' as const, label: 'Reputation' },
  { key: 'evidence' as const, label: 'Evidence', count: evidenceCandidates.value.length },
])

// --- Helpers ---
function truncateId(id: string, maxLen = 16): string {
  if (!id || id === '--') return '--'
  return id.length <= maxLen ? id : `${id.slice(0, maxLen)}...`
}

// --- Ops loaders ---
async function loadOpsCandidates(): Promise<void> {
  opsLoading.value = true
  opsError.value = null
  opsBackendRequired.value = false
  try {
    const res = await listV2XOpsCandidates({ limit: 100 })
    opsCandidates.value = res.items ?? []
  } catch (e) {
    opsError.value = toApiFailure(e)
    if (isBackendRequired(e)) opsBackendRequired.value = true
    opsCandidates.value = []
  } finally {
    opsLoading.value = false
  }
}

async function loadOpsEvents(): Promise<void> {
  eventsLoading.value = true
  eventsError.value = null
  try {
    const res = await listV2XOpsEvents({ limit: 100 })
    opsEvents.value = res.items ?? []
  } catch (e) {
    eventsError.value = toApiFailure(e)
    opsEvents.value = []
  } finally {
    eventsLoading.value = false
  }
}

async function onLoadReputation(): Promise<void> {
  if (!reputationSubjectInput.value.trim()) return
  reputationLoading.value = true
  reputationError.value = null
  try {
    reputation.value = await getV2XOpsReputation(reputationSubjectInput.value.trim())
  } catch (e) {
    reputationError.value = toApiFailure(e)
    reputation.value = null
  } finally {
    reputationLoading.value = false
  }
}

async function loadCandidateDetail(candidateId: string): Promise<void> {
  detailLoading.value = true
  detailError.value = null
  try {
    const res = await getV2XOpsCandidate(candidateId)
    detailCandidate.value = res.candidate
    detailSupports.value = res.supports ?? []
  } catch (e) {
    detailError.value = toApiFailure(e)
    detailCandidate.value = null
    detailSupports.value = []
  } finally {
    detailLoading.value = false
  }
}

// --- Actions ---
function onSelectCandidate(item: V2XCandidateDetail): void {
  selectedCandidateId.value = item.candidate_id
  loadCandidateDetail(item.candidate_id)
}

async function onAction(action: string): Promise<void> {
  if (!selectedCandidateId.value) return
  actionLoading.value = true
  actionText.value = ''
  try {
    await postV2XOpsCandidateAction(selectedCandidateId.value, {
      action: action as 'MARK_TRUSTED' | 'MARK_REJECTED' | 'CLEAR_EXPIRED' | 'MARK_RISK' | 'EXPORT_EVIDENCE',
    })
    actionText.value = `Action "${action}" executed on ${truncateId(selectedCandidateId.value, 10)}`
    await loadOpsCandidates()
    // Reload detail if still relevant
    if (selectedCandidateId.value) {
      await loadCandidateDetail(selectedCandidateId.value)
    }
  } catch (e) {
    const failure = toApiFailure(e)
    actionText.value = `${failure.code}: ${failure.message}`
  } finally {
    actionLoading.value = false
  }
}

async function onClearExpired(): Promise<void> {
  if (!confirm('确认清空所有 EXPIRED 候选？此操作会写 operator_audit。')) return
  clearing.value = true
  actionText.value = ''
  try {
    const expired = opsCandidates.value.filter(c => c.status === 'EXPIRED')
    if (expired.length > 0) {
      await Promise.all(
        expired.map(c =>
          postV2XOpsCandidateAction(c.candidate_id, {
            action: 'CLEAR_EXPIRED',
            confirm: true,
          }).catch(() => null),
        ),
      )
      actionText.value = `Cleared ${expired.length} expired candidates`
    } else {
      actionText.value = 'No expired candidates to clear'
    }
    await loadOpsCandidates()
  } catch (e) {
    const failure = toApiFailure(e)
    actionText.value = `${failure.code}: ${failure.message}`
  } finally {
    clearing.value = false
  }
}

function onViewEvidence(): void {
  if (selectedCandidate.value?.evidence_id) {
    // Navigate to evidence tab with the candidate's evidence
    activeTab.value = 'evidence'
  }
}

function onViewEvidenceById(evidenceId: string): void {
  // Could navigate or show a modal in the future; for now switch to evidence tab
  activeTab.value = 'evidence'
  void evidenceId // available for future use (modal, detail fetch, etc.)
}

// --- Tab watchers ---
watch(activeTab, async (tab) => {
  if (tab === 'events' && opsEvents.value.length === 0) await loadOpsEvents()
})

// --- Init ---
onMounted(async () => {
  await loadOpsCandidates()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.rail, .surface { height: 100%; min-height: 0; overflow-y: auto; padding: 12px; display: flex; flex-direction: column; gap: 10px; @include custom-scrollbar; }
.surface { background: rgba(11, 15, 20, 0.94); }
.surface__header span { color: rgba(74, 158, 255, 0.78); font-family: Consolas, 'SFMono-Regular', monospace; font-size: 11px; text-transform: uppercase; }
.surface__header h1 { margin: 4px 0 0; color: #e8fbff; font-size: 24px; }

.nav-btn, .action-btn {
  min-height: 34px; padding: 0 12px;
  border: 1px solid rgba(74, 158, 255, 0.22); border-radius: 8px;
  color: #4A9EFF; background: rgba(18, 24, 33, 0.78); cursor: pointer;
  font-size: $font-size-xs;
  transition: $transition-base;
  &:hover:not(:disabled) { background: rgba($color-primary, 0.15); }
  &:disabled { opacity: 0.55; cursor: not-allowed; }
}
.action-btn--success {
  color: $color-success;
  border-color: rgba($color-success, 0.32);
  background: rgba($color-success, 0.08);
  &:hover:not(:disabled) { background: rgba($color-success, 0.18); }
}
.action-btn--danger {
  color: $color-danger;
  border-color: rgba($color-danger, 0.32);
  background: rgba($color-danger, 0.08);
  &:hover:not(:disabled) { background: rgba($color-danger, 0.18); }
}
.action-btn--warning {
  color: $color-warning;
  border-color: rgba($color-warning, 0.32);
  background: rgba($color-warning, 0.08);
  &:hover:not(:disabled) { background: rgba($color-warning, 0.18); }
}
.action-btn--risk {
  color: #e879f9;
  border-color: rgba(232, 121, 249, 0.32);
  background: rgba(232, 121, 249, 0.08);
  &:hover:not(:disabled) { background: rgba(232, 121, 249, 0.18); }
}
.action-btn--xs {
  min-height: 24px; padding: 0 6px; font-size: 11px; border-radius: 4px;
  background: rgba($color-primary, 0.1);
  border-color: rgba($color-primary, 0.2);
  color: $color-primary;
  cursor: pointer;
  &:hover { background: rgba($color-primary, 0.2); }
}

.ops-actions {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.form-input {
  flex: 1; min-width: 0; padding: $spacing-xs $spacing-sm;
  background: rgba(0, 0, 0, 0.2); border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-primary; font-size: $font-size-xs; outline: none;
  &:focus { border-color: $color-primary; }
}

.reputation-search {
  display: flex; gap: $spacing-xs; margin-bottom: $spacing-sm;
}

// --- Table (candidates + events) ---
.table { display: grid; gap: 4px; }
.table__head, .table__row {
  display: grid;
  gap: 8px; align-items: center; min-height: 36px; padding: 0 10px; border-radius: 8px;
}
.table__head { color: #4A9EFF; background: rgba(74,158,255,.08); font-size: 12px; }

// Candidate pool: 12 columns
.table:not(.events-table) > .table__head,
.table:not(.events-table) > .table__row {
  grid-template-columns: 1fr 0.9fr 0.8fr 0.7fr 0.6fr 0.7fr 0.7fr 0.9fr 0.8fr 0.8fr 0.8fr 36px;
}

// Events table: 9 columns
.events-table > .table__head,
.events-table > .table__row {
  grid-template-columns: 1fr 0.9fr 0.7fr 0.8fr 0.8fr 0.7fr 0.9fr 0.8fr 0.9fr;
}

.table__row {
  color: $text-secondary; background: rgba(255,255,255,.025); font-size: 12px;
  cursor: pointer;
  &.is-trusted { border-left: 2px solid $color-success; }
  &.is-rejected { border-left: 2px solid $color-danger; }
  &.is-expired { border-left: 2px solid $color-warning; opacity: 0.7; }
  &.is-selected { background: rgba($color-primary, 0.08); border-left: 2px solid $color-primary; }
  & > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}
.table__row-actions { display: flex; align-items: center; justify-content: center; }

// --- Tab bar ---
.tab-bar { display: flex; gap: 4px; flex-wrap: wrap; border-bottom: 1px solid rgba(74,158,255,.14); padding-bottom: 8px; }
.tab-btn {
  display: inline-flex; align-items: center; gap: 6px;
  min-height: 32px; padding: 0 10px;
  border: 1px solid rgba(74,158,255,.16); border-radius: 999px;
  color: $text-tertiary; background: rgba(255,255,255,.025); cursor: pointer;
  font-size: $font-size-xs;
  &.is-active { color: #4A9EFF; border-color: rgba(74,158,255,.46); background: rgba(74,158,255,.1); }
  &__badge { font-family: Consolas, 'SFMono-Regular', monospace; font-size: 10px; color: #e8fbff; }
}

// --- Lifecycle hint ---
.lifecycle-hint {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  margin-bottom: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-info, 0.05);
  border: 1px dashed rgba($color-info, 0.32);
  &__tag {
    padding: 2px 8px; border-radius: $radius-full;
    background: rgba($color-info, 0.18); color: $color-info;
    font-size: 10px; font-family: $font-family-mono; letter-spacing: 0.04em;
    flex-shrink: 0;
  }
  &__text {
    color: $text-secondary; font-size: $font-size-xs; line-height: 1.5;
    code {
      color: $color-info; font-family: $font-family-mono; font-size: 10px;
      padding: 0 4px; background: rgba($color-info, 0.08); border-radius: 3px;
    }
  }
}

// --- Detail panel (center, detail tab) ---
.detail-panel {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  &__header {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    h3 { margin: 0; color: $text-primary; font-size: $font-size-base; }
  }
  &__section {
    margin-top: $spacing-sm;
    padding-top: $spacing-sm;
    border-top: 1px solid $border-subtle;
    h4 { margin: 0 0 $spacing-xs; color: $text-secondary; font-size: $font-size-sm; }
  }
}

.detail-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs $spacing-lg;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: 2px;
    padding: $spacing-xs 0;
  }
  &__label { font-size: 11px; color: $text-muted; }
  &__value { font-size: $font-size-xs; color: $text-primary; @include flex(row, flex-start, center); gap: $spacing-xs; }
}

// --- Supports list ---
.supports-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    padding: $spacing-xs;
    border: 1px solid rgba($color-primary, 0.12);
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.02);
  }
  &__row {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    font-size: 11px;
    color: $text-secondary;
    flex-wrap: wrap;
  }
}

// --- Reputation panel ---
.reputation-panel {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
}

.reputation-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__row {
    @include flex(row, space-between, center);
    font-size: $font-size-xs;
    span { color: $text-tertiary; }
    strong { color: $text-primary; }
  }
}

.chain-node-notice {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(148, 163, 184, 0.06);
  border: 1px solid rgba(148, 163, 184, 0.15);
  &--compact { padding: $spacing-xs; }
  &__label { font-family: $font-family-mono; font-size: 11px; color: $text-muted; }
  &__hint { font-size: 10px; color: $text-muted; }
}

// --- Evidence aggregate ---
.evidence-aggregate {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    padding: $spacing-xs $spacing-sm;
    border: 1px solid rgba($color-primary, 0.12);
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.02);
  }
  &__header {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    font-size: 12px;
    margin-bottom: 4px;
  }
  &__meta {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    font-size: 11px;
    color: $text-tertiary;
    flex-wrap: wrap;
  }
}

// --- Right rail: selected detail ---
.selected-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__row {
    @include flex(row, space-between, center);
    font-size: 11px;
    span { color: $text-muted; }
    strong { color: $text-primary; }
  }
}

// --- Right rail: support entries ---
.support-entries {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    padding: $spacing-xs;
    border-left: 2px solid rgba($color-primary, 0.26);
    border-radius: $radius-sm;
    background: rgba(255, 255, 255, 0.02);
  }
  &__row {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    font-size: 11px;
    color: $text-secondary;
  }
  &__sub {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    font-size: 10px;
    color: $text-muted;
    margin-top: 2px;
  }
}

.reputation-snapshot {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
}

// --- Info list ---
.info-list {
  margin: 0; padding-left: 18px;
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  li { color: $text-secondary; font-size: 11px; line-height: 1.6; }
  strong { color: $color-primary; }
  em { color: $color-warning; font-style: normal; }
  code { color: $color-info; font-family: $font-family-mono; font-size: 10px; }
}

.action-result {
  margin-top: $spacing-xs;
  padding: $spacing-xs;
  border-radius: $radius-sm;
  background: rgba($color-success, 0.06);
  border: 1px solid rgba($color-success, 0.2);
  color: $color-success;
  font-size: 11px;
  font-family: $font-family-mono;
}

.action-hint {
  margin: 6px 0 0;
  padding: $spacing-xs;
  border-radius: $radius-sm;
  background: rgba($color-warning, 0.06);
  border: 1px dashed rgba($color-warning, 0.32);
  color: $color-warning;
  font-size: 10px; line-height: 1.5;
  p { margin: 0; }
  strong { color: $color-warning; }
}

.error-notice {
  @include flex(row, flex-start, center);
  gap: $spacing-xs; padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  color: $color-danger; font-size: $font-size-xs;
}

.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px; border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%; animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
}
@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }

.placeholder { @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled; }

.badge {
  display: inline-flex; align-items: center; padding: 2px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03); flex-shrink: 0;
  &--warning { color: $color-warning; border-color: rgba($color-warning, 0.4); }
  &--neutral { color: $text-muted; border-color: rgba(148, 163, 184, 0.25); background: rgba(148, 163, 184, 0.06); }
  &--muted { color: $text-disabled; border-color: $border-color; }
}
</style>
