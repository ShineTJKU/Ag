<script setup lang="ts">
import { ref } from 'vue'
import AppCard from '@/components/common/AppCard.vue'
import DataTableShell from '@/components/common/DataTableShell.vue'
import DrawerShell from '@/components/common/DrawerShell.vue'
import FilterBar from '@/components/common/FilterBar.vue'
import KpiCard from '@/components/common/KpiCard.vue'
import PageShell from '@/components/common/PageShell.vue'
import Tabs from '@/components/common/Tabs.vue'
import TimelineShell from '@/components/common/TimelineShell.vue'
import UnavailableState from '@/components/common/UnavailableState.vue'

const activeView = ref('Board')
const views = ['Board', 'Timeline', 'Calendar']
</script>

<template>
  <PageShell title="Tasks" subtitle="Orchestrate missions and workflows across vehicles and gateways without implying a lifecycle contract that is not bound yet.">
    <div class="panel-grid panel-grid--kpis">
      <KpiCard label="Active tasks" />
      <KpiCard label="Pending approval" tone="warning" />
      <KpiCard label="Execution state" tone="teal" />
      <KpiCard label="Completion signal" tone="success" />
    </div>

    <div class="page-grid page-grid--workspace tasks-layout">
      <AppCard title="Task filters" meta="DESIGN STRUCTURE ONLY">
        <FilterBar title="Scope" search-placeholder="Search task ID or target" />
        <div class="surface-note"><strong>Truth boundary</strong><span>Task records and canonical lifecycle states will be bound after the contract is approved.</span></div>
      </AppCard>

      <div class="tasks-layout__main">
        <AppCard title="Workflow surface" meta="DESIGN STRUCTURE ONLY">
          <template #header>
            <div class="app-card__header-inner"><h2 class="app-card__title">Workflow surface</h2><Tabs v-model="activeView" :tabs="views" /></div>
          </template>
          <div v-if="activeView === 'Board'" class="workflow-board">
            <div v-for="slot in ['Lifecycle slot 01', 'Lifecycle slot 02', 'Lifecycle slot 03', 'Lifecycle slot 04']" :key="slot" class="workflow-board__column">
              <div class="workflow-board__title"><span>{{ slot }}</span><span>—</span></div>
              <div class="workflow-board__slot">DESIGN STRUCTURE ONLY<br />Canonical state unavailable</div>
            </div>
          </div>
          <TimelineShell v-else :labels="activeView === 'Timeline' ? ['Window 01', 'Window 02', 'Window 03', 'Window 04'] : ['Calendar slot 01', 'Calendar slot 02', 'Calendar slot 03', 'Calendar slot 04']" />
        </AppCard>

        <AppCard title="Execution timeline" meta="NO TASK DATA">
          <TimelineShell :labels="['Operation window', 'Approval window', 'Execution window', 'Settlement window']" />
        </AppCard>

        <AppCard title="Task records" meta="EMPTY">
          <DataTableShell :columns="['Task ID', 'Target', 'Lifecycle', 'Authority', 'Freshness']" empty-title="No task records to display" empty-description="The M0 shell does not invent task rows or lifecycle states." />
        </AppCard>
      </div>

      <DrawerShell title="Task details" description="Detail binding is intentionally unavailable in M0.">
        <UnavailableState />
        <div class="side-list"><div class="side-list__item"><span class="side-list__label">Task identity</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Canonical state</span><span class="side-list__value">UNKNOWN</span></div><div class="side-list__item"><span class="side-list__label">Target scope</span><span class="side-list__value">—</span></div></div>
      </DrawerShell>
    </div>
  </PageShell>
</template>

<style>
.app-card__header-inner { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); width: 100%; }
.tasks-layout__main { display: grid; gap: var(--space-4); min-width: 0; }
.tasks-layout .surface-note { margin: 0 var(--space-4) var(--space-4); }
</style>
