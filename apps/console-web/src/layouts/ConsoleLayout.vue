<template>
  <div class="console-layout">
    <ConsoleSidebar />

    <div class="console-layout__main">
      <header class="console-topbar">
        <div class="console-topbar__accent" />

        <div class="console-topbar__left">
          <div class="topbar-brand">
            <span class="topbar-brand__name">AegisDrive</span>
            <span class="topbar-brand__sep">/</span>
            <span class="topbar-brand__page">{{ isDashboard ? '控制台' : currentPageTitle }}</span>
          </div>
        </div>

        <div class="console-topbar__center">
          <div class="topbar-system-status">
            <span
              class="topbar-system-status__label"
              :class="systemStatusClass"
            >{{ systemStatusLabel }}</span>
            <span class="topbar-system-status__sep">·</span>
            <span
              class="topbar-system-status__tag"
              :class="`is-${gwTone}`"
            >Gateway {{ gwDisplay }}</span>
            <span class="topbar-system-status__sep">·</span>
            <span
              class="topbar-system-status__tag"
              :class="`is-${chainTone}`"
            >{{ chainDisplay }}</span>
            <span class="topbar-system-status__sep">·</span>
            <span
              class="topbar-system-status__tag"
              :class="`is-${evTone}`"
            >Evidence {{ evDisplay }}</span>
            <span class="topbar-system-status__sep">·</span>
            <span class="topbar-system-status__mono">{{ besuBlockDisplay }}</span>
          </div>
        </div>

        <div class="console-topbar__right">
          <div class="topbar-user">
            <span class="topbar-user__avatar">{{ userInitial }}</span>
            <span class="topbar-user__name">{{ userName }}</span>
            <button
              class="topbar-user__logout"
              title="退出登录"
              @click="handleLogout"
            >
              <AppIcon
                name="log-out"
                :size="14"
              />
            </button>
          </div>
        </div>
      </header>

      <div class="console-layout__content">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'
import ConsoleSidebar from '@/layouts/ConsoleSidebar.vue'
import { useAuthStore } from '@/stores/auth.store'
import { useDashboardStore } from '@/stores/dashboard.store'
import { SYSTEM_STATUS_LABELS } from '@/utils/status'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const ds = useDashboardStore()

const isDashboard = computed(() => route.path.startsWith('/dashboard'))
const currentPageTitle = computed(() => (route.meta.title as string | undefined) || '控制台')
const userName = computed(() => authStore.displayName || authStore.user?.username || 'Admin')
const userInitial = computed(() => (userName.value || 'A').charAt(0).toUpperCase())

const systemStatusLabel = computed(() => SYSTEM_STATUS_LABELS[ds.systemStatus] || '系统待检')
const systemStatusClass = computed(() => ({
  'is-ok': ds.systemStatus === 'READY',
  'is-warn': ds.systemStatus === 'WARN',
  'is-degraded': ds.systemStatus === 'DEGRADED',
}))

const gwTone = computed(() => {
  if (!ds.gatewayDiagnostic.reachable) return 'danger'
  if (ds.gatewayDiagnostic.healthDegraded) return 'warning'
  return 'success'
})
const gwDisplay = computed(() => {
  const diagnostic = ds.gatewayDiagnostic
  if (!diagnostic.reachable) return 'OFFLINE'
  if (diagnostic.healthDegraded) return `${diagnostic.profileSource || 'ONLINE'} · WARN`
  return diagnostic.profileSource || 'ONLINE'
})

const chainTone = computed(() => {
  const summary = ds.chainSummary
  if (!summary.reachable) return 'danger'
  if (summary.partial || !summary.validatorsHealthy) return 'warning'
  return 'success'
})
const chainDisplay = computed(() => {
  const summary = ds.chainSummary
  if (!summary.reachable) return 'BESU OFFLINE'
  if (summary.latestBlockNumber && (summary.validatorsCount ?? 0) > 0) return `QBFT ${summary.validatorsCount}`
  if (summary.latestBlockNumber) return 'Validators 未加载'
  return '区块未加载'
})
const besuBlockDisplay = computed(() => {
  const block = ds.chainSummary.latestBlockNumber
  if (block == null || block <= 0) return 'Besu --'
  return `Besu #${block}`
})

const evTone = computed(() => {
  if (ds.evidenceDiagnostic.pendingReceiptCount > 0 || ds.evidenceDiagnostic.pendingCount > 0) return 'warning'
  if (ds.evidenceDiagnostic.anchoredCount > 0) return 'success'
  return 'neutral'
})
const evDisplay = computed(() => {
  if (ds.evidenceDiagnostic.pendingReceiptCount > 0) return 'PENDING_RECEIPT'
  if (ds.evidenceDiagnostic.pendingCount > 0) return `${ds.evidenceDiagnostic.pendingCount} 待锚定`
  if (ds.evidenceDiagnostic.anchoredCount > 0) return '正常'
  if (ds.evidenceDiagnostic.acceptanceIncomplete) return '回执未完成'
  return '暂无数据'
})

async function handleLogout() {
  await authStore.logout()
  router.push('/login')
}

onMounted(() => {
  if (isDashboard.value && !ds.lastUpdatedAt) {
    ds.refresh()
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.console-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  background: $bg-base;
  overflow: hidden;
  font-family: $font-family;

  &__main {
    flex: 1;
    margin-left: 64px;
    display: flex;
    flex-direction: column;
    min-width: 0;
    background: $bg-base;
  }

  &__content {
    flex: 1;
    overflow: hidden;
    position: relative;
  }
}

.console-topbar {
  position: relative;
  height: 56px;
  flex-shrink: 0;
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 16px;
  padding: 0 24px;
  background: $bg-surface;
  border-bottom: 1px solid $border-color;
  z-index: 30;

  &__accent {
    position: absolute;
    inset: 0 0 auto 0;
    height: 2px;
    background: linear-gradient(90deg, #4d9fff 0%, #26d969 50%, #f5a623 100%);
    opacity: 0.8;
  }

  &__left,
  &__right {
    display: flex;
    align-items: center;
  }

  &__center {
    display: flex;
    justify-content: center;
    min-width: 0;
  }
}

.topbar-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;

  &__name {
    color: $text-primary;
    font-size: 16px;
    font-weight: 700;
    letter-spacing: 0.02em;
  }

  &__sep,
  &__page {
    color: $text-tertiary;
    font-size: 13px;
  }
}

.topbar-system-status {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: 11px;
  flex-wrap: wrap;

  &__label {
    font-weight: 700;
    &.is-ok { color: $color-success; }
    &.is-warn { color: $color-warning; }
    &.is-degraded { color: $color-danger; }
  }

  &__sep {
    color: $text-disabled;
    font-size: 8px;
  }

  &__tag {
    padding: 2px 8px;
    border-radius: 999px;
    font-family: $font-family-mono;
    font-size: 10px;
    font-weight: 700;

    &.is-success {
      color: $color-success;
      background: rgba($color-success, 0.1);
    }

    &.is-warning {
      color: $color-warning;
      background: rgba($color-warning, 0.12);
    }

    &.is-danger {
      color: $color-danger;
      background: rgba($color-danger, 0.12);
    }

    &.is-neutral {
      color: $text-tertiary;
      background: rgba($text-tertiary, 0.1);
    }
  }

  &__mono {
    color: $text-primary;
    font-family: $font-family-mono;
    font-size: 12px;
    font-weight: 700;
  }
}

.topbar-user {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-left: 10px;
  border-left: 1px solid $border-subtle;

  &__avatar {
    width: 28px;
    height: 28px;
    border-radius: 999px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(135deg, rgba(77, 159, 255, 0.2), rgba(38, 217, 105, 0.18));
    color: $text-primary;
    font-size: 12px;
    font-weight: 700;
  }

  &__name {
    color: $text-secondary;
    font-size: 13px;
  }

  &__logout {
    appearance: none;
    border: 0;
    background: transparent;
    width: 30px;
    height: 30px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: $text-secondary;

    &:hover {
      background: $bg-hover;
      color: $text-primary;
    }
  }
}

@media (max-width: 1200px) {
  .console-topbar {
    grid-template-columns: 1fr;
    height: auto;
    padding: 10px 16px;
  }

  .console-topbar__center {
    justify-content: flex-start;
  }

  .console-topbar__right {
    justify-content: flex-end;
  }
}
</style>
