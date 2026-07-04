<template>
  <div
    class="data-table"
    :class="{ 'is-loading': loading }"
  >
    <div
      v-if="title || $slots.toolbar"
      class="data-table__toolbar"
    >
      <div class="data-table__title">
        <h3 v-if="title">
          {{ title }}
        </h3>
        <slot name="title-extra" />
      </div>
      <div
        v-if="$slots.toolbar"
        class="data-table__actions"
      >
        <slot name="toolbar" />
      </div>
    </div>

    <div class="data-table__wrapper">
      <table class="data-table__table">
        <thead>
          <tr>
            <th
              v-for="col in columns"
              :key="col.key"
              :style="{ width: col.width, textAlign: col.align || 'left' }"
              :class="{ 'is-sortable': col.sortable, [`is-sorted-${sortKey === col.key ? sortOrder : 'none'}`]: col.sortable }"
              @click="col.sortable && onSort(col.key)"
            >
              <span class="data-table__th-content">
                <span>{{ col.title }}</span>
                <span
                  v-if="col.sortable"
                  class="data-table__sort-indicator"
                >
                  <svg
                    viewBox="0 0 8 12"
                    width="8"
                    height="12"
                    fill="currentColor"
                    aria-hidden="true"
                  >
                    <path
                      d="M4 0l4 4H0zM4 12L0 8h8z"
                      :opacity="sortKey === col.key ? (sortOrder === 'asc' ? 1 : 0.4) : 0.25"
                    />
                  </svg>
                </span>
              </span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="loading && !data.length">
            <td
              :colspan="columns.length"
              class="data-table__placeholder"
            >
              <div class="data-table__loading">
                <span class="data-table__spinner" />
                <span>正在加载…</span>
              </div>
            </td>
          </tr>
          <tr v-else-if="!data.length">
            <td
              :colspan="columns.length"
              class="data-table__placeholder"
            >
              <slot name="empty">
                <EmptyState
                  title="暂无数据"
                  description="没有符合当前筛选条件的数据"
                  compact
                />
              </slot>
            </td>
          </tr>
          <tr
            v-for="(row, i) in pagedData"
            v-else
            :key="rowKey ? row[rowKey] : i"
            class="data-table__row"
            :class="{ 'is-clickable': rowClickable, 'is-selected': isSelected(row) }"
            @click="rowClickable && $emit('row-click', row)"
          >
            <td
              v-for="col in columns"
              :key="col.key"
              :style="{ textAlign: col.align || 'left' }"
            >
              <slot
                :name="`cell-${col.key}`"
                :row="row"
                :value="row[col.key]"
                :index="i"
              >
                <span
                  class="data-table__cell"
                  :class="cellClass(col, row)"
                >{{ row[col.key] }}</span>
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div
      v-if="showPagination && data.length > pageSize"
      class="data-table__pagination"
    >
      <span class="data-table__page-info">
        第 {{ (currentPage - 1) * pageSize + 1 }}–{{ Math.min(currentPage * pageSize, data.length) }} 条 / 共 {{ data.length }} 条
      </span>
      <div class="data-table__page-buttons">
        <button
          class="data-table__page-btn"
          :disabled="currentPage === 1"
          @click="setPage(currentPage - 1)"
        >
          上一页
        </button>
        <span class="data-table__page-current">{{ currentPage }} / {{ totalPages }}</span>
        <button
          class="data-table__page-btn"
          :disabled="currentPage === totalPages"
          @click="setPage(currentPage + 1)"
        >
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import EmptyState from './EmptyState.vue'

export interface DataTableColumn {
  key: string
  title: string
  width?: string
  align?: 'left' | 'center' | 'right'
  sortable?: boolean
}

const props = withDefaults(
  defineProps<{
    columns: DataTableColumn[]
    data: any[]
    title?: string
    loading?: boolean
    rowKey?: string
    pageSize?: number
    showPagination?: boolean
    rowClickable?: boolean
    selectedKeys?: any[]
  }>(),
  { pageSize: 10, showPagination: false, rowClickable: false },
)

const emit = defineEmits<{
  (e: 'row-click', row: any): void
  (e: 'sort-change', payload: { key: string; order: 'asc' | 'desc' }): void
}>()

const sortKey = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc'>('asc')
const currentPage = ref(1)

watch(
  () => props.data,
  () => {
    currentPage.value = 1
  },
)

const sortedData = computed(() => {
  if (!sortKey.value) return props.data
  const key = sortKey.value
  const order = sortOrder.value === 'asc' ? 1 : -1
  return [...props.data].sort((a, b) => {
    const av = a[key]
    const bv = b[key]
    if (av === bv) return 0
    if (av === null || av === undefined) return 1
    if (bv === null || bv === undefined) return -1
    if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * order
    return String(av).localeCompare(String(bv)) * order
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(sortedData.value.length / props.pageSize)))
const pagedData = computed(() => {
  if (!props.showPagination) return sortedData.value
  const start = (currentPage.value - 1) * props.pageSize
  return sortedData.value.slice(start, start + props.pageSize)
})

const setPage = (p: number) => {
  currentPage.value = Math.max(1, Math.min(p, totalPages.value))
}

const onSort = (key: string) => {
  if (sortKey.value === key) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortOrder.value = 'asc'
  }
  emit('sort-change', { key: sortKey.value!, order: sortOrder.value })
}

const isSelected = (row: any) => {
  if (!props.selectedKeys || !props.rowKey) return false
  return props.selectedKeys.includes(row[props.rowKey])
}

const cellClass = (col: DataTableColumn, row: any) => {
  if (col.key === 'status' && row.status) {
    return `is-status-${row.status}`
  }
  return ''
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.data-table {
  @include raised-bg;
  overflow: hidden;

  &__toolbar {
    @include flex(row, space-between, center);
    padding: $spacing-base;
    border-bottom: 1px solid $border-subtle;
    min-height: 56px;
  }

  &__title {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    color: $text-primary;
    font-size: $font-size-md;
    font-weight: 600;
  }

  &__actions {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
  }

  &__wrapper {
    overflow-x: auto;
    @include custom-scrollbar;
  }

  &__table {
    width: 100%;
    border-collapse: collapse;
    font-size: $font-size-sm;
  }

  thead {
    background: $bg-surface;
  }

  th {
    padding: 10px $spacing-base;
    font-size: $font-size-xs;
    font-weight: 500;
    color: $text-tertiary;
    text-align: left;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    border-bottom: 1px solid $border-subtle;
    white-space: nowrap;
    user-select: none;

    &.is-sortable {
      cursor: pointer;
      transition: color $transition-fast;

      &:hover {
        color: $text-secondary;
      }

      &.is-sorted-asc,
      &.is-sorted-desc {
        color: $color-primary;
      }
    }
  }

  &__th-content {
    @include flex(row, flex-start, center);
    gap: 4px;
  }

  &__sort-indicator {
    @include flex-center;
    color: currentColor;
  }

  &__row {
    transition: background $transition-fast;

    &:not(:last-child) td {
      border-bottom: 1px solid $border-subtle;
    }

    &:hover {
      background: $bg-hover;
    }

    &.is-clickable {
      cursor: pointer;
    }

    &.is-selected {
      background: $color-primary-muted;
    }
  }

  td {
    padding: 12px $spacing-base;
    color: $text-secondary;
    vertical-align: middle;
  }

  &__cell {
    &.is-status-success {
      color: $color-success;
    }
    &.is-status-warning {
      color: $color-warning;
    }
    &.is-status-danger {
      color: $color-danger;
    }
    &.is-status-info {
      color: $color-primary;
    }
  }

  &__placeholder {
    padding: $spacing-3xl $spacing-base !important;
    text-align: center;
  }

  &__loading {
    @include flex-center;
    gap: $spacing-sm;
    color: $text-muted;
    font-size: $font-size-sm;
  }

  &__spinner {
    width: 14px;
    height: 14px;
    border: 2px solid $border-color;
    border-top-color: $color-primary;
    border-radius: 50%;
    animation: data-table-spin 0.8s linear infinite;
  }

  &__pagination {
    @include flex(row, space-between, center);
    padding: $spacing-sm $spacing-base;
    border-top: 1px solid $border-subtle;
    background: $bg-surface;
    font-size: $font-size-xs;
    color: $text-muted;
  }

  &__page-buttons {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
  }

  &__page-btn {
    height: 26px;
    padding: 0 10px;
    background: transparent;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    color: $text-secondary;
    font-size: $font-size-xs;
    font-family: $font-family;
    cursor: pointer;
    transition: all $transition-fast;

    &:hover:not(:disabled) {
      border-color: $border-strong;
      background: $bg-hover;
    }

    &:disabled {
      opacity: 0.4;
      cursor: not-allowed;
    }
  }

  &__page-current {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-tertiary;
    min-width: 60px;
    text-align: center;
  }
}

@keyframes data-table-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
