import { afterEach } from 'vitest'

window.scrollTo = () => undefined

afterEach(() => {
  document.body.innerHTML = ''
  window.localStorage.clear()
})
