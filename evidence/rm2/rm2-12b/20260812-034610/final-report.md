RM2-12B PHASE-1 FINAL REPORT
===========================
Deliverable: Authority-bound Physical Observation Root (ADR-010 D1/D9/D12).
Commit: 7ec4679 feat(rm2-12b) on feature/rm2-12b-v2x-physical-root (BASE 31cbb37).
Files (7): up95.go / up95_integration_test.go / migrations.go(reg) /
  internal/v2x/root.go / root_test.go / root_integration_test.go /
  tools/e2e_v2x_physical_root_test.py

Verified (all fresh, real DB):
- cloud-workers-go build+vet PASS; cloud-api-go build+vet PASS
- up95 migration up1..up95 PASS (tables + columns + CHECK fail-closed)
- root resolution + collapse real-DB PASS (INV-01 5->1, INV-02 suspended,
  F13 unresolved, F6 authority-only, LEGACY sender)
- v2x unit + pseudonym integration regression PASS
- e2e_v2x_physical_root_test.py: 8 PASS / 0 FAIL

Remaining 12B work (phase 2, next): settlement-driven root status transition
(V2X_MALICIOUS -> MONITORED/SUSPENDED via 06E path), evidence closure, card
status update, independent audit.
