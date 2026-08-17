# SUBAGENT: OTA AUDIT (65449321) + coordinator first-hand verification

COORDINATOR CONFIRMED (read ota_ecu.go / ota_oem.go): BindTargetECU, ExecuteSimulatedInstall, RegisterReleaseProposal have NO authentication (no JWT, no GatewaySignature, no signature gate, no identity binding). Router comment "each handler performs its own authentication/authorization checks" is FALSE for these three. → CRITICAL (unauthorized mutation).

KEY FINDINGS:
- F-01 HIGH: no runtime proof upload writes MinIO bytes (code real: storage.Put, sha256, Merkle; MinIO empty, DB 0 rows, API down)
- F-02 CRITICAL: 5 unauth mutation routes — /ota/suppliers/precheck-proposal, /ota/oem/approve, /ota/oem/release-proposals, /ota/ecus/bind-target, /ota/ecus/execute-sim registered OUTSIDE Auth+GSIG (router.go:77-81); 3 of them have NO auth of any kind (verified); 2 have signature gates (supplier/oem ES256)
- F-03 HIGH: permit/pre-state BLOCKED_BY_EXTERNAL + UPSTREAM_KERI_DEPENDENCY (key_state_checkpoints 0 rows, no producer; keri_control_outbox propose FAILED); APIs honestly CHECKPOINT_INVALID/BLOCKED
- F-04 MAJOR: dual campaign state machines — /campaigns/{id}/start sets STARTED; /campaigns/{id}/actions START sets RUNNING (no grant creation); keygrantsvc requires IN(CREATED,STARTED,PAUSED) → action-started campaigns can never be key-granted
- F-05 MAJOR: AnchorRelease writes 'release.anchored' audit BEFORE chain attempt; chain failure still leaves misleading audit; UPDATE errors discarded
- F-06 MINOR: opssvc OTA chain reads legacy ota_tasks (no writers) → panorama OTA always empty
- F-07 MINOR: ota_settlements/ota_dual_receipts schema-only
- F-08 MINOR: audit insert errors ignored in several places
- F-09 MINOR: execution-result handler may report EVIDENCED without evidence when EvidenceService nil
- F-10 INFO: permit signer dev default scalar=1 when key unset

CLASSIFICATIONS: all PRODUCTION_WIRED except:
- /ota/ecus/execute-sim: MOCK_ONLY (SIMULATED provider by design B2)
- permit/pre-state: BLOCKED_BY_EXTERNAL + UPSTREAM_KERI_DEPENDENCY
- settlement linkage tables: IMPLEMENTED_NOT_WIRED (schema-only)
