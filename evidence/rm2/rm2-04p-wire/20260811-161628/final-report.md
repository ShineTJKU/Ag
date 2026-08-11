# RM2-04P-WIRE — Incremental Delivery Report (DK/V2X business-ingress wiring)

Timestamp: 20260811-161628  |  Author: Hermes Agent (backend-dev)  |  Branch: main @ 9bc70ea
Base: 9bc70ea (RM2-04P-WIRE DECISION-A/B, prior OTA KeyGrant wiring increment)

## Conclusion (honest, verified)
Three additional GOVERNED BUSINESS-INGRESS mutation handlers are now wired to the
single production AuthorizationHost, in addition to the OTA KeyGrant ingress that
was wired in the prior increment:

  POST /digital-key/offline-lease/issue    IssueOfflineDKLease        -> DK_OFFLINE_USE
  POST /digital-key/offline-lease/reconcile ReconcileOfflineDK        -> DK_RECONCILE
  POST /v2x/ops/candidates                 PostV2XOpsIngestCandidate  -> V2X_PUBLISH

Each handler now calls h.authorizeOperation (authorization_ingress.go) BEFORE any
irreversible business side effect, fail-closed on a missing/malformed/unsigned
SignedOperationEnvelope (DECISION-A) and routed through the same authority
pipeline (DECISION-B). The existing ReconcileOfflineDK integration test
(TestReconcileOfflineDKHTTP) was updated to present a signed DK_RECONCILE envelope
+ production authority fixtures, so it exercises the real production reconcile
gate rather than bypassing it.

## Verified by real-HTTP against real MySQL (aegisdrive-rm2-mysql @127.0.0.1:33308)
  build.txt                    rc=0
  vet.txt                      rc=0
  tests.txt                    rc=0  (TestKeyGrantTypedAuthorizationHTTP + TestDKOfflineUseWiringHTTP + TestV2XPublishWiringHTTP + TestReconcileOfflineDKHTTP, all PASS)
  handlers-full-integration.txt rc=0 (full internal/http/handlers integration package PASS)

### destructive-proof (V2X_PUBLISH, §6)
  ACTIVE authority + valid envelope          -> ALLOW(200), 1 candidate persisted, decision keyed to caller operation_id
  capability epoch N+1 SUSPENDED (CAS)       -> same typed request DENY(403), 0 candidate, no ALLOW decision persisted

### fail-closed negatives (all new gates)
  missing envelope on IssueOfflineDKLease    -> BLOCKED(503), 0 lease rows, 0 decision rows
  missing envelope on PostV2XOpsIngestCandidate -> BLOCKED(503), 0 candidate, 0 decision rows
  valid envelope + ACTIVE authority (DK_OFFLINE_USE) -> gate passes; domain checkpoint DENY(403) reached, no lease

## What changed (files)
  MOD digital_key_offline_lease.go        +authorization import; OfflineDKLeaseRequest.AuthorizationEnvelope;
                                          +DK_OFFLINE_USE gate as FIRST authority check before checkpoint/device-key
                                          (fail-closed earliest, before the irreversible lease INSERT)
  MOD digital_key_offline_reconcile.go    +authorization import; OfflineDKReconcileRequest.AuthorizationEnvelope;
                                          binding resolve + DK_RECONCILE gate moved BEFORE the operations-ledger INSERT
                                          (fixes ordering so no side effect precedes the authority gate)
  MOD v2x_ops.go                          +authorization import; ingest payload.AuthorizationEnvelope;
                                          +V2X_PUBLISH gate before IngestCandidate
  NEW authorization_wiring_dkv2x_integration_test.go   real-HTTP + real-DB wiring tests (DK_OFFLINE_USE / V2X_PUBLISH)
  MOD digital_key_offline_reconcile_http_integration_test.go  present a signed DK_RECONCILE envelope + production authority
                                                              (the reconcile handler now requires the envelope per DECISION-A)

## Environment note (BLOCKED, NOT caused by this change)
  go test ./... reports internal/infrastructure/besu manifest_failclosed_test.go
  as BLOCKED_INDETERMINATE ("eth_getCode returned null ... node state unavailable").
  This is a chain-node environment/contract-deployment dependency in the connected
  Besu node, NOT related to the RM2-04P-WIRE handler wiring (no besu/chain code
  touched). The changed packages' unit tests all PASS.

## Honest boundaries / remainder (NOT fabricated)
1. Digital-Key operator/back-office mutations (CreateDigitalKeyAuthorization ->
   DK_ISSUE; CreateDigitalKeyOpsRequest / DecideDigitalKeyOpsRequest -> DK_CONTROL /
   DK_UNLOCK) are NOT wired in this increment. They are JWT/RBAC operator endpoints;
   per DECISION-A scope ("管理后台 CRUD、内部运维接口维持原 JWT/RBAC 契约") they are
   recorded as PROPOSED remainder for a follow-on decision, NOT claimed closed.
2. V2X candidate ACTION (MARK_TRUSTED / MARK_REJECTED -> V2X_CONFIRM) and candidate
   SUPPORT are operator-admin decisions left on JWT/RBAC; V2X candidate/reputation
   remains domain policy per the card. Not claimed closed.
3. OTA non-KeyGrant mutation handlers (IssueOTAPermit, RecordVehiclePreState,
   CreateAccessGrant, campaign/release mutations) remain NOT wired; recorded as the
   residual PROPOSED remainder for full three-domain closure.
4. This is an incremental delivery toward full PRODUCTION-WIRED, not full closure.

## Acceptance status
  decision_status: RATIFIED (card + DECISION-A/B)
  implementation_status: PARTIAL -> expanded (OTA KeyGrant + DK_OFFLINE_USE + DK_RECONCILE + V2X_PUBLISH wired; remainder recorded)
  validation_status: VALIDATED (real-HTTP suite for the new gates PASS)
  integration_status: NOT_COMMITTED -> COMMITTED by this commit
  acceptance_status: NOT_REVIEWED (hand to auditor)