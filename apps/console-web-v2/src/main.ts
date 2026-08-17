import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { onAuthFailure } from '@/auth/events'
import { authSession } from '@/auth/session'
import './styles/tokens.css'
import './styles/global.css'

onAuthFailure((status) => {
  if (status === 401) {
    const intended = router.currentRoute.value.name === 'login' ? '/overview' : router.currentRoute.value.fullPath
    authSession.invalidate()
    if (router.currentRoute.value.name !== 'login') {
      void router.replace({ name: 'login', query: { redirect: intended } })
    }
  } else {
    authSession.markPermissionDenied()
  }
})

void authSession.bootstrap()
createApp(App).use(router).mount('#app')
