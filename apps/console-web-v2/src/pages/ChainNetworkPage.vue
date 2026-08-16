<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import MapPanel from '@/components/common/MapPanel.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
</script>

<template>
  <PageShell title="Chain / Network" subtitle="Inspect network identity, consensus, contracts, peers, and recent activity without inventing chain facts before binding.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Block height" />
      <KpiCard label="Throughput" tone="cyan" />
      <KpiCard label="Validator nodes" tone="success" />
      <KpiCard label="Consensus state" tone="teal" />
    </div>

    <div class="page-grid chain-layout">
      <AppCard title="Chain identity" meta="UNKNOWN"><div class="identity-list"><div class="side-list__item"><span class="side-list__label">Network name</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Chain ID</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Consensus</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Finality</span><span class="side-list__value">—</span></div></div></AppCard>
      <MapPanel title="Global network topology" label="TOPOLOGY PLACEHOLDER" description="Validator, full-node, gateway, and peer topology will be bound after the network adapter is approved." />
      <AppCard title="Active alerts" meta="EMPTY"><EmptyState title="No chain alerts" description="No alert state is asserted in the M0 shell." /></AppCard>
      <AppCard title="Network health by region" meta="UNKNOWN"><DataTableShell :columns="['Region', 'Health', 'Latency', 'Peers']" empty-title="No regional health" empty-description="Regional health requires authoritative peer observations." /></AppCard>
      <AppCard title="Consensus state" meta="UNKNOWN"><div class="consensus-summary"><span>—</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list"><div class="side-list__item"><span class="side-list__label">Height</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Validators</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Last finalized</span><span class="side-list__value">—</span></div></div></AppCard>
      <AppCard title="Peer latency" meta="EMPTY"><DataTableShell :columns="['Peer ID', 'Region', 'Latency', 'Status']" empty-title="No peer observations" empty-description="Peer latency is not available until network telemetry is bound." /></AppCard>
      <AppCard title="Block production" meta="NOT_AVAILABLE"><div class="chain-placeholder"><span>—</span><small>NOT AVAILABLE</small></div></AppCard>
      <AppCard title="Transaction throughput" meta="NOT_AVAILABLE"><div class="chain-placeholder"><span>—</span><small>NOT AVAILABLE</small></div></AppCard>
      <AppCard title="Average confirmation time" meta="NOT_AVAILABLE"><div class="chain-placeholder"><span>—</span><small>NOT AVAILABLE</small></div></AppCard>
      <AppCard title="Active contracts" meta="UNKNOWN"><EmptyState title="No contract status" description="Contract health is not inferred from the absence of a registry binding." /></AppCard>
      <AppCard title="Contract registry / status" meta="EMPTY"><DataTableShell :columns="['Contract', 'Type', 'Version', 'Health']" empty-title="No contracts" empty-description="Contract registry data is not available in M0." /></AppCard>
      <AppCard title="Recent blocks" meta="EMPTY"><DataTableShell :columns="['Height', 'Proposer', 'Time', 'Transactions']" empty-title="No recent blocks" empty-description="Block records are not fabricated." /></AppCard>
      <AppCard title="Recent transactions" meta="EMPTY"><DataTableShell :columns="['Transaction', 'From / To', 'Type', 'Status']" empty-title="No recent transactions" empty-description="Transaction records are not available." /></AppCard>
    </div>
  </PageShell>
</template>

<style>
.chain-layout { grid-template-columns: minmax(13rem, 18rem) minmax(0, 1fr) minmax(15rem, 20rem); }
.chain-layout > :nth-child(2) { grid-column: 2; grid-row: 1 / span 2; }
.identity-list { display: grid; gap: 0.15rem; }
.consensus-summary { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-4) 0; }
.consensus-summary > span, .chain-placeholder span { color: var(--color-text); font-family: var(--font-mono); font-size: 2.1rem; }
.chain-placeholder { display: grid; min-height: 5rem; place-content: center; justify-items: center; gap: var(--space-2); background: rgba(4, 13, 24, 0.38); border-radius: var(--radius-md); }
.chain-placeholder small { color: var(--color-text-faint); font-size: var(--text-micro); }
@media (max-width: 1180px) { .chain-layout { grid-template-columns: minmax(12rem, 16rem) minmax(0, 1fr); } .chain-layout > :nth-child(2) { grid-column: 2; grid-row: 1 / span 2; } .chain-layout > :nth-child(3) { grid-column: 1 / -1; } }
@media (max-width: 820px) { .chain-layout { grid-template-columns: 1fr; } .chain-layout > :nth-child(2), .chain-layout > :nth-child(3) { grid-column: auto; grid-row: auto; } }
</style>
