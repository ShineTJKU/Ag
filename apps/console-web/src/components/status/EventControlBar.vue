<template>
  <section
    class="event-bar"
    :class="{ 'is-minimized': minimized }"
  >
    <template v-if="activeItem">
      <button
        type="button"
        class="event-bar__compact"
        :class="`is-${activeItem.statusTone}`"
        :aria-expanded="!minimized"
        @click="minimized = !minimized"
      >
        <span class="event-bar__compact-tag">{{ activeItem.eventType }}</span>
        <span class="event-bar__compact-severity">{{ activeItem.statusLabel }}</span>
        <span class="event-bar__compact-time">{{ activeItem.time }}</span>
        <span class="event-bar__compact-text">{{ activeItem.reason }}</span>
        <span class="event-bar__compact-action">{{ minimized ? '展开' : '收起' }}</span>
      </button>

      <Transition name="bar-fade">
        <div
          v-if="!minimized"
          class="event-bar__panel"
        >
          <div class="event-bar__progress">
            <div
              class="event-bar__progress-fill"
              :style="{ width: `${progressWidth}%` }"
            />
          </div>

          <div class="event-bar__body">
            <div class="event-bar__controls">
              <button
                type="button"
                class="event-bar__btn"
                aria-label="上一条"
                @click="prevItem"
              >
                ‹
              </button>
              <button
                type="button"
                class="event-bar__btn event-bar__btn--pause"
                :aria-label="playing ? '暂停轮播' : '继续轮播'"
                @click="togglePlay"
              >
                {{ playing ? '暂停' : '继续' }}
              </button>
              <button
                type="button"
                class="event-bar__btn"
                aria-label="下一条"
                @click="nextItem"
              >
                ›
              </button>
            </div>

            <div class="event-bar__summary">
              <div class="event-bar__meta">
                <span class="event-bar__index">{{ currentIndex + 1 }}/{{ items.length }}</span>
                <span class="event-bar__tag">{{ activeItem.eventType }}</span>
                <span
                  class="event-bar__tag"
                  :class="`is-${activeItem.statusTone}`"
                >{{ activeItem.statusLabel }}</span>
                <span class="event-bar__time">{{ activeItem.time }}</span>
              </div>
              <div class="event-bar__content">
                <span class="event-bar__text">{{ activeItem.domain }}</span>
                <span class="event-bar__text">{{ activeItem.verdict }}</span>
                <span class="event-bar__text">{{ activeItem.reason }}</span>
                <span class="event-bar__text">{{ activeItem.evidence }}</span>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </template>

    <div
      v-else
      class="event-bar__empty"
    >
      暂无安全事件
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

export interface EventControlItem {
  id: string
  time: string
  eventType: string
  domain: string
  verdict: string
  reason: string
  evidence: string
  statusLabel: string
  statusTone: 'normal' | 'warning' | 'danger' | 'info'
}

const props = withDefaults(defineProps<{
  items: EventControlItem[]
  autoRotateMs?: number
}>(), {
  autoRotateMs: 6000,
})

const currentIndex = ref(0)
const playing = ref(true)
const minimized = ref(true)
let timer: ReturnType<typeof setInterval> | null = null

const activeItem = computed(() => props.items[currentIndex.value] ?? null)
const progressWidth = computed(() => {
  if (props.items.length <= 1) return 100
  return ((currentIndex.value + 1) / props.items.length) * 100
})

function stopTimer() {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

function startTimer() {
  stopTimer()
  if (!playing.value || props.items.length <= 1) return
  timer = setInterval(() => {
    nextItem()
  }, props.autoRotateMs)
}

function prevItem() {
  if (props.items.length === 0) return
  currentIndex.value = (currentIndex.value - 1 + props.items.length) % props.items.length
  startTimer()
}

function nextItem() {
  if (props.items.length === 0) return
  currentIndex.value = (currentIndex.value + 1) % props.items.length
}

function togglePlay() {
  playing.value = !playing.value
}

watch(() => props.items.length, () => {
  if (currentIndex.value >= props.items.length) currentIndex.value = 0
  startTimer()
}, { immediate: true })

watch(playing, () => {
  startTimer()
})

onBeforeUnmount(() => {
  stopTimer()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.event-bar {
  position: absolute;
  left: 50%;
  bottom: 16px;
  transform: translateX(-50%);
  width: min(840px, calc(100% - 40px));
  z-index: 18;

  &.is-minimized {
    width: min(580px, calc(100% - 40px));
  }

  &__panel {
    overflow: hidden;
    border: 1px solid rgba(148, 163, 184, 0.14);
    border-radius: 18px;
    background:
      linear-gradient(180deg, rgba(11, 17, 26, 0.94), rgba(8, 12, 18, 0.97)),
      rgba(14, 19, 26, 0.94);
    box-shadow: 0 18px 42px rgba(0, 0, 0, 0.24);
    backdrop-filter: blur(18px);
  }

  &__compact {
    width: 100%;
    min-height: 42px;
    padding: 0 12px;
    border: 1px solid rgba(148, 163, 184, 0.12);
    border-radius: 999px;
    background: rgba(9, 14, 22, 0.84);
    display: grid;
    grid-template-columns: auto auto auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 8px;
    color: $text-primary;
    backdrop-filter: blur(14px);
    box-shadow: 0 12px 30px rgba(0, 0, 0, 0.18);
    cursor: pointer;
    transition: border-color 0.2s ease, background 0.2s ease, transform 0.2s ease;

    &:hover {
      transform: translateY(-1px);
      border-color: rgba(77, 159, 255, 0.26);
      background: rgba(12, 18, 28, 0.92);
    }

    &.is-danger {
      box-shadow: 0 14px 36px rgba(240, 71, 91, 0.16);
    }
  }

  &__compact-tag,
  &__compact-severity,
  &__compact-action {
    padding: 2px 8px;
    border-radius: 999px;
    font-size: 10px;
    letter-spacing: 0.04em;
  }

  &__compact-tag {
    background: rgba(77, 159, 255, 0.12);
    color: #8fc3ff;
  }

  &__compact-severity {
    background: rgba(148, 163, 184, 0.12);
    color: $text-secondary;
  }

  &__compact-time {
    font-family: $font-family-mono;
    font-size: 11px;
    color: $text-tertiary;
  }

  &__compact-text {
    min-width: 0;
    color: $text-secondary;
    font-size: 12px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &__compact-action {
    background: rgba(148, 163, 184, 0.08);
    color: $text-tertiary;
  }

  &__progress {
    height: 2px;
    background: rgba(148, 163, 184, 0.08);
  }

  &__progress-fill {
    height: 100%;
    background: linear-gradient(90deg, #4d9fff, #26d969);
    transition: width 0.35s ease;
  }

  &__body {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 12px;
    align-items: center;
    padding: 10px 12px 11px;
  }

  &__controls {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  &__btn {
    min-width: 28px;
    height: 28px;
    padding: 0 8px;
    border-radius: 999px;
    border: 1px solid rgba(148, 163, 184, 0.16);
    background: rgba(148, 163, 184, 0.06);
    color: $text-primary;
    cursor: pointer;
    font-size: 11px;

    &:hover {
      background: rgba(77, 159, 255, 0.12);
      border-color: rgba(77, 159, 255, 0.3);
    }
  }

  &__btn--pause {
    min-width: 56px;
    font-size: 11px;
  }

  &__summary {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }

  &__meta,
  &__content {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  &__index,
  &__time {
    font-family: $font-family-mono;
    color: $text-tertiary;
    font-size: 11px;
  }

  &__tag {
    padding: 2px 8px;
    border-radius: 999px;
    background: rgba(77, 159, 255, 0.1);
    color: #8fc3ff;
    font-size: 10px;
    letter-spacing: 0.04em;

    &.is-warning {
      background: rgba(245, 166, 35, 0.12);
      color: #f5a623;
    }

    &.is-danger {
      background: rgba(240, 71, 91, 0.12);
      color: #f0475b;
    }

    &.is-info {
      background: rgba(124, 139, 160, 0.12);
      color: #a8b4c3;
    }
  }

  &__text {
    color: $text-secondary;
    font-size: 12px;
    line-height: 1.35;
  }

  &__empty {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 42px;
    padding: 0 16px;
    color: $text-muted;
    font-size: 12px;
    border: 1px solid rgba(148, 163, 184, 0.12);
    border-radius: 999px;
    background: rgba(9, 14, 22, 0.84);
    backdrop-filter: blur(14px);
  }
}

@media (max-width: 1280px) {
  .event-bar {
    width: min(100%, calc(100% - 24px));

    &__body {
      grid-template-columns: 1fr;
      gap: 8px;
    }

    &__compact {
      grid-template-columns: auto auto auto minmax(0, 1fr);
    }

    &__compact-action {
      display: none;
    }
  }
}

@media (max-width: 860px) {
  .event-bar {
    width: calc(100% - 20px);

    &__compact {
      grid-template-columns: auto auto minmax(0, 1fr);
    }

    &__compact-time {
      display: none;
    }
  }
}

.bar-fade-enter-active,
.bar-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.bar-fade-enter-from,
.bar-fade-leave-to {
  opacity: 0;
  transform: translateY(4px);
}
</style>
