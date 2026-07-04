<template>
  <div class="blank-layout">
    <slot />
  </div>
</template>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.blank-layout {
  width: 100%;
  height: 100%;
  background: $bg-darkest;
}
</style>
