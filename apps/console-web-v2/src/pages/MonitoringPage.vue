<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import ChartPanel from '@/components/common/ChartPanel.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import MapPanel from '@/components/common/MapPanel.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
</script>

<template>
  <PageShell title="Monitoring" subtitle="Real-time observability across the AegisDrive ecosystem, with every live signal clearly marked until ingestion is bound.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Live streams" />
      <KpiCard label="Healthy services" tone="success" />
      <KpiCard label="Critical alerts" tone="danger" />
      <KpiCard label="Availability" tone="teal" />
    </div>

    <div class="page-grid monitoring-layout">
      <div class="monitoring-layout__wide"><ChartPanel title="Live telemetry overview" metric="NOT AVAILABLE" description="Telemetry series will appear after an authoritative stream is connected." /></div>
      <div class="monitoring-layout__wide"><MapPanel title="Network topology" label="TOPOLOGY PLACEHOLDER" description="Topology nodes and edges are intentionally not simulated in M0." /></div>
      <AppCard title="Active telemetry zones" meta="UNKNOWN"><EmptyState title="No telemetry zones" description="Regional traffic is not available without a telemetry binding." /></AppCard>
      <AppCard title="Service health" meta="NOT_AVAILABLE"><DataTableShell :columns="['Service', 'Status', 'Instances', 'Latency']" empty-title="No service health records" empty-description="Service health is waiting for a backend observability adapter." /></AppCard>
      <ChartPanel title="API response times" metric="—" description="Latency distribution is not available in the M0 shell." />
      <AppCard title="Gateway & vehicle heartbeat" meta="UNKNOWN"><div class="heartbeat-summary"><div class="overview-ring"><span>—</span><small>heartbeat</small></div><div class="side-list"><div class="side-list__item"><span class="side-list__label">Online</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list__item"><span class="side-list__label">Recent transitions</span><span class="side-list__value">—</span></div></div></div></AppCard>
      <AppCard v-for="metric in ['CPU utilization', 'Memory utilization', 'Queue depth', 'Disk I/O', 'CAN throughput', 'Error rate']" :key="metric" :title="metric" meta="M0 SHELL"><div class="mini-sparkline"><span>—</span><small>NOT AVAILABLE</small></div></AppCard>
      <AppCard title="Live log stream" meta="EMPTY"><EmptyState title="No live log events" description="Log records are not fabricated for the M0 visual baseline." /></AppCard>
      <AppCard title="Uptime by region" meta="UNKNOWN"><EmptyState title="Regional uptime unavailable" description="Uptime requires an authoritative monitoring source." /></AppCard>
      <AppCard title="System dependencies" meta="UNKNOWN"><DataTableShell :columns="['Dependency', 'Status', 'Latency']" empty-title="No dependencies" empty-description="Dependency health will be populated by the monitoring adapter." /></AppCard>
    </div>
  </PageShell>
</template>

<style>
.monitoring-layout { grid-template-columns: repeat(12, minmax(0, 1fr)); }
.monitoring-layout > * { grid-column: span 4; }
.monitoring-layout__wide { grid-column: span 6 !important; }
.monitoring-layout .app-card { min-width: 0; }
.heartbeat-summary { display: grid; grid-template-columns: 7.4rem 1fr; align-items: center; gap: var(--space-4); }
.mini-sparkline { display: grid; min-height: 4rem; align-content: center; gap: var(--space-2); background: linear-gradient(165deg, transparent 35%, rgba(22, 216, 255, 0.14) 36%, transparent 38%), rgba(4, 13, 24, 0.38); border-radius: var(--radius-md); padding: var(--space-3); }
.mini-sparkline span { color: var(--color-text); font-family: var(--font-mono); font-size: 1.3rem; }
.mini-sparkline small { color: var(--color-text-faint); font-size: var(--text-micro); }
@media (max-width: 1180px) { .monitoring-layout > *, .monitoring-layout__wide { grid-column: span 6 !important; } }
@media (max-width: 820px) { .monitoring-layout { grid-template-columns: 1fr; } .monitoring-layout > *, .monitoring-layout__wide { grid-column: auto !important; } .heartbeat-summary { grid-template-columns: 1fr; } }
</style>
