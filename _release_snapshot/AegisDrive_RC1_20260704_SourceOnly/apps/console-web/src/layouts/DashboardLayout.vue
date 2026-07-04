<template>
  <div class="dashboard-layout">
    <div class="dashboard-layout__body">
      <aside class="dashboard-layout__left">
        <slot name="left" />
      </aside>
      <main class="dashboard-layout__center">
        <slot name="center" />
        <slot />
      </main>
      <aside class="dashboard-layout__right">
        <slot name="right" />
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
// Page-level three-column layout. Header + sidebar are provided by ConsoleLayout.
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.dashboard-layout {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background:
    linear-gradient(180deg, rgba(13, 18, 27, 0.98), rgba(7, 10, 15, 1)),
    $bg-base;

  &__body {
    flex: 1;
    display: flex;
    overflow: hidden;
    gap: 10px;
    padding: 10px;
  }

  &__left {
    width: 318px;
    flex-shrink: 0;
    overflow-y: auto;
    @include custom-scrollbar;
  }

  &__center {
    flex: 1;
    position: relative;
    overflow: hidden;
    border-radius: 8px;
    background: rgba(11, 16, 24, 0.74);
    border: 1px solid $border-subtle;
  }

  &__right {
    width: 318px;
    flex-shrink: 0;
    overflow-y: auto;
    @include custom-scrollbar;
  }
}

@media (max-width: 1480px) {
  .dashboard-layout {
    &__left,
    &__right {
      width: 300px;
    }
  }
}
</style>
