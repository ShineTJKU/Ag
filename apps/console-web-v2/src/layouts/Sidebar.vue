<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'

defineProps<{ collapsed: boolean }>()
const emit = defineEmits<{ toggle: [] }>()
const route = useRoute()

const navItems = [
  { label: 'Overview', route: '/overview', icon: 'overview' },
  { label: 'Vehicles', route: '/vehicles', icon: 'vehicles' },
  { label: 'Tasks', route: '/tasks', icon: 'tasks' },
  { label: 'Monitoring', route: '/monitoring', icon: 'monitoring' },
  { label: 'Security Operations', route: '/security', icon: 'security' },
  { label: 'Evidence', route: '/evidence', icon: 'evidence' },
  { label: 'Chain / Network', route: '/chain', icon: 'chain' }
] as const

const activeRoute = computed(() => route.path)

function isActive(path: string): boolean {
  return activeRoute.value === path
}
</script>

<template>
  <aside
    class="sidebar"
    :class="{ 'is-collapsed': collapsed }"
    aria-label="Primary navigation"
  >
    <div class="sidebar__brand">
      <div class="brand-mark" aria-hidden="true">
        <AppIcon name="shield" :size="23" />
      </div>
      <div class="sidebar__brand-copy">
        <strong>AegisDrive</strong>
        <span>CONSOLE V2</span>
      </div>
    </div>

    <div class="sidebar__rule" />

    <nav class="sidebar__nav">
      <RouterLink
        v-for="item in navItems"
        :key="item.route"
        :to="item.route"
        class="sidebar__link"
        :class="{ 'is-active': isActive(item.route) }"
        :aria-label="item.label"
        :title="collapsed ? item.label : undefined"
      >
        <AppIcon :name="item.icon" :size="18" />
        <span class="sidebar__link-label">{{ item.label }}</span>
        <span class="sidebar__tooltip" aria-hidden="true">{{ item.label }}</span>
      </RouterLink>
    </nav>

    <div class="sidebar__footer">
      <div class="sidebar__footer-note">
        <span class="sidebar__status-dot" aria-hidden="true" />
        <span>V2 candidate · M0</span>
      </div>
      <button
        class="sidebar__toggle"
        type="button"
        :aria-label="collapsed ? 'Expand navigation' : 'Collapse navigation'"
        @click="emit('toggle')"
      >
        <AppIcon :name="collapsed ? 'chevron-right' : 'chevron-left'" :size="16" />
        <span v-if="!collapsed">Collapse</span>
      </button>
    </div>
  </aside>
</template>

<style>
.sidebar {
  position: fixed;
  z-index: var(--z-shell);
  top: 0;
  bottom: 0;
  left: 0;
  display: flex;
  width: var(--sidebar-expanded);
  flex-direction: column;
  padding: 1.15rem 0.85rem 0.9rem;
  overflow: visible;
  background: linear-gradient(180deg, rgba(5, 14, 25, 0.98), rgba(5, 11, 20, 0.98));
  border-right: var(--border-thin) solid var(--color-border);
  transition: width var(--motion-base) var(--motion-ease);
}

.sidebar.is-collapsed { width: var(--sidebar-collapsed); padding-inline: 0.65rem; }

.sidebar__brand {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  min-height: 2.75rem;
  padding-inline: 0.45rem;
}

.brand-mark {
  display: grid;
  width: 2.15rem;
  height: 2.15rem;
  flex: 0 0 auto;
  place-items: center;
  color: #03111a;
  background: linear-gradient(145deg, var(--color-cyan), var(--color-blue));
  border-radius: 0.65rem;
  box-shadow: 0 0 1.4rem rgba(22, 216, 255, 0.2);
}

.sidebar__brand-copy { display: grid; gap: 0.12rem; min-width: 0; }
.sidebar__brand-copy strong { color: var(--color-text); font-size: 0.98rem; letter-spacing: -0.03em; white-space: nowrap; }
.sidebar__brand-copy span { color: var(--color-cyan); font-size: 0.53rem; font-weight: var(--weight-bold); letter-spacing: 0.14em; white-space: nowrap; }
.sidebar.is-collapsed .sidebar__brand-copy { display: none; }
.sidebar.is-collapsed .sidebar__brand { justify-content: center; padding-inline: 0; }

.sidebar__rule { height: 1px; margin: 1rem 0 0.85rem; background: var(--color-border); }
.sidebar__nav { display: grid; gap: 0.2rem; }

.sidebar__link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 2.7rem;
  padding: 0 0.75rem;
  color: var(--color-text-muted);
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  transition: color var(--motion-fast) ease, background var(--motion-fast) ease, border-color var(--motion-fast) ease;
}

.sidebar__link:hover,
.sidebar__link:focus-visible { color: var(--color-text); background: rgba(125, 180, 224, 0.07); border-color: var(--color-border); }
.sidebar__link.is-active { color: var(--color-cyan); background: rgba(22, 216, 255, 0.1); border-color: rgba(22, 216, 255, 0.18); }
.sidebar__link.is-active::before { position: absolute; top: 0.55rem; bottom: 0.55rem; left: -0.88rem; width: 2px; background: var(--color-cyan); border-radius: 2px; box-shadow: var(--glow-cyan); content: ''; }
.sidebar.is-collapsed .sidebar__link { justify-content: center; padding: 0; }
.sidebar__link-label { overflow: hidden; font-size: var(--text-body); font-weight: var(--weight-medium); text-overflow: ellipsis; white-space: nowrap; }
.sidebar.is-collapsed .sidebar__link-label { display: none; }
.sidebar__tooltip { position: absolute; top: 50%; left: calc(100% + 0.8rem); z-index: var(--z-overlay); padding: 0.45rem 0.6rem; color: var(--color-text); background: var(--color-surface-raised); border: 1px solid var(--color-border-strong); border-radius: var(--radius-sm); box-shadow: var(--shadow-float); font-size: var(--text-meta); opacity: 0; pointer-events: none; transform: translateY(-50%) translateX(-0.25rem); transition: opacity var(--motion-fast) ease, transform var(--motion-fast) ease; white-space: nowrap; }
.sidebar.is-collapsed .sidebar__link:hover .sidebar__tooltip,
.sidebar.is-collapsed .sidebar__link:focus-visible .sidebar__tooltip { opacity: 1; transform: translateY(-50%) translateX(0); }

.sidebar__footer { display: grid; gap: 0.7rem; margin-top: auto; padding-top: 0.8rem; border-top: 1px solid var(--color-border); }
.sidebar__footer-note { display: flex; align-items: center; gap: 0.45rem; padding: 0 0.4rem; color: var(--color-text-faint); font-size: var(--text-micro); white-space: nowrap; }
.sidebar__status-dot { width: 0.35rem; height: 0.35rem; flex: 0 0 auto; background: var(--color-cyan); border-radius: 50%; box-shadow: 0 0 0 3px rgba(22, 216, 255, 0.09); }
.sidebar.is-collapsed .sidebar__footer-note { justify-content: center; padding: 0; }
.sidebar.is-collapsed .sidebar__footer-note span:last-child { display: none; }
.sidebar__toggle { display: flex; align-items: center; justify-content: center; gap: 0.45rem; min-height: 2.25rem; color: var(--color-text-faint); background: transparent; border: 1px solid transparent; border-radius: var(--radius-md); font-size: var(--text-meta); transition: color var(--motion-fast) ease, background var(--motion-fast) ease; }
.sidebar__toggle:hover { color: var(--color-text); background: rgba(125, 180, 224, 0.07); }

@media (max-width: 820px) {
  .sidebar, .sidebar.is-collapsed { top: auto; right: 0; bottom: 0; display: block; width: auto; height: 4.2rem; padding: 0.45rem; border-top: 1px solid var(--color-border); border-right: 0; }
  .sidebar__brand, .sidebar__rule, .sidebar__footer { display: none; }
  .sidebar__nav { display: flex; justify-content: space-between; height: 100%; gap: 0.2rem; }
  .sidebar__link, .sidebar.is-collapsed .sidebar__link { min-width: 2.4rem; flex: 1; justify-content: center; padding: 0; }
  .sidebar__link-label { display: none; }
  .sidebar__link.is-active::before { top: auto; right: 30%; bottom: -0.45rem; left: 30%; width: auto; height: 2px; }
}
</style>

