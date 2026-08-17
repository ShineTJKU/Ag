# SUBAGENT: GOVERNANCE + OPERATIONS + AUDIT + AUTH/RBAC (dc039d8f)

KEY FINDINGS:
- GOV-AUTHZ-01 MAJOR: GET /auth/users (email/phone PII), /auth/roles, /auth/permissions Auth-only no permission (router.go:105-110); user:manage exists but unused on reads
- GOV-AUTHZ-02 MAJOR: ~17 Auth-only read endpoints w/o permission: /fleet/* (114-122), /runtime/matrix, /deployment/status, /ops/entities/{id}/panorama, /operations/{id}, /system/ops/health-matrix, /reports/* (342-344) — any logged-in user can read full entity/chain/report data. NO unauthorized MUTATION exists (except OTA F-02 trio + Besu permissioning no-ops).
- GOV-AUTHZ-03 MINOR: JWT revocation in-memory only, lost on restart
- GOV-AUTHZ-04 MINOR: Besu permissioning propose-add/remove unauth + fake 'proposed' success, no real call (PLACEHOLDER)
- GOV-01 INFO: governance authorize grants = REAL row PENDING_CHAIN + outbox in ONE tx (governance_extra.go:634-676); ACTIVE only via receipt (outbox.go:625-642); NO fake ACTIVE path exists (PERSISTENCE_REAL+OUTBOX_REAL+REAL_BESU wiring)
- GOV-02 MINOR: trust-view heuristic metrics; vehicles last_updated=time.Now()
- GOV-03 MINOR: identity endpoints hardcode chain_address="" / latest_tx_hash=nil
- AUD-01 MINOR: aud-status = STATIC_SNAPSHOT code table (never fakes PASS; AUD-09..11 PLANNED)
- AUD-02 MINOR: operatoraudit defaults actor SYSTEM/"system" when claims absent (audit.go:178-184)
- AUD-03 MINOR: unified-audit/panorama hardcode Actor labels system/trust_worker
- OPS-01 INFO: operations ledger fully wired (16-state canonical vocabulary) but 0 rows live
- OPS-02 INFO: schema_migrations max=104 (103 control_state_provenance, 104 control_state_quarantine) — up103/up104 NOT in workspace source (containers built from different source)
- KERI-01 INFO: keri_control_outbox propose FAILED after 40 attempts (real Besu revert receipt 0x0); endorse/finalize/ack PENDING — honest FAILED
- CONSISTENCY-01: live DB residue (grants=1, anchor_outbox=1, keri_control_outbox=4, control_states=0..2) — from pre_cpdl_govauth09 integration test against live rm2_test (project test isolation) + ELEGACY synthetic row

POSITIVE: RBAC seed mapping PRODUCTION_VERIFIED (live DB: users=1, perms=23, role_perms=23); /api/v2 SEC-01 boundary PRODUCTION_VERIFIED; KERI relay REAL fail-closed 503; no TODO/FIXME in domain handlers.
