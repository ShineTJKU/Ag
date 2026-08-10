# TASK-035 AAOS Immersive Vehicle Cockpit Redesign

## Status

| Field | Value |
|------|------|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_AUDIT |
| final_status | ACTIVE |
| parent | TASK-027 / TASK-031 |
| max_remediation_rounds | 2 |

Evidence: `evidence/current/TASK-035-AAOS-IMMERSIVE-COCKPIT-REDESIGN/20260810-183000/`

## Closure record

- implementation_commit: `5ea6b02`
- validation: `assembleDebug --offline` PASS; `lintDebug --offline` PASS
- runtime: APK installed on `emulator-5554`; Model Y rendered upright; read-only rails
  and Gateway V2 source remained visible while the Gateway endpoint was unavailable
- status_commit: `fa0e4bb`

## Goal

Replace the flat card wall with an AAOS-ready immersive cockpit: a central interactive 3D
vehicle model, restrained telemetry rails, a trust spine, and a bottom domain dock. The
screen remains read-only and continues to consume only the Gateway V2 snapshot.

## Design direction

- Deep graphite cabin palette with cyan vehicle telemetry and green trust confirmation.
- Tesla Model Y from the repository material library as the replaceable hero model.
- Center stage is deliberately quiet; panels carry only information needed while parked.
- No new business actions, Cloud calls, Simulator calls, VHAL claims, or terminal inference.
- WebView is used only as a local 3D renderer; native Android remains the owner of Gateway
  status and read-only safety messaging.

## Allowed paths

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/assets/vehicle/**
tasks/authorized/TASK-035-AAOS-IMMERSIVE-COCKPIT-REDESIGN.md
evidence/current/TASK-035-AAOS-IMMERSIVE-COCKPIT-REDESIGN/**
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
./gradlew.bat --no-daemon --console=plain assembleDebug --offline
./gradlew.bat --no-daemon --console=plain lintDebug --offline
```

Runtime check: APK installs on the configured AAOS AVD, the center model renders, Gateway
source/connection remains visible, and the page stays read-only when the snapshot is
offline or stale.
