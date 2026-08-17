# Acceptance command log

Environment: Windows 11, PowerShell, Node v24.16.0, npm 11.13.0,
`apps/console-web-v2`, timestamp `2026-08-16T03:51:33Z`.

| Command | Exit code | Output summary |
|---|---:|---|
| `npm ci --no-audit --no-fund --loglevel=error` | 0 | added 335 packages in 12s |
| `npm run typecheck` | 0 | `vue-tsc --noEmit` passed |
| `npm run lint` | 0 | ESLint passed with zero warnings |
| `npm run test` | 0 | 5 files / 17 tests passed |
| `npm run build` | 0 | Vite 5.4.21, 109 modules transformed |
| `npm run dev -- --host 0.0.0.0 --port 5174` | running during smoke | Vite ready on localhost:5174 |
| browser smoke | PASS | 7 routes, 404, sidebar, responsive checks passed |
| source security rg scan | 1 | no matches; expected no-match exit |
| V1 protection diff | 0 | no changed paths |
| backend protection diff | 0 | no changed paths |
