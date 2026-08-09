<template>
  <DashboardLayout>
    <template #left>
      <div class="governance__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">&#8249;</span>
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
            >&#8635;</span>
            <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <!-- Tab switcher at top of left panel -->
        <div class="gov-tabs">
          <button
            class="gov-tabs__btn"
            :class="{ 'is-active': activeTab === 'business' }"
            @click="activeTab = 'business'"
          >
            业务治理 (Business)
          </button>
          <button
            class="gov-tabs__btn"
            :class="{ 'is-active': activeTab === 'chain' }"
            @click="activeTab = 'chain'"
          >
            链治理 (Chain)
          </button>
        </div>

        <!-- ════════════════════════════════════════════════════════
             BUSINESS GOVERNANCE TAB (default)
             ════════════════════════════════════════════════════════ -->
        <template v-if="activeTab === 'business'">
          <!-- Panel: Entity Reputation -->
          <PanelCard
            title="业务实体信誉（非 Besu validator 信誉）"
            :extra="'独立状态机'"
          >
            <BackendRequiredNotice
              v-if="repBackendRequired"
              message="信誉服务后端未配置，无法查询业务实体信誉"
              code="BACKEND_REQUIRED"
            />

            <template v-else-if="repError">
              <div class="rep-error">
                <span class="rep-error__icon">&#x26A0;</span>
                <span>{{ repError.message }}</span>
              </div>
            </template>

            <template v-else>
              <div class="rep-search">
                <input
                  v-model="repSubjectInput"
                  class="form-input"
                  placeholder="输入 subject_id 查询"
                  @keyup.enter="onLoadReputation"
                >
                <button
                  class="action-btn action-btn--submit"
                  :disabled="repLoading"
                  @click="onLoadReputation"
                >
                  {{ repLoading ? '查询中' : '查询' }}
                </button>
              </div>

              <div
                v-if="repLoading"
                class="skeleton-box"
              >
                <div class="skeleton skeleton--line" />
                <div class="skeleton skeleton--line" />
                <div class="skeleton skeleton--line" />
              </div>

              <div
                v-else-if="repState"
                class="rep-detail"
              >
                <div class="rep-detail__header">
                  <span class="rep-detail__subject cell-mono">{{ repState.subject_id }}</span>
                  <span class="rep-detail__type">({{ repState.subject_type }})</span>
                </div>

                <!-- Use dedicated ReputationScoreBar component -->
                <ReputationScoreBar
                  :score="repState.score"
                  :trust-level="repState.trust_level"
                  :risk-level="repState.risk_level"
                  :positive-count="repState.positive_count"
                  :negative-count="repState.negative_count"
                />

                <div class="rep-detail__row">
                  <span>service_status</span>
                  <StatusPill :status="repState.service_status" />
                </div>

                <div
                  v-if="repState.last_reason_code"
                  class="rep-detail__row"
                >
                  <span>last_reason_code</span>
                  <ReasonCodeTag :code="repState.last_reason_code" />
                </div>

                <div class="rep-detail__row">
                  <span>last_updated_at</span>
                  <strong class="cell-mono">{{ formatTime(repState.last_updated_at) || '--' }}</strong>
                </div>

                <!-- chain_checkpoint_status: always NOT_CONFIGURED -->
                <div class="rep-detail__row">
                  <span>chain_checkpoint_status</span>
                  <span
                    class="badge"
                    style="color: #94A3B8; border-color: rgba(148,163,184,0.25);"
                  >NOT_CONFIGURED</span>
                </div>

                <div class="rep-detail__hint">
                  <span class="rep-detail__hint-tag">业务信誉</span>
                  <span>此为 vehicle / gateway / publisher / v2x source 的业务信誉分，<strong>不是</strong> Besu / QBFT 链节点评分。</span>
                </div>

                <!-- Recent events from the lookup response -->
                <div
                  v-if="repRecentEvents.length"
                  class="rep-events"
                >
                  <div class="rep-events__title">
                    最近 Reputation Events ({{ repRecentEvents.length }})
                  </div>
                  <div
                    v-for="ev in repRecentEvents.slice(0, 5)"
                    :key="ev.reputation_event_id"
                    class="rep-event"
                  >
                    <div class="rep-event__header">
                      <span class="rep-event__type">{{ ev.event_type }}</span>
                      <ReasonCodeTag
                        v-if="ev.reason_code"
                        :code="ev.reason_code"
                      />
                      <span class="rep-event__time">{{ formatTime(ev.created_at) || '--' }}</span>
                    </div>
                    <div class="rep-event__score">
                      {{ ev.score_before.toFixed(2) }} → {{ ev.score_after.toFixed(2) }}
                      ({{ ev.score_delta > 0 ? '+' : '' }}{{ ev.score_delta.toFixed(2) }})
                    </div>
                    <div class="rep-event__anchor">
                      <span class="rep-event__anchor-label">evidence anchor:</span>
                      <AnchorStatusCell
                        :anchor-status="ev.anchor_status"
                        :tx-hash="ev.tx_hash"
                        :block-number="ev.block_number"
                        :evidence-id="ev.evidence_id"
                        size="sm"
                      />
                    </div>
                    <div
                      v-if="ev.evidence_id"
                      class="rep-event__evidence"
                    >
                      <EvidenceLink :evidence-id="ev.evidence_id" />
                    </div>
                  </div>
                </div>
              </div>

              <div
                v-else
                class="placeholder"
              >
                输入 subject_id 查询业务信誉
              </div>
            </template>
          </PanelCard>

          <!-- Panel: Reputation Events (full table) -->
          <PanelCard
            title="Reputation Events"
            :extra="`${formatNumber(repEventsPage.total)} 条`"
          >
            <div class="rep-search">
              <input
                v-model="repEventsSubjectInput"
                class="form-input"
                placeholder="subject_id 过滤"
                @keyup.enter="onLoadReputationEvents"
              >
              <button
                class="action-btn action-btn--submit"
                :disabled="repEventsLoading"
                @click="onLoadReputationEvents"
              >
                {{ repEventsLoading ? '加载中' : '加载' }}
              </button>
            </div>

            <div
              v-if="repEventsLoading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="repEventsPage.items.length"
              class="rep-events-table"
            >
              <div class="rep-events-table__head">
                <span class="rep-events-table__col rep-events-table__col--event">event_id</span>
                <span class="rep-events-table__col rep-events-table__col--subject">subject</span>
                <span class="rep-events-table__col rep-events-table__col--domain">domain</span>
                <span class="rep-events-table__col rep-events-table__col--type">type</span>
                <span class="rep-events-table__col rep-events-table__col--scores">score</span>
                <span class="rep-events-table__col rep-events-table__col--after">after</span>
                <span class="rep-events-table__col rep-events-table__col--reason">reason</span>
                <span class="rep-events-table__col rep-events-table__col--anchor">anchor</span>
                <span class="rep-events-table__col rep-events-table__col--time">created_at</span>
              </div>
              <div class="rep-events-table__body">
                <div
                  v-for="ev in repEventsPage.items"
                  :key="ev.reputation_event_id"
                  class="rep-events-table__row"
                >
                  <span
                    class="rep-events-table__col rep-events-table__col--event cell-mono"
                    :title="ev.reputation_event_id"
                  >{{ truncateHash(ev.reputation_event_id) }}</span>
                  <span
                    class="rep-events-table__col rep-events-table__col--subject cell-mono"
                    :title="ev.subject_id"
                  >{{ truncateHash(ev.subject_id) }}</span>
                  <span class="rep-events-table__col rep-events-table__col--domain">{{ ev.domain }}</span>
                  <span class="rep-events-table__col rep-events-table__col--type">{{ ev.event_type }}</span>
                  <span class="rep-events-table__col rep-events-table__col--scores cell-mono">
                    {{ ev.score_before.toFixed(2) }} {{ ev.score_delta > 0 ? '+' : '' }}{{ ev.score_delta.toFixed(2) }}
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--after">
                    {{ ev.trust_level_after }} / {{ ev.service_status_after }}
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--reason">
                    <ReasonCodeTag :code="ev.reason_code" />
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--anchor">
                    <AnchorStatusCell
                      :anchor-status="ev.anchor_status"
                      :tx-hash="ev.tx_hash"
                      :block-number="ev.block_number"
                      :evidence-id="ev.evidence_id"
                      size="sm"
                    />
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--time cell-mono">
                    {{ formatTime(ev.created_at) || '--' }}
                  </span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              输入 subject_id 加载 Reputation Events
            </div>
          </PanelCard>

          <!-- Panel: Checkpoints -->
          <PanelCard
            title="Checkpoints"
            :extra="'evidence Merkle anchor'"
          >
            <div class="rep-search">
              <button
                class="action-btn action-btn--submit"
                :disabled="repLoading || !repState"
                @click="onCreateCheckpoint"
              >
                {{ repLoading ? '创建中' : '创建 Checkpoint' }}
              </button>
            </div>

            <BackendRequiredNotice
              v-if="repBackendRequired"
              message="信誉服务后端未配置，无法创建 Checkpoint"
              code="BACKEND_REQUIRED"
            />

            <div
              v-else-if="checkpointResult"
              class="checkpoint-info"
            >
              <div class="checkpoint-info__row">
                <span>checkpoint_id</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.checkpoint_id) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>score</span>
                <strong class="cell-mono">{{ checkpointResult.score.toFixed(2) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>trust_level</span>
                <strong>{{ checkpointResult.trust_level }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>events_root</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.events_root) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>merkle_root</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.merkle_root) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>evidence anchor</span>
                <AnchorStatusCell
                  :anchor-status="checkpointResult.anchor_status"
                  :tx-hash="checkpointResult.tx_hash"
                  :block-number="checkpointResult.block_number"
                  size="sm"
                />
              </div>
              <div class="checkpoint-info__row">
                <span>on_chain_checked</span>
                <strong :style="{ color: '#EF4444' }">false</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>chain_checkpoint_status</span>
                <span
                  class="badge"
                  style="color: #94A3B8; border-color: rgba(148,163,184,0.25);"
                >NOT_CONFIGURED</span>
              </div>
              <div class="checkpoint-info__hint">
                Checkpoint 使用 evidence Merkle anchor 锚定证据，但 <strong>不</strong>等于链上合约级 checkpoint PASS。链上 checkpoint 合约未部署，chain_checkpoint_status 始终为 NOT_CONFIGURED。
              </div>
            </div>

            <div
              v-else-if="!repState"
              class="placeholder"
            >
              查询业务信誉后可创建 Checkpoint
            </div>
          </PanelCard>

          <!-- Panel: Trust Events -->
          <PanelCard
            title="Trust Events"
            :extra="`${formatNumber(trustEventsPage.total)} 条`"
          >
            <div class="rep-search">
              <input
                v-model="trustEventsFilter"
                class="form-input"
                placeholder="subject_id 过滤（可选）"
                @keyup.enter="onLoadTrustEvents"
              >
              <button
                class="action-btn action-btn--submit"
                :disabled="trustEventsLoading"
                @click="onLoadTrustEvents"
              >
                {{ trustEventsLoading ? '加载中' : '加载' }}
              </button>
            </div>

            <div
              v-if="trustEventsLoading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="trustEventsPage.items.length"
              class="trust-events-list"
            >
              <div
                v-for="(item, i) in trustEventsPage.items"
                :key="i"
                class="trust-events-list__item"
              >
                <div class="trust-events-list__header">
                  <span
                    v-if="item.domain"
                    class="badge badge--warning"
                  >{{ item.domain }}</span>
                  <span class="trust-events-list__type">{{ item.event_type || '--' }}</span>
                  <span
                    v-if="item.subject_id"
                    class="trust-events-list__subject cell-mono"
                    :title="item.subject_id"
                  >{{ truncateHash(item.subject_id) }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              点击加载 Trust Events
            </div>
          </PanelCard>
        </template>

        <!-- ════════════════════════════════════════════════════════
             CHAIN GOVERNANCE TAB
             ════════════════════════════════════════════════════════ -->
        <template v-if="activeTab === 'chain'">
          <PanelCard
            title="治理概览"
            :extra="loading ? '加载中' : '实时'"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else
              class="summary-grid"
            >
              <div class="summary-item">
                <span class="summary-item__label">治理实体</span>
                <span class="summary-item__value">{{ formatNumber(entities.length) }}</span>
              </div>
              <div class="summary-item">
                <span class="summary-item__label">活跃实体</span>
                <span class="summary-item__value summary-item__value--success">{{ formatNumber(activeEntityCount) }}</span>
              </div>
              <div class="summary-item">
                <span class="summary-item__label">授权总数</span>
                <span class="summary-item__value">{{ formatNumber(authorizations.length) }}</span>
              </div>
              <div class="summary-item">
                <span class="summary-item__label">即将过期</span>
                <span class="summary-item__value summary-item__value--warning">{{ formatNumber(expiringAuthorizations.length) }}</span>
              </div>
            </div>
          </PanelCard>

          <PanelCard title="治理闭环">
            <div class="closure-list">
              <button
                v-for="item in governanceClosureItems"
                :key="item.key"
                type="button"
                class="closure-item"
                :class="`is-${item.tone}`"
                @click="item.action"
              >
                <span class="closure-item__label">{{ item.label }}</span>
                <strong>{{ item.value }}</strong>
                <small>{{ item.source }}</small>
              </button>
            </div>
          </PanelCard>

          <PanelCard
            title="写操作"
            :extra="'治理管理'"
          >
            <div class="write-ops">
              <div class="write-ops__section">
                <span class="write-ops__title">注册治理实体</span>
                <input
                  v-model="registerForm.entity_id"
                  class="form-input"
                  placeholder="实体 ID"
                >
                <select
                  v-model="registerForm.entity_type"
                  class="form-input"
                >
                  <option value="publisher">
                    发布者
                  </option>
                  <option value="vehicle">
                    车辆
                  </option>
                  <option value="gateway">
                    网关
                  </option>
                </select>
                <input
                  v-model="registerForm.public_key"
                  class="form-input"
                  placeholder="公钥 (0x...)"
                >
                <button
                  class="action-btn action-btn--submit"
                  :disabled="acting"
                  @click="onRegisterEntity"
                >
                  {{ acting ? '注册中...' : '注册实体' }}
                </button>
              </div>
              <div class="write-ops__section">
                <span class="write-ops__title">授权发布者</span>
                <input
                  v-model="authForm.entity_id"
                  class="form-input"
                  placeholder="实体 ID"
                >
                <input
                  v-model="authForm.domain"
                  class="form-input"
                  placeholder="授权域 (如 ota)"
                >
                <button
                  class="action-btn action-btn--submit"
                  :disabled="acting"
                  @click="onAuthorize('publisher')"
                >
                  授权发布者
                </button>
                <button
                  class="action-btn action-btn--submit"
                  :disabled="acting"
                  @click="onAuthorize('vehicle')"
                >
                  授权车辆
                </button>
              </div>
            </div>

            <transition name="op-result-fade">
              <div
                v-if="opResult"
                class="op-result"
                :class="`op-result--${opResult.type}`"
              >
                <span class="op-result__icon">{{ opResult.type === 'success' ? '✓' : '✕' }}</span>
                <span>{{ opResult.msg }}</span>
                <button
                  class="op-result__close"
                  @click="opResult = null"
                >
                  ×
                </button>
              </div>
            </transition>
          </PanelCard>

          <PanelCard
            title="即将过期授权"
            :extra="`${formatNumber(expiringAuthorizations.length)} 项`"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="expiringAuthorizations.length"
              class="expiring-list"
            >
              <div
                v-for="auth in expiringAuthorizations"
                :key="auth.grant_id"
                class="expiring-list__item"
              >
                <div class="expiring-list__header">
                  <span
                    class="expiring-list__entity"
                    :title="auth.entity_id"
                  >{{ auth.entity_id }}</span>
                  <span class="badge badge--warning">{{ auth.domain }}</span>
                </div>
                <div class="expiring-list__footer">
                  <span class="expiring-list__label">过期时间</span>
                  <span class="expiring-list__time">{{ formatTime(auth.expires_at) || '--' }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无即将过期授权
            </div>
          </PanelCard>
        </template>
      </div>
    </template>

    <template #center>
      <div class="governance__center">
        <!-- ── Business tab: entity reputation + recent events ── -->
        <template v-if="activeTab === 'business'">
          <PanelCard
            title="业务实体信誉查询结果"
            :extra="repState ? repState.subject_id : '--'"
          >
            <div
              v-if="repState"
              class="rep-center-detail"
            >
              <ReputationScoreBar
                :score="repState.score"
                :trust-level="repState.trust_level"
                :risk-level="repState.risk_level"
                :positive-count="repState.positive_count"
                :negative-count="repState.negative_count"
              />

              <div class="rep-center-fields">
                <div class="rep-center-fields__row">
                  <span>service_status</span>
                  <StatusPill :status="repState.service_status" />
                </div>
                <div class="rep-center-fields__row">
                  <span>last_reason_code</span>
                  <ReasonCodeTag :code="repState.last_reason_code" />
                </div>
                <div class="rep-center-fields__row">
                  <span>chain_checkpoint_status</span>
                  <span
                    class="badge"
                    style="color: #94A3B8; border-color: rgba(148,163,184,0.25);"
                  >NOT_CONFIGURED</span>
                </div>
                <div class="rep-center-fields__row">
                  <span>last_updated_at</span>
                  <strong class="cell-mono">{{ formatTime(repState.last_updated_at) || '--' }}</strong>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              在左侧面板查询 subject_id 后显示信誉详情
            </div>
          </PanelCard>

          <PanelCard
            title="Reputation Events 表格"
            :extra="`${formatNumber(repEventsPage.total)} 条`"
          >
            <div
              v-if="repEventsPage.items.length"
              class="rep-events-table rep-events-table--full"
            >
              <div class="rep-events-table__head">
                <span class="rep-events-table__col rep-events-table__col--event">reputation_event_id</span>
                <span class="rep-events-table__col rep-events-table__col--subject">subject_id</span>
                <span class="rep-events-table__col rep-events-table__col--domain">domain</span>
                <span class="rep-events-table__col rep-events-table__col--type">event_type</span>
                <span class="rep-events-table__col rep-events-table__col--scores">score_before</span>
                <span class="rep-events-table__col rep-events-table__col--scores">score_delta</span>
                <span class="rep-events-table__col rep-events-table__col--scores">score_after</span>
                <span class="rep-events-table__col rep-events-table__col--after">trust_level_after</span>
                <span class="rep-events-table__col rep-events-table__col--after">service_status_after</span>
                <span class="rep-events-table__col rep-events-table__col--reason">reason_code</span>
                <span class="rep-events-table__col rep-events-table__col--evidence">evidence_id</span>
                <span class="rep-events-table__col rep-events-table__col--anchor">anchor_status</span>
                <span class="rep-events-table__col rep-events-table__col--chain">tx_hash</span>
                <span class="rep-events-table__col rep-events-table__col--chain">block_number</span>
                <span class="rep-events-table__col rep-events-table__col--time">created_at</span>
              </div>
              <div class="rep-events-table__body">
                <div
                  v-for="ev in repEventsPage.items"
                  :key="ev.reputation_event_id"
                  class="rep-events-table__row"
                >
                  <span
                    class="rep-events-table__col rep-events-table__col--event cell-mono"
                    :title="ev.reputation_event_id"
                  >{{ truncateHash(ev.reputation_event_id) }}</span>
                  <span
                    class="rep-events-table__col rep-events-table__col--subject cell-mono"
                    :title="ev.subject_id"
                  >{{ truncateHash(ev.subject_id) }}</span>
                  <span class="rep-events-table__col rep-events-table__col--domain">{{ ev.domain }}</span>
                  <span class="rep-events-table__col rep-events-table__col--type">{{ ev.event_type }}</span>
                  <span class="rep-events-table__col rep-events-table__col--scores cell-mono">{{ ev.score_before.toFixed(2) }}</span>
                  <span class="rep-events-table__col rep-events-table__col--scores cell-mono">{{ ev.score_delta > 0 ? '+' : '' }}{{ ev.score_delta.toFixed(2) }}</span>
                  <span class="rep-events-table__col rep-events-table__col--scores cell-mono">{{ ev.score_after.toFixed(2) }}</span>
                  <span class="rep-events-table__col rep-events-table__col--after">{{ ev.trust_level_after }}</span>
                  <span class="rep-events-table__col rep-events-table__col--after">{{ ev.service_status_after }}</span>
                  <span class="rep-events-table__col rep-events-table__col--reason">
                    <ReasonCodeTag :code="ev.reason_code" />
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--evidence">
                    <EvidenceLink
                      v-if="ev.evidence_id"
                      :evidence-id="ev.evidence_id"
                    />
                    <span v-else>--</span>
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--anchor">
                    <AnchorStatusCell
                      :anchor-status="ev.anchor_status"
                      :tx-hash="ev.tx_hash"
                      :block-number="ev.block_number"
                      size="sm"
                    />
                  </span>
                  <span
                    class="rep-events-table__col rep-events-table__col--chain cell-mono"
                    :title="ev.tx_hash || ''"
                  >{{ ev.tx_hash ? truncateHash(ev.tx_hash) : '--' }}</span>
                  <span class="rep-events-table__col rep-events-table__col--chain cell-mono">
                    {{ ev.block_number || '--' }}
                  </span>
                  <span class="rep-events-table__col rep-events-table__col--time cell-mono">
                    {{ formatTime(ev.created_at) || '--' }}
                  </span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              在左侧面板输入 subject_id 加载 Reputation Events
            </div>
          </PanelCard>
        </template>

        <!-- ── Chain tab: entities + authorizations ── -->
        <template v-if="activeTab === 'chain'">
          <PanelCard
            title="治理实体"
            :extra="`${formatNumber(filteredEntities.length)} 个`"
          >
            <div class="filter-row">
              <button
                v-for="tab in entityTabs"
                :key="tab.value"
                class="filter-tab"
                :class="{ 'is-active': activeFilter === tab.value }"
                @click="activeFilter = tab.value"
              >
                {{ tab.label }}
              </button>
            </div>

            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="filteredEntities.length"
              class="entity-table"
            >
              <div class="entity-table__head">
                <span class="entity-table__col entity-table__col--id">实体 ID</span>
                <span class="entity-table__col entity-table__col--type">类型</span>
                <span class="entity-table__col entity-table__col--name">主体名称</span>
                <span class="entity-table__col entity-table__col--addr">链上地址</span>
                <span class="entity-table__col entity-table__col--status">状态</span>
                <span class="entity-table__col entity-table__col--tx">最近交易</span>
                <span class="entity-table__col entity-table__col--action">操作</span>
              </div>
              <div class="entity-table__body">
                <div
                  v-for="entity in filteredEntities"
                  :key="entity.entity_id"
                  class="entity-table__row"
                >
                  <span
                    class="entity-table__col entity-table__col--id"
                    :title="entity.entity_id"
                  >{{ entity.entity_id }}</span>
                  <span class="entity-table__col entity-table__col--type">
                    <span
                      class="type-badge"
                      :style="{ color: entityTypeColor(entity.entity_type), borderColor: entityTypeColor(entity.entity_type) }"
                    >{{ entityTypeLabel(entity.entity_type) }}</span>
                  </span>
                  <span
                    class="entity-table__col entity-table__col--name"
                    :title="entity.subject_name"
                  >{{ entity.subject_name || '--' }}</span>
                  <span
                    class="entity-table__col entity-table__col--addr entity-table__col--mono"
                    :title="entity.chain_address"
                  >{{ truncateAddress(entity.chain_address) }}</span>
                  <span class="entity-table__col entity-table__col--status">
                    <span
                      class="status-badge"
                      :style="{ color: entityStatusColor(entity.status), borderColor: entityStatusColor(entity.status) }"
                    >{{ entityStatusLabel(entity.status) }}</span>
                  </span>
                  <span
                    class="entity-table__col entity-table__col--tx entity-table__col--mono"
                    :title="entity.latest_tx_hash || ''"
                  >{{ entity.latest_tx_hash ? truncateHash(entity.latest_tx_hash) : '--' }}</span>
                  <span class="entity-table__col entity-table__col--action">
                    <button
                      v-if="entity.status === 'ACTIVE'"
                      class="mini-btn mini-btn--danger"
                      :disabled="acting"
                      @click="onRevokeEntity(entity.entity_id)"
                    >撤销</button>
                  </span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无治理实体
            </div>
          </PanelCard>

          <PanelCard
            title="授权列表"
            :extra="`${formatNumber(authorizations.length)} 项`"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="authorizations.length"
              class="auth-table"
            >
              <div class="auth-table__head">
                <span class="auth-table__col auth-table__col--grant">授权 ID</span>
                <span class="auth-table__col auth-table__col--entity">实体</span>
                <span class="auth-table__col auth-table__col--domain">域</span>
                <span class="auth-table__col auth-table__col--status">状态</span>
                <span class="auth-table__col auth-table__col--expires">过期时间</span>
                <span class="auth-table__col auth-table__col--action">操作</span>
              </div>
              <div class="auth-table__body">
                <div
                  v-for="auth in authorizations"
                  :key="auth.grant_id"
                  class="auth-table__row"
                >
                  <span
                    class="auth-table__col auth-table__col--grant"
                    :title="auth.grant_id"
                  >{{ auth.grant_id }}</span>
                  <span
                    class="auth-table__col auth-table__col--entity"
                    :title="auth.entity_id"
                  >{{ auth.entity_id }}</span>
                  <span class="auth-table__col auth-table__col--domain">{{ auth.domain }}</span>
                  <span class="auth-table__col auth-table__col--status">
                    <span
                      class="status-badge"
                      :style="{ color: authStatusColor(auth.status), borderColor: authStatusColor(auth.status) }"
                    >{{ authStatusLabel(auth.status) }}</span>
                  </span>
                  <span class="auth-table__col auth-table__col--expires">{{ formatTime(auth.expires_at) || '--' }}</span>
                  <span class="auth-table__col auth-table__col--action">
                    <button
                      v-if="auth.status === 'ACTIVE'"
                      class="mini-btn mini-btn--warn"
                      :disabled="acting"
                      @click="onRevokeAuth(auth.grant_id)"
                    >吊销</button>
                  </span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无授权
            </div>
          </PanelCard>
        </template>
      </div>
    </template>

    <template #right>
      <div class="governance__right">
        <!-- ── Business tab: right sidebar ── -->
        <template v-if="activeTab === 'business'">
          <PanelCard
            title="Chain Checkpoint 状态"
            :extra="'低频 anchor'"
          >
            <div
              v-if="repState"
              class="checkpoint-info"
            >
              <div class="checkpoint-info__row">
                <span>on_chain_checked</span>
                <strong :style="{ color: '#EF4444' }">false</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>on_chain_root_match</span>
                <strong :style="{ color: '#EF4444' }">false</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>chain_checkpoint_status</span>
                <span
                  class="badge"
                  style="color: #94A3B8; border-color: rgba(148,163,184,0.25);"
                >NOT_CONFIGURED</span>
              </div>
              <div class="checkpoint-info__hint">
                链上 checkpoint 合约未部署。当前信誉事件走 evidence Merkle anchor。
                <strong>不</strong>显示链上 PASS。tx_hash / block_number 缺失时 <strong>不</strong>显示 ANCHORED。
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              查询业务信誉后显示 checkpoint 状态
            </div>
          </PanelCard>

          <PanelCard
            title="最近 Reputation Events"
            :extra="`${formatNumber(repRecentEvents.length)} 条`"
          >
            <div
              v-if="repRecentEvents.length"
              class="rep-events"
            >
              <div
                v-for="ev in repRecentEvents.slice(0, 10)"
                :key="ev.reputation_event_id"
                class="rep-event"
              >
                <div class="rep-event__header">
                  <span class="rep-event__type">{{ ev.event_type }}</span>
                  <ReasonCodeTag
                    v-if="ev.reason_code"
                    :code="ev.reason_code"
                  />
                  <span class="rep-event__time">{{ formatTime(ev.created_at) || '--' }}</span>
                </div>
                <div class="rep-event__score">
                  {{ ev.score_before.toFixed(2) }} → {{ ev.score_after.toFixed(2) }}
                  ({{ ev.score_delta > 0 ? '+' : '' }}{{ ev.score_delta.toFixed(2) }})
                </div>
                <div class="rep-event__anchor">
                  <span class="rep-event__anchor-label">evidence anchor:</span>
                  <AnchorStatusCell
                    :anchor-status="ev.anchor_status"
                    :tx-hash="ev.tx_hash"
                    :block-number="ev.block_number"
                    :evidence-id="ev.evidence_id"
                    size="sm"
                  />
                </div>
                <div
                  v-if="ev.evidence_id"
                  class="rep-event__evidence"
                >
                  <EvidenceLink :evidence-id="ev.evidence_id" />
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              查询 subject_id 后显示最近事件
            </div>
          </PanelCard>

          <PanelCard
            v-if="checkpointResult"
            title="最新 Checkpoint 详情"
          >
            <div class="checkpoint-info">
              <div class="checkpoint-info__row">
                <span>checkpoint_id</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.checkpoint_id) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>score</span>
                <strong class="cell-mono">{{ checkpointResult.score.toFixed(2) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>trust_level</span>
                <strong>{{ checkpointResult.trust_level }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>events_root</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.events_root) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>merkle_root</span>
                <strong class="cell-mono">{{ truncateHash(checkpointResult.merkle_root) }}</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>evidence anchor</span>
                <AnchorStatusCell
                  :anchor-status="checkpointResult.anchor_status"
                  :tx-hash="checkpointResult.tx_hash"
                  :block-number="checkpointResult.block_number"
                  size="sm"
                />
              </div>
              <div class="checkpoint-info__row">
                <span>on_chain_checked</span>
                <strong :style="{ color: '#EF4444' }">false</strong>
              </div>
              <div class="checkpoint-info__row">
                <span>chain_checkpoint_status</span>
                <span
                  class="badge"
                  style="color: #94A3B8; border-color: rgba(148,163,184,0.25);"
                >NOT_CONFIGURED</span>
              </div>
            </div>
          </PanelCard>
        </template>

        <!-- ── Chain tab: right sidebar ── -->
        <template v-if="activeTab === 'chain'">
          <PanelCard
            title="可信节点"
            :extra="`${trustedNodes.length} 个`"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="trustedNodes.length"
              class="node-list"
            >
              <div
                v-for="node in trustedNodes"
                :key="node.gateway_id || node.entity_id"
                class="node-list__item"
              >
                <span
                  class="node-list__id"
                  :title="node.gateway_id || node.entity_id"
                >{{ node.gateway_id || node.entity_id }}</span>
                <span
                  class="mini-badge"
                  style="color: #22C55E; border-color: rgba(34,197,94,0.4)"
                >{{ node.trust_status || 'TRUSTED' }}</span>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无可信节点
            </div>
          </PanelCard>

          <PanelCard
            title="信任视图 (legacy trust-view)"
            :extra="`${formatNumber(trustView.length)} 项`"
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
              v-else-if="trustView.length"
              class="trust-list"
            >
              <div
                v-for="item in trustView"
                :key="item.entity_id"
                class="trust-list__item"
              >
                <div class="trust-list__header">
                  <span
                    class="trust-list__entity"
                    :title="item.entity_id"
                  >{{ item.entity_id }}</span>
                  <span
                    class="trust-badge"
                    :style="{ color: trustLevelColor(item.trust_level), borderColor: trustLevelColor(item.trust_level) }"
                  >{{ trustLevelLabel(item.trust_level) }}</span>
                </div>
                <div class="trust-list__reputation">
                  <div class="trust-list__reputation-header">
                    <span class="trust-list__reputation-label">信誉分数</span>
                    <span
                      class="trust-list__reputation-value"
                      :style="{ color: trustLevelColor(item.trust_level) }"
                    >{{ formatNumber(item.reputation) }}</span>
                  </div>
                  <div class="progress-bar">
                    <div
                      class="progress-bar__fill"
                      :style="{ width: `${reputationPercent(item.reputation)}%`, background: trustLevelColor(item.trust_level) }"
                    />
                  </div>
                </div>
                <div class="trust-list__footer">
                  <span class="trust-list__meta">
                    <span class="trust-list__meta-label">风险惩罚</span>
                    <span
                      class="trust-list__meta-value"
                      :style="{ color: item.risk_penalty > 0 ? '#F59E0B' : '#22C55E' }"
                    >{{ formatNumber(item.risk_penalty) }}</span>
                  </span>
                  <span class="trust-list__meta">
                    <span class="trust-list__meta-label">更新时间</span>
                    <span class="trust-list__meta-value trust-list__meta-value--mono">{{ formatTime(item.last_updated) || '--' }}</span>
                  </span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无信任视图
            </div>
          </PanelCard>

          <PanelCard
            title="撤销记录"
            :extra="`${revocations.length} 条`"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="revocations.length"
              class="revoke-list"
            >
              <div
                v-for="(rev, i) in revocations"
                :key="i"
                class="revoke-list__item"
              >
                <span
                  class="revoke-list__action"
                  :title="rev.action || ''"
                >{{ rev.action || '--' }}</span>
                <span class="revoke-list__time">{{ formatTime(rev.created_at) || '--' }}</span>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无撤销记录
            </div>
          </PanelCard>

          <PanelCard
            title="审计日志"
            :extra="`${auditLogs.length} 条`"
          >
            <div
              v-if="loading"
              class="skeleton-box"
            >
              <div class="skeleton skeleton--line" />
              <div class="skeleton skeleton--line" />
            </div>
            <div
              v-else-if="auditLogs.length"
              class="audit-list"
            >
              <div
                v-for="(log, i) in auditLogs"
                :key="i"
                class="audit-list__item"
              >
                <div class="audit-list__header">
                  <span
                    class="audit-list__action"
                    :title="log.action || ''"
                  >{{ log.action || '--' }}</span>
                  <span
                    class="mini-badge"
                    :style="{ color: log.status === 'success' ? '#22C55E' : '#EF4444', borderColor: log.status === 'success' ? 'rgba(34,197,94,0.4)' : 'rgba(239,68,68,0.4)' }"
                  >{{ log.status || '--' }}</span>
                </div>
                <div class="audit-list__meta">
                  <span>{{ log.target_type || '' }}: {{ log.target_id || '--' }}</span>
                  <span>{{ formatTime(log.created_at) || '--' }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无审计日志
            </div>
          </PanelCard>
        </template>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import StatusPill from '@/components/runtime/StatusPill.vue'
import AnchorStatusCell from '@/components/workflow/AnchorStatusCell.vue'
import EvidenceLink from '@/components/workflow/EvidenceLink.vue'
import ReasonCodeTag from '@/components/workflow/ReasonCodeTag.vue'
import ReputationScoreBar from '@/components/workflow/ReputationScoreBar.vue'
import BackendRequiredNotice from '@/components/workflow/BackendRequiredNotice.vue'
import { useGovernanceStore } from '@/stores/governance.store'
import * as governanceApi from '@/api/governance'
import {
  getGovernanceReputation,
  listGovernanceReputationEvents,
  createGovernanceReputationCheckpoint,
  listGovernanceOpsTrustEvents,
  isBackendRequired,
  type EntityReputationState,
  type ReputationEventRecord,
  type ReputationCheckpoint,
} from '@/api/opsBusiness'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import { formatTime, formatNumber } from '@/utils/format'
import type { EntityType, GovernanceEntityStatus, TrustLevel, AuthorizationStatus } from '@/types/api/governance'

// ── Tab control ──
type GovTab = 'business' | 'chain'
const activeTab = ref<GovTab>('business')

const router = useRouter()
const governanceStore = useGovernanceStore()

const loading = ref(true)
const refreshing = ref(false)
const acting = ref(false)

interface OpResult { type: 'success' | 'error'; msg: string }
const opResult = ref<OpResult | null>(null)
const activeFilter = ref<EntityType | 'all'>('all')

const trustedNodes = ref<any[]>([])
const auditLogs = ref<any[]>([])
const revocations = ref<any[]>([])

const registerForm = reactive({ entity_id: '', entity_type: 'vehicle' as EntityType, public_key: '' })
const authForm = reactive({ entity_id: '', domain: 'ota' })

// ── Business Reputation state (independent from Besu trusted nodes) ──
const repSubjectInput = ref('')
const repLoading = ref(false)
const repError = ref<ApiFailureView | null>(null)
const repBackendRequired = ref(false)
const repState = ref<EntityReputationState | null>(null)
const repRecentEvents = ref<ReputationEventRecord[]>([])

// ── Reputation Events page state ──
const repEventsSubjectInput = ref('')
const repEventsLoading = ref(false)
const repEventsPage = ref<{ total: number; items: ReputationEventRecord[] }>({ total: 0, items: [] })

// ── Checkpoint result ──
const checkpointResult = ref<ReputationCheckpoint | null>(null)

// ── Trust Events page state ──
const trustEventsFilter = ref('')
const trustEventsLoading = ref(false)
const trustEventsPage = ref<{ total: number; items: any[] }>({ total: 0, items: [] })

const entities = computed(() => governanceStore.entities)
const authorizations = computed(() => governanceStore.authorizations)
const expiringAuthorizations = computed(() => governanceStore.expiringAuthorizations)
const trustView = computed(() => governanceStore.trustView)

const activeEntityCount = computed(() => entities.value.filter((e) => e.status === 'ACTIVE').length)
const filteredEntities = computed(() => {
  if (activeFilter.value === 'all') return entities.value
  return entities.value.filter((e) => e.entity_type === activeFilter.value)
})
const governanceClosureItems = computed(() => [
  {
    key: 'identity',
    label: '身份注册',
    value: formatNumber(entities.value.length),
    source: '/api/v1/governance/entities',
    tone: entities.value.length ? 'ok' : 'neutral',
    action: () => { activeFilter.value = 'all' }
  },
  {
    key: 'authorization',
    label: '授权',
    value: formatNumber(authorizations.value.length),
    source: '/api/v1/governance/authorizations',
    tone: authorizations.value.length ? 'ok' : 'neutral',
    action: () => {}
  },
  {
    key: 'revocation',
    label: '撤销',
    value: formatNumber(revocations.value.length),
    source: '/api/v1/governance/revocations',
    tone: revocations.value.length ? 'warn' : 'neutral',
    action: () => {}
  },
  {
    key: 'trusted',
    label: '可信节点',
    value: formatNumber(trustedNodes.value.length),
    source: '/api/v1/governance/trusted-nodes',
    tone: trustedNodes.value.length ? 'ok' : 'neutral',
    action: () => {}
  },
  {
    key: 'audit',
    label: '审计',
    value: formatNumber(auditLogs.value.length),
    source: '/api/v1/governance/audit-logs',
    tone: auditLogs.value.length ? 'ok' : 'neutral',
    action: () => {}
  },
])

const entityTabs: { label: string; value: EntityType | 'all' }[] = [
  { label: '全部', value: 'all' },
  { label: '发布者', value: 'publisher' },
  { label: '车辆', value: 'vehicle' },
  { label: '网关', value: 'gateway' }
]

const ENTITY_TYPE_LABELS: Record<EntityType, string> = { publisher: '发布者', vehicle: '车辆', gateway: '网关' }
const ENTITY_TYPE_COLORS: Record<EntityType, string> = { publisher: '#4A9EFF', vehicle: '#22C55E', gateway: '#F59E0B' }
const ENTITY_STATUS_LABELS: Record<GovernanceEntityStatus, string> = { ACTIVE: '活跃', DISABLED: '停用', REVOKED: '已撤销' }
const ENTITY_STATUS_COLORS: Record<GovernanceEntityStatus, string> = { ACTIVE: '#22C55E', DISABLED: '#888888', REVOKED: '#EF4444' }
const TRUST_LEVEL_LABELS: Record<TrustLevel, string> = { TRUSTED: '可信', NEUTRAL: '中性', SUSPICIOUS: '可疑', BLOCKED: '封禁' }
const TRUST_LEVEL_COLORS: Record<TrustLevel, string> = { TRUSTED: '#22C55E', NEUTRAL: '#4A9EFF', SUSPICIOUS: '#F59E0B', BLOCKED: '#EF4444' }
const AUTH_STATUS_LABELS: Record<AuthorizationStatus, string> = { ACTIVE: '活跃', EXPIRED: '已过期', REVOKED: '已吊销' }
const AUTH_STATUS_COLORS: Record<AuthorizationStatus, string> = { ACTIVE: '#22C55E', EXPIRED: '#F59E0B', REVOKED: '#EF4444' }

function entityTypeLabel(type: EntityType): string { return ENTITY_TYPE_LABELS[type] ?? type }
function entityTypeColor(type: EntityType): string { return ENTITY_TYPE_COLORS[type] ?? '#888888' }
function entityStatusLabel(status: GovernanceEntityStatus): string { return ENTITY_STATUS_LABELS[status] ?? status }
function entityStatusColor(status: GovernanceEntityStatus): string { return ENTITY_STATUS_COLORS[status] ?? '#888888' }
function trustLevelLabel(level: TrustLevel): string { return TRUST_LEVEL_LABELS[level] ?? level }
function trustLevelColor(level: TrustLevel): string { return TRUST_LEVEL_COLORS[level] ?? '#888888' }
function authStatusLabel(status: AuthorizationStatus): string { return AUTH_STATUS_LABELS[status] ?? status }
function authStatusColor(status: AuthorizationStatus): string { return AUTH_STATUS_COLORS[status] ?? '#888888' }

function truncateAddress(addr: string): string {
  if (!addr) return '--'
  if (addr.length <= 14) return addr
  return `${addr.slice(0, 8)}...${addr.slice(-6)}`
}

function truncateHash(hash: string): string {
  if (!hash) return '--'
  if (hash.length <= 16) return hash
  return `${hash.slice(0, 10)}...${hash.slice(-6)}`
}

function reputationPercent(value: number): number {
  if (!isFinite(value) || value <= 0) return 0
  if (value >= 100) return 100
  return Math.round(value)
}

function goBack(): void { router.push('/dashboard') }

async function loadAll(): Promise<void> {
  const [storeResult, trusted, audit, revokes] = await Promise.allSettled([
    Promise.allSettled([
      governanceStore.loadEntities(),
      governanceStore.loadIdentities(),
      governanceStore.loadAuthorizations(),
      governanceStore.loadExpiringAuthorizations(),
      governanceStore.loadTrustView()
    ]),
    governanceApi.getTrustedNodes(),
    governanceApi.getAuditLogs(),
    governanceApi.getRevocations()
  ])
  if (trusted.status === 'fulfilled') trustedNodes.value = trusted.value as any[]
  if (audit.status === 'fulfilled') auditLogs.value = audit.value as any[]
  if (revokes.status === 'fulfilled') revocations.value = revokes.value as any[]
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try { await loadAll() } finally { refreshing.value = false }
}

async function onRegisterEntity(): Promise<void> {
  if (!registerForm.entity_id || !registerForm.public_key) return
  acting.value = true
  opResult.value = null
  try {
    await governanceApi.registerEntity({
      entity_id: registerForm.entity_id,
      entity_type: registerForm.entity_type,
      public_key: registerForm.public_key
    })
    registerForm.entity_id = ''
    registerForm.public_key = ''
    opResult.value = { type: 'success', msg: '实体注册成功' }
    await governanceStore.loadEntities()
  } catch (err: any) {
    opResult.value = { type: 'error', msg: `注册失败: ${err.message || '未知错误'}` }
  } finally {
    acting.value = false
  }
}

async function onAuthorize(type: 'publisher' | 'vehicle'): Promise<void> {
  if (!authForm.entity_id) return
  acting.value = true
  opResult.value = null
  try {
    if (type === 'publisher') {
      await governanceApi.authorizePublisher({ entity_id: authForm.entity_id, domain: authForm.domain })
    } else {
      await governanceApi.authorizeVehicle({ entity_id: authForm.entity_id, domain: authForm.domain })
    }
    authForm.entity_id = ''
    opResult.value = { type: 'success', msg: `${type === 'publisher' ? '发布者' : '车辆'}授权成功` }
    await governanceStore.loadAuthorizations()
  } catch (err: any) {
    opResult.value = { type: 'error', msg: `授权失败: ${err.message || '未知错误'}` }
  } finally {
    acting.value = false
  }
}

async function onRevokeEntity(entityId: string): Promise<void> {
  acting.value = true
  try {
    await governanceApi.revokeEntity(entityId, '手动撤销')
    await governanceStore.loadEntities()
    await governanceStore.loadTrustView()
  } catch (err) {
    console.error('撤销实体失败:', err)
  } finally {
    acting.value = false
  }
}

async function onRevokeAuth(grantId: string): Promise<void> {
  acting.value = true
  try {
    await governanceApi.revokeAuthorization(grantId, '手动吊销')
    await governanceStore.loadAuthorizations()
  } catch (err) {
    console.error('吊销授权失败:', err)
  } finally {
    acting.value = false
  }
}

// ── Business Reputation loaders ──
// Loads entity reputation state and recent events for the queried subject.
// This is the new ops business reputation (vehicle / gateway / publisher /
// v2x source), NOT Besu trusted-node consensus reputation.
async function onLoadReputation(): Promise<void> {
  if (!repSubjectInput.value.trim()) return
  repLoading.value = true
  repError.value = null
  repBackendRequired.value = false
  try {
    const resp = await getGovernanceReputation(repSubjectInput.value.trim(), { event_limit: 20 })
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
    repRecentEvents.value = resp.recent_events ?? []

    // Auto-populate the events table filter with the same subject
    repEventsSubjectInput.value = repSubjectInput.value.trim()
    await onLoadReputationEvents()
  } catch (e) {
    repError.value = toApiFailure(e)
    if (isBackendRequired(e)) repBackendRequired.value = true
    repState.value = null
    repRecentEvents.value = []
  } finally {
    repLoading.value = false
  }
}

async function onLoadReputationEvents(): Promise<void> {
  const subjectId = repEventsSubjectInput.value.trim()
  if (!subjectId) return
  repEventsLoading.value = true
  try {
    const result = await listGovernanceReputationEvents({ subject_id: subjectId, limit: 50 })
    repEventsPage.value = result
  } catch (e) {
    console.error('Failed to load reputation events:', e)
    repEventsPage.value = { total: 0, items: [] }
  } finally {
    repEventsLoading.value = false
  }
}

async function onCreateCheckpoint(): Promise<void> {
  if (!repState.value) return
  repLoading.value = true
  opResult.value = null
  try {
    const cp = await createGovernanceReputationCheckpoint(repState.value.subject_id)
    checkpointResult.value = cp
    opResult.value = { type: 'success', msg: 'Checkpoint 已创建（走 evidence anchor）' }
    // Reload to refresh state
    await onLoadReputation()
  } catch (e) {
    const failure = toApiFailure(e)
    opResult.value = { type: 'error', msg: `Checkpoint 创建失败: ${failure.code} ${failure.message}` }
  } finally {
    repLoading.value = false
  }
}

async function onLoadTrustEvents(): Promise<void> {
  trustEventsLoading.value = true
  try {
    const params: { limit: number; subject_id?: string } = { limit: 50 }
    const filter = trustEventsFilter.value.trim()
    if (filter) params.subject_id = filter
    const result = await listGovernanceOpsTrustEvents(params)
    trustEventsPage.value = result as { total: number; items: any[] }
  } catch (e) {
    console.error('Failed to load trust events:', e)
    trustEventsPage.value = { total: 0, items: [] }
  } finally {
    trustEventsLoading.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try { await loadAll() } finally { loading.value = false }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.governance {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

// ── Tab switcher ──
.gov-tabs {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding-bottom: $spacing-sm;
  border-bottom: 1px solid $border-color;

  &__btn {
    padding: $spacing-xs $spacing-md;
    background: rgba(255, 255, 255, 0.02);
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    color: $text-tertiary;
    font-size: $font-size-xs;
    cursor: pointer;
    transition: $transition-base;
    white-space: nowrap;

    &:hover {
      color: $color-primary;
      border-color: $border-color-active;
    }

    &.is-active {
      color: $color-primary;
      border-color: $color-primary;
      background: rgba($color-primary, 0.1);
      font-weight: 600;
    }
  }
}

.topbar { @include flex(row, space-between, center); gap: $spacing-sm; }

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-primary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); }
}

.refresh-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-success; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.summary-grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-sm; }

.summary-item {
  @include flex(column, center, center); gap: 4px; padding: $spacing-sm;
  background: rgba($color-primary, 0.04); border: 1px solid $border-color; border-radius: $radius-sm;
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-family: $font-family-mono; font-size: $font-size-xl;
    color: $color-primary;
    &--success { color: $color-success; }
    &--warning { color: $color-warning; }
  }
}

.closure-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
}

.closure-item {
  @include flex(column, center, center);
  gap: 4px;
  min-height: 72px;
  padding: $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.025);
  cursor: pointer;
  transition: $transition-base;

  &.is-ok { border-color: rgba($color-success, 0.28); }
  &.is-warn { border-color: rgba($color-warning, 0.35); }
  &:hover { background: rgba($color-primary, 0.06); border-color: rgba($color-primary, 0.35); }

  &__label {
    color: $text-tertiary;
    font-size: $font-size-xs;
  }

  strong {
    color: $text-primary;
    font-family: $font-family-mono;
    font-size: $font-size-lg;
  }

  small {
    max-width: 100%;
    color: $text-muted;
    font-family: $font-family-mono;
    font-size: 9px;
    @include text-ellipsis(1);
  }
}

.write-ops {
  @include flex(column, flex-start, stretch); gap: $spacing-sm;
  &__section { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
  &__title { font-size: $font-size-xs; color: $color-primary; font-weight: 600; }
}

.form-input {
  flex: 1; min-width: 0; padding: $spacing-xs $spacing-sm;
  background: rgba(0, 0, 0, 0.2); border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-primary; font-size: $font-size-xs; outline: none;
  &:focus { border-color: $color-primary; }
}

.action-btn {
  padding: $spacing-xs $spacing-md; border: 1px solid $border-color; border-radius: $radius-sm;
  font-size: $font-size-xs; cursor: pointer; transition: $transition-base; text-align: center;
  &--submit { color: $color-success; background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } &:disabled { opacity: 0.5; cursor: not-allowed; } }
}

.expiring-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch); gap: $spacing-xs; padding: $spacing-sm;
    background: rgba($color-warning, 0.04); border: 1px solid rgba($color-warning, 0.2);
    border-left: 2px solid $color-warning; border-radius: $radius-sm;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__entity { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; }
  &__footer { @include flex(row, space-between, center); }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__time { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-warning; }
}

.filter-row {
  @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs;
  padding-bottom: $spacing-sm; margin-bottom: $spacing-sm;
  border-bottom: 1px solid $border-color;
}

.filter-tab {
  padding: $spacing-xs $spacing-md; background: rgba(255, 255, 255, 0.02);
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-tertiary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &:hover { color: $color-primary; border-color: $border-color-active; }
  &.is-active { color: $color-primary; border-color: $color-primary; background: rgba($color-primary, 0.1); }
}

.entity-table, .auth-table {
  @include flex(column, flex-start, stretch); gap: 2px;
  &__head {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
    font-size: $font-size-xs; color: $color-primary; font-weight: 600;
  }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; max-height: 100%; overflow-y: auto; @include custom-scrollbar; }
  &__row {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm; border-left: 2px solid $border-color;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
  }
  &__col {
    @include text-ellipsis(1); font-size: $font-size-xs; color: $text-secondary; min-width: 0;
    &--mono { font-family: $font-family-mono; }
  }
}

.entity-table__col {
  &--id { flex: 1.2; min-width: 0; }
  &--type { flex: 0.8; min-width: 0; }
  &--name { flex: 1.2; min-width: 0; }
  &--addr { flex: 1.6; min-width: 0; }
  &--status { flex: 0.8; min-width: 0; }
  &--tx { flex: 1.2; min-width: 0; }
  &--action { flex: 0.6; }
}

.auth-table__col {
  &--grant { flex: 1.2; font-family: $font-family-mono; }
  &--entity { flex: 1; font-family: $font-family-mono; }
  &--domain { flex: 0.6; }
  &--status { flex: 0.6; }
  &--expires { flex: 1; font-family: $font-family-mono; }
  &--action { flex: 0.6; }
}

.type-badge, .status-badge, .trust-badge {
  display: inline-flex; align-items: center; padding: 1px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.mini-badge {
  display: inline-flex; align-items: center; padding: 1px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.badge {
  display: inline-flex; align-items: center; padding: 2px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03); flex-shrink: 0;
  &--warning { color: $color-warning; border-color: rgba($color-warning, 0.4); }
}

.mini-btn {
  padding: 2px $spacing-sm; font-size: $font-size-xs; border: 1px solid; border-radius: $radius-sm;
  cursor: pointer; transition: $transition-base; white-space: nowrap;
  &--warn { color: $color-warning; border-color: rgba($color-warning, 0.4); background: rgba($color-warning, 0.06); &:hover:not(:disabled) { background: rgba($color-warning, 0.15); } }
  &--danger { color: $color-danger; border-color: rgba($color-danger, 0.4); background: rgba($color-danger, 0.06); &:hover:not(:disabled) { background: rgba($color-danger, 0.15); } }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.trust-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch); gap: $spacing-xs; padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm;
    border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__entity { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; }
  &__reputation { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
  &__reputation-header { @include flex(row, space-between, center); }
  &__reputation-label { font-size: $font-size-xs; color: $text-tertiary; }
  &__reputation-value { font-family: $font-family-mono; font-size: $font-size-sm; font-weight: 600; }
  &__footer { @include flex(row, space-between, center); gap: $spacing-sm; }
  &__meta { @include flex(column, flex-start, flex-start); gap: 2px; min-width: 0; flex: 1; }
  &__meta-label { font-size: $font-size-xs; color: $text-tertiary; }
  &__meta-value { font-size: $font-size-xs; color: $text-secondary; @include text-ellipsis(1); max-width: 100%; &--mono { font-family: $font-family-mono; } }
}

.progress-bar {
  width: 100%; height: 6px; background: rgba(255, 255, 255, 0.06);
  border-radius: $radius-full; overflow: hidden;
  &__fill { height: 100%; background: $color-primary; border-radius: $radius-full; transition: width 0.4s ease; }
}

.node-list, .revoke-list, .audit-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
}

.node-list__item, .revoke-list__item, .audit-list__item {
  @include flex(row, space-between, center); gap: $spacing-xs; padding: $spacing-xs $spacing-sm;
  background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm; border-left: 2px solid $border-color;
}

.node-list__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; flex: 1; }
.revoke-list__action { font-size: $font-size-xs; color: $text-secondary; @include text-ellipsis(1); min-width: 0; flex: 1; }
.revoke-list__time { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
.audit-list__item { @include flex(column, flex-start, stretch); }
.audit-list__header { @include flex(row, space-between, center); gap: $spacing-xs; }
.audit-list__action { font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; }
.audit-list__meta { @include flex(row, space-between, center); font-size: $font-size-xs; color: $text-tertiary; }

.placeholder { @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled; }
.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px; border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%; animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
}

// ── Business Reputation (independent state machine, NOT Besu trusted nodes) ──
.rep-search {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  margin-bottom: $spacing-sm;
  .form-input { flex: 1; min-width: 0; }
}

.rep-error {
  @include flex(row, flex-start, center);
  gap: $spacing-xs; padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  color: $color-danger; font-size: $font-size-xs;
  &__icon { flex-shrink: 0; }
}

.rep-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__header { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__subject { font-family: $font-family-mono; font-size: $font-size-sm; color: $text-primary; word-break: break-all; }
  &__type { color: $text-tertiary; font-size: $font-size-xs; }
  &__score-row { @include flex(row, flex-start, center); gap: $spacing-sm; }
  &__label { color: $text-tertiary; font-size: $font-size-xs; min-width: 50px; }
  &__score { font-family: $font-family-mono; font-size: $font-size-xl; font-weight: 600; }
  &__progress {
    flex: 1; height: 6px; border-radius: $radius-full;
    background: rgba(255,255,255,0.06); overflow: hidden;
    &-fill { display: block; height: 100%; border-radius: $radius-full; transition: width 0.4s ease; }
  }
  &__row {
    @include flex(row, space-between, center);
    font-size: $font-size-xs;
    span { color: $text-tertiary; }
    strong { color: $text-primary; font-family: $font-family-mono; }
  }
  &__hint {
    @include flex(row, flex-start, flex-start);
    gap: $spacing-xs;
    padding: $spacing-xs;
    border-radius: $radius-sm;
    background: rgba($color-warning, 0.06);
    border: 1px dashed rgba($color-warning, 0.32);
    color: $color-warning;
    font-size: 10px; line-height: 1.5;
    strong { color: $color-warning; font-weight: 600; }
  }
  &__hint-tag {
    padding: 2px 6px; border-radius: $radius-full;
    background: rgba($color-warning, 0.18); color: $color-warning;
    font-size: 9px; font-family: $font-family-mono; letter-spacing: 0.04em;
    flex-shrink: 0;
  }
}

// ── Center column reputation detail ──
.rep-center-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
}

.rep-center-fields {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  padding-top: $spacing-sm;
  &__row {
    @include flex(row, space-between, center);
    font-size: $font-size-xs;
    span { color: $text-tertiary; }
    strong { color: $text-primary; font-family: $font-family-mono; }
  }
}

.rep-events {
  margin-top: $spacing-sm;
  padding-top: $spacing-sm;
  border-top: 1px solid rgba(255,255,255,0.06);
  &__title {
    font-size: $font-size-xs; color: $color-primary;
    margin-bottom: $spacing-xs;
  }
}

.rep-event {
  @include flex(column, flex-start, stretch);
  gap: 4px;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  border-left: 2px solid rgba($color-primary, 0.4);
  background: rgba(255,255,255,0.02);
  margin-bottom: 4px;
  &__header { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__type { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; font-weight: 600; }
  &__time { margin-left: auto; font-family: $font-family-mono; font-size: 10px; color: $text-tertiary; }
  &__score { font-family: $font-family-mono; font-size: 11px; color: $text-secondary; }
  &__status { font-family: $font-family-mono; font-size: 10px; color: $text-tertiary; }
  &__anchor { @include flex(row, flex-start, center); gap: 4px; }
  &__anchor-label { color: $text-muted; font-size: 10px; font-family: $font-family-mono; }
  &__evidence { font-size: 10px; color: $text-muted; word-break: break-all; }
}

// ── Reputation Events table (used in both left and center) ──
.rep-events-table {
  @include flex(column, flex-start, stretch); gap: 2px;

  &__head {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
    font-size: $font-size-xs; color: $color-primary; font-weight: 600;
  }

  &__body {
    @include flex(column, flex-start, stretch); gap: 2px;
    max-height: 400px; overflow-y: auto; @include custom-scrollbar;
  }

  &__row {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm; border-left: 2px solid $border-color;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
  }

  &__col {
    @include text-ellipsis(1); font-size: $font-size-xs; color: $text-secondary; min-width: 0;

    &--event { flex: 1.2; }
    &--subject { flex: 1; }
    &--domain { flex: 0.6; }
    &--type { flex: 0.8; }
    &--scores { flex: 0.7; }
    &--after { flex: 0.8; }
    &--reason { flex: 0.8; }
    &--evidence { flex: 0.9; }
    &--anchor { flex: 1; }
    &--chain { flex: 0.9; }
    &--time { flex: 0.9; }
  }

  // Full-width variant for center column (15-column table)
  &--full {
    .rep-events-table__head,
    .rep-events-table__row {
      font-size: 10px;
    }
    .rep-events-table__col {
      &--event { flex: 1.4; }
      &--subject { flex: 0.9; }
      &--domain { flex: 0.5; }
      &--type { flex: 0.6; }
      &--scores { flex: 0.5; }
      &--after { flex: 0.6; }
      &--reason { flex: 0.6; }
      &--evidence { flex: 0.8; }
      &--anchor { flex: 0.9; }
      &--chain { flex: 0.8; }
      &--time { flex: 0.8; }
    }
  }
}

// ── Trust Events list ──
.trust-events-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;

  &__item {
    @include flex(column, flex-start, stretch); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
  }

  &__header {
    @include flex(row, flex-start, center); gap: $spacing-xs;
  }

  &__type {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $color-primary;
    font-weight: 600;
  }

  &__subject {
    margin-left: auto;
    font-size: $font-size-xs;
    color: $text-tertiary;
    @include text-ellipsis(1);
    min-width: 0;
  }
}

.checkpoint-info {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__row {
    @include flex(row, space-between, center);
    font-size: $font-size-xs;
    span { color: $text-tertiary; }
    strong { font-family: $font-family-mono; }
  }
  &__hint {
    margin-top: $spacing-xs;
    padding: $spacing-xs;
    border-radius: $radius-sm;
    background: rgba($color-warning, 0.06);
    border: 1px dashed rgba($color-warning, 0.32);
    color: $color-warning;
    font-size: 10px; line-height: 1.5;
    strong { color: $color-warning; font-weight: 600; }
  }
}

.cell-mono { font-family: $font-family-mono; }

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }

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
</style>
