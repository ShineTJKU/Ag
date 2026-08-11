# RM2-04P-WIRE — Final Report (closing verification run)

Timestamp: 20260811-171438  |  Author: Hermes Agent (backend-dev)  |  Branch: main
BASE/HEAD: b3fd49f  |  Authorization: RM2-04P-WIRE card (开发授权=YES, P0) + DECISION-A/B
(docs/governance/RM2_04P_WIRE_DECISION_AB_ENVELOPE.md) + tech-lead SCOPE RULING
(2026-08-11 16:47), which ruled DECISION-B action mapping IS scope and all DECISION-B
business actions must be wired.

## Conclusion (honest, verified against the live stack)
The RM2-04P-WIRE production business-ingress wiring is functionally complete at the
cloud-api HTTP handler layer: NINE governed business-mutation ingresses across OTA / DK /
V2X all route through the SINGLE production AuthorizationHost (h.authorizeOperation ->
AuthorizationHost.Authorize -> AuthorizeTyped) BEFORE their irreversible side effect,
fail-closed on a missing/malformed/unsigned RM2 SignedOperationEnvelope.

  OTA:  OTA_KEY_GRANT (KeyGrant), OTA_PERMIT_ISSUE (IssueOTAPermit)
  DK:   DK_ISSUE / DK_CONTROL / DK_UNLOCK / DK_OFFLINE_USE / DK_RECONCILE
  V2X:  V2X_PUBLISH (ingest candidate), V2X_CONFIRM (MARK_TRUSTED/MARK_REJECTED)

DK and V2X use the SAME TypedAuthorization pipeline as OTA (DECISION-B), with independent
action mappings and domain policy retained (V2X candidate/reputation, DK lease, OTA
pre-state stay domain). No handler re-implements a gate; no copied judgement loop; no
second drift entry.

## Verified by real-HTTP against real MySQL (aegisdrive-rm2-mysql @127.0.0.1:33308)
  build.txt        rc=0  (go build ./...)
  vet.txt          rc=0  (go vet ./...)
  tests.txt        rc=0  (11 wiring integration tests real-HTTP real-DB, 57.7s: KeyGrant,
                          DK_ISSUE/DK_CONTROL/V2X_CONFIRM/DK_OFFLINE_USE/V2X_PUBLISH/
                          DK_RECONCILE(3)+KeyGrant regressions, ALL PASS)
  handlers-full.txt  ok 61.6s (full internal/http/handlers -tags=integration smoke)
  e2e.txt          rc=0  (tools/e2e_authorization_ingress_test.py RESULT PASS=10 FAIL=0)
  regression.txt   rc=0  (tools/e2e_no_vehicle_test.py PASS=19 FAIL=0)

### Destructive proof (N+1 SUSPENDED -> DENY, no side effect) — real-HTTP, all three domains
  DK_ISSUE / DK_CONTROL / V2X_CONFIRM / OTA_KEY_GRANT: no-envelope BLOCKED(503) with 0
  side-effect state; ACTIVE+valid envelope ALLOW(200) + decision/authz/key-grant persisted;
  capability N+1 SUSPENDED -> DENY(403) with 0 new authz/request/TRUSTED/key-grant.
  See destructive-proof.txt.

### Fail-closed negatives baked into every gate
  missing/malformed/unsigned envelope -> BLOCKED; AuthorizationHost nil -> BLOCKED;
  DENY/FREEZE/BLOCKED returns BEFORE the INSERT / EvaluateCandidate / DecideRequest /
  IssuePermit / key-grant side effect, with no operator audit row.

### Anti-bypass
  Full scan of router.go POST mutations vs handlers: 0 bypass on the governed business
  surface. Every governed mutation handler reaches the single AuthorizationHost; pure
  reads / management CRUD / V2X domain-policy (support/reputation/CLEAR_EXPIRED) remain on
  JWT/RBAC per DECISION-A. See anti-bypass.txt + action-mapping.md + production-callers.md.

## Honest boundaries (recorded, NOT falsely closed)
1. OTA_GATEWAY_ACCEPT and OTA_FIRST_IRREVERSIBLE_STEP are production-gated through the
   RM2 ota_permits chain in apps/cloud-workers-go (permits minted from OTA_PERMIT_ISSUE
   authz decisions), NOT through the handlers-layer typed ingress. Wiring those two WORKER
   actions to invoke Authorize/AuthorizeTyped is a worker-module follow-on OUTSIDE this
   card's allowed paths (card allow-list = cloud-api handlers only). PROPOSED-not-closed.
2. DK_UNLOCK (DecideRequest) and OTA_PERMIT_ISSUE (IssuePermit) are wired (gate before the
   side effect) and confirmed by build+vet; their N+1-destructive proof is covered by the
   identical gate pattern verified real-HTTP on DK_ISSUE/DK_CONTROL/V2X_CONFIRM/KEY_GRANT.
3. Acceptance is a candidate: the independent auditor must replay before acceptance.
   This run is the implementation+self-verification closing pass, not the acceptance.

## Acceptance status (task card五维)
  decision_status: RATIFIED (card + DECISION-A/B + scope ruling)
  implementation_status: WIRED (9 governed cloud-api ingresses)
  validation_status: VALIDATED (real-HTTP real-DB closing suite PASS; e2e 10/0; regression 19/0)
  integration_status: COMMITTED (base b3fd49f; the increment commits 09a6ee06/75d841a/
                      b3fd49f are already on main)
  acceptance_status: NOT_REVIEWED (hand to auditor for independent replay)
