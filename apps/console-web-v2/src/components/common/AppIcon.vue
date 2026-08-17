<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name?: string; size?: number }>(), { name: 'dot', size: 18 })

const paths: Record<string, string[]> = {
  overview: ['M4 4h6v6H4z', 'M14 4h6v6h-6z', 'M4 14h6v6H4z', 'M14 14h6v6h-6z'],
  vehicles: ['M4 15h16l-1.2-5.2a2 2 0 0 0-2-1.5H7.2a2 2 0 0 0-2 1.5L4 15Z', 'M6 15v3', 'M18 15v3', 'M7 12h10'],
  tasks: ['M7 4h10v16H7z', 'M9 8h6', 'M9 12h6', 'M9 16h4'],
  monitoring: ['M3 12h3l2-6 4 12 2-6h7', 'M4 19h16'],
  security: ['M12 3 19 6v5c0 4.5-3 8.2-7 10-4-1.8-7-5.5-7-10V6l7-3Z', 'm9 12 2 2 4-4'],
  evidence: ['M6 3h9l3 3v15H6z', 'M9 11h6', 'M9 15h6', 'M9 7h3'],
  chain: ['M7 7h4v4H7z', 'M13 13h4v4h-4z', 'M11 9h2v6h-2z', 'M9 11h6'],
  shield: ['M12 3 19 6v5c0 4.5-3 8.2-7 10-4-1.8-7-5.5-7-10V6l7-3Z', 'm9 12 2 2 4-4'],
  globe: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Z', 'M3.5 12h17', 'M12 3c2.2 2.3 3.2 5.3 3.2 9s-1 6.7-3.2 9', 'M12 3c-2.2 2.3-3.2 5.3-3.2 9s1 6.7 3.2 9'],
  calendar: ['M5 4h14v16H5z', 'M8 2v4', 'M16 2v4', 'M5 9h14'],
  bell: ['M6 17h12', 'M8 17v-5a4 4 0 0 1 8 0v5', 'M10 20h4'],
  help: ['M12 20a8 8 0 1 0 0-16 8 8 0 0 0 0 16Z', 'M9.8 9a2.3 2.3 0 1 1 3.8 1.8c-1.2.8-1.6 1.2-1.6 2.2', 'M12 16h.01'],
  'chevron-down': ['m7 9 5 5 5-5'],
  'chevron-left': ['m14 6-6 6 6 6'],
  'chevron-right': ['m10 6 6 6-6 6'],
  search: ['m20 20-4.4-4.4', 'M11 17a6 6 0 1 0 0-12 6 6 0 0 0 0 12Z'],
  filter: ['M4 5h16', 'M7 12h10', 'M10 19h4'],
  arrow: ['M5 12h13', 'm13 7 5 5-5 5'],
  spark: ['m12 3 1.5 6.5L20 12l-6.5 1.5L12 20l-1.5-6.5L4 12l6.5-2.5L12 3Z'],
  dot: ['M12 12h.01']
}

const iconPaths = computed(() => paths[props.name] ?? paths.dot)
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.7"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="path in iconPaths" :key="path" :d="path" />
  </svg>
</template>

