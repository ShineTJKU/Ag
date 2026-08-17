<script setup lang="ts">
withDefaults(defineProps<{ tabs: string[]; modelValue?: string }>(), { tabs: () => [], modelValue: '' })
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <div class="tabs" role="tablist">
    <button v-for="tab in tabs" :key="tab" class="tabs__tab" :class="{ 'is-active': modelValue === tab }" type="button" role="tab" :aria-selected="modelValue === tab" @click="emit('update:modelValue', tab)">
      {{ tab }}
    </button>
  </div>
</template>

