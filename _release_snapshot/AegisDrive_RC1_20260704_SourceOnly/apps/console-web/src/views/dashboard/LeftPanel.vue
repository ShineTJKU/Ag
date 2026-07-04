<template>
  <div class="left-panel">
    <VehicleInfoCard class="left-panel__item left-panel__item--info" />
    <OtaCoverageChart class="left-panel__item" />
    <UpgradeSuccessChart class="left-panel__item" />
    <UpgradeTrendChart class="left-panel__item" />
    <OnlineTrendChart class="left-panel__item" />
    <FaultStatChart class="left-panel__item" />
    <DeviceStatusChart class="left-panel__item" />
  </div>
</template>

<script setup lang="ts">
import VehicleInfoCard from '@/components/panel/VehicleInfoCard.vue'
import OtaCoverageChart from '@/components/panel/OtaCoverageChart.vue'
import UpgradeSuccessChart from '@/components/panel/UpgradeSuccessChart.vue'
import UpgradeTrendChart from '@/components/panel/UpgradeTrendChart.vue'
import OnlineTrendChart from '@/components/panel/OnlineTrendChart.vue'
import FaultStatChart from '@/components/panel/FaultStatChart.vue'
import DeviceStatusChart from '@/components/panel/DeviceStatusChart.vue'
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.left-panel {
  display: grid;
  grid-template-columns: 1fr;
  grid-auto-rows: minmax(220px, auto);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  overflow-x: hidden;
  @include custom-scrollbar;

  &__item {
    min-width: 0;
    flex-shrink: 0;
  }

  &__item--info {
    min-height: 280px;
  }
}
</style>
