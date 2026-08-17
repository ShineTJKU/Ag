<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError } from '@/api/client'
import { authSession } from '@/auth/session'
import { safeReturnPath } from '@/auth/redirect'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')
const isSubmitting = ref(false)
const errorMessage = ref('')
const errorTone = ref<'danger' | 'warning'>('danger')
const hasValidationError = computed(() => !username.value.trim() || !password.value)

function setError(message: string, tone: 'danger' | 'warning' = 'danger') {
  errorMessage.value = message
  errorTone.value = tone
}

function describeLoginError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'The identity or credential was not accepted.'
    if (error.status === 403) return 'Permission Denied. This operator cannot establish a Console V2 session.'
    if (error.status >= 500) return 'The authentication service is unavailable. Try again later.'
  }
  return 'The authentication service is unavailable. Try again later.'
}

async function submit() {
  errorMessage.value = ''
  if (hasValidationError.value) {
    setError('Enter the accepted operator identity and credential.')
    return
  }

  isSubmitting.value = true
  try {
    await authSession.login({ username: username.value.trim(), password: password.value })
    await router.replace(safeReturnPath(route.query.redirect))
  } catch (error) {
    setError(describeLoginError(error), error instanceof ApiError && error.status === 403 ? 'warning' : 'danger')
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <section class="login-frame" aria-labelledby="login-title">
      <div class="login-brand"><span class="login-brand__mark">A</span><div><strong>AegisDrive</strong><small>Cloud Console V2</small></div></div>
      <div class="login-rule" />
      <div class="login-copy"><p class="login-copy__eyebrow">Operator session</p><h1 id="login-title">Sign in to AegisDrive</h1><p>Use an approved operator identity to establish a backend-issued Console V2 session.</p></div>
      <form class="login-form" @submit.prevent="submit">
        <label><span>Username</span><input v-model="username" name="username" autocomplete="username" autofocus required aria-label="Username" /></label>
        <label><span>Password</span><input v-model="password" name="password" type="password" autocomplete="current-password" required aria-label="Password" /></label>
        <div v-if="errorMessage" class="login-alert" :class="`login-alert--${errorTone}`" role="alert">{{ errorMessage }}</div>
        <button class="login-submit" type="submit" :disabled="isSubmitting"><span v-if="isSubmitting" class="login-submit__spinner" />{{ isSubmitting ? 'Signing in…' : 'Sign in' }}</button>
      </form>
      <p class="login-footnote">Authentication is issued by the accepted AegisDrive backend. No fixture or local fallback can create a session.</p>
    </section>
  </main>
</template>

<style>
.login-page { display: grid; min-height: 100vh; place-items: center; padding: 2rem 1.2rem; background: radial-gradient(circle at 50% 12%, rgba(22, 216, 255, 0.12), transparent 30rem), linear-gradient(135deg, #050b14 0%, #071321 58%, #040912 100%); }
.login-frame { width: min(100%, 27rem); padding: clamp(1.5rem, 4vw, 2.7rem); background: linear-gradient(145deg, rgba(14, 35, 56, 0.97), rgba(5, 16, 28, 0.98)); border: 1px solid var(--color-border-strong); border-radius: var(--radius-xl); box-shadow: var(--shadow-float), var(--glow-cyan); }
.login-brand { display: flex; align-items: center; gap: 0.72rem; }
.login-brand__mark { display: grid; width: 2.7rem; height: 2.7rem; place-items: center; color: #03131c; background: linear-gradient(145deg, var(--color-cyan), var(--color-teal)); border-radius: 0.75rem; font-family: var(--font-mono); font-size: 1.45rem; font-weight: var(--weight-bold); }
.login-brand strong, .login-brand small { display: block; }
.login-brand strong { color: var(--color-text); font-size: 1rem; letter-spacing: -0.02em; }
.login-brand small { margin-top: 0.18rem; color: var(--color-cyan); font-family: var(--font-mono); font-size: var(--text-micro); letter-spacing: 0.1em; text-transform: uppercase; }
.login-rule { height: 1px; margin: 1.65rem 0; background: linear-gradient(90deg, var(--color-cyan), transparent); opacity: 0.55; }
.login-copy__eyebrow { margin: 0 0 0.45rem; color: var(--color-cyan); font-family: var(--font-mono); font-size: var(--text-micro); letter-spacing: 0.12em; text-transform: uppercase; }
.login-copy h1 { margin: 0; color: var(--color-text); font-size: clamp(1.55rem, 5vw, 2rem); letter-spacing: -0.04em; line-height: 1.1; }
.login-copy p:last-child { margin: 0.75rem 0 0; color: var(--color-text-muted); font-size: var(--text-meta); line-height: 1.6; }
.login-form { display: grid; gap: 1rem; margin-top: 1.7rem; }
.login-form label { display: grid; gap: 0.42rem; color: var(--color-text-muted); font-family: var(--font-mono); font-size: var(--text-micro); letter-spacing: 0.07em; text-transform: uppercase; }
.login-form input { min-height: 2.75rem; padding: 0 0.8rem; color: var(--color-text); background: rgba(3, 12, 23, 0.8); border: 1px solid var(--color-border); border-radius: var(--radius-md); font-family: var(--font-ui); font-size: var(--text-body); letter-spacing: normal; text-transform: none; }
.login-form input:focus { border-color: var(--color-border-active); box-shadow: 0 0 0 3px rgba(22, 216, 255, 0.08); outline: none; }
.login-alert { padding: 0.72rem 0.8rem; border: 1px solid; border-radius: var(--radius-md); font-size: var(--text-meta); line-height: 1.5; }
.login-alert--danger { color: var(--color-danger); background: var(--color-danger-soft); border-color: rgba(255, 83, 100, 0.28); }
.login-alert--warning { color: var(--color-warning); background: var(--color-warning-soft); border-color: rgba(246, 183, 60, 0.28); }
.login-submit { display: inline-flex; align-items: center; justify-content: center; gap: 0.5rem; min-height: 2.8rem; margin-top: 0.25rem; color: #03131c; background: linear-gradient(135deg, var(--color-cyan), #36a8ff); border: 1px solid rgba(22, 216, 255, 0.68); border-radius: var(--radius-md); font-size: var(--text-meta); font-weight: var(--weight-semibold); cursor: pointer; }
.login-submit:hover:not(:disabled) { filter: brightness(1.08); }
.login-submit:disabled { cursor: wait; opacity: 0.62; }
.login-submit__spinner { width: 0.85rem; height: 0.85rem; border: 2px solid rgba(3, 19, 28, 0.25); border-top-color: #03131c; border-radius: 50%; animation: login-spin 0.75s linear infinite; }
.login-footnote { margin: 1.3rem 0 0; color: var(--color-text-faint); font-size: var(--text-micro); line-height: 1.55; }
@keyframes login-spin { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .login-submit__spinner { animation: none; } }
</style>
