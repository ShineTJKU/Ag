# TASK-036 AAOS Vehicle Home Redesign

## Status

| Field | Value |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_AUDIT |
| final_status | ACTIVE |
| base_commit | f69e9402cbe9a13fd01f304e7954a8f411c11e6b |
| parent | TASK-035 |
| max_remediation_rounds | 2 |

Evidence: `evidence/current/TASK-036-AAOS-VEHICLE-HOME-REDESIGN/20260810-191500/`

Closure record:

- implementation_commit: `b214b57`
- evidence_commit: `bc9f1c4`
- validation: assembleDebug PASS; lintDebug PASS; AAOS runtime assertions PASS

## Goal

Replace the panel-heavy cockpit with a modern parked-vehicle home screen based on the
user-provided reference: the vehicle and environmental depth dominate the canvas, while
driving state, time, trust status, and familiar lighting controls float quietly around the
edges. Keep Gateway V2 as the only live data source and keep all controls read-only.

## Design contract

- Subject: an AegisDrive parked-vehicle digital-twin home screen for an AAOS demo.
- Single job: show the vehicle first, then make its current Gateway trust state legible at
  a glance without turning the screen into an operations dashboard.
- Palette: Horizon Blue `#0A78C7`, Ice Cyan `#59E2F2`, Dawn Mist `#E9D9D3`, Deep Lake
  `#052F55`, Glass Navy `#082A45`, Signal Amber `#FFB547`.
- Type: Android sans for time and primary status; condensed uppercase utility labels only
  for compact system metadata.
- Layout: edge-to-edge sky/ground stage, large three-quarter vehicle, top driving strip,
  left time/date, bottom lighting controls, small trust capsule at the upper-right.
- Signature: the vehicle sits across a luminous horizon with a soft reflection/shadow,
  making the digital twin itself the interface rather than a card inside the interface.

## Allowed paths

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/assets/vehicle/index.html
apps/aaos-cockpit/app/src/main/assets/vehicle/vehicle_viewer_entry.js
apps/aaos-cockpit/app/src/main/assets/vehicle/vehicle_viewer.js
tasks/authorized/TASK-036-AAOS-VEHICLE-HOME-REDESIGN.md
evidence/current/TASK-036-AAOS-VEHICLE-HOME-REDESIGN/**
```

## Forbidden paths

```text
apps/aegistrust-gateway-go/**
packages/**
docs/baseline/**
docs/governance/**
VHAL/CarUxRestrictions integration, write endpoints, public protocol/schema, dependencies
evidence/archive/**
tasks/completed/**
```

## Acceptance

```powershell
./gradlew.bat :app:assembleDebug --offline
./gradlew.bat :app:lintDebug --offline
```

Runtime check on the configured AAOS AVD:

1. the Tesla Model Y is upright, large, and visible in a three-quarter view;
2. no full-height telemetry or trust panels obscure the vehicle;
3. time/date, vehicle state, Gateway trust capsule, and bottom lighting strip are visible;
4. the page remains read-only while Gateway is unavailable or stale.
