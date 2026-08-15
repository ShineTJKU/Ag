# vehicle-gateway-auth — Contract Card Summary

Run: AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 / 20260816-024500
Domain: vehicles/fleet + gateways/gateway + auth (cloud-api-go)
Probe date: 2026-08-15T18:45Z–18:53Z (UTC) against http://127.0.0.1:8100 (admin token, full permission set)
Cards written: 23 (5 gateway, 9 auth, 9 vehicle/fleet) — see contract_cards/vehicle-gateway-auth/*.json

Scope note: the task brief said 11+8+10=29 routes, but the route inventory (176 routes) contains exactly **23** routes in this domain: 9 auth (login, logout, me, roles, users GET/POST/PATCH/DELETE, permissions), 5 gateway (enroll, profile, heartbeat, execution-result, runtime), 9 vehicle/fleet (register + 8 fleet reads). GET /gateways/{gateway_id}/runtime is API-GATEWAY-005, not a vehicle route.

| API-ID | Method | Path | Verified | Probe result |
|---|---|---|---|---|
| API-GATEWAY-001 | POST | /api/v1/gateways/enroll | VERIFIED | 200 PoP enroll; full failure matrix; outbox→Besu anchor observed |
| API-GATEWAY-002 | GET | /api/v1/gateways/{gateway_id}/profile | VERIFIED | 200 minimal (unauth) / 200 full (valid signature); 401 partial sig |
| API-GATEWAY-003 | POST | /api/v1/gateways/heartbeat | VERIFIED | 200 valid sig; 401 missing/stale/replay/alg/unknown; 403 id mismatch |
| API-GATEWAY-004 | POST | /api/v1/gateway/execution-result | VERIFIED | 200 evidence_id + EVIDENCED; 400/422/403 matrix |
| API-GATEWAY-005 | GET | /api/v1/gateways/{gateway_id}/runtime | VERIFIED | 200 (SQL fixture ACC1-gw102); 404 unknown |
| API-AUTH-001 | POST | /api/v1/auth/login | VERIFIED | 200 token; 400/401 |
| API-AUTH-002 | POST | /api/v1/auth/logout | VERIFIED (defect) | 200 "revoked":true but token still valid |
| API-AUTH-003 | GET | /api/v1/auth/me | VERIFIED | 200 profile; 401 |
| API-AUTH-004 | GET | /api/v1/auth/roles | VERIFIED | 200; 403 no-perm |
| API-AUTH-005 | GET | /api/v1/auth/users | VERIFIED | 200; 403 no-perm |
| API-AUTH-006 | POST | /api/v1/auth/users | VERIFIED (BROKEN) | 500 INTERNAL_ERROR — missing failed_login_count column |
| API-AUTH-007 | PATCH | /api/v1/auth/users/{id}/status | VERIFIED | 200; 400/404 |
| API-AUTH-008 | DELETE | /api/v1/auth/users/{id} | VERIFIED | 200; 400/404/409 self-delete |
| API-AUTH-009 | GET | /api/v1/auth/permissions | VERIFIED | 200; 403 no-perm |
| API-VEHICLE-001 | POST | /api/v1/vehicles/register | VERIFIED | 200 token mint; 400/401/409 |
| API-VEHICLE-002 | GET | /api/v1/fleet/vehicles | VERIFIED | 200; 403 no-perm |
| API-VEHICLE-003 | GET | /api/v1/fleet/gateways | VERIFIED | 200 |
| API-VEHICLE-004 | GET | /api/v1/fleet/topology | VERIFIED | 200 (active_bindings = COUNT(*) all rows) |
| API-VEHICLE-005 | GET | /api/v1/fleet/live-status | VERIFIED | 200 |
| API-VEHICLE-006 | GET | /api/v1/fleet/gateway-bindings | VERIFIED | 200 (no status field) |
| API-VEHICLE-007 | GET | /api/v1/fleet/status | VERIFIED | 200 (binding-derived online_vehicles) |
| API-VEHICLE-008 | GET | /api/v1/fleet/ota-distribution | VERIFIED | 200 |
| API-VEHICLE-009 | GET | /api/v1/fleet/security-stream | VERIFIED | 200 |

## Anomalies found (behavior contradicting code or docs)

1. **API-AUTH-006 CreateUser is BROKEN on the acceptance stack** — POST /api/v1/auth/users → 500 INTERNAL_ERROR "Unknown column 'failed_login_count' in 'field list'". The handler INSERT references `failed_login_count` but the users migration/table has no such column (SHOW COLUMNS confirmed). User creation is non-functional; PATCH/DELETE unaffected (probed via SQL-inserted ACC1-op1). Duplicate username also surfaces as 500 (MySQL 1062 not mapped to 409).

2. **API-AUTH-002 Logout does not revoke JWTs** — after logout the same token still returns 200 on /auth/me. Root cause: authsvc.generateToken mints `jwt.MapClaims` with sub/username/permissions/iat/exp but NO `jti`; middleware.Auth checks `IsTokenRevoked(claims.ID)` which is always "" (early return false). Logout stores a composite key `username:expiry` (observed rows admin:20260817..., acc_noperm:...) that the middleware never queries. JWT revocation is ineffective — no way to kill a leaked token.

3. **API-AUTH-001 Login has no user-status gate** — a DISABLED user still receives a valid token (verified: PATCH status DISABLED → login 200). authsvc.Login checks password and existence only; users.status is never consulted. Code comment in PATCH ("disable_user") implies disabling should block logins.

4. **API-AUTH-001 inventory vs router mismatch** — route inventory marks login as GATEWAY_SIGNATURE, but router.go registers POST /api/v1/auth/login with NO middleware (public route). Anonymous login works. Inventory is wrong (or the middleware was removed without updating inventory).

5. **API-GATEWAY-001 BINDING_ALREADY_ACTIVE gate misses the BOUND status** — the conflict check is `status IN ('ACTIVE','PENDING_RECEIPT')` but the GatewayBindingState vocabulary (up113/OWNER DEC-07) writes BOUND/PENDING. Verified: vehicle ACC1-VEH-SIG01 with a BOUND binding successfully enrolled a second gateway (ACC1-gw-ACT01 → 200). One-vehicle-one-active-binding is not enforced for BOUND bindings.

6. **API-GATEWAY-002 profile bind_tx_hash is always null after anchoring** — the outbox worker promotes vehicle_gateway_bindings.status → BOUND and sets bind_block_number (11445/11475/11490 observed) but never backfills bind_tx_hash (NULL in DB), so the authorized profile returns bind_tx_hash:null despite a real on-chain tx (tx hash only in governance_anchor_outbox). Also: authorization_status BOUND_NO_GRANTS only fires when binding_status=="ACTIVE" exactly — a BOUND gateway with no grants gets "NONE", so the documented tri-state (ACTIVE / BOUND_NO_GRANTS / AUTH_REQUIRED) never reports BOUND_NO_GRANTS for the current vocabulary.

7. **API-VEHICLE-001 register has no RBAC permission** — router registers /vehicles/register under JWT with NO RequirePermission. Verified: a zero-permission user (no roles) registered a vehicle and minted an enrollment token (200). Any authenticated user can create vehicles + enrollment tokens. The vehicle:manage permission exists but is unused by this route.

8. **API-VEHICLE-001 response fabricates zero values** — data.vehicle.id is always 0 and created_at is 0001-01-01T00:00:00Z (handler returns the pre-INSERT struct). Clients cannot use the returned vehicle id. Also the two INSERTs (vehicles, gateway_enrollment_tokens) are NOT transactional — a token-insert failure leaves a vehicle without a token.

9. **API-VEHICLE-004 topology "active_bindings" counts ALL binding rows** — COUNT(*) over vehicle_gateway_bindings regardless of status (verified 8 = COUNT(*) including non-active statuses). Misleading for a fleet dashboard; REVOKED/FAILED/UNBOUND bindings inflate it. Contrast with fleet/status which correctly filters status IN (BOUND,ACTIVE).

10. **API-VEHICLE-006 gateway-bindings does not return binding status** — response shape is only id/vehicle_id/gateway_id/bound_at; callers cannot distinguish BOUND vs PENDING vs REVOKED, making REGISTERED != BOUND != AVAILABLE auditing from this endpoint impossible.

11. **API-GATEWAY-004 execution-result is not evidence-idempotent** — retrying a POST (e.g., after a client timeout) creates a SECOND evidence event (PostEvent called without ProducerID/IdempotencyKey → new UUID each time). The operations INSERT is ON DUPLICATE KEY and the EVIDENCED advance is CAS-idempotent, but the evidence side duplicates.

12. **API-GATEWAY-001 enrollment chain registration has a dead branch** — code sets bindingStatus="PENDING" in both enqueue-success and enqueue-failure paths, and the "CHAIN_UNAVAILABLE" bindingStatus is never produced; chainRegistrationStatus stays PENDING_CHAIN_REGISTRATION unless the literal value were set (it never is). Non-fatal, but the CHAIN_UNAVAILABLE handling is unreachable in practice.

## State-dimension notes (per brief)
- REGISTERED (vehicles.status, VehicleRegistrationState) — set by vehicles/register; enrollment deliberately does NOT touch it (BINDING CARD-03 verified in code + DB: vehicles.status stays REGISTERED after gateway enroll).
- BOUND (vehicle_gateway_bindings.status + gateway_identities.binding_status, GatewayBindingState) — PENDING at enroll, promoted by outbox worker only on real Besu receipt (verified: PENDING → BOUND with real block numbers).
- AVAILABLE (fleet/status online_vehicles) — derived from bindings status IN (BOUND,ACTIVE), never from vehicles.status (verified).
- AUTHORIZED (profile authorization_status + active_grants) — PoP-gated full profile; grants from ota_key_grants + digital_key_authorizations only for verified owners (verified: unauth caller gets AUTH_REQUIRED and no grants).

## Probe fixtures created (ACC1- prefix)
- Vehicles: ACC1-v001..v005, ACC1-v101, ACC1-v102, ACC1-v-noperm1 (via API; ACC1-v102 + v-noperm1 remain)
- Gateways (via enroll API): ACC1-gw001, ACC1-gw-ACT01, ACC1-gw102 (all anchored → BOUND by the outbox worker)
- gateway_runtime_states row: ACC1-gw102 (SQL)
- gateway_enrollment_tokens: ACC1-v004 expired + revoked tokens, ACC1-VEH-SIG01 active token (SQL)
- Users: ACC1-op1 (id 7, deleted), ACC1-noperm (id 15, deleted) via SQL (API create broken)
- Evidence: GATEWAY_EXECUTION_RESULT event for operation 32919a... (EVIDENCED)
- Key material: ephemeral P-256 keypairs generated in-session (no keys written to repo; the ACC1-gw102 private key was printed in session output only)
