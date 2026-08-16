<script setup lang="ts">
withDefaults(defineProps<{ variant?: 'primary' | 'secondary' | 'ghost' | 'danger'; size?: 'sm' | 'md' | 'lg'; disabled?: boolean }>(), { variant: 'secondary', size: 'md', disabled: false })
</script>

<template>
  <button class="button" :class="[`button--${variant}`, `button--${size}`]" :disabled="disabled" type="button">
    <slot />
  </button>
</template>

