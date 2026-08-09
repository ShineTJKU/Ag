<template>
  <div class="dashboard-view">
    <div
      class="dv-scene"
      :style="sceneStyle"
    >
      <ThreeScene />

      <Transition name="phase-fade">
        <div
          v-if="phaseDescription"
          class="dv-scene__phase"
          :class="phaseToneClass"
        >
          <div class="phase-card">
            <div class="phase-card__header">
              <span class="phase-card__mode">{{ currentModeLabel }}</span>
              <span class="phase-card__step">{{ phaseIndex + 1 }}/{{ totalPhases }}</span>
              <span class="phase-card__badge">{{ phaseStatusLabel }}</span>
            </div>
            <div class="phase-card__body">
              <p class="phase-card__text">
                {{ phaseMessage }}
              </p>
              <p class="phase-card__desc">
                {{ phaseDescription }}
              </p>
            </div>
            <div
              v-if="isAttackPhase"
              class="phase-card__alert"
            >
              {{ attackAlertText }}
            </div>
          </div>
        </div>
      </Transition>

      <div
        v-if="sceneStore.isBootLoading || !engineReady"
        class="dv-scene__loading"
      >
        <div class="loading-spinner" />
        <span>加载数字孪生引擎...</span>
      </div>

      <DemoIslandControls
        :current-mode="currentMode"
        :playback-state="sceneStore.flowPlaybackState"
        :phase-index="phaseIndex"
        :total-phases="totalPhases"
        :is-attack-phase="isAttackPhase"
        @mode-change="onDemoModeChange"
        @toggle-playback="togglePlayback"
      />
    </div>

    <aside
      class="dv-drawer dv-drawer--left"
      :class="{ 'is-collapsed': !leftOpen }"
    >
      <div class="drawer-head">
        <div class="drawer-head__eyebrow">
          Business Surface
        </div>
        <div class="drawer-head__title">
          安全业务态势
        </div>
        <div class="drawer-head__sub">
          接入、闭环、证据与链路状态。
        </div>
      </div>

      <div class="drawer-body">
        <section class="macro-card">
          <div class="macro-card__header">
            <div>
              <h3 class="macro-card__title">
                车队接入健康
              </h3>
              <p class="macro-card__caption">
                覆盖率、在线率、异常绑定摘要。
              </p>
            </div>
            <RingChart
              :percentage="fleetHealthScore"
              :diameter="58"
              label="健康度"
            />
          </div>

          <div class="metric-grid">
            <button
              class="metric-tile"
              type="button"
              @click="router.push('/fleet')"
            >
              <span class="metric-tile__value">{{ ds.fleetSummary.registeredVehicles }}</span>
              <span class="metric-tile__label">车辆总量</span>
            </button>
            <button
              class="metric-tile"
              type="button"
              @click="router.push('/fleet')"
            >
              <span class="metric-tile__value">{{ formatPercent(bindingCoverageRate) }}</span>
              <span class="metric-tile__label">绑定覆盖率</span>
            </button>
            <button
              class="metric-tile"
              type="button"
              @click="router.push('/gateways?status=offline')"
            >
              <span class="metric-tile__value">{{ formatPercent(gatewayOnlineRate) }}</span>
              <span class="metric-tile__label">在线 Gateway 覆盖率</span>
            </button>
            <button
              class="metric-tile metric-tile--warn"
              type="button"
              @click="router.push('/fleet?binding=abnormal')"
            >
              <span class="metric-tile__value">{{ ds.fleetSummary.abnormalBindings }}</span>
              <span class="metric-tile__label">异常绑定数</span>
            </button>
          </div>

          <StackedBarChart
            :segments="fleetStatusSegments"
            :height="16"
            empty-text="暂无车队接入状态"
          />

          <div
            v-if="fleetTopRisks.length > 0"
            class="summary-list"
          >
            <div
              v-for="item in fleetTopRisks.slice(0, 2)"
              :key="item"
              class="summary-list__row"
            >
              {{ item }}
            </div>
          </div>
          <div
            v-else
            class="summary-empty"
          >
            {{ fleetStatusMessage }}
          </div>

          <div class="card-foot">
            <span>{{ fleetStatusMessage }}</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card">
          <div class="macro-card__header">
            <div>
              <h3 class="macro-card__title">
                Gateway 云端闭环
              </h3>
              <p class="macro-card__caption">
                只看云端覆盖、绑定状态与降级路径。
              </p>
            </div>
            <RingChart
              :percentage="gatewayClosureRate"
              :diameter="58"
              label="闭环度"
              color="#4d9fff"
            />
          </div>

          <div class="metric-grid">
            <div class="metric-tile">
              <span class="metric-tile__value">{{ gatewayTotal }}</span>
              <span class="metric-tile__label">Gateway 总数</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ cloudApiCount }}</span>
              <span class="metric-tile__label">CLOUD_API</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ localProfileCount }}</span>
              <span class="metric-tile__label">LOCAL</span>
            </div>
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ gatewayWarnCount + gatewayOfflineCount }}</span>
              <span class="metric-tile__label">异常 Gateway</span>
            </div>
          </div>

          <StackedBarChart
            :segments="gatewayLoopSegments"
            :height="16"
            empty-text="Gateway 闭环状态未加载"
          />

          <div class="summary-empty">
            {{ gatewayLoopMessage }}
          </div>
          <div class="card-foot">
            <span>来源：`/gateway/profile` + `/fleet/status`</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card">
          <div class="macro-card__header macro-card__header--tight">
            <div>
              <h3 class="macro-card__title">
                可信业务闭环
              </h3>
              <p class="macro-card__caption">
                按安全判定汇总 OTA / Digital Key / V2X / Signal。
              </p>
            </div>
          </div>

          <StackedBarChart
            :segments="securityDecisionSegments"
            :height="18"
            empty-text="今日暂无安全判定"
          />

          <div class="metric-grid metric-grid--soft">
            <div class="metric-tile">
              <span class="metric-tile__value">{{ otaDecisionCount }}</span>
              <span class="metric-tile__label">OTA 判定</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ digitalKeyDecisionCount }}</span>
              <span class="metric-tile__label">Digital Key</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ v2xDecisionCount }}</span>
              <span class="metric-tile__label">V2X</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ signalDecisionCount }}</span>
              <span class="metric-tile__label">Signal</span>
            </div>
          </div>

          <div class="summary-empty">
            {{ securityDecisionMessage }}
          </div>
          <div class="card-foot">
            <span>来源：`/fleet/security-stream`</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card">
          <div class="macro-card__header">
            <div>
              <h3 class="macro-card__title">
                证据与链上闭环
              </h3>
              <p class="macro-card__caption">
                待锚定、回执与 QBFT 状态统一呈现。
              </p>
            </div>
            <RingChart
              :percentage="evidenceClosureRate"
              :diameter="58"
              label="闭环率"
              color="#26d969"
            />
          </div>

          <div class="metric-grid">
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ ds.evidenceSummary.pendingAnchor }}</span>
              <span class="metric-tile__label">待锚定</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ ds.evidenceSummary.anchored }}</span>
              <span class="metric-tile__label">已锚定</span>
            </div>
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ ds.evidenceSummary.pendingReceipt }}</span>
              <span class="metric-tile__label">Anchor pending</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ besuBlockLabel }}</span>
              <span class="metric-tile__label">Besu 最新区块</span>
            </div>
          </div>

          <StackedBarChart
            :segments="evidenceChainSegments"
            :height="16"
            empty-text="证据链路未加载"
          />

          <div class="summary-empty">
            {{ evidenceChainMessage }}
          </div>
          <div class="card-foot">
            <span>{{ validatorSyncLabel }}</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>
      </div>
    </aside>

    <button
      class="drawer-toggle drawer-toggle--left"
      type="button"
      @click="leftOpen = !leftOpen"
    >
      <AppIcon
        name="bar-chart"
        :size="15"
      />
    </button>

    <aside
      class="dv-drawer dv-drawer--right"
      :class="{ 'is-collapsed': !rightOpen }"
    >
      <div class="drawer-head">
        <div class="drawer-head__eyebrow">
          Runtime Surface
        </div>
        <div class="drawer-head__title">
          安全运行态势
        </div>
        <div class="drawer-head__sub">
          攻击、风险、异常队列与待处理闭环。
        </div>
      </div>

      <div class="drawer-body">
        <section class="macro-card">
          <div class="macro-card__header">
            <div>
              <h3 class="macro-card__title">
                攻击告警态势
              </h3>
              <p class="macro-card__caption">
                展示等级分布与未处理压力。
              </p>
            </div>
            <RingChart
              :percentage="alertHighShare"
              :diameter="58"
              label="高危占比"
              color="#f0475b"
            />
          </div>

          <div class="metric-grid">
            <div class="metric-tile">
              <span class="metric-tile__value">{{ ds.attackAlertSummary.totalToday }}</span>
              <span class="metric-tile__label">今日告警总数</span>
            </div>
            <div class="metric-tile metric-tile--danger">
              <span class="metric-tile__value">{{ ds.attackAlertSummary.highCount }}</span>
              <span class="metric-tile__label">高危</span>
            </div>
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ ds.attackAlertSummary.mediumCount }}</span>
              <span class="metric-tile__label">中危</span>
            </div>
            <div class="metric-tile">
              <span class="metric-tile__value">{{ ds.attackAlertSummary.unhandledCount }}</span>
              <span class="metric-tile__label">未处理</span>
            </div>
          </div>

          <StackedBarChart
            :segments="attackAlertSegments"
            :height="16"
            empty-text="今日暂无告警"
          />
          <div class="summary-empty">
            {{ attackAlertMessage }}
          </div>
          <div class="card-foot">
            <span>来源：`/fleet/security-stream`</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card macro-card--event-list">
          <div class="macro-card__header macro-card__header--tight">
            <div>
              <h3 class="macro-card__title">
                最近高风险事件
              </h3>
              <p class="macro-card__caption">
                只保留等级、安全域、原因码、证据状态和时间。
              </p>
            </div>
          </div>

          <div
            v-if="ds.highRiskEvents.length > 0"
            class="risk-events"
          >
            <article
              v-for="event in ds.highRiskEvents.slice(0, 3)"
              :key="`${event.timestamp}-${event.reasonCode}`"
              class="risk-event"
            >
              <div class="risk-event__top">
                <span
                  class="risk-event__severity"
                  :class="`is-${event.severity.toLowerCase()}`"
                >{{ event.severity }}</span>
                <span class="risk-event__domain">{{ event.attackDomain }}</span>
                <span class="risk-event__time">{{ formatEvtTime(event.timestamp) }}</span>
              </div>
              <div class="risk-event__line">
                <span>{{ event.reasonCode }}</span>
                <span>{{ event.evidenceStatus }}</span>
              </div>
            </article>
          </div>
          <div
            v-else
            class="summary-empty"
          >
            暂无安全事件
          </div>

          <div class="card-foot">
            <span>仅展示最近 5 条高风险事件</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card">
          <div class="macro-card__header macro-card__header--tight">
            <div>
              <h3 class="macro-card__title">
                风险来源分布
              </h3>
              <p class="macro-card__caption">
                回答风险主要来自哪个安全域。
              </p>
            </div>
          </div>

          <HorizontalMetricBars
            :items="riskSourceBars"
            :height="14"
            empty-text="暂无风险来源数据"
          />
          <div class="card-foot">
            <span>综合事件流、Evidence 队列和链路可达性</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>

        <section class="macro-card">
          <div class="macro-card__header">
            <div>
              <h3 class="macro-card__title">
                待处理队列
              </h3>
              <p class="macro-card__caption">
                聚焦未闭环事项，区分等待、失败和未验证。
              </p>
            </div>
            <RingChart
              :percentage="queueClosureRate"
              :diameter="58"
              label="闭环完成"
              color="#f5a623"
            />
          </div>

          <StackedBarChart
            :segments="queueSegments"
            :height="18"
            empty-text="当前无待处理队列"
          />
          <div class="metric-grid metric-grid--soft">
            <div class="metric-tile">
              <span class="metric-tile__value">{{ ds.attackAlertSummary.unhandledCount }}</span>
              <span class="metric-tile__label">未处理告警</span>
            </div>
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ ds.evidenceSummary.pendingAnchor }}</span>
              <span class="metric-tile__label">Pending Evidence</span>
            </div>
            <div class="metric-tile metric-tile--warn">
              <span class="metric-tile__value">{{ ds.evidenceSummary.pendingReceipt }}</span>
              <span class="metric-tile__label">Pending Receipt</span>
            </div>
            <div
              class="metric-tile"
              :class="chainQueueClass"
            >
              <span class="metric-tile__value">{{ chainQueueValue }}</span>
              <span class="metric-tile__label">Chain 诊断</span>
            </div>
          </div>

          <div class="summary-empty">
            {{ queueMessage }}
          </div>
          <div class="card-foot">
            <span>链状态统一来源：`dashboardStore.chainSummary`</span>
            <span>{{ lastUpdatedLabel }}</span>
          </div>
        </section>
      </div>
    </aside>

    <button
      class="drawer-toggle drawer-toggle--right"
      type="button"
      @click="rightOpen = !rightOpen"
    >
      <AppIcon
        name="activity"
        :size="15"
      />
    </button>

    <CommandPalette
      :open="commandOpen"
      :items="commandItems"
      @close="commandOpen = false"
      @select="onCommandSelect"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { onKeyStroke } from '@vueuse/core'
import HorizontalMetricBars, { type HorizontalMetricBarItem } from '@/components/charts/HorizontalMetricBars.vue'
import StackedBarChart, { type StackedBarSegment } from '@/components/charts/StackedBarChart.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import CommandPalette, { type CommandItem } from '@/components/common/CommandPalette.vue'
import RingChart from '@/components/common/RingChart.vue'
import DemoIslandControls from '@/components/status/DemoIslandControls.vue'
import { useAuthStore } from '@/stores/auth.store'
import { useDashboardStore } from '@/stores/dashboard.store'
import { useSceneStore } from '@/stores/scene.store'
import ThreeScene from '@/views/dashboard/ThreeScene.vue'
import {
  TRUST_FLOW_PHASES,
  V2X_ATTACK_DEFENSE_PHASES,
  DK_ATTACK_DEFENSE_PHASES,
} from '@/three/config/demoScene.config'
import { DEMO_MODE_LABELS, type DemoMode } from '@/three/modules/DemoModeManager'

const router = useRouter()
const authStore = useAuthStore()
const sceneStore = useSceneStore()
const ds = useDashboardStore()

const commandOpen = ref(false)
const engineReady = ref(false)
const leftOpen = ref(false)
const rightOpen = ref(false)
let pollTimer: ReturnType<typeof setInterval> | null = null

const sidePanelWidth = 460

const sceneStyle = computed(() => ({
  left: leftOpen.value ? `${sidePanelWidth}px` : '0px',
  right: rightOpen.value ? `${sidePanelWidth}px` : '0px',
}))

const currentMode = computed(() => sceneStore.demoMode)
const isAttackPhase = computed(() => sceneStore.demoPhaseState?.isAttackPhase ?? false)
const phaseMessage = computed(() => sceneStore.demoPhaseState?.message ?? sceneStore.trustFlowMessage)
const phaseDescription = computed(() => sceneStore.demoPhaseState?.description ?? '')
const phaseIndex = computed(() => sceneStore.demoPhaseState?.phaseIndex ?? 0)

const totalPhases = computed(() => {
  switch (currentMode.value) {
    case 'ota': return TRUST_FLOW_PHASES.length
    case 'v2x_attack_defense': return V2X_ATTACK_DEFENSE_PHASES.length
    case 'dk_attack_defense': return DK_ATTACK_DEFENSE_PHASES.length
    default: return 1
  }
})
const currentModeLabel = computed(() => DEMO_MODE_LABELS[currentMode.value] ?? 'OTA')
const phaseStatusLabel = computed(() => {
  if (isAttackPhase.value) return 'ALARM'
  if (/DENY|REVOKED|INVALID|UNTRUSTED/.test(phaseMessage.value)) return 'DENY'
  if (/ALLOW|AUTHORIZED|COMPLETE|QUORUM/.test(phaseMessage.value)) return 'PASS'
  return 'LIVE'
})
const phaseToneClass = computed(() => ({
  'is-attack': isAttackPhase.value,
  'is-warn': phaseStatusLabel.value === 'DENY',
  'is-ok': phaseStatusLabel.value === 'PASS',
}))
const attackAlertText = computed(() => {
  const mode = sceneStore.demoPhaseState?.mode
  if (mode === 'v2x_attack_defense') return '攻击检测：主车网关触发风险告警，Trust Pool 判定中'
  if (mode === 'dk_attack_defense') return '攻击检测：访问告警，安全策略进入强校验'
  return '安全域告警状态'
})

const bindingCoverageRate = computed<number | null>(() => {
  if (ds.fleetSummary.registeredVehicles <= 0) return null
  return Math.round((ds.fleetSummary.boundGateways / ds.fleetSummary.registeredVehicles) * 100)
})
const gatewayOnlineRate = computed<number | null>(() => {
  if (ds.fleetSummary.boundGateways <= 0) return null
  return Math.round((ds.fleetSummary.onlineGateways / ds.fleetSummary.boundGateways) * 100)
})
const fleetHealthScore = computed<number | null>(() => {
  if (ds.fleetSummary.registeredVehicles <= 0) return null
  const binding = bindingCoverageRate.value ?? 0
  const online = gatewayOnlineRate.value ?? 0
  const noAbnormal = Math.max(0, 100 - Math.round((ds.fleetSummary.abnormalBindings / Math.max(1, ds.fleetSummary.registeredVehicles)) * 100))
  const heartbeat = Math.round((ds.fleetSummary.heartbeatHealthyVehicles / Math.max(1, ds.fleetSummary.registeredVehicles)) * 100)
  return Math.round(binding * 0.4 + online * 0.3 + noAbnormal * 0.2 + heartbeat * 0.1)
})

const gatewayTotal = computed(() => Math.max(ds.fleetSummary.boundGateways, ds.fleetSummary.registeredVehicles))
const gatewayWarnCount = computed(() => 0)
const gatewayOfflineCount = computed(() => Math.max(0, gatewayTotal.value > 0 ? gatewayTotal.value - ds.fleetSummary.onlineGateways : 0))
const cloudApiCount = computed(() => ds.gatewayDiagnostic.profileSource === 'CLOUD_API' ? ds.fleetSummary.boundGateways : 0)
const localProfileCount = computed(() => ds.fleetSummary.boundGateways > 0 ? Math.max(0, ds.fleetSummary.boundGateways - cloudApiCount.value) : 0)
const gatewayClosureRate = computed<number | null>(() => ds.gatewayDiagnostic.closureScore)

const evidenceClosureRate = computed<number | null>(() => {
  const total = ds.evidenceSummary.anchored + ds.evidenceSummary.pendingAnchor + ds.evidenceSummary.pendingReceipt
  if (total <= 0) return null
  return Math.round((ds.evidenceSummary.anchored / total) * 100)
})
const besuBlockLabel = computed(() => ds.chainSummary.latestBlockNumber != null ? `#${ds.chainSummary.latestBlockNumber}` : '未加载')
const validatorSyncLabel = computed(() => {
  const count = ds.chainSummary.validatorsCount
  if (count != null && count > 0) return `Validators ${count}`
  if (ds.chainSummary.reachable && ds.chainSummary.latestBlockNumber != null) return 'CloudChain 单节点'
  return 'Validators 未返回'
})

const fleetTopRisks = computed(() => (
  ds.highRiskEvents
    .slice(0, 5)
    .map(event => `${event.scope.replace(/(.{3}).*(.{4})/, '$1***$2')}：${event.reasonCode}`)
))

const securityDomainCounts = computed(() => {
  const counts = { OTA: 0, 'Digital Key': 0, V2X: 0, Signal: 0 }
  for (const event of ds.highRiskEvents) {
    if (event.attackDomain in counts) counts[event.attackDomain as keyof typeof counts] += 1
  }
  return counts
})

const otaDecisionCount = computed(() => securityDomainCounts.value.OTA)
const digitalKeyDecisionCount = computed(() => securityDomainCounts.value['Digital Key'])
const v2xDecisionCount = computed(() => securityDomainCounts.value.V2X)
const signalDecisionCount = computed(() => securityDomainCounts.value.Signal)

const fleetStatusSegments = computed<StackedBarSegment[]>(() => [
  { key: 'bound', label: 'BOUND', value: ds.fleetSummary.boundGateways, color: '#26d969' },
  { key: 'warn', label: 'WARN', value: gatewayWarnCount.value, color: '#f5a623' },
  { key: 'offline', label: 'OFFLINE', value: Math.max(0, ds.fleetSummary.boundGateways - ds.fleetSummary.onlineGateways), color: '#f0475b' },
  { key: 'abnormal', label: 'ABNORMAL', value: ds.fleetSummary.abnormalBindings, color: '#7c8ba0' },
])

const gatewayLoopSegments = computed<StackedBarSegment[]>(() => [
  { key: 'cloud', label: 'CLOUD_API', value: cloudApiCount.value, color: '#4d9fff' },
  { key: 'local', label: 'LOCAL', value: localProfileCount.value, color: '#7c8ba0' },
  { key: 'warn', label: 'WARN', value: gatewayWarnCount.value, color: '#f5a623' },
  { key: 'offline', label: 'OFFLINE', value: gatewayOfflineCount.value, color: '#f0475b' },
])

const securityDecisionSegments = computed<StackedBarSegment[]>(() => [
  { key: 'allow', label: 'ALLOW', value: ds.securitySummary.allowCount, color: '#26d969' },
  { key: 'deny', label: 'DENY', value: ds.securitySummary.denyCount, color: '#f0475b' },
  { key: 'confirmed', label: 'CONFIRMED', value: ds.securitySummary.confirmedCount, color: '#4d9fff' },
  { key: 'candidate', label: 'CANDIDATE', value: ds.securitySummary.candidateCount, color: '#f5a623' },
  { key: 'rejected', label: 'REJECTED', value: ds.securitySummary.rejectedCount, color: '#7c8ba0' },
])

const evidenceChainSegments = computed<StackedBarSegment[]>(() => [
  { key: 'pending-anchor', label: '待锚定', value: ds.evidenceSummary.pendingAnchor, color: '#f5a623' },
  { key: 'anchored', label: '已锚定', value: ds.evidenceSummary.anchored, color: '#26d969' },
  { key: 'pending-receipt', label: 'PENDING_RECEIPT', value: ds.evidenceSummary.pendingReceipt, color: '#4d9fff' },
  { key: 'validators', label: 'Validators', value: ds.chainSummary.validatorsCount ?? 0, color: '#8a9cb3' },
])

const attackAlertSegments = computed<StackedBarSegment[]>(() => [
  { key: 'high', label: '高危', value: ds.attackAlertSummary.highCount, color: '#f0475b' },
  { key: 'medium', label: '中危', value: ds.attackAlertSummary.mediumCount, color: '#f5a623' },
  { key: 'low', label: '低危', value: ds.attackAlertSummary.lowCount, color: '#7c8ba0' },
])
const alertHighShare = computed<number | null>(() => {
  if (ds.attackAlertSummary.totalToday <= 0) return null
  return Math.round((ds.attackAlertSummary.highCount / ds.attackAlertSummary.totalToday) * 100)
})

const riskSourceBars = computed<HorizontalMetricBarItem[]>(() => [
  { key: 'ota', label: 'OTA 风险', value: ds.riskSourceSummary.OTA, amount: ds.riskSourceSummary.OTA, color: '#26d969' },
  { key: 'dk', label: 'Digital Key 风险', value: ds.riskSourceSummary['Digital Key'], amount: ds.riskSourceSummary['Digital Key'], color: '#4d9fff' },
  { key: 'v2x', label: 'V2X 风险', value: ds.riskSourceSummary.V2X, amount: ds.riskSourceSummary.V2X, color: '#f5a623' },
  { key: 'gateway', label: 'Gateway 风险', value: ds.riskSourceSummary.Gateway, amount: ds.riskSourceSummary.Gateway, color: '#f0475b' },
  { key: 'evidence', label: 'Evidence 风险', value: ds.riskSourceSummary.Evidence, amount: ds.riskSourceSummary.Evidence, color: '#8a9cb3' },
  { key: 'chain', label: 'Chain 风险', value: ds.riskSourceSummary.Chain, amount: ds.riskSourceSummary.Chain, color: '#6f7f94' },
].filter(item => item.amount > 0))

const queueSegments = computed<StackedBarSegment[]>(() => [
  { key: 'alerts', label: '未处理告警', value: ds.attackAlertSummary.unhandledCount, color: '#f0475b' },
  { key: 'pending-evidence', label: 'Pending Evidence', value: ds.evidenceSummary.pendingAnchor, color: '#f5a623' },
  { key: 'pending-receipt', label: 'Pending Receipt', value: ds.evidenceSummary.pendingReceipt, color: '#4d9fff' },
  { key: 'chain', label: 'Chain 诊断', value: ds.chainSummary.reachable && !ds.chainSummary.partial ? 0 : 1, color: '#6f7f94' },
])
const queueClosureRate = computed<number | null>(() => {
  const totalQueue = queueSegments.value.reduce((sum, item) => sum + item.value, 0)
  if (totalQueue <= 0) return 100
  const unresolved = totalQueue
  return Math.max(0, 100 - Math.min(100, unresolved * 10))
})
const chainQueueClass = computed(() => ds.chainSummary.reachable && !ds.chainSummary.partial ? '' : 'metric-tile--warn')
const chainQueueValue = computed(() => ds.chainSummary.reachable ? (ds.chainSummary.partial ? '未验证' : '正常') : '待排查')

const fleetStatusMessage = computed(() => {
  if (bindingCoverageRate.value == null) return '暂无车队数据'
  if (ds.fleetSummary.abnormalBindings > 0) return `${ds.fleetSummary.abnormalBindings} 个对象未完成绑定闭环`
  if ((gatewayOnlineRate.value ?? 0) < 100) return '存在离线 Gateway，建议进入车辆资产页排查'
  return '车队接入覆盖良好'
})
const gatewayLoopMessage = computed(() => {
  if (!ds.gatewayDiagnostic.reachable) return '车辆 Gateway 未连接，不影响运维平台运行'
  if (ds.gatewayDiagnostic.profileSource !== 'CLOUD_API') return '当前为 LOCAL_PROFILE 路径，属于 DEV fallback'
  return 'Gateway CLOUD_API 闭环正常'
})
const securityDecisionMessage = computed(() => {
  if (ds.securitySummary.totalDecisions === 0) {
    return ds.loadState === 'loading' ? '安全判定数据加载中' : '今日暂无安全判定'
  }
  if (ds.securitySummary.denyCount > 0 || ds.securitySummary.rejectedCount > 0) return '存在拒绝或失败判定，需要关注'
  return '可信业务判定链路正常'
})
const evidenceChainMessage = computed(() => {
  if (ds.evidenceDiagnostic.acceptanceIncomplete) return 'Evidence 回执未完成'
  if (ds.evidenceDiagnostic.totalEvents === 0 && ds.evidenceSummary.pendingAnchor === 0 && ds.evidenceSummary.pendingReceipt === 0) return '暂无 Evidence 回执'
  if (ds.evidenceSummary.pendingReceipt > 0) return 'Evidence receipt/block_number 仍 pending'
  if (!ds.chainSummary.reachable) return 'Besu 状态未加载'
  if ((ds.chainSummary.validatorsCount ?? 0) <= 0) return 'Besu 链正常，当前为单节点演示链'
  return 'Evidence 与 QBFT 闭环状态稳定'
})
const attackAlertMessage = computed(() => {
  if (ds.attackAlertSummary.totalToday === 0) {
    return ds.loadState === 'loading' ? '告警数据加载中' : '今日暂无告警'
  }
  if (ds.attackAlertSummary.highCount > 0) return `${ds.attackAlertSummary.highCount} 项高危告警待处理`
  return '当前无高危告警'
})
const queueMessage = computed(() => {
  if (queueSegments.value.every(item => item.value === 0)) return '当前无待处理闭环事项'
  return '仍有队列未闭环，建议按 Evidence / Chain 顺序处理'
})

const lastUpdatedLabel = computed(() => ds.lastUpdatedAt ? formatEvtTime(ds.lastUpdatedAt) : '未更新')

const commandItems = computed<CommandItem[]>(() => [
  { id: 'nav:dashboard', name: '安全态势总览', hint: '控制台首页', icon: 'layout-dashboard', group: '导航', action: () => router.push('/dashboard') },
  { id: 'nav:fleet', name: '车辆资产', hint: '车辆、VIN、绑定关系', icon: 'car', group: '导航', action: () => router.push('/fleet') },
  { id: 'nav:governance', name: '网关管理', hint: 'Gateway 绑定、Profile、风险摘要', icon: 'shield', group: '导航', action: () => router.push('/gateways') },
  { id: 'nav:ota', name: '可信升级', hint: 'OTA Campaign、固件校验', icon: 'cloud-download', group: '导航', action: () => router.push('/ota/releases') },
  { id: 'nav:dk', name: '数字钥匙', hint: '授权、访问判定', icon: 'key', group: '导航', action: () => router.push('/digital-key') },
  { id: 'nav:v2x', name: '车路协同', hint: 'V2X 消息、候选池', icon: 'activity', group: '导航', action: () => router.push('/v2x') },
  { id: 'nav:evidence', name: '证据审计', hint: 'event_hash、batch、anchor', icon: 'file-search', group: '导航', action: () => router.push('/evidence') },
  { id: 'nav:logs', name: '日志与审计', hint: '安全事件、Gateway 判定、用户操作', icon: 'file-search', group: '导航', action: () => router.push('/logs') },
  { id: 'nav:besu', name: 'Besu 节点', hint: '链上状态、区块', icon: 'server', group: '导航', action: () => router.push('/besu') },
  { id: 'mode:ota', name: 'OTA 安全升级', icon: 'cloud-download', tone: 'primary', group: '演示', shortcut: ['Shift', '1'], action: () => sceneStore.setDemoMode('ota') },
  { id: 'mode:v2x', name: 'V2X 攻防', icon: 'activity', tone: 'warning', group: '演示', shortcut: ['Shift', '2'], action: () => sceneStore.setDemoMode('v2x_attack_defense') },
  { id: 'mode:dk', name: '数字钥匙攻防', icon: 'key', tone: 'warning', group: '演示', shortcut: ['Shift', '3'], action: () => sceneStore.setDemoMode('dk_attack_defense') },
  { id: 'logout', name: '退出登录', icon: 'log-out', tone: 'danger', group: '账户', action: () => authStore.logout().then(() => router.push('/login')) },
])

function onCommandSelect() {}

function onDemoModeChange(mode: DemoMode) {
  sceneStore.setDemoMode(mode)
  sceneStore.setFlowPlaybackState('playing')
}

function togglePlayback() {
  sceneStore.setFlowPlaybackState(sceneStore.flowPlaybackState === 'playing' ? 'paused' : 'playing')
}

function formatEvtTime(ts: string | number | undefined): string {
  if (!ts) return '--:--:--'
  const date = new Date(ts)
  if (Number.isNaN(date.getTime())) return '--:--:--'
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function formatPercent(value: number | null): string {
  return value == null ? '--' : `${value}%`
}

function applyResponsivePanels() {
  const width = window.innerWidth
  if (width < 1500) rightOpen.value = false
  if (width < 1220) leftOpen.value = false
}

function onVisibilityChange() {
  if (!document.hidden) ds.poll()
}

function onKeyDown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  const isTyping = target?.matches('input, textarea, select, [contenteditable="true"]')
  if (!isTyping && event.code === 'Space') {
    event.preventDefault()
    togglePlayback()
  }
  if (event.shiftKey && event.key === '1') sceneStore.setDemoMode('ota')
  if (event.shiftKey && event.key === '2') sceneStore.setDemoMode('v2x_attack_defense')
  if (event.shiftKey && event.key === '3') sceneStore.setDemoMode('dk_attack_defense')
}

function startPolling() {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = setInterval(() => {
    if (!document.hidden) ds.poll()
  }, 30_000)
}

onKeyStroke('k', (event) => {
  if ((event.metaKey || event.ctrlKey) && !event.shiftKey) {
    event.preventDefault()
    commandOpen.value = !commandOpen.value
  }
})

onMounted(async () => {
  applyResponsivePanels()
  window.addEventListener('resize', applyResponsivePanels)
  window.addEventListener('keydown', onKeyDown)
  document.addEventListener('visibilitychange', onVisibilityChange)

  await ds.refresh()
  startPolling()
  setTimeout(() => { engineReady.value = true }, 2200)
})

onUnmounted(() => {
  window.removeEventListener('resize', applyResponsivePanels)
  window.removeEventListener('keydown', onKeyDown)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.dashboard-view {
  --rail-width: 60px;
  --side-panel-width: clamp(360px, 22vw, 430px);
  position: absolute;
  inset: 0;
  overflow: hidden;
  background:
    radial-gradient(circle at top, rgba(77, 159, 255, 0.08), transparent 28%),
    linear-gradient(180deg, #081018 0%, #06090e 100%);
  font-family: $font-family;
}

.dv-scene {
  position: absolute;
  top: 0;
  bottom: 0;
  transition: left 0.25s cubic-bezier(0.16, 1, 0.3, 1), right 0.25s cubic-bezier(0.16, 1, 0.3, 1);

  &__phase {
    position: absolute;
    top: 16px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 20;
    width: min(560px, calc(100% - 48px));
  }

  &__loading {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    background: rgba($bg-base, 0.82);
    color: $text-primary;
    z-index: 30;
  }
}

.phase-card {
  padding: 14px 18px;
  border-radius: 16px;
  border: 1px solid rgba(148, 163, 184, 0.14);
  background: rgba(10, 15, 23, 0.92);
  backdrop-filter: blur(18px);
  box-shadow: 0 18px 48px rgba(0, 0, 0, 0.28);

  &__header {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 8px;
  }

  &__mode {
    color: #8fc3ff;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.08em;
  }

  &__step {
    color: $text-tertiary;
    font-size: 12px;
    font-family: $font-family-mono;
  }

  &__badge {
    padding: 3px 8px;
    border-radius: 999px;
    font-size: 10px;
    font-weight: 700;
    background: rgba(38, 217, 105, 0.14);
    color: #26d969;
  }

  &__body {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  &__text {
    margin: 0;
    color: $text-primary;
    font-size: 13px;
  }

  &__desc {
    margin: 0;
    color: $text-tertiary;
    font-size: 11px;
    line-height: 1.45;
  }

  &__alert {
    margin-top: 10px;
    padding: 6px 10px;
    border-left: 2px solid #f0475b;
    border-radius: 0 8px 8px 0;
    background: rgba(240, 71, 91, 0.1);
    color: #f47b8b;
    font-size: 11px;
  }
}

.phase-fade-enter-active,
.phase-fade-leave-active {
  transition: opacity 0.3s ease;
}

.phase-fade-enter-from,
.phase-fade-leave-to {
  opacity: 0;
}

.loading-spinner {
  width: 34px;
  height: 34px;
  border-radius: 999px;
  border: 3px solid rgba(148, 163, 184, 0.2);
  border-top-color: #4d9fff;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.dv-drawer {
  position: absolute;
  top: 10px;
  bottom: 10px;
  width: var(--side-panel-width);
  display: flex;
  flex-direction: column;
  z-index: 12;
  overflow: hidden;
  background: rgba(9, 12, 18, 0.88);
  backdrop-filter: blur(22px);
  transition: transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.015);

  &--left {
    left: 0;
    border-right: 1px solid rgba(148, 163, 184, 0.08);
    border-radius: 0 10px 10px 0;
    &.is-collapsed { transform: translateX(-100%); }
  }

  &--right {
    right: 0;
    border-left: 1px solid rgba(148, 163, 184, 0.08);
    border-radius: 10px 0 0 10px;
    &.is-collapsed { transform: translateX(100%); }
  }
}

.drawer-head {
  padding: 12px 14px 9px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.08);

  &__eyebrow {
    color: rgba(143, 195, 255, 0.84);
    font-size: 10px;
    font-family: $font-family-mono;
    letter-spacing: 0.14em;
    text-transform: uppercase;
  }

  &__title {
    color: $text-primary;
    margin-top: 4px;
    font-size: 15px;
    font-weight: 700;
    letter-spacing: 0.01em;
  }

  &__sub {
    margin-top: 5px;
    color: $text-tertiary;
    font-size: 10px;
    line-height: 1.35;
  }
}

.drawer-body {
  flex: 1;
  overflow-y: auto;
  padding: 8px 8px 12px;
  display: grid;
  grid-template-columns: 1fr;
  gap: 7px;
}

.macro-card {
  min-height: auto;
  padding: 9px;
  border-radius: 8px;
  border: 1px solid rgba(148, 163, 184, 0.08);
  background:
    linear-gradient(180deg, rgba(18, 25, 35, 0.84), rgba(12, 18, 26, 0.9)),
    rgba(15, 21, 29, 0.92);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.03);
  display: flex;
  flex-direction: column;
  gap: 7px;

  &__header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
  }

  &__header--tight {
    align-items: flex-start;
  }

  &__title {
    margin: 0;
    color: $text-primary;
    font-size: 12px;
    font-weight: 700;
  }

  &__caption {
    margin: 2px 0 0;
    color: $text-tertiary;
    font-size: 8px;
    line-height: 1.3;
    display: -webkit-box;
    -webkit-line-clamp: 1;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
}

.macro-card--event-list {
  min-height: auto;
}

.macro-card :deep(.ring-chart__pct) {
  font-size: 16px !important;
}

.macro-card :deep(.ring-chart__label),
.macro-card :deep(.ring-chart__nodata) {
  font-size: 7px;
}

.macro-card :deep(.stacked-bar-chart) {
  gap: 5px;
}

.macro-card :deep(.stacked-bar-chart__legend) {
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 4px;
}

.macro-card :deep(.stacked-bar-chart__legend-item) {
  grid-template-columns: 6px minmax(0, 1fr) auto;
  gap: 4px;
  font-size: 9px;
}

.macro-card :deep(.stacked-bar-chart__legend-label) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.macro-card :deep(.stacked-bar-chart__dot) {
  width: 6px;
  height: 6px;
}

.macro-card :deep(.stacked-bar-chart__empty) {
  min-height: 12px;
  font-size: 10px;
}

.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 4px;
}

.metric-grid--soft .metric-tile {
  min-height: 38px;
}

.metric-tile {
  min-height: 40px;
  padding: 5px 6px;
  border-radius: 7px;
  border: 1px solid rgba(148, 163, 184, 0.08);
  background: rgba(7, 11, 17, 0.44);
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 3px;
  text-align: left;
  color: inherit;
  min-width: 0;

  &__value {
    color: $text-primary;
    font-size: 13px;
    font-family: $font-family-mono;
    font-weight: 700;
    line-height: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__label {
    color: $text-tertiary;
    font-size: 8px;
    line-height: 1.25;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &--warn .metric-tile__value {
    color: $color-warning;
  }

  &--danger .metric-tile__value {
    color: $color-danger;
  }
}

button.metric-tile {
  cursor: pointer;
  transition: border-color 0.2s ease, transform 0.2s ease, background 0.2s ease;

  &:hover {
    transform: translateY(-1px);
    border-color: rgba(77, 159, 255, 0.2);
    background: rgba(12, 18, 27, 0.72);
  }
}

.summary-list {
  display: flex;
  flex-direction: column;
  gap: 4px;

  &__row {
    color: $text-secondary;
    font-size: 10px;
    line-height: 1.4;
    padding: 5px 7px;
    border-radius: 7px;
    background: rgba(7, 11, 17, 0.38);
  }
}

.summary-empty {
  min-height: 14px;
  color: $text-secondary;
  font-size: 10px;
  line-height: 1.45;
}

.risk-events {
  display: grid;
  gap: 5px;
}

.risk-event {
  padding: 7px 8px;
  border-radius: 7px;
  background: rgba(7, 11, 17, 0.44);
  border: 1px solid rgba(148, 163, 184, 0.08);

  &__top,
  &__line {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  &__line {
    margin-top: 4px;
    color: $text-secondary;
    font-size: 10px;
    line-height: 1.4;
  }

  &__severity {
    padding: 2px 8px;
    border-radius: 999px;
    font-size: 10px;
    font-weight: 700;
    font-family: $font-family-mono;

    &.is-high {
      background: rgba(240, 71, 91, 0.12);
      color: #f0475b;
    }

    &.is-medium {
      background: rgba(245, 166, 35, 0.12);
      color: #f5a623;
    }

    &.is-low {
      background: rgba(124, 139, 160, 0.12);
      color: #a7b3c1;
    }
  }

  &__domain {
    color: $text-primary;
    font-size: 11px;
  }

  &__time {
    margin-left: auto;
    color: $text-muted;
    font-size: 10px;
    font-family: $font-family-mono;
  }
}

.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  color: $text-muted;
  font-size: 10px;
  margin-top: auto;
  flex-wrap: wrap;

  span:first-child {
    display: none;
  }
}

.drawer-toggle {
  position: absolute;
  top: 50%;
  width: 36px;
  height: 46px;
  transform: translateY(-50%);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: row;
  border: 1px solid rgba(148, 163, 184, 0.12);
  background: rgba(10, 15, 23, 0.72);
  color: $text-secondary;
  cursor: pointer;
  z-index: 13;
  backdrop-filter: blur(14px);
  transition: background 0.2s ease, border-color 0.2s ease, transform 0.2s ease;

  &:hover {
    background: rgba(12, 18, 28, 0.88);
    border-color: rgba(77, 159, 255, 0.22);
  }

  &--left {
    left: var(--side-panel-width);
    border-left: none;
    border-radius: 0 14px 14px 0;
  }

  &--right {
    right: var(--side-panel-width);
    border-right: none;
    border-radius: 14px 0 0 14px;
  }
}

.dashboard-view:has(.dv-drawer--left.is-collapsed) .drawer-toggle--left {
  left: 0;
}

.dashboard-view:has(.dv-drawer--right.is-collapsed) .drawer-toggle--right {
  right: 0;
}

@media (max-width: 1499px) {
  .dashboard-view {
    --side-panel-width: 380px;
  }
}

@media (max-width: 1219px) {
  .dashboard-view {
    --side-panel-width: 360px;
  }

  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
