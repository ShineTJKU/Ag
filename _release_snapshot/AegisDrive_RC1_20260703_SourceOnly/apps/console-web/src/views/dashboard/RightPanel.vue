<template>
  <div class="right-panel">
    <UpgradeTaskCard class="right-panel__item right-panel__item--task" />
    <OtaProgressCenter class="right-panel__item right-panel__item--progress" />
    <AlarmCenter class="right-panel__item right-panel__item--alarm" />
  </div>
</template>

<script setup lang="ts">
import UpgradeTaskCard from '@/components/panel/UpgradeTaskCard.vue'
import OtaProgressCenter from '@/components/panel/OtaProgressCenter.vue'
import AlarmCenter from '@/components/panel/AlarmCenter.vue'
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.right-panel {
  display: grid;
  grid-template-columns: 1fr;
  grid-template-rows: minmax(240px, 0.95fr) minmax(270px, 1.05fr) minmax(0, 1.2fr);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  overflow-x: hidden;
  @include custom-scrollbar;

  &__item {
    min-width: 0;
    min-height: 0;
  }

  &__item--alarm {
    min-height: 320px;
  }
}
</style>
