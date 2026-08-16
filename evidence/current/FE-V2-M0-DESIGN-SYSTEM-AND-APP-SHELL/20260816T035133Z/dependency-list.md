# Dependency and environment evidence

```text
Node v24.16.0
npm 11.13.0
Vue 3.5.x
Vue Router 4.4.x
Vite 5.4.21
TypeScript 5.9.x (resolved from package range)
Vitest 1.6.1
Vue Test Utils 2.4.x
```

The V2 app has an independent `package.json` and `package-lock.json`. The
clean-install gate used `npm ci --no-audit --no-fund` and completed with exit
code 0.
