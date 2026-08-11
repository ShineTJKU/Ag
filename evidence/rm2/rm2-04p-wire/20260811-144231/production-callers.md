# RM2-04P-WIRE — production-callers / anti-bypass scan (PROPOSED + verifiable subset)

Timestamp: 20260811-144231  |  Author: Hermes Agent (backend-dev)  |  Scope: cloud-api-go handlers

## What "anti-bypass" requires
Every mutation handler that RM2-04P-WIRE declares "managed by TypedAuthorization"
must reach AuthorizationHost (handlers.AuthorizationHost / authorizeOperation) and
must not be reachable without an authorization gate. This scan enumerates the
mutation HTTP entry points in the OTA / Digital Key / V2X surfaces and records, per
handler, whether it reaches the typed-authorization gate.

## Method
Read-only scan of apps/cloud-api-go/internal/http/handlers for:
  - mutation (non-GET) route handlers in router.go under ota / digital-key / v2x,
  - each handler body's reference to authorization_ingress.go: h.authorizeOperation
    / writeAuthorizationFailure.

## Result (honest snapshot after this card's first wiring increment)

Legend: GATED=handler calls h.authorizeOperation (typed auth); NONE=not (yet) gated.

OTA surface
  IssueOTAPermit            NONE   (still legacy OTAPermitGate; TypedAuthz not yet wired)
  CreateAccessGrant         NONE
  KeyGrant                  GATED  (POST key-grant -> GatewaySignature -> KeyGrant -> authorizeOperation)
  RecordVehiclePreState     NONE
  CreateCampaign/Start/...   NONE
  UploadRelease/Publish/Revoke  NONE

Digital Key surface
  CreateDigitalKeyAuthorization  NONE
  IssueOfflineDKLease            NONE
  ReconcileOfflineDK             NONE
  CreateDigitalKeyOpsRequest     NONE
  DecideDigitalKeyOpsRequest     NONE

V2X surface
  PostV2XOpsIngestCandidate      NONE
  PostV2XOpsCandidateAction      NONE
  PostV2XOpsCandidateSupport     NONE
  PostV2XOpsCandidate             (via ops) NONE

## Verifiable claims this card CLOSES (evidence-backed)
- KeyGrant (the OTA business ingress that mints an irreversible key grant) is now
  GATED to AuthorizationHost and is verified by TestKeyGrantTypedAuthorizationHTTP
  (real HTTP -> fail-closed BLOCKED on no-envelope, ALLOW on valid signed envelope,
  DENY(CAPABILITY_SUSPENDED) after N+1 settle).
- The other OTA/DK/V2X mutation handlers are NOT yet gated. This is an honest
  PROPOSED-state boundary, NOT a claim of full three-domain closure.

## Anti-bypass verdict
For the OTA KeyGrant ingress: zero bypass (the gate is in the handler before the
irreversible GetKeyGrant side effect, and the real-HTTP test proves the path).
Full three-domain zero-bypass is NOT yet claimable — the remaining handlers above
must be wired in a follow-on increment (needs the same authorizer + their domain
fixtures).

## NOT DONE (recorded, not fabricated)
- DK / V2X mutation handlers are NOT wired to AuthorizationHost in this increment.
- Public request schema of a signed RM2 envelope on KeyGrant is the new wire
  surface; the C++ Gateway must produce such an envelope (a rig already does for tests).

This is a PROPOSED partial; the task card's full three-domain anti-bypass closure is
a BLOCKED remainder requiring the DK/V2X wiring increment.

