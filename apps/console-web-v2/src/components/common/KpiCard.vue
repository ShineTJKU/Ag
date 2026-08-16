<script setup lang="ts">
import MetricValue from './MetricValue.vue'
import StatusBadge from './StatusBadge.vue'

withDefaults(defineProps<{ label: string; value?: string | number; context?: string; tone?: 'cyan' | 'teal' | 'success' | 'warning' | 'danger' | 'purple'; state?: string }>(), {
  value: '—',
  context: 'Waiting for backend binding',
  tone: 'cyan',
  state: 'UNKNOWN'
})
</script>

<template>
  <article class="app-card kpi-card" :style="{ '--kpi-accent': `var(--color-${tone === 'purple' ? 'purple' : tone})` }">
    <span class="kpi-card__label">{{ label }}</span>
    <MetricValue class="kpi-card__value" :value="value" />
    <div class="kpi-card__footer">
      <span class="kpi-card__context">{{ context }}</span>
      <StatusBadge :label="state" tone="unknown" />
    </div>
  </article>
</template>
