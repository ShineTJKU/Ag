# AegisDrive Qt Cockpit

Qt QML cockpit inspired by open automotive dashboard layouts and adapted for the
AegisDrive simulator/Gateway runtime.

Run:

```powershell
scripts/run_qt_cockpit.ps1
```

The cockpit reads:

- `GET /simulator/cockpit/state`
- `GET /simulator/events`
- `GET /gateway/profile`

Actions:

- Unlock: `POST /simulator/digital-key/request`
- OTA install: `POST /gateway/ota/install`
- V2X injection: `POST /simulator/v2x/message`
- Runtime scenario load: `POST /simulator/scenarios/apply`
- Runtime reset: `POST /simulator/state/reset`
- Runtime event clear: `POST /simulator/events/clear`

It never writes Cloud, MySQL, Besu, or local simulator state directly.
