# SUBAGENT: DIGITAL KEY AUDIT (4fbec407) + coordinator live verification
DK chains all PRODUCTION_WIRED (cloud-api down; all DK tables 0 rows; control_states empty → mutations would honestly BLOCK).

CONFIRMED LIVE (coordinator reproduction): DigitalKeyStatus leases query uses valid_from/valid_until/issued_at/reconciled_at which DO NOT exist in offline_dk_leases (schema has validity_start/validity_end/...). Error 1054 reproduced; queryMaps swallows → leases always empty. → BROKEN sub-aggregate.

KEY FINDINGS:
- DK-F1 HIGH: /digital-key/status leases query broken (verified live 1054) — silent empty leases
- DK-F2 HIGH: gateway profile fabricates chain_confirmed:true (vehicle.go:917) on DB-only grants, never chain-anchored
- DK-F3 MAJOR: valid_until NULL → fabricated valid_until_epoch = now+30d (vehicle.go:924)
- DK-F4 MAJOR: status comment claims authorizations read, but no query touches digital_key_authorizations
- DK-F5 MAJOR: authorization create/revoke (P0-3 chain) write NO evidence event
- DK-F6 MAJOR: offline lease issue has no operator audit, no evidence
- DK-F7 MAJOR: digital_key_grants/requests evidence_id/revoke_evidence_id/anchor_status dead columns (never written)
- DK-F8 MINOR: DecideRequest/RevokeGrant no RowsAffected check (grant guarded by APPROVED check → no fake grant)
- DK-F9 MAJOR: digital_key_lease FROZEN suppression dormant — no production INSERT of ACTIVE leases
- DK-F10 MINOR: ops audit-timeline reads only digital_key_access_audits (access attempts), not lifecycle
- DK-F11 MINOR: status summary 'authorized'=len(grants) counts REVOKED; revoked double-counted
- DK-F12 INFO: no test covers offline lease issue SUCCESS path
- DK-F13 INFO: unit tests are go:embed source-string assertions
- DK-F14 INFO: cloud-api down → gates return honest BLOCKED/DEPENDENCY_UNAVAILABLE, never fake ALLOW

NOTABLE: no TODO/FIXME/stub in DK handlers; ANCHORED honesty downgrade in digitalkeyopssvc verified; evidence linkage via production adapter (main.go:314-332 → evidencesvc.PostEvent); ops/offline/reconcile chains strongest (real state machine, real evidence, real settlement staging).
