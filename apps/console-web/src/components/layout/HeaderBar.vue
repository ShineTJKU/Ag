<template>
  <header class="header-bar">
    <div class="header-bar__left">
      <div class="header-bar__logo">
        <svg
          viewBox="0 0 40 40"
          width="28"
          height="28"
        >
          <path
            d="M20 4 L34 12 L34 28 L20 36 L6 28 L6 12 Z"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linejoin="round"
          />
          <path
            d="M20 10 L28 14 L28 26 L20 30 L12 26 L12 14 Z"
            fill="currentColor"
            opacity="0.2"
          />
          <circle
            cx="20"
            cy="20"
            r="4"
            fill="currentColor"
          />
        </svg>
        <div class="header-bar__brand">
          <span class="header-bar__brand-name">AegisDrive</span>
          <span class="header-bar__brand-sub">{{ projectBranding.consoleTitle }}</span>
        </div>
      </div>
    </div>

    <div class="header-bar__center">
      <span class="header-bar__time">{{ currentTime }}</span>
    </div>

    <div class="header-bar__right">
      <div
        class="header-bar__chain"
        :class="{ 'is-online': chainOnline }"
      >
        <span class="header-bar__chain-dot" />
        <span>{{ chainOnline ? '链上' : '离线' }}</span>
      </div>
      <div
        v-if="authStore.isAuthenticated"
        class="header-bar__user"
      >
        <span class="header-bar__user-name">{{ authStore.displayName }}</span>
        <button
          class="header-bar__logout"
          @click="handleLogout"
        >
          退出
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth.store'
import { useChainStore } from '@/stores/chain.store'
import { projectBranding } from '@/config/projectBranding.config'
import { formatTime } from '@/utils/format'

const router = useRouter()
const authStore = useAuthStore()
const chainStore = useChainStore()

const currentTime = ref('')
let timer: ReturnType<typeof setInterval> | null = null

const chainOnline = computed(() => chainStore.status?.connected ?? false)

function updateTime() {
  currentTime.value = formatTime(new Date(), 'YYYY-MM-DD HH:mm:ss')
}

async function handleLogout() {
  await authStore.logout()
  router.push('/login')
}

onMounted(() => {
  updateTime()
  timer = setInterval(updateTime, 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.header-bar {
  width: 100%;
  height: 100%;
  @include flex(row, space-between, center);
  padding: 0 $spacing-lg;
  background: $bg-surface;
  border-bottom: 1px solid $border-color;

  &__left { @include flex(flex-start, center); }
  &__center { @include flex-center; }
  &__right { @include flex(flex-end, center); gap: $spacing-base; }

  &__logo {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    color: $color-primary;
  }

  &__brand {
    @include flex(column, center, flex-start);
    gap: 1px;
  }

  &__brand-name {
    font-size: $font-size-lg;
    font-weight: 700;
    letter-spacing: -0.3px;
    color: $text-primary;
  }

  &__brand-sub {
    font-size: $font-size-xs;
    color: $text-tertiary;
    letter-spacing: 0.2px;
  }

  &__time {
    font-family: $font-family-mono;
    font-size: $font-size-md;
    font-weight: 500;
    color: $text-secondary;
    letter-spacing: 0.5px;
  }

  &__chain {
    @include flex(row, flex-start, center);
    gap: 6px;
    padding: 4px 10px;
    font-size: $font-size-sm;
    color: $text-tertiary;
    background: $bg-raised;
    border: 1px solid $border-color;
    border-radius: $radius-full;

    &-dot {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: $color-danger;
    }

    &.is-online {
      color: $color-success;
      border-color: rgba(34, 197, 94, 0.2);
      .header-bar__chain-dot {
        background: $color-success;
      }
    }
  }

  &__user {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
  }

  &__user-name {
    font-size: $font-size-sm;
    color: $text-secondary;
  }

  &__logout {
    padding: 5px 12px;
    font-size: $font-size-sm;
    color: $text-tertiary;
    background: transparent;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    transition: all $transition-fast;

    &:hover {
      color: $color-danger;
      border-color: rgba(239, 68, 68, 0.3);
      background: $color-danger-muted;
    }
  }
}
</style>
