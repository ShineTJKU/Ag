# Console V2 M8 — Cross-page integration matrix

## Canonical product links

| Origin | Destination | Correlation key | Context rule |
| --- | --- | --- | --- |
| Overview | Vehicles / Monitoring / Security / Evidence / Chain | page capability | preserves development QA context only |
| Vehicles | Vehicle360 | `vehicle_id` | URL-encodes the canonical vehicle id |
| Tasks | Operation360 | `operation_id` | URL-encodes the canonical operation id |
| Tasks | Vehicle360 | returned `vehicle_id` | no link when vehicle id is unavailable |
| Operation360 | Evidence | operation-bound evidence references | base Evidence route; no fabricated evidence id query |
| Operation360 | Vehicle360 | returned chain vehicle id | no link when absent |
| Security Operations | Vehicle360 | returned `vehicle_id` | no link for `NOT_AVAILABLE` |
| Evidence | Vehicle360 / Operation360 | returned vehicle / operation id | no link for unavailable ids |
| Vehicle360 | Tasks / Security / Evidence | page capability | preserves development QA context only |

## Route context helper

`src/router/context.ts` is the single route-context adapter. It carries `?fixture=1` only when both conditions hold:

```text
import.meta.env.DEV === true
AND
current search contains fixture=1
```

In production, `contextRoute()` returns a normal route without fixture state. This prevents a failed `/console/*` binding from silently switching to demo data.

## Interaction acceptance

- Overview → Vehicles retains `?fixture=1` during browser QA.
- Evidence → Vehicle360 retains the vehicle id and fixture context.
- Operation360 → Evidence retains the fixture context and evidence surface.
- Vehicle360 → Vehicles retains the fixture context.
- No cross-page link assumes a missing vehicle, operation, evidence, or peer identifier.
