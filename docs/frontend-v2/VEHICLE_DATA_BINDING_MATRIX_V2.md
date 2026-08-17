# Vehicle Data Binding Matrix V2

Source of truth: CPDL product endpoints registered in
`apps/console-web/src/config/apiRegistry.ts` and implemented by
`apps/cloud-api-go/internal/http/handlers/console.go`. V2 consumes the same
backend contract through its own typed adapter; it does not import V1.

| UI_FIELD | API | SOURCE_FIELD | AUTHORITY | FRESHNESS | TRANSFORMATION | SUPPORTED | FALLBACK |
|---|---|---|---|---|---|---|---|
| Vehicle ID | `GET /console/vehicles` | `items[].vehicle_id` | page `authority` | page `freshness` | none | yes | `UNKNOWN` |
| Registration | `GET /console/vehicles` | presence of vehicle record | `AUTHORITATIVE` vehicle registry | page `freshness` | record presence → `REGISTERED`; no record is not rendered as a vehicle | yes | `UNKNOWN` |
| VIN / identity | `GET /console/vehicles/{id}` | `vehicle_id`; no VIN field in CPDL | vehicle block provenance | detail `freshness` | never substitute vehicle_id for VIN | partial | `NOT_AVAILABLE` |
| Model | `GET /console/vehicles` / detail | `model` | vehicle block provenance | page/detail freshness | none | yes | `NOT_AVAILABLE` |
| Owner | `GET /console/vehicles` / detail | `owner` | vehicle block provenance | page/detail freshness | empty string → missing | yes | `NOT_AVAILABLE` |
| Gateway ID | list/detail | `binding.gateway_id` | binding `authority` | endpoint freshness | empty → no bound gateway value | yes | `NOT_AVAILABLE` |
| Gateway Binding | list/detail | `binding.status` | binding `authority` | endpoint freshness | `BOUND`/`ACTIVE` → `BOUND`; missing → `UNKNOWN` | yes | `UNKNOWN` |
| Availability | CPDL vehicle contract | no runtime availability field | none | none | no inference from vehicle status or binding | no | `UNKNOWN` |
| Freshness | list/detail/activity | response `freshness` | response envelope | response freshness | `LIVE` → `CURRENT`; `STALE` → `STALE`; otherwise `UNKNOWN` | yes | `UNKNOWN` |
| Effective Authority | CPDL detail | `identity.effective_authority` when present; not top-level provenance | canonical authorization gate only | identity projection freshness | allow only `ALLOW`/`DENY`/`BLOCKED`; otherwise `UNKNOWN` | partial | `UNKNOWN` |
| Vehicle status | list/detail | `summary.status` / `vehicle.status` | vehicle block provenance | endpoint freshness | display as source status only; never promote to authority/availability | yes | `NOT_AVAILABLE` |
| KERI control | detail | `identity.status`, sequence, digest | identity projection `DERIVED` or `UNKNOWN` | identity `freshness` | no authority promotion | partial | `UNKNOWN` |
| Governance grants | detail | `governance_grants.active/pending` | grants `authority` | detail freshness | counts remain grant counts, not Digital Key permission | yes | `NOT_AVAILABLE` |
| Digital Key | CPDL detail | no vehicle-scoped DK grant list | none | none | no inference from governance grant count | no | `NOT_AVAILABLE` |
| OTA | CPDL detail | no vehicle-scoped OTA block | none | none | show execution boundary only | no | `NOT_AVAILABLE` + `SIMULATED` |
| V2X | CPDL detail | no vehicle-scoped V2X block/location | none | none | no simulated physical location | no | `NOT_AVAILABLE` + `SIMULATED` location |
| Reputation | CPDL detail | no accepted reputation field | none | none | no frontend score | no | `NOT_AVAILABLE` |
| Operations | detail | `operations_summary.operations` | operations `authority` | detail freshness | count only | yes | `NOT_AVAILABLE` |
| Evidence count | detail | `operations_summary.evidence` | operations `authority` | detail freshness | count only; no linked rows implied | yes | `NOT_AVAILABLE` |
| Evidence record | future evidence contract | no linked evidence list in CPDL | none | none | no fabricated evidence row | no | `NOT_AVAILABLE` |
| Activity operation | activity | `activity[].operation_id` | item `authority` | activity `freshness` | operation remains primary event key | yes | `UNKNOWN` |
| Activity timestamp | activity | `activity[].timestamp` | item `authority` | activity `freshness` | ISO display formatting only | yes | `NOT_AVAILABLE` |
| Location | CPDL list/detail | no latitude/longitude/country/region fields | none | none | zero markers and `LOCATION = NOT_AVAILABLE` | no | `NOT_AVAILABLE` |
| Anchor state | future evidence contract | no anchor field in CPDL vehicle detail | none | none | tx hash alone can never become `ANCHORED` | no | `NOT_AVAILABLE` |

## Request and error rules

- List requests use a bounded `limit` and backend cursor; the first page does
  not download the fleet.
- Search and filters are explicitly scoped to the loaded bounded page because
  CPDL currently exposes no query/filter parameters. No claim of global search
  is made.
- `401` is permission/auth state, `403` is permission denied, `404` is vehicle
  not found, network/5xx is unavailable/error, and stale response metadata is
  preserved as `STALE`.
- No endpoint outside `/console/*` is used as a product-data fallback.
