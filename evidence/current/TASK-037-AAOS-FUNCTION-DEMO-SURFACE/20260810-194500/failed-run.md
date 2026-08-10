# Retained failed runtime batch

- timestamp: 2026-08-10 19:56 Asia/Shanghai
- result: ERROR
- component: Android UIAutomator replay

The first sequential four-tab replay returned:

```text
PASS OTA
PASS DIGITAL_KEY
FAIL V2X
PASS TRUST
ERROR: could not get idle state.
```

The WebView animation prevented UIAutomator from reaching its idle-state heuristic during
the V2X sample window. An isolated V2X replay then returned `TITLE=PASS`, `FLOW=PASS`, and
`BOUNDARY=PASS`. No implementation change was required for this timing error. A separate
touch-through issue discovered during visual replay was fixed by consuming WebView touch
events in the native host; the final screenshots were captured after that fix.
