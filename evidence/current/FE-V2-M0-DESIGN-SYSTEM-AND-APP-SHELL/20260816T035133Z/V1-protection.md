# V1 protection

Command:

```text
git diff --name-only 8efc042bbc9b66d5059577eb9b1da41371bd017c -- apps/console-web
```

Result: `PASS` — no output. No V1 source, router, store, styles, or tests were
changed by M0.
