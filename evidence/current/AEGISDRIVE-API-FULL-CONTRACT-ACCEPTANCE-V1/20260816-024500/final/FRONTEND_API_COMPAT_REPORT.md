# FRONTEND_API_COMPAT_REPORT (AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 §82)

Generated: 2026-08-15T19:16:56.109Z

- Backend production routes (inventory): 167
- Frontend (console-web) API call paths found in source: 114

## Method

Frontend call sites were extracted from apps/console-web/src (Vue/TS) and each
call path was matched against the backend production route inventory
(API_ROUTE_INVENTORY.json) by exact path or param-template equivalence.
console-web is NOT refactored in this task (§82: backend must generate the report).

## Result

- Frontend call paths matching a backend route: 93
- Frontend call paths with NO backend route match (need triage): 21

### Unmatched frontend paths (sample)
- `/api/v1/digital-key/decisions`
- `/api/v1/digital-key/grants`
- `/api/v1/digital-key/requests`
- `/api/v1/gateway/context/evaluate`
- `/api/v1/gateway/context/latest`
- `/api/v1/gateway/digital-key/request`
- `/api/v1/gateway/evidence/events`
- `/api/v1/gateway/ota/install`
- `/api/v1/gateway/ota/verify-install`
- `/api/v1/gateway/risks`
- `/api/v1/gateway/risks?limit=${limit}`
- `/api/v1/gateway/signals/evaluate`
- `/api/v1/gateway/v2x/evaluate`
- `/api/v1/governance/audit-logs`
- `/api/v1/logs/api-errors`
- `/api/v1/ota/releases`
- `/api/v1/ota/tasks`
- `/api/v1/v2x/decisions`
- `/api/v1/v2x/events`
- `/console/...`
- `/console/vehicles/`

## Notes

- The console-web sources contain the pre-existing WIP modifications (13 console-web
  tasks pending); the report is informational for the subsequent console-web work.
- Enum checks (BOUND/UNBOUND/PENDING/REVOKED/UNKNOWN, OTA DRAFT/READY/RUNNING/
  PAUSED/COMPLETED/FAILED/CANCELLED) are recorded in the OTA + vehicle contract
  cards; the canonical state namespace is captured in API_CONTRACT_SNAPSHOT_V1.json.
