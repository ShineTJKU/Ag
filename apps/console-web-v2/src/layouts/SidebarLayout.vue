<template>
  <div class="app-shell">
    <slot name="sidebar" />
    <div class="app-shell__main">
      <slot name="topbar" />
      <slot />
    </div>
  </div>
</template>
