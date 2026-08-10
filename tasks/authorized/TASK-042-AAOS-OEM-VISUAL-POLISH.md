# TASK-042 AAOS OEM-grade Vehicle Home Visual Polish

## Status

| Field | Value |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_AUDIT |
| final_status | ACTIVE |
| base_commit | 064e02a888ca73a71c5d8a23416845fa24fae498 |
| parent | TASK-037 |
| max_remediation_rounds | 2 |

Evidence: `evidence/current/TASK-042-AAOS-OEM-VISUAL-POLISH/20260810T132802Z/`

Closure record:

- implementation_commit: `0dc92c5`
- evidence_commit: `7564bb3` (boundary correction: `1e6ebd3`)
- base_repin: implementation began from `064e02a` after a concurrent RM2 commit landed
  between task authorization and the AAOS feature commit; the task diff remains AAOS-only
- validation: assembleDebug PASS; lintDebug PASS; five-state AAOS runtime replay PASS
- deferred boundary: Vehicle Service, VHAL, OTA/V2X event transport, and production
  actuation remain deferred until the OVB integration slice

## Goal

Replace the fixed domain-tab/process-sheet presentation with an OEM-grade vehicle home
surface. The vehicle remains continuously visible while user-facing state changes appear
as short-lived, contextual feedback. This task is visual and interaction prototyping only;
Vehicle Service, VHAL, OTA/V2X transport wiring, and production actuation remain deferred
until the OVB integration slice.

## Design contract

- The 3D vehicle is the primary information surface, not a decorative illustration.
- No architecture flow, protocol step, evidence chain, or backend module list is rendered
  on the customer-facing home screen.
- Digital-key preview changes lock state in place and gives a brief vehicle-state pulse.
- OTA preview uses one compact progress card and one completion notice; it never opens a
  dedicated process page.
- V2X preview uses an amber road-hazard alert that disappears after acknowledgement.
- Preview-triggered states are visibly labelled `视觉预演`; no preview may be presented as
  a real Gateway or VHAL result.
- Real Gateway snapshot values remain read-only and continue to drive the existing source,
  connectivity, gear, speed, battery, and event bindings.
- Visual tokens: horizon blue, deep ocean glass, ceramic white, signal cyan, success mint,
  and hazard amber; large type is light, controls are medium, supporting copy is regular.

## Allowed paths

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/assets/vehicle/index.html
tasks/authorized/TASK-042-AAOS-OEM-VISUAL-POLISH.md
evidence/current/TASK-042-AAOS-OEM-VISUAL-POLISH/**
```

## Forbidden paths

```text
apps/aegistrust-gateway-go/**
apps/cloud-workers-go/**
packages/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/domain/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/data/**
apps/aaos-cockpit/app/build.gradle.kts
apps/aaos-cockpit/app/src/main/AndroidManifest.xml
docs/baseline/**
docs/governance/**
Vehicle Service, VHAL, CarUxRestrictions, write endpoints, public protocol/schema, dependencies
evidence/archive/**
tasks/completed/**
```

## Acceptance

```powershell
./gradlew.bat :app:assembleDebug --offline
./gradlew.bat :app:lintDebug --offline
```

Runtime checks:

1. the 3D vehicle is unobscured and remains the visual center in the default state;
2. fixed OTA/DK/V2X/trust tabs and the written process sheet are absent;
3. Digital Key preview visibly toggles lock state and shows a short-lived confirmation;
4. OTA preview renders contextual progress and a completion state without a process page;
5. V2X preview renders a contextual hazard alert without navigating away from the vehicle;
6. every locally triggered preview is labelled `视觉预演` and makes no real execution claim;
7. real Gateway values remain read-only and no new write/VHAL integration exists.
