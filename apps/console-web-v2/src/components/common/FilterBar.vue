<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import SearchInput from './SearchInput.vue'

withDefaults(defineProps<{ title?: string; searchPlaceholder?: string }>(), { title: 'Filters', searchPlaceholder: 'Search by ID or name' })
</script>

<template>
  <div class="filter-bar">
    <div class="filter-bar__label">{{ title }}</div>
    <SearchInput :placeholder="searchPlaceholder" />
    <select class="filter-select" aria-label="Region filter" disabled>
      <option>All regions · unavailable</option>
    </select>
    <select class="filter-select" aria-label="Status filter" disabled>
      <option>All statuses · unavailable</option>
    </select>
    <div class="filter-bar__actions">
      <button class="button button--ghost button--sm" type="button" disabled>
        <AppIcon name="filter" :size="14" />
        Apply when bound
      </button>
      <button class="button button--ghost button--sm" type="button" disabled>Reset</button>
    </div>
  </div>
</template>

