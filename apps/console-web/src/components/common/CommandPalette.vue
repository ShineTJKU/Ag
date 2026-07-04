<template>
  <Teleport to="body">
    <Transition name="cmd-palette">
      <div
        v-if="open"
        class="cmd-palette-overlay"
        @click.self="$emit('close')"
      >
        <div
          class="cmd-palette"
          role="dialog"
          aria-label="Command palette"
          @keydown="onKeydown"
        >
          <div class="cmd-palette__search">
            <AppIcon
              name="search"
              :size="16"
              class="cmd-palette__search-icon"
            />
            <input
              ref="inputEl"
              v-model="query"
              type="text"
              class="cmd-palette__input"
              placeholder="搜索命令、域、节点…"
              autocomplete="off"
              spellcheck="false"
            >
            <kbd
              v-if="!query"
              class="cmd-palette__hint"
            >ESC</kbd>
            <button
              v-else
              class="cmd-palette__clear"
              type="button"
              @click="query = ''"
            >
              <AppIcon
                name="x"
                :size="12"
              />
            </button>
          </div>

          <div
            ref="listEl"
            class="cmd-palette__list"
          >
            <div
              v-if="filteredGroups.length === 0"
              class="cmd-palette__empty"
            >
              <AppIcon
                name="search"
                :size="20"
              />
              <span>无匹配命令</span>
              <small>试试 "OTA"、"链路"、"V2X"…</small>
            </div>
            <div
              v-for="(group, gi) in filteredGroups"
              :key="group.label"
              class="cmd-group"
            >
              <div class="cmd-group__label">
                {{ group.label }}
              </div>
              <button
                v-for="(item, ii) in group.items"
                :key="item.id"
                class="cmd-item"
                :class="{
                  'is-active': activeIndex === flatIndex(gi, ii),
                  'is-disabled': item.disabled
                }"
                :disabled="item.disabled"
                type="button"
                @mouseenter="activeIndex = flatIndex(gi, ii)"
                @click="onSelect(item)"
              >
                <span
                  class="cmd-item__icon"
                  :class="`cmd-item__icon--${item.tone || 'neutral'}`"
                >
                  <AppIcon
                    :name="item.icon"
                    :size="14"
                  />
                </span>
                <span class="cmd-item__body">
                  <span class="cmd-item__name">{{ item.name }}</span>
                  <span
                    v-if="item.hint"
                    class="cmd-item__hint"
                  >{{ item.hint }}</span>
                </span>
                <span
                  v-if="item.shortcut"
                  class="cmd-item__shortcut"
                >
                  <kbd
                    v-for="k in item.shortcut"
                    :key="k"
                  >{{ k }}</kbd>
                </span>
                <span
                  v-if="item.badge"
                  class="cmd-item__badge"
                >{{ item.badge }}</span>
              </button>
            </div>
          </div>

          <footer class="cmd-palette__footer">
            <span><kbd>↑</kbd><kbd>↓</kbd> 选择</span>
            <span><kbd>↵</kbd> 执行</span>
            <span><kbd>ESC</kbd> 关闭</span>
            <span class="cmd-palette__footer-spacer" />
            <span class="cmd-palette__footer-brand">AegisDrive · Cmd Palette</span>
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, watch, onMounted, onBeforeUnmount } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'

export interface CommandItem {
  id: string
  name: string
  hint?: string
  icon: string
  tone?: 'primary' | 'success' | 'warning' | 'danger' | 'neutral'
  group: string
  shortcut?: string[]
  badge?: string
  disabled?: boolean
  action: () => void
}

const props = defineProps<{
  open: boolean
  items: CommandItem[]
}>()

const emit = defineEmits<{ close: []; select: [item: CommandItem] }>()

const inputEl = ref<HTMLInputElement | null>(null)
const listEl = ref<HTMLElement | null>(null)
const query = ref('')
const activeIndex = ref(0)

const groups = computed(() => {
  const map = new Map<string, CommandItem[]>()
  for (const item of props.items) {
    if (!map.has(item.group)) map.set(item.group, [])
    map.get(item.group)!.push(item)
  }
  return Array.from(map.entries()).map(([label, items]) => ({ label, items }))
})

const filteredGroups = computed(() => {
  if (!query.value.trim()) return groups.value
  const q = query.value.toLowerCase()
  return groups.value
    .map((g) => ({
      label: g.label,
      items: g.items.filter((it) =>
        it.name.toLowerCase().includes(q) ||
        it.hint?.toLowerCase().includes(q) ||
        it.group.toLowerCase().includes(q)
      ),
    }))
    .filter((g) => g.items.length > 0)
})

const flatItems = computed(() => filteredGroups.value.flatMap((g) => g.items))

function flatIndex(gi: number, ii: number): number {
  let idx = 0
  for (let i = 0; i < gi; i++) idx += filteredGroups.value[i].items.length
  return idx + ii
}

function ensureActiveVisible() {
  nextTick(() => {
    const el = listEl.value?.querySelector(`.cmd-item:nth-child(${activeIndex.value + 1})`) as HTMLElement | null
    if (el && el.scrollIntoView) el.scrollIntoView({ block: 'nearest' })
  })
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') { e.preventDefault(); emit('close'); return }
  if (e.key === 'ArrowDown' || (e.key === 'j' && (e.metaKey || e.ctrlKey))) {
    e.preventDefault()
    activeIndex.value = Math.min(activeIndex.value + 1, flatItems.value.length - 1)
    ensureActiveVisible()
    return
  }
  if (e.key === 'ArrowUp' || (e.key === 'k' && (e.metaKey || e.ctrlKey))) {
    e.preventDefault()
    activeIndex.value = Math.max(activeIndex.value - 1, 0)
    ensureActiveVisible()
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    const item = flatItems.value[activeIndex.value]
    if (item && !item.disabled) onSelect(item)
  }
}

function onSelect(item: CommandItem) {
  emit('select', item)
  item.action()
  emit('close')
}

watch(query, () => { activeIndex.value = 0 })
watch(() => props.open, (val) => {
  if (val) {
    query.value = ''
    activeIndex.value = 0
    nextTick(() => inputEl.value?.focus())
  }
})

function onGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    if (props.open) emit('close')
    else emit('select', { id: '__toggle', name: 'toggle', action: () => {} } as CommandItem)
  }
  if (e.key === 'Escape' && props.open) emit('close')
}

onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onGlobalKeydown))
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.cmd-palette-overlay {
  position: fixed;
  inset: 0;
  z-index: $z-modal;
  @include flex(column, flex-start, center);
  padding-top: 12vh;
  background: rgba(0, 0, 0, 0.55);
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
}

.cmd-palette {
  width: min(640px, calc(100vw - 32px));
  max-height: min(560px, 70vh);
  display: flex;
  flex-direction: column;
  background: rgba(18, 24, 33, 0.96);
  -webkit-backdrop-filter: blur(24px);
  backdrop-filter: blur(24px);
  border: 1px solid $border-color;
  border-radius: $radius-lg;
  box-shadow: $shadow-xl;
  overflow: hidden;

  &__search {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    padding: 14px $spacing-base;
    border-bottom: 1px solid $border-subtle;
  }

  &__search-icon {
    color: $text-tertiary;
    flex-shrink: 0;
  }

  &__input {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: none;
    outline: none;
    color: $text-primary;
    font-size: 15px;
    font-family: $font-family;
    letter-spacing: 0.01em;
    &::placeholder { color: $text-muted; }
  }

  &__hint {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-muted;
    padding: 2px 6px;
    background: $bg-raised;
    border: 1px solid $border-color;
    border-radius: $radius-xs;
  }

  &__clear {
    @include flex-center;
    width: 22px;
    height: 22px;
    background: $bg-raised;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    color: $text-tertiary;
    cursor: pointer;
    transition: all $transition-fast;
    &:hover { color: $color-danger; border-color: rgba(239, 68, 68, 0.3); }
  }

  &__list {
    flex: 1;
    overflow-y: auto;
    padding: $spacing-sm 0;
    @include custom-scrollbar;
  }

  &__empty {
    @include flex(column, center, center);
    gap: 6px;
    padding: $spacing-3xl $spacing-base;
    color: $text-muted;
    text-align: center;
    small { font-size: $font-size-xs; color: $text-disabled; margin-top: 2px; }
  }

  &__footer {
    @include flex(row, flex-start, center);
    gap: $spacing-base;
    padding: 10px $spacing-base;
    border-top: 1px solid $border-subtle;
    color: $text-muted;
    font-size: 11px;

    kbd {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      min-width: 18px;
      height: 18px;
      padding: 0 4px;
      margin: 0 2px;
      font-family: $font-family-mono;
      font-size: 10px;
      color: $text-secondary;
      background: $bg-raised;
      border: 1px solid $border-color;
      border-bottom-width: 2px;
      border-radius: 3px;
    }
  }

  &__footer-spacer { flex: 1; }

  &__footer-brand {
    font-family: $font-family-mono;
    font-size: 10px;
    letter-spacing: 0.05em;
    color: $text-disabled;
  }
}

.cmd-group {
  &__label {
    padding: 8px $spacing-base 4px;
    font-family: $font-family-mono;
    font-size: 10px;
    font-weight: 600;
    color: $text-muted;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }
}

.cmd-item {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  width: 100%;
  padding: 8px $spacing-base;
  background: transparent;
  border: none;
  text-align: left;
  cursor: pointer;
  color: $text-primary;
  transition: background-color 120ms ease;
  font-family: $font-family;
  font-size: $font-size-sm;

  &:not(.is-disabled):hover,
  &.is-active {
    background: $bg-hover;
  }
  &.is-active {
    background: $bg-selected;
  }
  &.is-disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  &__icon {
    @include flex-center;
    width: 24px;
    height: 24px;
    background: $bg-raised;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    color: $text-secondary;
    flex-shrink: 0;
  }
  &__icon--primary { color: $color-primary; background: $color-primary-muted; border-color: rgba(74, 158, 255, 0.2); }
  &__icon--success { color: $color-success; background: $color-success-muted; border-color: rgba(34, 197, 94, 0.2); }
  &__icon--warning { color: $color-warning; background: $color-warning-muted; border-color: rgba(245, 158, 11, 0.2); }
  &__icon--danger  { color: $color-danger;  background: $color-danger-muted;  border-color: rgba(239, 68, 68, 0.2); }

  &__body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }
  &__name {
    font-weight: 500;
    line-height: 1.2;
    @include text-ellipsis(1);
  }
  &__hint {
    font-size: 11px;
    color: $text-muted;
    line-height: 1.2;
    @include text-ellipsis(1);
  }
  &__shortcut {
    @include flex(row, flex-start, center);
    gap: 2px;
    flex-shrink: 0;
  }
  &__badge {
    font-family: $font-family-mono;
    font-size: 10px;
    color: $text-tertiary;
    padding: 1px 6px;
    background: $bg-raised;
    border: 1px solid $border-subtle;
    border-radius: $radius-xs;
    flex-shrink: 0;
  }
}

.cmd-palette-enter-active, .cmd-palette-leave-active {
  transition: opacity 180ms ease;
  .cmd-palette { transition: transform 220ms cubic-bezier(0.16, 1, 0.3, 1), opacity 180ms ease; }
}
.cmd-palette-enter-from, .cmd-palette-leave-to {
  opacity: 0;
  .cmd-palette { transform: translateY(-12px) scale(0.98); opacity: 0; }
}
</style>
