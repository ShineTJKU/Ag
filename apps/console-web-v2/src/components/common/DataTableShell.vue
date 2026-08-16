<script setup lang="ts">
import EmptyState from './EmptyState.vue'

defineProps<{ columns: string[]; emptyTitle?: string; emptyDescription?: string }>()
</script>

<template>
  <div class="data-table">
    <table>
      <thead><tr><th v-for="column in columns" :key="column">{{ column }}</th></tr></thead>
      <tbody>
        <tr><td class="data-table__empty" :colspan="columns.length"><EmptyState :title="emptyTitle" :description="emptyDescription" /></td></tr>
      </tbody>
    </table>
  </div>
</template>

