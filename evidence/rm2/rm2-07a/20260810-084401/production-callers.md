# RM2-07A Supplier Identity & Eligibility — production callers

The Supplier Gate (authorityruntime) is invoked from the OTA release-proposal pre-check
HTTP handler so that Release Proposals are gated on a real SUPPLIER governance subject.

## Production caller chain
- HTTP: POST /api/v1/ota/suppliers/precheck-proposal  -> handler in apps/cloud-api-go/internal/http/handlers/ota*.go
  -> supplier_gate (authorityruntime) -> eligibility_profiles (RM2-03A EligibilityPort) + ota_suppliers (up86)
- Registration/creation: POST /api/v1/ota/suppliers (registers ACTIVE supplier + eligibility profile)
- Subject type: SUPPLIER (identity_id namespace SUPPLIER_<...>), independent from user/admin/gateway
- B1 boundary (RM2_07_OTA_GOVERNANCE_SPLIT.md): NO admin(role=supplier) shortcut.
  A non-SUPPLIER principal (incl. admin) is REJECTED with IDENTITY_TYPE_MISMATCH.
- REVOKED semantics (fail-closed): a REVOKED supplier even with a VALID signature is DENIED
  with ELIGIBILITY_REVOKED (signature_valid=true in the decision).

## Verified
- e2e live 8000: e2e.txt (PASS=5 FAIL=0) — ACTIVE allow / REVOKED+valid-sig DENY / admin DENY / non-supplier DENY
- real-DB gate: negative-tests.txt TestSupplierGateRealDB PASS
