<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import DrawerShell from '@/components/common/DrawerShell.vue'
import FilterBar from '@/components/common/FilterBar.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import MapPanel from '@/components/common/MapPanel.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
</script>

<template>
  <PageShell title="Vehicles" subtitle="Which vehicle is in what state, and why — registration, binding, availability, and authority stay separate.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Registered" />
      <KpiCard label="Gateway bound" tone="teal" />
      <KpiCard label="Available" tone="success" />
      <KpiCard label="Effective authority" tone="purple" />
    </div>
    <div class="page-grid page-grid--workspace vehicles-layout">
      <AppCard title="Search / filter" meta="NO DATA">
        <FilterBar title="Fleet scope" search-placeholder="Search vehicle ID" />
      </AppCard>
      <div class="vehicles-layout__main">
        <MapPanel title="Fleet distribution" description="Regional distribution appears when authoritative vehicle data is bound." label="DISTRIBUTION PLACEHOLDER" />
        <AppCard title="Vehicle list" meta="EMPTY">
          <DataTableShell :columns="['Vehicle ID', 'Registration', 'Binding', 'Availability', 'Authority']" empty-title="No vehicles to display" empty-description="The V2 production adapter has not been connected to vehicle records." />
        </AppCard>
      </div>
      <DrawerShell title="Selected vehicle" description="Vehicle360 entry point · not bound in M0">
        <div class="detail-shell">
          <div class="detail-shell__hero"><span class="detail-shell__avatar"><span>—</span></span><div><strong>UNKNOWN</strong><small>vehicle_id</small></div></div>
          <div class="truth-stack"><TruthStateBadge kind="availability" state="UNKNOWN" /><TruthStateBadge kind="authority" state="UNKNOWN" /></div>
          <div class="side-list"><div class="side-list__item"><span class="side-list__label">Registration</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list__item"><span class="side-list__label">Gateway binding</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list__item"><span class="side-list__label">Current operation</span><span class="side-list__value">—</span></div></div>
          <button class="button button--secondary" type="button" disabled>Open Vehicle360</button>
        </div>
      </DrawerShell>
    </div>
  </PageShell>
</template>

<style>
.vehicles-layout__main { display: grid; gap: var(--space-4); min-width: 0; }
.detail-shell { display: grid; gap: var(--space-4); }
.detail-shell__hero { display: flex; align-items: center; gap: var(--space-3); }
.detail-shell__avatar { display: grid; width: 3.3rem; height: 3.3rem; place-items: center; color: var(--color-cyan); background: rgba(22, 216, 255, 0.08); border: 1px solid rgba(22, 216, 255, 0.25); border-radius: var(--radius-lg); font-family: var(--font-mono); font-size: 1.2rem; }
.detail-shell__hero strong, .detail-shell__hero small { display: block; }
.detail-shell__hero strong { color: var(--color-text); font-family: var(--font-mono); font-size: var(--text-body); }
.detail-shell__hero small { margin-top: 0.2rem; color: var(--color-text-faint); font-size: var(--text-micro); }
</style>

