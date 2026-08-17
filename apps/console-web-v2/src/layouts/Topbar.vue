<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'
import { authSession } from '@/auth/session'

const route = useRoute()
const router = useRouter()
const title = computed(() => String(route.meta.title ?? 'Overview'))
const identity = computed(() => authSession.user.value?.display_name || authSession.user.value?.username || 'Authenticated user')
const identityInitials = computed(() => identity.value.slice(0, 2).toUpperCase())

async function logout() {
  await authSession.logout()
  await router.replace({ name: 'login' })
}
</script>

<template>
  <header class="topbar">
    <div class="topbar__context">
      <span class="topbar__context-label">AEGISDRIVE / CONSOLE V2</span>
      <span class="topbar__separator" aria-hidden="true">/</span>
      <span class="topbar__page">{{ title }}</span>
    </div>
    <div class="topbar__controls">
      <button class="topbar__control topbar__control--static" type="button" disabled title="Scope binding will be connected in a later milestone">
        <AppIcon name="globe" :size="15" />
        <span>Global scope</span>
        <AppIcon name="chevron-down" :size="13" />
      </button>
      <button class="topbar__control topbar__control--static" type="button" disabled title="Time range binding will be connected in a later milestone">
        <AppIcon name="calendar" :size="15" />
        <span>24 hour window</span>
        <AppIcon name="chevron-down" :size="13" />
      </button>
      <button class="topbar__icon-button" type="button" aria-label="Notifications" disabled title="Notifications unavailable until backend binding">
        <AppIcon name="bell" :size="17" />
      </button>
      <button class="topbar__icon-button" type="button" aria-label="Help" disabled title="Help unavailable in M0">
        <AppIcon name="help" :size="17" />
      </button>
      <div class="topbar__account" aria-label="Current authenticated account">
        <span class="topbar__avatar">{{ identityInitials }}</span>
        <span class="topbar__account-copy"><strong>{{ identity }}</strong><small>authenticated operator</small></span>
        <button class="topbar__logout" type="button" @click="logout">Sign out</button>
      </div>
    </div>
  </header>
</template>

<style>
.topbar { position: sticky; z-index: 5; top: 0; display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); min-height: var(--topbar-height); padding: 0 clamp(1rem, 2.3vw, 2.75rem); background: rgba(5, 11, 20, 0.82); border-bottom: 1px solid var(--color-border); backdrop-filter: blur(18px); }
.topbar__context, .topbar__controls, .topbar__account, .topbar__control, .topbar__icon-button { display: flex; align-items: center; }
.topbar__context { min-width: 0; gap: 0.7rem; }
.topbar__context-label { color: var(--color-text-faint); font-family: var(--font-mono); font-size: var(--text-micro); letter-spacing: 0.08em; white-space: nowrap; }
.topbar__separator { color: var(--color-border-strong); }
.topbar__page { overflow: hidden; color: var(--color-text); font-size: var(--text-body); font-weight: var(--weight-semibold); text-overflow: ellipsis; white-space: nowrap; }
.topbar__controls { justify-content: flex-end; gap: 0.45rem; }
.topbar__control { gap: 0.45rem; min-height: 2.2rem; padding: 0 0.7rem; color: var(--color-text-muted); background: rgba(10, 24, 40, 0.78); border: 1px solid var(--color-border); border-radius: var(--radius-md); font-size: var(--text-meta); white-space: nowrap; }
.topbar__control--static { cursor: not-allowed; opacity: 0.88; }
.topbar__icon-button { width: 2.2rem; height: 2.2rem; justify-content: center; color: var(--color-text-muted); background: transparent; border: 1px solid var(--color-border); border-radius: var(--radius-md); cursor: not-allowed; opacity: 0.68; }
.topbar__account { gap: 0.5rem; margin-left: 0.35rem; padding-left: 0.7rem; border-left: 1px solid var(--color-border); }
.topbar__avatar { display: grid; width: 2rem; height: 2rem; place-items: center; color: #04131c; background: linear-gradient(145deg, var(--color-cyan), var(--color-teal)); border-radius: 0.6rem; font-family: var(--font-mono); font-size: 0.56rem; font-weight: var(--weight-bold); }
.topbar__account-copy { display: grid; gap: 0.05rem; }
.topbar__account-copy strong { color: var(--color-text-secondary); font-size: var(--text-meta); font-weight: var(--weight-semibold); }
.topbar__account-copy small { color: var(--color-text-faint); font-size: var(--text-micro); }
.topbar__logout { margin-left: 0.35rem; padding: 0.32rem 0.5rem; color: var(--color-text-muted); background: transparent; border: 1px solid var(--color-border); border-radius: var(--radius-sm); font-size: var(--text-micro); cursor: pointer; }
.topbar__logout:hover { color: var(--color-text); border-color: var(--color-border-strong); }

@media (max-width: 980px) { .topbar__context-label, .topbar__account-copy, .topbar__control span { display: none; } .topbar__control { padding: 0 0.58rem; } }
@media (max-width: 640px) { .topbar { padding-inline: 0.8rem; } .topbar__controls { gap: 0.25rem; } .topbar__control { display: none; } }
</style>
