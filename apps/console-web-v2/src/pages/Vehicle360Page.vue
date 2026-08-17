<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AppCard from '@/components/common/AppCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ErrorState from '@/components/common/ErrorState.vue'
import SimulationBadge from '@/components/common/SimulationBadge.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import TruthStateBadge from '@/components/common/TruthStateBadge.vue'
import VehicleStateStrip from '@/components/vehicle/VehicleStateStrip.vue'
import PageShell from '@/components/common/PageShell.vue'
import Tabs from '@/components/common/Tabs.vue'
import { useVehicle360ViewModel } from '@/composables/useVehicle360ViewModel'
import { contextRoute } from '@/router/context'

const route = useRoute()
const router = useRouter()
const vehicleId = computed(() => String(route.params.vehicleId ?? ''))
const { viewModel, isLoading, error, reload } = useVehicle360ViewModel(vehicleId)
const tabs = ['Overview', 'Identity & Key', 'Authorization / Digital Key', 'OTA', 'V2X', 'Reputation', 'Evidence', 'Activity']
const activeTab = ref(String(route.query.tab ?? 'Overview'))

watch(() => route.query.tab, (tab) => { if (typeof tab === 'string' && tabs.includes(tab)) activeTab.value = tab })
function selectTab(tab: string) { activeTab.value = tab; void router.replace({ query: { ...route.query, tab } }) }
function display(value: string | number | null | undefined) { return value === null || value === undefined || value === '' ? 'NOT_AVAILABLE' : value }
function formatTime(value: string | null) { return value ? new Date(value).toLocaleString() : 'NOT_AVAILABLE' }
function stateTone(value: string) { return value === 'ALLOW' || value === 'REGISTERED' || value === 'BOUND' || value === 'AVAILABLE' || value === 'VALID' ? 'success' : value === 'DENY' || value === 'BLOCKED' || value === 'UNAVAILABLE' ? 'danger' : value === 'STALE' || value === 'PENDING' ? 'warning' : 'unknown' }
</script>

<template>
  <PageShell title="Vehicle360" subtitle="One vehicle workspace for identity, authorization, operations, evidence, and activity.">
    <template #actions><RouterLink class="vehicle360-back" :to="contextRoute('/vehicles')">← Back to Vehicles</RouterLink><button class="vehicle360-refresh" type="button" :disabled="isLoading" @click="reload">Refresh</button></template>

    <div class="vehicle360-header app-card">
      <div class="vehicle360-header__top">
        <div class="vehicle360-header__identity"><span class="vehicle360-header__mark">V</span><div><span class="vehicle360-header__eyebrow">CANONICAL VEHICLE ID</span><h1>{{ display(viewModel.vehicleId) }}</h1><p>{{ display(viewModel.identity.model) }} · {{ display(viewModel.identity.owner) }}</p></div></div>
        <div class="vehicle360-header__meta"><span class="vehicle360-header__freshness">{{ isLoading ? 'LOADING' : viewModel.provenance.freshness }}</span><span class="vehicle360-header__source">{{ viewModel.provenance.authority }} · {{ viewModel.provenance.origin }}</span></div>
      </div>
      <VehicleStateStrip :truth="viewModel.truth" />
      <div class="vehicle360-header__facts"><span>VIN / identity <strong>{{ display(viewModel.identity.vin) }}</strong></span><span>Gateway <strong>{{ display(viewModel.gatewayId) }}</strong></span><span>Region / location <strong>NOT_AVAILABLE</strong></span><span>Authority source <strong>{{ viewModel.authority.provenance }}</strong></span></div>
    </div>

    <div v-if="error === 'NOT_FOUND'" class="vehicle360-banner vehicle360-banner--danger"><strong>NOT_FOUND</strong><span>Vehicle {{ vehicleId }} is not present in the authoritative CPDL registry.</span></div>
    <div v-else-if="error === 'PERMISSION_DENIED'" class="vehicle360-banner vehicle360-banner--danger"><strong>PERMISSION_DENIED</strong><span>Your current session cannot inspect this vehicle.</span></div>
    <div v-else-if="error === 'UNAVAILABLE'" class="vehicle360-banner vehicle360-banner--warning"><strong>UNAVAILABLE</strong><span>CPDL vehicle detail is unavailable. No success state is inferred.</span></div>
    <ErrorState v-else-if="error === 'ERROR'" />

    <section class="vehicle360-tabs" aria-label="Vehicle360 sections"><Tabs :tabs="tabs" :model-value="activeTab" @update:model-value="selectTab" /></section>

    <div class="vehicle360-workspace">
      <main class="vehicle360-main">
        <template v-if="activeTab === 'Overview'">
          <div class="vehicle360-grid vehicle360-grid--overview">
            <AppCard title="Identity & runtime" meta="CANONICAL STATES"><dl class="fact-list"><div><dt>Registration</dt><dd><StatusBadge :label="viewModel.truth.registration" :tone="stateTone(viewModel.truth.registration)" /></dd></div><div><dt>Gateway binding</dt><dd><StatusBadge :label="viewModel.truth.binding" :tone="stateTone(viewModel.truth.binding)" /></dd></div><div><dt>Availability</dt><dd><TruthStateBadge kind="availability" :state="viewModel.truth.availability" /></dd></div><div><dt>Freshness</dt><dd><TruthStateBadge kind="freshness" :state="viewModel.truth.freshness" /></dd></div></dl></AppCard>
            <AppCard title="Authority & operations" meta="SEPARATE FACTS"><dl class="fact-list"><div><dt>Effective authority</dt><dd><StatusBadge :label="viewModel.authority.effective" :tone="stateTone(viewModel.authority.effective)" /></dd></div><div><dt>KERI control</dt><dd><StatusBadge :label="viewModel.authority.keriControl" :tone="stateTone(viewModel.authority.keriControl)" /></dd></div><div><dt>Operations</dt><dd>{{ display(viewModel.operationsCount) }}</dd></div><div><dt>Evidence count</dt><dd>{{ display(viewModel.evidence.count) }}</dd></div></dl><div class="truth-callout">KERI/control validity does not automatically grant business authorization.</div></AppCard>
          </div>
          <AppCard title="Vehicle context" meta="NO SYNTHETIC SCORE"><div class="context-grid"><div><span>Location</span><strong>NOT_AVAILABLE</strong><small>No GPS, country, or region aggregate in CPDL</small></div><div><span>Reputation</span><strong>NOT_AVAILABLE</strong><small>No accepted reputation contract</small></div><div><span>Current operation</span><strong>{{ viewModel.activity[0]?.operationId || 'NOT_AVAILABLE' }}</strong><small>operation_id mainline</small></div></div></AppCard>
        </template>

        <template v-else-if="activeTab === 'Identity & Key'"><AppCard title="Identity & key" meta="CPDL IDENTITY PROJECTION"><div class="identity-grid"><div class="identity-hero"><span class="identity-hero__mark">ID</span><div><strong>{{ display(viewModel.vehicleId) }}</strong><small>{{ display(viewModel.identity.source) }}</small></div></div><dl class="fact-list"><div><dt>VIN</dt><dd>{{ display(viewModel.identity.vin) }}</dd></div><div><dt>AID</dt><dd>{{ display(viewModel.identity.aid) }}</dd></div><div><dt>Control state</dt><dd><StatusBadge :label="viewModel.identity.controlState" :tone="stateTone(viewModel.identity.controlState)" /></dd></div><div><dt>Sequence</dt><dd>{{ display(viewModel.identity.sequence) }}</dd></div><div><dt>Event digest</dt><dd class="mono-value">{{ display(viewModel.identity.eventDigest) }}</dd></div><div><dt>Identity freshness</dt><dd><TruthStateBadge kind="freshness" :state="viewModel.identity.freshness" /></dd></div></dl></div><div class="truth-callout">Identity is a separate projection. KERI_VALID is not Effective Authority.</div></AppCard></template>

        <template v-else-if="activeTab === 'Authorization / Digital Key'"><div class="vehicle360-grid"><AppCard title="Effective authority" meta="CANONICAL DECISION"><div class="authority-hero"><StatusBadge :label="viewModel.authority.effective" :tone="stateTone(viewModel.authority.effective)" /><p>Only an accepted authorization field can set ALLOW, DENY, or BLOCKED.</p></div><dl class="fact-list"><div><dt>Provenance</dt><dd>{{ viewModel.authority.provenance }}</dd></div><div><dt>Freshness</dt><dd><TruthStateBadge kind="freshness" :state="viewModel.authority.freshness" /></dd></div><div><dt>Active governance grants</dt><dd>{{ display(viewModel.authority.grants.active) }}</dd></div><div><dt>Pending governance grants</dt><dd>{{ display(viewModel.authority.grants.pending) }}</dd></div></dl></AppCard><AppCard title="Digital key" meta="CONTRACT NOT_BOUND"><EmptyState title="NOT_AVAILABLE" description="Vehicle-scoped Digital Key grants and capability scope are not exposed by the accepted CPDL Vehicle360 contract." /></AppCard></div></template>

        <template v-else-if="activeTab === 'OTA'"><AppCard title="OTA" meta="EXECUTION BOUNDARY"><div class="simulation-row"><SimulationBadge /><span>OTA EXECUTION PROVIDER = SIMULATED</span></div><div class="unavailable-grid"><div><span>Campaign</span><strong>{{ display(viewModel.ota.campaign) }}</strong></div><div><span>Artifact / version</span><strong>{{ display(viewModel.ota.version) }}</strong></div><div><span>Authorization</span><strong>{{ display(viewModel.ota.state) }}</strong></div></div><p class="section-footnote">No vehicle-scoped OTA campaign is inferred from global release APIs.</p></AppCard></template>

        <template v-else-if="activeTab === 'V2X'"><AppCard title="V2X" meta="LOCATION BOUNDARY"><div class="simulation-row"><SimulationBadge /><span>V2X LOCATION PROVIDER = SIMULATED</span></div><div class="unavailable-grid"><div><span>Physical location</span><strong>NOT_AVAILABLE</strong></div><div><span>Authenticity</span><strong>{{ display(viewModel.v2x.authenticity) }}</strong></div><div><span>Settlement</span><strong>{{ display(viewModel.v2x.settlement) }}</strong></div></div><p class="section-footnote">Simulation is never rendered as real vehicle position or settlement truth.</p></AppCard></template>

        <template v-else-if="activeTab === 'Reputation'"><AppCard title="Reputation" meta="NO ACCEPTED FIELD"><EmptyState title="NOT_AVAILABLE" description="No authoritative reputation contract is bound to Vehicle360. No trust, risk, or confidence score is synthesized." /></AppCard></template>

        <template v-else-if="activeTab === 'Evidence'"><AppCard title="Evidence linkage" meta="ANCHOR DISCIPLINE"><div class="evidence-summary"><div class="evidence-summary__ring"><strong>{{ display(viewModel.evidence.count) }}</strong><span>records</span></div><dl class="fact-list"><div><dt>Records supported</dt><dd>{{ viewModel.evidence.recordsSupported ? 'AVAILABLE' : 'NOT_AVAILABLE' }}</dd></div><div><dt>Anchor state</dt><dd><StatusBadge :label="viewModel.evidence.anchorState" tone="unknown" /></dd></div><div><dt>Transaction hash</dt><dd>{{ display(viewModel.evidence.txHash) }}</dd></div></dl></div><div class="truth-callout">A transaction hash alone is not ANCHORED. A linked evidence-record contract is not available in CPDL Vehicle360.</div><RouterLink class="safe-link" :to="contextRoute('/evidence')">Open Evidence base page <span aria-hidden="true">→</span></RouterLink></AppCard></template>

        <template v-else-if="activeTab === 'Activity'"><AppCard title="Activity" meta="OPERATION_ID MAINLINE"><div v-if="viewModel.activity.length" class="activity-list"><div v-for="event in viewModel.activity" :key="event.operationId" class="activity-row"><span class="activity-row__dot" /><div><strong>{{ event.operationId }}</strong><span>{{ display(event.domain) }} · {{ display(event.status) }}</span></div><time>{{ formatTime(event.timestamp) }}</time><small>{{ event.evidenceCount ?? '—' }} evidence</small></div></div><EmptyState v-else title="No activity records" description="The CPDL operation activity endpoint returned no activity for this vehicle." /></AppCard></template>
      </main>

      <aside class="vehicle360-side"><AppCard title="Vehicle truth" meta="NO HEALTH SCORE"><div class="side-truth"><div><span>Registration</span><StatusBadge :label="viewModel.truth.registration" :tone="stateTone(viewModel.truth.registration)" /></div><div><span>Binding</span><StatusBadge :label="viewModel.truth.binding" :tone="stateTone(viewModel.truth.binding)" /></div><div><span>Availability</span><TruthStateBadge kind="availability" :state="viewModel.truth.availability" /></div><div><span>Authority</span><StatusBadge :label="viewModel.truth.effectiveAuthority" :tone="stateTone(viewModel.truth.effectiveAuthority)" /></div></div></AppCard><AppCard title="Gateway context" meta="BOUNDARY"><dl class="fact-list"><div><dt>Gateway ID</dt><dd>{{ display(viewModel.gatewayId) }}</dd></div><div><dt>Binding state</dt><dd>{{ viewModel.truth.binding }}</dd></div><div><dt>Region</dt><dd>NOT_AVAILABLE</dd></div><div><dt>Location</dt><dd>NOT_AVAILABLE</dd></div></dl></AppCard><AppCard title="Related surfaces" meta="SAFE LINKS"><div class="related-links"><RouterLink :to="contextRoute('/tasks')">Tasks base page <span>→</span></RouterLink><RouterLink :to="contextRoute('/security')">Security base page <span>→</span></RouterLink><RouterLink :to="contextRoute('/evidence')">Evidence base page <span>→</span></RouterLink></div></AppCard></aside>
    </div>
  </PageShell>
</template>

<style>
.vehicle360-back, .vehicle360-refresh { display: inline-flex; align-items: center; justify-content: center; min-height: 2.15rem; padding: 0 0.7rem; color: var(--color-text-muted); background: rgba(125, 180, 224, 0.05); border: 1px solid var(--color-border); border-radius: var(--radius-md); font-size: var(--text-meta); }
.vehicle360-refresh { color: #03131c; background: linear-gradient(135deg, var(--color-cyan), #36a8ff); border-color: rgba(22, 216, 255, 0.62); cursor: pointer; }
.vehicle360-refresh:disabled { cursor: wait; opacity: 0.55; }
.vehicle360-header { display: grid; gap: 1rem; padding: 1rem; }
.vehicle360-header__top { display: flex; align-items: flex-start; justify-content: space-between; gap: 1rem; }
.vehicle360-header__identity { display: flex; align-items: center; gap: 0.85rem; min-width: 0; }
.vehicle360-header__mark { display: grid; width: 3.6rem; height: 3.6rem; flex: 0 0 auto; place-items: center; color: var(--color-cyan); background: radial-gradient(circle at 30% 25%, rgba(22, 216, 255, 0.28), rgba(22, 216, 255, 0.04)); border: 1px solid rgba(22, 216, 255, 0.35); border-radius: var(--radius-lg); font-family: var(--font-mono); font-size: 1.35rem; }
.vehicle360-header__eyebrow { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.57rem; letter-spacing: 0.1em; }
.vehicle360-header h1 { margin: 0.18rem 0 0; overflow: hidden; color: var(--color-text); font-family: var(--font-mono); font-size: 1.25rem; font-weight: var(--weight-medium); letter-spacing: -0.03em; text-overflow: ellipsis; white-space: nowrap; }
.vehicle360-header p { margin: 0.25rem 0 0; color: var(--color-text-muted); font-size: var(--text-meta); }
.vehicle360-header__meta { display: grid; gap: 0.3rem; justify-items: end; color: var(--color-text-faint); font-family: var(--font-mono); font-size: var(--text-micro); text-align: right; }
.vehicle360-header__freshness { color: var(--color-success); letter-spacing: 0.08em; }
.vehicle360-header__source { color: var(--color-text-faint); }
.vehicle360-header__facts { display: flex; flex-wrap: wrap; gap: 0.55rem 1.35rem; padding-top: 0.8rem; border-top: 1px solid rgba(125, 180, 224, 0.11); color: var(--color-text-faint); font-size: var(--text-micro); }
.vehicle360-header__facts strong { margin-left: 0.3rem; color: var(--color-text-secondary); font-family: var(--font-mono); font-weight: var(--weight-medium); }
.vehicle360-banner { display: flex; align-items: center; gap: 0.65rem; margin-top: var(--space-4); padding: 0.7rem 0.85rem; border: 1px solid; border-radius: var(--radius-md); font-size: var(--text-meta); }
.vehicle360-banner--danger { color: var(--color-danger); background: var(--color-danger-soft); border-color: rgba(255, 83, 100, 0.24); }
.vehicle360-banner--warning { color: var(--color-warning); background: var(--color-warning-soft); border-color: rgba(246, 183, 60, 0.24); }
.vehicle360-tabs { margin-top: var(--space-4); overflow-x: auto; }
.vehicle360-tabs :deep(.tabs) { min-width: max-content; }
.vehicle360-workspace { display: grid; grid-template-columns: minmax(0, 1fr) minmax(17rem, 20rem); gap: var(--space-4); margin-top: var(--space-4); align-items: start; }
.vehicle360-main, .vehicle360-side { display: grid; min-width: 0; gap: var(--space-4); }
.vehicle360-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); }
.fact-list { display: grid; gap: 0; margin: 0; }
.fact-list div { display: flex; align-items: center; justify-content: space-between; gap: 0.7rem; min-height: 2.35rem; padding: 0.45rem 0; border-bottom: 1px solid rgba(125, 180, 224, 0.09); }
.fact-list div:last-child { border-bottom: 0; }
.fact-list dt { color: var(--color-text-muted); font-size: var(--text-meta); }
.fact-list dd { max-width: 62%; margin: 0; overflow: hidden; color: var(--color-text-secondary); font-family: var(--font-mono); font-size: var(--text-micro); text-align: right; text-overflow: ellipsis; white-space: nowrap; }
.truth-callout { margin-top: 0.7rem; padding: 0.58rem 0.68rem; color: var(--color-text-muted); background: rgba(135, 151, 168, 0.05); border-left: 2px solid var(--color-unknown); font-size: var(--text-micro); line-height: 1.5; }
.context-grid, .unavailable-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 0.7rem; }
.context-grid div, .unavailable-grid div { display: grid; gap: 0.3rem; min-height: 5.2rem; padding: 0.72rem; background: rgba(4, 14, 27, 0.56); border: 1px solid rgba(125, 180, 224, 0.1); border-radius: var(--radius-md); }
.context-grid span, .unavailable-grid span { color: var(--color-text-faint); font-family: var(--font-mono); font-size: 0.56rem; text-transform: uppercase; }
.context-grid strong, .unavailable-grid strong { overflow: hidden; color: var(--color-text-secondary); font-family: var(--font-mono); font-size: var(--text-meta); text-overflow: ellipsis; white-space: nowrap; }
.context-grid small { color: var(--color-text-faint); font-size: 0.58rem; line-height: 1.4; }
.identity-grid { display: grid; grid-template-columns: minmax(11rem, 0.55fr) minmax(0, 1fr); gap: 1.2rem; align-items: start; }
.identity-hero { display: flex; align-items: center; gap: 0.7rem; padding: 0.8rem; background: rgba(22, 216, 255, 0.045); border: 1px solid rgba(22, 216, 255, 0.14); border-radius: var(--radius-md); }
.identity-hero__mark { display: grid; width: 2.4rem; height: 2.4rem; place-items: center; color: var(--color-cyan); background: rgba(22, 216, 255, 0.1); border: 1px solid rgba(22, 216, 255, 0.25); border-radius: var(--radius-sm); font-family: var(--font-mono); font-size: var(--text-meta); }
.identity-hero strong, .identity-hero small { display: block; }
.identity-hero strong { overflow: hidden; color: var(--color-text); font-family: var(--font-mono); font-size: var(--text-meta); text-overflow: ellipsis; white-space: nowrap; }
.identity-hero small { margin-top: 0.22rem; color: var(--color-text-faint); font-size: 0.56rem; line-height: 1.35; }
.mono-value { max-width: 11rem !important; }
.authority-hero { display: flex; align-items: center; justify-content: space-between; gap: 1rem; padding: 0.8rem; background: rgba(135, 151, 168, 0.05); border: 1px solid rgba(135, 151, 168, 0.15); border-radius: var(--radius-md); }
.authority-hero p { max-width: 19rem; margin: 0; color: var(--color-text-muted); font-size: var(--text-micro); line-height: 1.45; text-align: right; }
.simulation-row { display: flex; align-items: center; gap: 0.65rem; padding-bottom: 0.85rem; color: var(--color-text-secondary); font-family: var(--font-mono); font-size: var(--text-micro); }
.section-footnote { margin: 0.85rem 0 0; color: var(--color-text-faint); font-size: var(--text-micro); line-height: 1.55; }
.evidence-summary { display: grid; grid-template-columns: 8rem minmax(0, 1fr); gap: 1rem; align-items: center; }
.evidence-summary__ring { display: grid; width: 7rem; height: 7rem; place-content: center; justify-items: center; background: radial-gradient(circle, rgba(22, 216, 255, 0.12), rgba(22, 216, 255, 0.02) 63%, transparent 64%); border: 1px solid rgba(22, 216, 255, 0.3); border-radius: 50%; }
.evidence-summary__ring strong { color: var(--color-text); font-family: var(--font-mono); font-size: 1.1rem; font-weight: var(--weight-medium); }
.evidence-summary__ring span { color: var(--color-text-faint); font-size: var(--text-micro); }
.safe-link, .related-links a { display: inline-flex; align-items: center; justify-content: space-between; gap: 0.5rem; color: var(--color-cyan); font-size: var(--text-meta); }
.safe-link { margin-top: 0.9rem; }
.safe-link:hover, .related-links a:hover { text-decoration: underline; }
.activity-list { display: grid; gap: 0.2rem; }
.activity-row { display: grid; grid-template-columns: 0.7rem minmax(0, 1fr) auto auto; gap: 0.7rem; align-items: center; padding: 0.72rem 0; border-bottom: 1px solid rgba(125, 180, 224, 0.09); }
.activity-row__dot { width: 0.48rem; height: 0.48rem; background: var(--color-cyan); border-radius: 50%; box-shadow: 0 0 0.55rem rgba(22, 216, 255, 0.6); }
.activity-row strong, .activity-row span, .activity-row time, .activity-row small { display: block; }
.activity-row strong { color: var(--color-text-secondary); font-family: var(--font-mono); font-size: var(--text-meta); }
.activity-row span, .activity-row time, .activity-row small { color: var(--color-text-faint); font-size: var(--text-micro); }
.activity-row time { white-space: nowrap; }
.side-truth { display: grid; gap: 0.2rem; }
.side-truth div { display: flex; align-items: center; justify-content: space-between; gap: 0.6rem; padding: 0.5rem 0; border-bottom: 1px solid rgba(125, 180, 224, 0.09); }
.side-truth span { color: var(--color-text-muted); font-size: var(--text-meta); }
.related-links { display: grid; gap: 0.72rem; }
.related-links a span { color: var(--color-text-faint); }
@media (max-width: 980px) { .vehicle360-workspace { grid-template-columns: 1fr; } .vehicle360-side { grid-template-columns: repeat(2, minmax(0, 1fr)); } .vehicle360-side > :last-child { grid-column: 1 / -1; } }
@media (max-width: 680px) { .vehicle360-header__top, .authority-hero { align-items: flex-start; flex-direction: column; } .vehicle360-header__meta { justify-items: start; text-align: left; } .vehicle360-grid, .context-grid, .unavailable-grid, .identity-grid, .vehicle360-side { grid-template-columns: 1fr; } .vehicle360-side > :last-child { grid-column: auto; } .evidence-summary { grid-template-columns: 1fr; } .activity-row { grid-template-columns: 0.7rem minmax(0, 1fr); } .activity-row time, .activity-row small { grid-column: 2; } }
</style>
