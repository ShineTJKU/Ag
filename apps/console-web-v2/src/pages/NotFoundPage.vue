<script setup lang="ts">
import PageShell from '@/components/common/PageShell.vue'
import EmptyState from '@/components/common/EmptyState.vue'
</script>

<template>
  <PageShell title="Route unavailable" subtitle="This path is not part of the Console V2 surface.">
    <div class="not-found-page"><EmptyState title="404 · Route not found" description="Use the primary navigation to return to an available V2 workspace." /></div>
  </PageShell>
</template>

<style>
.not-found-page { max-width: 34rem; margin: 10vh auto 0; }
</style>
