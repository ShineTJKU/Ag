<script setup lang="ts">
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{ placeholder?: string; modelValue?: string }>(), { placeholder: 'Search', modelValue: '' })
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <label class="search-input">
    <AppIcon class="search-input__icon" name="search" :size="15" />
    <input :value="modelValue" :placeholder="placeholder" type="search" @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)" />
  </label>
</template>

