<template>
  <svg
    class="app-icon"
    :class="{ 'is-spinning': spin }"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    :stroke-width="strokeWidth"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path :d="iconPath" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Lucide-style 24x24 path library
const ICONS: Record<string, string> = {
  // Navigation & UI
  'chevron-down': 'm6 9 6 6 6-6',
  'chevron-right': 'm9 18 6-6-6-6',
  'chevron-left': 'm15 18-6-6 6-6',
  'chevron-up': 'm18 15-6-6-6 6',
  'arrow-right': 'M5 12h14m-7-7 7 7-7 7',
  'arrow-up': 'm5 12 7-7 7 7M12 19V5',
  'arrow-down': 'M12 5v14m-7-7 7 7 7-7',
  'arrow-up-right': 'M7 7h10v10M7 17 17 7',
  'x': 'M18 6 6 18M6 6l12 12',
  'check': 'M20 6 9 17l-5-5',
  'plus': 'M5 12h14M12 5v14',
  'minus': 'M5 12h14',
  'search': 'm21 21-4.3-4.3M11 19a8 8 0 1 1 0-16 8 8 0 0 1 0 16',
  'filter': 'M22 3H2l8 9.46V19l4 2v-8.54L22 3z',
  'refresh': 'M3 12a9 9 0 0 1 15.5-6.3L21 8M21 3v5h-5M21 12a9 9 0 0 1-15.5 6.3L3 16M3 21v-5h5',
  'external-link': 'M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6',
  'more-horizontal': 'M5 12h.01M12 12h.01M19 12h.01',
  'more-vertical': 'M12 5h.01M12 12h.01M12 19h.01',

  // Data & Status
  'circle-check': 'M22 11.08V12a10 10 0 1 1-5.93-9.14M22 4 12 14.01l-3-3',
  'circle-x': 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M15 9l-6 6M9 9l6 6',
  'circle-alert': 'M12 8v4M12 16h.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0',
  'circle-dot': 'M12 12h.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0',
  'triangle-alert': 'M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0zM12 9v4M12 17h.01',
  'loader': 'M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83',

  // Domain
  'car': 'M14 16H9m10 0h3v-3.15a1 1 0 0 0-.84-.99L16 11l-2.7-3.6a1 1 0 0 0-.8-.4H5.24a2 2 0 0 0-1.8 1.1l-.8 1.63A6 6 0 0 0 2 12.42V16h2M19 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0zM9 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0z',
  'key': 'M21 2 19 4M14.5 6.5 19 2l3 3-4.5 4.5M14.5 6.5 9 12 6 9l5.5-5.5M9 12l-2.5 2.5M14 14l-2.5 2.5',
  'shield': 'M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z',
  'shield-check': 'M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1zM9 12l2 2 4-4',
  'cpu': 'M4 4h16v16H4zM9 9h6v6H9zM9 1v3M15 1v3M9 20v3M15 20v3M20 9h3M20 14h3M1 9h3M1 14h3',
  'cloud': 'M17.5 19a4.5 4.5 0 1 0-1.41-8.775 5.5 5.5 0 0 0-10.79 2A4.5 4.5 0 0 0 6.5 19z',
  'cloud-download': 'M17.5 19a4.5 4.5 0 1 0-1.41-8.775 5.5 5.5 0 0 0-10.79 2A4.5 4.5 0 0 0 6.5 19zM12 13v8m-4-4 4 4 4-4',
  'database': 'M4 6c0-1.66 3.58-3 8-3s8 1.34 8 3v12c0 1.66-3.58 3-8 3s-8-1.34-8-3zM4 6c0 1.66 3.58 3 8 3s8-1.34 8-3M4 12c0 1.66 3.58 3 8 3s8-1.34 8-3',
  'link': 'M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71',
  'cog': 'M12 20a1 1 0 0 0 .553-1.832l-1.215-.811a4 4 0 1 1 0-6.714l1.215-.811A1 1 0 0 0 12 8a8 8 0 1 0 0 12zM19 12a7 7 0 0 1-7 7M5 12a7 7 0 0 1 7-7M12 4a1 1 0 0 0 0 2 6 6 0 0 1 6 6 1 1 0 0 0 2 0 8 8 0 0 0-8-8z',

  // Charts
  'trending-up': 'M22 7l-9.5 9.5-5-5L1 18M16 7h6v6',
  'trending-down': 'M22 17l-9.5-9.5-5 5L1 6M16 17h6v-6',
  'activity': 'M22 12h-4l-3 9L9 3l-3 9H2',
  'bar-chart': 'M3 3v18h18M7 16V9M12 16v-5M17 16v-2',
  'pie-chart': 'M21.21 15.89A10 10 0 1 1 8 2.83M22 12A10 10 0 0 0 12 2v10z',

  // 3D / Spatial
  'box': 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16zM3.27 6.96 12 12.01l8.73-5.05M12 22.08V12',
  'maximize': 'M3 8V5a2 2 0 0 1 2-2h3M21 8V5a2 2 0 0 0-2-2h-3M3 16v3a2 2 0 0 0 2 2h3M21 16v3a2 2 0 0 1-2 2h-3',
  'play': 'M6 3l14 9-14 9V3z',
  'pause': 'M6 4h4v16H6zM14 4h4v16h-4z',
  'rotate-cw': 'M21 12a9 9 0 1 1-3.5-7.1L21 8M21 3v5h-5',

  // Files & Data
  'file-text': 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M16 13H8M16 17H8M10 9H8',
  'download': 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
  'upload': 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M17 8l-5-5-5 5M12 3v12',
  'file': 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6',
  'cloud-upload': 'M17.5 19H9a7 7 0 1 1 6.71-9h1.79a4.5 4.5 0 1 1 0 9Z',
  'eye': 'M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6',
  'trash': 'M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M10 11v6M14 11v6',

  // User & Permission
  'user': 'M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8',
  'users': 'M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75',
  'log-out': 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9',
  'log-in': 'M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4M10 17l5-5-5-5M15 12H3',

  // Layout & Navigation
  'layout-dashboard': 'M3 3h8v10H3zM13 3h8v5h-8zM3 17h8v4H3zM13 11h8v10h-8z',
  'monitor': 'M4 3h16v12H4zM8 21h8M12 15v6',
  'server': 'M2 4h20v6H2zM2 14h20v6H2zM6 7h.01M6 17h.01',
  'bell': 'M13.73 21a2 2 0 0 1-3.46 0M18 12A6 6 0 0 0 6 12c0 7-3 9-3 9h18s-3-2-3-9M9 18h6',
  'rocket': 'M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09zM12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2zM9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5',
  'file-search': 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M9 15a2 2 0 1 0 0-4 2 2 0 0 0 0 4zM15 18l-1.5-1.5',

  // Media Controls
  'skip-back': 'M19 20 9 12l10-8zM5 19V5',
  'skip-forward': 'M5 4l10 8-10 8zM19 5v14',
  'minimize-2': 'M4 14h6v6M20 10h-6V4M14 10l7-7M3 21l7-7',
  'maximize-2': 'M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7',

  // Status dots
  'pulse': 'M22 12h-4l-3 9L9 3l-3 9H2',
}

const props = withDefaults(
  defineProps<{
    name: string
    size?: number | string
    strokeWidth?: number
    spin?: boolean
  }>(),
  { size: 16, strokeWidth: 1.6, spin: false },
)

const iconPath = computed(() => ICONS[props.name] || ICONS['circle-alert'])
</script>

<style lang="scss" scoped>
.app-icon {
  display: inline-block;
  vertical-align: middle;
  flex-shrink: 0;

  &.is-spinning {
    animation: icon-spin 1s linear infinite;
  }
}

@keyframes icon-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
