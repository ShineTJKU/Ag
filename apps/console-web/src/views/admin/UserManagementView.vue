<template>
  <DashboardLayout>
    <template #left>
      <div class="user-mgmt__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">&#8249;</span>
            <span>返回监控中心</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="refreshing"
            @click="onRefresh"
          >
            <span
              class="refresh-btn__icon"
              :class="{ 'is-spinning': refreshing }"
            >&#8635;</span>
            <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <PanelCard
          title="用户概览"
          :extra="loading ? '加载中' : '实时'"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else
            class="summary-grid"
          >
            <div class="summary-item">
              <span class="summary-item__label">总用户数</span>
              <span class="summary-item__value">{{ users.length }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">活跃用户</span>
              <span class="summary-item__value summary-item__value--success">{{ activeUserCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">已禁用</span>
              <span class="summary-item__value summary-item__value--warning">{{ disabledUserCount }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">角色数</span>
              <span class="summary-item__value">{{ roles.length }}</span>
            </div>
          </div>
        </PanelCard>

        <PanelCard
          title="角色列表"
          :extra="`${roles.length} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="roles.length"
            class="role-list"
          >
            <div
              v-for="role in roles"
              :key="role.id"
              class="role-list__item"
            >
              <span class="role-list__code">{{ role.role_code }}</span>
              <span class="role-list__name">{{ role.role_name }}</span>
              <span
                class="status-badge"
                :style="{ color: role.status === 'ACTIVE' ? '#22C55E' : '#888', borderColor: role.status === 'ACTIVE' ? 'rgba(34,197,94,0.4)' : 'rgba(136,136,136,0.4)' }"
              >
                {{ role.status === 'ACTIVE' ? '活跃' : '停用' }}
              </span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无角色数据
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="user-mgmt__center">
        <PanelCard
          title="用户列表"
          :extra="`${filteredUsers.length} 个`"
        >
          <div class="filter-row">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              class="filter-tab"
              :class="{ 'is-active': activeFilter === tab.value }"
              @click="activeFilter = tab.value"
            >
              {{ tab.label }}
            </button>
            <button
              class="action-btn action-btn--create"
              @click="showCreateForm = !showCreateForm"
            >
              {{ showCreateForm ? '取消' : '+ 创建用户' }}
            </button>
          </div>

          <div
            v-if="showCreateForm"
            class="create-form"
          >
            <div class="create-form__row">
              <input
                v-model="newUser.username"
                class="form-input"
                placeholder="用户名"
              >
              <input
                v-model="newUser.password"
                type="password"
                class="form-input"
                placeholder="密码"
              >
            </div>
            <div class="create-form__row">
              <input
                v-model="newUser.display_name"
                class="form-input"
                placeholder="显示名称（可选）"
              >
              <input
                v-model="newUser.email"
                class="form-input"
                placeholder="邮箱（可选）"
              >
            </div>
            <button
              class="action-btn action-btn--submit"
              :disabled="creating"
              @click="onCreateUser"
            >
              {{ creating ? '创建中...' : '确认创建' }}
            </button>
          </div>

          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="filteredUsers.length"
            class="user-table"
          >
            <div class="user-table__head">
              <span class="user-table__col user-table__col--id">ID</span>
              <span class="user-table__col user-table__col--username">用户名</span>
              <span class="user-table__col user-table__col--name">显示名称</span>
              <span class="user-table__col user-table__col--email">邮箱</span>
              <span class="user-table__col user-table__col--status">状态</span>
              <span class="user-table__col user-table__col--login">最近登录</span>
              <span class="user-table__col user-table__col--actions">操作</span>
            </div>
            <div class="user-table__body">
              <div
                v-for="user in filteredUsers"
                :key="user.id"
                class="user-table__row"
              >
                <span class="user-table__col user-table__col--id">{{ user.id }}</span>
                <span
                  class="user-table__col user-table__col--username"
                  :title="user.username"
                >{{ user.username }}</span>
                <span class="user-table__col user-table__col--name">{{ user.display_name || '--' }}</span>
                <span class="user-table__col user-table__col--email">{{ user.email || '--' }}</span>
                <span class="user-table__col user-table__col--status">
                  <span
                    class="status-badge"
                    :style="{ color: user.status === 'ACTIVE' ? '#22C55E' : '#EF4444', borderColor: user.status === 'ACTIVE' ? 'rgba(34,197,94,0.4)' : 'rgba(239,68,68,0.4)' }"
                  >
                    {{ user.status === 'ACTIVE' ? '活跃' : '禁用' }}
                  </span>
                </span>
                <span class="user-table__col user-table__col--login">{{ formatTime(user.last_login_at) || '从未' }}</span>
                <span class="user-table__col user-table__col--actions">
                  <button
                    v-if="user.status === 'ACTIVE'"
                    class="mini-btn mini-btn--warn"
                    :disabled="togglingId === user.id || deletingId === user.id"
                    @click="onToggleStatus(user, 'DISABLED')"
                  >禁用</button>
                  <button
                    v-else
                    class="mini-btn mini-btn--ok"
                    :disabled="togglingId === user.id || deletingId === user.id"
                    @click="onToggleStatus(user, 'ACTIVE')"
                  >启用</button>
                  <button
                    class="mini-btn mini-btn--delete"
                    :disabled="togglingId === user.id || deletingId === user.id"
                    @click="onConfirmDelete(user)"
                  >
                    {{ deletingId === user.id ? '删除中...' : '删除' }}
                  </button>
                </span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无用户数据
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="user-mgmt__right">
        <PanelCard
          title="权限列表"
          :extra="`${permissions.length} 项`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="permissions.length"
            class="perm-list"
          >
            <div
              v-for="perm in permissions"
              :key="perm.id"
              class="perm-list__item"
            >
              <span class="perm-list__code">{{ perm.permission_code }}</span>
              <span class="perm-list__scope">{{ perm.scope }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无权限数据
          </div>
        </PanelCard>

        <PanelCard title="操作提示">
          <div class="hint-box">
            <p>- 创建用户需填写用户名和密码</p>
            <p>- 禁用用户后该用户无法登录</p>
            <p>- 重新启用可恢复登录能力</p>
            <p>- 权限由角色绑定决定</p>
            <p>- 删除用户不可恢复，请谨慎操作</p>
          </div>
        </PanelCard>

        <!-- 删除确认弹窗 -->
        <Teleport to="body">
          <transition name="modal-fade">
            <div
              v-if="showDeleteConfirm"
              class="delete-overlay"
              @click.self="showDeleteConfirm = false"
            >
              <div class="delete-modal">
                <h3 class="delete-modal__title">
                  确认删除用户
                </h3>
                <p class="delete-modal__body">
                  即将删除用户 <strong>{{ deleteTarget?.username }}</strong> (ID: {{ deleteTarget?.id }})。<br>
                  此操作不可恢复，该用户的所有数据将被永久移除。
                </p>
                <div class="delete-modal__actions">
                  <button
                    class="action-btn action-btn--cancel"
                    @click="showDeleteConfirm = false"
                  >
                    取消
                  </button>
                  <button
                    class="action-btn action-btn--danger"
                    :disabled="deletingId !== null"
                    @click="onDeleteUser"
                  >
                    {{ deletingId !== null ? '删除中...' : '确认删除' }}
                  </button>
                </div>
              </div>
            </div>
          </transition>
        </Teleport>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import * as authApi from '@/api/auth'
import { formatTime } from '@/utils/format'
import type { User, Role, Permission, UserStatus } from '@/types/api/auth'

const router = useRouter()

const loading = ref(true)
const refreshing = ref(false)
const users = ref<User[]>([])
const roles = ref<Role[]>([])
const permissions = ref<Permission[]>([])
const activeFilter = ref<'all' | 'ACTIVE' | 'DISABLED'>('all')
const showCreateForm = ref(false)
const creating = ref(false)
const togglingId = ref<number | null>(null)
const deletingId = ref<number | null>(null)
const showDeleteConfirm = ref(false)
const deleteTarget = ref<User | null>(null)

const newUser = reactive({
  username: '',
  password: '',
  display_name: '',
  email: ''
})

const filterTabs = [
  { label: '全部', value: 'all' as const },
  { label: '活跃', value: 'ACTIVE' as const },
  { label: '禁用', value: 'DISABLED' as const }
]

const filteredUsers = computed(() => {
  if (activeFilter.value === 'all') return users.value
  return users.value.filter(u => u.status === activeFilter.value)
})

const activeUserCount = computed(() => users.value.filter(u => u.status === 'ACTIVE').length)
const disabledUserCount = computed(() => users.value.filter(u => u.status === 'DISABLED').length)

function goBack(): void {
  router.push('/dashboard')
}

async function loadAll(): Promise<void> {
  const [usersRes, rolesRes, permsRes] = await Promise.allSettled([
    authApi.getUsers(),
    authApi.getRoles(),
    authApi.getPermissions()
  ])
  if (usersRes.status === 'fulfilled') users.value = usersRes.value
  if (rolesRes.status === 'fulfilled') roles.value = rolesRes.value
  if (permsRes.status === 'fulfilled') permissions.value = permsRes.value
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try { await loadAll() } finally { refreshing.value = false }
}

async function onCreateUser(): Promise<void> {
  if (!newUser.username || !newUser.password) return
  creating.value = true
  try {
    const created = await authApi.createUser({
      username: newUser.username,
      password: newUser.password,
      display_name: newUser.display_name || undefined,
      email: newUser.email || undefined
    })
    users.value = [...users.value, created]
    newUser.username = ''
    newUser.password = ''
    newUser.display_name = ''
    newUser.email = ''
    showCreateForm.value = false
  } catch (err) {
    console.error('创建用户失败:', err)
  } finally {
    creating.value = false
  }
}

async function onToggleStatus(user: User, status: UserStatus): Promise<void> {
  togglingId.value = user.id
  try {
    const updated = await authApi.updateUserStatus(user.id, status)
    const idx = users.value.findIndex(u => u.id === user.id)
    if (idx >= 0) users.value[idx] = updated
  } catch (err) {
    console.error('修改用户状态失败:', err)
  } finally {
    togglingId.value = null
  }
}

function onConfirmDelete(user: User): void {
  deleteTarget.value = user
  showDeleteConfirm.value = true
}

async function onDeleteUser(): Promise<void> {
  if (!deleteTarget.value) return
  deletingId.value = deleteTarget.value.id
  try {
    await authApi.deleteUser(deleteTarget.value.id)
    users.value = users.value.filter(u => u.id !== deleteTarget.value!.id)
    showDeleteConfirm.value = false
    deleteTarget.value = null
  } catch (err) {
    console.error('删除用户失败:', err)
  } finally {
    deletingId.value = null
  }
}

onMounted(async () => {
  loading.value = true
  try { await loadAll() } finally { loading.value = false }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.user-mgmt {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.topbar { @include flex(row, space-between, center); gap: $spacing-sm; }

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-primary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); }
}

.refresh-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-success; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.summary-grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-sm; }

.summary-item {
  @include flex(column, center, center); gap: 4px; padding: $spacing-sm;
  background: rgba($color-primary, 0.04); border: 1px solid $border-color; border-radius: $radius-sm;
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-family: $font-family-mono; font-size: $font-size-xl;
    color: $color-primary;
    &--success { color: $color-success; }
    &--warning { color: $color-warning; }
  }
}

.filter-row {
  @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs;
  padding-bottom: $spacing-sm; margin-bottom: $spacing-sm;
  border-bottom: 1px solid $border-color;
}

.filter-tab {
  padding: $spacing-xs $spacing-md; background: rgba(255, 255, 255, 0.02);
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-tertiary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base;
  &:hover { color: $color-primary; border-color: $border-color-active; }
  &.is-active { color: $color-primary; border-color: $color-primary; background: rgba($color-primary, 0.1); }
}

.create-form {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
  padding: $spacing-sm; margin-bottom: $spacing-sm;
  background: rgba($color-primary, 0.04); border: 1px solid $border-color; border-radius: $radius-sm;
  &__row { @include flex(row, flex-start, center); gap: $spacing-xs; }
}

.form-input {
  flex: 1; min-width: 0; padding: $spacing-xs $spacing-sm;
  background: rgba(0, 0, 0, 0.2); border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-primary; font-size: $font-size-xs; outline: none;
  &:focus { border-color: $color-primary; }
}

.action-btn {
  padding: $spacing-xs $spacing-md; border: 1px solid $border-color; border-radius: $radius-sm;
  font-size: $font-size-xs; cursor: pointer; transition: $transition-base; white-space: nowrap;
  &--create { color: $color-primary; background: rgba($color-primary, 0.08); border-color: rgba($color-primary, 0.3); &:hover { background: rgba($color-primary, 0.15); } }
  &--submit { color: $color-success; background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } &:disabled { opacity: 0.5; cursor: not-allowed; } }
}

.user-table {
  @include flex(column, flex-start, stretch); gap: 2px;
  &__head {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
    font-size: $font-size-xs; color: $color-primary; font-weight: 600;
  }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; max-height: 100%; overflow-y: auto; @include custom-scrollbar; }
  &__row {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm; background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm; border-left: 2px solid $border-color;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
  }
  &__col {
    @include text-ellipsis(1); font-size: $font-size-xs; color: $text-secondary; min-width: 0;
    &--id { flex: 0.4; }
    &--username { flex: 1; font-family: $font-family-mono; }
    &--name { flex: 1; }
    &--email { flex: 1.2; }
    &--status { flex: 0.6; }
    &--login { flex: 1; font-family: $font-family-mono; }
    &--actions { flex: 0.6; }
  }
}

.status-badge {
  display: inline-flex; align-items: center; padding: 1px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.mini-btn {
  padding: 2px $spacing-sm; font-size: $font-size-xs; border: 1px solid; border-radius: $radius-sm;
  cursor: pointer; transition: $transition-base; white-space: nowrap;
  &--warn { color: $color-warning; border-color: rgba($color-warning, 0.4); background: rgba($color-warning, 0.06); &:hover:not(:disabled) { background: rgba($color-warning, 0.15); } }
  &--ok { color: $color-success; border-color: rgba($color-success, 0.4); background: rgba($color-success, 0.06); &:hover:not(:disabled) { background: rgba($color-success, 0.15); } }
  &--delete { color: $color-danger; border-color: rgba($color-danger, 0.4); background: rgba($color-danger, 0.06); &:hover:not(:disabled) { background: rgba($color-danger, 0.15); } }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.role-list, .perm-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
}

.role-list__item, .perm-list__item {
  @include flex(row, space-between, center); gap: $spacing-xs; padding: $spacing-xs $spacing-sm;
  background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm; border-left: 2px solid $border-color;
}

.role-list__code, .perm-list__code { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; }
.role-list__name { font-size: $font-size-xs; color: $text-secondary; flex: 1; }
.perm-list__scope { font-size: $font-size-xs; color: $text-tertiary; }

.hint-box {
  @include flex(column, flex-start, stretch); gap: 4px; padding: $spacing-sm;
  p { margin: 0; font-size: $font-size-xs; color: $text-tertiary; line-height: 1.6; }
}

.placeholder { @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled; }
.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px; border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%; animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
}

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }

// ── 删除确认弹窗 ──
.delete-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  @include flex-center;
  background: rgba(0, 0, 0, 0.6);
  -webkit-backdrop-filter: blur(4px);
  backdrop-filter: blur(4px);
}

.delete-modal {
  width: 420px;
  max-width: 90vw;
  padding: $spacing-lg;
  background: $bg-raised;
  border: 1px solid $border-color;
  border-radius: $radius-lg;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
  @include flex(column, flex-start, stretch);
  gap: $spacing-md;

  &__title {
    margin: 0;
    font-size: $font-size-lg;
    font-weight: 700;
    color: $color-danger;
  }

  &__body {
    margin: 0;
    font-size: $font-size-sm;
    color: $text-secondary;
    line-height: 1.6;
    strong { color: $text-primary; }
  }

  &__actions {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
    padding-top: $spacing-sm;
    border-top: 1px solid $border-color;
  }
}

.action-btn {
  padding: $spacing-sm $spacing-lg;
  border: 1px solid;
  border-radius: $radius-sm;
  font-size: $font-size-sm;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;

  &--cancel {
    background: rgba(255,255,255,0.04);
    border-color: $border-color;
    color: $text-secondary;
    &:hover { background: rgba(255,255,255,0.08); }
  }

  &--danger {
    background: rgba($color-danger, 0.12);
    border-color: rgba($color-danger, 0.4);
    color: $color-danger;
    &:hover:not(:disabled) { background: rgba($color-danger, 0.22); }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
}

.modal-fade-enter-active, .modal-fade-leave-active { transition: opacity 0.2s ease; }
.modal-fade-enter-from, .modal-fade-leave-to { opacity: 0; }
</style>
