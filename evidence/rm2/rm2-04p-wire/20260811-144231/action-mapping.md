# RM2-04P-WIRE — Action Mapping (audit entry-point reference)

Timestamp: 20260811-144231  |  Author: Hermes Agent (backend-dev)

Action mapping per RM2_04P_WIRE_PRODUCTION_INGRESS.md §5. Shows which HTTP
mutation endpoint -> TypedAction -> Resource/Target -> Authority for the
surface this card wires (OTA KeyGrant) and the surface remaining.

## Wired this increment
| HTTP endpoint                          | TypedAction      | Resource    | Authority        | Domain policy |
|----------------------------------------|------------------|-------------|------------------|---------------|
| POST /api/v1/ota/releases/{id}/key-grant| OTA_KEY_GRANT   | vehicle/gw  | AuthorizationHost| OTA           |

Middleware gate: GatewaySignature(h.DB) -> handler -> h.authorizeOperation
(AuthorizationHost.Authorize, ActionOTAKeyGrant, domain "ota"). Decision +
AuthoritySnapshot persisted (authorization_decisions / authority_snapshots).

## Remaining (NOT wired — honest boundary)
| HTTP endpoint                                      | TypedAction      |
|----------------------------------------------------|------------------|
| POST /ota/permits/issue, /ota/access-grants         | OTA_PERMIT_ISSUE / OTA_GATEWAY_ACCEPT |
| POST /digital-key/authorizations, /offline-lease/issue, /digital-key/ops/requests | DK_ISSUE / DK_OFFLINE_USE / DK_UNLOCK |
| POST /v2x/ops/candidates, .../action                | V2X_ALLOCATE / V2X_PUBLISH / V2X_CONFIRM |

## Query endpoints NOT to be gated (unchanged)
GET /operations/{id}, /audit-bundle, /projection/state, /digital-key/status,
/fleet/* — pure reads, no authorization mutation.
