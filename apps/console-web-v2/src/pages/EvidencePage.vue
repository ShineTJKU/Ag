<script setup lang="ts">
import AppCard from '@/components/common/AppCard.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import DrawerShell from '@/components/common/DrawerShell.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
</script>

<template>
  <PageShell title="Evidence" subtitle="End-to-end proof management with integrity, traceability, and chain-of-custody kept explicit at every stage.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Evidence records" />
      <KpiCard label="Verified" tone="success" />
      <KpiCard label="Pending anchor" tone="warning" />
      <KpiCard label="Integrity rate" tone="teal" />
    </div>

    <div class="page-grid evidence-layout">
      <AppCard title="Evidence lifecycle" meta="DESIGN STRUCTURE ONLY" class="evidence-layout__wide">
        <div class="flow-line">
          <div v-for="(step, index) in ['EVENT', 'BATCH', 'MERKLE ROOT', 'ON-CHAIN ANCHOR', 'SETTLEMENT']" :key="step" class="flow-line__step"><span class="flow-line__node">{{ index + 1 }}</span><strong>{{ step }}</strong><small>UNKNOWN</small></div>
        </div>
        <div class="surface-note"><strong>Chain of custody</strong><span>Stage transitions are rendered as structure only; no record is claimed as verified, anchored, or settled.</span></div>
      </AppCard>

      <AppCard title="Integrity summary" meta="UNKNOWN"><div class="evidence-meter"><span>—</span><small>integrity</small></div><div class="side-list"><div class="side-list__item"><span class="side-list__label">Availability</span><TruthStateBadge kind="availability" state="UNKNOWN" /></div><div class="side-list__item"><span class="side-list__label">Freshness</span><TruthStateBadge kind="freshness" state="UNKNOWN" /></div></div></AppCard>
      <AppCard title="Evidence records" meta="EMPTY" class="evidence-layout__main"><div class="evidence-toolbar"><span class="section-header__meta">Query surface</span><StatusBadge label="NO DATA" tone="unknown" /></div><DataTableShell :columns="['Timestamp', 'Event type', 'Source', 'Operation ID', 'Anchor state']" empty-title="No evidence records" empty-description="Evidence rows appear only after the authoritative evidence adapter is connected." /></AppCard>
      <AppCard title="Batch detail" meta="NOT_AVAILABLE"><EmptyState title="No batch selected" description="Batch composition and Merkle roots are not available in M0." /></AppCard>
      <AppCard title="Anchor transaction" meta="NOT_AVAILABLE"><EmptyState title="No anchor transaction" description="Do not infer block height, transaction hash, or confirmations before binding." /></AppCard>
      <AppCard title="Merkle proof viewer" meta="DESIGN STRUCTURE ONLY" class="evidence-layout__wide"><div class="proof-path"><span v-for="level in ['L0', 'L1', 'L2', 'L3', 'L4', 'Root']" :key="level" class="proof-path__node">{{ level }}<small>UNKNOWN</small></span></div><div class="surface-note"><strong>Proof state</strong><span>Cryptographic verification is not available without a real record and proof payload.</span></div></AppCard>
      <DrawerShell title="Selected evidence" description="Evidence detail and custody links are unavailable until binding."><EmptyState title="No evidence selected" description="Select a real record after the evidence source is connected." /><div class="side-list"><div class="side-list__item"><span class="side-list__label">Record hash</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Integrity</span><StatusBadge label="UNKNOWN" tone="unknown" /></div><div class="side-list__item"><span class="side-list__label">Linked incident</span><span class="side-list__value">—</span></div></div></DrawerShell>
    </div>
  </PageShell>
</template>

<style>
.evidence-layout { grid-template-columns: minmax(0, 1fr) minmax(14rem, 19rem); }
.evidence-layout__wide { grid-column: 1 / -1; }
.evidence-layout__main { grid-column: 1 / 2; }
.evidence-toolbar { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); margin-bottom: var(--space-3); }
.evidence-layout .surface-note { margin-top: var(--space-4); }
.evidence-meter { display: grid; width: 7.4rem; height: 7.4rem; margin: 0 auto var(--space-4); place-content: center; justify-items: center; border: 0.45rem solid rgba(125, 180, 224, 0.12); border-top-color: rgba(22, 216, 255, 0.45); border-right-color: rgba(167, 139, 250, 0.36); border-radius: 50%; }
.evidence-meter span { color: var(--color-text); font-family: var(--font-mono); font-size: 1.65rem; }
.evidence-meter small { color: var(--color-text-faint); font-size: var(--text-micro); text-transform: uppercase; }
.proof-path { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); overflow-x: auto; padding-bottom: var(--space-2); }
.proof-path__node { display: grid; min-width: 3rem; min-height: 3rem; place-items: center; color: var(--color-cyan); background: rgba(22, 216, 255, 0.06); border: 1px solid rgba(22, 216, 255, 0.25); border-radius: var(--radius-md); font-family: var(--font-mono); font-size: var(--text-micro); }
.proof-path__node small { color: var(--color-text-faint); font-family: var(--font-ui); }
@media (max-width: 820px) { .evidence-layout { grid-template-columns: 1fr; } .evidence-layout__main { grid-column: auto; } }
</style>
