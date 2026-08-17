# SUBAGENT: FAKE/PLACEHOLDER SCAN + DOC-CLAIM vs CODE (22a4f2b2)

HEADLINE: TODO|FIXME = 0 hits in cloud-api-go / cloud-workers-go (non-test). Risk is staged/placeholder semantics + doc claims ahead of code.

KEY FINDINGS:
- FS-01 MAJOR: CPDL F2/F3 frontend closure overstates — /console/vehicles/{id} Vehicle360 + activity backend REAL but ZERO production view calls them (only spec tests); FleetDetailView renders from in-memory store; E4 gate 'F1..F5 RELEASED' overstates frontend closure (F2/F3 pages not consuming CPDL yet)
- FS-02 MAJOR: EvidenceView '提交测试事件' → POST /evidence/events only under GatewaySignature → browser guaranteed 401 (dead-wired UI action)
- FS-03 MAJOR: anchor placeholderHash 64 zeros for gatewayIDHash/policyHash/gatewaySignatureHash (same as EV-06)
- FS-04 MAJOR: docs/api_interface_registry.md STALE (claims 124 routes / 0 PLANNED; actual router 162 routes; missing /api/v2, /console, ops aggregation) — baseline names it authoritative
- FS-05 MINOR: UnifiedAuditView fallback hardcodes Trust Events PLANNED with FALSE rationale (endpoint exists router.go:232-233)
- FS-06 MINOR: DigitalKeyView 'Create Request' shows GREEN SUCCESS toast for placeholder (form not implemented)
- FS-07 INFO (positive): Command capability honestly PLANNED across docs+code+UI
- FS-08 INFO: capabilities.yaml workers-core path internal/audit/ does not exist (actual internal/soc/)
- FS-10 INFO: keri_control_outbox no producer/consumer in repo; ELEGACY synthetic control_states row would surface as AUTHORITATIVE for matching subject_id
- FS-11 INFO: api/fleet.ts getVehicles dead client code correctly DEPRECATED
- FS-12 INFO: trustevent RedactForAudit no-op placeholder

MOCK/PLACEHOLDER inventory:
- vehicle-ingress commandsPoll honest PLANNED stub (refuses to fake NO_COMMAND) — OK
- anchor worker placeholderHash on-chain — fake binding
- trustevent RedactForAudit no-op — inert
- v2x FuturePC5Adapter fail-closed stub — OK by design
- diversity_metrics ConfirmedEvents TBD placeholder field
- evidence raw.go db==nil legacy fallback (test-only)
- console-web DigitalKeyView placeholder success toast — fake success
- console-web UnifiedAuditView stale PLANNED rationale
- 7 PLANNED registry endpoints honest
- gateway domain routes (/api/v1/gateway/*) served by gateway-cpp, not cloud-api — registry doesn't state this

ROUTE COUNT: 162 routes (100 GET, 59 POST, 1 PATCH, 2 DELETE). Frontend registry 129 entries, 7 PLANNED.
