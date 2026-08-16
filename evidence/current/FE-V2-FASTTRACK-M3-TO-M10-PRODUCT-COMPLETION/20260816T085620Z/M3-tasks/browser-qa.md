# M3 Browser QA

## Real backend / degraded state

- `/tasks` loaded without the fixture query.
- KPI values remained `—` and state remained `UNAVAILABLE`.
- Board and records showed the unavailable state; no fixture operation IDs appeared.
- Browser app logs: no application error or warning entries.

## Explicit development fixture

- `/tasks?fixture=1` loaded only in development mode.
- Five fixture operations rendered across PLANNED, AUTHORIZED, RUNNING, SETTLED, and FAILED columns.
- Search `op-dk-0001` reduced the board and table to one matching operation.
- Selecting `op-ota-0007` updated the right-side operation summary.
- `Open Operation360` navigated to `/tasks/op-ota-0007?fixture=1`.
- Operation360 rendered canonical operation ID, raw `EXECUTING`, `RUNNING · DERIVED`, stage refs, evidence IDs, and Vehicle360 / Evidence links.
- Invalid fixture detail `/tasks/op-dk-0001?fixture=1` rendered `Operation not found`; it did not invent a detail record.
- `tx_hash` empty + positive `block_number` rendered `PENDING_RECEIPT`, not `ANCHORED`.

## Responsive

- Viewport: 390 × 844.
- Operation360 rendered without horizontal overflow (`scrollWidth = 390`).
- Desktop Tasks board screenshot and mobile Operation360 screenshot are stored beside this report.

## Screenshots

- `tasks-board-desktop.png`
- `tasks-degraded.png`
- `operation360-mobile.png`
