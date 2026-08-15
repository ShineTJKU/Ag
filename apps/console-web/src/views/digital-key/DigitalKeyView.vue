<template>
  <DashboardLayout>
    <!-- ─── Left column: OpsStatusSummary + Operations ─── -->
    <template #left>
      <div class="dk__left">
        <div class="topbar">
          <button
            class="nav-btn"
            @click="router.push('/dashboard')"
          >
            <span class="nav-btn__arrow">&#8249;</span>
            <span>返回总览</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="opsLoading"
            @click="onRefresh"
          >
            <span :class="['refresh-btn__icon', { 'is-spinning': opsLoading }]">&#8635;</span>
            <span>{{ opsLoading ? '加载中' : '刷新' }}</span>
          </button>
        </div>

        <!-- OpsStatusSummary -->
        <OpsStatusSummary
          title="数字钥匙运维状态"
          :pending="pendingRequestCount"
          :high-risk="revokedExpiredCount"
          :last-anchor-status="lastAnchorStatus"
          :next-action="nextAction"
        />

        <!-- Backend required notice -->
        <BackendRequiredNotice
          v-if="opsBackendRequired"
          code="BACKEND_REQUIRED"
          message="数字钥匙后端服务未配置，运维功能不可用。"
        />

        <!-- Error notice -->
        <div
          v-else-if="opsError"
          class="error-notice"
        >
          <span class="error-notice__icon">&#9888;</span>
          <span>{{ opsError.message }}</span>
        </div>

        <!-- Operations panel -->
        <PanelCard title="运维操作">
          <div class="ops-list">
            <!-- BACKEND-BUGFIX-WAVE-A A08 (FS-06): truthful NOT_AVAILABLE —
                 the create-request form is not implemented; the previous green
                 success toast fabricated completion. The capability returns via
                 platform/CPDL. -->
            <button
              class="op-btn op-btn--primary"
              disabled
              title="NOT_AVAILABLE：创建请求表单尚未接入；该能力后续将通过平台/CPDL 接回"
              @click="onCreateRequest"
            >
              <AppIcon
                name="plus"
                :size="14"
              />
              <span>Create Request（NOT_AVAILABLE）</span>
            </button>

            <div
              v-if="selectedItem?.type === 'request' && selectedItem.data.status === 'PENDING'"
              class="ops-divider"
            />
            <button
              v-if="selectedItem?.type === 'request' && selectedItem.data.status === 'PENDING'"
              class="op-btn op-btn--ok"
              :class="{ 'is-loading': opBusy.approve }"
              :disabled="anyOpBusy"
              @click="onApproveRequest"
            >
              <span>Approve</span>
              <span
                v-if="opBusy.approve"
                class="op-btn__spinner"
              >&#8635;</span>
            </button>
            <button
              v-if="selectedItem?.type === 'request' && selectedItem.data.status === 'PENDING'"
              class="op-btn op-btn--danger"
              :class="{ 'is-loading': opBusy.reject }"
              :disabled="anyOpBusy"
              @click="onRejectRequest"
            >
              <span>Reject</span>
              <span
                v-if="opBusy.reject"
                class="op-btn__spinner"
              >&#8635;</span>
            </button>

            <div
              v-if="selectedItem?.type === 'grant' && selectedItem.data.status === 'ACTIVE'"
              class="ops-divider"
            />
            <button
              v-if="selectedItem?.type === 'grant' && selectedItem.data.status === 'ACTIVE'"
              class="op-btn op-btn--danger"
              :class="{ 'is-loading': opBusy.revoke }"
              :disabled="anyOpBusy"
              @click="onRevokeSelected"
            >
              <AppIcon
                name="circle-x"
                :size="14"
              />
              <span>Revoke Grant</span>
              <span
                v-if="opBusy.revoke"
                class="op-btn__spinner"
              >&#8635;</span>
            </button>

            <div class="op-divider" />
            <button
              class="op-btn op-btn--info"
              @click="activeTab = 'audit'"
            >
              <AppIcon
                name="activity"
                :size="14"
              />
              <span>View Audit</span>
            </button>
            <button
              class="op-btn op-btn--secondary"
              @click="activeTab = 'evidence'"
            >
              <AppIcon
                name="file-text"
                :size="14"
              />
              <span>View Evidence</span>
            </button>
          </div>

          <transition name="op-result-fade">
            <div
              v-if="opResult"
              class="op-result"
              :class="`op-result--${opResult.type}`"
            >
              <span class="op-result__icon">{{ opResult.type === 'success' ? '&#10003;' : '&#10005;' }}</span>
              <span>{{ opResult.msg }}</span>
              <button
                class="op-result__close"
                @click="opResult = null"
              >
                &times;
              </button>
            </div>
          </transition>
        </PanelCard>

        <!-- Selection hint -->
        <PanelCard title="当前选择">
          <div
            v-if="selectedItem"
            class="selection-detail"
          >
            <div class="selection-detail__row">
              <span class="selection-detail__label">类型</span>
              <span class="selection-detail__value">{{ selectedItem.type === 'request' ? 'Request' : 'Grant' }}</span>
            </div>
            <div class="selection-detail__row">
              <span class="selection-detail__label">ID</span>
              <span class="selection-detail__value selection-detail__value--mono">
                {{ selectedItem.type === 'request' ? truncateId(selectedItem.data.request_id, 18) : truncateId(selectedItem.data.grant_id, 18) }}
              </span>
            </div>
            <div class="selection-detail__row">
              <span class="selection-detail__label">状态</span>
              <StatusPill
                :status="selectedItem.data.status"
                size="sm"
              />
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            在表格中选择一行以查看详情
          </div>
        </PanelCard>
      </div>
    </template>

    <!-- ─── Center column: Tab bar + Tables ─── -->
    <template #center>
      <div class="dk__center">
        <!-- Tab bar -->
        <div class="tab-bar">
          <button
            v-for="tab in TABS"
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

        <!-- ─── Requests tab ─── -->
        <PanelCard
          v-if="activeTab === 'requests'"
          title="Digital Key Requests"
          :extra="`${opsRequests.length} 条`"
        >
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">Request Flow</span>
            <span class="lifecycle-hint__text">
              Approved requests create grants. Requests != Grants.
              Authorization facts come from DB only, not client payloads.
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
            v-else-if="opsRequests.length"
            class="lifecycle-table"
          >
            <div class="lifecycle-table__head">
              <span>Request ID</span>
              <span>Vehicle / Gateway</span>
              <span>状态</span>
              <span>Decision</span>
              <span>Evidence</span>
              <span>Anchor</span>
              <span>Updated</span>
              <span>Action</span>
            </div>
            <div
              v-for="req in opsRequests"
              :key="req.request_id"
              class="lifecycle-table__row"
              :class="{
                'is-selected': selectedItem?.type === 'request' && selectedItem.data.request_id === req.request_id,
                'is-revoked': req.status === 'REVOKED',
                'is-rejected': req.status === 'REJECTED'
              }"
              @click="onSelectRequest(req)"
            >
              <span
                class="cell-mono"
                :title="req.request_id"
              >{{ truncateId(req.request_id, 14) }}</span>
              <span class="cell-text">
                <div>{{ req.vehicle_id || '--' }}</div>
                <div class="cell-text__sub">{{ req.gateway_id || '--' }}</div>
              </span>
              <span>
                <StatusPill
                  :status="req.status"
                  size="sm"
                />
              </span>
              <span class="cell-text">
                <div>{{ req.decision || '--' }}</div>
                <div
                  v-if="req.decided_by"
                  class="cell-text__sub"
                >by {{ truncateId(req.decided_by, 12) }}</div>
              </span>
              <span>
                <EvidenceLink
                  :evidence-id="req.evidence_id"
                  @click="onEvidenceClick"
                />
              </span>
              <span>
                <AnchorStatusCell
                  :anchor-status="req.anchor_status"
                  :tx-hash="req.tx_hash"
                  :block-number="req.block_number"
                  :evidence-id="req.evidence_id"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(req.updated_at) || '--' }}</span>
              <span>
                <button
                  v-if="req.status === 'PENDING'"
                  class="row-action-btn row-action-btn--approve"
                  title="Approve"
                  @click.stop="onSelectRequest(req); onApproveRequest()"
                >&#10003;</button>
                <button
                  v-if="req.status === 'PENDING'"
                  class="row-action-btn row-action-btn--reject"
                  title="Reject"
                  @click.stop="onSelectRequest(req); onRejectRequest()"
                >&#10005;</button>
                <span
                  v-else-if="req.grant_id"
                  class="cell-mono cell-text__sub"
                >&#8594; grant</span>
              </span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无数字钥匙请求记录
          </div>
        </PanelCard>

        <!-- ─── Grants tab ─── -->
        <PanelCard
          v-else-if="activeTab === 'grants'"
          title="Digital Key Grants"
          :extra="`${activeGrants.length} 条`"
        >
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">Grant Flow</span>
            <span class="lifecycle-hint__text">
              Grants are created by approved requests. Revoked/expired grants are NOT usable.
              See Revocations tab for terminated grants.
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
            v-else-if="activeGrants.length"
            class="lifecycle-table lifecycle-table--grants"
          >
            <div class="lifecycle-table__head">
              <span>Grant ID</span>
              <span>Holder / Vehicle</span>
              <span>状态</span>
              <span>Valid Until</span>
              <span>Revoke Reason</span>
              <span>Evidence</span>
              <span>Anchor</span>
              <span>Updated</span>
              <span>Action</span>
            </div>
            <div
              v-for="g in activeGrants"
              :key="g.grant_id"
              class="lifecycle-table__row"
              :class="{
                'is-selected': selectedItem?.type === 'grant' && selectedItem.data.grant_id === g.grant_id,
                'is-revoked': g.status === 'REVOKED',
                'is-expired': g.status === 'EXPIRED'
              }"
              @click="onSelectGrant(g)"
            >
              <span
                class="cell-mono"
                :title="g.grant_id"
              >{{ truncateId(g.grant_id, 14) }}</span>
              <span class="cell-text">
                <div>{{ g.holder_id || '--' }}</div>
                <div class="cell-text__sub">{{ g.vehicle_id || '--' }}</div>
              </span>
              <span>
                <StatusPill
                  :status="g.status"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(g.valid_until) || '--' }}</span>
              <span class="cell-text">
                <div v-if="g.revoke_reason">
                  <ReasonCodeTag :code="g.revoke_reason" />
                </div>
                <div v-else>--</div>
              </span>
              <span>
                <EvidenceLink
                  :evidence-id="g.evidence_id"
                  @click="onEvidenceClick"
                />
              </span>
              <span>
                <AnchorStatusCell
                  :anchor-status="g.anchor_status"
                  :tx-hash="g.tx_hash"
                  :block-number="g.block_number"
                  :evidence-id="g.evidence_id"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(g.updated_at) || '--' }}</span>
              <span>
                <button
                  v-if="g.status === 'ACTIVE'"
                  class="row-action-btn row-action-btn--revoke"
                  title="Revoke"
                  @click.stop="onSelectGrant(g); onRevokeSelected()"
                >&#10005;</button>
                <span
                  v-else
                  class="cell-text__sub"
                >--</span>
              </span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无活跃 Grants
          </div>
        </PanelCard>

        <!-- ─── Revocations tab (filtered from grants, NOT separate API) ─── -->
        <PanelCard
          v-else-if="activeTab === 'revocations'"
          title="Revocations / Expired"
          :extra="`${revokedExpiredGrants.length} 条`"
        >
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">Terminated</span>
            <span class="lifecycle-hint__text">
              Grants with status REVOKED or EXPIRED. These are NOT usable.
              Filtered from lifecycle grants -- no separate API call.
            </span>
          </div>

          <div
            v-if="opsLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 3"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="revokedExpiredGrants.length"
            class="lifecycle-table lifecycle-table--grants"
          >
            <div class="lifecycle-table__head">
              <span>Grant ID</span>
              <span>Holder / Vehicle</span>
              <span>状态</span>
              <span>Valid Until</span>
              <span>Revoke Reason</span>
              <span>Evidence</span>
              <span>Anchor</span>
              <span>Updated</span>
            </div>
            <div
              v-for="g in revokedExpiredGrants"
              :key="g.grant_id"
              class="lifecycle-table__row"
              :class="{
                'is-selected': selectedItem?.type === 'grant' && selectedItem.data.grant_id === g.grant_id,
                'is-revoked': g.status === 'REVOKED',
                'is-expired': g.status === 'EXPIRED'
              }"
              @click="onSelectGrant(g)"
            >
              <span
                class="cell-mono"
                :title="g.grant_id"
              >{{ truncateId(g.grant_id, 14) }}</span>
              <span class="cell-text">
                <div>{{ g.holder_id || '--' }}</div>
                <div class="cell-text__sub">{{ g.vehicle_id || '--' }}</div>
              </span>
              <span>
                <StatusPill
                  :status="g.status"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(g.valid_until) || '--' }}</span>
              <span class="cell-text">
                <div v-if="g.revoke_reason">
                  <ReasonCodeTag :code="g.revoke_reason" />
                </div>
                <div v-else>--</div>
              </span>
              <span>
                <EvidenceLink
                  :evidence-id="g.evidence_id"
                  @click="onEvidenceClick"
                />
              </span>
              <span>
                <AnchorStatusCell
                  :anchor-status="g.anchor_status"
                  :tx-hash="g.tx_hash"
                  :block-number="g.block_number"
                  :evidence-id="g.evidence_id"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(g.updated_at) || '--' }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无已吊销或已过期的 Grants
          </div>
        </PanelCard>

        <!-- ─── Audit tab ─── -->
        <PanelCard
          v-else-if="activeTab === 'audit'"
          title="Access Audit"
          :extra="`${opsAudits.length} 条`"
        >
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
            v-else-if="opsAudits.length"
            class="audit-timeline"
          >
            <div class="lifecycle-table lifecycle-table--audit">
              <div class="lifecycle-table__head">
                <span>Audit ID</span>
                <span>Grant ID</span>
                <span>Vehicle / Gateway</span>
                <span>Access Result</span>
                <span>Reason Code</span>
                <span>Evidence</span>
                <span>Created</span>
              </div>
              <div
                v-for="a in opsAudits"
                :key="a.audit_id"
                class="lifecycle-table__row"
                :class="{
                  'is-denied': a.access_result === 'DENIED',
                  'is-allowed': a.access_result === 'ALLOWED'
                }"
              >
                <span
                  class="cell-mono"
                  :title="a.audit_id"
                >{{ truncateId(a.audit_id, 14) }}</span>
                <span class="cell-mono">
                  <span v-if="a.grant_id">{{ truncateId(a.grant_id, 12) }}</span>
                  <span v-else>--</span>
                </span>
                <span class="cell-text">
                  <div>{{ a.vehicle_id || '--' }}</div>
                  <div class="cell-text__sub">{{ a.gateway_id || '--' }}</div>
                </span>
                <span>
                  <StatusPill
                    :status="a.access_result"
                    size="sm"
                  />
                </span>
                <span>
                  <ReasonCodeTag :code="a.reason_code" />
                </span>
                <span>
                  <EvidenceLink
                    :evidence-id="a.evidence_id"
                    @click="onEvidenceClick"
                  />
                </span>
                <span class="cell-time">{{ formatTime(a.created_at) || '--' }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无访问审计记录
          </div>
        </PanelCard>

        <!-- ─── Evidence tab (aggregated from requests + grants) ─── -->
        <PanelCard
          v-else-if="activeTab === 'evidence'"
          title="Evidence Summary"
          :extra="`${evidenceItems.length} 条`"
        >
          <div class="lifecycle-hint">
            <span class="lifecycle-hint__tag">Evidence</span>
            <span class="lifecycle-hint__text">
              Aggregated evidence_ids from requests and grants with anchor_status,
              tx_hash, and block_number. Does NOT trust payload self-reported fields.
            </span>
          </div>

          <div
            v-if="opsLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 3"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="evidenceItems.length"
            class="lifecycle-table lifecycle-table--evidence"
          >
            <div class="lifecycle-table__head">
              <span>Evidence ID</span>
              <span>Anchor Status</span>
              <span>Tx Hash</span>
              <span>Block #</span>
            </div>
            <div
              v-for="ev in evidenceItems"
              :key="ev.evidence_id"
              class="lifecycle-table__row"
            >
              <span>
                <EvidenceLink
                  :evidence-id="ev.evidence_id"
                  :truncated="18"
                  @click="onEvidenceClick"
                />
              </span>
              <span>
                <AnchorStatusCell
                  :anchor-status="ev.anchor_status"
                  :tx-hash="ev.tx_hash"
                  :block-number="ev.block_number"
                  :evidence-id="ev.evidence_id"
                  size="sm"
                />
              </span>
              <span class="cell-mono">
                <span v-if="ev.tx_hash">{{ truncateId(ev.tx_hash, 14) }}</span>
                <span v-else>--</span>
              </span>
              <span class="cell-mono">
                <span v-if="ev.block_number != null && ev.block_number > 0">{{ ev.block_number }}</span>
                <span v-else>--</span>
              </span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 Evidence 记录
          </div>
        </PanelCard>
      </div>
    </template>

    <!-- ─── Right column: Selected item detail ─── -->
    <template #right>
      <div class="dk__right">
        <!-- Request detail -->
        <PanelCard
          v-if="selectedItem?.type === 'request'"
          title="Request Detail"
        >
          <div class="detail-panel">
            <div class="detail-row">
              <span class="detail-label">Request ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.request_id }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Vehicle ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.vehicle_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Gateway ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.gateway_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Requester</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.requester_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Device</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.device_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Scopes</span>
              <span class="detail-value">
                <span
                  v-for="s in (selectedItem.data.requested_scopes || [])"
                  :key="s"
                  class="badge badge--info"
                  style="margin-right: 4px; margin-bottom: 2px;"
                >{{ s }}</span>
                <span v-if="!selectedItem.data.requested_scopes?.length">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Valid From</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.valid_from) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Valid Until</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.valid_until) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Reason</span>
              <span class="detail-value">{{ selectedItem.data.reason || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Risk Level</span>
              <span class="detail-value">
                <span
                  v-if="selectedItem.data.risk_level"
                  class="badge"
                  :class="{
                    'badge--danger': selectedItem.data.risk_level === 'HIGH',
                    'badge--warning': selectedItem.data.risk_level === 'MEDIUM',
                    'badge--success': selectedItem.data.risk_level === 'LOW'
                  }"
                >{{ selectedItem.data.risk_level }}</span>
                <span v-else>--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Risk Reasons</span>
              <span class="detail-value">
                <span v-if="selectedItem.data.risk_reasons?.length">
                  {{ selectedItem.data.risk_reasons.join(', ') }}
                </span>
                <span v-else>--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">状态</span>
              <StatusPill :status="selectedItem.data.status" />
            </div>
            <div class="detail-row">
              <span class="detail-label">Decision</span>
              <span class="detail-value">{{ selectedItem.data.decision || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Decision Reason</span>
              <span class="detail-value">{{ selectedItem.data.decision_reason || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Decided By</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.decided_by || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Decided At</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.decided_at) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Grant ID</span>
              <span class="detail-value detail-value--mono">
                <span v-if="selectedItem.data.grant_id">{{ selectedItem.data.grant_id }}</span>
                <span v-else class="detail-value--muted">-- (pending approval)</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Evidence</span>
              <span class="detail-value">
                <EvidenceLink
                  :evidence-id="selectedItem.data.evidence_id"
                  @click="onEvidenceClick"
                />
                <span v-if="!selectedItem.data.evidence_id">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Anchor Status</span>
              <span class="detail-value">
                <AnchorStatusCell
                  :anchor-status="selectedItem.data.anchor_status"
                  :tx-hash="selectedItem.data.tx_hash"
                  :block-number="selectedItem.data.block_number"
                  :evidence-id="selectedItem.data.evidence_id"
                  size="md"
                />
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Tx Hash</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.tx_hash || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Block #</span>
              <span class="detail-value detail-value--mono">
                <span v-if="selectedItem.data.block_number != null && selectedItem.data.block_number > 0">{{ selectedItem.data.block_number }}</span>
                <span v-else>--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Created</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.created_at) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Updated</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.updated_at) || '--' }}</span>
            </div>

            <!-- Action buttons for pending requests -->
            <div
              v-if="selectedItem.data.status === 'PENDING'"
              class="detail-actions"
            >
              <button
                class="revoke-btn revoke-btn--ok"
                :disabled="opBusy.approve"
                @click="onApproveRequest"
              >
                <span
                  v-if="opBusy.approve"
                  class="revoke-btn__spinner"
                >&#8635;</span>
                <span>{{ opBusy.approve ? 'Approving...' : 'Approve Request' }}</span>
              </button>
              <button
                class="revoke-btn"
                :disabled="opBusy.reject"
                @click="onRejectRequest"
              >
                <span
                  v-if="opBusy.reject"
                  class="revoke-btn__spinner"
                >&#8635;</span>
                <span>{{ opBusy.reject ? 'Rejecting...' : 'Reject Request' }}</span>
              </button>
            </div>
          </div>
        </PanelCard>

        <!-- Grant detail -->
        <PanelCard
          v-else-if="selectedItem?.type === 'grant'"
          title="Grant Detail"
        >
          <div class="detail-panel">
            <div class="detail-row">
              <span class="detail-label">Grant ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.grant_id }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Request ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.request_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Vehicle ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.vehicle_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Gateway ID</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.gateway_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Holder</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.holder_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Device</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.device_id || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Scopes</span>
              <span class="detail-value">
                <span
                  v-for="s in (selectedItem.data.scopes || [])"
                  :key="s"
                  class="badge badge--info"
                  style="margin-right: 4px; margin-bottom: 2px;"
                >{{ s }}</span>
                <span v-if="!selectedItem.data.scopes?.length">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">状态</span>
              <StatusPill :status="selectedItem.data.status" />
            </div>
            <div class="detail-row">
              <span class="detail-label">Valid From</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.valid_from) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Valid Until</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.valid_until) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Revoked At</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.revoked_at) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Revoked By</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.revoked_by || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Revoke Reason</span>
              <span class="detail-value">
                <ReasonCodeTag :code="selectedItem.data.revoke_reason" />
                <span v-if="!selectedItem.data.revoke_reason">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Evidence</span>
              <span class="detail-value">
                <EvidenceLink
                  :evidence-id="selectedItem.data.evidence_id"
                  @click="onEvidenceClick"
                />
                <span v-if="!selectedItem.data.evidence_id">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Revoke Evidence</span>
              <span class="detail-value">
                <EvidenceLink
                  :evidence-id="selectedItem.data.revoke_evidence_id"
                  @click="onEvidenceClick"
                />
                <span v-if="!selectedItem.data.revoke_evidence_id">--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Anchor Status</span>
              <span class="detail-value">
                <AnchorStatusCell
                  :anchor-status="selectedItem.data.anchor_status"
                  :tx-hash="selectedItem.data.tx_hash"
                  :block-number="selectedItem.data.block_number"
                  :evidence-id="selectedItem.data.evidence_id"
                  size="md"
                />
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Tx Hash</span>
              <span class="detail-value detail-value--mono">{{ selectedItem.data.tx_hash || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Block #</span>
              <span class="detail-value detail-value--mono">
                <span v-if="selectedItem.data.block_number != null && selectedItem.data.block_number > 0">{{ selectedItem.data.block_number }}</span>
                <span v-else>--</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Created</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.created_at) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Updated</span>
              <span class="detail-value">{{ formatTime(selectedItem.data.updated_at) || '--' }}</span>
            </div>

            <!-- Revoke button for active grants -->
            <button
              v-if="selectedItem.data.status === 'ACTIVE'"
              class="revoke-btn"
              :disabled="opBusy.revoke"
              @click="onRevokeSelected"
            >
              <span
                v-if="opBusy.revoke"
                class="revoke-btn__spinner"
              >&#8635;</span>
              <span>{{ opBusy.revoke ? 'Revoking...' : 'Revoke This Grant' }}</span>
            </button>
            <div
              v-else-if="selectedItem.data.status === 'REVOKED' || selectedItem.data.status === 'EXPIRED'"
              class="detail-notice"
            >
              This grant is {{ selectedItem.data.status.toLowerCase() }} and is NOT usable.
            </div>
          </div>
        </PanelCard>

        <!-- No selection -->
        <PanelCard
          v-else
          title="Detail"
        >
          <div class="placeholder placeholder--tall">
            点击表格行查看请求或 Grant 详情
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import StatusPill from '@/components/runtime/StatusPill.vue'
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import ReasonCodeTag from '@/components/workflow/ReasonCodeTag.vue'
import OpsStatusSummary from '@/components/workflow/OpsStatusSummary.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import {
  listDigitalKeyOpsRequests,
  listDigitalKeyOpsGrants,
  getDigitalKeyOpsAuditTimeline,
  revokeDigitalKeyOpsGrant,
  decideDigitalKeyOpsRequest,
  displayAnchorStatus,
  isBackendRequired,
  type DigitalKeyRequestDetail,
  type DigitalKeyGrantDetail,
  type DigitalKeyAuditEntry,
} from '@/api/opsBusiness'
import { formatTime } from '@/utils/format'

// ─── Tab type ───
type DkTab = 'requests' | 'grants' | 'revocations' | 'audit' | 'evidence'
const activeTab = ref<DkTab>('requests')

const router = useRouter()

// ─── Ops state (replaces all legacy digitalKey state) ───
const opsLoading = ref(false)
const opsError = ref<ApiFailureView | null>(null)
const opsBackendRequired = ref(false)
const opsRequests = ref<DigitalKeyRequestDetail[]>([])
const opsGrants = ref<DigitalKeyGrantDetail[]>([])
const opsAudits = ref<DigitalKeyAuditEntry[]>([])

// ─── Selected item (request or grant) ───
interface SelectedRequest {
  type: 'request'
  data: DigitalKeyRequestDetail
}
interface SelectedGrant {
  type: 'grant'
  data: DigitalKeyGrantDetail
}
const selectedItem = ref<SelectedRequest | SelectedGrant | null>(null)

// ─── Operation state ───
interface OpResult { type: 'success' | 'error'; msg: string }
const opResult = ref<OpResult | null>(null)
const opBusy = reactive({ revoke: false, approve: false, reject: false })
const anyOpBusy = computed(() => opBusy.revoke || opBusy.approve || opBusy.reject)

// ─── Computed: active grants (not revoked/expired) ───
const activeGrants = computed(() =>
  opsGrants.value.filter(g => g.status !== 'REVOKED' && g.status !== 'EXPIRED'),
)

// ─── Computed: revoked/expired grants (filtered, NOT separate API) ───
const revokedExpiredGrants = computed(() =>
  opsGrants.value.filter(g => g.status === 'REVOKED' || g.status === 'EXPIRED'),
)

// ─── Computed: pending request count ───
const pendingRequestCount = computed(() =>
  opsRequests.value.filter(r => r.status === 'PENDING').length,
)

// ─── Computed: revoked/expired count ───
const revokedExpiredCount = computed(() => revokedExpiredGrants.value.length)

// ─── Computed: last anchor status across all items ───
const lastAnchorStatus = computed<string | null>(() => {
  const allItems: Array<{ anchor_status: string | null; tx_hash: string | null; block_number: number | null }> = [
    ...opsRequests.value,
    ...opsGrants.value,
  ]
  // Find the most recently updated item with an anchor_status
  const sorted = allItems
    .filter(i => i.anchor_status)
    .sort((a, b) => {
      // We don't have updated_at on the generic type, so just use the last in list
      return 0
    })
  if (sorted.length === 0) return null
  const last = sorted[sorted.length - 1]
  return displayAnchorStatus(last.anchor_status, last.tx_hash, last.block_number)
})

// ─── Computed: next action ───
const nextAction = computed<string | null>(() => {
  if (pendingRequestCount.value > 0) return `${pendingRequestCount.value} request(s) pending`
  if (activeGrants.value.length === 0 && opsRequests.value.length > 0) return 'No active grants'
  return null
})

// ─── Computed: evidence items aggregated from requests + grants ───
const evidenceItems = computed(() => {
  const map = new Map<string, { evidence_id: string; anchor_status: string | null; tx_hash: string | null; block_number: number | null }>()

  for (const req of opsRequests.value) {
    if (req.evidence_id && !map.has(req.evidence_id)) {
      map.set(req.evidence_id, {
        evidence_id: req.evidence_id,
        anchor_status: req.anchor_status,
        tx_hash: req.tx_hash,
        block_number: req.block_number,
      })
    }
  }
  for (const g of opsGrants.value) {
    if (g.evidence_id && !map.has(g.evidence_id)) {
      map.set(g.evidence_id, {
        evidence_id: g.evidence_id,
        anchor_status: g.anchor_status,
        tx_hash: g.tx_hash,
        block_number: g.block_number,
      })
    }
  }
  return Array.from(map.values())
})

// ─── Tab definitions ───
const TABS = computed(() => [
  { key: 'requests' as const, label: 'Requests', count: opsRequests.value.length },
  { key: 'grants' as const, label: 'Grants', count: activeGrants.value.length },
  { key: 'revocations' as const, label: 'Revocations/Expired', count: revokedExpiredGrants.value.length || undefined },
  { key: 'audit' as const, label: 'Access Audit', count: opsAudits.value.length || undefined },
  { key: 'evidence' as const, label: 'Evidence', count: evidenceItems.value.length || undefined },
])

// ─── Helpers ───
function truncateId(id: string | null | undefined, maxLen = 16): string {
  if (!id || id === '--') return '--'
  return id.length <= maxLen ? id : `${id.slice(0, maxLen)}...`
}

function setOpResult(type: OpResult['type'], msg: string) {
  opResult.value = { type, msg }
  if (type === 'success') setTimeout(() => { opResult.value = null }, 6000)
}

// ─── Selection handlers ───
function onSelectRequest(req: DigitalKeyRequestDetail) {
  if (selectedItem.value?.type === 'request' && selectedItem.value.data.request_id === req.request_id) {
    selectedItem.value = null
  } else {
    selectedItem.value = { type: 'request', data: req }
  }
}

function onSelectGrant(g: DigitalKeyGrantDetail) {
  if (selectedItem.value?.type === 'grant' && selectedItem.value.data.grant_id === g.grant_id) {
    selectedItem.value = null
  } else {
    selectedItem.value = { type: 'grant', data: g }
  }
}

function onEvidenceClick(evidenceId: string) {
  // Placeholder: navigate to evidence detail or switch to evidence tab
  activeTab.value = 'evidence'
}

// ─── Operation handlers ───
function onCreateRequest() {
  // BACKEND-BUGFIX-WAVE-A A08 (FS-06): truthful NOT_AVAILABLE — the create
  // request form is not implemented; a green success toast here was a fake
  // completion. Show the honest state instead.
  setOpResult('error', 'NOT_AVAILABLE：创建请求表单尚未接入；该能力后续将通过平台/CPDL 接回')
}

async function onApproveRequest(): Promise<void> {
  if (selectedItem.value?.type !== 'request' || selectedItem.value.data.status !== 'PENDING') return
  opBusy.approve = true
  opResult.value = null
  try {
    const req = selectedItem.value.data
    await decideDigitalKeyOpsRequest(req.request_id, {
      decision: 'APPROVE',
      decided_by: 'console-operator',
    })
    setOpResult('success', `Request ${truncateId(req.request_id, 14)} approved`)
    await onLoadOpsData()
    selectedItem.value = null
  } catch (e: any) {
    setOpResult('error', `Approve failed: ${e.message}`)
  } finally {
    opBusy.approve = false
  }
}

async function onRejectRequest(): Promise<void> {
  if (selectedItem.value?.type !== 'request' || selectedItem.value.data.status !== 'PENDING') return
  opBusy.reject = true
  opResult.value = null
  try {
    const req = selectedItem.value.data
    await decideDigitalKeyOpsRequest(req.request_id, {
      decision: 'REJECT',
      decided_by: 'console-operator',
      decision_reason: 'Operator rejected via console',
    })
    setOpResult('success', `Request ${truncateId(req.request_id, 14)} rejected`)
    await onLoadOpsData()
    selectedItem.value = null
  } catch (e: any) {
    setOpResult('error', `Reject failed: ${e.message}`)
  } finally {
    opBusy.reject = false
  }
}

async function onRevokeSelected(): Promise<void> {
  if (selectedItem.value?.type !== 'grant' || selectedItem.value.data.status !== 'ACTIVE') return
  opBusy.revoke = true
  opResult.value = null
  try {
    const g = selectedItem.value.data
    await revokeDigitalKeyOpsGrant(g.grant_id, {
      revoked_by: 'console-operator',
      reason: 'Operator revoked via console',
    })
    setOpResult('success', `Grant ${truncateId(g.grant_id, 14)} revoked`)
    await onLoadOpsData()
    selectedItem.value = null
  } catch (e: any) {
    setOpResult('error', `Revoke failed: ${e.message}`)
  } finally {
    opBusy.revoke = false
  }
}

// ─── Data loading ───
async function onLoadOpsData(): Promise<void> {
  opsLoading.value = true
  opsError.value = null
  opsBackendRequired.value = false
  try {
    const [reqs, grants, audits] = await Promise.all([
      listDigitalKeyOpsRequests({ limit: 100 }),
      listDigitalKeyOpsGrants({ limit: 100 }),
      getDigitalKeyOpsAuditTimeline({ limit: 100 }),
    ])
    opsRequests.value = reqs.items ?? []
    opsGrants.value = grants.items ?? []
    opsAudits.value = audits.items ?? []
  } catch (e) {
    opsError.value = toApiFailure(e)
    if (isBackendRequired(e)) {
      opsBackendRequired.value = true
    }
    opsRequests.value = []
    opsGrants.value = []
    opsAudits.value = []
  } finally {
    opsLoading.value = false
  }
}

async function onRefresh(): Promise<void> {
  await onLoadOpsData()
}

// Tab switch lazy-load: all data is loaded in one call, so no per-tab loading needed
watch(activeTab, () => {
  // Data is already loaded; no additional fetch required
})

onMounted(async () => {
  await onLoadOpsData()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.dk {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
    height: 100%;
    padding: $spacing-sm;
    overflow-y: auto;
    @include custom-scrollbar;
  }
}

.topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.nav-btn {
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

// ── Error notice ──
.error-notice {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  border-radius: $radius-sm;
  color: $color-danger;
  font-size: $font-size-xs;
  &__icon { font-size: $font-size-sm; }
}

// ── Operations ──
.ops-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.ops-divider { height: 1px; background: $border-color; margin: $spacing-xs 0; }

.op-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-sm $spacing-md;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;
  border: 1px solid transparent;
  &__spinner { display: inline-block; animation: spin 0.7s linear infinite; margin-left: auto; }

  &--primary {
    background: rgba($color-primary, 0.08);
    border-color: rgba($color-primary, 0.35);
    color: $color-primary;
    &:hover:not(:disabled) { background: rgba($color-primary, 0.18); @include box-glow($color-primary, 0.3); }
  }
  &--danger {
    background: rgba($color-danger, 0.08);
    border-color: rgba($color-danger, 0.35);
    color: $color-danger;
    &:hover:not(:disabled) { background: rgba($color-danger, 0.18); @include box-glow($color-danger, 0.3); }
    &:disabled { opacity: 0.4; cursor: not-allowed; }
  }
  &--ok {
    background: rgba($color-success, 0.08);
    border-color: rgba($color-success, 0.35);
    color: $color-success;
    &:hover:not(:disabled) { background: rgba($color-success, 0.18); @include box-glow($color-success, 0.3); }
    &:disabled { opacity: 0.4; cursor: not-allowed; }
  }
  &--info {
    background: rgba($color-info, 0.08);
    border-color: rgba($color-info, 0.35);
    color: $color-info;
    &:hover { background: rgba($color-info, 0.18); }
  }
  &--secondary {
    background: rgba(255,255,255,0.04);
    border-color: $border-color;
    color: $text-secondary;
    &:hover { background: rgba(255,255,255,0.08); }
  }
  &.is-loading { cursor: wait; }
}

.op-result {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  border: 1px solid;
  margin-top: $spacing-xs;
  &--success { background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); color: $color-success; }
  &--error { background: rgba($color-danger, 0.08); border-color: rgba($color-danger, 0.3); color: $color-danger; }
  &__icon { flex-shrink: 0; }
  &__close { background: none; border: none; color: inherit; cursor: pointer; opacity: 0.6; margin-left: auto; font-size: $font-size-sm; &:hover { opacity: 1; } }
}
.op-result-fade-enter-active, .op-result-fade-leave-active { transition: opacity 0.25s, transform 0.25s; }
.op-result-fade-enter-from, .op-result-fade-leave-to { opacity: 0; transform: translateY(-6px); }

// ── Selection detail (left column) ──
.selection-detail { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.selection-detail__row {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-xs 0;
  border-bottom: 1px solid rgba($border-color, 0.5);
  &:last-of-type { border-bottom: none; }
}
.selection-detail__label { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; width: 40px; }
.selection-detail__value {
  font-size: $font-size-xs;
  color: $text-secondary;
  flex: 1;
  word-break: break-all;
  &--mono { font-family: $font-family-mono; color: $color-primary; }
}

// ── Lifecycle hint ──
.lifecycle-hint {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  margin-bottom: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-info, 0.05);
  border: 1px dashed rgba($color-info, 0.32);
  &__tag {
    padding: 2px 8px;
    border-radius: $radius-full;
    background: rgba($color-info, 0.18);
    color: $color-info;
    font-size: 10px;
    font-family: $font-family-mono;
    letter-spacing: 0.04em;
    flex-shrink: 0;
  }
  &__text {
    color: $text-secondary;
    font-size: $font-size-xs;
    line-height: 1.5;
    code {
      color: $color-info;
      font-family: $font-family-mono;
      font-size: 10px;
      padding: 0 4px;
      background: rgba($color-info, 0.08);
      border-radius: 3px;
    }
  }
}

// ── Tab bar ──
.tab-bar {
  @include flex(row, flex-start, center);
  gap: 2px;
  padding: 0 $spacing-xs;
  border-bottom: 1px solid $border-color;
}
.tab-btn {
  @include flex(row, center, center);
  gap: $spacing-xs;
  padding: $spacing-sm $spacing-md;
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  font-size: $font-size-sm;
  color: $text-tertiary;
  cursor: pointer;
  transition: $transition-base;
  margin-bottom: -1px;
  &.is-active { color: $color-primary; border-bottom-color: $color-primary; @include text-glow($color-primary, 0.3); }
  &:hover:not(.is-active) { color: $text-secondary; }
  &__badge {
    font-family: $font-family-mono;
    font-size: 10px;
    padding: 1px 5px;
    background: rgba($color-primary, 0.12);
    color: $color-primary;
    border-radius: $radius-full;
  }
}

// ── Lifecycle table (shared grid for all tabs) ──
.lifecycle-table {
  @include flex(column, flex-start, stretch);
  gap: 2px;
  overflow-x: auto;

  &__head, &__row {
    display: grid;
    grid-template-columns: repeat(8, minmax(0, 1fr));
    gap: 8px;
    align-items: center;
    min-height: 36px;
    padding: 0 10px;
    border-radius: $radius-sm;
    font-size: $font-size-xs;
  }

  &--grants &__head,
  &--grants &__row {
    grid-template-columns: repeat(9, minmax(0, 1fr));
  }

  &--audit &__head,
  &--audit &__row {
    grid-template-columns: repeat(7, minmax(0, 1fr));
  }

  &--evidence &__head,
  &--evidence &__row {
    grid-template-columns: 2fr 1.5fr 1.5fr 1fr;
  }

  &__head {
    color: $color-primary;
    background: rgba($color-primary, 0.08);
    font-weight: 600;
    position: sticky;
    top: 0;
    z-index: 1;
  }

  &__row {
    color: $text-secondary;
    background: rgba(255,255,255,0.025);
    cursor: pointer;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); }
    &.is-selected { background: rgba($color-primary, 0.1); border-color: rgba($color-primary, 0.4); }
    &.is-revoked { border-left: 2px solid $color-danger; }
    &.is-rejected { border-left: 2px solid $color-warning; }
    &.is-expired { border-left: 2px solid $color-warning; opacity: 0.7; }
    &.is-denied { border-left: 2px solid $color-danger; }
    &.is-allowed { border-left: 2px solid $color-success; }
    & > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  }
}

.lifecycle-table__row .cell-text__sub {
  font-size: 10px;
  color: $text-tertiary;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

// ── Row action buttons ──
.row-action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: $radius-sm;
  border: 1px solid;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  transition: $transition-base;
  flex-shrink: 0;

  &--approve {
    color: $color-success;
    border-color: rgba($color-success, 0.35);
    background: rgba($color-success, 0.08);
    &:hover { background: rgba($color-success, 0.2); }
  }
  &--reject {
    color: $color-warning;
    border-color: rgba($color-warning, 0.35);
    background: rgba($color-warning, 0.08);
    &:hover { background: rgba($color-warning, 0.2); }
  }
  &--revoke {
    color: $color-danger;
    border-color: rgba($color-danger, 0.35);
    background: rgba($color-danger, 0.08);
    &:hover { background: rgba($color-danger, 0.2); }
  }
}

// ── Cell styles ──
.cell-mono { font-family: $font-family-mono; color: $color-primary; @include text-ellipsis(1); }
.cell-text { color: $text-secondary; @include text-ellipsis(1); }
.cell-time { font-size: 10px; color: $text-tertiary; @include text-ellipsis(1); }

// ── Detail panel (right column) ──
.detail-panel { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.detail-row {
  @include flex(row, flex-start, flex-start);
  gap: $spacing-sm;
  padding: $spacing-xs 0;
  border-bottom: 1px solid rgba($border-color, 0.5);
  &:last-of-type { border-bottom: none; }
}
.detail-label { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; width: 88px; padding-top: 1px; }
.detail-value {
  font-size: $font-size-xs;
  color: $text-secondary;
  flex: 1;
  word-break: break-all;
  &--mono { font-family: $font-family-mono; color: $color-primary; }
  &--muted { color: $text-disabled; }
  &--warn { color: $color-warning; }
  &--danger { color: $color-danger; }
}

.detail-actions {
  @include flex(row, stretch, stretch);
  gap: $spacing-xs;
  margin-top: $spacing-sm;
}

.detail-notice {
  margin-top: $spacing-sm;
  padding: $spacing-sm;
  background: rgba($color-warning, 0.06);
  border: 1px solid rgba($color-warning, 0.3);
  border-radius: $radius-sm;
  color: $color-warning;
  font-size: $font-size-xs;
  font-family: $font-family-mono;
}

// ── Revoke / action button (detail panel) ──
.revoke-btn {
  @include flex(row, center, center);
  gap: $spacing-xs;
  width: 100%;
  margin-top: $spacing-sm;
  padding: $spacing-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.35);
  border-radius: $radius-sm;
  color: $color-danger;
  font-size: $font-size-sm;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;
  &__spinner { display: inline-block; animation: spin 0.7s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-danger, 0.18); @include box-glow($color-danger, 0.3); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }

  &--ok {
    background: rgba($color-success, 0.08);
    border-color: rgba($color-success, 0.35);
    color: $color-success;
    &:hover:not(:disabled) { background: rgba($color-success, 0.18); @include box-glow($color-success, 0.3); }
  }
}

// ── Badges ──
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
  &--danger { color: $color-danger; border-color: rgba($color-danger, 0.4); }
  &--success { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--info { color: $color-info; border-color: rgba($color-info, 0.4); }
}

.placeholder {
  @include flex-center;
  padding: $spacing-lg 0;
  font-size: $font-size-sm;
  color: $text-disabled;
  &--tall { min-height: 120px; }
}

.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.skeleton {
  border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%;
  animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--sm { height: 28px; }
  &--md { height: 40px; }
  &--line { height: 36px; width: 100%; }
}

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
