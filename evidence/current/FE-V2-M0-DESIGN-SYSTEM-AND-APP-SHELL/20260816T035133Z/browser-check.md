# Browser verification

Environment: local Vite server `http://localhost:5174`, Codex in-app browser,
canonical viewport 1920×1080.

Results:

- `/overview`, `/vehicles`, `/tasks`, `/monitoring`, `/security`, `/evidence`,
  `/chain`: all navigated and exposed the expected page heading.
- `/route-that-does-not-exist`: rendered `Route unavailable` and `404`.
- sidebar collapse/expand: PASS.
- 1440×900: no unexpected horizontal overflow (`scrollWidth=1433`).
- 1366×768: no unexpected horizontal overflow (`scrollWidth=1359`).
- clean-install browser recheck: Overview heading `1`, primary links `7`,
  application console errors/warnings `[]`.

The browser harness emitted unrelated external Statsig telemetry timeout lines;
the page's own captured error/warning log was empty and the timeout did not
affect route or interaction checks.
