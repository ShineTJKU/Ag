<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import Button from '@/components/common/Button.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import DrawerShell from '@/components/common/DrawerShell.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import MapPanel from '@/components/common/MapPanel.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import UnavailableState from '@/components/common/UnavailableState.vue'
</script>

<template>
  <PageShell title="Security Operations" subtitle="Turn incidents into bounded response work while keeping severity, asset impact, and evidence linkage explicit.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Open incidents" tone="danger" />
      <KpiCard label="High severity" tone="warning" />
      <KpiCard label="Contained" tone="success" />
      <KpiCard label="Investigation state" tone="purple" />
    </div>

    <div class="page-grid page-grid--workspace security-layout">
      <AppCard title="Incident queue" meta="EMPTY"><DataTableShell :columns="['Severity', 'Incident', 'Assets', 'Freshness']" empty-title="No incidents to display" empty-description="M0 does not invent incident records, severity counts, or timestamps." /></AppCard>
      <div class="security-layout__main">
        <MapPanel title="Global threat map" label="THREAT PLACEHOLDER" description="Threat paths, regions, and nodes are unavailable until the security event source is bound." />
        <div class="page-grid page-grid--two">
          <AppCard title="Asset risk posture" meta="UNKNOWN"><EmptyState title="Risk posture unavailable" description="Risk classification requires authoritative asset and incident data." /></AppCard>
          <AppCard title="Intrusion detections" meta="UNKNOWN"><EmptyState title="No detection signal" description="Detection categories are not simulated in M0." /></AppCard>
          <AppCard title="Credential anomalies" meta="UNKNOWN"><EmptyState title="No anomaly signal" description="Credential anomaly records are waiting for a security adapter." /></AppCard>
          <AppCard title="Firmware integrity" meta="UNKNOWN"><div class="security-score"><span>—</span><StatusBadge label="UNKNOWN" tone="unknown" /></div></AppCard>
        </div>
        <AppCard title="Evidence linkage" meta="NOT_AVAILABLE"><DataTableShell :columns="['Evidence', 'Incident', 'Integrity', 'Authority']" empty-title="No linked evidence" empty-description="Security evidence linkage will be resolved after the evidence contract is bound." /></AppCard>
      </div>
      <DrawerShell title="Case details" description="Response actions are capability shells until incident APIs are available.">
        <UnavailableState />
        <div class="side-list"><div class="side-list__item"><span class="side-list__label">Case ID</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Severity</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list__item"><span class="side-list__label">Containment</span><StatusBadge label="UNKNOWN" tone="unknown" /></div></div>
        <div class="response-actions"><span class="section-header__meta">Response actions</span><div class="response-actions__buttons"><Button variant="secondary" size="sm" disabled>Isolate asset</Button><Button variant="danger" size="sm" disabled>Block indicator</Button><Button variant="ghost" size="sm" disabled>Collect evidence</Button></div></div>
      </DrawerShell>
    </div>
  </PageShell>
</template>

<style>
.security-layout__main { display: grid; gap: var(--space-4); min-width: 0; }
.security-score { display: grid; justify-items: center; gap: var(--space-3); padding: var(--space-4) 0; }
.security-score > span { color: var(--color-text); font-family: var(--font-mono); font-size: 2.8rem; }
.response-actions { display: grid; gap: var(--space-3); margin-top: var(--space-4); padding-top: var(--space-4); border-top: var(--border-thin) solid var(--color-border); }
.response-actions__buttons { display: flex; flex-wrap: wrap; gap: var(--space-2); }
</style>
