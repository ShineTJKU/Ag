# TASK-027 integration replay

- task: TASK-027-AAOS-GATEWAY-DATA
- result: PASS (integration path)
- timestamp: 2026-08-10T17:46:29+08:00
- environment: Windows; Android emulator `emulator-5554` / `Automotive_1408p_landscape`; Gateway on `127.0.0.1:8081`; ADB reverse `tcp:8081 -> tcp:8081`

## Live Gateway response

```text
HTTP/1.1 200 OK
Content-Type: application/json
{"gateway_id":"gateway-live-1","source":"gateway-v2","observed_at":1786354826,"connectivity":"ONLINE","signals":{"speed_kph":0,"gear":"UNKNOWN","battery_pct":0},"events":null,"interactive":false,"terminal_verified":false}
```

The response is produced by a running `aegistrust-gateway-go` process and contains no
legacy `gateway_state` field. `events:null` is accepted by the AAOS parser as an empty,
read-only event list.

## AAOS runtime evidence

The debug endpoint is now `http://127.0.0.1:8081` and the emulator uses ADB reverse because
this AVD has no `eth0` route to `10.0.2.2` (`Network is unreachable`). After reinstalling
the debug APK and launching `com.aegisdrive.cockpit`, the UI dump contained:

```text
FOUND gateway-v2
FOUND ONLINE · gateway-live-1
FOUND observed_at
FOUND UNKNOWN
FOUND Read-only / blocked
```

The badge was `HISTORICAL SNAPSHOT` in the captured dump because the client’s 30-second
freshness gate elapsed while the UI dump was collected; the connection/source fields still
show the real Gateway snapshot and no preview fallback.

## Build gates

```text
:app:assembleDebug — BUILD SUCCESSFUL
:app:lintDebug     — BUILD SUCCESSFUL
```
