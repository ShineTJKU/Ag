# FE-V2-M2-VEHICLES-AND-VEHICLE360

## TASK_ID

`FE-V2-M2-VEHICLES-AND-VEHICLE360`

## STATUS

`AUTHORIZED / READY_FOR_IMPLEMENTATION`

## BASE_COMMIT

`ec592fe078cc4da54f4b6679163480e7ee1acdb9`

Target branch: `feature/console-v2-productization`  
Target worktree: `C:\Users\29170\Desktop\AegisDrive-CONSOLE-V2-WT`

## SCOPE

Implement the first vehicle-centric Console V2 domain:

- `/vehicles`
- `/vehicles/:vehicleId`
- fleet KPI strip, bounded CPDL cursor list, current-page search/filter,
  selected vehicle rail, and truthful fleet distribution surface;
- Vehicle360 overview, identity & key, authorization / digital key, OTA,
  V2X, reputation, evidence, and activity sections;
- typed CPDL adapter, semantic truth normalization, explicit vehicle view
  models, route-safe links, loading/error/unavailable/stale/unknown states;
- responsive/accessibility coverage and M1 regression verification.

M1 Overview is frozen. M2 may import M1 geography modules but may not change
Overview semantics, layout, business bindings, or the globe engine.

## ALLOWED_PATHS

```text
tasks/active/FE-V2-M2-VEHICLES-AND-VEHICLE360.md
docs/frontend-v2/VEHICLES_ARCHITECTURE_V2.md
docs/frontend-v2/VEHICLE_DATA_BINDING_MATRIX_V2.md
docs/frontend-v2/VEHICLE360_INFORMATION_ARCHITECTURE_V2.md
docs/frontend-v2/VEHICLE_TRUTH_MODEL_V2.md
apps/console-web-v2/src/api/vehicle.ts
apps/console-web-v2/src/contracts/vehicle.ts
apps/console-web-v2/src/services/vehicle.ts
apps/console-web-v2/src/composables/useVehiclesViewModel.ts
apps/console-web-v2/src/composables/useVehicle360ViewModel.ts
apps/console-web-v2/src/view-models/vehicles.ts
apps/console-web-v2/src/view-models/vehicle360.ts
apps/console-web-v2/src/components/vehicle/**
apps/console-web-v2/src/components/common/**
apps/console-web-v2/src/pages/VehiclesPage.vue
apps/console-web-v2/src/pages/Vehicle360Page.vue
apps/console-web-v2/src/router/index.ts
apps/console-web-v2/src/styles/**
apps/console-web-v2/src/**/*.spec.ts
apps/console-web-v2/src/**/*.spec.tsx
apps/console-web-v2/tests/**
evidence/current/FE-V2-M2-VEHICLES-AND-VEHICLE360/**
```

The `components/common/**` and `styles/**` allowances are for additive,
reusable M2 primitives only. Existing Overview product code is not in scope.

## FORBIDDEN_PATHS

```text
apps/console-web/**
apps/cloud-api-go/**
apps/cloud-workers-go/**
apps/vehicle-ingress-go/**
contracts/**
docs/baseline/**
docs/governance/**
evidence/archive/**
tasks/completed/**
package.json
pnpm-lock.yaml
apps/console-web-v2/package.json
apps/console-web-v2/package-lock.json
```

No V1 imports, backend changes, API contract changes, dependency changes,
secret files, or production fixture data are allowed.

## TRUTH_INVARIANTS

1. `REGISTERED`, `BOUND`, `AVAILABLE`, and `AUTHORIZED` are independent facts.
2. `REGISTERED` never implies `BOUND`.
3. `BOUND` never implies `AVAILABLE`.
4. `AVAILABLE` never implies `AUTHORIZED`.
5. KERI/control identity validity never implies Effective Authority.
6. Provenance (`authority`) is not Effective Authority status.
7. Missing authority normalizes to `UNKNOWN`; unknown is never green/success.
8. A `tx_hash` without authoritative anchor state is not `ANCHORED`.
9. No location fields means `LOCATION = NOT_AVAILABLE`; no random, seeded,
   vehicle-id-derived, or capital-city coordinates.
10. OTA execution is visibly `SIMULATED`; V2X location is visibly `SIMULATED`.
11. Unsupported Reputation, OTA detail, V2X detail, Digital Key detail, and
    evidence-record links are `NOT_AVAILABLE`, not inferred from counts.
12. No Health Score, Trust Score, Risk %, or frontend-weighted score.
13. Page components consume Vehicle View Models and never call `fetch()` or
    infer authority from raw DTOs.

## ROUTES

```text
/vehicles
/vehicles/:vehicleId
```

The route parameter is the backend CPDL `vehicle_id`. Direct Vehicle360 load
must work. A missing vehicle is rendered as `NOT_FOUND`; no generic detail is
created. Future deep links must be disabled or route to an existing base page
when their target domain is not yet implemented.

## DATA_BINDINGS

Authoritative product entry points:

| Capability | Endpoint | Contract fact |
|---|---|---|
| Fleet list | `GET /console/vehicles?limit=&cursor=` | cursor page, vehicle_id/model/owner, binding block, summary counts, page authority/freshness |
| Vehicle360 | `GET /console/vehicles/{id}` | vehicle block, binding, identity projection, governance grants, operations/evidence counts, provenance/freshness |
| Activity | `GET /console/vehicles/{id}/activity` | operation_id mainline, domain/status/timestamp/evidence_count |

The V2 client resolves these as `/api/console/*` through the existing V2 API
client base URL. Domain APIs and V1 adapters are not allowed as fallbacks.

## DONE_CRITERIA

- `/vehicles` and `/vehicles/:vehicleId` are real routes, not placeholders.
- Fleet list is bounded and cursor-aware; no full-fleet download for first page.
- Search/filter/selection update live UI state without breaking truth semantics.
- Selected vehicle links to canonical Vehicle360 and remains URL-compatible.
- Vehicle360 direct-load, tabs, activity, and safe cross-page link affordances work.
- All canonical truth separations and simulation/anchor rules have tests.
- Loading, empty, unavailable, stale, permission-denied, error, and not-found
  states are explicit.
- No fake coordinates or production fixture records exist.
- Overview remains behaviorally unchanged and M1 tests remain passing.
- V1 and backend changed-path scans are zero.

## TEST_GATES

Run from `apps/console-web-v2`:

```text
npm run test
npm run typecheck
npm run lint
npm run build
```

Also run browser E2E and responsive checks for 1920x1080, 1440x900, and
1366x768, plus M1 Overview mount/globe/geography/layer regression checks.

Required automated coverage includes fleet mapping, state separation,
search/filter, selection, Vehicle360 routing/direct load, 404, UNKNOWN/STALE,
API errors, simulated OTA/V2X, and anchor discipline.

## EVIDENCE_REQUIREMENTS

Archive every M2 validation run under:

```text
evidence/current/FE-V2-M2-VEHICLES-AND-VEHICLE360/<RUN_ID>/
```

The archive must contain baseline, task package, changed paths, binding
matrix, truth tests, unit tests, browser E2E, screenshots, responsive results,
M1 regression, V1/backend protection scans, fake-data/security scans,
typecheck, lint, build, final report, and `manifest.sha256`.

Required screenshots:

```text
vehicles-global.png
vehicles-filtered.png
vehicles-selected.png
vehicle360-overview.png
vehicle360-identity.png
vehicle360-ota.png
vehicle360-evidence.png
vehicles-1366.png
```

## STOP_CONDITIONS

Stop and report `FAIL`, `ERROR`, or `BLOCKED` if any hard invariant is broken,
if a required contract is unavailable without a truthful unavailable state, if
M1/V1/backend protection fails, if an allowed-path boundary is exceeded, or if
the same remediation cause reaches two rounds. If M2 passes, stop; do not begin
M3 Tasks.
