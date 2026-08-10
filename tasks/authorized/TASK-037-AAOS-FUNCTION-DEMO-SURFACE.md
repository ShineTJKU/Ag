# TASK-037 AAOS Translucent Function Demo Surface

## Status

| Field | Value |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_AUDIT |
| final_status | ACTIVE |
| base_commit | a5c1c1efc0e36da29d3f92f4fe3b6a5d9bfd85d1 |
| parent | TASK-036 |
| max_remediation_rounds | 2 |

Evidence: `evidence/current/TASK-037-AAOS-FUNCTION-DEMO-SURFACE/20260810-194500/`

Closure record:

- implementation_commit: `e26f1da`
- evidence_commit: `31c19bb`
- validation: assembleDebug PASS; lintDebug PASS; five-mode AAOS replay PASS

## Goal

Give the vehicle home screen a lighter translucent technology treatment and add a compact
read-only function-demo surface for OTA, Digital Key, V2X, and the trust chain. The vehicle
remains the visual subject. Feature selection only changes presentation; it must not call
write APIs, fabricate domain results, or imply VHAL control.

## Design contract

- Glass layers: navy `#052F55` at 22–42% opacity with one-pixel Ice Cyan borders.
- Active feature: Horizon Blue `#0A8FDC` at 72% opacity; inactive tabs remain transparent.
- Vehicle mode keeps the lighting strip visible. Domain modes replace it with a single
  bottom glass sheet containing the real Gateway event state and a neutral process map.
- Function island: `车辆 / OTA升级 / 数字钥匙 / V2X / 信任链`.
- Static process labels explain system architecture; only Gateway snapshot data may mark
  an operation state, receipt, freshness, or verified terminal.

## Allowed paths

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
tasks/authorized/TASK-037-AAOS-FUNCTION-DEMO-SURFACE.md
evidence/current/TASK-037-AAOS-FUNCTION-DEMO-SURFACE/**
```

## Forbidden paths

```text
apps/aegistrust-gateway-go/**
packages/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/domain/**
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/data/**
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

Runtime checks:

1. translucent glass status, trust, lighting, and function-island surfaces remain legible;
2. vehicle mode shows the lighting strip;
3. OTA, Digital Key, V2X, and Trust tabs open a compact feature sheet;
4. no feature tab invokes a business write or claims completion without Gateway evidence;
5. the Tesla model remains unobscured as the primary visual subject.
