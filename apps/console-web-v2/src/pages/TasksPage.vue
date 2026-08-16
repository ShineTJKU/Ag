<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppCard from '@/components/common/AppCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import UnavailableState from '@/components/common/UnavailableState.vue'
import { useOperationsViewModel } from '@/composables/useOperationsViewModel'
import type { OperationItemViewModel, OperationLifecycle } from '@/view-models/operations'

const { viewModel, isLoading, error, reload } = useOperationsViewModel()
const activeView = ref<'Board' | 'Timeline' | 'Calendar'>('Board')
const search = ref('')
const domain = ref('ALL')
const lifecycle = ref<'ALL' | OperationLifecycle>('ALL')
const selectedId = ref<string | null>(null)

const sourceLabel = computed(() => isLoading.value ? 'LOADING' : viewModel.value.sourceState)
const connected = computed(() => viewModel.value.sourceState === 'CONNECTED' || viewModel.value.sourceState === 'EMPTY')
const filteredItems = computed(() => viewModel.value.items.filter((item) => {
  const needle = search.value.trim().toLowerCase()
  const matchesSearch = !needle || [item.operationId, item.vehicleId, item.domain, item.rawStatus].some((value) => value.toLowerCase().includes(needle))
  const matchesDomain = domain.value === 'ALL' || item.domain === domain.value
  const matchesLifecycle = lifecycle.value === 'ALL' || item.lifecycle === lifecycle.value
  return matchesSearch && matchesDomain && matchesLifecycle
}))
const selected = computed(() => filteredItems.value.find((item) => item.operationId === selectedId.value) ?? filteredItems.value[0] ?? null)
const domains = computed(() => [...new Set(viewModel.value.items.map((item) => item.domain))].sort())
const boardColumns: OperationLifecycle[] = ['PLANNED', 'AUTHORIZED', 'RUNNING', 'SETTLED', 'FAILED']

function metric(value: number) { return connected.value ? value : '—' }
function tone(value: OperationLifecycle | string) {
  if (value === 'SETTLED') return 'success' as const
  if (value === 'FAILED') return 'danger' as const
  if (value === 'RUNNING') return 'info' as const
  if (value === 'AUTHORIZED') return 'warning' as const
  return 'unknown' as const
}
function boardItems(column: OperationLifecycle) { return filteredItems.value.filter((item) => item.lifecycle === column) }
function operationRoute(operationId: string) {
  return { path: `/tasks/${encodeURIComponent(operationId)}`, query: import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' ? { fixture: '1' } : undefined }
}
function vehicleRoute(vehicleId: string) {
  return { path: `/vehicles/${encodeURIComponent(vehicleId)}`, query: import.meta.env.DEV && new URLSearchParams(window.location.search).get('fixture') === '1' ? { fixture: '1' } : undefined }
}
function select(item: OperationItemViewModel) { selectedId.value = item.operationId }
function formatTime(value: string) { return value ? new Date(value).toLocaleString(undefined, { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' }) : 'NOT_AVAILABLE' }
</script>

<template>
  <PageShell title="Tasks" subtitle="Plan, authorize, execute, and reconcile operations while keeping the backend lifecycle visible.">
    <template #actions><button class="tasks-action" type="button" :disabled="isLoading" @click="reload">Refresh CPDL activity</button></template>

    <div class="panel-grid tasks-kpis">
      <KpiCard label="Visible operations" :value="metric(viewModel.metrics.total)" context="CPDL vehicle page" :state="sourceLabel" />
      <KpiCard label="Planned" :value="metric(viewModel.metrics.planned)" context="DERIVED projection" tone="warning" :state="sourceLabel" />
      <KpiCard label="Authorized" :value="metric(viewModel.metrics.authorized)" context="raw AUTHORIZED" tone="purple" :state="sourceLabel" />
      <KpiCard label="Running" :value="metric(viewModel.metrics.running)" context="EXECUTING → evidence" tone="teal" :state="sourceLabel" />
      <KpiCard label="Settled" :value="metric(viewModel.metrics.settled)" context="terminal success" tone="success" :state="sourceLabel" />
      <KpiCard label="Failed / blocked" :value="metric(viewModel.metrics.failed)" context="raw exception states" tone="danger" :state="sourceLabel" />
    </div>

    <div class="tasks-layout">
      <aside class="tasks-layout__rail">
        <AppCard title="Filters" meta="READ ONLY">
          <form class="tasks-filters" @submit.prevent>
            <label><span>Search operation / vehicle</span><input v-model="search" type="search" placeholder="op-… or vehicle id" aria-label="Search operations" /></label>
            <label><span>Domain</span><select v-model="domain" aria-label="Filter operation domain"><option value="ALL">All domains</option><option v-for="item in domains" :key="item" :value="item">{{ item }}</option></select></label>
            <label><span>Lifecycle projection</span><select v-model="lifecycle" aria-label="Filter lifecycle"><option value="ALL">All projections</option><option v-for="item in boardColumns" :key="item" :value="item">{{ item }}</option></select></label>
            <button class="tasks-action tasks-action--ghost" type="button" @click="search = ''; domain = 'ALL'; lifecycle = 'ALL'">Reset filters</button>
          </form>
        </AppCard>
        <AppCard title="Coverage" :meta="viewModel.coverage.vehiclePageHasMore ? 'CURSOR AVAILABLE' : 'PAGE BOUNDED'">
          <div class="coverage-facts"><div><span>Vehicle records read</span><strong>{{ connected ? viewModel.coverage.vehiclePageCount : '—' }}</strong></div><div><span>Operation list source</span><strong>CPDL activity</strong></div><div><span>Coordinates</span><strong>NOT AVAILABLE</strong></div></div>
          <p class="truth-note">The accepted backend exposes operation detail by ID, not a global operation list. This board never invents rows outside the CPDL page.</p>
        </AppCard>
      </aside>

      <main class="tasks-layout__main">
        <AppCard title="Operation board" :meta="connected ? 'DERIVED UI LIFECYCLE' : sourceLabel">
          <template #header><div class="app-card__header-inner"><h2 class="app-card__title">Operation board</h2><div class="task-tabs"><button v-for="tab in ['Board', 'Timeline', 'Calendar']" :key="tab" type="button" :class="{ 'is-active': activeView === tab }" @click="activeView = tab as 'Board' | 'Timeline' | 'Calendar'">{{ tab }}</button></div></div></template>
          <div v-if="isLoading" class="tasks-state">Loading CPDL operation activity…</div>
          <UnavailableState v-else-if="error || viewModel.sourceState === 'UNAVAILABLE' || viewModel.sourceState === 'ERROR'" />
          <EmptyState v-else-if="viewModel.sourceState === 'EMPTY'" title="No operation activity in the current CPDL page" description="No rows were returned. No task board records have been inferred." />
          <div v-else-if="activeView === 'Board'" class="workflow-board">
            <section v-for="column in boardColumns" :key="column" class="workflow-column"><header><span>{{ column }}</span><strong>{{ boardItems(column).length }}</strong></header><button v-for="item in boardItems(column)" :key="item.operationId" type="button" class="operation-card" :class="{ 'is-selected': selected?.operationId === item.operationId }" @click="select(item)"><span class="operation-card__domain">{{ item.domain }}</span><strong>{{ item.operationId }}</strong><small>{{ item.vehicleId }}</small><span class="operation-card__footer"><StatusBadge :label="item.rawStatus" :tone="tone(item.lifecycle)" /><span>{{ item.evidenceCount }} evidence</span></span></button><div v-if="boardItems(column).length === 0" class="column-empty">No observed operations</div></section>
          </div>
          <div v-else class="operation-stream"><div v-for="item in filteredItems" :key="item.operationId" class="stream-row" @click="select(item)"><time>{{ formatTime(item.timestamp) }}</time><div><strong>{{ item.operationId }}</strong><span>{{ item.domain }} · {{ item.vehicleId }}</span></div><StatusBadge :label="item.rawStatus" :tone="tone(item.lifecycle)" /><span class="stream-row__authority">{{ item.lifecycleAuthority }}</span></div><EmptyState v-if="filteredItems.length === 0" title="No matching operations" description="Adjust filters; the source remains CPDL activity." /></div>
        </AppCard>

        <AppCard title="Operation records" :meta="`${filteredItems.length} visible`">
          <div v-if="connected && filteredItems.length" class="records-table"><table><thead><tr><th>Operation ID</th><th>Domain</th><th>Target</th><th>Raw state</th><th>Projection</th><th>Observed</th></tr></thead><tbody><tr v-for="item in filteredItems" :key="item.operationId" :class="{ 'is-selected': selected?.operationId === item.operationId }" @click="select(item)"><td><RouterLink :to="operationRoute(item.operationId)">{{ item.operationId }}</RouterLink></td><td>{{ item.domain }}</td><td><RouterLink :to="vehicleRoute(item.vehicleId)">{{ item.vehicleId }}</RouterLink></td><td><StatusBadge :label="item.rawStatus" :tone="tone(item.lifecycle)" /></td><td><span class="projection">{{ item.lifecycle }} · DERIVED</span></td><td>{{ formatTime(item.timestamp) }}</td></tr></tbody></table></div>
          <EmptyState v-else-if="connected" title="No task records to display" description="The current backend page returned no operation activity." /><UnavailableState v-else />
        </AppCard>
      </main>

      <aside class="tasks-layout__selected"><AppCard title="Operation detail" :meta="selected ? 'SELECTED FROM CPDL ACTIVITY' : 'SELECT A RECORD'"><div v-if="selected" class="selected-operation"><div><span class="selected-operation__eyebrow">CANONICAL CORRELATION KEY</span><strong>{{ selected.operationId }}</strong><StatusBadge :label="selected.rawStatus" :tone="tone(selected.lifecycle)" /></div><dl><div><dt>Vehicle</dt><dd><RouterLink :to="vehicleRoute(selected.vehicleId)">{{ selected.vehicleId }}</RouterLink></dd></div><div><dt>Domain</dt><dd>{{ selected.domain }}</dd></div><div><dt>Lifecycle</dt><dd>{{ selected.lifecycle }} <small>DERIVED</small></dd></div><div><dt>Evidence count</dt><dd>{{ selected.evidenceCount }}</dd></div><div><dt>Authority</dt><dd>{{ selected.authority }}</dd></div><div><dt>Freshness</dt><dd>{{ selected.freshness }}</dd></div></dl><RouterLink class="tasks-action tasks-action--primary" :to="operationRoute(selected.operationId)">Open Operation360</RouterLink></div><div v-else class="selected-operation selected-operation--empty"><strong>Select an operation</strong><p>The detail route will load the canonical bundle by `operation_id`.</p></div></AppCard><div class="read-only-note"><StatusBadge label="READ_ONLY" tone="info" /><p>Task mutations are not enabled in M3. The page only reads CPDL activity and operation bundle facts.</p></div></aside>
    </div>
  </PageShell>
</template>

<style>
.tasks-kpis { grid-template-columns: repeat(6, minmax(0, 1fr)); }
.tasks-layout { display: grid; grid-template-columns: minmax(15rem, 17rem) minmax(0, 1fr) minmax(19rem, 22rem); gap: var(--space-4); align-items: start; }
.tasks-layout__rail, .tasks-layout__main, .tasks-layout__selected { display: grid; min-width: 0; gap: var(--space-4); }
.tasks-action { display: inline-flex; align-items: center; justify-content: center; min-height: 2.15rem; padding: 0 .75rem; color: #03131c; background: linear-gradient(135deg, var(--color-cyan), #36a8ff); border: 1px solid rgba(22, 216, 255, .62); border-radius: var(--radius-md); font-size: var(--text-meta); font-weight: var(--weight-semibold); cursor: pointer; }
.tasks-action:disabled { opacity: .5; cursor: wait; }.tasks-action--ghost { width: 100%; color: var(--color-text-muted); background: rgba(125,180,224,.05); border-color: var(--color-border); }.tasks-action--primary { width: 100%; margin-top: .4rem; }
.tasks-filters { display: grid; gap: .75rem; }.tasks-filters label { display: grid; gap: .3rem; color: var(--color-text-faint); font-family: var(--font-mono); font-size: .56rem; letter-spacing: .04em; text-transform: uppercase; }.tasks-filters input, .tasks-filters select { min-height: 2.3rem; padding: 0 .6rem; color: var(--color-text-secondary); background: rgba(3,12,23,.78); border: 1px solid var(--color-border); border-radius: var(--radius-sm); font-family: var(--font-ui); font-size: var(--text-meta); text-transform: none; }.tasks-filters input::placeholder { color: var(--color-text-faint); }
.coverage-facts { display: grid; gap: 0; }.coverage-facts div { display: flex; justify-content: space-between; gap: .5rem; padding: .55rem 0; border-bottom: 1px solid rgba(125,180,224,.09); }.coverage-facts span { color: var(--color-text-muted); font-size: var(--text-meta); }.coverage-facts strong { color: var(--color-text-secondary); font-family: var(--font-mono); font-size: .6rem; text-align: right; }.truth-note, .read-only-note { display: grid; gap: .4rem; margin: .8rem 0 0; color: var(--color-text-faint); font-size: var(--text-micro); line-height: 1.5; }.read-only-note { margin: 0; padding: .8rem; background: rgba(125,180,224,.04); border: 1px solid var(--color-border); border-radius: var(--radius-md); }.read-only-note p { margin: 0; }
.app-card__header-inner { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); width: 100%; }.task-tabs { display: flex; gap: .25rem; }.task-tabs button { padding: .35rem .52rem; color: var(--color-text-faint); background: transparent; border: 0; border-bottom: 1px solid transparent; font-size: var(--text-meta); cursor: pointer; }.task-tabs button.is-active { color: var(--color-cyan); border-bottom-color: var(--color-cyan); }
.workflow-board { display: grid; grid-template-columns: repeat(5, minmax(8rem, 1fr)); gap: .55rem; overflow-x: auto; }.workflow-column { min-height: 17rem; padding: .55rem; background: rgba(3,12,23,.46); border: 1px solid var(--color-border); border-radius: var(--radius-sm); }.workflow-column header { display: flex; justify-content: space-between; margin-bottom: .55rem; color: var(--color-text-muted); font-family: var(--font-mono); font-size: .56rem; letter-spacing: .04em; }.workflow-column header strong { color: var(--color-text-secondary); }.operation-card { display: grid; width: 100%; gap: .25rem; margin-bottom: .45rem; padding: .62rem; color: var(--color-text-secondary); text-align: left; background: linear-gradient(160deg, rgba(12,35,59,.86), rgba(3,12,23,.72)); border: 1px solid rgba(125,180,224,.16); border-radius: var(--radius-sm); cursor: pointer; }.operation-card:hover, .operation-card.is-selected { border-color: rgba(22,216,255,.72); box-shadow: 0 0 0 1px rgba(22,216,255,.18); }.operation-card__domain, .selected-operation__eyebrow { color: var(--color-cyan); font-family: var(--font-mono); font-size: .52rem; letter-spacing: .08em; }.operation-card strong { overflow: hidden; color: var(--color-text); font-family: var(--font-mono); font-size: .63rem; text-overflow: ellipsis; }.operation-card small { overflow: hidden; color: var(--color-text-faint); font-size: .6rem; text-overflow: ellipsis; }.operation-card__footer { display: flex; align-items: center; justify-content: space-between; gap: .4rem; margin-top: .2rem; color: var(--color-text-faint); font-size: .52rem; }.column-empty { min-height: 4rem; display: grid; place-items: center; color: var(--color-text-faint); font-size: .58rem; text-align: center; }.tasks-state { display: grid; min-height: 17rem; place-items: center; color: var(--color-text-muted); font-size: var(--text-meta); }
.operation-stream { display: grid; gap: .3rem; }.stream-row { display: grid; grid-template-columns: 7rem minmax(0,1fr) auto auto; align-items: center; gap: .8rem; padding: .65rem .3rem; border-bottom: 1px solid rgba(125,180,224,.1); cursor: pointer; }.stream-row:hover { background: rgba(22,216,255,.04); }.stream-row time, .stream-row__authority { color: var(--color-text-faint); font-family: var(--font-mono); font-size: .56rem; }.stream-row div { min-width: 0; }.stream-row strong, .stream-row span { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }.stream-row strong { color: var(--color-text-secondary); font-family: var(--font-mono); font-size: .65rem; }.stream-row div span { margin-top: .18rem; color: var(--color-text-faint); font-size: .58rem; }
.records-table { overflow-x: auto; }.records-table table { width: 100%; border-collapse: collapse; font-size: var(--text-meta); }.records-table th { color: var(--color-text-faint); font-family: var(--font-mono); font-size: .52rem; font-weight: var(--weight-medium); letter-spacing: .04em; text-align: left; text-transform: uppercase; }.records-table th, .records-table td { padding: .65rem .5rem; border-bottom: 1px solid rgba(125,180,224,.1); white-space: nowrap; }.records-table tbody tr { cursor: pointer; }.records-table tbody tr:hover, .records-table tbody tr.is-selected { background: rgba(22,216,255,.05); }.records-table td { color: var(--color-text-muted); }.records-table a { color: var(--color-cyan); font-family: var(--font-mono); font-size: .6rem; text-decoration: none; }.projection { color: var(--color-text-faint); font-family: var(--font-mono); font-size: .56rem; }
.selected-operation { display: grid; gap: .95rem; }.selected-operation > div:first-child { display: grid; gap: .38rem; }.selected-operation > div:first-child > strong { color: var(--color-text); font-family: var(--font-mono); font-size: var(--text-body); }.selected-operation dl { display: grid; gap: 0; margin: 0; }.selected-operation dl div { display: flex; justify-content: space-between; gap: .65rem; padding: .55rem 0; border-bottom: 1px solid rgba(125,180,224,.09); }.selected-operation dt { color: var(--color-text-muted); font-size: var(--text-meta); }.selected-operation dd { max-width: 11rem; margin: 0; overflow: hidden; color: var(--color-text-secondary); font-family: var(--font-mono); font-size: .58rem; text-align: right; text-overflow: ellipsis; white-space: nowrap; }.selected-operation dd a { color: var(--color-cyan); text-decoration: none; }.selected-operation dd small { color: var(--color-text-faint); font-size: .5rem; }.selected-operation--empty { min-height: 16rem; place-items: center; align-content: center; color: var(--color-text-muted); text-align: center; }.selected-operation--empty p { max-width: 15rem; margin: 0; color: var(--color-text-faint); font-size: var(--text-meta); }
@media (max-width: 1380px) { .tasks-kpis { grid-template-columns: repeat(3, minmax(0, 1fr)); }.tasks-layout { grid-template-columns: minmax(14rem, 16rem) minmax(0,1fr) minmax(17rem,19rem); } }
@media (max-width: 1080px) { .tasks-layout { grid-template-columns: minmax(13rem,16rem) minmax(0,1fr); }.tasks-layout__selected { grid-column: 1 / -1; grid-template-columns: minmax(0,1fr) minmax(0,1fr); } }
@media (max-width: 760px) { .tasks-kpis { grid-template-columns: repeat(2, minmax(0,1fr)); }.tasks-layout { grid-template-columns: 1fr; }.tasks-layout__selected { grid-column: auto; grid-template-columns: 1fr; }.workflow-board { grid-template-columns: repeat(5, 11rem); }.stream-row { grid-template-columns: 1fr auto; }.stream-row time { grid-column: 1 / 2; }.stream-row__authority { display: none; } }
</style>
