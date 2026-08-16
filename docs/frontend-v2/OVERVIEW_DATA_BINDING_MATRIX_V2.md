# Overview data binding matrix V2

This matrix is the binding contract for the M1 Overview surface. Geography is a bundled static asset. It must not be interpreted as proof of fleet, gateway, incident, evidence, or chain state.

| Widget | API | Field | Authority | Freshness | Supported? | Fallback |
|---|---|---|---|---|---|---|
| Fleet KPI / Fleet status | `GET /api/v1/system/topology` | `data.vehicles.total` | AUTHORITATIVE | CURRENT on successful response | Yes | `—` + UNKNOWN |
| Gateway KPI | `GET /api/v1/system/topology` | `data.gateways.total` | AUTHORITATIVE | CURRENT on successful response | Yes | `—` + UNKNOWN |
| Security KPI | `GET /api/v1/runtime/matrix` | `data.security.active` | AUTHORITATIVE | CURRENT on successful response | Conditional; field is not guaranteed by the current registry sample | `—` + UNKNOWN |
| Evidence KPI | `GET /api/v1/evidence/status` | `data.integrity_rate` or `data.integrity.rate` | AUTHORITATIVE | CURRENT on successful response | Conditional; field shape is normalized defensively | `—` + UNKNOWN |
| Regional / server health | `GET /api/v1/system/health` | component status / latency | AUTHORITATIVE | CURRENT on successful response | Endpoint exists; Overview only displays supported fields in a later binding slice | UNAVAILABLE / UNKNOWN badge |
| Server nodes layer | `GET /api/v1/fleet/live-status` | gateway/server coordinates | AUTHORITATIVE | CURRENT when `latitude` + `longitude` are present | Conditional; no coordinates means no node | Layer remains visible; node count says NOT_AVAILABLE |
| Vehicle nodes layer | `GET /api/v1/fleet/live-status` | vehicle coordinates | AUTHORITATIVE | CURRENT when supported | Conditional; current adapter does not invent vehicle locations | Layer toggle is inert until nodes exist |
| Security nodes layer | Approved security endpoint required | coordinate + incident identity | AUTHORITATIVE | Backend-defined | Not available in M1 registry binding | Toggle remains off; no fake alerts |
| Chain nodes layer | Approved chain topology endpoint required | node coordinate + identity | AUTHORITATIVE | Backend-defined | Not available in M1 registry binding | Toggle remains off; no fake validators |
| Country boundaries / particles | bundled `world-atlas` asset | GeoJSON geometry | CONFIGURED static asset | STATIC | Yes | SVG 2D geography |

## Normalization rules

1. API responses are unwrapped from an optional `data` envelope.
2. Numeric values are accepted only when finite.
3. Coordinates are accepted only when both latitude and longitude are finite.
4. A rejected request is `UNAVAILABLE`; a successful request without a supported field is `UNKNOWN`.
5. No sample values from `docs/API_REFERENCE.md` are used as production data.
