<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AppCard from '@/components/common/AppCard.vue'
import GlobePanel from '@/components/common/GlobePanel.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import SectionHeader from '@/components/common/SectionHeader.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
import { useOverviewViewModel } from '@/composables/useOverviewViewModel'
import { contextRoute } from '@/router/context'
import type { OverviewMetric } from '@/view-models/overview'

const { viewModel, isLoading } = useOverviewViewModel()

const sourceLabel = computed(() => isLoading.value ? 'LOADING' : viewModel.value.sourceState)
const sourceTone = computed(() => viewModel.value.sourceState === 'CONNECTED' ? 'success' : viewModel.value.sourceState === 'UNAVAILABLE' ? 'danger' : 'unknown')

function displayMetric(metric: OverviewMetric) {
  return metric.value === null ? '—' : metric.value
}

function metricContext(metric: OverviewMetric) {
  return metric.value === null ? metric.context : metric.truth.origin.replace(/_/g, ' ')
}
</script>

<template>
  <PageShell title="Overview" subtitle="Global operating context with geographic truth, backend-bound layers, and explicit unavailable states.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard :label="viewModel.metrics.vehicles.label" :value="displayMetric(viewModel.metrics.vehicles)" :context="metricContext(viewModel.metrics.vehicles)" :state="viewModel.metrics.vehicles.truth.availability" />
      <KpiCard :label="viewModel.metrics.gateways.label" :value="displayMetric(viewModel.metrics.gateways)" :context="metricContext(viewModel.metrics.gateways)" tone="teal" :state="viewModel.metrics.gateways.truth.availability" />
      <KpiCard :label="viewModel.metrics.security.label" :value="displayMetric(viewModel.metrics.security)" :context="metricContext(viewModel.metrics.security)" tone="danger" :state="viewModel.metrics.security.truth.availability" />
      <KpiCard :label="viewModel.metrics.evidence.label" :value="displayMetric(viewModel.metrics.evidence)" :context="metricContext(viewModel.metrics.evidence)" tone="purple" :state="viewModel.metrics.evidence.truth.availability" />
    </div>

    <div class="page-grid page-grid--overview overview-layout">
      <div class="overview-layout__left">
        <AppCard title="Fleet status" :meta="viewModel.metrics.vehicles.truth.availability">
          <div class="overview-ring"><span>{{ displayMetric(viewModel.metrics.vehicles) }}</span><small>vehicle binding</small></div>
          <div class="side-list">
            <div class="side-list__item"><span class="side-list__label">Available</span><TruthStateBadge kind="availability" :state="viewModel.metrics.vehicles.truth.availability" /></div>
            <div class="side-list__item"><span class="side-list__label">Freshness</span><TruthStateBadge kind="freshness" :state="viewModel.metrics.vehicles.truth.freshness" /></div>
          </div>
          <RouterLink class="overview-link" :to="contextRoute('/vehicles')">Open vehicles →</RouterLink>
        </AppCard>
        <AppCard title="Regional / server health" :meta="sourceLabel">
          <div class="overview-unknown-list">
            <div v-for="item in ['Region status', 'Server status', 'Gateway latency']" :key="item" class="overview-unknown-list__item"><span>{{ item }}</span><StatusBadge :label="sourceLabel" :tone="sourceTone" /></div>
          </div>
          <RouterLink class="overview-link" :to="contextRoute('/monitoring')">Open monitoring →</RouterLink>
        </AppCard>
      </div>

      <div class="overview-layout__center"><GlobePanel :nodes="viewModel.nodes" /></div>

      <div class="overview-layout__right">
        <AppCard title="Security summary" :meta="viewModel.metrics.security.truth.availability">
          <div class="overview-alert-empty"><StatusBadge :label="viewModel.metrics.security.truth.availability" :tone="sourceTone" /><p>Incident volume and response state are shown only when the security binding returns supported fields.</p></div>
          <RouterLink class="overview-link" :to="contextRoute('/security')">Open security operations →</RouterLink>
        </AppCard>
        <AppCard title="Evidence summary" :meta="viewModel.metrics.evidence.truth.availability">
          <div class="overview-evidence-meter"><span>{{ displayMetric(viewModel.metrics.evidence) }}</span><small>integrity rate</small></div>
          <div class="side-list__item"><span class="side-list__label">Anchor state</span><StatusBadge :label="viewModel.metrics.evidence.truth.availability" :tone="sourceTone" /></div>
          <RouterLink class="overview-link" :to="contextRoute('/evidence')">Open evidence →</RouterLink>
        </AppCard>
      </div>

      <div class="overview-layout__bottom">
        <AppCard title="Chain / network health" :meta="sourceLabel">
          <SectionHeader title="Trusted infrastructure" meta="Geography is static; chain facts remain backend-bound" />
          <div class="chain-strip">
            <div v-for="item in [{ label: 'Chain identity', route: '/chain' }, { label: 'Consensus', route: '/chain' }, { label: 'Contracts', route: '/chain' }, { label: 'Anchor activity', route: '/evidence' }]" :key="item.label" class="chain-strip__item"><span>{{ item.label }}</span><strong>—</strong><small>{{ sourceLabel }}</small><RouterLink :to="contextRoute(item.route)">Inspect →</RouterLink></div>
          </div>
        </AppCard>
      </div>
    </div>
  </PageShell>
</template>

<style>
.overview-layout__left, .overview-layout__right { display: grid; grid-column: span 2; gap: var(--space-4); align-content: start; }
.overview-layout__center { grid-column: span 8; min-width: 0; }
.overview-layout__bottom { grid-column: 1 / -1; }
.overview-ring, .overview-evidence-meter { display: grid; width: 7.4rem; height: 7.4rem; margin: 0 auto var(--space-4); place-content: center; justify-items: center; border: 0.45rem solid rgba(125, 180, 224, 0.12); border-top-color: rgba(22, 216, 255, 0.45); border-right-color: rgba(45, 140, 255, 0.36); border-radius: 50%; }
.overview-ring span, .overview-evidence-meter span { color: var(--color-text); font-family: var(--font-mono); font-size: 1.65rem; }
.overview-ring small, .overview-evidence-meter small { color: var(--color-text-faint); font-size: var(--text-micro); text-transform: uppercase; }
.overview-unknown-list { display: grid; gap: 0.1rem; }
.overview-unknown-list__item { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); padding: 0.7rem 0; border-bottom: 1px solid rgba(125, 180, 224, 0.1); color: var(--color-text-muted); font-size: var(--text-meta); }
.overview-unknown-list__item:last-child { border-bottom: 0; }
.overview-alert-empty { display: grid; justify-items: start; gap: var(--space-3); min-height: 7.6rem; align-content: center; }
.overview-alert-empty p { margin: 0; color: var(--color-text-muted); font-size: var(--text-meta); line-height: 1.45; }
.overview-link { display: inline-block; margin-top: var(--space-3); color: var(--color-cyan); font-family: var(--font-mono); font-size: var(--text-micro); text-decoration: none; }
.overview-link:hover { text-decoration: underline; }
.chain-strip { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--space-3); }
.chain-strip__item { display: grid; gap: 0.35rem; min-height: 5.2rem; padding: var(--space-3); background: rgba(4, 13, 24, 0.46); border: 1px solid var(--color-border); border-radius: var(--radius-md); }
.chain-strip__item span { color: var(--color-text-muted); font-size: var(--text-meta); }
.chain-strip__item strong { color: var(--color-text); font-family: var(--font-mono); font-size: 1.15rem; font-weight: var(--weight-medium); }
.chain-strip__item small { color: var(--color-text-faint); font-family: var(--font-mono); font-size: var(--text-micro); }
.chain-strip__item a { color: var(--color-cyan); font-family: var(--font-mono); font-size: var(--text-micro); text-decoration: none; }
@media (max-width: 1180px) { .overview-layout__left, .overview-layout__right { grid-column: span 3; } .overview-layout__center { grid-column: span 6; } }
@media (max-width: 820px) { .overview-layout__left, .overview-layout__right, .overview-layout__center { grid-column: 1 / -1; } .chain-strip { grid-template-columns: repeat(2, 1fr); } }
</style>
