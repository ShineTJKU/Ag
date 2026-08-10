# TASK-032 AAOS Emulator Gateway Transport

## Status

| Field | Value |
|------|------|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED (d94643d) |
| acceptance_status | EVIDENCE_RECORDED |
| final_status | READY_FOR_REVIEW |
| depends_on | TASK-027, TASK-030 |
| max_remediation_rounds | 2 |

## Authorization

Product Owner requested creation of a vehicle emulator and repair of the runtime
blockers. This task is limited to the debug-only Android transport needed for the
controlled emulator endpoint `http://10.0.2.2:8081`.

## Goal

Allow the debug AAOS emulator build to reach the host Gateway over the explicitly
configured emulator endpoint while keeping the production manifest and release
variant free of cleartext transport permission.

## Allowed paths

```text
apps/aaos-cockpit/app/src/debug/AndroidManifest.xml
apps/aaos-cockpit/app/src/debug/res/xml/debug_network_security_config.xml
tasks/authorized/TASK-032-AAOS-EMULATOR-TRANSPORT.md
evidence/current/TASK-032-AAOS-EMULATOR-TRANSPORT/**
```

## Forbidden paths

```text
apps/aaos-cockpit/app/src/main/**
apps/aegistrust-gateway-go/**
packages/**
docs/baseline/**
docs/governance/**
docs/protocols/**
build.gradle / dependency versions / public APIs / production TLS
```

## Acceptance

```powershell
./gradlew.bat --no-daemon --console=plain assembleDebug --offline
./gradlew.bat --no-daemon --console=plain lintDebug --offline
adb -s emulator-5554 install -r app/build/outputs/apk/debug/app-debug.apk
adb -s emulator-5554 shell am start -n com.aegisdrive.cockpit/.MainActivity
adb -s emulator-5554 shell dumpsys activity activities
```

The runtime must no longer fail with Android cleartext-policy denial. A refused
or schema-invalid Gateway response remains a separate fail-closed blocker and
must not be reported as LIVE.
