<template>
  <div class="login-view">
    <!-- 纯 CSS 径向光晕背景（不依赖 Three.js，秒开 0 开销）-->
    <div class="login-view__bg">
      <div class="login-view__bg-glow login-view__bg-glow--top" />
      <div class="login-view__bg-glow login-view__bg-glow--bottom" />
      <div class="login-view__bg-glow login-view__bg-glow--left" />
      <div class="login-view__bg-grid" />
    </div>

    <div class="login-view__card">
      <!-- 品牌区 -->
      <div class="login-view__brand">
        <div class="login-view__logo">
          <svg
            viewBox="0 0 40 40"
            width="32"
            height="32"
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
              opacity="0.15"
            />
            <circle
              cx="20"
              cy="20"
              r="4"
              fill="currentColor"
            />
          </svg>
        </div>
        <div class="login-view__brand-text">
          <span class="login-view__brand-name">AegisDrive</span>
          <span class="login-view__brand-sub">{{ projectBranding.consoleTitle }}</span>
        </div>
      </div>

      <p class="login-view__tagline">
        {{ projectBranding.consoleSubtitle }}
      </p>

      <!-- 状态条（小型） -->
      <div
        class="login-view__status"
        :class="statusToneClass"
      >
        <span class="login-view__status-dot" />
        <span>{{ statusText }}</span>
      </div>

      <!-- 表单 -->
      <form
        class="login-form"
        @submit.prevent="handleSubmit"
      >
        <div class="login-form__field">
          <label
            class="login-form__label"
            for="login-username"
          >用户名</label>
          <input
            id="login-username"
            v-model.trim="username"
            class="login-form__input"
            type="text"
            autocomplete="username"
            placeholder="请输入用户名"
            :disabled="loading"
            required
          >
        </div>

        <div class="login-form__field">
          <label
            class="login-form__label"
            for="login-password"
          >密码</label>
          <div class="login-form__input-wrap">
            <input
              id="login-password"
              v-model="password"
              class="login-form__input"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="请输入密码"
              :disabled="loading"
              required
            >
            <button
              type="button"
              class="login-form__toggle"
              :title="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            >
              <svg
                v-if="showPassword"
                viewBox="0 0 24 24"
                width="16"
                height="16"
                fill="none"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7z" />
                <circle
                  cx="12"
                  cy="12"
                  r="3"
                />
              </svg>
              <svg
                v-else
                viewBox="0 0 24 24"
                width="16"
                height="16"
                fill="none"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M17.94 17.94A10.94 10.94 0 0 1 12 19c-7 0-11-7-11-7a19.7 19.7 0 0 1 5.06-5.94" />
                <path d="M9.9 4.24A10.94 10.94 0 0 1 12 4c7 0 11 7 11 7a19.86 19.86 0 0 1-3.17 4.19" />
                <path d="M14.12 14.12A3 3 0 1 1 9.88 9.88" />
                <line
                  x1="1"
                  y1="1"
                  x2="23"
                  y2="23"
                />
              </svg>
            </button>
          </div>
        </div>

        <div
          v-if="errorMessage"
          :key="errorShakeKey"
          class="login-form__error"
        >
          <svg
            viewBox="0 0 20 20"
            width="14"
            height="14"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <circle
              cx="10"
              cy="10"
              r="9"
            />
            <line
              x1="10"
              y1="6"
              x2="10"
              y2="11"
            />
            <circle
              cx="10"
              cy="14"
              r="0.8"
              fill="currentColor"
            />
          </svg>
          <span>{{ errorMessage }}</span>
        </div>

        <button
          type="submit"
          class="login-form__submit"
          :disabled="loading || !username || !password"
        >
          <span
            v-if="loading"
            class="login-form__spinner"
          />
          <span>{{ loading ? '身份验证中…' : '进入控制台' }}</span>
        </button>

        <div class="login-form__hint">
          <svg
            viewBox="0 0 16 16"
            width="12"
            height="12"
            fill="none"
            stroke="currentColor"
            stroke-width="1.4"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M8 1l7 4v6c0 3-3 4-7 4s-7-1-7-4V5l7-4z" />
            <path d="M5.5 8l1.8 1.8L11 6" />
          </svg>
          <span>开发环境测试凭据 — 生产环境请通过 IAM 分配</span>
        </div>
      </form>

      <footer class="login-view__footer">
        © 2026 AegisDrive · Blockchain QBFT Network · Cloud API v12.11
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth.store'
import { ROUTE_CONFIG } from '@/config/app.config'
import { projectBranding } from '@/config/projectBranding.config'
import { logger } from '@/utils/logger'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const errorShakeKey = ref(0)

// 状态条：默认 idle（待登录），验证中 running，错误 danger，成功前都是 idle
const statusTone = computed<'idle' | 'running' | 'danger' | 'success'>(() => {
  if (errorMessage.value) return 'danger'
  if (loading.value) return 'running'
  return 'idle'
})
const statusToneClass = computed(() => `login-view__status--${statusTone.value}`)
const statusText = computed(() => {
  if (errorMessage.value) return '身份验证失败'
  if (loading.value) return '正在验证凭据…'
  return '请登录以进入控制台'
})

onMounted(() => {
  if (authStore.isAuthenticated) {
    router.replace(ROUTE_CONFIG.dashboardPath)
  }
})

async function handleSubmit() {
  if (loading.value || !username.value || !password.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    await authStore.login(username.value, password.value)
    logger.info('LoginView', `User ${username.value} login success`)
    const redirect = (route.query.redirect as string) || ROUTE_CONFIG.dashboardPath
    router.replace(redirect)
  } catch (err) {
    const msg = err instanceof Error ? err.message : '登录失败，请检查用户名或密码'
    errorMessage.value = msg
    errorShakeKey.value++ // 强制重渲染触发抖动动画
    logger.error('LoginView', `Login failed: ${msg}`)
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.login-view {
  position: relative;
  width: 100%;
  height: 100%;
  @include flex-center;
  overflow: hidden;
  isolation: isolate;

  // ====== 纯 CSS 径向光晕背景（无 JS / 无 Three.js / 无 GLSL）======
  &__bg {
    position: absolute;
    inset: 0;
    z-index: 0;
  }

  &__bg-glow {
    position: absolute;
    pointer-events: none;
    border-radius: 50%;
    filter: blur(80px);

    &--top {
      top: -120px;
      left: 50%;
      transform: translateX(-50%);
      width: 720px;
      height: 480px;
      background: radial-gradient(ellipse, rgba(74, 158, 255, 0.16), transparent 70%);
    }

    &--bottom {
      bottom: -200px;
      right: -200px;
      width: 600px;
      height: 600px;
      background: radial-gradient(ellipse, rgba(74, 158, 255, 0.10), transparent 70%);
    }

    &--left {
      top: 30%;
      left: -240px;
      width: 520px;
      height: 520px;
      background: radial-gradient(ellipse, rgba(167, 139, 250, 0.08), transparent 70%);
    }
  }

  &__bg-grid {
    position: absolute;
    inset: 0;
    background-image:
      linear-gradient(rgba(148, 163, 184, 0.04) 1px, transparent 1px),
      linear-gradient(90deg, rgba(148, 163, 184, 0.04) 1px, transparent 1px);
    background-size: 40px 40px;
    mask-image: radial-gradient(ellipse 70% 70% at 50% 50%, #000 30%, transparent 80%);
    -webkit-mask-image: radial-gradient(ellipse 70% 70% at 50% 50%, #000 30%, transparent 80%);
  }

  // ====== 登录卡片 ======
  &__card {
    position: relative;
    z-index: 10;
    width: 420px;
    max-width: calc(100vw - 32px);
    padding: $spacing-3xl $spacing-2xl $spacing-xl;
    background: $bg-raised;
    border: 1px solid $border-color;
    border-radius: $radius-xl;
    box-shadow: $shadow-xl;
    animation: fadeInUp 0.5s ease both;
  }

  &__brand {
    @include flex(row, flex-start, center);
    gap: $spacing-base;
    margin-bottom: $spacing-sm;
  }

  &__logo {
    @include flex-center;
    width: 40px;
    height: 40px;
    color: $color-primary;
    background: $color-primary-muted;
    border-radius: $radius-md;
    border: 1px solid rgba(74, 158, 255, 0.2);
  }

  &__brand-text {
    @include flex(column, center, flex-start);
    gap: 2px;
  }

  &__brand-name {
    font-size: $font-size-xl;
    font-weight: 700;
    letter-spacing: -0.3px;
    color: $text-primary;
    line-height: 1.1;
  }

  &__brand-sub {
    font-size: $font-size-xs;
    color: $text-tertiary;
    letter-spacing: 0.3px;
  }

  &__tagline {
    margin-bottom: $spacing-base;
    font-size: $font-size-sm;
    color: $text-tertiary;
    line-height: 1.5;
  }

  &__status {
    @include flex(row, flex-start, center);
    gap: 8px;
    margin-bottom: $spacing-xl;
    padding: 8px 12px;
    font-size: $font-size-xs;
    font-weight: 500;
    color: $text-tertiary;
    background: $bg-surface;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    transition: all $transition-fast;

    &--running {
      color: $color-primary;
      background: $color-primary-muted;
      border-color: rgba(74, 158, 255, 0.25);

      .login-view__status-dot {
        background: $color-primary;
        box-shadow: 0 0 0 2px rgba(74, 158, 255, 0.25);
      }
    }

    &--danger {
      color: $color-danger;
      background: $color-danger-muted;
      border-color: rgba(239, 68, 68, 0.25);

      .login-view__status-dot {
        background: $color-danger;
        box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.2);
        animation: none;
      }
    }

    &--success {
      color: $color-success;
      background: $color-success-muted;
      border-color: rgba(34, 197, 94, 0.25);

      .login-view__status-dot {
        background: $color-success;
        box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.2);
      }
    }
  }

  &__status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: $text-muted;
    box-shadow: 0 0 0 2px rgba(100, 116, 139, 0.2);
    animation: pulse 2s ease-in-out infinite;
  }

  &__footer {
    margin-top: $spacing-xl;
    padding-top: $spacing-base;
    border-top: 1px solid $border-subtle;
    text-align: center;
    font-size: $font-size-xs;
    color: $text-muted;
    font-family: $font-family-mono;
  }
}

// ====== 表单 ======
.login-form {
  @include flex(column, flex-start, stretch);
  gap: $spacing-base;

  &__field {
    @include flex(column, flex-start, stretch);
    gap: 6px;
  }

  &__label {
    font-size: $font-size-sm;
    font-weight: 500;
    color: $text-secondary;
  }

  &__input-wrap {
    position: relative;
  }

  &__input {
    width: 100%;
    height: 44px;
    padding: 0 44px 0 $spacing-base;
    font-size: $font-size-base;
    color: $text-primary;
    background: $bg-surface;
    border: 1px solid $border-color;
    border-radius: $radius-md;
    transition: all $transition-fast;
    @include focus-ring;

    &::placeholder {
      color: $text-muted;
    }

    &::selection {
      background: rgba(74, 158, 255, 0.25);
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  &__toggle {
    position: absolute;
    right: $spacing-sm;
    top: 50%;
    transform: translateY(-50%);
    @include flex-center;
    width: 32px;
    height: 32px;
    color: $text-tertiary;
    background: transparent;
    border: none;
    border-radius: $radius-sm;
    transition: all $transition-fast;

    &:hover {
      color: $text-secondary;
      background: $bg-hover;
    }
  }

  &__error {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    padding: $spacing-sm $spacing-base;
    font-size: $font-size-sm;
    color: $color-danger;
    background: $color-danger-muted;
    border: 1px solid rgba(239, 68, 68, 0.2);
    border-radius: $radius-md;
    animation: errorShake 0.3s ease;
  }

  &__submit {
    @include flex-center;
    gap: $spacing-sm;
    height: 44px;
    margin-top: $spacing-sm;
    font-size: $font-size-base;
    font-weight: 600;
    color: #fff;
    background: $color-primary;
    border: none;
    border-radius: $radius-md;
    transition: all $transition-fast;
    box-shadow: 0 2px 8px rgba(74, 158, 255, 0.25);

    &:hover:not(:disabled) {
      background: $color-primary-hover;
      box-shadow: 0 4px 16px rgba(74, 158, 255, 0.35);
      transform: translateY(-1px);
    }

    &:active:not(:disabled) {
      transform: translateY(0);
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  &__spinner {
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: #fff;
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }

  &__hint {
    @include flex(row, center, center);
    gap: 6px;
    font-size: $font-size-xs;
    color: $text-muted;
    font-family: $font-family-mono;
  }
}

@keyframes errorShake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-4px); }
  75% { transform: translateX(4px); }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(12px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
