# RM2-04P-WIRE GAP-3 remediation — final report

Date | 2026-08-11
Task | kanban RM2-04P-WIRE (P0) TypedAuthorization Production Business-Ingress Wiring
Role | backend-dev (implementer) — closes audit-round-2/round-3 GAP-3
Mode | implementation + real-HTTP real-DB verification (isolated aegisdrive-rm2-mysql @127.0.0.1:33308)
Authorization | task card「开发授权 = YES」+ DECISION-A/B + SCOPE RULING; GAP-3 via audit-round-2/round-3 (write *_wiring_integration_test.go cleared)

## 1. Scope (GAP-3)

Audit-round-2/round-3 flagged the sole blocker to PASS-to-DONE:
DK_UNLOCK / OTA_PERMIT_ISSUE lacked an INDEPENDENT N+1 destructive real-HTTP integration case
(e2e 0 coverage; matrix.txt "build/vet+pattern"). backend-dev is to add both in *_wiring_integration_test.go
and commit; auditor then re-runs.

This delivery adds exactly that in
apps/cloud-api-go/internal/http/handlers/authorization_wiring_remaining_integration_test.go.
No production code, no e2e-script parameters, no authorityruntime core, no migrations touched
(禁止修改 list respected).

## 2. File-level additions

- opsClean(): add `DELETE FROM ota_permits` for hermetic OTA-permit wiring when the package runs whole
  (prior RM2-07D gate test leaves ota_permits rows).
- seedDKRequest(): seed a digital_key_requests row so DecideDigitalKeyOpsRequest (DK_UNLOCK) resolves
  actor/resource via GetRequestDetail.
- TestDKUnlockWiringHTTP (POST /digital-key/ops/requests/{id}/decision):
    (1) no envelope -> BLOCKED(503), no decision, request unchanged (fail-closed);
    (2) ACTIVE + valid envelope -> ALLOW(200), request approved + one digital_key_grants row, decision keyed to caller op;
    (3) capability N+1 SUSPENDED (ADR-001 CAS) -> same-type request DENY(403), request NOT approved, no grant, no ALLOW.
- otaPermitFixture / seedOTAPermitChain(): seed full RM2-07D chain (FINALIZED KERI checkpoint, ACTIVE
  supplier/OEM, APPROVED proposal+approval, BOUND target, ALLOW decision for OTA_PERMIT_ISSUE, RECORDED
  pre-state) so IssueOTAPermit genuinely mints.
- TestOTAPermitIssueWiringHTTP (POST /ota/permits/issue):
    (1) no envelope -> BLOCKED(503), no permit, no decision;
    (2) ACTIVE + valid envelope + full chain -> ALLOW(200) + one ota_permits row, decision keyed to caller op;
    (3) OTA_PERMIT_ISSUE capability N+1 SUSPENDED -> same-type request DENY(403), no new permit, no ALLOW.

DENY legs reuse a shared pre-state; moving the gateway's typed capability to N+1 SUSPENDED makes
authorizeOperation DENY BEFORE IssuePermit / the business side effect.

## 3. Verification (formal commands, against aegisdrive-rm2-mysql @127.0.0.1:33308)

- go build ./...                                        rc=0
- go vet ./...                                          rc=0
- go vet -tags=integration ./internal/http/handlers/     rc=0
- go test -p 1 -tags=integration -count=1 ./internal/http/handlers/
      ok aegisdrive/cloud-api-go/internal/http/handlers 62.308s   (full package, 0 FAIL)
- go test -p 1 -tags=integration -count=1 -v -run 'TestDKUnlockWiringHTTP|TestOTAPermitIssueWiringHTTP' ./internal/http/handlers/
      --- PASS: TestDKUnlockWiringHTTP (0.66s)
      --- PASS: TestOTAPermitIssueWiringHTTP (0.71s)
- python tools/e2e_authorization_ingress_test.py        RESULT: PASS=10 FAIL=0

## 4. Test-fix cycle (honest)

- OTA ALLOW initially BLOCKED (reason=POLICY_DENY). Root cause = TEST-DESIGN: seedOTAPermitChain
  pre-inserted a decision with the SAME operation_id as the envelope, colliding on
  authorization_decisions UNIQUE(operation_id, action_type) during the runtime's own Persist -> BLOCKED.
  Fixed: pre-seeded decision uses a distinct op ("DECISION-OP-1"); IssuePermit references it by
  decision_id, so a distinct op is correct. Confirmed via a temporary authorizeOperation DIAG then removed
  (nonce-consuming diag pollutes the ALLOW leg).
- aegisdrive-rm2-mysql container exited (255) mid-suite; restarted docker start and re-verified healthy,
  data intact (v94). No fabricated result.
- First full-suite run FAILED at TestOTAPermitIssueWiringHTTP "BLOCKED leg ... got 1" — cross-test
  residual ota_permits from RM2-07D gate test. Fixed by adding DELETE ota_permits to opsClean. Suite PASS.

## 5. GAP-3 closure

GAP-3 CLOSED. DK_UNLOCK -> TestDKUnlockWiringHTTP; OTA_PERMIT_ISSUE -> TestOTAPermitIssueWiringHTTP.
Both drive the REAL production handler via REAL HTTP route, REAL AuthorizationHost (NewProductionRuntime),
real MySQL. Auditor re-runs the documented go test command. Anti-bypass: no production code changed;
single authority entry (authorization_ingress.go authorizeOperation -> AuthorizationHost.Authorize)
unchanged; query endpoints remain un-gated.