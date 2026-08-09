production callers / integration points (RM2-07A):

cloud-api-go HTTP surface (new, driven by these production routes):
- POST /api/v1/ota/suppliers                       -> Handlers.RegisterSupplier (admin): INSERT/UPDATE ota_suppliers
- POST /api/v1/ota/suppliers/precheck-proposal     -> Handlers.PrecheckSupplierProposal (supplier-facing): calls
                                                      authorityruntime.SupplierGate.AuthorizeProposal

authority wiring:
- authorityruntime.SupplierGate (new, supplier_gate.go) is the RM2-07A release-proposal gate. It reads
    ota_suppliers (status) + eligibility_profiles via SQLEligibilityAdapter.ResolveForSubject(subject_type=SUPPLIER, domain=ota).
- SQLEligibilityAdapter.ResolveForSubject (new subject-type-aware method; Resolve keeps GATEWAY default) = RM2-03A
    EligibilityPort widened for the SUPPLIER subject kind. No default-ACTIVE fallback (RM2-06C DECISION 9).
- proposal signature = strict low-S ES256 (P-256/SHA-256) over proposalSigningBase; reuses appcrypto.VerifyGatewaySignature
    (the codebase low-S P-256 verifier) — low-S mandatory, high-S/zero-r/zero-s/tamper denied.

adapter assembly: handlers.go NewHandlers already wires AuthorizationHost=NewProductionRuntime(db); the supplier gate is
  instantiated per-request in the handler from h.DB (no NewHandlers signature change, minimal footprint).
router: router.go registers the precheck route OUTSIDE the GatewaySignature group (supplier-facing, handler does its own
  optional admin-JWT detection) and the register route INSIDE the Auth-protected block (admin).

eligibility_profile WRITES (RM2-03B transition) are NOT in 07A scope: the e2e/integration tests seed the SUPPLIER
  eligibility_profiles row directly into the DB (as the eligibility authority state) so the gate proves it READS the
  authority correctly. The full supplier eligibility lifecycle/transition is RM2-03B / RM2-07G.

NOT in this card (deferred to RM2-07B..F): OEM approval, release_targets, pre-state snapshot, ota_permits, and the
  full AuthorizeTyped integration for live OTA acceptance (RM2-04P disclosure). The supplier pre-check is the RM2-07A
  slice only.

supplier signing-key registry / lifecycle: NOT in RM2-D2 §50 (ota_suppliers carries identity_id + org digest only).
  07A verifies a self-contained detached ES256 proposal signature (public key carried in the request + bound to the
  registered SUPPLIER identity via the canonical signing base). A persistent supplier keyring is a future governance item.
