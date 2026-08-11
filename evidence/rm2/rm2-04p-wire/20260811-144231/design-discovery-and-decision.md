# RM2-04P-WIRE — Design Discovery & Envelope-Source Decision (PROPOSED)

> Timestamp: 20260811-144231
> Author: Hermes Agent (backend-dev, cloud backend engineer)
> Status: **BLOCKED on an interface decision** — wiring depends on a public-contract fork.

## 1. What the task demands (authorized, P0)

Wire AuthorizationHost.Authorize into the genuine OTA / Digital Key / V2X
HTTP mutation handlers so that every irreversible business side effect is
preceded by a typed authorization, with no bypass, no authority-logic
replication, and real persistence of decision + snapshot. Destructive proof:
ALLOW via real HTTP -> settlement N+1 SUSPENDED -> same-type HTTP -> DENY.

## 2. Verified current state (code-grounded, not report-inferred)

- AuthorizationHost is constructed and injected into Handlers
  (handlers.go:47 struct field; handlers.go:~97 NewHandlers), and referenced
  NOWHERE else in cloud-api-go except host.go / tests. **Confirmed gap.**
- AuthorizationHost.Authorize(ctx, authorization.TypedAuthorizationRequest)
  -> Runtime.AuthorizeTyped which ALWAYS runs erifyEnvelope (runtime.go
  step 1) BEFORE any authority gate. Any ALLOW therefore requires a
  canonical.SignedOperationEnvelope that CanonicalVerifier
  (adapters.go) verifies against gateway_identities.public_key_pem for the
  operation key id.
- The production OTA/DK/V2X mutation handlers are operator/console JWT
  endpoints (IssueOTAPermit, CreateAccessGrant, DK ops, V2X ops) or
  gateway-header endpoints (KeyGrant under middleware.GatewaySignature).
  **None of them currently carries an RM2 canonical envelope**
  (canonical.SignedOperationEnvelope).
- The gateway-header signature scheme (AEGIS-SIGN-V1, crypto.RequestSigningBase,
  gatewaysigrig) signs method/path/body-hash/identity headers — a DIFFERENT
  signing base than the RM2 canonical CBOR envelope. A KeyGrant request signed
  for middleware.GatewaySignature does NOT validate as an RM2 envelope.

## 3. Why this is a genuine decision point (not a coding shortcut)

To reach a real, persisted ALLOW through a real HTTP route (required by the
destructive proof + decision/snapshot persistence + anti-bypass ALLOW row),
the handler must obtain a RM2 envelope that verifies against the actor's
gateway key. The operator console does not hold the gateway private key, so it
cannot mint a passing envelope for NewProductionRuntime + CanonicalVerifier.

Design fork (choose one):

  (A) NEW public ingress that accepts an RM2 SignedOperationEnvelope from
      the caller (the C++ Gateway, or a signing rig on its behalf) and routes
      it through AuthorizationHost. Requires a public request-schema/contract
      change (add signed envelope field or a new endpoint) = AGENTS.md §3
      public-interface change NOT declared in this task card's 允许修改.
  (B) Server-side operation envelope minted by the cloud SERVICE principal
      (not the gateway). Changes the actor model (operator/service acts, not
      gateway) and needs a signed service identity NOT currently present in
      gateway_identities. Broader semantic change.
  (C) Keep handlers as the "production ingress" but require each mutation
      handler to FIRST construct an envelope from its existing verified
      context (gateway_id, vehicle_id from headers/claims) and pass a
      nonce-guarded envelope — impossible to ALLOW without the gateway key
      (would be permanently BLOCKED/SIGNATURE_INVALID = "correct fail-closed"
      but NOT the required wired-ALLOW).

## 4. Recommendation (PROPOSED, NOT_CANONICAL until owner decides)

Option (A): introduce an RM2-envelope-carrying business ingress (either a new
POST /api/v1/ota/.../authorize-style endpoint, or accept a signed envelope
field on the existing mutation handlers) and wire AuthorizationHost.Authorize
at that entry, gating the irreversible side effect. The integration test uses
the same rig that holds the gateway key to produce a real signed envelope and
post it over the real route (router -> handler -> AuthorizationHost), satisfying
"real HTTP, not direct host.Authorize". This does NOT modify the authority
Runtime/adapters, does NOT replicate decision logic, and keeps denials
fail-closed.

This decision changes the public request contract / route surface, which per
AGENTS.md §3 + the task card's 禁止修改 list (docs/protocols, public interfaces)
requires explicit authorization. The task card authorizes wiring + tests + e2e
script + evidence, but does NOT declare a public-interface/schema change.

## 5. What I did NOT do

I did NOT fabricate a gateway signature, did NOT add a mock/default-ALLOW
fallback, did NOT silently make every operator endpoint permanently
BLOCKED(DEPENDENCY_UNAVAILABLE/SIGNATURE_INVALID) and claim "wired". I did NOT
change the public request contract without authorization.

## 6. Ask

Requesting the client tech lead / task owner to pick the envelope-source
option (A / B / C) and explicitly authorize the corresponding public-interface
change (if A/B), so the P0 wiring + real-HTTP acceptance can be delivered
without violating AGENTS.md §3 boundary.
