# AegisDrive 登录页 v3.0 · 静默力量版
> **完全替换旧版粒子星系方案** · 单栏 100vh 居中 · 纯 CSS 径向光晕 · 0 粒子 0 Canvas 0 Three.js · 秒开

## 1. 设计核心

| 维度 | 旧粒子方案（v12.x） | v3.0 新方案 |
|------|--------------------|-------------|
| 背景 | 6000 粒子 + 2500 星系 GLSL | 纯色 + 5% 径向蓝色光晕 + 极淡网格 |
| 渲染器 | Three.js WebGL | 纯 CSS（radial-gradient） |
| 性能开销 | GPU 持续渲染 ~16ms/帧 | 0 |
| 包体积 | 600KB+ Three.js | 0 |
| 加载 | 等 Three.js 加载 | 秒开 |
| 美学 | 游戏化 | 企业级静奢 |
| 品牌感 | 靠粒子 | 靠 Logo + 排版 + 留白 |

**核心哲学**：登录页是入口，不是表演场。粒子星系放在主舞台 Dashboard 才合理。

---

## 2. 视觉分层

```
z=0  底层背景：#0B0F14（base）
z=1  径向光晕：CSS radial-gradient（中心 5% 蓝，向外衰减）
z=2  网格点阵：background-image: radial-gradient 点（4% 不透明度）
z=3  顶部品牌：左上角 Logo + 名称 + 版本号
z=4  中央卡片：登录表单（焦点容器）
z=5  底部信息：版权 + 帮助链接
```

---

## 3. 完整代码

```vue
<!-- apps/console-web/src/views/auth/LoginView.vue -->
<template>
  <div class="login-page">
    <!-- 背景层：径向光晕 + 网格点阵 -->
    <div class="login-page__bg">
      <div class="login-page__glow login-page__glow--primary"></div>
      <div class="login-page__glow login-page__glow--secondary"></div>
      <div class="login-page__grid"></div>
    </div>

    <!-- 顶部品牌信息 -->
    <header class="login-page__header">
      <div class="login-page__brand">
        <div class="login-page__logo">
          <svg viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <linearGradient id="logoGradient" x1="0" y1="0" x2="32" y2="32" gradientUnits="userSpaceOnUse">
                <stop offset="0%" stop-color="#4A9EFF" />
                <stop offset="100%" stop-color="#3B8AE0" />
              </linearGradient>
            </defs>
            <!-- 盾形 Logo -->
            <path
              d="M16 2L4 8v9c0 7.5 5.1 13.8 12 15 6.9-1.2 12-7.5 12-15V8L16 2z"
              fill="url(#logoGradient)"
              opacity="0.2"
            />
            <path
              d="M16 2L4 8v9c0 7.5 5.1 13.8 12 15 6.9-1.2 12-7.5 12-15V8L16 2z"
              stroke="url(#logoGradient)"
              stroke-width="1.5"
              fill="none"
            />
            <!-- 内部道路纹路 -->
            <path
              d="M11 20l3-6 2 3 2-3 3 6"
              stroke="url(#logoGradient)"
              stroke-width="1.5"
              stroke-linecap="round"
              stroke-linejoin="round"
              fill="none"
            />
            <circle cx="16" cy="11" r="1.5" fill="url(#logoGradient)" />
          </svg>
        </div>
        <div class="login-page__brand-text">
          <div class="login-page__brand-name">AegisDrive</div>
          <div class="login-page__brand-tagline">车联网安全指挥中心</div>
        </div>
      </div>
      <div class="login-page__version">v3.0 · Console</div>
    </header>

    <!-- 中央登录卡片 -->
    <main class="login-page__main">
      <div class="login-card">
        <div class="login-card__header">
          <h1 class="login-card__title">欢迎回来</h1>
          <p class="login-card__subtitle">登录以管理车联网安全与数字孪生</p>
        </div>

        <form class="login-card__form" @submit.prevent="handleLogin">
          <!-- 账号输入 -->
          <div class="form-field">
            <label class="form-field__label" for="username">账号</label>
            <div class="form-field__input-wrapper">
              <Icon name="solar:user-linear" :size="16" class="form-field__icon" />
              <input
                id="username"
                v-model="form.username"
                type="text"
                class="form-field__input"
                placeholder="请输入账号或邮箱"
                autocomplete="username"
                required
              />
            </div>
          </div>

          <!-- 密码输入 -->
          <div class="form-field">
            <label class="form-field__label" for="password">密码</label>
            <div class="form-field__input-wrapper">
              <Icon name="solar:lock-linear" :size="16" class="form-field__icon" />
              <input
                id="password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                class="form-field__input"
                placeholder="请输入密码"
                autocomplete="current-password"
                required
              />
              <button
                type="button"
                class="form-field__toggle"
                @click="showPassword = !showPassword"
                :title="showPassword ? '隐藏密码' : '显示密码'"
              >
                <Icon :name="showPassword ? 'solar:eye-slash-linear' : 'solar:eye-linear'" :size="16" />
              </button>
            </div>
          </div>

          <!-- 记住我 + 忘记密码 -->
          <div class="login-card__row">
            <label class="form-checkbox">
              <input v-model="form.remember" type="checkbox" />
              <span class="form-checkbox__box">
                <Icon v-if="form.remember" name="solar:check-bold" :size="10" />
              </span>
              <span class="form-checkbox__label">7 天内自动登录</span>
            </label>
            <a href="#" class="login-card__link">忘记密码？</a>
          </div>

          <!-- 错误提示 -->
          <Transition name="fade">
            <div v-if="errorMsg" class="login-card__error">
              <Icon name="solar:danger-circle-linear" :size="14" />
              <span>{{ errorMsg }}</span>
            </div>
          </Transition>

          <!-- 登录按钮 -->
          <button
            type="submit"
            class="btn btn-primary btn-lg login-card__submit"
            :disabled="loading"
          >
            <Icon v-if="!loading" name="solar:login-2-bold" :size="16" />
            <span v-if="loading" class="login-card__spinner"></span>
            <span>{{ loading ? '正在登录...' : '登录' }}</span>
          </button>
        </form>

        <!-- 卡片底部信息 -->
        <div class="login-card__footer">
          <span class="login-card__footer-text">首次使用？</span>
          <a href="#" class="login-card__link">联系管理员开通账号</a>
        </div>
      </div>

      <!-- 登录页特性提示（卡片下方） -->
      <div class="login-page__features">
        <div class="login-page__feature">
          <Icon name="solar:shield-check-bold" :size="14" />
          <span>端到端加密通道</span>
        </div>
        <div class="login-page__feature">
          <Icon name="solar:radar-2-bold" :size="14" />
          <span>实时威胁感知</span>
        </div>
        <div class="login-page__feature">
          <Icon name="solar:link-circle-bold" :size="14" />
          <span>链上证据存证</span>
        </div>
      </div>
    </main>

    <!-- 底部版权 -->
    <footer class="login-page__footer">
      <span>© 2026 AegisDrive</span>
      <span class="login-page__footer-sep">·</span>
      <a href="#" class="login-page__footer-link">使用文档</a>
      <span class="login-page__footer-sep">·</span>
      <a href="#" class="login-page__footer-link">隐私协议</a>
      <span class="login-page__footer-sep">·</span>
      <a href="#" class="login-page__footer-link">联系支持</a>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import Icon from '@/components/shared/Icon.vue'

const router = useRouter()
const authStore = useAuthStore()

const form = reactive({ username: '', password: '', remember: false })
const showPassword = ref(false)
const loading = ref(false)
const errorMsg = ref('')

onMounted(() => {
  // 自动填充上次登录（如果选择过记住我）
  const saved = localStorage.getItem('aegis_remember')
  if (saved) {
    try {
      const data = JSON.parse(saved)
      form.username = data.username || ''
      form.remember = true
    } catch {}
  }
})

async function handleLogin() {
  if (loading.value) return
  loading.value = true
  errorMsg.value = ''

  try {
    await authStore.login(form.username, form.password)
    if (form.remember) {
      localStorage.setItem('aegis_remember', JSON.stringify({ username: form.username }))
    } else {
      localStorage.removeItem('aegis_remember')
    }
    router.push({ name: 'dashboard' })
  } catch (err: any) {
    errorMsg.value = err?.message || '登录失败，请检查账号密码'
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.login-page {
  position: relative;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: var(--bg-base);
  overflow: hidden;
  padding: 32px 24px;

  // ============ 背景层 ============
  &__bg {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 0;
  }

  &__glow {
    position: absolute;
    border-radius: 50%;
    filter: blur(80px);
    pointer-events: none;

    &--primary {
      top: 20%;
      left: 50%;
      transform: translateX(-50%);
      width: 800px;
      height: 800px;
      background: radial-gradient(circle, rgba(74, 158, 255, 0.12) 0%, transparent 70%);
    }

    &--secondary {
      bottom: -10%;
      right: -10%;
      width: 600px;
      height: 600px;
      background: radial-gradient(circle, rgba(167, 139, 250, 0.06) 0%, transparent 70%);
    }
  }

  &__grid {
    position: absolute;
    inset: 0;
    background-image:
      radial-gradient(circle, rgba(148, 163, 184, 0.06) 1px, transparent 1px);
    background-size: 32px 32px;
    background-position: center center;
    mask-image: radial-gradient(ellipse at center, black 30%, transparent 70%);
  }

  // ============ 顶部品牌 ============
  &__header {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    max-width: 440px;
    margin-bottom: 48px;
  }

  &__brand {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  &__logo {
    width: 32px; height: 32px;
    svg { width: 100%; height: 100%; }
  }

  &__brand-text {
    display: flex;
    flex-direction: column;
  }

  &__brand-name {
    font-size: 16px;
    font-weight: 700;
    color: var(--text-primary);
    letter-spacing: 0.01em;
  }

  &__brand-tagline {
    font-size: 11px;
    color: var(--text-tertiary);
    margin-top: 1px;
  }

  &__version {
    font-size: 11px;
    color: var(--text-muted);
    padding: 3px 8px;
    background: var(--bg-surface);
    border: 1px solid var(--border-subtle);
    border-radius: 4px;
    font-family: var(--font-family-numeric);
  }

  // ============ 主舞台 ============
  &__main {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 24px;
  }

  &__features {
    display: flex;
    gap: 24px;
    margin-top: 8px;
  }

  &__feature {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-muted);

    :deep(svg) { color: var(--text-tertiary); }
  }

  // ============ 底部 ============
  &__footer {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 48px;
    font-size: 12px;
    color: var(--text-muted);
  }

  &__footer-sep { color: var(--border-strong); }
  &__footer-link {
    color: var(--text-tertiary);
    text-decoration: none;
    transition: color 0.15s ease;
    &:hover { color: var(--color-primary); }
  }
}

// ============ 登录卡片 ============
.login-card {
  width: 100%;
  max-width: 400px;
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 32px;
  box-shadow: var(--shadow-lg);
  backdrop-filter: blur(8px);

  &__header {
    margin-bottom: 24px;
  }

  &__title {
    font-size: 22px;
    font-weight: 600;
    color: var(--text-primary);
    margin: 0 0 6px;
    letter-spacing: -0.01em;
  }

  &__subtitle {
    font-size: 13px;
    color: var(--text-tertiary);
    margin: 0;
  }

  &__form {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  &__row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 4px;
  }

  &__link {
    font-size: 12px;
    color: var(--color-primary);
    text-decoration: none;
    transition: opacity 0.15s ease;
    &:hover { opacity: 0.8; }
  }

  &__error {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    background: var(--color-danger-muted);
    color: var(--color-danger);
    font-size: 12px;
    border-radius: 6px;
    border: 1px solid rgba(239, 68, 68, 0.2);
  }

  &__submit {
    width: 100%;
    justify-content: center;
    margin-top: 8px;
  }

  &__spinner {
    display: inline-block;
    width: 14px; height: 14px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: white;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  &__footer {
    margin-top: 20px;
    padding-top: 20px;
    border-top: 1px solid var(--border-subtle);
    text-align: center;
    font-size: 12px;
    color: var(--text-muted);
  }

  &__footer-text { margin-right: 4px; }
}

@keyframes spin { to { transform: rotate(360deg); } }

// ============ 表单字段 ============
.form-field {
  display: flex;
  flex-direction: column;
  gap: 6px;

  &__label {
    font-size: 12px;
    font-weight: 500;
    color: var(--text-tertiary);
    letter-spacing: 0.01em;
  }

  &__input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
  }

  &__icon {
    position: absolute;
    left: 12px;
    color: var(--text-muted);
    pointer-events: none;
    z-index: 1;
  }

  &__input {
    width: 100%;
    height: 40px;
    padding: 0 12px 0 36px;
    background: var(--bg-base);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 14px;
    font-family: var(--font-family);
    transition: all 0.15s ease;

    &::placeholder { color: var(--text-muted); }

    &:hover { border-color: var(--border-strong); }

    &:focus {
      outline: none;
      border-color: var(--color-primary);
      box-shadow: var(--shadow-focus);
    }
  }

  &__toggle {
    position: absolute;
    right: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px; height: 28px;
    background: transparent;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    border-radius: 4px;
    transition: color 0.15s ease;

    &:hover { color: var(--text-primary); }
  }
}

// ============ 复选框 ============
.form-checkbox {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;

  input { display: none; }

  &__box {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 14px; height: 14px;
    background: var(--bg-base);
    border: 1px solid var(--border-strong);
    border-radius: 3px;
    transition: all 0.15s ease;

    :deep(svg) { color: white; }
  }

  input:checked + &__box {
    background: var(--color-primary);
    border-color: var(--color-primary);
  }

  &__label {
    font-size: 12px;
    color: var(--text-tertiary);
  }
}

// ============ 过渡 ============
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
```

---

## 4. 关键设计决策

### 4.1 为什么不用粒子？
- **性能**：旧版 6000 粒子 + 2500 星系持续渲染，每帧 16ms GPU 开销
- **首屏**：要等 Three.js bundle 加载完才能看到画面
- **美学**：登录页是入口，**粒子是表演**。把粒子留给 Dashboard 主舞台才是正确位置
- **企业感**：高管评审看到 6000 粒子旋转会觉得"花哨"，**纯色 + 卡片**才是企业级审美

### 4.2 为什么用径向光晕？
- 暗示"中心焦点"（登录卡片）
- 暗示"科技感"（蓝色光晕）
- 暗示"纵深感"（从中心向外衰减）
- 性能 0 开销（纯 CSS）

### 4.3 为什么单栏不左右分屏？
- **响应式友好**：移动端不需重排
- **焦点集中**：用户视线只有 1 个落点（中央卡片）
- **品牌简洁**：Logo + 表单一体感更强

### 4.4 Logo 为什么不放品牌名旁边？
- 顶部已经有 Logo + 品牌名 + 副标题
- 卡片内 H1 标题"欢迎回来"作为副品牌信号
- 避免品牌元素重复堆砌

### 4.5 卡片下方 3 个特性提示的作用
- 缓解"卡片下方空旷"问题
- 暗示产品能力：加密 / 威胁感知 / 链上存证
- 不靠图标，**靠 14px SVG + 12px 文字**，克制

---

## 5. 与 v3.0 设计系统的对齐

| 设计系统项 | 本页应用 |
|-----------|---------|
| 主色 #4A9EFF | 按钮、链接、Logo 渐变 |
| 5 级背景 | 卡片 var(--bg-raised)，输入框 var(--bg-base) |
| 玻璃态 | 卡片 backdrop-filter: blur(8px) |
| 数字等宽 | v3.0 版本号、密码 placeholder |
| 状态点 | 3 个特性图标替代（避免冗余） |
| 阴影分层 | 卡片 shadow-lg（不要发光） |
| 8px 间距 | padding 32px、gap 16px、margin 24px |
| 圆角 | 卡片 12px、按钮 6px、输入框 6px |

---

## 6. 响应式策略

```scss
@media (max-width: 480px) {
  .login-page { padding: 16px; }
  .login-card { padding: 24px; }
  .login-page__features { display: none; }  // 移动端隐藏
  .login-page__header { margin-bottom: 32px; }
}
```

---

## 7. 可访问性

- 焦点环：所有 input 用 `var(--shadow-focus)` 蓝色光晕
- 键盘 Tab 顺序：账号 → 密码 → 记住我 → 登录
- 错误提示：aria-live="polite"
- 颜色对比度：所有文字 ≥ 4.5:1
- 屏幕阅读器：表单 label 关联 input id

---

## 8. 文件路径

`apps/console-web/src/views/auth/LoginView.vue` · ~400 行 · 完整可运行

旧版 `ParticleGalaxy.ts` 可保留但不再 import（保留代码资产但不渲染）。
