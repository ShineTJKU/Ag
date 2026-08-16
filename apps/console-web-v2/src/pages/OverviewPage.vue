<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import GlobePanel from '@/components/common/GlobePanel.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import SectionHeader from '@/components/common/SectionHeader.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
</script>

<template>
  <PageShell title="Overview" subtitle="The platform, as it is now — with truth states kept visible while backend bindings come online.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Fleet state" />
      <KpiCard label="Gateway state" tone="teal" />
      <KpiCard label="Security queue" tone="danger" />
      <KpiCard label="Evidence integrity" tone="purple" />
    </div>

    <div class="page-grid page-grid--overview overview-layout">
      <div class="overview-layout__left">
        <AppCard title="Fleet status" meta="UNKNOWN">
          <div class="overview-ring"><span>—</span><small>fleet binding</small></div>
          <div class="side-list">
            <div class="side-list__item"><span class="side-list__label">Available</span><TruthStateBadge kind="availability" state="UNKNOWN" /></div>
            <div class="side-list__item"><span class="side-list__label">Freshness</span><TruthStateBadge kind="freshness" state="UNKNOWN" /></div>
          </div>
        </AppCard>
        <AppCard title="Regional / server health" meta="NOT_AVAILABLE">
          <div class="overview-unknown-list">
            <div v-for="item in ['Region status', 'Server status', 'Gateway latency']" :key="item" class="overview-unknown-list__item"><span>{{ item }}</span><StatusBadge label="UNKNOWN" tone="unknown" /></div>
          </div>
        </AppCard>
      </div>

      <div class="overview-layout__center"><GlobePanel /></div>

      <div class="overview-layout__right">
        <AppCard title="Security summary" meta="NO ACTIVE BINDING">
          <div class="overview-alert-empty"><StatusBadge label="UNKNOWN" tone="unknown" /><p>Incidents and response state are not connected in M0.</p></div>
        </AppCard>
        <AppCard title="Evidence summary" meta="NOT_AVAILABLE">
          <div class="overview-evidence-meter"><span>—</span><small>integrity rate</small></div>
          <div class="side-list__item"><span class="side-list__label">Anchor state</span><StatusBadge label="UNKNOWN" tone="unknown" /></div>
        </AppCard>
      </div>

      <div class="overview-layout__bottom">
        <AppCard title="Chain / network health" meta="M0 STRUCTURE">
          <SectionHeader title="Trusted infrastructure" meta="No chain facts loaded" />
          <div class="chain-strip">
            <div v-for="item in ['Chain identity', 'Consensus', 'Contracts', 'Anchor activity']" :key="item" class="chain-strip__item"><span>{{ item }}</span><strong>—</strong><small>UNKNOWN</small></div>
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
.overview-alert-empty p { margin: 0; color: var(--color-text-muted); font-size: var(--text-meta); }
.chain-strip { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--space-3); }
.chain-strip__item { display: grid; gap: 0.35rem; min-height: 5.2rem; padding: var(--space-3); background: rgba(4, 13, 24, 0.46); border: 1px solid var(--color-border); border-radius: var(--radius-md); }
.chain-strip__item span { color: var(--color-text-muted); font-size: var(--text-meta); }
.chain-strip__item strong { color: var(--color-text); font-family: var(--font-mono); font-size: 1.15rem; font-weight: var(--weight-medium); }
.chain-strip__item small { color: var(--color-text-faint); font-family: var(--font-mono); font-size: var(--text-micro); }
@media (max-width: 1180px) { .overview-layout__left, .overview-layout__right { grid-column: span 3; } .overview-layout__center { grid-column: span 6; } }
@media (max-width: 820px) { .overview-layout__left, .overview-layout__right, .overview-layout__center { grid-column: 1 / -1; } .chain-strip { grid-template-columns: repeat(2, 1fr); } }
</style>

