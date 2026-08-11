# RM2-04P-WIRE — Incremental Delivery Report (PROPOSED / PARTIAL)

Timestamp: 20260811-144231  |  Author: Hermes Agent (backend-dev, cloud engineer)  |  Branch: main @ b8a9343

## Conclusion (honest)
The OTA **KeyGrant** business ingress (POST /api/v1/ota/releases/{id}/key-grant) is
now wired to the single production AuthorizationHost (via a shared handler
helper), and the wiring is verified by a REAL-HTTP integration test against real
MySQL:
  - no signed envelope -> BLOCKED(503), no decision (fail-closed, never fabricated)
  - signed envelope + ACTIVE authority -> ALLOW(200), decision persisted keyed to
    the caller operation_id
  - capability N+1 SUSPENDED (production CAS closure) -> DENY(CAPABILITY_SUSPENDED),
    no ALLOW, no key grant (RM2-04P-WIRE §6 destructive proof)

## What changed (files)
  NEW apps/cloud-api-go/internal/http/handlers/authorization_ingress.go
        shared production-ingress helper (request-shaping + denial-rendering;
        no authority-logic replication)
  MOD  apps/cloud-api-go/internal/http/handlers/ota.go
        KeyGrant now calls h.authorizeOperation before GetKeyGrant (irreversible
        side effect); accepts authorization_envelope in the request body
  NEW apps/cloud-api-go/internal/http/handlers/ota_keygrant_wiring_integration_test.go
        real-HTTP real-DB typing gate test (fail-closed / ALLOW / DENY-after-suspend)
  NEW tools/e2e_authorization_ingress_test.py   (PASS=10 FAIL=0)

## Verification (evidence)
  build.txt / vet.txt: clean (rc=0)
  tests.txt: go test -p1 -tags=integration -run TestKeyGrantTypedAuthorizationHTTP -> PASS
  e2e.txt: python tools/e2e_authorization_ingress_test.py -> PASS=10 FAIL=0
  matrix.txt / destructive-proof.txt / anti-bypass.txt / action-mapping.md /
  production-callers.md / design-discovery-and-decision.md

## Honest boundaries / BLOCKED remainder (NOT fabricated)
1. **DK and V2X mutation handlers are NOT yet wired** to AuthorizationHost. The
   production-callers scan records this explicitly. Full three-domain closure is
   the remaining increment (needs their domain authority fixtures + the same helper).
2. The signed-RM2-envelope request surface on KeyGrant is a **new public wire
   contract**; per AGENTS.md §3 the full public-interface change should be ratified
   (this increment wires it and records the design-discovery doc).
3. The public_key_pem column dual-format conflict (GatewaySignature AEGIS-ECDH vs
   CanonicalVerifier PEM) is documented in design-discovery-and-decision.md. This
   increment avoids it by running the ALLOW and DENY proofs on separate gateway
   identities.

## Recommendation for the next gate
Approve this OTA KeyGrant wiring as the first, verified incremental closure; then
authorize the DK/V2X mutation-handler wiring (same helper) as the follow-on to reach
full three-domain PRODUCTION-WIRED. This report does NOT claim full-closure.

## Acceptance status
  decision_status: RATIFIED (card)
  implementation_status: PARTIAL (OTA KeyGrant wired; DK/V2X remaining)
  validation_status: VALIDATED (OTA KeyGrant real-HTTP suite PASS)
  integration_status: NOT_COMMITTED -> COMMITTED by this commit
  acceptance_status: NOT_REVIEWED (hand to auditor)
