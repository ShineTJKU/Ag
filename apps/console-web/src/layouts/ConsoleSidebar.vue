<template>
  <nav
    class="console-sidebar"
    aria-label="主导航"
    @mouseleave="closeFlyout"
  >
    <!-- Icon Rail — 64px 宽 -->
    <div class="console-sidebar__rail">
      <!-- 品牌 Logo -->
      <div
        class="rail-brand"
        @click="navigateTo('/overview/dashboard')"
      >
        <svg
          viewBox="0 0 24 24"
          width="22"
          height="22"
        >
          <path
            d="M12 2 L21 7 L21 17 L12 22 L3 17 L3 7 Z"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            stroke-linejoin="round"
          />
          <circle
            cx="12"
            cy="12"
            r="2.4"
            fill="currentColor"
          />
        </svg>
      </div>

      <div class="rail-divider" />

      <!-- 导航图标 -->
      <button
        v-for="section in sections"
        :key="section.id"
        class="rail-icon"
        :class="{ 'is-active': isSectionActive(section), 'is-hovered': hoveredSection === section.id }"
        :title="section.label"
        :aria-label="section.label"
        type="button"
        @click="toggleFlyout(section)"
        @mouseenter="openFlyout(section)"
      >
        <AppIcon
          :name="section.icon"
          :size="19"
        />
        <span
          v-if="section.badge"
          class="rail-icon__badge"
        >{{ section.badge }}</span>
        <span
          v-if="section.dot"
          class="rail-icon__dot"
        />
      </button>

      <div class="rail-spacer" />

      <!-- 搜索 -->
      <button
        class="rail-icon rail-icon--search"
        title="搜索 (⌘K)"
        aria-label="搜索 (⌘K)"
        type="button"
        @click="$emit('openCommand')"
      >
        <AppIcon
          name="search"
          :size="17"
        />
        <span class="rail-icon__kbd">⌘K</span>
      </button>

      <!-- 用户 -->
      <div
        class="rail-user"
        :title="userName"
      >
        {{ initial }}
      </div>
    </div>

    <!-- Flyout 菜单面板 -->
    <Transition name="flyout-slide">
      <div
        v-if="activeSection"
        class="console-sidebar__flyout"
        @mouseenter="keepFlyout"
      >
        <header class="flyout-header">
          <AppIcon
            :name="activeSection.icon"
            :size="15"
          />
          <span>{{ activeSection.label }}</span>
        </header>

        <div class="flyout-items">
          <router-link
            v-for="item in activeSection.items"
            :key="item.id"
            :to="item.route"
            class="flyout-item"
            :class="{ 'is-active': isItemActive(item), 'is-external': item.external }"
            @click="selectItem(item)"
          >
            <AppIcon
              :name="item.icon"
              :size="15"
              class="flyout-item__icon"
            />
            <span class="flyout-item__label">{{ item.label }}</span>
            <span
              v-if="item.badge"
              class="flyout-item__badge"
            >{{ item.badge }}</span>
            <AppIcon
              v-if="item.external"
              name="external-link"
              :size="10"
              class="flyout-item__external"
            />
          </router-link>
        </div>

        <footer
          v-if="activeSection.footer"
          class="flyout-footer"
        >
          {{ activeSection.footer }}
        </footer>
      </div>
    </Transition>
  </nav>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import AppIcon from '@/components/common/AppIcon.vue'
import { useSceneStore } from '@/stores/scene.store'

defineEmits<{ openCommand: [] }>()

interface NavItem {
  id: string
  icon: string
  label: string
  route: string
  badge?: string | number
  external?: boolean
}

interface NavSection {
  id: string
  icon: string
  label: string
  items: NavItem[]
  footer?: string
  badge?: string | number
  dot?: boolean
}

const router = useRouter()
const route = useRoute()
const sceneStore = useSceneStore()
const hoveredSection = ref<string | null>(null)
const activeSectionId = ref<string | null>(null)
const flyoutLocked = ref(false)
const userName = ref('Admin')

const initial = computed(() => (userName.value || 'A').charAt(0).toUpperCase())

const sections: NavSection[] = [
  {
    id: 'overview',
    icon: 'layout-dashboard',
    label: '态势总览',
    items: [
      { id: 'dashboard', icon: 'monitor', label: '安全态势总览', route: '/overview/dashboard' },
      { id: 'health-summary', icon: 'heart-pulse', label: '运营健康', route: '/overview/health' },
    ],
    footer: 'AegisDrive v2.0'
  },
  {
    id: 'assets',
    icon: 'car',
    label: '资产接入',
    items: [
      { id: 'fleet-overview', icon: 'car', label: '车辆资产', route: '/ops/fleet' },
      { id: 'gateway-management', icon: 'shield', label: '网关实例', route: '/ops/gateways' },
    ],
  },
  {
    id: 'business',
    icon: 'activity',
    label: '业务运营',
    items: [
      { id: 'ota', icon: 'cloud-download', label: 'OTA 可信升级', route: '/ops/ota/releases' },
      { id: 'digital-key', icon: 'key', label: '数字钥匙', route: '/ops/digital-key' },
      { id: 'v2x', icon: 'activity', label: 'V2X 信任处置', route: '/ops/v2x' },
    ],
  },
  {
    id: 'audit',
    icon: 'file-search',
    label: '证据与审计',
    items: [
      { id: 'evidence', icon: 'file-search', label: 'Evidence Timeline', route: '/audit/evidence' },
      { id: 'unified-audit', icon: 'file-text', label: 'Unified Audit', route: '/audit/unified' },
      { id: 'entity-panorama', icon: 'scan', label: 'Entity Panorama', route: '/audit/entity' },
      { id: 'logs-center', icon: 'file-text', label: 'Merkle Verification', route: '/audit/logs' },
    ],
  },
  {
    id: 'governance',
    icon: 'link',
    label: '链上治理',
    items: [
      { id: 'governance-chain', icon: 'shield', label: '业务实体信誉', route: '/infra/governance' },
      { id: 'besu', icon: 'server', label: 'Besu 节点状态', route: '/infra/besu' },
    ],
  },
  {
    id: 'settings',
    icon: 'settings',
    label: '系统设置',
    items: [
      { id: 'admin', icon: 'users', label: '用户管理', route: '/infra/users' },
    ],
  },
]

const activeSection = computed(() => {
  if (!activeSectionId.value) return null
  return sections.find(s => s.id === activeSectionId.value) ?? null
})

function isSectionActive(section: NavSection): boolean {
  return section.items.some(item => route.path.startsWith(item.route))
}

function isItemActive(item: NavItem): boolean {
  return route.path === item.route || (item.route !== '/overview/dashboard' && route.path.startsWith(item.route))
}

function openFlyout(section: NavSection) {
  hoveredSection.value = section.id
  if (!flyoutLocked.value) {
    activeSectionId.value = section.id
  }
}

function toggleFlyout(section: NavSection) {
  if (activeSectionId.value === section.id && flyoutLocked.value) {
    closeFlyout()
    return
  }
  activeSectionId.value = section.id
  flyoutLocked.value = true
  hoveredSection.value = section.id
}

function keepFlyout() {
  flyoutLocked.value = true
}

function closeFlyout() {
  flyoutLocked.value = false
  hoveredSection.value = null
  setTimeout(() => {
    if (!flyoutLocked.value) {
      activeSectionId.value = null
    }
  }, 200)
}

function selectItem(item: NavItem) {
  if (item.id === 'dashboard') {
    sceneStore.setDemoMode('ota')
  }
}

function navigateTo(path: string) {
  router.push(path)
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.console-sidebar {
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  z-index: 60;
  display: flex;
  pointer-events: none;

  &__rail {
    pointer-events: auto;
    width: 64px;
    height: 100%;
    @include flex(column, flex-start, center);
    gap: 3px;
    padding: 16px 0;
    background: $bg-base;
    border-right: 1px solid $border-color;
    font-family: $font-family;
  }

  &__flyout {
    pointer-events: auto;
    width: 232px;
    height: 100%;
    @include flex(column, flex-start, stretch);
    background: $bg-surface;
    border-right: 1px solid $border-color;
    box-shadow: $shadow-lg;
    overflow: hidden;
  }
}

// ===== Rail — 64px 系统 =====
.rail-brand {
  @include flex-center;
  width: 40px;
  height: 40px;
  color: #fff;
  background: $gradient-accent;
  border-radius: $radius-md;
  margin-bottom: 10px;
  cursor: pointer;
  transition: color $transition-fast, background $transition-fast, border-color $transition-fast, box-shadow $transition-fast;
  box-shadow: 0 4px 14px $color-primary-glow;

  &:hover {
    transform: scale(1.06);
    box-shadow: 0 6px 20px $color-primary-glow;
  }
}

.rail-divider {
  width: 28px;
  height: 1px;
  background: $border-color;
  margin: 4px 0 10px;
}

.rail-icon {
  position: relative;
  @include flex-center;
  width: 40px;
  height: 40px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: $radius-md;
  color: $text-tertiary;
  cursor: pointer;
  transition: color 200ms cubic-bezier(0.4, 0, 0.2, 1), background 200ms cubic-bezier(0.4, 0, 0.2, 1), border-color 200ms cubic-bezier(0.4, 0, 0.2, 1);

  &:hover {
    color: $text-primary;
    background: $bg-hover;
    border-color: $border-color;
  }

  &.is-active {
    color: $color-primary;
    background: $color-primary-muted;
    border-color: rgba($color-primary, 0.25);
    box-shadow: 0 0 14px $color-primary-glow;
  }

  &.is-hovered {
    color: $color-primary;
    background: $color-primary-muted;
    border-color: rgba($color-primary, 0.2);
  }

  &__badge {
    position: absolute;
    top: 2px;
    right: 2px;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    @include flex-center;
    background: $color-danger;
    color: #fff;
    font-size: 9px;
    font-weight: 700;
    border-radius: 8px;
    line-height: 1;
    box-shadow: 0 0 0 2px $bg-base;
  }

  &__dot {
    position: absolute;
    top: 7px;
    right: 7px;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: $color-danger;
    box-shadow: 0 0 0 2px $bg-base;
  }

  &__kbd {
    position: absolute;
    bottom: 2px;
    right: 3px;
    font-family: $font-family-mono;
    font-size: 7px;
    color: $text-muted;
    letter-spacing: 0.04em;
    line-height: 1;
  }

  &--search {
    margin-top: 4px;
  }
}

.rail-spacer {
  flex: 1;
}

.rail-user {
  @include flex-center;
  width: 36px;
  height: 36px;
  color: #fff;
  background: $gradient-accent;
  border-radius: 50%;
  font-size: 13px;
  font-weight: 700;
  margin-top: 10px;
  cursor: pointer;
  transition: transform $transition-fast, box-shadow $transition-fast;
  box-shadow: 0 2px 10px $color-primary-glow;

  &:hover {
    transform: scale(1.08);
    box-shadow: 0 4px 16px $color-primary-glow;
  }
}

// ===== Flyout =====
.flyout-header {
  @include flex(row, flex-start, center);
  gap: 10px;
  padding: 18px 18px 14px;
  color: $text-primary;
  font-size: 14px;
  font-weight: 600;
  border-bottom: 1px solid $border-color;
}

.flyout-items {
  flex: 1;
  overflow-y: auto;
  @include custom-scrollbar;
  padding: 8px 10px;
  @include flex(column, flex-start, stretch);
  gap: 2px;
}

.flyout-item {
  @include flex(row, flex-start, center);
  gap: 12px;
  padding: 10px 14px;
  color: $text-secondary;
  font-size: 13px;
  font-weight: 450;
  border-radius: $radius-sm;
  text-decoration: none;
  transition: color 140ms ease, background 140ms ease;
  cursor: pointer;
  position: relative;

  &:hover {
    color: $text-primary;
    background: $bg-hover;
  }

  &.is-active, &.router-link-active {
    color: $color-primary;
    background: $color-primary-muted;

    &::before {
      content: '';
      position: absolute;
      left: -10px;
      top: 50%;
      transform: translateY(-50%);
      width: 3px;
      height: 18px;
      background: $color-primary;
      border-radius: 0 2px 2px 0;
    }
  }

  &__icon {
    flex-shrink: 0;
    opacity: 0.7;
    .is-active &, .router-link-active & { opacity: 1; }
  }

  &__label {
    flex: 1;
    @include text-ellipsis(1);
  }

  &__badge {
    font-family: $font-family-mono;
    font-size: 10px;
    font-weight: 600;
    padding: 2px 7px;
    background: $color-primary-muted;
    color: $color-primary;
    border-radius: $radius-full;
    flex-shrink: 0;
  }

  &__external {
    flex-shrink: 0;
    opacity: 0.35;
  }
}

.flyout-footer {
  padding: 12px 18px;
  font-size: 11px;
  color: $text-muted;
  border-top: 1px solid $border-color;
  font-family: $font-family-mono;
  letter-spacing: 0.03em;
}

// Flyout 滑动过渡
.flyout-slide-enter-active {
  transition: transform 220ms cubic-bezier(0.16, 1, 0.3, 1), opacity 220ms cubic-bezier(0.16, 1, 0.3, 1);
}
.flyout-slide-leave-active {
  transition: transform 160ms ease-in, opacity 160ms ease-in;
}
.flyout-slide-enter-from {
  opacity: 0;
  transform: translateX(-12px);
}
.flyout-slide-leave-to {
  opacity: 0;
  transform: translateX(-8px);
}
</style>
