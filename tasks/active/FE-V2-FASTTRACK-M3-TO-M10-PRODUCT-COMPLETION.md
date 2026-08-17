# TASK: FE-V2-FASTTRACK-M3-TO-M10-PRODUCT-COMPLETION

## 状态（五维分离）

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | IN_PROGRESS |
| commit | NONE |
| cr | NONE |
| base_commit | 57b7f05a039fb6e4b87baaffb1b31c3f8f3c1cfa |
| max_remediation_rounds | 2 per milestone |

## Owner authorization

This umbrella package authorizes continuous implementation from the frozen M2
candidate through M3–M10. A passing internal milestone authorizes the next
milestone without a new owner prompt. The implementation agent must still
produce a coherent commit, tests, browser evidence, and a dated acceptance
record at each checkpoint.

Target branch: `feature/console-v2-productization`

Target worktree: `C:\Users\29170\Desktop\AegisDrive-CONSOLE-V2-WT`

Frozen baseline:

```text
V2-G0 = PASS
V2-M0 = PASS
V2-M1 = PASS
V2-M2 = PASS
BASE_COMMIT = 57b7f05a039fb6e4b87baaffb1b31c3f8f3c1cfa
```

## Objective

Complete the Console V2 product candidate across:

```text
M3 Tasks / Operation Orchestration
M4 Monitoring / Runtime Observability
M5 Security Operations
M6 Evidence / Chain of Custody
M7 Chain / Network
M8 Cross-page Product Integration
M9 Real Backend Full-site E2E
M10 Independent Final Product Audit
```

Required primary routes:

```text
/overview
/vehicles
/vehicles/:vehicleId
/tasks
/tasks/:operationId
/monitoring
/security
/security/:incidentId    only when an accepted incident-detail contract exists
/evidence
/evidence/:evidenceId    only when an accepted evidence-detail contract exists
/chain
```

No primary route may remain an M0 placeholder when its milestone is accepted.

## Allowed paths

```text
apps/console-web-v2/**
docs/frontend-v2/**
tasks/active/FE-V2-FASTTRACK-*
evidence/current/FE-V2-FASTTRACK-*
```

Minimal task or project registry updates are allowed only when required by
repository policy and must remain separate from implementation commits.

## Forbidden paths and changes

```text
apps/console-web/**
apps/cloud-api-go/**
apps/cloud-workers-go/**
gateway-v2/**
contracts/**
KERI/**
migrations/**
configs/chain/**
docs/baseline/**
docs/governance/**
evidence/archive/**
tasks/completed/**
*.env
*.pem
*.key
```

Do not modify accepted backend API contracts, public interfaces, protocol
semantics, data models, dependency versions, build configuration, live
deployment configuration, or V1 evidence. Those changes require a separate
CR/ADR and owner decision.

## Permanent truth invariants

```text
UNKNOWN != SUCCESS
UNAVAILABLE != HEALTHY
STALE != CURRENT
HTTP 200 != BUSINESS SUCCESS
tx_hash != ANCHORED
KERI_VALID != AUTHORIZED
REGISTERED != BOUND
BOUND != AVAILABLE
AVAILABLE != AUTHORIZED
EXECUTED != SETTLED
SIMULATED != REAL
frontend != authority
```

No frontend scoring or inferred success may be introduced for health, trust,
risk, threat, confidence, authorization, settlement, or evidence anchoring.

## Architecture invariant

Every new domain must use:

```text
accepted backend / CPDL
    -> API Client
    -> Typed Contract
    -> Domain Adapter
    -> Truth / Semantic Layer
    -> Page View Model
    -> Components / Charts / UI
```

Page components and visual components must not call `fetch()` directly or
construct authority from raw backend fields.

## Fixture isolation

Explicit development fixtures such as `?fixture=1` may remain for local QA.
They must be gated by development mode and explicit opt-in. Production API
failure must never load a fixture or green success state. Add or retain an
automated guard proving fixture isolation.

## Milestone contracts

### M3 — Tasks / Operation Orchestration

Routes: `/tasks`, `/tasks/:operationId`.

Inspect and bind accepted OTA, Digital Key, V2X, governance, evidence-linked,
authorization, execution, settlement/finality, activity, and vehicle-target
contracts. Create `TASK_OPERATION_DATA_BINDING_MATRIX_V2.md`.

The Tasks Center must contain KPI, filters/search, operation board, timeline,
and selected-operation detail. Operation detail must expose Overview,
Authorization, Targets, Execution, Evidence, and Activity. Canonical backend
states remain visible; any cross-domain lifecycle projection is labeled
`DERIVED`. OTA execution and V2X location remain explicitly `SIMULATED` unless
accepted backend truth changes. Links to Vehicle360, Evidence, Security, and
Chain must preserve canonical identifiers and never point to broken routes.

### M4 — Monitoring / Runtime Observability

Route: `/monitoring`.

Inspect accepted health, runtime, worker, gateway, vehicle availability,
activity, network, chain, evidence-worker, OTA/V2X-worker, dependency, and
regional sources. Create `MONITORING_DATA_BINDING_MATRIX_V2.md`.

Implement real charts or snapshot/event views where data supports them:
service health, API latency, gateway/vehicle heartbeat, throughput, queue,
worker, dependency, regional availability, and runtime logs. Never turn one
snapshot into fake history, never randomize chart data, and expose stale,
unknown, unavailable, empty, and error states.

### M5 — Security Operations

Routes: `/security` and `/security/:incidentId` only if supported.

Inspect accepted security events, incidents, alerts, reason codes, affected
assets, authorization denials, firmware integrity, credential/V2X/OTA
anomalies, evidence links, and response/containment state. Create
`SECURITY_OPERATIONS_DATA_BINDING_MATRIX_V2.md`.

Implement incident/alert KPI, queue, affected assets, security visualization,
case detail, evidence linkage, timeline, and response/containment display.
Mutation actions stay disabled or absent unless an accepted mutation API and
clear semantics exist. Do not invent threat, trust, risk, or confidence scores,
incident IDs, attack arcs, or response success.

### M6 — Evidence / Chain of Custody

Routes: `/evidence` and `/evidence/:evidenceId` only if supported.

Inspect accepted evidence contracts for records, operations, vehicles, event
type, sequence, batch, Merkle root/proof, anchor, transaction/block,
verification, integrity, and timestamps. Create
`EVIDENCE_DATA_BINDING_MATRIX_V2.md`.

Implement the real lifecycle visualization EVENT → BATCH → MERKLE ROOT →
ON-CHAIN ANCHOR → SETTLEMENT, evidence KPI/state summary, records,
search/filter, selected evidence, batch detail, proof viewer, anchor
transaction, and verification activity. `tx_hash` alone is never ANCHORED;
PENDING_RECEIPT is not success; NOT_CHECKED is not verified; missing proof
does not receive generated sibling hashes.

### M7 — Chain / Network

Route: `/chain`.

Inspect accepted chain identity, head/block, canonical contract manifest,
contract verification, transactions/finality, Besu status, peers/validators,
and anchor activity. Create `CHAIN_NETWORK_DATA_BINDING_MATRIX_V2.md`.

Implement chain identity, network status, contract registry/health,
block/runtime state, transactions/activity, anchor activity, and node/network
views only where supported. Historical contract code is not canonical runtime
identity. Do not fabricate validators, peer links, topology, TPS, or history.

### M8 — Cross-page Product Integration

Make the seven primary pages behave as one product. Preserve
`vehicle_id`, `operation_id`, `evidence_id`, `incident_id`, and `gateway_id`
through route params or explicit query context. Verify these storylines:

```text
Overview -> Vehicles / Monitoring / Security / Evidence / Chain
Tasks -> Vehicle360 / Evidence / Security / Chain
Security -> Vehicle360 / Evidence
Evidence -> Vehicle360 / Tasks / Chain
Vehicle360 -> Tasks / Evidence
```

No dead-end panels or broken future links. Basic deep links must not depend on
a brittle global store.

### M9 — Real Backend Full-site E2E

Use an accepted safe backend environment read-only. Main acceptance runs with
fixtures OFF. Verify Overview, Vehicles, Vehicle360, Tasks, Monitoring,
Security, Evidence, Chain, cross-page navigation, and authentication/session
behavior where applicable against real `/console/*` and accepted backend
contracts. Legitimate zero data must render as zero/empty/NOT_AVAILABLE.

Verify 401, 403, 404, backend unavailable, partial domain failure, stale data,
chain dependency failure, and KERI dependency failure where surfaced. Create
`CONSOLE_V2_REAL_BACKEND_TRACEABILITY_MATRIX.md` mapping every visible
production metric to endpoint, source field, authority, and freshness.

### M10 — Independent Final Product Audit

Perform an independent audit of architecture, truth semantics, API bindings,
fixture isolation, fake data, simulations, routing, cross-page links, visual
consistency, responsive behavior, accessibility basics, security, performance,
build/tests, V1 isolation, and backend isolation.

Search specifically for missing→success, undefined→healthy, HTTP 200→completed,
tx_hash→ANCHORED, KERI valid→authorized, BOUND→available, fixture fallback,
hardcoded green status, fake KPI/chart/geography, and unsafe mutations.

At 1920x1080, 1440x900, and 1366x768 verify the primary pages and sidebar
expanded/collapsed. Check Three.js lifecycle, chart rerenders, polling,
navigation, memory/listener cleanup, large tables, secrets, JWT logging,
unsafe HTML, XSS sinks, authorization bypass, and sensitive metadata.

Ordinary P0/P1 frontend defects are fixed, retested, and reaudited within the
two remediation rounds. Do not accept with unresolved P0/P1.

## Regression and protection gates

At every milestone:

```text
apps/console-web/** changes = 0
backend path changes = 0
M1 particle globe / 3,284 particles / 177 boundaries = PASS
M2 Vehicles / Vehicle360 / truth separation = PASS
fixture isolation = PASS
fake production data scan = PASS
security scan = PASS
```

M1/M2 must not be redesigned. Shared generic improvements are allowed only if
they do not change Overview or Vehicles semantics/visual behavior and all
regressions remain passing.

## Verification commands

From `apps/console-web-v2` run at each coherent checkpoint:

```text
npm ci
npm run typecheck
npm run lint
npm run test -- --run
npm run build
```

Browser/IAB is the primary rendered QA surface. Verify page identity, nonblank
content, no framework overlay, console health, screenshots, and at least one
real interaction per milestone. Use 1920x1080, 1440x900, and 1366x768 for
final desktop QA; mobile is a degradation check.

## Evidence requirements

Use one umbrella root:

```text
evidence/current/FE-V2-FASTTRACK-M3-TO-M10-PRODUCT-COMPLETION/<RUN_ID>/
```

Each milestone records under its own subdirectory:

```text
M3-tasks/
M4-monitoring/
M5-security/
M6-evidence/
M7-chain/
M8-cross-page/
M9-real-backend/
M10-final-audit/
```

Each substage must include baseline, changed paths, binding matrix, tests,
truth checks, browser QA, screenshots, responsive check, regression,
protection scans, verdict, and reproducible command output. The root must
include `FINAL_REPORT.md` and `manifest.sha256`. Failed runs are retained with
the appropriate result and failed checks.

## Commit discipline

Use coherent commits by milestone and intent. Do not create one giant commit,
status-only commits, or mixed governance/implementation/evidence commits.

```text
docs(console-v2): authorize fast track
feat(console-v2): implement m3 tasks
test(console-v2): verify m3 tasks
feat(console-v2): implement m4 monitoring
...
feat(console-v2): integrate cross-page flows
test(console-v2): verify real backend e2e
chore(console-v2): record m10 final audit
```

## Stop conditions

Continue automatically after an internal PASS. Stop and report when:

1. an Owner-level product or policy decision is required;
2. an API contract, public interface, protocol, data model, state machine,
   dependency, security boundary, or release-gate change is required;
3. V1, backend, live deployment, or destructive live state would need change;
4. an unresolved P0/P1 remains after two reasonable remediation rounds;
5. a required external backend/environment is unavailable after safe read-only
   alternatives are exhausted;
6. M10 independent final audit is complete.

If all M3–M10 gates pass, final verdict is
`AEGISDRIVE_CONSOLE_V2 = ACCEPTED`. Do not replace V1, change production
deployment, modify live runtime, or remove V1; cutover remains a separate
Owner decision.
