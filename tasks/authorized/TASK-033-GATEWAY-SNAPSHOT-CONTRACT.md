# TASK-033 Gateway V2 Snapshot Contract Alignment

## Status

| Field | Value |
|------|------|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_INTEGRATION |
| final_status | ACTIVE |
| parent | CR-004 / TASK-027 |
| base_commit | a15ea5db30e5d2d5e30840fd59ccbdc61d6d57b7 |
| max_remediation_rounds | 2 |

## Authorization

The project owner authorized continuation of unfinished tasks. CR-004 already ratifies the
Gateway V2 presentation endpoint, and TASK-027 identified a concrete implementation drift:
the registered handler emits the legacy `gateway-journal` payload instead of the existing
`internal/presentation.Snapshot` contract.

## Goal

Align `GET /api/v2/gateway/presentation/snapshot` with the already approved Gateway V2
snapshot shape so the AAOS read-only client can consume a real Gateway response. The handler
must remain fail-closed and Gateway-only.

## Allowed paths

```text
apps/aegistrust-gateway-go/internal/service/service.go
apps/aegistrust-gateway-go/internal/service/service_test.go
apps/aegistrust-gateway-go/go.mod
tasks/authorized/TASK-033-GATEWAY-SNAPSHOT-CONTRACT.md
evidence/current/TASK-033-GATEWAY-SNAPSHOT-CONTRACT/**
```

## Forbidden paths

```text
apps/aaos-cockpit/**
packages/**
docs/baseline/**
docs/governance/**
docs/protocols/**
外部依赖版本、数据库 schema、公共 API 类型、VHAL/CarUx、Cloud/Simulator/write endpoints
evidence/archive/**
tasks/completed/**
```

## Contract rules

- Return `gateway_id`, `source=gateway-v2`, integer `observed_at`, `connectivity`, `signals`,
  `events`, `interactive`, and `terminal_verified`.
- Derive connectivity from Gateway readiness; an unready Gateway is `OFFLINE` and never
  interactive.
- Use safe unknown vehicle signals (`gear=UNKNOWN`) until a real vehicle signal provider is
  wired; do not invent a parked or terminal-success state.
- The endpoint remains read-only and must not call Cloud, DB writes, Simulator, or any
  execution path.
- Preserve the existing HTTP method guard and JSON content type.
- The module manifest may declare the already-replaced local `aegisdrive/canonical` module;
  no external dependency version may be added or changed.

## Acceptance commands

```powershell
$env:GOWORK='off'
go test ./internal/service ./internal/presentation
git diff --check
```

The service contract test must prove the legacy `gateway-journal`/`gateway_state` fields are
absent and the V2 fields are present. A separate live GET against a started Gateway is part of
TASK-027 integration evidence.

## Completion criteria

All acceptance commands pass, evidence is archived under the task directory, and the
implementation/evidence commits are kept separate from later status updates.
